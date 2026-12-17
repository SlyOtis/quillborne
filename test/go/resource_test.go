package test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
)

func postResource(t *testing.T, actor uuid.UUID, body string) string {
	t.Helper()
	status, made := call(t, actor, http.MethodPost, "/api/resource", body, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func TestAListOfPagesShowsWhatTheReaderMaySee(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/api/resource", "", nil, handler.GetResources); status != http.StatusBadRequest {
		t.Fatalf("a list without a kind answered %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/api/resource?kind=heroes", "", nil, handler.GetResources); status != http.StatusBadRequest {
		t.Fatalf("a list of an unknown kind answered %d", status)
	}
	resourceID := postResource(t, dungeonMaster, `{"kind":"items","name":"Lantern of Hollowmere"}`)
	params := map[string]string{"id": resourceID}
	_, mine := call(t, dungeonMaster, http.MethodGet, "/api/resource?kind=items", "", nil, handler.GetResources)
	if !listed(t, mine, resourceID) {
		t.Fatalf("the owner's list lacks their page")
	}
	_, theirs := call(t, player, http.MethodGet, "/api/resource?kind=items&user_id="+dungeonMaster.String(), "", nil, handler.GetResources)
	if listed(t, theirs, resourceID) {
		t.Fatalf("a private page is listed for another member")
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d", status)
	}
	_, shared := call(t, player, http.MethodGet, "/api/resource?kind=items&user_id="+dungeonMaster.String(), "", nil, handler.GetResources)
	if !listed(t, shared, resourceID) {
		t.Fatalf("a shared page is missing from the reader's list")
	}

	campaignID := postCampaign(t)
	tableID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Old Moss","owner_id":"`+campaignID+`","share_campaigns":["`+campaignID+`"]}`)
	if status, _ := call(t, player, http.MethodGet, "/api/resource?kind=entries&owner_id="+campaignID, "", nil, handler.GetResources); status == http.StatusOK {
		t.Fatalf("a player away from the table listed its pages")
	}
	seatPlayer(t, campaignID)
	status, table := call(t, player, http.MethodGet, "/api/resource?kind=entries&owner_id="+campaignID, "", nil, handler.GetResources)
	if status != http.StatusOK || !listed(t, table, tableID) {
		t.Fatalf("a seated player misses a page shared with the table: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/api/resource?kind=entries&owner_id=not-an-id", "", nil, handler.GetResources); status != http.StatusBadRequest {
		t.Fatalf("a bad owner_id answered %d", status)
	}
}

func TestOnlyTheOwnerBurnsAPage(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	resourceID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Burnable","share_users":["`+player.String()+`"]}`)
	params := map[string]string{"id": resourceID}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("the reader was refused the page: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteResource); status != http.StatusForbidden {
		t.Fatalf("a reader burned the page: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteResource); status != http.StatusOK {
		t.Fatalf("the owner could not burn their page: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a burned page is still read")
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": uuid.NewString()}, handler.DeleteResource); status != http.StatusNotFound {
		t.Fatalf("an unknown page was burned: %d", status)
	}
}

func TestAPageMadeUnderASharedPageIsReadByTheSameTable(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	sharedID := postResource(t, dungeonMaster, `{"kind":"entries","name":"The Drowned Lantern","owner_id":"`+campaignID+`","share_campaigns":["`+campaignID+`"]}`)
	childID := postResource(t, dungeonMaster, `{"kind":"entries","name":"The Lantern's Keeper","owner_id":"`+campaignID+`","parent_id":"`+sharedID+`"}`)
	if status, _ := call(t, player, http.MethodGet, "/", "", map[string]string{"id": childID}, handler.GetResource); status != http.StatusOK {
		t.Fatalf("a seated player was refused a page made under a page shared with the table: %d", status)
	}
	keptID := postResource(t, dungeonMaster, `{"kind":"entries","name":"The Dungeon Master's Notes","owner_id":"`+campaignID+`"}`)
	hiddenID := postResource(t, dungeonMaster, `{"kind":"entries","name":"The Twist","owner_id":"`+campaignID+`","parent_id":"`+keptID+`"}`)
	if status, _ := call(t, player, http.MethodGet, "/", "", map[string]string{"id": hiddenID}, handler.GetResource); status != http.StatusForbidden {
		t.Fatalf("a seated player read a page made under a page the dungeon master kept to themself: %d", status)
	}
}

type marDocument struct {
	Root   []string `json:"root"`
	Blocks map[string]struct {
		Kind    string          `json:"kind"`
		Options map[string]any  `json:"options"`
		Content json.RawMessage `json:"content"`
	} `json:"blocks"`
}

func getMarDocument(t *testing.T, body string) (string, marDocument) {
	t.Helper()
	var written string
	if err := db.Instance().NewRaw("SELECT get_mar_document(?)", body).Scan(context.Background(), &written); err != nil {
		t.Fatalf("get_mar_document: %v", err)
	}
	var read marDocument
	if written != "" {
		if err := json.Unmarshal([]byte(written), &read); err != nil {
			t.Fatalf("get_mar_document wrote no MarDocument: %v", err)
		}
	}
	return written, read
}

func getRootKinds(document marDocument) []string {
	kinds := make([]string, 0, len(document.Root))
	for _, id := range document.Root {
		kinds = append(kinds, document.Blocks[id].Kind)
	}
	return kinds
}

func TestEveryStoredFormOfADocumentIsReadAsOneMarDocument(t *testing.T) {
	requireStack(t)

	_, old := getMarDocument(t, `{"blocks":[{"id":"b1","kind":"heading","text":"Recap","options":{"level":2}},{"id":"b2","kind":"bullet","text":"One","options":{}},{"id":"b3","kind":"bullet","text":"Two","options":{"depth":1}},{"id":"b4","kind":"map","text":"Sword Coast","options":{"src":"https://maps.test/a.webp","markers":[{"id":"m1","title":"Secomber"}]}}]}`)
	if kinds := getRootKinds(old); len(kinds) != 3 || kinds[0] != "heading" || kinds[1] != "bulletList" || kinds[2] != "map" {
		t.Fatalf("the old block json read as %v", kinds)
	}
	if level := old.Blocks["b1"].Options["level"]; level != float64(2) {
		t.Fatalf("the heading kept level %v", level)
	}
	if markers, _ := old.Blocks["b4"].Options["markers"].([]any); old.Blocks["b4"].Options["src"] != "https://maps.test/a.webp" || len(markers) != 1 || old.Blocks["b4"].Options["label"] != "Sword Coast" {
		t.Fatalf("the picture map lost its picture, its pins or its caption: %v", old.Blocks["b4"].Options)
	}

	written, marked := getMarDocument(t, "## Recap\n\nMet @Luskan at **dawn**, Batch #41.\n\n> [!note] Mind the toll")
	if kinds := getRootKinds(marked); len(kinds) != 3 || kinds[0] != "heading" || kinds[1] != "paragraph" || kinds[2] != "callout" {
		t.Fatalf("the editor's markdown read as %v", kinds)
	}
	var ops []struct {
		Insert any            `json:"insert"`
		Attrs  map[string]any `json:"attrs"`
	}
	if err := json.Unmarshal(marked.Blocks[marked.Root[1]].Content, &ops); err != nil {
		t.Fatalf("the paragraph holds no delta: %v", err)
	}
	mentioned, hashed := false, false
	for _, op := range ops {
		if op.Attrs["label"] == "Luskan" && op.Attrs["id"] == "Luskan" {
			mentioned = true
		}
		if text, ok := op.Insert.(string); ok && strings.Contains(text, "#41") {
			hashed = true
		}
	}
	if !mentioned || !hashed {
		t.Fatalf("a bare mention was not kept by its name, or a hash number was not kept as text: %+v", ops)
	}

	if again, _ := getMarDocument(t, written); again != written {
		t.Fatalf("a document already converted was changed again")
	}

	_, plain := getMarDocument(t, "When you cast this spell it burns.")
	if kinds := getRootKinds(plain); len(kinds) != 1 || kinds[0] != "paragraph" {
		t.Fatalf("plain text read as %v", kinds)
	}

	if empty, _ := getMarDocument(t, ""); empty != "" {
		t.Fatalf("an empty document was written as %q", empty)
	}
}

const hiddenContent = `{"root":["h1"],"blocks":{"h1":{"id":"h1","kind":"paragraph","content":[{"insert":"The baron is the lich"}],"options":{}}}}`

func postResourceHidden(t *testing.T, actor uuid.UUID, pageID, block, guardID, content string) (int, envelope) {
	t.Helper()
	return call(t, actor, http.MethodPost, "/", `{"block":"`+block+`","guard_id":"`+guardID+`","content":`+content+`}`, map[string]string{"id": pageID}, handler.PostResourceHidden)
}

func getResourceHidden(t *testing.T, actor uuid.UUID, pageID, block string) (int, envelope) {
	t.Helper()
	return call(t, actor, http.MethodGet, "/", "", map[string]string{"id": pageID, "block": block}, handler.GetResourceHidden)
}

func postGuardedPage(t *testing.T) (string, string, string) {
	t.Helper()
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	pageID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Moonfall","owner_id":"`+campaignID+`","share_campaigns":["`+campaignID+`"],"content":"{\"root\":[\"g1\"],\"blocks\":{\"g1\":{\"id\":\"g1\",\"kind\":\"guarded\",\"options\":{}}}}"}`)
	guardID := postCampaignGuard(t, campaignID, "Elders")
	return campaignID, pageID, guardID
}

func TestAGuardedBlockIsReadByItsGuardAlone(t *testing.T) {
	requireStack(t)
	_, pageID, guardID := postGuardedPage(t)
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("PostHidden: %d %+v", status, made.Error)
	}
	status, stranger := getResourceHidden(t, uuid.New(), pageID, "g1")
	if status != http.StatusNotFound {
		t.Fatalf("a stranger was answered %d", status)
	}
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusNotFound {
		t.Fatalf("a seated player without the guard was answered %d", status)
	}
	status, missing := getResourceHidden(t, player, pageID, "never-made")
	if status != http.StatusNotFound || stranger.Error == nil || missing.Error == nil || stranger.Error.Message != missing.Error.Message {
		t.Fatalf("a refused block is told apart from one that is not there: %d", status)
	}
	status, owned := getResourceHidden(t, dungeonMaster, pageID, "g1")
	hidden := db.Hidden{}
	if status != http.StatusOK || json.Unmarshal(owned.Data, &hidden) != nil || !strings.Contains(string(hidden.Content), "lich") || hidden.Guard == nil || hidden.Guard.Name != "Elders" {
		t.Fatalf("the owner does not read the block and its guard: %d %s", status, string(owned.Data))
	}
	for _, actor := range []uuid.UUID{uuid.New(), player} {
		params := map[string]string{"id": pageID, "block": "g1"}
		if status, _ := call(t, actor, http.MethodPut, "/", `{"content":{"root":[],"blocks":{}}}`, params, handler.PutResourceHidden); status != http.StatusNotFound {
			t.Fatalf("a caller who does not read the block changing it was answered %d", status)
		}
		if status, _ := call(t, actor, http.MethodDelete, "/", "", params, handler.DeleteResourceHidden); status != http.StatusNotFound {
			t.Fatalf("a caller who does not read the block deleting it was answered %d", status)
		}
	}
	grantGuard(t, guardID, player)
	if status, held := getResourceHidden(t, player, pageID, "g1"); status != http.StatusOK || !strings.Contains(string(held.Data), "lich") {
		t.Fatalf("a holder of the guard was answered %d", status)
	}
	_, heldAnswer := getResourceHidden(t, player, pageID, "g1")
	shown := db.Hidden{}
	if json.Unmarshal(heldAnswer.Data, &shown) != nil || shown.Guard == nil || len(shown.Guard.UserIDs) != 0 {
		t.Fatalf("a reader of the block is told who holds its guard: %s", string(heldAnswer.Data))
	}
	if status, _ := call(t, player, http.MethodPost, "/", `{"user_id":"`+uuid.NewString()+`"}`, map[string]string{"id": guardID}, handler.PostClaimUser); status == http.StatusCreated {
		t.Fatalf("a holder handed the guard on")
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": guardID, "user_id": player.String()}, handler.DeleteClaimUser); status != http.StatusOK && status != http.StatusNoContent {
		t.Fatalf("DeleteClaimUser: %d", status)
	}
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusNotFound {
		t.Fatalf("a player the guard was taken from was answered %d", status)
	}
}

func TestOnlyAPageWriterHidesABlockAndOnlyBehindItsCampaignsGuard(t *testing.T) {
	requireStack(t)
	campaignID, pageID, guardID := postGuardedPage(t)
	if status, _ := postResourceHidden(t, player, pageID, "g1", guardID, hiddenContent); status != http.StatusForbidden {
		t.Fatalf("a reader of the page hid a block: %d", status)
	}
	ownPage := postResource(t, player, `{"kind":"entries","name":"Pip's notes","owner_id":"`+campaignID+`"}`)
	if status, _ := postResourceHidden(t, player, ownPage, "p1", guardID, hiddenContent); status != http.StatusForbidden {
		t.Fatalf("a page writer hid a block behind a guard they did not make: %d", status)
	}
	other := postCampaign(t)
	elsewhere := postCampaignGuard(t, other, "Elsewhere")
	if status, _ := postResourceHidden(t, dungeonMaster, pageID, "g1", elsewhere, hiddenContent); status != http.StatusBadRequest {
		t.Fatalf("a block was hidden behind another campaign's guard: %d", status)
	}
	if status, _ := postResourceHidden(t, dungeonMaster, pageID, "g1", postClaim(t, dungeonMaster, "Plain readers"), hiddenContent); status != http.StatusBadRequest {
		t.Fatalf("a block was hidden behind a claim that is no guard: %d", status)
	}
	if status, _ := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, `"text"`); status != http.StatusBadRequest {
		t.Fatalf("content that is no block document answered %d", status)
	}
	homePage := postResource(t, dungeonMaster, `{"kind":"entries","name":"My own notes"}`)
	if status, _ := postResourceHidden(t, dungeonMaster, homePage, "g1", guardID, hiddenContent); status != http.StatusBadRequest {
		t.Fatalf("a block of a page no campaign keeps was hidden: %d", status)
	}
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("PostHidden: %d %+v", status, made.Error)
	}
	if status, _ := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusConflict {
		t.Fatalf("a block was hidden twice: %d", status)
	}
}

func TestAPageNeverCarriesTheTextOfItsGuardedBlock(t *testing.T) {
	requireStack(t)
	campaignID, pageID, guardID := postGuardedPage(t)
	status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent)
	if status != http.StatusCreated {
		t.Fatalf("PostHidden: %d %+v", status, made.Error)
	}
	hiddenID := id(t, made)
	grantGuard(t, guardID, player)
	for _, actor := range []uuid.UUID{dungeonMaster, player} {
		status, page := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": pageID}, handler.GetResource)
		if status != http.StatusOK || strings.Contains(string(page.Data), "lich") {
			t.Fatalf("the page read carries the hidden text: %d", status)
		}
		_, list := call(t, actor, http.MethodGet, "/api/resource?kind=entries&owner_id="+campaignID, "", nil, handler.GetResources)
		if listed(t, list, hiddenID) || strings.Contains(string(list.Data), "lich") {
			t.Fatalf("a list carries the guarded row")
		}
		if status, _ := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": hiddenID}, handler.GetResource); status != http.StatusNotFound {
			t.Fatalf("the guarded row is read as a page: %d", status)
		}
	}
	for _, actor := range []uuid.UUID{uuid.New(), player} {
		if actor == player {
			if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": guardID, "user_id": player.String()}, handler.DeleteClaimUser); status != http.StatusOK && status != http.StatusNoContent {
				t.Fatalf("DeleteClaimUser: %d", status)
			}
		}
		if status, _ := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": hiddenID}, handler.GetResource); status != http.StatusNotFound {
			t.Fatalf("a caller without the guard reading the guarded row as a page was answered %d", status)
		}
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":["`+campaignID+`"]}`, map[string]string{"id": hiddenID}, handler.PutResource); status != http.StatusNotFound {
		t.Fatalf("the guarded row was shared as a page: %d", status)
	}
}

func TestRehidingABlockMovesItBehindTheNewGuard(t *testing.T) {
	requireStack(t)
	campaignID, pageID, guardID := postGuardedPage(t)
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("PostHidden: %d %+v", status, made.Error)
	}
	grantGuard(t, guardID, player)
	council := postCampaignGuard(t, campaignID, "Council")
	params := map[string]string{"id": pageID, "block": "g1"}
	if status, _ := call(t, player, http.MethodPut, "/", `{"guard_id":"`+council+`"}`, params, handler.PutResourceHidden); status != http.StatusForbidden {
		t.Fatalf("a holder moved the block: %d", status)
	}
	status, moved := call(t, dungeonMaster, http.MethodPut, "/", `{"guard_id":"`+council+`","content":{"root":[],"blocks":{}}}`, params, handler.PutResourceHidden)
	hidden := db.Hidden{}
	if status != http.StatusOK || json.Unmarshal(moved.Data, &hidden) != nil || hidden.Guard == nil || hidden.Guard.ID.String() != council {
		t.Fatalf("PutHidden: %d %s", status, string(moved.Data))
	}
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusNotFound {
		t.Fatalf("the old guard's holder still reads the moved block: %d", status)
	}
	if _, read := getResourceHidden(t, dungeonMaster, pageID, "g1"); strings.Contains(string(read.Data), "lich") {
		t.Fatalf("the next read does not answer the new content")
	}
	grantGuard(t, council, player)
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusOK {
		t.Fatalf("the new guard's holder was answered %d", status)
	}
}

func TestUnhidingDeletesTheGuardedRow(t *testing.T) {
	requireStack(t)
	_, pageID, guardID := postGuardedPage(t)
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("PostHidden: %d %+v", status, made.Error)
	}
	grantGuard(t, guardID, player)
	params := map[string]string{"id": pageID, "block": "g1"}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteResourceHidden); status != http.StatusForbidden {
		t.Fatalf("a holder unhid the block: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteResourceHidden); status != http.StatusOK {
		t.Fatalf("DeleteHidden: %d", status)
	}
	for _, actor := range []uuid.UUID{dungeonMaster, player} {
		if status, _ := getResourceHidden(t, actor, pageID, "g1"); status != http.StatusNotFound {
			t.Fatalf("an unhidden block is still read: %d", status)
		}
	}
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("the block could not be hidden again: %d %+v", status, made.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": pageID}, handler.DeleteResource); status != http.StatusOK {
		t.Fatalf("DeleteResource: %d", status)
	}
	if status, _ := getResourceHidden(t, dungeonMaster, pageID, "g1"); status != http.StatusNotFound {
		t.Fatalf("a burned page's guarded block is still read: %d", status)
	}
}
