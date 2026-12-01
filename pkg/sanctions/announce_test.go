package sanctions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/revenutech/revenu-common/dict"
	"github.com/revenutech/revenu-common/iso20022"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func entriesOf(src Source, ids ...string) []Entry {
	out := make([]Entry, 0, len(ids))
	for _, id := range ids {
		out = append(out, Entry{Source: src, ID: id, Name: "Mardok Shipping " + id, Kind: KindEntity})
	}
	return out
}

func writeList(t *testing.T, dir string, src Source, at time.Time, ids ...string) {
	t.Helper()
	require.NoError(t, WriteSnapshot(dir, Snapshot{Source: src, FetchedAt: at, Entries: entriesOf(src, ids...)}))
}

type recEmitter struct {
	got []SnapshotEvent
	err error
}

func (r *recEmitter) Emit(_ context.Context, ev SnapshotEvent) error {
	if r.err != nil {
		return r.err
	}
	r.got = append(r.got, ev)
	return nil
}

var hexHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// RN_MSG_016: the identifier, the event name and the topic come from the catalogue of the imported revenu-common.
func TestSnapshotMessage_IsTheCatalogued(t *testing.T) {
	t.Parallel()
	d, ok := iso20022.Default.Lookup("xkyc.027.001.01")
	require.True(t, ok)
	assert.Equal(t, "xkyc.027.001.01", SnapshotMsgID.String())
	assert.Equal(t, "exchangeos", d.Dono)
	assert.Contains(t, d.Eventos, SnapshotEventName)
	assert.Equal(t, "revenu.xkyc.027", SnapshotTopic())
}

func TestComposeSnapshot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := ComposeSnapshot(dir)
	require.ErrorIs(t, err, ErrNoLists)

	writeList(t, dir, SourceCOAF, snapTime, "c1")
	writeList(t, dir, SourceOFAC, snapTime, "o1", "o2")
	c, err := ComposeSnapshot(dir)
	require.NoError(t, err)
	assert.Regexp(t, hexHash, c.Hash)
	require.Len(t, c.Lists, 2, "only the lists with a file")
	assert.Equal(t, dict.ListaRestritivaNoSnapshot{Lista: dict.ListaRestritivaOfac, Versao: "2026-11-10T12:00:00Z", Entradas: 2}, c.Lists[0], "fixed order: OFAC first")
	assert.Equal(t, dict.ListaRestritivaCoaf, c.Lists[1].Lista)

	// fetched_at alone does not change the content hash.
	writeList(t, dir, SourceOFAC, snapTime.Add(time.Hour), "o1", "o2")
	c2, err := ComposeSnapshot(dir)
	require.NoError(t, err)
	assert.Equal(t, c.Hash, c2.Hash)

	// An entry more does.
	writeList(t, dir, SourceOFAC, snapTime, "o1", "o2", "o3")
	c3, err := ComposeSnapshot(dir)
	require.NoError(t, err)
	assert.NotEqual(t, c.Hash, c3.Hash)

	// Moving an entry between lists changes it too (the list is part of the hash).
	d1, d2 := t.TempDir(), t.TempDir()
	writeList(t, d1, SourceOFAC, snapTime, "x")
	writeList(t, d2, SourceUN, snapTime, "x")
	h1, err := ComposeSnapshot(d1)
	require.NoError(t, err)
	h2, err := ComposeSnapshot(d2)
	require.NoError(t, err)
	assert.NotEqual(t, h1.Hash, h2.Hash)
}

func TestComposeSnapshot_CorruptListFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeList(t, dir, SourceOFAC, snapTime, "o1")
	require.NoError(t, os.WriteFile(SnapshotPath(dir, SourceUN), []byte("{"), 0o600))
	_, err := ComposeSnapshot(dir)
	require.ErrorIs(t, err, ErrInvalidSnapshot)
}

func TestSnapshotState_Next(t *testing.T) {
	t.Parallel()
	l1 := []dict.ListaRestritivaNoSnapshot{{Lista: dict.ListaRestritivaOfac, Versao: "v1", Entradas: 1}}
	c1 := ComposedSnapshot{Hash: "a", Lists: l1}
	s, err := SnapshotState{}.Next(c1, snapTime)
	require.NoError(t, err)
	assert.Equal(t, SnapshotState{Version: 1, Hash: "a", GeneratedAt: snapTime, Lists: l1}, s)

	// Same content, another fetch instant: the version keeps its lists and instant.
	l1b := []dict.ListaRestritivaNoSnapshot{{Lista: dict.ListaRestritivaOfac, Versao: "v1-later", Entradas: 1}}
	same, err := s.Next(ComposedSnapshot{Hash: "a", Lists: l1b}, snapTime.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, s, same, "same content: same version, same instant, same lists")

	s2, err := s.Next(ComposedSnapshot{Hash: "b", Lists: l1b}, snapTime.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int32(2), s2.Version)
	assert.Equal(t, l1b, s2.Lists)
	assert.False(t, s2.Published)

	_, err = SnapshotState{Version: 1<<31 - 1, Hash: "z"}.Next(ComposedSnapshot{Hash: "y"}, snapTime)
	require.Error(t, err)
}

func TestSnapshotState_File(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, err := ReadSnapshotState(dir)
	require.NoError(t, err)
	assert.Equal(t, SnapshotState{}, s, "no file: no version yet")

	want := SnapshotState{Version: 3, Hash: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", GeneratedAt: snapTime,
		Lists: []dict.ListaRestritivaNoSnapshot{{Lista: dict.ListaRestritivaUn, Versao: "v", Entradas: 2}}, Published: true}
	require.NoError(t, WriteSnapshotState(dir, want))
	got, err := ReadSnapshotState(dir)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	for name, body := range map[string]string{
		"garbage":       "{",
		"unknown field": `{"version":1,"hash":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","extra":1}`,
		"short hash":    `{"version":1,"hash":"abc","lists":[{"lista":"UN","versao":"v","entradas":1}]}`,
		"no lists":      `{"version":1,"hash":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}`,
		"negative":      `{"version":-1}`,
		"trailing":      `{"version":0}{}`,
	} {
		require.NoError(t, os.WriteFile(SnapshotStatePath(dir), []byte(body), 0o600))
		_, err := ReadSnapshotState(dir)
		assert.Error(t, err, name)
	}
}

func TestAnnounce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	writeList(t, dir, SourceOFAC, snapTime, "o1")
	em := &recEmitter{}

	st, err := Announce(ctx, dir, snapTime, em)
	require.NoError(t, err)
	assert.Equal(t, int32(1), st.Version)
	assert.True(t, st.Published)
	require.Len(t, em.got, 1)
	ev := em.got[0]
	assert.Equal(t, int32(1), ev.SnapshotVersion)
	assert.Equal(t, st.Hash, ev.Hash)
	assert.Equal(t, snapTime.UnixMilli(), ev.GeradoEm)

	// Same content: nothing new is emitted.
	_, err = Announce(ctx, dir, snapTime.Add(time.Hour), em)
	require.NoError(t, err)
	assert.Len(t, em.got, 1)

	// New content, emitter down: the version advances and stays pending.
	writeList(t, dir, SourceUN, snapTime, "u1")
	em.err = errors.New("broker down")
	st, err = Announce(ctx, dir, snapTime.Add(2*time.Hour), em)
	require.Error(t, err)
	assert.Equal(t, int32(2), st.Version)
	persisted, err := ReadSnapshotState(dir)
	require.NoError(t, err)
	assert.False(t, persisted.Published, "unacknowledged version is not marked published")

	// The next run, after a refresh that changed nothing but fetched_at, resends the SAME body: same version,
	// same instant, same per-list versao (one idempotency key, one body).
	pendingBody := NewSnapshotEvent(persisted)
	writeList(t, dir, SourceUN, snapTime.Add(150*time.Minute), "u1")
	em.err = nil
	st, err = Announce(ctx, dir, snapTime.Add(3*time.Hour), em)
	require.NoError(t, err)
	assert.True(t, st.Published)
	require.Len(t, em.got, 2)
	assert.Equal(t, int32(2), em.got[1].SnapshotVersion)
	assert.Equal(t, snapTime.Add(2*time.Hour).UnixMilli(), em.got[1].GeradoEm)
	assert.Equal(t, pendingBody, em.got[1], "the resend carries the body of the pending version")

	// No emitter: the state advances, pending.
	writeList(t, dir, SourceEU, snapTime, "e1")
	st, err = Announce(ctx, dir, snapTime.Add(4*time.Hour), nil)
	require.NoError(t, err)
	assert.Equal(t, int32(3), st.Version)
	assert.False(t, st.Published)
}

// The payload carries exactly the fields of the Avro schema of xkyc.027.001.01 — and no tenant, no person.
func TestSnapshotEvent_JSONFieldsMatchTheSchema(t *testing.T) {
	t.Parallel()
	ev := SnapshotEvent{SnapshotVersion: 1, Hash: "h", GeradoEm: 1, Listas: []dict.ListaRestritivaNoSnapshot{{Lista: dict.ListaRestritivaUn, Versao: "v", Entradas: 1}}}
	b, err := json.Marshal(ev)
	require.NoError(t, err)
	var top map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(b, &top))
	assert.ElementsMatch(t, []string{"snapshotVersion", "hash", "geradoEm", "listas"}, keys(top))
	var items []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(top["listas"], &items))
	assert.ElementsMatch(t, []string{"lista", "versao", "entradas"}, keys(items[0]))
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
