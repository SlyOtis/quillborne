package test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
)

func TestASheetIsListedForOthersOnlyOncePublic(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	characterID := postCharacter(t, dungeonMaster, "Brann")
	params := map[string]string{"id": characterID}
	_, mine := call(t, dungeonMaster, http.MethodGet, "/api/character", "", nil, handler.GetCharacters)
	if !listed(t, mine, characterID) {
		t.Fatalf("the owner's list lacks their sheet")
	}
	_, own := call(t, player, http.MethodGet, "/api/character", "", nil, handler.GetCharacters)
	if listed(t, own, characterID) {
		t.Fatalf("another's sheet is listed as one's own")
	}
	_, theirs := call(t, player, http.MethodGet, "/api/character?user_id="+dungeonMaster.String(), "", nil, handler.GetCharacters)
	if listed(t, theirs, characterID) {
		t.Fatalf("a private sheet is listed for another member")
	}
	if status, _ := call(t, player, http.MethodGet, "/api/character?user_id=not-an-id", "", nil, handler.GetCharacters); status != http.StatusBadRequest {
		t.Fatalf("a bad user_id answered %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"metadata":{"is_public":true}}`, params, handler.PutCharacter); status == http.StatusOK {
		t.Fatalf("another member made the sheet public")
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"metadata":{"is_public":true}}`, params, handler.PutCharacter); status != http.StatusOK {
		t.Fatalf("the owner could not make the sheet public: %d %+v", status, answer.Error)
	}
	_, public := call(t, player, http.MethodGet, "/api/character?user_id="+dungeonMaster.String(), "", nil, handler.GetCharacters)
	if !listed(t, public, characterID) {
		t.Fatalf("a public sheet is missing from another member's list")
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetCharacter); status != http.StatusOK {
		t.Fatalf("a public sheet was refused to another member: %d", status)
	}
}

func TestOnlyAWriterMarksASheetPlayed(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	params := map[string]string{"id": characterID}
	if status, _ := call(t, player, http.MethodPut, "/", "", params, handler.PutCharacterPlayed); status != http.StatusForbidden {
		t.Fatalf("a seated player marked another's sheet played: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", "", params, handler.PutCharacterPlayed); status != http.StatusOK {
		t.Fatalf("the owner could not mark their sheet played: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", "", map[string]string{"id": uuid.NewString()}, handler.PutCharacterPlayed); status != http.StatusNotFound {
		t.Fatalf("an unknown sheet was marked played: %d", status)
	}
}

func TestTheSourcesOfASheetAreTheOwnersAlone(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	params := map[string]string{"id": characterID}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetCharacterSources); status != http.StatusForbidden {
		t.Fatalf("a seated player read the sources of another's sheet: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"sources":["stolen"]}`, params, handler.PutCharacterSources); status != http.StatusForbidden {
		t.Fatalf("a seated player changed the sources of another's sheet: %d", status)
	}
	status, put := call(t, dungeonMaster, http.MethodPut, "/", `{"sources":["phb","xge"]}`, params, handler.PutCharacterSources)
	if status != http.StatusOK {
		t.Fatalf("the owner could not set their sources: %d %+v", status, put.Error)
	}
	status, got := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetCharacterSources)
	if status != http.StatusOK || !strings.Contains(string(got.Data), `"xge"`) {
		t.Fatalf("the owner does not read their sources back: %d %s", status, string(got.Data))
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": uuid.NewString()}, handler.GetCharacterSources); status != http.StatusNotFound {
		t.Fatalf("an unknown sheet answered sources: %d", status)
	}
}

type sheetView struct {
	Revision  int `json:"revision"`
	Character struct {
		Inventory []map[string]any `json:"inventory"`
		Currency  map[string]int   `json:"currency"`
	} `json:"character"`
}

func getSheet(t *testing.T, actor uuid.UUID, characterID string) sheetView {
	t.Helper()
	status, answer := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": characterID}, handler.GetCharacter)
	if status != http.StatusOK {
		t.Fatalf("GetCharacter: %d %+v", status, answer.Error)
	}
	var view sheetView
	if err := json.Unmarshal(answer.Data, &view); err != nil {
		t.Fatalf("not a character: %s", string(answer.Data))
	}
	return view
}

func postCharacterInventory(t *testing.T, actor uuid.UUID, characterID string, revision int, itemID string) sheetView {
	t.Helper()
	body := `{"revision":` + strconv.Itoa(revision) + `,"item":{"id":"` + itemID + `","title":"Rope","type":"gear","quantity":1,"equipped":false}}`
	status, answer := call(t, actor, http.MethodPost, "/", body, map[string]string{"id": characterID}, handler.PostCharacterInventory)
	if status != http.StatusOK {
		t.Fatalf("PostCharacterInventory: %d %+v", status, answer.Error)
	}
	var view sheetView
	if err := json.Unmarshal(answer.Data, &view); err != nil {
		t.Fatalf("not a character: %s", string(answer.Data))
	}
	return view
}

func TestASheetsOwnerAddsSetsAndRemovesAnItemAndTheNextReadAnswersIt(t *testing.T) {
	requireStack(t)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	start := getSheet(t, dungeonMaster, characterID)
	added := postCharacterInventory(t, dungeonMaster, characterID, start.Revision, "rope")
	if added.Revision != start.Revision+1 {
		t.Fatalf("giving an item did not raise the revision: %d after %d", added.Revision, start.Revision)
	}
	if read := getSheet(t, dungeonMaster, characterID); len(read.Character.Inventory) != 1 || read.Character.Inventory[0]["id"] != "rope" {
		t.Fatalf("the next read lacks the given item: %+v", read.Character.Inventory)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"revision":`+strconv.Itoa(added.Revision)+`,"item":{"id":"rope","title":"Rope"}}`, map[string]string{"id": characterID}, handler.PostCharacterInventory); status != http.StatusBadRequest {
		t.Fatalf("an item already carried was given again: %d", status)
	}
	for _, quantity := range []string{"0", "-2", "1.5", `"3"`} {
		if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"revision":`+strconv.Itoa(added.Revision)+`,"item":{"id":"torch","quantity":`+quantity+`}}`, map[string]string{"id": characterID}, handler.PostCharacterInventory); status != http.StatusBadRequest {
			t.Fatalf("an item of quantity %s was given: %d", quantity, status)
		}
	}
	itemParams := map[string]string{"id": characterID, "item_id": "rope"}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(added.Revision)+`,"quantity":3,"equipped":true,"attuned":true,"charges":1}`, itemParams, handler.PutCharacterInventory)
	if status != http.StatusOK {
		t.Fatalf("PutCharacterInventory: %d %+v", status, answer.Error)
	}
	read := getSheet(t, dungeonMaster, characterID)
	item := read.Character.Inventory[0]
	attunement, _ := item["attunement"].(map[string]any)
	if item["quantity"] != float64(3) || item["equipped"] != true || item["spent"] != float64(1) || attunement["attuned"] != true {
		t.Fatalf("the next read lacks the change: %+v", item)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(read.Revision)+`,"container":"nowhere"}`, itemParams, handler.PutCharacterInventory); status != http.StatusBadRequest {
		t.Fatalf("an item was put in a container the sheet does not carry: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(read.Revision)+`,"quantity":1}`, map[string]string{"id": characterID, "item_id": "lantern"}, handler.PutCharacterInventory); status != http.StatusNotFound {
		t.Fatalf("an item the sheet does not carry was changed: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", `{"revision":`+strconv.Itoa(read.Revision)+`}`, itemParams, handler.DeleteCharacterInventory); status != http.StatusOK {
		t.Fatalf("DeleteCharacterInventory: %d %+v", status, answer.Error)
	}
	if read := getSheet(t, dungeonMaster, characterID); len(read.Character.Inventory) != 0 {
		t.Fatalf("the next read still carries the removed item: %+v", read.Character.Inventory)
	}
}

func TestAnotherPlayerCannotTouchASheetsInventoryOrCoin(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	start := getSheet(t, dungeonMaster, characterID)
	added := postCharacterInventory(t, dungeonMaster, characterID, start.Revision, "rope")
	revision := strconv.Itoa(added.Revision)
	params := map[string]string{"id": characterID}
	itemParams := map[string]string{"id": characterID, "item_id": "rope"}
	if status, _ := call(t, player, http.MethodPost, "/", `{"revision":`+revision+`,"item":{"id":"dagger","title":"Dagger"}}`, params, handler.PostCharacterInventory); status != http.StatusForbidden {
		t.Fatalf("a seated player gave an item into another's sheet: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"revision":`+revision+`,"quantity":9}`, itemParams, handler.PutCharacterInventory); status != http.StatusForbidden {
		t.Fatalf("a seated player changed an item in another's sheet: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", `{"revision":`+revision+`}`, itemParams, handler.DeleteCharacterInventory); status != http.StatusForbidden {
		t.Fatalf("a seated player removed an item from another's sheet: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"revision":`+revision+`,"currency":{"gp":999}}`, params, handler.PutCharacterCurrency); status != http.StatusForbidden {
		t.Fatalf("a seated player set the coin of another's sheet: %d", status)
	}
	if read := getSheet(t, dungeonMaster, characterID); read.Revision != added.Revision || len(read.Character.Inventory) != 1 || read.Character.Inventory[0]["quantity"] != float64(1) {
		t.Fatalf("a refused write changed the sheet: %+v", read)
	}
}

func TestTheDungeonMasterWritesTheInventoryOfASeatedPlayersSheet(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, player, "Pip")
	postCampaignCharacter(t, player, campaignID, characterID)
	start := getSheet(t, player, characterID)
	added := postCharacterInventory(t, dungeonMaster, characterID, start.Revision, "loot-ring")
	if read := getSheet(t, player, characterID); read.Revision != added.Revision || len(read.Character.Inventory) != 1 || read.Character.Inventory[0]["id"] != "loot-ring" {
		t.Fatalf("the player does not read what the dungeon master gave: %+v", read)
	}
}

func TestASheetsOwnerSetsTheirCoinAndTheNextReadAnswersIt(t *testing.T) {
	requireStack(t)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	start := getSheet(t, dungeonMaster, characterID)
	params := map[string]string{"id": characterID}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(start.Revision)+`,"currency":{"gp":-1}}`, params, handler.PutCharacterCurrency); status != http.StatusBadRequest {
		t.Fatalf("a negative coin was set: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(start.Revision)+`,"currency":{"rubies":3}}`, params, handler.PutCharacterCurrency); status != http.StatusBadRequest {
		t.Fatalf("a coin that is no denomination was set: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+strconv.Itoa(start.Revision)+`,"currency":{"gp":40,"sp":12}}`, params, handler.PutCharacterCurrency); status != http.StatusOK {
		t.Fatalf("PutCharacterCurrency: %d %+v", status, answer.Error)
	}
	if read := getSheet(t, dungeonMaster, characterID); read.Character.Currency["gp"] != 40 || read.Character.Currency["sp"] != 12 || read.Revision != start.Revision+1 {
		t.Fatalf("the next read lacks the coin: %+v", read)
	}
}

func TestAWriteWithAStaleRevisionIsRefusedAndTheNewerWriteStands(t *testing.T) {
	requireStack(t)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	start := getSheet(t, dungeonMaster, characterID)
	stale := strconv.Itoa(start.Revision)
	params := map[string]string{"id": characterID}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"character":{"info":{"name":"Brann"}}}`, params, handler.PutCharacter); status != http.StatusBadRequest {
		t.Fatalf("a sheet write without a revision answered %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"character":{"info":{"name":"Brann the Newer"}},"revision":`+stale+`}`, params, handler.PutCharacter); status != http.StatusOK {
		t.Fatalf("PutCharacter: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"character":{"info":{"name":"Brann the Older"}},"revision":`+stale+`}`, params, handler.PutCharacter); status != http.StatusConflict {
		t.Fatalf("a sheet write on a stale revision answered %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"metadata":{"layout":"wide"}}`, params, handler.PutCharacter); status != http.StatusOK {
		t.Fatalf("a metadata write without a revision answered %d", status)
	}
	added := postCharacterInventory(t, dungeonMaster, characterID, start.Revision+1, "rope")
	itemParams := map[string]string{"id": characterID, "item_id": "rope"}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":`+stale+`,"quantity":5}`, itemParams, handler.PutCharacterInventory); status != http.StatusConflict {
		t.Fatalf("an item write on a stale revision answered %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"quantity":5}`, itemParams, handler.PutCharacterInventory); status != http.StatusBadRequest {
		t.Fatalf("an item write without a revision answered %d", status)
	}
	read := getSheet(t, dungeonMaster, characterID)
	if read.Revision != added.Revision || len(read.Character.Inventory) != 1 || read.Character.Inventory[0]["quantity"] != float64(1) {
		t.Fatalf("a stale write changed the sheet: %+v", read)
	}
	var named struct {
		Character struct {
			Info struct {
				Name string `json:"name"`
			} `json:"info"`
		} `json:"character"`
	}
	_, answer := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetCharacter)
	_ = json.Unmarshal(answer.Data, &named)
	if named.Character.Info.Name != "Brann the Newer" {
		t.Fatalf("the newer write does not stand: %q", named.Character.Info.Name)
	}
}
