package test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"testing"

	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
)

type stashView struct {
	ID       string           `json:"id"`
	Revision int              `json:"revision"`
	Items    []map[string]any `json:"items"`
	Coin     map[string]int   `json:"coin"`
}

func getStash(t *testing.T, actor uuid.UUID, campaignID string) (int, stashView) {
	t.Helper()
	status, answer := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetStash)
	var view stashView
	if status == http.StatusOK {
		if err := json.Unmarshal(answer.Data, &view); err != nil {
			t.Fatalf("not a stash: %s", string(answer.Data))
		}
	}
	return status, view
}

func putStash(t *testing.T, actor uuid.UUID, campaignID, body string) (int, stashView) {
	t.Helper()
	status, answer := call(t, actor, http.MethodPut, "/", body, map[string]string{"id": campaignID}, handler.PutStash)
	var view stashView
	if status == http.StatusOK || status == http.StatusCreated {
		if err := json.Unmarshal(answer.Data, &view); err != nil {
			t.Fatalf("not a stash: %s", string(answer.Data))
		}
	}
	return status, view
}

const stashLoot = `{"revision":0,"coin":{"gp":120,"sp":35},"items":[{"id":"potion","title":"Potion of Healing","type":"potion","quantity":2},{"id":"ring","title":"Plain Iron Ring","type":"ring","quantity":1,"unidentified":true,"equipped":true,"attunement":{"required":true,"attuned":true}}]}`

func TestTheDungeonMasterDropsLootAndCoinInTheStashAndTheTableReadsIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	if status, empty := getStash(t, player, campaignID); status != http.StatusOK || empty.Revision != 0 || len(empty.Items) != 0 || empty.Coin["gp"] != 0 {
		t.Fatalf("a seated player did not read an empty stash before it is opened: %d %+v", status, empty)
	}
	if status, _ := getStash(t, player, campaignID); status != http.StatusOK {
		t.Fatalf("a second read answered %d", status)
	}
	status, made := putStash(t, dungeonMaster, campaignID, stashLoot)
	if status != http.StatusCreated || made.Revision != 1 {
		t.Fatalf("the dungeon master could not open the stash: %d %+v", status, made)
	}
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusConflict {
		t.Fatalf("a write on a stale revision answered %d", status)
	}
	status, read := getStash(t, player, campaignID)
	if status != http.StatusOK || read.ID != made.ID || len(read.Items) != 2 || read.Coin["gp"] != 120 || read.Coin["sp"] != 35 || read.Coin["pp"] != 0 {
		t.Fatalf("the table does not read the loot: %d %+v", status, read)
	}
	if status, put := putStash(t, player, campaignID, `{"revision":1,"coin":{"cp":7}}`); status != http.StatusOK || put.Revision != 2 || put.Coin["cp"] != 7 || put.Coin["gp"] != 120 || len(put.Items) != 2 {
		t.Fatalf("a seated player could not put coin in: %d %+v", status, put)
	}
}

func TestOnlyTheDungeonMasterOpensTheStashASeatedPlayerCannot(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	if status, _ := putStash(t, player, campaignID, stashLoot); status != http.StatusForbidden {
		t.Fatalf("a seated player opened the stash with PUT stash: %d", status)
	}
	params := map[string]string{"id": campaignID}
	if status, _ := call(t, player, http.MethodPost, "/", `{"revision":0,"item":{"id":"rope-1","title":"Hempen Rope","quantity":1}}`, params, handler.PostStashItem); status != http.StatusForbidden {
		t.Fatalf("a seated player opened the stash with stash/items: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"revision":0,"coin":{"gp":5}}`, params, handler.PutStashCoin); status != http.StatusForbidden {
		t.Fatalf("a seated player opened the stash with stash/coin: %d", status)
	}
	if status, empty := getStash(t, player, campaignID); status != http.StatusOK || empty.Revision != 0 {
		t.Fatalf("a refused open left a stash behind: %d %+v", status, empty)
	}
	status, made := putStash(t, dungeonMaster, campaignID, stashLoot)
	if status != http.StatusCreated || made.Revision != 1 || len(made.Items) != 2 {
		t.Fatalf("the dungeon master could not open the stash: %d %+v", status, made)
	}
	if status, put := putStash(t, player, campaignID, `{"revision":1,"coin":{"gp":100}}`); status != http.StatusOK || put.Coin["gp"] != 100 {
		t.Fatalf("a seated player could not write the stash the dungeon master opened: %d %+v", status, put)
	}
}

func TestTwoDungeonMastersOpeningANewStashAtOnceGetTheStashOrAConflictNeverAFault(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	start := make(chan struct{})
	statuses := make([]int, 2)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			statuses[i], _ = putStash(t, dungeonMaster, campaignID, stashLoot)
		}()
	}
	close(start)
	wg.Wait()
	made := 0
	for _, status := range statuses {
		switch status {
		case http.StatusCreated:
			made++
		case http.StatusOK, http.StatusConflict:
		default:
			t.Fatalf("two opens at once answered %v", statuses)
		}
	}
	if made != 1 {
		t.Fatalf("two opens at once made %d stashes: %v", made, statuses)
	}
	if status, read := getStash(t, dungeonMaster, campaignID); status != http.StatusOK || read.Revision != 1 || len(read.Items) != 2 {
		t.Fatalf("the stash is not the one that was opened: %d %+v", status, read)
	}
}

func TestAPlayerAwayFromTheTableNeitherReadsNorTakesFromTheStash(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	campaignID := postCampaign(t)
	if status, _ := getStash(t, player, campaignID); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table read the unopened stash: %d", status)
	}
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("PutStash: %d", status)
	}
	if status, _ := getStash(t, player, campaignID); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table read the stash: %d", status)
	}
	if status, _ := putStash(t, player, campaignID, `{"revision":1,"coin":{"gp":0}}`); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table wrote the stash: %d", status)
	}
	characterID := postCharacter(t, player, "Pip")
	sheet := getSheet(t, player, characterID)
	body := `{"revision":1,"character_id":"` + characterID + `","character_revision":` + strconv.Itoa(sheet.Revision) + `,"coin":{"gp":10}}`
	if status, _ := call(t, player, http.MethodPost, "/", body, map[string]string{"id": campaignID}, handler.PostStashTake); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table took from the stash: %d", status)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Coin["gp"] != 120 || read.Revision != 1 {
		t.Fatalf("a refused take changed the stash: %+v", read)
	}
}

func TestASeatedPlayerTakesAnItemIntoTheirOwnSheetAndItLeavesTheStash(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, player, "Pip")
	postCampaignCharacter(t, player, campaignID, characterID)
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("PutStash: %d", status)
	}
	sheet := getSheet(t, player, characterID)
	params := map[string]string{"id": campaignID}
	take := func(revision, characterRevision int, rest string) (int, envelope) {
		return call(t, player, http.MethodPost, "/", `{"revision":`+strconv.Itoa(revision)+`,"character_id":"`+characterID+`","character_revision":`+strconv.Itoa(characterRevision)+`,`+rest+`}`, params, handler.PostStashTake)
	}
	if status, answer := take(1, sheet.Revision, `"item_id":"potion","quantity":1`); status != http.StatusOK {
		t.Fatalf("PostStashTake: %d %+v", status, answer.Error)
	}
	_, stash := getStash(t, player, campaignID)
	sheet = getSheet(t, player, characterID)
	if stash.Revision != 2 || len(stash.Items) != 2 || stash.Items[0]["quantity"] != float64(1) {
		t.Fatalf("one potion did not leave the stash: %+v", stash)
	}
	if len(sheet.Character.Inventory) != 1 || sheet.Character.Inventory[0]["id"] != "potion" || sheet.Character.Inventory[0]["quantity"] != float64(1) {
		t.Fatalf("the potion is not in the sheet: %+v", sheet.Character.Inventory)
	}
	if status, _ := take(2, sheet.Revision, `"item_id":"ring","quantity":5`); status != http.StatusBadRequest {
		t.Fatalf("taking more than the stash holds answered %d", status)
	}
	if status, _ := take(2, sheet.Revision, `"coin":{"gp":500}`); status != http.StatusBadRequest {
		t.Fatalf("taking more coin than the stash holds answered %d", status)
	}
	if status, _ := take(1, sheet.Revision, `"item_id":"ring"`); status != http.StatusConflict {
		t.Fatalf("a take on a stale stash revision answered %d", status)
	}
	if status, answer := take(2, sheet.Revision, `"item_id":"ring","coin":{"gp":20}`); status != http.StatusOK {
		t.Fatalf("PostStashTake: %d %+v", status, answer.Error)
	}
	_, stash = getStash(t, player, campaignID)
	sheet = getSheet(t, player, characterID)
	if len(stash.Items) != 1 || stash.Coin["gp"] != 100 || len(sheet.Character.Inventory) != 2 || sheet.Character.Currency["gp"] != 20 {
		t.Fatalf("the ring and coin did not move: %+v %+v", stash, sheet)
	}
	if ring := sheet.Character.Inventory[1]; ring["equipped"] != false || ring["attunement"].(map[string]any)["attuned"] != false || ring["attunement"].(map[string]any)["required"] != true {
		t.Fatalf("a moved item kept being worn or attuned: %+v", ring)
	}
	give := `{"revision":3,"character_id":"` + characterID + `","character_revision":` + strconv.Itoa(sheet.Revision) + `,"item_id":"potion","coin":{"gp":5}}`
	if status, answer := call(t, player, http.MethodPost, "/", give, params, handler.PostStashGive); status != http.StatusOK {
		t.Fatalf("PostStashGive: %d %+v", status, answer.Error)
	}
	_, stash = getStash(t, player, campaignID)
	sheet = getSheet(t, player, characterID)
	if stash.Coin["gp"] != 105 || stash.Items[0]["quantity"] != float64(2) || len(sheet.Character.Inventory) != 1 || sheet.Character.Currency["gp"] != 15 {
		t.Fatalf("the give did not move the potion and coin back: %+v %+v", stash, sheet)
	}
}

func TestNoPlayerTakesIntoAnotherPlayersSheet(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	outsideID := postCharacter(t, player, "Pip Elsewhere")
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("PutStash: %d", status)
	}
	sheet := getSheet(t, dungeonMaster, characterID)
	params := map[string]string{"id": campaignID}
	body := `{"revision":1,"character_id":"` + characterID + `","character_revision":` + strconv.Itoa(sheet.Revision) + `,"item_id":"potion"}`
	if status, _ := call(t, player, http.MethodPost, "/", body, params, handler.PostStashTake); status != http.StatusForbidden {
		t.Fatalf("a seated player took into another's sheet: %d", status)
	}
	outside := getSheet(t, player, outsideID)
	body = `{"revision":1,"character_id":"` + outsideID + `","character_revision":` + strconv.Itoa(outside.Revision) + `,"item_id":"potion"}`
	if status, _ := call(t, player, http.MethodPost, "/", body, params, handler.PostStashTake); status != http.StatusNotFound {
		t.Fatalf("a take into a sheet away from this table answered %d", status)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Revision != 1 || read.Items[0]["quantity"] != float64(2) {
		t.Fatalf("a refused take changed the stash: %+v", read)
	}
}

func TestASeatedPlayerAddsAndRemovesOneStashItemAndOnlyTheTableReachesIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	add := func(actor uuid.UUID, revision int, item string) (int, envelope) {
		return call(t, actor, http.MethodPost, "/", `{"revision":`+strconv.Itoa(revision)+`,"item":`+item+`}`, params, handler.PostStashItem)
	}
	remove := func(actor uuid.UUID, revision int, itemID string) (int, envelope) {
		return call(t, actor, http.MethodDelete, "/", `{"revision":`+strconv.Itoa(revision)+`}`, map[string]string{"id": campaignID, "item_id": itemID}, handler.DeleteStashItem)
	}
	if status, answer := add(dungeonMaster, 0, `{"id":"torch","title":"Torch","quantity":10}`); status != http.StatusCreated {
		t.Fatalf("the dungeon master's first add did not open the stash: %d %+v", status, answer.Error)
	}
	if status, answer := add(player, 1, `{"id":"rope","title":"Hempen Rope","quantity":1}`); status != http.StatusOK {
		t.Fatalf("a seated player could not add to the stash the dungeon master opened: %d %+v", status, answer.Error)
	}
	for _, item := range []string{`{"id":"rope","quantity":1}`, `{"id":"lamp","quantity":0}`, `{"id":"lamp","quantity":1.5}`, `{"title":"No id"}`} {
		if status, _ := add(player, 2, item); status != http.StatusBadRequest {
			t.Fatalf("the stash took %s: %d", item, status)
		}
	}
	if status, _ := add(player, 1, `{"id":"lamp"}`); status != http.StatusConflict {
		t.Fatalf("an add on a stale revision answered %d", status)
	}
	if status, _ := remove(player, 2, "lamp"); status != http.StatusNotFound {
		t.Fatalf("removing an item the stash does not hold answered %d", status)
	}
	if status, answer := remove(player, 2, "rope"); status != http.StatusOK {
		t.Fatalf("DeleteStashItem: %d %+v", status, answer.Error)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Revision != 3 || len(read.Items) != 1 || read.Items[0]["id"] != "torch" {
		t.Fatalf("the stash is not the torch alone: %+v", read)
	}
	awayID := postCampaign(t)
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"revision":0,"item":{"id":"lamp"}}`, map[string]string{"id": awayID}, handler.PostStashItem); status != http.StatusCreated {
		t.Fatalf("PostStashItem: %d", status)
	}
	away := map[string]string{"id": awayID}
	if status, _ := call(t, player, http.MethodPost, "/", `{"revision":1,"item":{"id":"rope"}}`, away, handler.PostStashItem); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table added to the stash: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", `{"revision":1}`, map[string]string{"id": awayID, "item_id": "lamp"}, handler.DeleteStashItem); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table removed from the stash: %d", status)
	}
	if _, read := getStash(t, dungeonMaster, awayID); read.Revision != 1 || len(read.Items) != 1 {
		t.Fatalf("a refused write changed the stash away from the table: %+v", read)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Revision != 3 || len(read.Items) != 1 {
		t.Fatalf("a refused write changed the stash: %+v", read)
	}
}

func TestASeatedPlayerSetsTheStashCoinAndOnlyTheCoinNamedChanges(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	set := func(revision int, coin string) (int, envelope) {
		return call(t, player, http.MethodPut, "/", `{"revision":`+strconv.Itoa(revision)+`,"coin":`+coin+`}`, params, handler.PutStashCoin)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":0,"coin":{"gp":30}}`, params, handler.PutStashCoin); status != http.StatusCreated {
		t.Fatalf("the dungeon master's first coin set did not open the stash: %d %+v", status, answer.Error)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPost, "/", `{"revision":1,"item":{"id":"rope"}}`, params, handler.PostStashItem); status != http.StatusOK {
		t.Fatalf("PostStashItem: %d %+v", status, answer.Error)
	}
	if status, answer := set(2, `{"sp":7}`); status != http.StatusOK {
		t.Fatalf("PutStashCoin: %d %+v", status, answer.Error)
	}
	for _, coin := range []string{`{}`, `{"gp":-1}`, `{"rubies":3}`} {
		if status, _ := set(3, coin); status != http.StatusBadRequest {
			t.Fatalf("the stash took coin %s: %d", coin, status)
		}
	}
	if status, _ := set(2, `{"gp":1}`); status != http.StatusConflict {
		t.Fatalf("a coin set on a stale revision answered %d", status)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Revision != 3 || read.Coin["gp"] != 30 || read.Coin["sp"] != 7 || len(read.Items) != 1 {
		t.Fatalf("the coin set changed more than the coin named: %+v", read)
	}
	awayID := postCampaign(t)
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"revision":0,"coin":{"gp":5}}`, map[string]string{"id": awayID}, handler.PutStashCoin); status != http.StatusCreated {
		t.Fatalf("PutStashCoin: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"revision":1,"coin":{"gp":0}}`, map[string]string{"id": awayID}, handler.PutStashCoin); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table set the stash coin: %d", status)
	}
	if _, read := getStash(t, dungeonMaster, awayID); read.Coin["gp"] != 5 {
		t.Fatalf("a refused coin set changed the stash: %+v", read)
	}
}

func TestAStashAnswersEachReaderWhatTheyMayDoWithIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	ensureProfile(t, player, "pip@quillborne.local")
	if status, made := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("the dungeon master could not open the stash: %d %+v", status, made)
	}
	params := map[string]string{"id": campaignID}
	target := "/api/campaign/" + campaignID + "/stash?with=access"

	if status, _ := call(t, player, http.MethodGet, target, "", params, handler.GetStash); status != http.StatusNotFound && status != http.StatusForbidden {
		t.Fatalf("a player away from the table read the stash with its access: %d", status)
	}
	status, own := call(t, dungeonMaster, http.MethodGet, target, "", params, handler.GetStash)
	if status != http.StatusOK {
		t.Fatalf("the dungeon master was refused the stash: %d %+v", status, own.Error)
	}
	wantAccess(t, "the dungeon master", getAccess(t, getRow(t, own)), true)
}

func TestAPlayerSeatedAfterTheStashWasOpenedReadsItSetsItsCoinAndTakesFromIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("PutStash: %d", status)
	}
	seatPlayer(t, campaignID)
	if status, read := getStash(t, player, campaignID); status != http.StatusOK || read.Revision != 1 || len(read.Items) != 2 || read.Coin["gp"] != 120 {
		t.Fatalf("a player seated after the stash was opened does not read it: %d %+v", status, read)
	}
	params := map[string]string{"id": campaignID}
	if status, answer := call(t, player, http.MethodPut, "/", `{"revision":1,"coin":{"gp":100}}`, params, handler.PutStashCoin); status != http.StatusOK {
		t.Fatalf("a player seated after the stash was opened could not set its coin: %d %+v", status, answer.Error)
	}
	characterID := postCharacter(t, player, "Pip")
	postCampaignCharacter(t, player, campaignID, characterID)
	sheet := getSheet(t, player, characterID)
	body := `{"revision":2,"character_id":"` + characterID + `","character_revision":` + strconv.Itoa(sheet.Revision) + `,"item_id":"potion","quantity":1}`
	if status, answer := call(t, player, http.MethodPost, "/", body, params, handler.PostStashTake); status != http.StatusOK {
		t.Fatalf("a player seated after the stash was opened could not take from it: %d %+v", status, answer.Error)
	}
	_, stash := getStash(t, dungeonMaster, campaignID)
	sheet = getSheet(t, player, characterID)
	if stash.Revision != 3 || stash.Coin["gp"] != 100 || stash.Items[0]["quantity"] != float64(1) {
		t.Fatalf("the stash does not hold the coin set and one potion less: %+v", stash)
	}
	if len(sheet.Character.Inventory) != 1 || sheet.Character.Inventory[0]["id"] != "potion" {
		t.Fatalf("the potion is not in the sheet: %+v", sheet.Character.Inventory)
	}
}

func TestAnUnseatedPlayerNeitherReadsNorWritesTheStashTheyDidNotOpen(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	if status, _ := putStash(t, dungeonMaster, campaignID, stashLoot); status != http.StatusCreated {
		t.Fatalf("PutStash: %d", status)
	}
	if status, _ := getStash(t, player, campaignID); status != http.StatusOK {
		t.Fatalf("a seated player was refused the stash: %d", status)
	}
	params := map[string]string{"id": campaignID}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "user_id": player.String()}, handler.DeleteCampaignPlayer); status != http.StatusOK {
		t.Fatalf("DeleteCampaignPlayer: %d", status)
	}
	if status, _ := getStash(t, player, campaignID); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("an unseated player read the stash: %d", status)
	}
	if status, _ := putStash(t, player, campaignID, `{"revision":1,"coin":{"gp":0}}`); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("an unseated player wrote the stash: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"revision":1,"coin":{"gp":0}}`, params, handler.PutStashCoin); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("an unseated player set the stash coin: %d", status)
	}
	if _, read := getStash(t, dungeonMaster, campaignID); read.Revision != 1 || read.Coin["gp"] != 120 || len(read.Items) != 2 {
		t.Fatalf("a refused write changed the stash: %+v", read)
	}
}
