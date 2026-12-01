package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/revenutech/revenu-common/envelope/legado"
	"github.com/revenutech/revenu-common/iso20022"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/revenutech/exchangeos/pkg/sanctions"
)

var fixedID = uuid.MustParse("01938c4e-0000-7000-8000-000000000001")

// ADR-061: the consumer finds the event only when the header names are the platform's. Every header comes from the
// common's envelope list, the record decodes with the common's own decoder, and no tenant is stamped.
func TestSnapshotRecord_EnvelopeIsThePlatforms(t *testing.T) {
	t.Parallel()
	rec, err := snapshotRecord(sanctions.SnapshotEvent{SnapshotVersion: 7, Hash: "h"}, fixedID)
	require.NoError(t, err)

	for k := range rec.Headers {
		assert.True(t, slices.Contains(legado.HeadersDoEnvelope, k), "header %q is not in the common's envelope", k)
	}
	assert.NotContains(t, rec.Headers, legado.HeaderTenantID, "platform fact: no tenant")

	env, err := legado.Decodificar(rec.Headers)
	require.NoError(t, err)
	assert.Equal(t, "xkyc.027.001.01", env.MsgDefIdr.String())
	assert.Equal(t, sanctions.SnapshotEventName, env.EventType)
	assert.Equal(t, "exchangeos", env.SourceModule)
	assert.Equal(t, fixedID.String(), env.EventID)
	assert.Equal(t, "xkyc.027.001.01:7", env.ChaveDeDedupe(), "the version deduplicates a resend")

	d, ok := iso20022.Default.Lookup(env.MsgDefIdr.String())
	require.True(t, ok)
	assert.Equal(t, d.Topic, rec.Topic)
	assert.Contains(t, d.Eventos, env.EventType)
	assert.Equal(t, "xkyc.027.001.01-value", env.SchemaRef)
	assert.Equal(t, "sanctions_snapshot:platform", string(rec.Key), "one key: every version on one partition, in order")
	assert.JSONEq(t, `{"snapshotVersion":7,"hash":"h","geradoEm":0,"listas":null}`, string(rec.Value))
}

func TestKafkaEmitter(t *testing.T) {
	t.Parallel()
	var sent []kafkaRecord
	em := kafkaEmitter{
		send:  func(_ context.Context, r kafkaRecord) error { sent = append(sent, r); return nil },
		newID: func() (uuid.UUID, error) { return fixedID, nil },
	}
	require.NoError(t, em.Emit(context.Background(), sanctions.SnapshotEvent{SnapshotVersion: 1}))
	require.Len(t, sent, 1)

	boom := errors.New("no ack")
	em.send = func(context.Context, kafkaRecord) error { return boom }
	require.ErrorIs(t, em.Emit(context.Background(), sanctions.SnapshotEvent{}), boom)

	em.newID = func() (uuid.UUID, error) { return uuid.Nil, boom }
	require.Error(t, em.Emit(context.Background(), sanctions.SnapshotEvent{}))
}

func TestNewKafkaEmitter_NoBrokersIsPending(t *testing.T) {
	t.Parallel()
	em, closeFn, err := newKafkaEmitter(func(string) string { return " , " }, time.Second)
	require.NoError(t, err)
	assert.Nil(t, em)
	closeFn()

	em, closeFn, err = newKafkaEmitter(func(string) string { return "127.0.0.1:1" }, time.Second)
	require.NoError(t, err)
	assert.NotNil(t, em, "brokers set: a client (lazy connect)")
	closeFn()
}

// The run announces after refreshing, even when no list job ran; an emitter failure fails the run.
func TestRunAndAnnounce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, sanctions.WriteSnapshot(dir, sanctions.Snapshot{Source: sanctions.SourceOFAC, FetchedAt: time.Now().UTC(),
		Entries: []sanctions.Entry{{Source: sanctions.SourceOFAC, ID: "1", Name: "Mardok Shipping", Kind: sanctions.KindEntity}}}))
	var sent []kafkaRecord
	r := &refresher{dir: dir, now: time.Now, log: zap.NewNop(), emitter: kafkaEmitter{
		send:  func(_ context.Context, rec kafkaRecord) error { sent = append(sent, rec); return nil },
		newID: func() (uuid.UUID, error) { return fixedID, nil },
	}}
	require.NoError(t, r.runAndAnnounce(context.Background(), nil))
	require.Len(t, sent, 1)

	dir2 := t.TempDir()
	require.NoError(t, sanctions.WriteSnapshot(dir2, sanctions.Snapshot{Source: sanctions.SourceUN, FetchedAt: time.Now().UTC(),
		Entries: []sanctions.Entry{{Source: sanctions.SourceUN, ID: "1", Name: "Mardok Shipping", Kind: sanctions.KindEntity}}}))
	r.dir = dir2
	r.emitter = kafkaEmitter{send: func(context.Context, kafkaRecord) error { return errors.New("no ack") },
		newID: func() (uuid.UUID, error) { return fixedID, nil }}
	require.Error(t, r.runAndAnnounce(context.Background(), nil))

	r.dir = t.TempDir() // no list at all: nothing to announce, not a failure
	require.NoError(t, r.runAndAnnounce(context.Background(), nil))
}
