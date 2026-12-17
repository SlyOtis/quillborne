package test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
)

func postSpell(t *testing.T, actor uuid.UUID, body string) string {
	t.Helper()
	status, made := call(t, actor, http.MethodPost, "/api/spell", body, nil, handler.PostSpell)
	if status != http.StatusCreated {
		t.Fatalf("PostSpell: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func TestAPlayersOwnSpellIsReadWrittenAndDeletedByThemAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	spellID := postSpell(t, dungeonMaster, `{"name":"Ember Lance","level":2,"components":["V","S"],"is_concentration":true,"classes":["Wizard"],"source_page":7}`)
	params := map[string]string{"id": spellID}

	status, answer := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("the writer was refused their spell: %d %+v", status, answer.Error)
	}
	var view struct {
		UserID          string   `json:"user_id"`
		Level           int      `json:"level"`
		Components      []string `json:"components"`
		IsConcentration bool     `json:"is_concentration"`
		Classes         []string `json:"classes"`
		Tags            []string `json:"tags"`
		SourcePage      int      `json:"source_page"`
	}
	if err := json.Unmarshal(answer.Data, &view); err != nil || view.UserID != dungeonMaster.String() || view.Level != 2 || len(view.Components) != 2 || !view.IsConcentration || len(view.Classes) != 1 || view.Tags == nil || view.SourcePage != 7 {
		t.Fatalf("a new spell answered %s", string(answer.Data))
	}
	if _, mine := call(t, dungeonMaster, http.MethodGet, "/api/spell", "", nil, handler.GetSpells); !listed(t, mine, spellID) {
		t.Fatalf("the writer's list lacks their spell")
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("another player read the spell: %d", status)
	}
	if _, theirs := call(t, player, http.MethodGet, "/api/spell?user_id="+dungeonMaster.String(), "", nil, handler.GetSpells); listed(t, theirs, spellID) {
		t.Fatalf("another player's list holds the spell")
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"name":"Mine now"}`, params, handler.PutSpell); status != http.StatusForbidden {
		t.Fatalf("another player changed the spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusForbidden {
		t.Fatalf("another player deleted the spell: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Ember Lance, Greater","level":3}`, params, handler.PutSpell); status != http.StatusOK {
		t.Fatalf("the writer could not change their spell: %d %+v", status, answer.Error)
	}
	_, changed := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetSpell)
	var after struct {
		Name       string   `json:"name"`
		Level      int      `json:"level"`
		Components []string `json:"components"`
	}
	if err := json.Unmarshal(changed.Data, &after); err != nil || after.Name != "Ember Lance, Greater" || after.Level != 3 || len(after.Components) != 2 {
		t.Fatalf("the next read did not answer the change: %s", string(changed.Data))
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusOK {
		t.Fatalf("the writer could not delete their spell: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("a deleted spell was still read: %d", status)
	}
}

func TestACampaignsSpellIsReadByItsTableAndWrittenByItsDungeonMasterAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	campaignID := postCampaign(t)
	if status, _ := call(t, player, http.MethodPost, "/api/spell", `{"name":"Gatecrash","owner_id":"`+campaignID+`"}`, nil, handler.PostSpell); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table wrote a spell into it: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/api/spell?owner_id="+campaignID, "", nil, handler.GetSpells); status == http.StatusOK {
		t.Fatalf("a player away from the table listed its spells")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/api/spell?owner_id=not-an-id", "", nil, handler.GetSpells); status != http.StatusBadRequest {
		t.Fatalf("a bad owner_id answered %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/api/spell", `{"name":"Open Secret","is_public":true,"owner_id":"`+campaignID+`"}`, nil, handler.PostSpell); status != http.StatusBadRequest {
		t.Fatalf("a public campaign spell answered %d, want 400", status)
	}
	spellID := postSpell(t, dungeonMaster, `{"name":"Moss Ward","school":"Abjuration","owner_id":"`+campaignID+`"}`)
	params := map[string]string{"id": spellID}

	status, answer := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("the dungeon master was refused the campaign's spell: %d %+v", status, answer.Error)
	}
	var view struct {
		OwnerID  string `json:"owner_id"`
		IsPublic bool   `json:"is_public"`
	}
	if err := json.Unmarshal(answer.Data, &view); err != nil || view.OwnerID != campaignID || view.IsPublic {
		t.Fatalf("the campaign's spell is not the campaign's: %s", string(answer.Data))
	}
	if _, table := call(t, dungeonMaster, http.MethodGet, "/api/spell?owner_id="+campaignID, "", nil, handler.GetSpells); !listed(t, table, spellID) {
		t.Fatalf("the campaign's list lacks its spell")
	}
	if _, mine := call(t, dungeonMaster, http.MethodGet, "/api/spell", "", nil, handler.GetSpells); listed(t, mine, spellID) {
		t.Fatalf("the dungeon master's own list holds the campaign's spell")
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"is_public":true}`, params, handler.PutSpell); status != http.StatusBadRequest {
		t.Fatalf("a campaign spell made public answered %d, want 400", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("a player away from the table read its spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"name":"Mine now"}`, params, handler.PutSpell); status != http.StatusForbidden {
		t.Fatalf("a player away from the table changed its spell: %d", status)
	}

	seatPlayer(t, campaignID)
	if status, answer := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusOK {
		t.Fatalf("a seated player was refused the campaign's spell: %d %+v", status, answer.Error)
	}
	if status, table := call(t, player, http.MethodGet, "/api/spell?owner_id="+campaignID, "", nil, handler.GetSpells); status != http.StatusOK || !listed(t, table, spellID) {
		t.Fatalf("a seated player's list of the campaign lacks its spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"name":"Mine now"}`, params, handler.PutSpell); status != http.StatusForbidden {
		t.Fatalf("a seated player changed the campaign's spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusForbidden {
		t.Fatalf("a seated player deleted the campaign's spell: %d", status)
	}

	playerSpellID := postSpell(t, player, `{"name":"Pip's Glimmer","owner_id":"`+campaignID+`"}`)
	playerParams := map[string]string{"id": playerSpellID}
	if status, answer := call(t, dungeonMaster, http.MethodGet, "/", "", playerParams, handler.GetSpell); status != http.StatusOK {
		t.Fatalf("the dungeon master was refused a spell a player wrote at the table: %d %+v", status, answer.Error)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Pip's Glimmer, Tamed","level":1}`, playerParams, handler.PutSpell); status != http.StatusOK {
		t.Fatalf("the dungeon master could not change a spell a player wrote at the table: %d %+v", status, answer.Error)
	}
	_, changed := call(t, player, http.MethodGet, "/", "", playerParams, handler.GetSpell)
	var after struct {
		Name  string `json:"name"`
		Level int    `json:"level"`
	}
	if err := json.Unmarshal(changed.Data, &after); err != nil || after.Name != "Pip's Glimmer, Tamed" || after.Level != 1 {
		t.Fatalf("the next read did not answer the dungeon master's change: %s", string(changed.Data))
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", playerParams, handler.DeleteSpell); status != http.StatusOK {
		t.Fatalf("the dungeon master could not delete a spell a player wrote at the table: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", playerParams, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("a deleted spell was still read: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusOK {
		t.Fatalf("the dungeon master could not delete the campaign's spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("a deleted spell was still read by the table: %d", status)
	}
}

func TestAPublicSpellIsReadByEveryPlayerAndWrittenByItsWriterAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	spellID := postSpell(t, dungeonMaster, `{"name":"Hearthlight","level":0,"is_public":true}`)
	params := map[string]string{"id": spellID}

	status, answer := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("a player was refused a public spell: %d %+v", status, answer.Error)
	}
	var view struct {
		IsPublic bool `json:"is_public"`
	}
	if err := json.Unmarshal(answer.Data, &view); err != nil || !view.IsPublic {
		t.Fatalf("a public spell answered %s", string(answer.Data))
	}
	if _, theirs := call(t, player, http.MethodGet, "/api/spell?user_id="+dungeonMaster.String(), "", nil, handler.GetSpells); !listed(t, theirs, spellID) {
		t.Fatalf("a player's list lacks the public spell")
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"name":"Dimmed"}`, params, handler.PutSpell); status != http.StatusForbidden {
		t.Fatalf("a player changed another's public spell: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusForbidden {
		t.Fatalf("a player deleted another's public spell: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"is_public":false}`, params, handler.PutSpell); status != http.StatusOK {
		t.Fatalf("the writer could not make their spell private: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("a player still read the spell once it was made private: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteSpell); status != http.StatusOK {
		t.Fatalf("the writer could not delete their spell: %d", status)
	}
}

func TestASpellMadeByHandAnswersItsHomebrewMarkOnTheNextRead(t *testing.T) {
	requireStack(t)
	spellID := postSpell(t, dungeonMaster, `{"name":"Tallow Bolt","level":1,"is_homebrew":true}`)
	importedID := postSpell(t, dungeonMaster, `{"name":"Magic Missile","level":1,"source":"Basic Rules"}`)
	params := map[string]string{"id": spellID}
	read := func(params map[string]string) bool {
		t.Helper()
		status, answer := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetSpell)
		if status != http.StatusOK {
			t.Fatalf("GetSpell: %d %+v", status, answer.Error)
		}
		var view struct {
			IsHomebrew *bool `json:"is_homebrew"`
		}
		if err := json.Unmarshal(answer.Data, &view); err != nil || view.IsHomebrew == nil {
			t.Fatalf("a spell answered without is_homebrew: %s", string(answer.Data))
		}
		return *view.IsHomebrew
	}
	if !read(params) {
		t.Fatalf("a spell written with is_homebrew did not answer it on the next read")
	}
	if read(map[string]string{"id": importedID}) {
		t.Fatalf("a spell written without is_homebrew answered it set")
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Tallow Bolt, Banked"}`, params, handler.PutSpell); status != http.StatusOK {
		t.Fatalf("PutSpell: %d %+v", status, answer.Error)
	}
	if !read(params) {
		t.Fatalf("a change without is_homebrew cleared the mark")
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"is_homebrew":false}`, params, handler.PutSpell); status != http.StatusOK {
		t.Fatalf("PutSpell: %d %+v", status, answer.Error)
	}
	if read(params) {
		t.Fatalf("a spell changed to is_homebrew false still answered it set")
	}
}

func TestTheHomebrewFilterListsOnlyTheSpellsAPlayerMadeByHand(t *testing.T) {
	requireStack(t)
	homebrewID := postSpell(t, dungeonMaster, `{"name":"Wick Ward","is_homebrew":true}`)
	importedID := postSpell(t, dungeonMaster, `{"name":"Shield","source":"Basic Rules"}`)

	status, homebrew := call(t, dungeonMaster, http.MethodGet, "/api/spell?homebrew=true", "", nil, handler.GetSpells)
	if status != http.StatusOK {
		t.Fatalf("GetSpells?homebrew=true: %d %+v", status, homebrew.Error)
	}
	if !listed(t, homebrew, homebrewID) {
		t.Fatalf("the homebrew list lacks a spell made by hand")
	}
	if listed(t, homebrew, importedID) {
		t.Fatalf("the homebrew list holds an imported spell")
	}
	var rows []struct {
		IsHomebrew bool `json:"is_homebrew"`
	}
	if err := json.Unmarshal(homebrew.Data, &rows); err != nil {
		t.Fatalf("not a list of spells: %s", string(homebrew.Data))
	}
	for _, row := range rows {
		if !row.IsHomebrew {
			t.Fatalf("the homebrew list holds a spell without the mark: %s", string(homebrew.Data))
		}
	}
	if _, all := call(t, dungeonMaster, http.MethodGet, "/api/spell", "", nil, handler.GetSpells); !listed(t, all, homebrewID) || !listed(t, all, importedID) {
		t.Fatalf("the list without the filter lacks one of the two spells")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/api/spell?homebrew=maybe", "", nil, handler.GetSpells); status != http.StatusBadRequest {
		t.Fatalf("a bad homebrew answered %d, want 400", status)
	}
}

func TestAnotherPlayerFindsAPublicHomebrewSpellThroughTheFilterButNeverAPrivateOne(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	publicID := postSpell(t, dungeonMaster, `{"name":"Lantern Oath","is_homebrew":true,"is_public":true}`)
	privateID := postSpell(t, dungeonMaster, `{"name":"Cellar Hush","is_homebrew":true}`)

	status, theirs := call(t, player, http.MethodGet, "/api/spell?user_id="+dungeonMaster.String()+"&homebrew=true", "", nil, handler.GetSpells)
	if status != http.StatusOK {
		t.Fatalf("a player was refused another's homebrew list: %d %+v", status, theirs.Error)
	}
	if !listed(t, theirs, publicID) {
		t.Fatalf("another player's homebrew list lacks a public homebrew spell")
	}
	if listed(t, theirs, privateID) {
		t.Fatalf("another player's homebrew list holds a private homebrew spell")
	}
}

func TestASpellAnswersEachReaderWhatTheyMayDoWithIt(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	privateID := postSpell(t, dungeonMaster, `{"name":"Cinder Whisper","level":1}`)
	publicID := postSpell(t, dungeonMaster, `{"name":"Hearth Ward","level":1,"is_public":true}`)
	private := map[string]string{"id": privateID}
	public := map[string]string{"id": publicID}

	if status, _ := call(t, player, http.MethodGet, "/api/spell/"+privateID+"?with=access", "", private, handler.GetSpell); status != http.StatusNotFound {
		t.Fatalf("another player read the spell with its access: %d", status)
	}
	status, own := call(t, dungeonMaster, http.MethodGet, "/api/spell/"+privateID+"?with=access", "", private, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("the writer was refused their spell: %d %+v", status, own.Error)
	}
	wantAccess(t, "the writer of a private spell", getAccess(t, getRow(t, own)), true)
	status, made := call(t, dungeonMaster, http.MethodGet, "/api/spell/"+publicID+"?with=access", "", public, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("the writer was refused their public spell: %d %+v", status, made.Error)
	}
	wantAccess(t, "the writer of a public spell", getAccess(t, getRow(t, made)), true)
	status, read := call(t, player, http.MethodGet, "/api/spell/"+publicID+"?with=access", "", public, handler.GetSpell)
	if status != http.StatusOK {
		t.Fatalf("another player was refused the public spell: %d %+v", status, read.Error)
	}
	wantAccess(t, "another player", getAccess(t, getRow(t, read)), false)
}
