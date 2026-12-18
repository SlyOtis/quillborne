package test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

const wait = 3 * time.Second

func newBroker(t *testing.T) *broker.Broker {
	t.Helper()
	requireStack(t)
	b, err := broker.New(context.Background(), db.Instance().DB, nil)
	if err != nil {
		t.Fatalf("broker: %v", err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}

func requireBroker(t testing.TB) {
	t.Helper()
	requireStack(t)
	if broker.Instance() != nil {
		return
	}
	if err := broker.Init(context.Background(), db.Instance().DB, handler.GetVerdicts); err != nil {
		t.Fatalf("broker: %v", err)
	}
}

func watchTopic(t *testing.T, b *broker.Broker, topic string) <-chan broker.Delivery {
	t.Helper()
	watch := b.Get(uuid.Nil)
	watch.Put(topic)
	t.Cleanup(watch.Close)
	return watch.GetDeliveries()
}

func receive(t *testing.T, events <-chan broker.Delivery) (broker.Event, bool) {
	t.Helper()
	select {
	case delivery := <-events:
		return delivery.Event, true
	case <-time.After(wait):
		return broker.Event{}, false
	}
}

func TestAnEventReachesTheSameInstanceAtOnce(t *testing.T) {
	b := newBroker(t)
	topic := broker.CampaignTopic(uuid.New())
	events := watchTopic(t, b, topic)

	b.Post(context.Background(), broker.Event{Topic: topic, Kind: broker.KindChat, ID: "one", Op: broker.OpCreate})

	ev, ok := receive(t, events)
	if !ok || ev.ID != "one" {
		t.Fatalf("the same instance did not get its own event")
	}
	select {
	case again := <-events:
		t.Fatalf("the instance read its own notify back: %+v", again)
	case <-time.After(time.Second):
	}
}

func TestAnEventReachesAnotherInstanceThroughNotify(t *testing.T) {
	sender, other := newBroker(t), newBroker(t)
	topic := broker.CampaignTopic(uuid.New())
	events := watchTopic(t, other, topic)
	elsewhere := watchTopic(t, other, broker.CampaignTopic(uuid.New()))

	sender.Post(context.Background(), broker.Event{Topic: topic, Kind: broker.KindMap, ID: "two", Op: broker.OpUpdate})

	ev, ok := receive(t, events)
	if !ok || ev.ID != "two" || ev.Kind != broker.KindMap {
		t.Fatalf("the other instance did not get the event")
	}
	select {
	case stray := <-elsewhere:
		t.Fatalf("an event reached another topic: %+v", stray)
	default:
	}
}

func openStream(t testing.TB, server *httptest.Server, actor uuid.UUID, path string) <-chan string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+path, nil)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Actor", actor.String())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream %s: %v", path, err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("stream %s answered %d", path, res.StatusCode)
	}
	lines := make(chan string, 64)
	go func() {
		defer res.Body.Close()
		scanner := bufio.NewScanner(res.Body)
		for scanner.Scan() {
			if line := scanner.Text(); strings.HasPrefix(line, "data: ") {
				lines <- strings.TrimPrefix(line, "data: ")
			}
		}
	}()
	return lines
}

func streamServer(t testing.TB) *httptest.Server {
	t.Helper()
	e := echo.New()
	actor := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("user_id", uuid.MustParse(c.Request().Header.Get("X-Actor")))
			return next(c)
		}
	}
	e.GET("/api/stream", handler.GetStream, actor)
	e.GET("/api/campaign/:id/stream", handler.GetCampaignStream, actor)
	e.GET("/api/vehicle/:id/stream", handler.GetVehicleStream, actor)
	e.GET("/api/profile/stream", handler.GetProfileStream, actor)
	e.GET("/api/resource/:id/stream", handler.GetResourceStream, actor)
	e.GET("/api/character/:id/stream", handler.GetCharacterStream, actor)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	return server
}

func next(lines <-chan string, kind string, within time.Duration) (string, bool) {
	deadline := time.After(within)
	for {
		select {
		case line := <-lines:
			if strings.Contains(line, `"kind":"`+kind+`"`) {
				return line, true
			}
		case <-deadline:
			return "", false
		}
	}
}

func TestTheChatStreamCarriesAHiddenRollToTheDungeonMasterAlone(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	server := streamServer(t)
	dm := openStream(t, server, dungeonMaster, "/api/campaign/"+campaignID+"/stream")
	pip := openStream(t, server, player, "/api/campaign/"+campaignID+"/stream")

	_, hidden := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"roll","is_hidden":true,"formula":"1d20","dice":[3],"roll":3,"total":3}`, params, handler.PostChatEntry)
	hiddenID := id(t, hidden)
	if line, ok := next(dm, broker.KindChat, wait); !ok || !strings.Contains(line, hiddenID) {
		t.Fatalf("the dungeon master did not hear the hidden roll: %q", line)
	}
	if line, ok := next(pip, broker.KindChat, time.Second); ok {
		t.Fatalf("the player heard a hidden roll: %q", line)
	}

	_, open := call(t, player, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"Pip","kind":"message","body":"hello"}`, params, handler.PostChatEntry)
	openID := id(t, open)
	if line, ok := next(pip, broker.KindChat, wait); !ok || !strings.Contains(line, openID) || !strings.Contains(line, `"kind":"chat"`) {
		t.Fatalf("the player did not hear the open message: %q", line)
	}
	if line, ok := next(dm, broker.KindChat, wait); !ok || !strings.Contains(line, openID) {
		t.Fatalf("the dungeon master did not hear the open message: %q", line)
	}
}

func TestACampaignStreamIsRefusedAwayFromTheTable(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	server := streamServer(t)
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/campaign/"+campaignID+"/stream", nil)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Actor", player.String())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		t.Fatalf("a player away from the table opened the campaign stream")
	}
}

func getRefused(t *testing.T, server *httptest.Server, actor uuid.UUID, path string) bool {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Actor", actor.String())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream %s: %v", path, err)
	}
	res.Body.Close()
	return res.StatusCode != http.StatusOK
}

func TestAProfileStreamCarriesItsOwnersChangesAlone(t *testing.T) {
	requireBroker(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	server := streamServer(t)
	mine := openStream(t, server, dungeonMaster, "/api/profile/stream")
	theirs := openStream(t, server, player, "/api/profile/stream")
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/api/profile", `{"display_name":"Testy streams"}`, nil, handler.PutProfile); status != http.StatusOK {
		t.Fatalf("PutProfile: %d %+v", status, answer.Error)
	}
	if line, ok := next(mine, broker.KindProfile, wait); !ok || !strings.Contains(line, `"kind":"profile"`) || !strings.Contains(line, dungeonMaster.String()) {
		t.Fatalf("the owner did not hear their profile change: %q", line)
	}
	if line, ok := next(theirs, broker.KindProfile, time.Second); ok {
		t.Fatalf("another player heard the profile change: %q", line)
	}
}

func TestAResourceStreamCarriesLiveEditsToItsReaders(t *testing.T) {
	requireBroker(t)
	ensureProfile(t, player, "pip@quillborne.local")
	resourceID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Streamed draft"}`)
	params := map[string]string{"id": resourceID}
	server := streamServer(t)
	if !getRefused(t, server, player, "/api/resource/"+resourceID+"/stream") {
		t.Fatalf("a player opened the stream of a page not shared with them")
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d", status)
	}
	owner := openStream(t, server, dungeonMaster, "/api/resource/"+resourceID+"/stream")
	reader := openStream(t, server, player, "/api/resource/"+resourceID+"/stream")
	status, posted := call(t, dungeonMaster, http.MethodPost, "/", `{"body":"AQID"}`, params, handler.PostResourceUpdate)
	if status != http.StatusCreated {
		t.Fatalf("PostResourceUpdate: %d %+v", status, posted.Error)
	}
	updateID := id(t, posted)
	for name, lines := range map[string]<-chan string{"owner": owner, "reader": reader} {
		if line, ok := next(lines, broker.KindUpdate, wait); !ok || !strings.Contains(line, updateID) || !strings.Contains(line, `"kind":"update"`) {
			t.Fatalf("the %s did not hear the live edit: %q", name, line)
		}
	}
}

func TestACharacterStreamCarriesChangesToThoseWhoReadTheSheet(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, dungeonMaster, "Streamed Brann")
	params := map[string]string{"id": characterID}
	server := streamServer(t)
	if !getRefused(t, server, player, "/api/character/"+characterID+"/stream") {
		t.Fatalf("a player opened the stream of a private sheet")
	}
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	owner := openStream(t, server, dungeonMaster, "/api/character/"+characterID+"/stream")
	table := openStream(t, server, player, "/api/character/"+characterID+"/stream")
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"character":{"info":{"name":"Brann the Streamed"}},"revision":1}`, params, handler.PutCharacter); status != http.StatusOK {
		t.Fatalf("PutCharacter: %d %+v", status, answer.Error)
	}
	for name, lines := range map[string]<-chan string{"owner": owner, "seated player": table} {
		if line, ok := next(lines, broker.KindCharacter, wait); !ok || !strings.Contains(line, characterID) || !strings.Contains(line, `"kind":"character"`) {
			t.Fatalf("the %s did not hear the sheet change: %q", name, line)
		}
	}
}

func getPresent(t *testing.T, b *broker.Broker, topic string) []uuid.UUID {
	t.Helper()
	users, err := b.GetPresentUsers(context.Background(), topic)
	if err != nil {
		t.Fatalf("GetPresentUsers: %v", err)
	}
	return users
}

func TestAPlayerGoesOfflineOnlyWhenTheGraceRunsOutWithoutThem(t *testing.T) {
	b := newBroker(t)
	topic := broker.CampaignTopic(uuid.New())
	events := watchTopic(t, b, topic)
	ctx := context.Background()
	pip := uuid.New()

	if err := b.PostPresence(ctx, topic, pip); err != nil {
		t.Fatalf("PostPresence: %v", err)
	}
	if ev, ok := receive(t, events); !ok || ev.Kind != broker.KindPresence || ev.Op != broker.OpCreate || ev.ID != pip.String() {
		t.Fatalf("the table was not told Pip came online: %+v", ev)
	}
	b.DeletePresence(topic, pip)
	if err := b.PostPresence(ctx, topic, pip); err != nil {
		t.Fatalf("PostPresence: %v", err)
	}
	select {
	case delivery := <-events:
		t.Fatalf("a reload within the grace was told: %+v", delivery.Event)
	case <-time.After(time.Second):
	}
	if users := getPresent(t, b, topic); len(users) != 1 || users[0] != pip {
		t.Fatalf("Pip is not online through a reload: %v", users)
	}

	b.DeletePresence(topic, pip)
	if ev, ok := receiveWithin(events, 10*time.Second+wait); !ok || ev.Kind != broker.KindPresence || ev.Op != broker.OpDelete || ev.ID != pip.String() {
		t.Fatalf("the table was not told Pip went offline: %+v", ev)
	}
	if users := getPresent(t, b, topic); len(users) != 0 {
		t.Fatalf("Pip is still online after the grace: %v", users)
	}
}

func receiveWithin(events <-chan broker.Delivery, within time.Duration) (broker.Event, bool) {
	select {
	case delivery := <-events:
		return delivery.Event, true
	case <-time.After(within):
		return broker.Event{}, false
	}
}

func TestTwoInstancesShareWhoIsOnlineThroughPostgres(t *testing.T) {
	one, other := newBroker(t), newBroker(t)
	topic := broker.CampaignTopic(uuid.New())
	heardOne, heardOther := watchTopic(t, one, topic), watchTopic(t, other, topic)
	ctx := context.Background()
	pip := uuid.New()

	if err := one.PostPresence(ctx, topic, pip); err != nil {
		t.Fatalf("PostPresence: %v", err)
	}
	for name, events := range map[string]<-chan broker.Delivery{"the same instance": heardOne, "the other instance": heardOther} {
		if ev, ok := receive(t, events); !ok || ev.Op != broker.OpCreate || ev.ID != pip.String() {
			t.Fatalf("%s was not told Pip came online: %+v", name, ev)
		}
	}
	if users := getPresent(t, other, topic); len(users) != 1 || users[0] != pip {
		t.Fatalf("the other instance does not see Pip online: %v", users)
	}

	if err := other.PostPresence(ctx, topic, pip); err != nil {
		t.Fatalf("PostPresence: %v", err)
	}
	one.DeletePresence(topic, pip)
	if ev, ok := receiveWithin(heardOther, 10*time.Second); ok {
		t.Fatalf("Pip went offline while another instance still holds their stream: %+v", ev)
	}
	if users := getPresent(t, one, topic); len(users) != 1 || users[0] != pip {
		t.Fatalf("Pip is not online through the other instance: %v", users)
	}

	other.DeletePresence(topic, pip)
	for name, events := range map[string]<-chan broker.Delivery{"the same instance": heardOther, "the other instance": heardOne} {
		if ev, ok := receiveWithin(events, 10*time.Second+wait); !ok || ev.Op != broker.OpDelete || ev.ID != pip.String() {
			t.Fatalf("%s was not told Pip went offline: %+v", name, ev)
		}
	}
}

func TestACampaignStreamTellsOnlyTheTableWhoIsOnline(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	away := postCampaign(t)
	server := streamServer(t)
	if !getRefused(t, server, player, "/api/campaign/"+away+"/stream") {
		t.Fatalf("a player away from the table opened its stream and would learn who is online")
	}

	dm := openStream(t, server, dungeonMaster, "/api/campaign/"+campaignID+"/stream")
	if line, ok := next(dm, broker.KindPresence, wait); !ok || !strings.Contains(line, dungeonMaster.String()) || !strings.Contains(line, `"op":"create"`) {
		t.Fatalf("the dungeon master was not told they are online: %q", line)
	}
	pip := openStream(t, server, player, "/api/campaign/"+campaignID+"/stream")
	if line, ok := nextFrom(dm, broker.KindPresence, player, wait); !ok || !strings.Contains(line, `"op":"create"`) {
		t.Fatalf("the dungeon master was not told Pip came online: %q", line)
	}
	heard := map[string]bool{}
	for range 2 {
		line, ok := next(pip, broker.KindPresence, wait)
		var ev struct {
			ID string `json:"id"`
		}
		if ok && json.Unmarshal([]byte(line), &ev) == nil {
			heard[ev.ID] = true
		}
	}
	if !heard[dungeonMaster.String()] || !heard[player.String()] {
		t.Fatalf("Pip was not told who is at the table on connect: %v", heard)
	}
	drain(pip)
	drain(dm)

	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "user_id": player.String()}, handler.DeleteCampaignPlayer); status != http.StatusOK {
		t.Fatalf("DeleteCampaignPlayer: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"message","body":"farewell"}`, map[string]string{"id": campaignID}, handler.PostChatEntry); status != http.StatusCreated {
		t.Fatalf("PostChatEntry: %d %+v", status, answer.Error)
	}
	if line, ok := nextFrom(dm, broker.KindPresence, player, 10*time.Second+wait); !ok || !strings.Contains(line, `"op":"delete"`) {
		t.Fatalf("Pip still shows online after leaving the table: %q", line)
	}
	if line, ok := next(pip, broker.KindPresence, time.Second); ok {
		t.Fatalf("a player who left the table still hears who is online: %q", line)
	}
}

func getStreamID(t testing.TB, lines <-chan string) string {
	t.Helper()
	line, ok := next(lines, broker.KindStream, wait)
	var opened struct {
		Topic string `json:"topic"`
		ID    string `json:"id"`
	}
	if !ok || json.Unmarshal([]byte(line), &opened) != nil || !strings.HasPrefix(opened.Topic, "stream:") {
		t.Fatalf("the stream did not name itself: %q", line)
	}
	return opened.ID
}

func putStreamTopic(t testing.TB, actor uuid.UUID, streamID, topic string) int {
	t.Helper()
	status, _ := call(t, actor, http.MethodPut, "/api/stream/"+streamID+"/topic/"+topic, "", map[string]string{"id": streamID, "topic": topic}, handler.PutStreamTopic)
	return status
}

func TestAStreamFollowsACampaignTopicSentEncoded(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	topic := broker.CampaignTopic(uuid.MustParse(campaignID))
	e := handler.GetEcho(echo.Config{})
	handler.PutRoutes(e.Group("/api"), func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("user_id", uuid.MustParse(c.Request().Header.Get("X-Actor")))
			return next(c)
		}
	})
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	pip := openStream(t, server, player, "/api/stream")
	streamID := getStreamID(t, pip)

	req, _ := http.NewRequest(http.MethodPut, server.URL+"/api/stream/"+streamID+"/topic/campaign%3A"+campaignID, nil)
	req.Header.Set("X-Actor", player.String())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PutStreamTopic: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PutStreamTopic with the topic encoded: %d", res.StatusCode)
	}
	if line, ok := next(pip, broker.KindStream, wait); !ok || !strings.Contains(line, `"topic":"`+topic+`"`) || !strings.Contains(line, `"op":"create"`) {
		t.Fatalf("the stream did not follow %s: %q", topic, line)
	}
}

func TestOneStreamCarriesEveryTopicItsPlayerFollowsAndNoOther(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	away := postCampaign(t)
	topic := broker.CampaignTopic(uuid.MustParse(campaignID))
	server := streamServer(t)
	pip := openStream(t, server, player, "/api/stream")
	streamID := getStreamID(t, pip)

	if status := putStreamTopic(t, player, streamID, broker.CampaignTopic(uuid.MustParse(away))); status != http.StatusForbidden {
		t.Fatalf("a player followed a table they do not sit at: %d", status)
	}
	if status := putStreamTopic(t, dungeonMaster, streamID, topic); status != http.StatusOK {
		t.Fatalf("PutStreamTopic: %d", status)
	}
	if line, ok := next(pip, broker.KindStream, time.Second); ok {
		t.Fatalf("another player changed what Pip's stream follows: %q", line)
	}
	if status := putStreamTopic(t, player, streamID, topic); status != http.StatusOK {
		t.Fatalf("PutStreamTopic: %d", status)
	}
	if line, ok := next(pip, broker.KindStream, wait); !ok || !strings.Contains(line, topic) || !strings.Contains(line, `"op":"create"`) {
		t.Fatalf("the stream did not answer that it follows the table: %q", line)
	}
	if line, ok := next(pip, broker.KindPresence, wait); !ok || !strings.Contains(line, topic) {
		t.Fatalf("the stream did not tell who is online at the table: %q", line)
	}

	_, said := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"message","body":"one stream"}`, map[string]string{"id": campaignID}, handler.PostChatEntry)
	if line, ok := next(pip, broker.KindChat, wait); !ok || !strings.Contains(line, id(t, said)) || !strings.Contains(line, topic) {
		t.Fatalf("the stream did not carry the table's chat: %q", line)
	}
	call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+away+"/chat", `{"author_name":"DM","kind":"message","body":"elsewhere"}`, map[string]string{"id": away}, handler.PostChatEntry)
	if line, ok := next(pip, broker.KindChat, time.Second); ok {
		t.Fatalf("the stream carried a table it does not follow: %q", line)
	}

	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "user_id": player.String()}, handler.DeleteCampaignPlayer); status != http.StatusOK {
		t.Fatalf("DeleteCampaignPlayer: %d", status)
	}
	call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"message","body":"farewell"}`, map[string]string{"id": campaignID}, handler.PostChatEntry)
	if line, ok := next(pip, broker.KindStream, wait); !ok || !strings.Contains(line, topic) || !strings.Contains(line, `"op":"delete"`) {
		t.Fatalf("the stream did not tell Pip the table was closed to them: %q", line)
	}
	if line, ok := next(pip, broker.KindChat, time.Second); ok {
		t.Fatalf("a player who left the table still hears it: %q", line)
	}
}

const benchStreams = 8

func getCommits(b *testing.B) float64 {
	b.Helper()
	var commits float64
	if err := db.Instance().DB.NewRaw("SELECT xact_commit::float8 FROM pg_stat_database WHERE datname = current_database()").Scan(context.Background(), &commits); err != nil {
		b.Fatalf("read stats: %v", err)
	}
	return commits
}

func getConnections(b *testing.B) float64 {
	b.Helper()
	var held float64
	if err := db.Instance().DB.NewRaw("SELECT count(*)::float8 FROM pg_stat_activity WHERE datname = current_database()").Scan(context.Background(), &held); err != nil {
		b.Fatalf("read connections: %v", err)
	}
	return held
}

func BenchmarkACampaignEventReachesEveryStreamAtTheTable(b *testing.B) {
	requireBroker(b)
	campaignID := postCampaign(b)
	seatPlayer(b, campaignID)
	server := streamServer(b)
	path := "/api/campaign/" + campaignID + "/stream"

	var first, named time.Duration
	for range 5 {
		start := time.Now()
		lines := openStream(b, server, dungeonMaster, path)
		if _, ok := next(lines, broker.KindPresence, wait); !ok {
			b.Fatalf("no first event")
		}
		first += time.Since(start)
		start = time.Now()
		getStreamID(b, openStream(b, server, dungeonMaster, "/api/stream"))
		named += time.Since(start)
	}

	streams := make([]<-chan string, 0, benchStreams)
	for i := range benchStreams {
		actor := dungeonMaster
		if i%2 == 1 {
			actor = player
		}
		streams = append(streams, openStream(b, server, actor, path))
	}
	_, made := call(b, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"message","body":"bench"}`, map[string]string{"id": campaignID}, handler.PostChatEntry)
	entryID := id(b, made)
	for _, lines := range streams {
		if _, ok := next(lines, broker.KindChat, wait); !ok {
			b.Fatalf("a stream did not hear the first message")
		}
	}
	held := getConnections(b)
	time.Sleep(11 * time.Second)
	before := getCommits(b)

	b.ResetTimer()
	for range b.N {
		broker.Post(context.Background(), broker.CampaignTopic(uuid.MustParse(campaignID)), broker.KindChat, entryID, broker.OpUpdate)
		for _, lines := range streams {
			if _, ok := next(lines, broker.KindChat, wait); !ok {
				b.Fatalf("a stream did not hear the event")
			}
		}
	}
	b.StopTimer()
	time.Sleep(11 * time.Second)
	after := getCommits(b)
	b.ReportMetric((after-before-1)/float64(b.N), "queries/event")
	b.ReportMetric(held, "pg-connections")
	b.ReportMetric(float64(first.Microseconds())/5000, "ms-to-first-event")
	b.ReportMetric(float64(named.Microseconds())/5000, "ms-to-stream-id")
}

func nextFrom(lines <-chan string, kind string, user uuid.UUID, within time.Duration) (string, bool) {
	deadline := time.Now().Add(within)
	for {
		line, ok := next(lines, kind, time.Until(deadline))
		if !ok || strings.Contains(line, user.String()) {
			return line, ok
		}
	}
}

func drain(lines <-chan string) {
	for {
		select {
		case <-lines:
		case <-time.After(500 * time.Millisecond):
			return
		}
	}
}

func TestTheMapStreamCarriesAGuardedMarkToItsGuardAlone(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	guardID := postCampaignGuard(t, campaignID, "Scouts")
	server := streamServer(t)
	dm := openStream(t, server, dungeonMaster, "/api/campaign/"+campaignID+"/stream")
	pip := openStream(t, server, player, "/api/campaign/"+campaignID+"/stream")

	pinID := postMapMark(t, campaignID, mapID, `{"kind":"pin","title":"The watchtower","fields":`+pinField+`,"guard_id":"`+guardID+`"}`)
	if line, ok := nextFrom(dm, broker.KindMap, uuid.MustParse(pinID), wait); !ok {
		t.Fatalf("the dungeon master did not hear the guarded pin: %q", line)
	}
	if line, ok := nextFrom(pip, broker.KindMap, uuid.MustParse(pinID), time.Second); ok {
		t.Fatalf("a seated player without the guard heard the pin: %q", line)
	}

	areaID := postMapMark(t, campaignID, mapID, openArea)
	if line, ok := nextFrom(pip, broker.KindMap, uuid.MustParse(areaID), wait); !ok {
		t.Fatalf("a seated player did not hear the open area of a shown map: %q", line)
	}

	grantGuard(t, guardID, player)
	if status, answer := putMapMark(t, dungeonMaster, campaignID, mapID, pinID, `{"title":"The burnt watchtower"}`); status != http.StatusOK {
		t.Fatalf("PutCampaignMapMark: %d %+v", status, answer.Error)
	}
	if line, ok := nextFrom(pip, broker.KindMap, uuid.MustParse(pinID), wait); !ok {
		t.Fatalf("a holder of the guard did not hear the pin change: %q", line)
	}
}

func openCampaignStream(t testing.TB, server *httptest.Server, actor uuid.UUID, campaignID string) <-chan string {
	t.Helper()
	lines := openStream(t, server, actor, "/api/campaign/"+campaignID+"/stream")
	if line, ok := next(lines, broker.KindPresence, wait); !ok {
		t.Fatalf("the campaign stream of %s did not follow the table: %q", actor, line)
	}
	return lines
}

func getEvent(t testing.TB, line string) broker.Event {
	t.Helper()
	var ev broker.Event
	if err := json.Unmarshal([]byte(line), &ev); err != nil {
		t.Fatalf("not an event: %q", line)
	}
	return ev
}

func wantCampaignEvent(t *testing.T, who string, lines <-chan string, kind, op, campaignID, unnamed string) {
	t.Helper()
	line, ok := next(lines, kind, wait)
	if !ok {
		t.Fatalf("%s heard no %s event", who, kind)
	}
	if ev := getEvent(t, line); ev.ID != campaignID || ev.Op != op {
		t.Fatalf("%s heard a %s event that does not name the campaign with %s: %q", who, kind, op, line)
	}
	if strings.Contains(line, unnamed) {
		t.Fatalf("%s heard a %s event that names %s: %q", who, kind, unnamed, line)
	}
	if again, ok := next(lines, kind, 500*time.Millisecond); ok {
		t.Fatalf("%s heard a second %s event: %q", who, kind, again)
	}
}

func TestHidingAMapTellsTheTableToDropItAndAHiddenMapIsNeverHeard(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}
	server := streamServer(t)
	dm := openCampaignStream(t, server, dungeonMaster, campaignID)
	pip := openCampaignStream(t, server, player, campaignID)
	putMap := func(body string) {
		t.Helper()
		if status, answer := call(t, dungeonMaster, http.MethodPut, "/", body, mapParams, handler.PutMap); status != http.StatusOK {
			t.Fatalf("PutMap %s: %d %+v", body, status, answer.Error)
		}
	}

	putMap(`{"is_visible":false}`)
	wantCampaignEvent(t, "a seated player told the map was hidden", pip, broker.KindMap, broker.OpUpdate, campaignID, mapID)
	wantCampaignEvent(t, "the dungeon master told the map was hidden", dm, broker.KindMap, broker.OpUpdate, campaignID, mapID)

	for _, body := range []string{`{"is_visible":false}`, `{"title":"The hidden vale"}`} {
		putMap(body)
		if line, ok := nextFrom(dm, broker.KindMap, uuid.MustParse(mapID), wait); !ok || !strings.Contains(line, `"op":"`+broker.OpUpdate+`"`) {
			t.Fatalf("the dungeon master did not hear %s on the hidden map: %q", body, line)
		}
		if line, ok := next(pip, broker.KindMap, time.Second); ok {
			t.Fatalf("a seated player heard %s on a hidden map: %q", body, line)
		}
	}

	putMap(`{"is_visible":true}`)
	if line, ok := next(pip, broker.KindMap, wait); !ok || getEvent(t, line).ID != mapID || getEvent(t, line).Op != broker.OpUpdate {
		t.Fatalf("a seated player did not hear the map shown again by its id: %q", line)
	}
}

func TestHidingAChatEntryTellsTheTableToDropItAndShowingItNamesIt(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	entryID := postChatEntry(t, dungeonMaster, campaignID, `{"author_name":"DM","kind":"message","body":"The door creaks"}`)
	server := streamServer(t)
	dm := openCampaignStream(t, server, dungeonMaster, campaignID)
	pip := openCampaignStream(t, server, player, campaignID)
	put := func(body string) {
		t.Helper()
		if status := putChatEntry(t, dungeonMaster, campaignID, entryID, body); status != http.StatusOK {
			t.Fatalf("PutChatEntry %s: %d", body, status)
		}
	}

	put(`{"is_hidden":true}`)
	wantCampaignEvent(t, "a seated player told the entry was hidden", pip, broker.KindChat, broker.OpUpdate, campaignID, entryID)
	wantCampaignEvent(t, "the dungeon master told the entry was hidden", dm, broker.KindChat, broker.OpUpdate, campaignID, entryID)

	put(`{"body":"The door creaks open"}`)
	if line, ok := next(dm, broker.KindChat, wait); !ok || getEvent(t, line).ID != entryID || getEvent(t, line).Op != broker.OpUpdate {
		t.Fatalf("the dungeon master did not hear the hidden entry's edit by its id: %q", line)
	}
	if line, ok := next(pip, broker.KindChat, time.Second); ok {
		t.Fatalf("a seated player heard an edit of a hidden entry: %q", line)
	}

	put(`{"is_hidden":false}`)
	if line, ok := next(pip, broker.KindChat, wait); !ok || getEvent(t, line).ID != entryID || getEvent(t, line).Op != broker.OpUpdate {
		t.Fatalf("a seated player did not hear the entry shown by its id: %q", line)
	}
}

func TestADeleteNamesTheCampaignSoAPlayerNeverSeesTheIdOfARowTheyCouldNotRead(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	mapID := postMap(t, campaignID, `{"title":"The undercroft"}`)
	_, rolled := call(t, dungeonMaster, http.MethodPost, "/", `{"author_name":"DM","kind":"roll","is_hidden":true,"formula":"1d20","dice":[3],"roll":3,"total":3}`, params, handler.PostChatEntry)
	rollID := id(t, rolled)
	status, made := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"Ambush"}`, params, handler.PostEncounter)
	if status != http.StatusCreated {
		t.Fatalf("PostEncounter: %d %+v", status, made.Error)
	}
	encounterID := id(t, made)
	if getMarkRead(t, player, mapID) {
		t.Fatalf("a seated player reads a map posted hidden")
	}
	if _, chat := call(t, player, http.MethodGet, "/", "", params, handler.GetChatEntries); listed(t, chat, rollID) {
		t.Fatalf("a seated player reads a hidden roll")
	}
	if _, encounters := call(t, player, http.MethodGet, "/", "", params, handler.GetEncounters); listed(t, encounters, encounterID) {
		t.Fatalf("a seated player reads an encounter that was not shared")
	}
	server := streamServer(t)
	dm := openCampaignStream(t, server, dungeonMaster, campaignID)
	pip := openCampaignStream(t, server, player, campaignID)

	for _, row := range []struct {
		kind, id string
		params   map[string]string
		run      echo.HandlerFunc
	}{
		{broker.KindMap, mapID, map[string]string{"id": campaignID, "map_id": mapID}, handler.DeleteMap},
		{broker.KindChat, rollID, map[string]string{"id": campaignID, "entry_id": rollID}, handler.DeleteChatEntry},
		{broker.KindEncounter, encounterID, map[string]string{"id": campaignID, "encounter_id": encounterID}, handler.DeleteEncounter},
	} {
		if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", "", row.params, row.run); status != http.StatusOK {
			t.Fatalf("deleting the %s: %d %+v", row.kind, status, answer.Error)
		}
		wantCampaignEvent(t, "a seated player told of the deleted "+row.kind, pip, row.kind, broker.OpDelete, campaignID, row.id)
		wantCampaignEvent(t, "the dungeon master told of the deleted "+row.kind, dm, row.kind, broker.OpDelete, campaignID, row.id)
	}
}

func TestAnEventNamingADeletedRowReachesNoStream(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	server := streamServer(t)
	dm := openCampaignStream(t, server, dungeonMaster, campaignID)
	pip := openCampaignStream(t, server, player, campaignID)
	if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "map_id": mapID}, handler.DeleteMap); status != http.StatusOK {
		t.Fatalf("DeleteMap: %d %+v", status, answer.Error)
	}
	drain(dm)
	drain(pip)

	broker.Post(context.Background(), broker.CampaignTopic(uuid.MustParse(campaignID)), broker.KindMap, mapID, broker.OpUpdate)
	if line, ok := next(dm, broker.KindMap, time.Second); ok {
		t.Fatalf("the dungeon master heard an event on a deleted map: %q", line)
	}
	if line, ok := next(pip, broker.KindMap, time.Second); ok {
		t.Fatalf("a seated player heard an event on a deleted map: %q", line)
	}
}

func TestACharacterLeavingACampaignTellsTheOtherPlayersWithoutNamingIt(t *testing.T) {
	requireBroker(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	testysID := postCharacter(t, dungeonMaster, "Tobrin")
	pipsID := postCharacter(t, player, "Ember")
	postCampaignCharacter(t, dungeonMaster, campaignID, testysID)
	postCampaignCharacter(t, player, campaignID, pipsID)
	server := streamServer(t)
	dm := openCampaignStream(t, server, dungeonMaster, campaignID)
	pip := openCampaignStream(t, server, player, campaignID)

	if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "character_id": testysID}, handler.DeleteCampaignCharacter); status != http.StatusOK {
		t.Fatalf("DeleteCampaignCharacter: %d %+v", status, answer.Error)
	}
	wantCampaignEvent(t, "a seated player told another player's character left", pip, broker.KindCharacter, broker.OpUpdate, campaignID, testysID)
	drain(dm)

	if status, answer := call(t, player, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "character_id": pipsID}, handler.DeleteCampaignCharacter); status != http.StatusOK {
		t.Fatalf("DeleteCampaignCharacter: %d %+v", status, answer.Error)
	}
	wantCampaignEvent(t, "the dungeon master told a player's character left", dm, broker.KindCharacter, broker.OpUpdate, campaignID, pipsID)
}

func TestACharacterMovingTellsTheTableItLeftWithoutNamingItAndNamesItToTheTableItJoins(t *testing.T) {
	requireBroker(t)
	left := postCampaign(t)
	seatPlayer(t, left)
	joined := postCampaign(t)
	seatPlayer(t, joined)
	away := postCampaign(t)
	characterID := postCharacter(t, dungeonMaster, "Tobrin")
	postCampaignCharacter(t, dungeonMaster, left, characterID)
	server := streamServer(t)
	pipLeft := openCampaignStream(t, server, player, left)
	pipJoined := openCampaignStream(t, server, player, joined)

	postCampaignCharacter(t, dungeonMaster, joined, characterID)
	wantCampaignEvent(t, "a seated player at the table the character left", pipLeft, broker.KindCharacter, broker.OpUpdate, left, characterID)
	if line, ok := next(pipJoined, broker.KindCharacter, wait); !ok || getEvent(t, line).ID != characterID {
		t.Fatalf("a seated player at the table the character joined did not hear it by its id: %q", line)
	}

	postCampaignCharacter(t, dungeonMaster, away, characterID)
	drain(pipJoined)
	watch := broker.Instance().Get(player)
	watch.Put(broker.CampaignTopic(uuid.MustParse(away)))
	t.Cleanup(watch.Close)
	postCampaignCharacter(t, dungeonMaster, joined, characterID)
	if line, ok := next(pipJoined, broker.KindCharacter, wait); !ok || getEvent(t, line).ID != characterID {
		t.Fatalf("a seated player at the table the character joined did not hear it by its id: %q", line)
	}
	select {
	case delivery := <-watch.GetDeliveries():
		if !delivery.Refused {
			t.Fatalf("a player not seated at the table the character left heard it: %+v", delivery.Event)
		}
	case <-time.After(time.Second):
	}
}
