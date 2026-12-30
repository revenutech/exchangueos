package sanctions

// The snapshot announcement (MS-024d 1.20, RTSK.024.1222.01): after a refresh, the lists on disk form ONE
// platform-wide snapshot, announced by sanctions.snapshot_updated under xkyc.027.001.01 (class C, owner and emitter
// exchangeos). The event carries no tenant and no person: only the global version, the content hash, and per list
// its version and entry count. Consumers (onboardos screening and freeze, paymentos gate, authorityos monitoring)
// invalidate their cache and keep querying through Match, failing closed on a stale snapshot.
//
// The global version starts at 1 and grows only when the content changes. It lives in a state file next to the
// list snapshots, so it survives the CronJob's pods; Published records whether the current version reached the
// emitter, so a version whose announcement failed is announced again on the next run instead of being skipped.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/revenutech/revenu-common/dict"
	"github.com/revenutech/revenu-common/iso20022"
	"github.com/revenutech/revenu-common/iso20022/msgid"
)

// SnapshotEventName is the canonical name of the fact in the catalogue (`eventos:` of xkyc.027.001.01).
const SnapshotEventName = "sanctions.snapshot_updated"

// SnapshotMsgID is the message definition of the announcement. MustID stops the process at init when the
// catalogue of the imported revenu-common does not hold it (RN_MSG_016): a process that would emit outside the
// catalogue must not start.
var SnapshotMsgID = iso20022.Default.MustID(msgid.Xkyc027V01)

// SnapshotTopic is the topic of the announcement, taken from the catalogue (derived from the identifier's base,
// never from the event name).
func SnapshotTopic() string {
	d, _ := iso20022.Default.Lookup(SnapshotMsgID.String()) // MustID above guarantees presence
	return d.Topic
}

// announceOrder is the fixed order of the lists in the hash and in the payload.
var announceOrder = []Source{SourceOFAC, SourceUN, SourceEU, SourceCOAF}

// ErrNoLists means no list has a snapshot on disk yet: there is nothing to announce.
var ErrNoLists = errors.New("sanctions: no list snapshot on disk")

// ComposedSnapshot is the platform snapshot formed by the list files on disk.
type ComposedSnapshot struct {
	Hash  string                           // SHA-256 of the content, 64 lower-case hex
	Lists []dict.ListaRestritivaNoSnapshot // in announceOrder, only the lists that have a file
}

// ComposeSnapshot reads every list snapshot in dir. A list without a file is left out; a file that is not a valid
// snapshot fails the whole composition, so a corrupt list is never announced as content. The hash covers the
// entries only, not fetched_at: refreshing an unchanged list does not make a new version.
func ComposeSnapshot(dir string) (ComposedSnapshot, error) {
	h := sha256.New()
	var out ComposedSnapshot
	for _, src := range announceOrder {
		snap, err := ReadSnapshot(dir, src)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return ComposedSnapshot{}, err
		}
		body, err := json.Marshal(snap.Entries)
		if err != nil {
			return ComposedSnapshot{}, fmt.Errorf("sanctions: hash %s entries: %w", src, err)
		}
		lh := sha256.Sum256(body)
		// list name, length-prefixed digest: the boundary between lists cannot shift.
		_, _ = fmt.Fprintf(h, "%s:%d:%x\n", src, len(snap.Entries), lh)
		if len(snap.Entries) > math.MaxInt32 {
			return ComposedSnapshot{}, fmt.Errorf("sanctions: %s has too many entries to announce", src)
		}
		out.Lists = append(out.Lists, dict.ListaRestritivaNoSnapshot{
			Lista:    dict.ListaRestritiva(src),
			Versao:   snap.FetchedAt.UTC().Format(time.RFC3339),
			Entradas: int32(len(snap.Entries)), //nolint:gosec // bounded above
		})
	}
	if len(out.Lists) == 0 {
		return ComposedSnapshot{}, ErrNoLists
	}
	out.Hash = hex.EncodeToString(h.Sum(nil))
	return out, nil
}

// SnapshotState is the persisted global version of the platform snapshot. Lists is frozen with the version: a
// pending version resent after a refresh that did not change the content carries the same body, so one
// idempotency key never names two bodies (LedgerOS review of 81992a9).
type SnapshotState struct {
	Version     int32                            `json:"version"`
	Hash        string                           `json:"hash"`
	GeneratedAt time.Time                        `json:"generated_at"`
	Lists       []dict.ListaRestritivaNoSnapshot `json:"lists"`
	Published   bool                             `json:"published"`
}

// Next returns the state for a composition. Same hash: the state is unchanged (an unpublished version stays
// pending, with the lists it was generated with). New hash: the version grows by one, unpublished, generated at
// now, with the composition's lists.
func (s SnapshotState) Next(c ComposedSnapshot, now time.Time) (SnapshotState, error) {
	if c.Hash == s.Hash && s.Version > 0 {
		return s, nil
	}
	if s.Version == math.MaxInt32 {
		return SnapshotState{}, errors.New("sanctions: snapshot version exhausted")
	}
	return SnapshotState{Version: s.Version + 1, Hash: c.Hash, GeneratedAt: now.UTC(), Lists: slices.Clone(c.Lists)}, nil
}

// SnapshotStatePath is the state file inside the snapshot directory.
func SnapshotStatePath(dir string) string { return filepath.Join(dir, "snapshot-state.json") }

// ReadSnapshotState reads the state; a missing file is the zero state (no version yet).
func ReadSnapshotState(dir string) (SnapshotState, error) {
	f, err := os.Open(SnapshotStatePath(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return SnapshotState{}, nil
	}
	if err != nil {
		return SnapshotState{}, fmt.Errorf("sanctions: open snapshot state: %w", err)
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var s SnapshotState
	if err := dec.Decode(&s); err != nil {
		return SnapshotState{}, fmt.Errorf("sanctions: decode snapshot state: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return SnapshotState{}, errors.New("sanctions: snapshot state has data after the document")
	}
	if s.Version < 0 || (s.Version > 0 && (len(s.Hash) != sha256.Size*2 || len(s.Lists) == 0)) {
		return SnapshotState{}, errors.New("sanctions: snapshot state is inconsistent")
	}
	return s, nil
}

// WriteSnapshotState replaces the state file atomically (temporary file, sync, rename, directory sync).
func WriteSnapshotState(dir string, s SnapshotState) (err error) {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".snapshot-state-*.tmp")
	if err != nil {
		return fmt.Errorf("sanctions: snapshot state temp: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(body); err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("sanctions: write snapshot state: %w", err)
	}
	if err = os.Rename(tmp.Name(), SnapshotStatePath(dir)); err != nil {
		return fmt.Errorf("sanctions: publish snapshot state: %w", err)
	}
	return syncDir(dir)
}

// SnapshotEvent is the payload of xkyc.027.001.01, field for field with its Avro schema.
type SnapshotEvent struct {
	SnapshotVersion int32                            `json:"snapshotVersion"`
	Hash            string                           `json:"hash"`
	GeradoEm        int64                            `json:"geradoEm"` // epoch milliseconds, UTC
	Listas          []dict.ListaRestritivaNoSnapshot `json:"listas"`
}

// NewSnapshotEvent builds the payload of a state: version, hash, instant and lists all frozen with the version.
func NewSnapshotEvent(s SnapshotState) SnapshotEvent {
	return SnapshotEvent{SnapshotVersion: s.Version, Hash: s.Hash, GeradoEm: s.GeneratedAt.UnixMilli(), Listas: s.Lists}
}

// SnapshotEmitter delivers the announcement. The transport (outbox, Kafka) is the caller's; Emit returns only once
// the event is durably accepted, because a nil error marks the version as published.
type SnapshotEmitter interface {
	Emit(ctx context.Context, ev SnapshotEvent) error
}

// Announce composes the snapshot in dir, advances the global version when the content changed, and emits the
// pending version. With a nil emitter it only advances the state: the version stays unpublished and is emitted by
// the first run that has an emitter. It returns the state after the call.
func Announce(ctx context.Context, dir string, now time.Time, em SnapshotEmitter) (SnapshotState, error) {
	c, err := ComposeSnapshot(dir)
	if err != nil {
		return SnapshotState{}, err
	}
	prev, err := ReadSnapshotState(dir)
	if err != nil {
		return SnapshotState{}, err
	}
	st, err := prev.Next(c, now)
	if err != nil {
		return SnapshotState{}, err
	}
	if st.Version != prev.Version { // Next either keeps the state or opens a new version
		if err := WriteSnapshotState(dir, st); err != nil {
			return SnapshotState{}, err
		}
	}
	if st.Published || em == nil {
		return st, nil
	}
	if err := em.Emit(ctx, NewSnapshotEvent(st)); err != nil {
		return st, fmt.Errorf("sanctions: announce snapshot %d: %w", st.Version, err)
	}
	st.Published = true
	if err := WriteSnapshotState(dir, st); err != nil {
		return st, err
	}
	return st, nil
}
