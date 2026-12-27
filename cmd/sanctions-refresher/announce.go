package main

// The announcement of the platform snapshot (MS-024d 1.20, RTSK.024.1222.01): after the lists are refreshed, the
// refresher emits sanctions.snapshot_updated (xkyc.027.001.01) straight to Kafka. Owner decision (Allenty 5537): the
// CronJob has no database and the event has no tenant, so it does not go through outbox_events; the snapshot state
// file (sanctions.Announce) plays the outbox's role — a version is marked published only after the broker's ack,
// and an unacknowledged version is sent again by the next run.
//
// The envelope is the platform's (revenu-common envelope/legado, ADR-061): header names come from the common, never
// typed here, because a header with its own name is a header the consumer does not find. tenant_id is left out on
// purpose: the contract stamps it only with a real tenant, and this fact belongs to no tenant.

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/revenutech/revenu-common/envelope/legado"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/revenutech/exchangeos/pkg/sanctions"
)

const (
	// announceSourceModule is the emitter (source_module), the owner of xkyc.027.
	announceSourceModule = "exchangeos"
	// announceAggregateType and announceAggregateID name the one platform snapshot. The key is constant too, so
	// every version lands on the same partition, in order.
	announceAggregateType = "sanctions_snapshot"
	announceAggregateID   = "platform"
	// kafkaBrokersEnv lists the bootstrap brokers; empty leaves the announcement pending (state only).
	kafkaBrokersEnv = "EXCHANGEOS_KAFKA_BROKERS"
)

// kafkaRecord is what the emitter hands to the transport.
type kafkaRecord struct {
	Topic   string
	Key     []byte
	Value   []byte
	Headers map[string]string
}

// snapshotRecord builds the record of one snapshot version. The idempotency key is the version, so a version sent
// twice (ack lost, next run resends) is deduplicated by the consumer.
func snapshotRecord(ev sanctions.SnapshotEvent, eventID uuid.UUID) (kafkaRecord, error) {
	body, err := json.Marshal(ev)
	if err != nil {
		return kafkaRecord{}, fmt.Errorf("encode snapshot event: %w", err)
	}
	id := sanctions.SnapshotMsgID.String()
	return kafkaRecord{
		Topic: sanctions.SnapshotTopic(),
		Key:   []byte(announceAggregateType + ":" + announceAggregateID),
		Value: body,
		Headers: map[string]string{
			legado.HeaderEventType:      sanctions.SnapshotEventName,
			legado.HeaderEventID:        eventID.String(),
			legado.HeaderAggregateID:    announceAggregateID,
			legado.HeaderAggregateType:  announceAggregateType,
			legado.HeaderSourceModule:   announceSourceModule,
			legado.HeaderMsgDefIdr:      id,
			legado.HeaderSchemaRef:      sanctions.SnapshotMsgID.Subject(), // kafkawire subject of the definition
			legado.HeaderIdempotencyKey: id + ":" + strconv.FormatInt(int64(ev.SnapshotVersion), 10),
		},
	}, nil
}

// kafkaEmitter is the sanctions.SnapshotEmitter over a send function (franz-go in production, a fake in tests).
type kafkaEmitter struct {
	send  func(ctx context.Context, r kafkaRecord) error
	newID func() (uuid.UUID, error)
}

// Emit implements sanctions.SnapshotEmitter: it returns nil only after send did.
func (e kafkaEmitter) Emit(ctx context.Context, ev sanctions.SnapshotEvent) error {
	id, err := e.newID()
	if err != nil {
		return fmt.Errorf("event id: %w", err)
	}
	rec, err := snapshotRecord(ev, id)
	if err != nil {
		return err
	}
	return e.send(ctx, rec)
}

// newKafkaEmitter connects to the brokers in EXCHANGEOS_KAFKA_BROKERS (comma-separated). Empty → nil emitter: the
// state advances and the version waits, unpublished, for a run with brokers. The returned close func is never nil.
func newKafkaEmitter(getenv func(string) string, timeout time.Duration) (sanctions.SnapshotEmitter, func(), error) {
	var brokers []string
	for _, b := range strings.Split(getenv(kafkaBrokersEnv), ",") {
		if b = strings.TrimSpace(b); b != "" {
			brokers = append(brokers, b)
		}
	}
	if len(brokers) == 0 {
		return nil, func() {}, nil
	}
	cli, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ClientID(serviceName),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		return nil, func() {}, fmt.Errorf("kafka client: %w", err)
	}
	send := func(ctx context.Context, r kafkaRecord) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		rec := &kgo.Record{Topic: r.Topic, Key: r.Key, Value: r.Value}
		for k, v := range r.Headers {
			rec.Headers = append(rec.Headers, kgo.RecordHeader{Key: k, Value: []byte(v)})
		}
		return cli.ProduceSync(ctx, rec).FirstErr()
	}
	return kafkaEmitter{send: send, newID: uuid.NewV7}, cli.Close, nil
}
