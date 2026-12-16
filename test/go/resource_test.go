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
