package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/SlyOtis/quillborne/internal/qubo"
	"github.com/SlyOtis/quillborne/internal/state"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/cli"
	"github.com/nimling/nimbody/v2/mcp"
	nstate "github.com/nimling/nimbody/v2/state"
	"github.com/nimling/nimbody/v2/stream"
)

func TestTheEmbeddedStateDocumentIsTheDefinitions(t *testing.T) {
	document := state.GetDocument("")
	body, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	body = append(body, '\n')
	if bytes.Equal(body, qubo.StateDocument) {
		return
	}
	path := filepath.Join("..", "..", "internal", "qubo", "state.json")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("%s did not match the state definitions and is rewritten from them; rebuild and commit it", path)
}

func TestEveryStateGroupIsATableAndEveryRefIsAGroup(t *testing.T) {
	document := state.GetDocument("")
	names := map[string]bool{}
	for _, group := range document.Groups {
		names[group.Name] = true
	}
	if len(names) != 19 {
		t.Fatalf("state carries %d groups, not 19", len(names))
	}
	for _, group := range document.Groups {
		for field, target := range group.Refs {
			if !names[target] {
				t.Fatalf("%s.%s refers to %s, which is no group", group.Name, field, target)
			}
		}
		for _, dependency := range group.DependsOn {
			if !names[dependency] {
				t.Fatalf("%s depends on %s, which is no group", group.Name, dependency)
			}
		}
	}
}

type stateServer struct {
	t   *testing.T
	url string
}

func requireStateServer(t *testing.T, actor uuid.UUID) stateServer {
	t.Helper()
	requireStack(t)
	e := echo.New()
	access := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			ctx.Set("user_id", actor)
			return next(ctx)
		}
	}
	if err := state.Register(e, access, "test", nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	return stateServer{t: t, url: server.URL}
}

func (s stateServer) post(path, contentType string, body []byte) (int, []byte) {
	s.t.Helper()
	return s.send(http.MethodPost, path, contentType, body)
}

func (s stateServer) send(method, path, contentType string, body []byte) (int, []byte) {
	s.t.Helper()
	req, err := http.NewRequest(method, s.url+path, bytes.NewReader(body))
	if err != nil {
		s.t.Fatalf("%s %s: %v", method, path, err)
	}
	req.Header.Set(echo.HeaderContentType, contentType)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

func (s stateServer) openImportSession() string {
	s.t.Helper()
	status, out := s.post("/api/state/import/session", echo.MIMEApplicationJSON, []byte("{}"))
	if status != http.StatusCreated {
		s.t.Fatalf("opening an import session answered %d: %s", status, out)
	}
	var wrapped struct {
		Data nstate.Session `json:"data"`
	}
	if err := json.Unmarshal(out, &wrapped); err != nil || wrapped.Data.ID == "" {
		s.t.Fatalf("the import session answered no id: %s", out)
	}
	return wrapped.Data.ID
}

func (s stateServer) putImportPart(session string, number int, lines ...string) {
	s.t.Helper()
	status, out := s.send(http.MethodPut, fmt.Sprintf("/api/state/import/session/%s/part/%d", session, number), nstate.MIMENDJSON, []byte(strings.Join(lines, "\n")))
	if status != http.StatusOK {
		s.t.Fatalf("part %d answered %d: %s", number, status, out)
	}
	var wrapped struct {
		Data nstate.Part `json:"data"`
	}
	if err := json.Unmarshal(out, &wrapped); err != nil || wrapped.Data.Lines != len(lines) {
		s.t.Fatalf("part %d took %d of %d lines: %s", number, wrapped.Data.Lines, len(lines), out)
	}
}

func (s stateServer) importLines(lines ...string) nstate.ImportResponse {
	s.t.Helper()
	body := strings.Join(append([]string{`{"format": "2", "service": "quillborne"}`}, lines...), "\n")
	status, out := s.post("/api/state/import", nstate.MIMENDJSON, []byte(body))
	if status != http.StatusOK {
		s.t.Fatalf("import answered %d: %s", status, out)
	}
	var wrapped struct {
		Data nstate.ImportResponse `json:"data"`
	}
	if err := json.Unmarshal(out, &wrapped); err != nil {
		s.t.Fatalf("import: %v: %s", err, out)
	}
	return wrapped.Data
}

func (s stateServer) export(targets ...string) []nstate.Line {
	s.t.Helper()
	body := map[string]any{}
	if len(targets) > 0 {
		list := make([]map[string]any, 0, len(targets))
		for _, target := range targets {
			list = append(list, map[string]any{"group": target})
		}
		body["targets"] = list
	}
	raw, _ := json.Marshal(body)
	status, out := s.post("/api/state/export", echo.MIMEApplicationJSON, raw)
	if status != http.StatusOK {
		s.t.Fatalf("export answered %d: %s", status, out)
	}
	file, err := nstate.Read(bytes.NewReader(out))
	if err != nil {
		s.t.Fatalf("export: %v", err)
	}
	return file.Records
}

func TestTheStateImportUpsertsByKeyAndTheExportAnswersIt(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-test-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"State Test","description":"An import","is_active":true,"player_ids":["` + player.String() + `"]}}`
	character := `{"group":"character","key":"` + key + `-pc","data":{"user_id":"` + player.String() + `","character":{"info":{"name":"Imported"}},"metadata":{"name":"Imported"},"is_public":false},"refs":{"owner_id":"` + key + `"}}`
	first := server.importLines(campaign, character)
	if first.Counts[nstate.OutcomeCreated] != 2 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, character)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	var campaignID string
	for _, line := range server.export(state.GroupCampaign) {
		if line.Key == key {
			campaignID = line.ID
			if players, _ := line.Data["player_ids"].([]any); len(players) != 1 || players[0] != player.String() {
				t.Fatalf("the player is not seated: %v", line.Data["player_ids"])
			}
		}
	}
	if campaignID == "" {
		t.Fatalf("the campaign %s is not in the export", key)
	}
	for _, line := range server.export(state.GroupCharacter) {
		if line.Key != key+"-pc" {
			continue
		}
		if line.Refs["owner_id"] != key {
			t.Fatalf("the character is not at the table: %v", line.Refs)
		}
		if line.Data["user_id"] != player.String() {
			t.Fatalf("the character belongs to %v, not the player", line.Data["user_id"])
		}
		return
	}
	t.Fatalf("the character %s-pc is not in the export", key)
}

func TestAnImportedAttachmentIsMadeByItsPlayerAndWithoutOneByTheCaller(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	key := "state-attach-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + player.String() + `","name":"Attach Test","description":"","is_active":true,"player_ids":["` + dungeonMaster.String() + `"]}}`
	asset := `{"group":"asset","key":"` + key + `-note","data":{"uploaded_by":"` + player.String() + `","name":"Notes","mime_type":"application/vnd.mar.document+json","index":0,"document":{"blocks":[]}},"refs":{"owner_id":"` + key + `"}}`
	unnamed := `{"group":"object_asset","key":"` + key + `-unnamed","data":{"object_type":"public.campaign","object_id":"` + key + `","user_id":""},"refs":{"asset_id":"` + key + `-note"}}`
	attached := `{"group":"object_asset","key":"` + key + `-link","data":{"object_type":"public.campaign","object_id":"` + key + `","user_id":"` + player.String() + `"},"refs":{"asset_id":"` + key + `-note"}}`
	answer := server.importLines(campaign, asset, unnamed, attached)
	outcomes := map[string]nstate.Result{}
	for _, result := range answer.Results {
		outcomes[result.Key] = result
	}
	if outcomes[key].Outcome != nstate.OutcomeCreated || outcomes[key+"-note"].Outcome != nstate.OutcomeCreated {
		t.Fatalf("the campaign and its asset were not created: %+v", answer)
	}
	if refused := outcomes[key+"-unnamed"]; refused.Outcome != nstate.OutcomeRefused || !strings.Contains(refused.Error, "Forbidden") {
		t.Fatalf("an attachment with no player was not refused as the caller who cannot write the campaign: %+v", refused)
	}
	link := outcomes[key+"-link"]
	if link.Outcome != nstate.OutcomeCreated {
		t.Fatalf("the attachment was not made as the player who attached it: %+v", link)
	}
	target := "/api/asset/object?object_type=public.campaign&object_id=" + outcomes[key].ID
	if status, listing := call(t, player, http.MethodGet, target, "", nil, handler.GetObjectAssets); status != http.StatusOK || !listed(t, listing, link.ID) {
		t.Fatalf("the campaign does not list the attached asset: %d", status)
	}
	for _, line := range requireStateServer(t, player).export(state.GroupObjectAsset) {
		if line.Key == key+"-unnamed" {
			t.Fatalf("the refused attachment was exported")
		}
		if line.Key != key+"-link" {
			continue
		}
		if line.Data["user_id"] != player.String() {
			t.Fatalf("the attachment exports %v as its player, not the dungeon master", line.Data["user_id"])
		}
		return
	}
	t.Fatalf("the attachment %s-link is not in the export", key)
}

func TestAnImportInPartsCommitsOnceAsOneImport(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-parts-" + uuid.NewString()[:8]
	session := server.openImportSession()
	server.putImportPart(session, 2, `{"group":"character","key":"`+key+`-pc","data":{"user_id":"`+player.String()+`","character":{"info":{"name":"Staged"}},"metadata":{"name":"Staged"},"is_public":false},"refs":{"owner_id":"`+key+`"}}`)
	server.putImportPart(session, 1, `{"format": "2", "service": "quillborne"}`, `{"group":"campaign","key":"`+key+`","data":{"dm_id":"`+dungeonMaster.String()+`","name":"Staged","description":"An import in parts","is_active":true,"player_ids":["`+player.String()+`"]}}`)
	commit := "/api/state/import/session/" + session + "/commit"
	status, out := server.post(commit, echo.MIMEApplicationJSON, []byte("{}"))
	if status != http.StatusOK {
		t.Fatalf("the commit answered %d: %s", status, out)
	}
	var wrapped struct {
		Data nstate.ImportResponse `json:"data"`
	}
	if err := json.Unmarshal(out, &wrapped); err != nil {
		t.Fatalf("commit: %v: %s", err, out)
	}
	if wrapped.Data.Counts[nstate.OutcomeCreated] != 2 || wrapped.Data.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("the commit did not create both records: %+v", wrapped.Data)
	}
	found := false
	for _, line := range server.export(state.GroupCharacter) {
		if line.Key == key+"-pc" && line.Refs["owner_id"] == key {
			found = true
		}
	}
	if !found {
		t.Fatalf("the character %s-pc from part 2 is not at the table of part 1", key)
	}
	if status, out := server.post(commit, echo.MIMEApplicationJSON, []byte("{}")); status != http.StatusNotFound {
		t.Fatalf("a committed session committed again: %d %s", status, out)
	}
}

func TestADroppedImportSessionCommitsNothing(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-dropped-" + uuid.NewString()[:8]
	session := server.openImportSession()
	server.putImportPart(session, 1, `{"format": "2", "service": "quillborne"}`, `{"group":"campaign","key":"`+key+`","data":{"dm_id":"`+dungeonMaster.String()+`","name":"Dropped","description":"","is_active":true,"player_ids":[]}}`)
	if status, out := server.send(http.MethodDelete, "/api/state/import/session/"+session, echo.MIMEApplicationJSON, nil); status != http.StatusOK {
		t.Fatalf("dropping the session answered %d: %s", status, out)
	}
	if status, out := server.post("/api/state/import/session/"+session+"/commit", echo.MIMEApplicationJSON, []byte("{}")); status != http.StatusNotFound {
		t.Fatalf("a dropped session committed: %d %s", status, out)
	}
	for _, line := range server.export(state.GroupCampaign) {
		if line.Key == key {
			t.Fatalf("the campaign %s of a dropped session is at the table", key)
		}
	}
}

func TestAPlayerExportsOnlyWhatTheirClaimsBind(t *testing.T) {
	asMaster := requireStateServer(t, dungeonMaster)
	key := "state-hidden-" + uuid.NewString()[:8]
	asMaster.importLines(`{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Hidden","description":"","is_active":true,"player_ids":[]}}`)
	asPlayer := requireStateServer(t, player)
	for _, line := range asPlayer.export(state.GroupCampaign) {
		if line.Key == key {
			t.Fatalf("a player who is not seated exports the campaign")
		}
	}
}

func TestAnImportedCharacterAddsTheImportedSpellByItsKey(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-spell-" + uuid.NewString()[:8]
	spell := `{"group":"spell","key":"` + key + `","data":{"user_id":"` + dungeonMaster.String() + `","name":"Imported Spark","level":0,"components":["V"],"tags":[],"classes":["Sorcerer"]}}`
	character := `{"group":"character","key":"` + key + `-pc","data":{"user_id":"` + dungeonMaster.String() + `","character":{"info":{"name":"Caster"},"spells":[{"spell_id":"` + key + `"}]},"metadata":{"name":"Caster"},"is_public":false}}`
	first := server.importLines(character, spell)
	if first.Counts[nstate.OutcomeCreated] != 2 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(character, spell)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	var spellID string
	for _, line := range server.export(state.GroupSpell) {
		if line.Key == key {
			spellID = line.ID
		}
	}
	if spellID == "" {
		t.Fatalf("the spell %s is not in the export", key)
	}
	for _, line := range server.export(state.GroupCharacter) {
		if line.Key != key+"-pc" {
			continue
		}
		sheet, _ := line.Data["character"].(map[string]any)
		spells, _ := sheet["spells"].([]any)
		if len(spells) != 1 {
			t.Fatalf("the character carries no spell: %v", sheet["spells"])
		}
		if entry, _ := spells[0].(map[string]any); entry["spell_id"] != spellID {
			t.Fatalf("the character's spell is %v, not the imported spell %s", entry["spell_id"], spellID)
		}
		return
	}
	t.Fatalf("the character %s-pc is not in the export", key)
}

func TestABestiaryMonsterAndTheFightThatMetItImportIntoTheirCampaign(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-bestiary-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Bestiary Test","description":"","is_active":true,"player_ids":["` + player.String() + `"]}}`
	monster := `{"group":"monster","key":"` + key + `-wight","data":{"user_id":"` + dungeonMaster.String() + `","is_public":false,"system":"dnd5e","name":"Barrow Wight","size":"medium","type":"undead","alignment":"neutral-evil","challenge":3},"refs":{"owner_id":"` + key + `"}}`
	encounter := `{"group":"encounter","key":"` + key + `-fight","data":{"user_id":"` + dungeonMaster.String() + `","title":"The barrow","round":1,"turn":0,"is_active":false,"share_users":[],"share_campaigns":[],"combatants":[{"id":"wight","kind":"monster","monster_id":"` + key + `-wight"},{"id":"goblin","kind":"monster","monster_slug":"goblin"}]},"refs":{"owner_id":"` + key + `"}}`
	first := server.importLines(campaign, monster, encounter)
	if first.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, monster, encounter)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	var monsterID string
	for _, line := range server.export(state.GroupMonster) {
		if line.Key != key+"-wight" {
			continue
		}
		if line.Refs["owner_id"] != key {
			t.Fatalf("the monster is not in the campaign's bestiary: %v", line.Refs)
		}
		monsterID = line.ID
	}
	if monsterID == "" {
		t.Fatalf("the monster %s-wight is not in the export", key)
	}
	for _, line := range server.export(state.GroupEncounter) {
		if line.Key != key+"-fight" {
			continue
		}
		combatants, _ := line.Data["combatants"].([]any)
		if len(combatants) != 2 {
			t.Fatalf("the encounter carries %v", line.Data["combatants"])
		}
		met, _ := combatants[0].(map[string]any)
		shipped, _ := combatants[1].(map[string]any)
		if met["monster_id"] != monsterID {
			t.Fatalf("the combatant's monster_id is %v, not the monster %s", met["monster_id"], monsterID)
		}
		if shipped["monster_slug"] != "goblin" {
			t.Fatalf("the shipped monster's slug became %v", shipped["monster_slug"])
		}
		return
	}
	t.Fatalf("the encounter %s-fight is not in the export", key)
}

func TestTheStashImportUpsertsByKeyAndAPlayerAwayFromTheTableExportsNone(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-stash-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Stash Test","description":"","is_active":true,"player_ids":[]}}`
	page := `{"group":"resource","key":"` + key + `-ring","data":{"kind":"items","user_id":"` + dungeonMaster.String() + `","name":"Plain Iron Ring","description":"","share_users":[],"share_campaigns":[],"fields":{"category":"ring"}},"refs":{"owner_id":"` + key + `"}}`
	stash := `{"group":"stash","key":"` + key + `-stash","data":{"user_id":"` + dungeonMaster.String() + `","coin":{"gp":120,"sp":35},"items":[{"id":"ring","title":"Plain Iron Ring","type":"ring","quantity":1,"unidentified":true,"origin":{"source":"homebrew","id":"` + key + `-ring"}}]},"refs":{"owner_id":"` + key + `"}}`
	first := server.importLines(campaign, page, stash)
	if first.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, page, stash)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	var pageID string
	for _, line := range server.export(state.GroupResource) {
		if line.Key == key+"-ring" {
			pageID = line.ID
		}
	}
	found := false
	for _, line := range server.export(state.GroupStash) {
		if line.Key != key+"-stash" {
			continue
		}
		found = true
		if line.Refs["owner_id"] != key {
			t.Fatalf("the stash is not the campaign's: %v", line.Refs)
		}
		coin, _ := line.Data["coin"].(map[string]any)
		items, _ := line.Data["items"].([]any)
		if fmt.Sprint(coin["gp"]) != "120" || len(items) != 1 {
			t.Fatalf("the stash does not hold what was imported: %v", line.Data)
		}
		origin, _ := items[0].(map[string]any)["origin"].(map[string]any)
		if pageID == "" || origin["id"] != pageID {
			t.Fatalf("the ring's origin is %v, not the imported page %s", origin["id"], pageID)
		}
	}
	if !found {
		t.Fatalf("the stash %s-stash is not in the export", key)
	}
	asPlayer := requireStateServer(t, player)
	for _, line := range asPlayer.export(state.GroupStash) {
		if line.Key == key+"-stash" {
			t.Fatalf("a player who is not seated exports the stash")
		}
	}
}

func TestAnImportSessionAnswersOnlyThePlayerWhoOpenedIt(t *testing.T) {
	requireStack(t)
	e := echo.New()
	access := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			actor, err := uuid.Parse(ctx.Request().Header.Get("Test-Actor-ID"))
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "no actor")
			}
			ctx.Set("user_id", actor)
			return next(ctx)
		}
	}
	if err := state.Register(e, access, "test", nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	sendAs := func(actor uuid.UUID, method, path, contentType string, body []byte) (int, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		req.Header.Set("Test-Actor-ID", actor.String())
		req.Header.Set(echo.HeaderContentType, contentType)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer res.Body.Close()
		out, _ := io.ReadAll(res.Body)
		return res.StatusCode, out
	}

	status, out := sendAs(dungeonMaster, http.MethodPost, "/api/state/import/session", echo.MIMEApplicationJSON, []byte("{}"))
	if status != http.StatusCreated {
		t.Fatalf("opening an import session answered %d: %s", status, out)
	}
	var opened struct {
		Data nstate.Session `json:"data"`
	}
	if err := json.Unmarshal(out, &opened); err != nil || opened.Data.ID == "" {
		t.Fatalf("the import session answered no id: %s", out)
	}
	path := "/api/state/import/session/" + opened.Data.ID
	key := "state-opener-" + uuid.NewString()[:8]
	header := `{"format": "2", "service": "quillborne"}`
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Opened","description":"","is_active":true,"player_ids":[]}}`
	if status, out := sendAs(dungeonMaster, http.MethodPut, path+"/part/1", nstate.MIMENDJSON, []byte(header+"\n"+campaign)); status != http.StatusOK {
		t.Fatalf("the opener's part answered %d: %s", status, out)
	}

	stranger := `{"group":"campaign","key":"` + key + `-pip","data":{"dm_id":"` + player.String() + `","name":"Slipped in","description":"","is_active":true,"player_ids":[]}}`
	if status, out := sendAs(player, http.MethodPut, path+"/part/2", nstate.MIMENDJSON, []byte(stranger)); status != http.StatusNotFound {
		t.Fatalf("another player's part answered %d: %s", status, out)
	}
	if status, out := sendAs(player, http.MethodPost, path+"/commit", echo.MIMEApplicationJSON, []byte("{}")); status != http.StatusNotFound {
		t.Fatalf("another player's commit answered %d: %s", status, out)
	}
	if status, out := sendAs(player, http.MethodDelete, path, echo.MIMEApplicationJSON, nil); status != http.StatusNotFound {
		t.Fatalf("another player's drop answered %d: %s", status, out)
	}

	status, out = sendAs(dungeonMaster, http.MethodPost, path+"/commit", echo.MIMEApplicationJSON, []byte("{}"))
	if status != http.StatusOK {
		t.Fatalf("the opener's commit answered %d: %s", status, out)
	}
	var committed struct {
		Data nstate.ImportResponse `json:"data"`
	}
	if err := json.Unmarshal(out, &committed); err != nil {
		t.Fatalf("commit: %v: %s", err, out)
	}
	if len(committed.Data.Results) != 1 || committed.Data.Results[0].Key != key || committed.Data.Results[0].Outcome != nstate.OutcomeCreated {
		t.Fatalf("the opener's commit did not import its own part alone: %+v", committed.Data)
	}
}

func TestTheInventoryCurrencyAndStashVerbsReachTheirRoutesAsTools(t *testing.T) {
	want := map[string]struct {
		method string
		path   string
		access string
	}{
		"character_inventory_add":    {http.MethodPost, "/api/character/{character_id}/inventory", mcp.AccessWrite},
		"character_inventory_set":    {http.MethodPut, "/api/character/{character_id}/inventory/{item_id}", mcp.AccessWrite},
		"character_inventory_remove": {http.MethodDelete, "/api/character/{character_id}/inventory/{item_id}", mcp.AccessDestructive},
		"character_currency_set":     {http.MethodPut, "/api/character/{character_id}/currency", mcp.AccessWrite},
		"campaign_stash_get":         {http.MethodGet, "/api/campaign/{campaign_id}/stash", mcp.AccessRead},
		"campaign_stash_replace":     {http.MethodPut, "/api/campaign/{campaign_id}/stash", mcp.AccessWrite},
		"campaign_stash_take":        {http.MethodPost, "/api/campaign/{campaign_id}/stash/take", mcp.AccessWrite},
		"campaign_stash_give":        {http.MethodPost, "/api/campaign/{campaign_id}/stash/give", mcp.AccessWrite},
		"campaign_stash_add":         {http.MethodPost, "/api/campaign/{campaign_id}/stash/items", mcp.AccessWrite},
		"campaign_stash_remove":      {http.MethodDelete, "/api/campaign/{campaign_id}/stash/items/{item_id}", mcp.AccessDestructive},
		"campaign_stash_coin_set":    {http.MethodPut, "/api/campaign/{campaign_id}/stash/coin", mcp.AccessWrite},
	}
	seen := map[string]bool{}
	var walk func(parents []string, resources []cli.Resource)
	walk = func(parents []string, resources []cli.Resource) {
		for _, resource := range resources {
			path := append(append([]string{}, parents...), resource.Name)
			for _, verb := range resource.Verbs {
				name := strings.Join(append(append([]string{}, path...), verb.Name), "_")
				expected, ok := want[name]
				if !ok {
					continue
				}
				seen[name] = true
				if verb.Method != expected.method || verb.Paths[len(verb.Paths)-1] != expected.path || verb.Access != expected.access || verb.Example == "" || verb.Short == "" {
					t.Fatalf("%s is %s %v %q with example %q", name, verb.Method, verb.Paths, verb.Access, verb.Example)
				}
			}
			walk(path, resource.Children)
		}
	}
	walk(nil, qubo.Resources())
	tools := map[string]string{}
	for _, operation := range qubo.Table().Operations() {
		tools[operation.Name] = operation.Access
	}
	for name, expected := range want {
		if !seen[name] {
			t.Fatalf("the verb %s is missing", name)
		}
		if access, ok := tools[name]; !ok || access != expected.access {
			t.Fatalf("the tool %s is served as %q", name, access)
		}
	}
}

func TestTheGuardAndHiddenVerbsReachTheirRoutesAsTools(t *testing.T) {
	want := map[string]struct {
		method string
		path   string
		access string
	}{
		"campaign_guard_get":      {http.MethodGet, "/api/campaign/{campaign_id}/guard", mcp.AccessRead},
		"campaign_guard_create":   {http.MethodPost, "/api/campaign/{campaign_id}/guard", mcp.AccessWrite},
		"resource_hidden_get":     {http.MethodGet, "/api/resource/{resource_id}/hidden/{block}", mcp.AccessRead},
		"resource_hidden_create":  {http.MethodPost, "/api/resource/{resource_id}/hidden", mcp.AccessWrite},
		"resource_hidden_replace": {http.MethodPut, "/api/resource/{resource_id}/hidden/{block}", mcp.AccessWrite},
		"resource_hidden_delete":  {http.MethodDelete, "/api/resource/{resource_id}/hidden/{block}", mcp.AccessDestructive},
	}
	seen := map[string]bool{}
	var walk func(parents []string, resources []cli.Resource)
	walk = func(parents []string, resources []cli.Resource) {
		for _, resource := range resources {
			path := append(append([]string{}, parents...), resource.Name)
			for _, verb := range resource.Verbs {
				name := strings.Join(append(append([]string{}, path...), verb.Name), "_")
				expected, ok := want[name]
				if !ok {
					continue
				}
				seen[name] = true
				if verb.Method != expected.method || verb.Paths[len(verb.Paths)-1] != expected.path || verb.Access != expected.access || verb.Example == "" || verb.Short == "" {
					t.Fatalf("%s is %s %v %q with example %q", name, verb.Method, verb.Paths, verb.Access, verb.Example)
				}
			}
			walk(path, resource.Children)
		}
	}
	walk(nil, qubo.Resources())
	tools := map[string]string{}
	for _, operation := range qubo.Table().Operations() {
		tools[operation.Name] = operation.Access
	}
	for name, expected := range want {
		if !seen[name] {
			t.Fatalf("the verb %s is missing", name)
		}
		if access, ok := tools[name]; !ok || access != expected.access {
			t.Fatalf("the tool %s is served as %q", name, access)
		}
	}
}

func TestQuboAnswersItsLoginOnTheGrovePage(t *testing.T) {
	cases := []struct {
		page stream.LoginPage
		want []string
	}{
		{stream.LoginPage{Name: "qubo", Product: "quillborne", Title: "Signed in", Message: "qubo has your sign in. Return to your terminal; you can close this tab.", Template: qubo.LoginPage}, []string{"<title>Signed in · Quillborne</title>", "Quillborne · qubo", `<h1 class="name">Signed in</h1>`, "qubo has your sign in.", `<main class="" aria-live="polite">`, "family=Fraunces"}},
		{stream.LoginPage{Name: "qubo", Product: "quillborne", Title: "Not signed in", Message: "This sign in did not come from your terminal. Start it again with qubo login.", Failed: true, Template: qubo.LoginPage}, []string{"<title>Not signed in · Quillborne</title>", `<h1 class="name">Not signed in</h1>`, "Start it again with qubo login.", `<main class="failed" aria-live="polite">`}},
	}
	for _, c := range cases {
		body, err := stream.GetLoginPage(c.page)
		if err != nil {
			t.Fatalf("%s: %v", c.page.Title, err)
		}
		for _, want := range c.want {
			if !strings.Contains(string(body), want) {
				t.Fatalf("%s: the page does not carry %q", c.page.Title, want)
			}
		}
	}
}

func TestAPinThatStandsForAPageImportsWithThePage(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-pin-page-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Pin Test","description":"","is_active":true,"player_ids":[]}}`
	page := `{"group":"resource","key":"` + key + `-page","data":{"kind":"entries","user_id":"` + dungeonMaster.String() + `","name":"The Drowned Lantern","description":"","share_users":[],"share_campaigns":[],"fields":{}},"refs":{"owner_id":"` + key + `"}}`
	chart := `{"group":"campaign_map","key":"` + key + `-map","data":{"user_id":"` + dungeonMaster.String() + `","title":"The harbour","image_url":"","is_visible":true,"min_zoom":1,"max_zoom":8,"markers":[{"id":"lantern","title":"The Drowned Lantern","kind":"note","x":0.4,"y":0.6,"is_visible":true,"min_zoom":1,"max_zoom":8,"record_kind":"entry","record_id":"` + key + `-page"}]},"refs":{"owner_id":"` + key + `"}}`
	first := server.importLines(campaign, page, chart)
	if first.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, page, chart)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	var pageID string
	for _, line := range server.export(state.GroupResource) {
		if line.Key == key+"-page" {
			pageID = line.ID
		}
	}
	if pageID == "" {
		t.Fatalf("the page %s-page is not in the export", key)
	}
	for _, line := range server.export(state.GroupCampaignMap) {
		if line.Key != key+"-map" {
			continue
		}
		markers, _ := line.Data["markers"].([]any)
		if len(markers) != 1 {
			t.Fatalf("the map carries %v", line.Data["markers"])
		}
		pin, _ := markers[0].(map[string]any)
		if pin["record_kind"] != "entry" || pin["record_id"] != pageID {
			t.Fatalf("the pin stands for %v %v, not the page %s", pin["record_kind"], pin["record_id"], pageID)
		}
		return
	}
	t.Fatalf("the map %s-map is not in the export", key)
}

func TestAnImportedGuardedBlockFindsItsPageByKeyAndItsGuardByName(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-guard-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Guarded","description":"","is_active":true,"player_ids":["` + player.String() + `"],"guards":[{"name":"Elders","description":"","user_ids":[]}]}}`
	page := `{"group":"resource","key":"` + key + `-page","data":{"kind":"entries","user_id":"` + dungeonMaster.String() + `","name":"Moonfall","description":"","share_users":[],"share_campaigns":["` + key + `"],"fields":{"content":"{\"root\":[\"g1\"],\"blocks\":{\"g1\":{\"id\":\"g1\",\"kind\":\"guarded\",\"options\":{}}}}"}},"refs":{"owner_id":"` + key + `"}}`
	hidden := `{"group":"hidden","key":"` + key + `-g1","data":{"user_id":"` + dungeonMaster.String() + `","block":"g1","guard":"Elders","content":{"root":[],"blocks":{}}},"refs":{"parent_id":"` + key + `-page"}}`
	first := server.importLines(campaign, page, hidden)
	if first.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, page, hidden)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	found := false
	for _, line := range server.export(state.GroupHidden) {
		if line.Key != key+"-g1" {
			continue
		}
		found = true
		if line.Refs["parent_id"] != key+"-page" || line.Data["guard"] != "Elders" {
			t.Fatalf("the guarded block does not name its page by key and its guard by name: %v %v", line.Refs, line.Data["guard"])
		}
	}
	if !found {
		t.Fatalf("the guarded block %s-g1 is not in the export", key)
	}
	for _, line := range server.export(state.GroupResource) {
		if line.Key == key+"-g1" {
			t.Fatalf("the guarded row travels as a page")
		}
	}
	carried := false
	campaignID := ""
	for _, line := range server.export(state.GroupCampaign) {
		if line.Key != key {
			continue
		}
		campaignID = line.ID
		guards, _ := line.Data["guards"].([]any)
		if first, _ := firstOf(guards).(map[string]any); first["name"] == "Elders" {
			carried = true
		}
	}
	if !carried {
		t.Fatalf("the campaign record does not carry its guard")
	}
	asPlayer := requireStateServer(t, player)
	for _, line := range asPlayer.export(state.GroupHidden) {
		if line.Key == key+"-g1" {
			t.Fatalf("a seated player without the guard exports the guarded block")
		}
	}
	_, listed := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetCampaignGuards)
	guards := make([]db.Guard, 0)
	if err := json.Unmarshal(listed.Data, &guards); err != nil || len(guards) != 1 {
		t.Fatalf("the imported campaign does not list its one guard: %s", string(listed.Data))
	}
	grantGuard(t, guards[0].ID.String(), player)
	exported := false
	for _, line := range asPlayer.export(state.GroupHidden) {
		if line.Key == key+"-g1" {
			exported = true
		}
	}
	if !exported {
		t.Fatalf("a holder of the guard does not export the guarded block")
	}
	for _, line := range asPlayer.export(state.GroupCampaign) {
		if guards, _ := line.Data["guards"].([]any); line.Key == key && len(guards) > 0 {
			t.Fatalf("a player's export of the campaign carries its guards")
		}
	}
}

func firstOf(list []any) any {
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func TestAMapMarkImportsByKeyAndKeepsItsGuardByName(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-mark-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Marked","description":"","is_active":true,"player_ids":["` + player.String() + `"],"guards":[{"name":"Elders","description":"","user_ids":[]}]}}`
	chart := `{"group":"campaign_map","key":"` + key + `-map","data":{"user_id":"` + dungeonMaster.String() + `","title":"The vale","image_url":"","is_visible":true,"min_zoom":1,"max_zoom":8,"markers":[]},"refs":{"owner_id":"` + key + `"}}`
	pin := `{"group":"map_mark","key":"` + key + `-pin","data":{"user_id":"` + dungeonMaster.String() + `","kind":"pin","title":"The watchtower","guard":"Elders","fields":{"x":0.5,"y":0.5,"kind":"camp"}},"refs":{"owner_id":"` + key + `","parent_id":"` + key + `-map"}}`
	area := `{"group":"map_mark","key":"` + key + `-area","data":{"user_id":"` + dungeonMaster.String() + `","kind":"area","title":"The mire","fields":{"shape":"rect","points":[[0.1,0.1],[0.4,0.4]]}},"refs":{"owner_id":"` + key + `","parent_id":"` + key + `-map"}}`
	first := server.importLines(campaign, chart, pin, area)
	if first.Counts[nstate.OutcomeCreated] != 4 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, chart, pin, area)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}

	marks := map[string]nstate.Line{}
	for _, line := range server.export(state.GroupMapMark) {
		if strings.HasPrefix(line.Key, key) {
			marks[line.Key] = line
		}
	}
	if len(marks) != 2 {
		t.Fatalf("the export carries %d marks of %s, not 2", len(marks), key)
	}
	for markKey, guard := range map[string]any{key + "-pin": "Elders", key + "-area": nil} {
		line := marks[markKey]
		if line.Refs["owner_id"] != key || line.Refs["parent_id"] != key+"-map" || line.Data["guard"] != guard {
			t.Fatalf("%s does not name its campaign and map by key and its guard %v by name: %v %v", markKey, guard, line.Refs, line.Data["guard"])
		}
	}
	for _, line := range server.export(state.GroupCampaignMap) {
		if line.Key == key+"-pin" || line.Key == key+"-area" {
			t.Fatalf("a mark travels as a map: %s", line.Key)
		}
	}

	asPlayer := requireStateServer(t, player)
	exported := func() map[string]bool {
		keys := map[string]bool{}
		for _, line := range asPlayer.export(state.GroupMapMark) {
			keys[line.Key] = true
		}
		return keys
	}
	if keys := exported(); !keys[key+"-area"] || keys[key+"-pin"] {
		t.Fatalf("a seated player without the guard exports %v, not the open area alone", keys)
	}
	var campaignID string
	for _, line := range server.export(state.GroupCampaign) {
		if line.Key == key {
			campaignID = line.ID
		}
	}
	_, listed := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetCampaignGuards)
	guards := make([]db.Guard, 0)
	if err := json.Unmarshal(listed.Data, &guards); err != nil || len(guards) != 1 {
		t.Fatalf("the imported campaign does not list its one guard: %s", string(listed.Data))
	}
	grantGuard(t, guards[0].ID.String(), player)
	if keys := exported(); !keys[key+"-pin"] {
		t.Fatalf("a holder of the guard does not export the pin: %v", keys)
	}
}

func TestAGuardHolderExportsTheirMarksWhileTheMapIsHidden(t *testing.T) {
	asPlayer := requireStateServer(t, player)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The undercroft"}`)
	guardID := postCampaignGuard(t, campaignID, "Scouts")
	pinID := postMapMark(t, campaignID, mapID, `{"kind":"pin","title":"The trapdoor","fields":`+pinField+`,"guard_id":"`+guardID+`"}`)
	exported := func() bool {
		for _, line := range asPlayer.export(state.GroupMapMark) {
			if line.ID == pinID {
				return true
			}
		}
		return false
	}

	if status, _ := getMapMark(t, player, campaignID, mapID, pinID); status != http.StatusNotFound {
		t.Fatalf("a seated player without the guard was answered %d, not 404, for a pin of a hidden map", status)
	}
	if exported() {
		t.Fatalf("a seated player without the guard exports a pin of a hidden map")
	}
	grantGuard(t, guardID, player)
	if status, answer := getMapMark(t, player, campaignID, mapID, pinID); status != http.StatusOK {
		t.Fatalf("a holder of the guard was refused the pin of a hidden map: %d %+v", status, answer.Error)
	}
	if !exported() {
		t.Fatalf("a holder of the guard does not export the pin of a hidden map")
	}
}

func TestAMapImportsAndExportsWhetherTheTableSeesIt(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	asPlayer := requireStateServer(t, player)
	key := "state-shown-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Shown","description":"","is_active":true,"player_ids":["` + player.String() + `"]}}`
	chart := func(name string, visible bool) string {
		return `{"group":"campaign_map","key":"` + key + `-` + name + `","data":{"user_id":"` + dungeonMaster.String() + `","title":"The ` + name + `","image_url":"","is_visible":` + fmt.Sprint(visible) + `,"min_zoom":1,"max_zoom":8,"markers":[]},"refs":{"owner_id":"` + key + `"}}`
	}
	exported := func(from stateServer) map[string]any {
		visible := map[string]any{}
		for _, line := range from.export(state.GroupCampaignMap) {
			if strings.HasPrefix(line.Key, key+"-") {
				visible[strings.TrimPrefix(line.Key, key+"-")] = line.Data["is_visible"]
			}
		}
		return visible
	}

	if imported := server.importLines(campaign, chart("vale", true), chart("crypt", false)); imported.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", imported)
	}
	if visible := exported(server); visible["vale"] != true || visible["crypt"] != false {
		t.Fatalf("the export does not keep the shown map shown and the hidden map hidden: %v", visible)
	}
	if visible := exported(asPlayer); visible["vale"] != true || visible["crypt"] != nil {
		t.Fatalf("a seated player does not export the shown map alone: %v", visible)
	}

	if imported := server.importLines(campaign, chart("vale", false), chart("crypt", true)); imported.Counts[nstate.OutcomeCreated] != 0 || imported.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", imported)
	}
	if visible := exported(server); visible["vale"] != false || visible["crypt"] != true {
		t.Fatalf("an import does not hide the shown map and show the hidden one: %v", visible)
	}
	if visible := exported(asPlayer); visible["vale"] != nil || visible["crypt"] != true {
		t.Fatalf("a seated player does not export the newly shown map alone: %v", visible)
	}
}

func TestAChatEntryImportsAndExportsWhetherTheTableReadsIt(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	asPlayer := requireStateServer(t, player)
	key := "state-whisper-" + uuid.NewString()[:8]
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Whispers","description":"","is_active":true,"player_ids":["` + player.String() + `"]}}`
	entry := func(name string, hidden bool) string {
		return `{"group":"chat_entry","key":"` + key + `-` + name + `","data":{"author_id":"` + dungeonMaster.String() + `","author_name":"DM","kind":"message","body":"The ` + name + `","is_hidden":` + fmt.Sprint(hidden) + `,"roll":0,"total":0},"refs":{"owner_id":"` + key + `"}}`
	}
	exported := func(from stateServer) map[string]any {
		hidden := map[string]any{}
		for _, line := range from.export(state.GroupChatEntry) {
			if strings.HasPrefix(line.Key, key+"-") {
				hidden[strings.TrimPrefix(line.Key, key+"-")] = line.Data["is_hidden"]
			}
		}
		return hidden
	}

	if imported := server.importLines(campaign, entry("toast", false), entry("secret", true)); imported.Counts[nstate.OutcomeCreated] != 3 {
		t.Fatalf("first import: %+v", imported)
	}
	if hidden := exported(server); hidden["toast"] != false || hidden["secret"] != true {
		t.Fatalf("the export does not keep the shown entry shown and the hidden entry hidden: %v", hidden)
	}
	if hidden := exported(asPlayer); hidden["toast"] != false || hidden["secret"] != nil {
		t.Fatalf("a seated player does not export the shown entry alone: %v", hidden)
	}

	if imported := server.importLines(campaign, entry("toast", true), entry("secret", false)); imported.Counts[nstate.OutcomeCreated] != 0 || imported.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", imported)
	}
	if hidden := exported(server); hidden["toast"] != true || hidden["secret"] != false {
		t.Fatalf("an import does not hide the shown entry and show the hidden one: %v", hidden)
	}
	if hidden := exported(asPlayer); hidden["toast"] != nil || hidden["secret"] != false {
		t.Fatalf("a seated player does not export the newly shown entry alone: %v", hidden)
	}
}

func TestAnImportedShareIsExportedByItsCampaignKey(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	key := "state-share-" + uuid.NewString()[:8]
	pip := `["` + player.String() + `"]`
	share := `"share_users":` + pip + `,"share_campaigns":["` + key + `"]`
	campaign := `{"group":"campaign","key":"` + key + `","data":{"dm_id":"` + dungeonMaster.String() + `","name":"Share Test","description":"","is_active":true,"player_ids":` + pip + `}}`
	page := `{"group":"resource","key":"` + key + `-lore","data":{"kind":"entries","user_id":"` + dungeonMaster.String() + `","name":"Shared lore","description":"",` + share + `},"refs":{"owner_id":"` + key + `"}}`
	song := `{"group":"song","key":"` + key + `-song","data":{"user_id":"` + dungeonMaster.String() + `","title":"Shared dirge","address":"https://example.test/dirge.ogg","duration":60,` + share + `},"refs":{"owner_id":"` + key + `"}}`
	encounter := `{"group":"encounter","key":"` + key + `-fight","data":{"user_id":"` + dungeonMaster.String() + `","title":"Shared fight","round":1,"turn":0,"is_active":false,` + share + `},"refs":{"owner_id":"` + key + `"}}`
	first := server.importLines(campaign, page, song, encounter)
	if first.Counts[nstate.OutcomeCreated] != 4 {
		t.Fatalf("first import: %+v", first)
	}
	second := server.importLines(campaign, page, song, encounter)
	if second.Counts[nstate.OutcomeCreated] != 0 || second.Counts[nstate.OutcomeRefused] != 0 {
		t.Fatalf("second import created or refused: %+v", second)
	}
	asPlayer := requireStateServer(t, player)
	for _, exporter := range []struct {
		who    string
		server stateServer
	}{{"the dungeon master", server}, {"the seated player", asPlayer}} {
		for group, record := range map[string]string{state.GroupResource: key + "-lore", state.GroupSong: key + "-song", state.GroupEncounter: key + "-fight"} {
			exported := false
			for _, line := range exporter.server.export(group) {
				if line.Key != record {
					continue
				}
				exported = true
				expectShare(t, exporter.who+"'s export of "+record, line.Data, []string{player.String()}, []string{key})
			}
			if !exported {
				t.Fatalf("%s does not export %s", exporter.who, record)
			}
		}
	}
}

func TestASongAndAnEncounterAreReadOneByOneAsTools(t *testing.T) {
	want := map[string]string{
		"song_get":               "/api/song/{id}",
		"campaign_encounter_get": "/api/campaign/{campaign_id}/encounter/{encounter_id}",
	}
	seen := map[string]bool{}
	var walk func(parents []string, resources []cli.Resource)
	walk = func(parents []string, resources []cli.Resource) {
		for _, resource := range resources {
			path := append(append([]string{}, parents...), resource.Name)
			for _, verb := range resource.Verbs {
				name := strings.Join(append(append([]string{}, path...), verb.Name), "_")
				one, ok := want[name]
				if !ok {
					continue
				}
				seen[name] = true
				if verb.Method != http.MethodGet || verb.Paths[len(verb.Paths)-1] != one {
					t.Fatalf("%s is %s %v, not GET %s", name, verb.Method, verb.Paths, one)
				}
			}
			walk(path, resource.Children)
		}
	}
	walk(nil, qubo.Resources())
	tools := map[string]string{}
	for _, operation := range qubo.Table().Operations() {
		tools[operation.Name] = operation.Access
	}
	for name := range want {
		if !seen[name] {
			t.Fatalf("the verb %s is missing", name)
		}
		if access, ok := tools[name]; !ok || access != mcp.AccessRead {
			t.Fatalf("the tool %s is served as %q", name, access)
		}
	}
}

func TestAHiddenMapOfAnOlderExportLeavesTheTableByItsRowKey(t *testing.T) {
	server := requireStateServer(t, dungeonMaster)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	valeID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	cryptID := postMap(t, campaignID, `{"title":"The crypt","is_visible":true}`)
	exported := func(id, title string, visible bool) string {
		return `{"group":"campaign_map","key":"` + id + `","id":"` + id + `","data":{"user_id":"` + dungeonMaster.String() + `","title":"` + title + `","image_url":"","layers":[],"markers":[],"is_visible":` + fmt.Sprint(visible) + `,"min_zoom":1,"max_zoom":8},"refs":{"owner_id":"` + campaignID + `"}}`
	}
	if !getMarkRead(t, player, cryptID) {
		t.Fatalf("a seated player does not hold read on the crypt before the import")
	}

	imported := server.importLines(exported(valeID, "The vale", true), exported(cryptID, "The crypt", false))
	outcomes := map[string]string{}
	for _, result := range imported.Results {
		if result.ID != result.Key {
			t.Fatalf("%s was written as %s, not in place", result.Key, result.ID)
		}
		outcomes[result.Key] = result.Outcome
	}
	if imported.Counts[nstate.OutcomeCreated] != 0 || imported.Counts[nstate.OutcomeRefused] != 0 || outcomes[cryptID] != nstate.OutcomeUpdated {
		t.Fatalf("the import created, refused or left the crypt as it was: %+v", imported)
	}

	if getMarkRead(t, player, cryptID) {
		t.Fatalf("a seated player holds read on the crypt the import hid")
	}
	if !getMarkRead(t, player, valeID) {
		t.Fatalf("a seated player lost read on the vale")
	}
	_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	if listed(t, seen, cryptID) || !listed(t, seen, valeID) {
		t.Fatalf("a seated player does not list the vale alone: %s", string(seen.Data))
	}
	_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
	maps := make([]map[string]any, 0)
	if err := json.Unmarshal(all.Data, &maps); err != nil || len(maps) != 2 {
		t.Fatalf("the dungeon master lists %d maps, not the two there were: %s", len(maps), string(all.Data))
	}
	if row := found(t, all, cryptID); row == nil || row["is_visible"] != false {
		t.Fatalf("the dungeon master does not list the crypt as hidden: %v", row)
	}
}
