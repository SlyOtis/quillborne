package broker

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

const (
	Channel   = "quillborne_event"
	queueSize = 64
	sendSize  = 1024
)

const (
	KindChat      = "chat"
	KindMap       = "map"
	KindEncounter = "encounter"
	KindSong      = "song"
	KindProfile   = "profile"
	KindUpdate    = "update"
	KindCharacter = "character"
	KindVehicle   = "vehicle"
	KindStash     = "stash"
	KindPresence  = "presence"
	KindStream    = "stream"
	KindTopic     = "topic"
)

const (
	OpCreate = "create"
	OpUpdate = "update"
	OpDelete = "delete"
	opReady  = "ready"
)

const (
	readyEvery    = 50 * time.Millisecond
	readyTimeout  = 10 * time.Second
	gateTimeout   = 5 * time.Second
	presenceGrace = 8 * time.Second
	presenceLease = 45 * time.Second
	presenceBeat  = 15 * time.Second
)

type Event struct {
	Topic  string `json:"topic"`
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Op     string `json:"op"`
	Origin string `json:"origin"`
}

type Verdict int

const (
	Skip Verdict = iota
	Deliver
	Refuse
)

type Delivery struct {
	Event   Event
	Refused bool
}

type Gate func(ctx context.Context, ev Event, actors []uuid.UUID) map[uuid.UUID]Verdict

func CampaignTopic(id uuid.UUID) string {
	return "campaign:" + id.String()
}

func ProfileTopic(userID uuid.UUID) string {
	return "profile:" + userID.String()
}

func ResourceTopic(id uuid.UUID) string {
	return "resource:" + id.String()
}

func CharacterTopic(id uuid.UUID) string {
	return "character:" + id.String()
}

func VehicleTopic(id uuid.UUID) string {
	return "vehicle:" + id.String()
}

func StreamTopic(userID, streamID uuid.UUID) string {
	return "stream:" + userID.String() + ":" + streamID.String()
}

type Broker struct {
	db         *bun.DB
	origin     string
	listener   *pgdriver.Listener
	gate       Gate
	mu         sync.Mutex
	watches    map[string]map[*Watch]struct{}
	queue      chan Event
	present    map[string]map[uuid.UUID]*presence
	presentMu  sync.Mutex
	stop       chan struct{}
	done       chan struct{}
	dispatched chan struct{}
	beaten     chan struct{}
	ready      chan struct{}
	readied    sync.Once
}

type Watch struct {
	broker     *Broker
	actor      uuid.UUID
	deliveries chan Delivery
	topics     map[string]struct{}
}

type presence struct {
	streams int
	leave   *time.Timer
}

var instance *Broker

func New(ctx context.Context, db *bun.DB, gate Gate) (*Broker, error) {
	listener := pgdriver.NewListener(db)
	if err := listener.Listen(ctx, Channel); err != nil {
		_ = listener.Close()
		return nil, err
	}
	b := &Broker{
		db:         db,
		origin:     uuid.NewString(),
		listener:   listener,
		gate:       gate,
		watches:    map[string]map[*Watch]struct{}{},
		queue:      make(chan Event, sendSize),
		present:    map[string]map[uuid.UUID]*presence{},
		stop:       make(chan struct{}),
		done:       make(chan struct{}),
		dispatched: make(chan struct{}),
		beaten:     make(chan struct{}),
		ready:      make(chan struct{}),
	}
	go b.receive(listener.Channel())
	go b.dispatch()
	go b.beat()
	if err := b.getReady(ctx); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}

func (b *Broker) getReady(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	raw, err := json.Marshal(Event{Op: opReady, Origin: b.origin})
	if err != nil {
		return err
	}
	tick := time.NewTicker(readyEvery)
	defer tick.Stop()
	for {
		if err := pgdriver.Notify(ctx, b.db, Channel, string(raw)); err != nil {
			return err
		}
		select {
		case <-b.ready:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func Init(ctx context.Context, db *bun.DB, gate Gate) error {
	b, err := New(ctx, db, gate)
	if err != nil {
		return err
	}
	instance = b
	return nil
}

func Instance() *Broker {
	return instance
}

func Post(ctx context.Context, topic, kind, id, op string) {
	if instance == nil {
		return
	}
	instance.Post(ctx, Event{Topic: topic, Kind: kind, ID: id, Op: op})
}

func (b *Broker) Post(ctx context.Context, ev Event) {
	ev.Origin = b.origin
	b.put(ev)
	raw, err := json.Marshal(ev)
	if err != nil {
		return
	}
	if err := pgdriver.Notify(ctx, b.db, Channel, string(raw)); err != nil {
		slog.ErrorContext(ctx, "broker notify", "error", err)
	}
}

func (b *Broker) Get(actor uuid.UUID) *Watch {
	return &Watch{broker: b, actor: actor, deliveries: make(chan Delivery, queueSize), topics: map[string]struct{}{}}
}

func (w *Watch) Put(topic string) {
	w.broker.mu.Lock()
	defer w.broker.mu.Unlock()
	if w.broker.watches[topic] == nil {
		w.broker.watches[topic] = map[*Watch]struct{}{}
	}
	w.broker.watches[topic][w] = struct{}{}
	w.topics[topic] = struct{}{}
}

func (w *Watch) Delete(topic string) {
	w.broker.mu.Lock()
	defer w.broker.mu.Unlock()
	w.deleteTopic(topic)
}

func (w *Watch) GetDeliveries() <-chan Delivery {
	return w.deliveries
}

func (w *Watch) Close() {
	w.broker.mu.Lock()
	defer w.broker.mu.Unlock()
	for topic := range w.topics {
		w.deleteTopic(topic)
	}
}

func (w *Watch) deleteTopic(topic string) {
	delete(w.broker.watches[topic], w)
	if len(w.broker.watches[topic]) == 0 {
		delete(w.broker.watches, topic)
	}
	delete(w.topics, topic)
}

func (b *Broker) PostPresence(ctx context.Context, topic string, userID uuid.UUID) error {
	b.presentMu.Lock()
	if b.present[topic] == nil {
		b.present[topic] = map[uuid.UUID]*presence{}
	}
	held := b.present[topic][userID]
	arrived := held == nil
	if arrived {
		held = &presence{}
		b.present[topic][userID] = held
	}
	held.streams++
	if held.leave != nil {
		held.leave.Stop()
		held.leave = nil
	}
	b.presentMu.Unlock()
	if !arrived {
		return nil
	}
	return b.putLease(ctx, topic, userID)
}

func (b *Broker) DeletePresence(topic string, userID uuid.UUID) {
	b.presentMu.Lock()
	defer b.presentMu.Unlock()
	held := b.present[topic][userID]
	if held == nil || held.streams == 0 {
		return
	}
	held.streams--
	if held.streams > 0 {
		return
	}
	held.leave = time.AfterFunc(presenceGrace, func() {
		b.presentMu.Lock()
		if b.present[topic][userID] != held || held.streams > 0 {
			b.presentMu.Unlock()
			return
		}
		delete(b.present[topic], userID)
		if len(b.present[topic]) == 0 {
			delete(b.present, topic)
		}
		b.presentMu.Unlock()
		if err := b.deleteLease(context.Background(), topic, userID, b.origin); err != nil {
			slog.Error("broker presence leave", "error", err)
		}
	})
}

func (b *Broker) GetPresentUsers(ctx context.Context, topic string) ([]uuid.UUID, error) {
	users := make([]uuid.UUID, 0)
	err := b.db.NewRaw("SELECT DISTINCT user_id FROM stream_presence WHERE topic = ? AND expires_at > now()", topic).Scan(ctx, &users)
	return users, err
}

func (b *Broker) putLease(ctx context.Context, topic string, userID uuid.UUID) error {
	raw, err := json.Marshal(Event{Topic: topic, Kind: KindPresence, ID: userID.String(), Op: OpCreate})
	if err != nil {
		return err
	}
	return b.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext(? || ?))", topic, userID.String()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			WITH held AS (
				SELECT EXISTS (SELECT 1 FROM stream_presence WHERE topic = ? AND user_id = ? AND expires_at > now()) AS held
			), lease AS (
				INSERT INTO stream_presence (topic, user_id, origin, expires_at)
				VALUES (?, ?, ?::uuid, now() + make_interval(secs => ?))
				ON CONFLICT (topic, user_id, origin) DO UPDATE SET expires_at = EXCLUDED.expires_at
			)
			SELECT pg_notify(?, ?) FROM held WHERE NOT held.held`,
			topic, userID, topic, userID, b.origin, presenceLease.Seconds(), Channel, string(raw))
		return err
	})
}

func (b *Broker) deleteLease(ctx context.Context, topic string, userID uuid.UUID, origin string) error {
	raw, err := json.Marshal(Event{Topic: topic, Kind: KindPresence, ID: userID.String(), Op: OpDelete})
	if err != nil {
		return err
	}
	return b.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext(? || ?))", topic, userID.String()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			WITH gone AS (
				DELETE FROM stream_presence WHERE topic = ? AND user_id = ? AND origin = ?::uuid
			)
			SELECT pg_notify(?, ?)
			WHERE NOT EXISTS (SELECT 1 FROM stream_presence WHERE topic = ? AND user_id = ? AND origin <> ?::uuid AND expires_at > now())`,
			topic, userID, origin, Channel, string(raw), topic, userID, origin)
		return err
	})
}

func (b *Broker) putLeases(ctx context.Context) error {
	b.presentMu.Lock()
	topics := make([]string, 0)
	users := make([]uuid.UUID, 0)
	for topic, held := range b.present {
		for userID := range held {
			topics = append(topics, topic)
			users = append(users, userID)
		}
	}
	b.presentMu.Unlock()
	if len(topics) == 0 {
		return nil
	}
	_, err := b.db.ExecContext(ctx, `
		INSERT INTO stream_presence (topic, user_id, origin, expires_at)
		SELECT held.topic, held.user_id, ?::uuid, now() + make_interval(secs => ?)
		FROM unnest(?::text[], ?::uuid[]) AS held(topic, user_id)
		ON CONFLICT (topic, user_id, origin) DO UPDATE SET expires_at = EXCLUDED.expires_at`,
		b.origin, presenceLease.Seconds(), pgdialect.Array(topics), pgdialect.Array(users))
	return err
}

func (b *Broker) deleteLapsed(ctx context.Context) error {
	var lapsed []struct {
		Topic  string    `bun:"topic"`
		UserID uuid.UUID `bun:"user_id"`
		Origin string    `bun:"origin"`
	}
	if err := b.db.NewRaw("WITH gone AS (DELETE FROM stream_presence WHERE expires_at < now() RETURNING topic, user_id, origin) SELECT topic, user_id, origin::text AS origin FROM gone").Scan(ctx, &lapsed); err != nil {
		return err
	}
	for _, one := range lapsed {
		if err := b.deleteLease(ctx, one.Topic, one.UserID, one.Origin); err != nil {
			return err
		}
	}
	return nil
}

func (b *Broker) beat() {
	defer close(b.beaten)
	tick := time.NewTicker(presenceBeat)
	defer tick.Stop()
	for {
		select {
		case <-b.stop:
			return
		case <-tick.C:
			ctx, cancel := context.WithTimeout(context.Background(), presenceBeat)
			if err := b.putLeases(ctx); err != nil {
				slog.Error("broker presence renew", "error", err)
			}
			if err := b.deleteLapsed(ctx); err != nil {
				slog.Error("broker presence sweep", "error", err)
			}
			cancel()
		}
	}
}

func (b *Broker) Close() error {
	close(b.stop)
	err := b.listener.Close()
	<-b.done
	<-b.dispatched
	<-b.beaten
	return err
}

func (b *Broker) receive(notifications <-chan pgdriver.Notification) {
	defer close(b.done)
	for n := range notifications {
		var ev Event
		if err := json.Unmarshal([]byte(n.Payload), &ev); err != nil {
			continue
		}
		if ev.Origin == b.origin {
			if ev.Op == opReady {
				b.readied.Do(func() { close(b.ready) })
			}
			continue
		}
		if ev.Op == opReady {
			continue
		}
		b.put(ev)
	}
}

func (b *Broker) put(ev Event) {
	select {
	case b.queue <- ev:
	default:
		slog.Error("broker queue full", "topic", ev.Topic, "kind", ev.Kind)
	}
}

func (b *Broker) dispatch() {
	defer close(b.dispatched)
	for {
		select {
		case <-b.stop:
			return
		case ev := <-b.queue:
			b.send(ev)
		}
	}
}

func (b *Broker) send(ev Event) {
	b.mu.Lock()
	held := make([]*Watch, 0, len(b.watches[ev.Topic]))
	for w := range b.watches[ev.Topic] {
		held = append(held, w)
	}
	b.mu.Unlock()
	if len(held) == 0 {
		return
	}
	var verdicts map[uuid.UUID]Verdict
	if b.gate != nil {
		seen := map[uuid.UUID]struct{}{}
		actors := make([]uuid.UUID, 0, len(held))
		for _, w := range held {
			if _, ok := seen[w.actor]; !ok {
				seen[w.actor] = struct{}{}
				actors = append(actors, w.actor)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), gateTimeout)
		verdicts = b.gate(ctx, ev, actors)
		cancel()
	}
	for _, w := range held {
		verdict := Deliver
		if b.gate != nil {
			verdict = verdicts[w.actor]
		}
		if verdict == Skip {
			continue
		}
		select {
		case w.deliveries <- Delivery{Event: ev, Refused: verdict == Refuse}:
		default:
		}
	}
}
