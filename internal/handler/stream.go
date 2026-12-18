package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/respond"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
)

const (
	streamRetry     = 5 * time.Second
	streamHeartbeat = 20 * time.Second
)

var streamEventID atomic.Int64

var campaignPartTypes = map[string]string{
	broker.KindChat:      db.OBJECT_TYPE_CHAT_ENTRY,
	broker.KindMap:       db.OBJECT_TYPE_CAMPAIGN_MAP,
	broker.KindEncounter: db.OBJECT_TYPE_ENCOUNTER,
	broker.KindSong:      db.OBJECT_TYPE_SONG,
	broker.KindCharacter: db.OBJECT_TYPE_CHARACTER,
	broker.KindVehicle:   db.OBJECT_TYPE_VEHICLE,
	broker.KindStash:     db.OBJECT_TYPE_STASH,
}

var topicTypes = map[string]string{
	"campaign":  db.OBJECT_TYPE_CAMPAIGN,
	"character": db.OBJECT_TYPE_CHARACTER,
	"vehicle":   db.OBJECT_TYPE_VEHICLE,
	"resource":  db.OBJECT_TYPE_RESOURCE,
}

type streamEvent struct {
	Topic string `json:"topic,omitempty"`
	Kind  string `json:"kind"`
	Op    string `json:"op"`
	ID    string `json:"id"`
}

func GetStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	return getStream(ctx, actorID, uuid.New())
}

func PutStreamTopic(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	streamID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	topic, objectType, objectID, ok := getTopic(actorID, ctx.Param("topic"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid topic, expected profile or campaign, character, vehicle or resource with its id")
	}
	if objectType != "" {
		if status, message, err := getReadAccess(ctx.Request().Context(), actorID, objectID, objectType); status != 0 {
			if err != nil {
				ctx.Logger().Error(fmt.Sprintf("PutStreamTopic: %v", err))
			}
			return respond.Error(ctx, status, message)
		}
	}
	broker.Post(ctx.Request().Context(), broker.StreamTopic(actorID, streamID), broker.KindTopic, topic, broker.OpCreate)
	return respond.NoContent(ctx, http.StatusOK)
}

func DeleteStreamTopic(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	streamID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	topic, _, _, ok := getTopic(actorID, ctx.Param("topic"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid topic, expected profile or campaign, character, vehicle or resource with its id")
	}
	broker.Post(ctx.Request().Context(), broker.StreamTopic(actorID, streamID), broker.KindTopic, topic, broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

func GetCampaignStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return ctx.String(http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if status, message, err := getReadAccess(ctx.Request().Context(), actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN); status != 0 {
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("GetCampaignStream: %v", err))
		}
		return ctx.String(status, message)
	}
	return getStream(ctx, actorID, uuid.Nil, broker.CampaignTopic(campaignID))
}

func GetProfileStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	return getStream(ctx, actorID, uuid.Nil, broker.ProfileTopic(actorID))
}

func GetResourceStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return ctx.String(http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResourceStream: %v", err))
		return ctx.String(http.StatusInternalServerError, "Internal server error")
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return ctx.String(http.StatusNotFound, "Not found")
	}
	if status, message, err := getReadAccess(ctx.Request().Context(), actorID, resourceID, db.OBJECT_TYPE_RESOURCE); status != 0 {
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("GetResourceStream: %v", err))
		}
		return ctx.String(status, message)
	}
	return getStream(ctx, actorID, uuid.Nil, broker.ResourceTopic(resourceID))
}

func GetCharacterStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	characterID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return ctx.String(http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if status, message, err := getReadAccess(ctx.Request().Context(), actorID, characterID, db.OBJECT_TYPE_CHARACTER); status != 0 {
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("GetCharacterStream: %v", err))
		}
		return ctx.String(status, message)
	}
	return getStream(ctx, actorID, uuid.Nil, broker.CharacterTopic(characterID))
}

func GetVehicleStream(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return ctx.String(http.StatusUnauthorized, "Unauthorized")
	}
	vehicleID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return ctx.String(http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if status, message, err := getReadAccess(ctx.Request().Context(), actorID, vehicleID, db.OBJECT_TYPE_VEHICLE); status != 0 {
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("GetVehicleStream: %v", err))
		}
		return ctx.String(status, message)
	}
	return getStream(ctx, actorID, uuid.Nil, broker.VehicleTopic(vehicleID))
}

func GetVerdicts(ctx context.Context, ev broker.Event, actors []uuid.UUID) map[uuid.UUID]broker.Verdict {
	verdicts := make(map[uuid.UUID]broker.Verdict, len(actors))
	kind, rest, _ := strings.Cut(ev.Topic, ":")
	delivered := kind == "stream" || kind == "profile" || ((kind == "character" || kind == "vehicle") && ev.Op == broker.OpDelete)
	if delivered {
		for _, actorID := range actors {
			verdicts[actorID] = broker.Deliver
		}
		return verdicts
	}
	objectType, known := topicTypes[kind]
	topicID, err := uuid.Parse(rest)
	if !known || err != nil {
		return verdicts
	}
	whole := kind != "campaign" || ev.Kind == broker.KindPresence || ev.ID == topicID.String()
	partType, partID := "", uuid.Nil
	if !whole {
		partType = campaignPartTypes[ev.Kind]
		if partID, err = uuid.Parse(ev.ID); err != nil {
			partType = ""
		}
	}
	requests := make([]sdb.AccessRequest, 0, 2*len(actors))
	for _, actorID := range actors {
		requests = append(requests, sdb.AccessRequest{UserID: actorID, ObjectID: topicID, ObjectType: objectType, RequiredAccess: sdb.ACCESS_READ})
		if partType != "" {
			requests = append(requests, sdb.AccessRequest{UserID: actorID, ObjectID: partID, ObjectType: partType, RequiredAccess: sdb.ACCESS_READ})
		}
	}
	answers, err := sdb.Instance().MutationAccessMany(ctx, requests)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("GetVerdicts: %v", err))
		for _, actorID := range actors {
			verdicts[actorID] = broker.Refuse
		}
		return verdicts
	}
	for _, actorID := range actors {
		switch {
		case !answers.Has(objectType, topicID, actorID, sdb.ACCESS_READ):
			verdicts[actorID] = broker.Refuse
		case whole:
			verdicts[actorID] = broker.Deliver
		case partType != "" && answers.Has(partType, partID, actorID, sdb.ACCESS_READ):
			verdicts[actorID] = broker.Deliver
		default:
			verdicts[actorID] = broker.Skip
		}
	}
	return verdicts
}

func getTopic(actorID uuid.UUID, raw string) (string, string, uuid.UUID, bool) {
	kind, rest, _ := strings.Cut(raw, ":")
	if kind == "profile" {
		return broker.ProfileTopic(actorID), "", uuid.Nil, true
	}
	objectType, known := topicTypes[kind]
	objectID, ok := getUUID(rest)
	if !known || !ok {
		return "", "", uuid.Nil, false
	}
	return kind + ":" + objectID.String(), objectType, objectID, true
}

func getReadAccess(ctx context.Context, actorID, objectID uuid.UUID, objectType string) (int, string, error) {
	if _, err := sdb.Instance().MutationAccess(ctx, actorID, objectID, objectType, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return http.StatusNotFound, "Not found", nil
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return http.StatusForbidden, "Forbidden", nil
		}
		return http.StatusInternalServerError, "Internal server error", err
	}
	return 0, "", nil
}

func getStream(ctx *echo.Context, actorID, streamID uuid.UUID, topics ...string) error {
	b := broker.Instance()
	if b == nil {
		return ctx.String(http.StatusServiceUnavailable, "Live updates are not running")
	}
	res, err := echo.UnwrapResponse(ctx.Response())
	if err != nil {
		return ctx.String(http.StatusInternalServerError, "Streaming unsupported")
	}
	flusher, ok := res.ResponseWriter.(http.Flusher)
	if !ok {
		return ctx.String(http.StatusInternalServerError, "Streaming unsupported")
	}
	rctx := ctx.Request().Context()
	many := streamID != uuid.Nil
	control := broker.StreamTopic(actorID, streamID)
	watch := b.Get(actorID)
	defer watch.Close()
	present := map[string]bool{}
	defer func() {
		for topic := range present {
			b.DeletePresence(topic, actorID)
		}
	}()

	res.Header().Set(echo.HeaderContentType, "text/event-stream")
	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("X-Accel-Buffering", "no")
	res.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprintf(res, "retry: %d\n\n", streamRetry.Milliseconds()); err != nil {
		return nil
	}
	flusher.Flush()

	send := func(ev broker.Event) bool {
		event := streamEvent{Kind: ev.Kind, Op: ev.Op, ID: ev.ID}
		name := "event: " + ev.Kind + "\n"
		if many {
			event.Topic = ev.Topic
			name = ""
		}
		raw, err := json.Marshal(event)
		if err != nil {
			return true
		}
		streamEventID.CompareAndSwap(0, time.Now().UnixNano())
		if _, err := fmt.Fprintf(res, "id: %d\n%sdata: %s\n\n", streamEventID.Add(1), name, raw); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	follow := func(topic string) bool {
		watch.Put(topic)
		if many && !send(broker.Event{Topic: topic, Kind: broker.KindStream, ID: streamID.String(), Op: broker.OpCreate}) {
			return false
		}
		if !strings.HasPrefix(topic, "campaign:") {
			return true
		}
		if !present[topic] {
			present[topic] = true
			if err := b.PostPresence(rctx, topic, actorID); err != nil {
				ctx.Logger().Error(fmt.Sprintf("getStream: %v", err))
			}
		}
		users, err := b.GetPresentUsers(rctx, topic)
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("getStream: %v", err))
		}
		for _, userID := range users {
			if !send(broker.Event{Topic: topic, Kind: broker.KindPresence, ID: userID.String(), Op: broker.OpCreate}) {
				return false
			}
		}
		return true
	}
	leave := func(topic string) {
		watch.Delete(topic)
		if present[topic] {
			delete(present, topic)
			b.DeletePresence(topic, actorID)
		}
	}

	if many {
		watch.Put(control)
		if !send(broker.Event{Topic: control, Kind: broker.KindStream, ID: streamID.String(), Op: broker.OpCreate}) {
			return nil
		}
	}
	for _, topic := range topics {
		if !follow(topic) {
			return nil
		}
	}

	heartbeat := time.NewTicker(streamHeartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-rctx.Done():
			return nil
		case <-heartbeat.C:
			if _, err := fmt.Fprint(res, ": beat\n\n"); err != nil {
				return nil
			}
			flusher.Flush()
		case delivery := <-watch.GetDeliveries():
			ev := delivery.Event
			switch {
			case many && ev.Topic == control && ev.Kind == broker.KindTopic && ev.Op == broker.OpDelete:
				leave(ev.ID)
			case many && ev.Topic == control && ev.Kind == broker.KindTopic:
				topic, objectType, objectID, ok := getTopic(actorID, ev.ID)
				if !ok {
					continue
				}
				if objectType != "" {
					if status, _, err := getReadAccess(rctx, actorID, objectID, objectType); status != 0 {
						if err != nil {
							ctx.Logger().Error(fmt.Sprintf("getStream: %v", err))
						}
						if !send(broker.Event{Topic: topic, Kind: broker.KindStream, ID: streamID.String(), Op: broker.OpDelete}) {
							return nil
						}
						continue
					}
				}
				if !follow(topic) {
					return nil
				}
			case ev.Topic == control:
			case delivery.Refused && many:
				leave(ev.Topic)
				if !send(broker.Event{Topic: ev.Topic, Kind: broker.KindStream, ID: streamID.String(), Op: broker.OpDelete}) {
					return nil
				}
			case delivery.Refused:
				if present[ev.Topic] {
					delete(present, ev.Topic)
					b.DeletePresence(ev.Topic, actorID)
				}
			default:
				if !send(ev) {
					return nil
				}
			}
		}
	}
}
