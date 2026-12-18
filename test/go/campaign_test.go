package test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"testing"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

func postCharacter(t *testing.T, actor uuid.UUID, name string) string {
	t.Helper()
	status, made := call(t, actor, http.MethodPost, "/api/character", `{"character":{"info":{"name":"`+name+`"}},"metadata":{"name":"`+name+`","level":1}}`, nil, handler.PostCharacter)
	if status != http.StatusCreated {
		t.Fatalf("PostCharacter: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func postCampaignCharacter(t *testing.T, actor uuid.UUID, campaignID, characterID string) {
	t.Helper()
	if status, answer := call(t, actor, http.MethodPost, "/", "", map[string]string{"id": campaignID, "character_id": characterID}, handler.PostCampaignCharacter); status != http.StatusOK {
		t.Fatalf("PostCampaignCharacter: %d %+v", status, answer.Error)
	}
}

func TestOnlyTheDungeonMasterClosesACampaign(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteCampaign); status != http.StatusForbidden {
		t.Fatalf("a player closed the campaign: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteCampaign); status != http.StatusOK {
		t.Fatalf("the dungeon master could not close their campaign: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetCampaign); status == http.StatusOK {
		t.Fatalf("a closed campaign is still read")
	}
	_, mine := call(t, dungeonMaster, http.MethodGet, "/api/campaign", "", nil, handler.GetCampaigns)
	if listed(t, mine, campaignID) {
		t.Fatalf("a closed campaign is still listed")
	}
}

func TestTheTableReadsTheSheetsSeatedAtIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	characterID := postCharacter(t, dungeonMaster, "Brann")
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)

	if status, _ := call(t, uuid.New(), http.MethodGet, "/", "", params, handler.GetCampaignCharacters); status == http.StatusOK {
		t.Fatalf("a stranger listed the table's sheets")
	}
	status, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetCampaignCharacters)
	if status != http.StatusOK || !listed(t, seen, characterID) {
		t.Fatalf("a seated player misses a sheet at the table: %d", status)
	}
	leave := map[string]string{"id": campaignID, "character_id": characterID}
	if status, _ := call(t, player, http.MethodDelete, "/", "", leave, handler.DeleteCampaignCharacter); status != http.StatusForbidden {
		t.Fatalf("a player removed another's sheet from the table: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", leave, handler.DeleteCampaignCharacter); status != http.StatusOK {
		t.Fatalf("the owner could not take their sheet from the table: %d", status)
	}
	_, after := call(t, player, http.MethodGet, "/", "", params, handler.GetCampaignCharacters)
	if listed(t, after, characterID) {
		t.Fatalf("a sheet that left the table is still listed")
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", map[string]string{"id": characterID}, handler.GetCharacter); status == http.StatusOK {
		t.Fatalf("a player still reads a sheet that left the table")
	}
}

func TestOnlyTheDungeonMasterTearsUpAMap(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	_, made := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The vale","is_visible":true}`, params, handler.PostMap)
	mapID := id(t, made)
	status, child := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The keep","parent_map_id":"`+mapID+`"}`, params, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap child: %d %+v", status, child.Error)
	}
	childID := id(t, child)
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}
	if status, _ := call(t, player, http.MethodDelete, "/", "", mapParams, handler.DeleteMap); status != http.StatusForbidden {
		t.Fatalf("a player tore up a map: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", mapParams, handler.DeleteMap); status != http.StatusOK {
		t.Fatalf("the dungeon master could not tear up a map: %d", status)
	}
	_, left := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
	if listed(t, left, mapID) || listed(t, left, childID) {
		t.Fatalf("a torn up map or its child is still listed")
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", mapParams, handler.DeleteMap); status == http.StatusOK {
		t.Fatalf("a torn up map was torn up again")
	}
}

func TestAnEncounterReachesTheTableOnlyWhenShared(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	if status, _ := call(t, uuid.New(), http.MethodPost, "/", `{"title":"Ambush"}`, params, handler.PostEncounter); status == http.StatusCreated {
		t.Fatalf("a stranger opened an encounter at the table")
	}
	status, made := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"Ambush","round":2,"combatants":[{"id":"g1","name":"Goblin"}]}`, params, handler.PostEncounter)
	if status != http.StatusCreated {
		t.Fatalf("PostEncounter: %d %+v", status, made.Error)
	}
	encounterID := id(t, made)
	encounterParams := map[string]string{"id": campaignID, "encounter_id": encounterID}
	table := []string{campaignID}
	pip := []string{player.String()}
	expectShare(t, "a new encounter", getRow(t, made), []string{}, []string{})
	if status, _ := call(t, uuid.New(), http.MethodGet, "/", "", params, handler.GetEncounters); status == http.StatusOK {
		t.Fatalf("a stranger listed the table's encounters")
	}
	_, hidden := call(t, player, http.MethodGet, "/", "", params, handler.GetEncounters)
	if listed(t, hidden, encounterID) {
		t.Fatalf("a player read an encounter the dungeon master kept to themself")
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", encounterParams, handler.GetEncounter); status != http.StatusForbidden {
		t.Fatalf("a player opened an encounter the dungeon master kept to themself: %d", status)
	}
	status, opened := call(t, dungeonMaster, http.MethodGet, "/?with=access", "", encounterParams, handler.GetEncounter)
	if status != http.StatusOK {
		t.Fatalf("the dungeon master could not open their encounter: %d %+v", status, opened.Error)
	}
	if row := getRow(t, opened); row["id"] != encounterID || row["title"] != "Ambush" || row["access"] == nil {
		t.Fatalf("the dungeon master opened %v", row)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": postCampaign(t), "encounter_id": encounterID}, handler.GetEncounter); status != http.StatusNotFound {
		t.Fatalf("an encounter was opened through a campaign that does not keep it: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": campaignID, "encounter_id": uuid.NewString()}, handler.GetEncounter); status != http.StatusNotFound {
		t.Fatalf("an unknown encounter answered %d", status)
	}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":["`+campaignID+`"],"round":3}`, encounterParams, handler.PutEncounter)
	if status != http.StatusOK {
		t.Fatalf("PutEncounter share: %d %+v", status, answer.Error)
	}
	expectShare(t, "the share's answer", getRow(t, answer), []string{}, table)
	_, shared := call(t, player, http.MethodGet, "/", "", params, handler.GetEncounters)
	if !listed(t, shared, encounterID) {
		t.Fatalf("a seated player misses an encounter shared with the table")
	}
	expectShare(t, "the seated player's list of encounters", found(t, shared, encounterID), []string{}, table)
	status, seen := call(t, player, http.MethodGet, "/", "", encounterParams, handler.GetEncounter)
	if status != http.StatusOK {
		t.Fatalf("a seated player was refused an encounter shared with the table: %d %+v", status, seen.Error)
	}
	expectShare(t, "the seated player's read of the encounter", getRow(t, seen), []string{}, table)

	status, named := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, encounterParams, handler.PutEncounter)
	if status != http.StatusOK {
		t.Fatalf("PutEncounter share user: %d %+v", status, named.Error)
	}
	expectShare(t, "a share of players alone", getRow(t, named), pip, table)
	status, turned := call(t, dungeonMaster, http.MethodPut, "/", `{"turn":1}`, encounterParams, handler.PutEncounter)
	if status != http.StatusOK {
		t.Fatalf("PutEncounter turn: %d %+v", status, turned.Error)
	}
	expectShare(t, "a change that names no share", getRow(t, turned), pip, table)
	status, untabled := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":[]}`, encounterParams, handler.PutEncounter)
	if status != http.StatusOK {
		t.Fatalf("PutEncounter unshare campaign: %d %+v", status, untabled.Error)
	}
	expectShare(t, "a share of campaigns alone", getRow(t, untabled), pip, []string{})
	_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetEncounters)
	expectShare(t, "the dungeon master's list of encounters", found(t, all, encounterID), pip, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", encounterParams, handler.GetEncounter); status != http.StatusOK {
		t.Fatalf("a player named in the share lost the encounter with the table's share: %d", status)
	}

	if status, _ := call(t, player, http.MethodPut, "/", `{"round":9}`, encounterParams, handler.PutEncounter); status != http.StatusForbidden {
		t.Fatalf("a player changed the dungeon master's encounter: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", encounterParams, handler.DeleteEncounter); status != http.StatusForbidden {
		t.Fatalf("a player struck the dungeon master's encounter: %d", status)
	}
	if status, _ := call(t, player, http.MethodPost, "/", `{"title":"Pip's skirmish"}`, params, handler.PostEncounter); status != http.StatusForbidden {
		t.Fatalf("a seated player opened an encounter at the table: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", encounterParams, handler.DeleteEncounter); status != http.StatusOK {
		t.Fatalf("the dungeon master could not strike their encounter: %d", status)
	}
	_, after := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetEncounters)
	if listed(t, after, encounterID) {
		t.Fatalf("a struck encounter is still listed")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", encounterParams, handler.GetEncounter); status != http.StatusNotFound {
		t.Fatalf("a struck encounter is still opened: %d", status)
	}
}

func TestASongReachesTheTableOnlyWhenShared(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	target := "/api/song?owner_id=" + campaignID
	if status, _ := call(t, uuid.New(), http.MethodPost, "/api/song", `{"title":"Dirge","owner_id":"`+campaignID+`"}`, nil, handler.PostSong); status == http.StatusCreated {
		t.Fatalf("a stranger added a song to the table")
	}
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/song", `{"title":"Dirge","address":"https://example.test/dirge.ogg","duration":120,"owner_id":"`+campaignID+`"}`, nil, handler.PostSong)
	if status != http.StatusCreated {
		t.Fatalf("PostSong: %d %+v", status, made.Error)
	}
	songID := id(t, made)
	songParams := map[string]string{"id": songID}
	table := []string{campaignID}
	pip := []string{player.String()}
	expectShare(t, "a new song", getRow(t, made), []string{}, []string{})
	if status, _ := call(t, uuid.New(), http.MethodGet, target, "", nil, handler.GetSongs); status == http.StatusOK {
		t.Fatalf("a stranger listed the table's songs")
	}
	_, hidden := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs)
	if listed(t, hidden, songID) {
		t.Fatalf("a player read a song the dungeon master kept to themself")
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", songParams, handler.GetSong); status != http.StatusForbidden {
		t.Fatalf("a player opened a song the dungeon master kept to themself: %d", status)
	}
	status, opened := call(t, dungeonMaster, http.MethodGet, "/?with=access", "", songParams, handler.GetSong)
	if status != http.StatusOK {
		t.Fatalf("the dungeon master could not open their song: %d %+v", status, opened.Error)
	}
	if row := getRow(t, opened); row["id"] != songID || row["title"] != "Dirge" || row["access"] == nil {
		t.Fatalf("the dungeon master opened %v", row)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": uuid.NewString()}, handler.GetSong); status != http.StatusNotFound {
		t.Fatalf("an unknown song answered %d", status)
	}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":["`+campaignID+`"]}`, songParams, handler.PutSong)
	if status != http.StatusOK {
		t.Fatalf("PutSong share: %d %+v", status, answer.Error)
	}
	expectShare(t, "the share's answer", getRow(t, answer), []string{}, table)
	_, shared := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs)
	if !listed(t, shared, songID) {
		t.Fatalf("a seated player misses a song shared with the table")
	}
	expectShare(t, "the seated player's list of songs", found(t, shared, songID), []string{}, table)
	status, seen := call(t, player, http.MethodGet, "/", "", songParams, handler.GetSong)
	if status != http.StatusOK {
		t.Fatalf("a seated player was refused a song shared with the table: %d %+v", status, seen.Error)
	}
	expectShare(t, "the seated player's read of the song", getRow(t, seen), []string{}, table)

	status, named := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, songParams, handler.PutSong)
	if status != http.StatusOK {
		t.Fatalf("PutSong share user: %d %+v", status, named.Error)
	}
	expectShare(t, "a share of players alone", getRow(t, named), pip, table)
	status, retitled := call(t, dungeonMaster, http.MethodPut, "/", `{"title":"Dirge of the vale"}`, songParams, handler.PutSong)
	if status != http.StatusOK {
		t.Fatalf("PutSong title: %d %+v", status, retitled.Error)
	}
	expectShare(t, "a change that names no share", getRow(t, retitled), pip, table)
	status, untabled := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":[]}`, songParams, handler.PutSong)
	if status != http.StatusOK {
		t.Fatalf("PutSong unshare campaign: %d %+v", status, untabled.Error)
	}
	expectShare(t, "a share of campaigns alone", getRow(t, untabled), pip, []string{})
	_, all := call(t, dungeonMaster, http.MethodGet, target, "", nil, handler.GetSongs)
	expectShare(t, "the dungeon master's list of songs", found(t, all, songID), pip, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", songParams, handler.GetSong); status != http.StatusOK {
		t.Fatalf("a player named in the share lost the song with the table's share: %d", status)
	}

	if status, _ := call(t, player, http.MethodPut, "/", `{"title":"Mine"}`, songParams, handler.PutSong); status != http.StatusForbidden {
		t.Fatalf("a player changed the dungeon master's song: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", songParams, handler.DeleteSong); status != http.StatusForbidden {
		t.Fatalf("a player removed the dungeon master's song: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", songParams, handler.DeleteSong); status != http.StatusOK {
		t.Fatalf("the dungeon master could not remove their song: %d", status)
	}
	_, after := call(t, dungeonMaster, http.MethodGet, target, "", nil, handler.GetSongs)
	if listed(t, after, songID) {
		t.Fatalf("a removed song is still listed")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", songParams, handler.GetSong); status != http.StatusNotFound {
		t.Fatalf("a removed song is still opened: %d", status)
	}
}

func TestASeatedPlayerListsACampaignsSongsAndAddsOne(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	target := "/api/song?owner_id=" + campaignID
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/song", `{"title":"Overture","owner_id":"`+campaignID+`","share_campaigns":["`+campaignID+`"]}`, nil, handler.PostSong)
	if status != http.StatusCreated {
		t.Fatalf("PostSong: %d %+v", status, made.Error)
	}
	status, table := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs)
	if status != http.StatusOK || !listed(t, table, id(t, made)) {
		t.Fatalf("a seated player's list of the table lacks its song: %d %+v", status, table.Error)
	}
	status, added := call(t, player, http.MethodPost, "/api/song", `{"title":"Refrain","owner_id":"`+campaignID+`"}`, nil, handler.PostSong)
	if status != http.StatusCreated {
		t.Fatalf("a seated player could not add a song to the table: %d %+v", status, added.Error)
	}
	var song struct {
		OwnerID string `json:"owner_id"`
		UserID  string `json:"user_id"`
	}
	if err := json.Unmarshal(added.Data, &song); err != nil || song.OwnerID != campaignID || song.UserID != player.String() {
		t.Fatalf("a song added to the table answered %s", string(added.Data))
	}
	if _, theirs := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs); !listed(t, theirs, id(t, added)) {
		t.Fatalf("the seated player's list of the table lacks the song they added")
	}
	if _, own := call(t, player, http.MethodGet, "/api/song", "", nil, handler.GetSongs); listed(t, own, id(t, added)) {
		t.Fatalf("a song kept by the table is listed among the player's own")
	}
}

func TestAPlayerWhoIsNotSeatedIsRefusedACampaignsSongs(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	target := "/api/song?owner_id=" + campaignID
	if status, _ := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs); status != http.StatusForbidden {
		t.Fatalf("a player away from the table listed its songs: %d", status)
	}
	if status, _ := call(t, player, http.MethodPost, "/api/song", `{"title":"Stowaway","owner_id":"`+campaignID+`"}`, nil, handler.PostSong); status != http.StatusForbidden {
		t.Fatalf("a player away from the table added a song to it: %d", status)
	}
}

func TestAPlayersOwnSongIsListedForThemAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	campaignID := postCampaign(t)
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/song", `{"title":"Lullaby","address":"https://example.test/lullaby.ogg","duration":60}`, nil, handler.PostSong)
	if status != http.StatusCreated {
		t.Fatalf("PostSong: %d %+v", status, made.Error)
	}
	songID := id(t, made)
	params := map[string]string{"id": songID}
	var song struct {
		OwnerID string `json:"owner_id"`
		UserID  string `json:"user_id"`
	}
	if err := json.Unmarshal(made.Data, &song); err != nil || song.OwnerID != os.Getenv("SERVER_OWNER_ID") || song.UserID != dungeonMaster.String() {
		t.Fatalf("a player's own song answered %s", string(made.Data))
	}
	if _, mine := call(t, dungeonMaster, http.MethodGet, "/api/song", "", nil, handler.GetSongs); !listed(t, mine, songID) {
		t.Fatalf("the player's own list lacks their song")
	}
	if _, table := call(t, dungeonMaster, http.MethodGet, "/api/song?owner_id="+campaignID, "", nil, handler.GetSongs); listed(t, table, songID) {
		t.Fatalf("a player's own song is listed among a campaign's")
	}
	if _, theirs := call(t, player, http.MethodGet, "/api/song", "", nil, handler.GetSongs); listed(t, theirs, songID) {
		t.Fatalf("another player's list holds the song")
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"title":"Mine"}`, params, handler.PutSong); status != http.StatusForbidden {
		t.Fatalf("another player changed the song: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteSong); status != http.StatusForbidden {
		t.Fatalf("another player removed the song: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteSong); status != http.StatusOK {
		t.Fatalf("the player could not remove their own song: %d", status)
	}
}

func TestARequestWhoseClientLeftIsNeverAnsweredAsARefusal(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	target := "/api/song?owner_id=" + campaignID
	if status, answer := call(t, player, http.MethodGet, target, "", nil, handler.GetSongs); status != http.StatusOK {
		t.Fatalf("a seated player could not list the table's songs: %d %+v", status, answer.Error)
	}
	status, _ := call(t, player, http.MethodGet, target, "", nil, func(ctx *echo.Context) error {
		left, cancel := context.WithCancel(ctx.Request().Context())
		cancel()
		ctx.SetRequest(ctx.Request().WithContext(left))
		return handler.GetSongs(ctx)
	})
	if status == http.StatusForbidden || status == http.StatusNotFound {
		t.Fatalf("a request whose client left was answered as a refusal: %d", status)
	}
}

func TestACreateWhoseClientLeftIsNeverAnsweredAsARefusal(t *testing.T) {
	requireStack(t)
	body := `{"system":"dnd5e","name":"Gloomstalker"}`
	if status, answer := call(t, dungeonMaster, http.MethodPost, "/api/monster", body, nil, handler.PostMonster); status != http.StatusCreated {
		t.Fatalf("PostMonster: %d %+v", status, answer.Error)
	}
	status, _ := call(t, dungeonMaster, http.MethodPost, "/api/monster", body, nil, func(ctx *echo.Context) error {
		left, cancel := context.WithCancel(ctx.Request().Context())
		cancel()
		ctx.SetRequest(ctx.Request().WithContext(left))
		return handler.PostMonster(ctx)
	})
	if status == http.StatusForbidden || status == http.StatusNotFound {
		t.Fatalf("a create whose client left was answered as a refusal: %d", status)
	}
}

func TestAChatEntryIsEditedAndDeletedByItsAuthorAndNeverByAnotherSeatedPlayer(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	entries := []struct {
		name    string
		author  uuid.UUID
		refused bool
		id      string
	}{
		{"Pip's shown entry", player, false, postChatEntry(t, player, campaignID, `{"author_name":"Pip","kind":"message","body":"Hello"}`)},
		{"Pip's hidden entry", player, false, postChatEntry(t, player, campaignID, `{"author_name":"Pip","kind":"message","body":"A whisper","is_hidden":true}`)},
		{"Testy's shown entry", dungeonMaster, true, postChatEntry(t, dungeonMaster, campaignID, `{"author_name":"DM","kind":"message","body":"Welcome"}`)},
		{"Testy's hidden entry", dungeonMaster, true, postChatEntry(t, dungeonMaster, campaignID, `{"author_name":"DM","kind":"message","body":"A secret","is_hidden":true}`)},
	}

	for _, entry := range entries {
		if !entry.refused {
			continue
		}
		if status := putChatEntry(t, player, campaignID, entry.id, `{"body":"Rewritten"}`); status != http.StatusForbidden {
			t.Fatalf("a seated player edited %s: %d", entry.name, status)
		}
		if status := deleteChatEntry(t, player, campaignID, entry.id); status != http.StatusForbidden {
			t.Fatalf("a seated player deleted %s: %d", entry.name, status)
		}
		if row := getChatEntry(t, entry.author, campaignID, entry.id); row == nil || row["body"] == "Rewritten" {
			t.Fatalf("%s changed after the refusals: %v", entry.name, row)
		}
	}

	for _, entry := range entries {
		status, edited := call(t, entry.author, http.MethodPut, "/", `{"body":"Said again"}`, map[string]string{"id": campaignID, "entry_id": entry.id}, handler.PutChatEntry)
		if status != http.StatusOK {
			t.Fatalf("the author could not edit %s: %d %+v", entry.name, status, edited.Error)
		}
		var answered struct {
			Body string `json:"body"`
		}
		if err := json.Unmarshal(edited.Data, &answered); err != nil || answered.Body != "Said again" {
			t.Fatalf("the edit of %s did not land: %s", entry.name, string(edited.Data))
		}
		if row := getChatEntry(t, entry.author, campaignID, entry.id); row == nil || row["body"] != "Said again" {
			t.Fatalf("the next read of %s does not answer the edit: %v", entry.name, row)
		}
		if status := deleteChatEntry(t, entry.author, campaignID, entry.id); status != http.StatusOK {
			t.Fatalf("the author could not delete %s: %d", entry.name, status)
		}
		if row := getChatEntry(t, entry.author, campaignID, entry.id); row != nil {
			t.Fatalf("%s is still listed after its author deleted it: %v", entry.name, row)
		}
	}

	unknown := uuid.NewString()
	if status := putChatEntry(t, player, campaignID, unknown, `{"body":"Gone"}`); status != http.StatusNotFound {
		t.Fatalf("an unknown entry was edited: %d", status)
	}
	if status := deleteChatEntry(t, player, campaignID, unknown); status != http.StatusNotFound {
		t.Fatalf("an unknown entry was deleted: %d", status)
	}
}

func postChatEntry(t testing.TB, actor uuid.UUID, campaignID, body string) string {
	t.Helper()
	status, made := call(t, actor, http.MethodPost, "/", body, map[string]string{"id": campaignID}, handler.PostChatEntry)
	if status != http.StatusCreated {
		t.Fatalf("PostChatEntry: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func putChatEntry(t testing.TB, actor uuid.UUID, campaignID, entryID, body string) int {
	t.Helper()
	status, _ := call(t, actor, http.MethodPut, "/", body, map[string]string{"id": campaignID, "entry_id": entryID}, handler.PutChatEntry)
	return status
}

func deleteChatEntry(t testing.TB, actor uuid.UUID, campaignID, entryID string) int {
	t.Helper()
	status, _ := call(t, actor, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "entry_id": entryID}, handler.DeleteChatEntry)
	return status
}

func getChatEntry(t *testing.T, actor uuid.UUID, campaignID, entryID string) map[string]any {
	t.Helper()
	_, chat := call(t, actor, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetChatEntries)
	return found(t, chat, entryID)
}

func TestAHiddenChatEntryIsReadByItsAuthorAndTheDungeonMasterAndNeverShownByAnotherSeatedPlayer(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	pipsID := postChatEntry(t, player, campaignID, `{"author_name":"Pip","kind":"message","body":"A whisper","is_hidden":true}`)
	testysID := postChatEntry(t, dungeonMaster, campaignID, `{"author_name":"DM","kind":"roll","is_hidden":true,"formula":"1d20","dice":[3],"roll":3,"total":3}`)
	lists := func(when, who string, actor uuid.UUID, entryID string, hidden any) {
		t.Helper()
		row := getChatEntry(t, actor, campaignID, entryID)
		if hidden == nil {
			if row != nil {
				t.Fatalf("%s: %s lists an entry kept from the table: %v", when, who, row)
			}
			return
		}
		if row == nil || row["is_hidden"] != hidden {
			t.Fatalf("%s: %s does not list the entry with is_hidden %v: %v", when, who, hidden, row)
		}
	}

	lists("posted hidden", "its author", player, pipsID, true)
	lists("posted hidden", "the dungeon master", dungeonMaster, pipsID, true)
	lists("posted hidden", "its author, the dungeon master,", dungeonMaster, testysID, true)
	lists("posted hidden", "a seated player", player, testysID, nil)

	if status := putChatEntry(t, player, campaignID, testysID, `{"is_hidden":false}`); status != http.StatusForbidden {
		t.Fatalf("a seated player showed the dungeon master's hidden entry: %d", status)
	}
	lists("after the refused reveal", "a seated player", player, testysID, nil)

	for _, step := range []struct {
		when, body string
		seen       any
	}{
		{"shown by its author", `{"is_hidden":false}`, false},
		{"hidden again by its author", `{"is_hidden":true}`, nil},
	} {
		if status := putChatEntry(t, dungeonMaster, campaignID, testysID, step.body); status != http.StatusOK {
			t.Fatalf("%s: PutChatEntry %s: %d", step.when, step.body, status)
		}
		lists(step.when, "a seated player", player, testysID, step.seen)
		lists(step.when, "its author", dungeonMaster, testysID, step.seen == nil)
	}

	if status := putChatEntry(t, player, campaignID, pipsID, `{"is_hidden":false}`); status != http.StatusOK {
		t.Fatalf("a player could not show their own hidden entry: %d", status)
	}
	lists("shown by its author", "the dungeon master", dungeonMaster, pipsID, false)
}

func TestTheDungeonMasterOwnsEveryRollAndRevealsHidesEditsAndDeletesIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	lists := func(when string, actor uuid.UUID, entryID string, field string, want any) {
		t.Helper()
		row := getChatEntry(t, actor, campaignID, entryID)
		if row == nil || row[field] != want {
			t.Fatalf("%s: the entry is not listed with %s %v: %v", when, field, want, row)
		}
	}

	rollID := postChatEntry(t, player, campaignID, `{"author_name":"Pip","kind":"roll","is_hidden":true,"formula":"1d20","dice":[3],"roll":3,"total":3}`)
	lists("posted hidden", player, rollID, "is_hidden", true)
	for _, step := range []struct {
		when, body string
		hidden     bool
	}{
		{"revealed by the dungeon master", `{"is_hidden":false}`, false},
		{"hidden again by the dungeon master", `{"is_hidden":true}`, true},
	} {
		if status := putChatEntry(t, dungeonMaster, campaignID, rollID, step.body); status != http.StatusOK {
			t.Fatalf("%s: PutChatEntry %s: %d", step.when, step.body, status)
		}
		lists(step.when, dungeonMaster, rollID, "is_hidden", step.hidden)
		lists(step.when, player, rollID, "is_hidden", step.hidden)
	}

	messageID := postChatEntry(t, player, campaignID, `{"author_name":"Pip","kind":"message","body":"Hello"}`)
	if status := putChatEntry(t, dungeonMaster, campaignID, messageID, `{"body":"Said by the table"}`); status != http.StatusOK {
		t.Fatalf("the dungeon master could not edit a player's entry: %d", status)
	}
	lists("edited by the dungeon master", player, messageID, "body", "Said by the table")
	if status := deleteChatEntry(t, dungeonMaster, campaignID, messageID); status != http.StatusOK {
		t.Fatalf("the dungeon master could not delete a player's entry: %d", status)
	}
	if row := getChatEntry(t, player, campaignID, messageID); row != nil {
		t.Fatalf("a player's entry is still listed after the dungeon master deleted it: %v", row)
	}

	testysID := postChatEntry(t, dungeonMaster, campaignID, `{"author_name":"DM","kind":"message","body":"Welcome"}`)
	if status := putChatEntry(t, player, campaignID, testysID, `{"body":"Rewritten"}`); status != http.StatusForbidden {
		t.Fatalf("a seated player edited the dungeon master's entry: %d", status)
	}
	if status := deleteChatEntry(t, player, campaignID, testysID); status != http.StatusForbidden {
		t.Fatalf("a seated player deleted the dungeon master's entry: %d", status)
	}
	lists("after the refusals", player, testysID, "body", "Welcome")
}

func TestACampaignIsAnOrganizationThatOwnsItsRows(t *testing.T) {
	requireStack(t)
	ctx := context.Background()
	home := uuid.MustParse(os.Getenv("SERVER_OWNER_ID"))
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	campaign := db.Campaign{ID: uuid.MustParse(campaignID)}
	if err := db.Instance().NewSelect().Model(&campaign).WherePK().Scan(ctx); err != nil {
		t.Fatalf("campaign: %v", err)
	}
	organization, err := sdb.Instance().GetOrganization(ctx, campaign.ID)
	if err != nil {
		t.Fatalf("the campaign has no organization: %v", err)
	}
	var view struct {
		DmID      string   `json:"dm_id"`
		Name      string   `json:"name"`
		IsActive  bool     `json:"is_active"`
		PlayerIDs []string `json:"player_ids"`
		Settings  struct {
			ExperienceMode string `json:"experience_mode"`
		} `json:"settings"`
	}
	_, read := call(t, player, http.MethodGet, "/", "", params, handler.GetCampaign)
	if err := json.Unmarshal(read.Data, &view); err != nil {
		t.Fatalf("GetCampaign: %v", err)
	}
	if campaign.OwnerID != campaign.ID || organization.OwnerID != home || organization.Kind == nil || *organization.Kind != "campaign" || organization.Name != view.Name {
		t.Fatalf("the organization is not the campaign under the home organization: %+v", organization)
	}
	if view.DmID != dungeonMaster.String() || len(view.PlayerIDs) != 1 || view.PlayerIDs[0] != player.String() || !view.IsActive {
		t.Fatalf("the claims do not name the dungeon master and the players: %+v", view)
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.OBJECT_TYPE_ORGANIZATION, ObjectIDs: []uuid.UUID{organization.ID}})
	if err != nil {
		t.Fatalf("bindings: %v", err)
	}
	owners, seats := 0, 0
	for _, binding := range bindings {
		if binding.DeletedAt != nil || binding.EffectiveAccess == nil || *binding.EffectiveAccess&sdb.ACCESS_MEMBER == 0 {
			continue
		}
		if *binding.EffectiveAccess&sdb.ACCESS_OWNER != 0 {
			owners++
		} else {
			seats++
		}
	}
	if owners != 1 || seats != 1 {
		t.Fatalf("the organization binds %d owner claims and %d member claims", owners, seats)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"is_active":false,"settings":{"experience_mode":"milestone"}}`, params, handler.PutCampaign); status != http.StatusOK {
		t.Fatalf("PutCampaign settings: %d %+v", status, answer.Error)
	}
	_, read = call(t, player, http.MethodGet, "/", "", params, handler.GetCampaign)
	if err := json.Unmarshal(read.Data, &view); err != nil || view.IsActive || view.Settings.ExperienceMode != "milestone" {
		t.Fatalf("the campaign row did not keep its settings: %+v %v", view, err)
	}
	if _, err := sdb.Instance().MutationAccess(ctx, dungeonMaster, organization.ID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_OWNER); err != nil {
		t.Fatalf("the dungeon master does not hold the organization: %v", err)
	}
	if _, err := sdb.Instance().MutationAccess(ctx, player, organization.ID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_EXECUTE); err != nil {
		t.Fatalf("a seated player does not reach the organization: %v", err)
	}
	if _, err := sdb.Instance().MutationAccess(ctx, player, organization.ID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_WRITE); err == nil {
		t.Fatalf("a seated player writes the organization")
	}

	status, made := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The vale"}`, params, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap: %d %+v", status, made.Error)
	}
	mapID := id(t, made)
	pageID := postResource(t, player, `{"kind":"entries","name":"Table note","body":"{}","owner_id":"`+campaignID+`"}`)
	ownID := postResource(t, player, `{"kind":"entries","name":"Own note","body":"{}"}`)
	sheetID := postCharacter(t, player, "Joiner")
	postCampaignCharacter(t, player, campaignID, sheetID)
	owner := func(table, rowID string) uuid.UUID {
		t.Helper()
		var ownerID uuid.UUID
		if err := db.Instance().NewRaw("SELECT sa_owner_id FROM ? WHERE id = ?", bun.Ident(table), rowID).Scan(ctx, &ownerID); err != nil {
			t.Fatalf("%s %s: %v", table, rowID, err)
		}
		return ownerID
	}
	for table, rowID := range map[string]string{"campaign": campaignID, "campaign_map": mapID, "resource": pageID, "character": sheetID} {
		if owner(table, rowID) != organization.ID {
			t.Fatalf("the %s row is not owned by the campaign's organization", table)
		}
	}
	var folderOwner uuid.UUID
	if err := db.Instance().NewRaw("SELECT sa_owner_id FROM asset WHERE slug = ?", "campaign-"+campaignID).Scan(ctx, &folderOwner); err != nil || folderOwner != organization.ID {
		t.Fatalf("the campaign folder is not owned by the campaign's organization: %v", err)
	}
	if owner("resource", ownID) != home {
		t.Fatalf("a player's own page left the home organization")
	}
	keptID := postResource(t, player, `{"kind":"items","name":"Kept blade","body":"{}","owner_id":"`+campaignID+`"}`)
	if owner("resource", keptID) != organization.ID {
		t.Fatalf("a kept item is not owned by the campaign's organization")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": keptID}, handler.GetResource); status == http.StatusOK {
		t.Fatalf("the owner claim opened an item its maker kept from the table")
	}
	if status, answer := call(t, player, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "character_id": sheetID}, handler.DeleteCampaignCharacter); status != http.StatusOK {
		t.Fatalf("DeleteCampaignCharacter: %d %+v", status, answer.Error)
	}
	if owner("character", sheetID) != home {
		t.Fatalf("a sheet that left the table stayed in its organization")
	}

	if status, _ := call(t, player, http.MethodPut, "/", `{"name":"Renamed by a player"}`, params, handler.PutCampaign); status != http.StatusForbidden {
		t.Fatalf("a player renamed the campaign: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Renamed table"}`, params, handler.PutCampaign); status != http.StatusOK {
		t.Fatalf("PutCampaign: %d %+v", status, answer.Error)
	}
	if organization, err = sdb.Instance().GetOrganization(ctx, campaign.ID); err != nil || organization.Name != "Renamed table" {
		t.Fatalf("the organization did not take the campaign's name: %v", err)
	}
	if status, answer := call(t, dungeonMaster, http.MethodDelete, "/", "", params, handler.DeleteCampaign); status != http.StatusOK {
		t.Fatalf("DeleteCampaign: %d %+v", status, answer.Error)
	}
	if organization, err = sdb.Instance().GetOrganization(ctx, campaign.ID); err == nil && organization.DeletedAt == nil {
		t.Fatalf("a closed campaign left its organization live")
	}
}

func postCampaignGuard(t *testing.T, campaignID, name string) string {
	t.Helper()
	status, made := call(t, dungeonMaster, http.MethodPost, "/", `{"name":"`+name+`","description":"Only the named read it"}`, map[string]string{"id": campaignID}, handler.PostCampaignGuard)
	if status != http.StatusCreated {
		t.Fatalf("PostGuard: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func grantGuard(t *testing.T, guardID string, user uuid.UUID) {
	t.Helper()
	if status, answer := call(t, dungeonMaster, http.MethodPost, "/", `{"user_id":"`+user.String()+`"}`, map[string]string{"id": guardID}, handler.PostClaimUser); status != http.StatusCreated {
		t.Fatalf("PostClaimUser: %d %+v", status, answer.Error)
	}
}

func TestAGuardIsMadeByTheCampaignOwnerAlone(t *testing.T) {
	requireStack(t)
	ctx := context.Background()
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	if status, _ := call(t, player, http.MethodPost, "/", `{"name":"Mine"}`, params, handler.PostCampaignGuard); status != http.StatusForbidden {
		t.Fatalf("a seated player made a guard: %d", status)
	}
	if status, _ := call(t, uuid.New(), http.MethodPost, "/", `{"name":"Stranger"}`, params, handler.PostCampaignGuard); status == http.StatusCreated {
		t.Fatalf("a stranger made a guard")
	}
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"name":"  "}`, params, handler.PostCampaignGuard); status != http.StatusBadRequest {
		t.Fatalf("a nameless guard answered %d", status)
	}
	guardID := postCampaignGuard(t, campaignID, "Elders")
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"name":"Elders"}`, params, handler.PostCampaignGuard); status != http.StatusConflict {
		t.Fatalf("a second guard of the same name answered %d", status)
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.OBJECT_TYPE_ORGANIZATION, ObjectIDs: []uuid.UUID{uuid.MustParse(campaignID)}, ClaimIDs: []uuid.UUID{uuid.MustParse(guardID)}})
	if err != nil {
		t.Fatalf("bindings: %v", err)
	}
	if len(bindings) != 1 || bindings[0].EffectiveAccess == nil || *bindings[0].EffectiveAccess != sdb.ACCESS_READ {
		t.Fatalf("the guard is not bound on the organization with the read bit alone: %+v", bindings)
	}
	status, listedGuards := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetCampaignGuards)
	if status != http.StatusOK {
		t.Fatalf("GetGuards: %d", status)
	}
	guards := make([]db.Guard, 0)
	if err := json.Unmarshal(listedGuards.Data, &guards); err != nil || len(guards) != 1 || guards[0].ID.String() != guardID || guards[0].Name != "Elders" || len(guards[0].UserIDs) != 0 {
		t.Fatalf("the owner does not list the guard as made, held by nobody: %s", string(listedGuards.Data))
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetCampaignGuards); status != http.StatusForbidden {
		t.Fatalf("a seated player listed the guards: %d", status)
	}
}

func TestAGuardIsNeverTakenForASeatAtTheTable(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	guardID := postCampaignGuard(t, campaignID, "Inner circle")
	grantGuard(t, guardID, player)
	var view struct {
		DmID      string   `json:"dm_id"`
		PlayerIDs []string `json:"player_ids"`
	}
	_, read := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetCampaign)
	if err := json.Unmarshal(read.Data, &view); err != nil || view.DmID != dungeonMaster.String() || len(view.PlayerIDs) != 1 || view.PlayerIDs[0] != player.String() {
		t.Fatalf("a guard changed who sits at the table: %s", string(read.Data))
	}
}

func TestUnseatingAPlayerTakesBackTheGuardsTheyHeldAtThatTable(t *testing.T) {
	requireStack(t)
	_, pageID, guardID := postGuardedPage(t)
	if status, made := postResourceHidden(t, dungeonMaster, pageID, "g1", guardID, hiddenContent); status != http.StatusCreated {
		t.Fatalf("PostResourceHidden: %d %+v", status, made.Error)
	}
	grantGuard(t, guardID, player)
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusOK {
		t.Fatalf("a holder of the guard was answered %d", status)
	}
	page := db.Resource{ID: uuid.MustParse(pageID)}
	if err := db.Instance().NewSelect().Model(&page).WherePK().Scan(context.Background()); err != nil {
		t.Fatalf("page: %v", err)
	}
	campaignID := page.OwnerID.String()
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "user_id": player.String()}, handler.DeleteCampaignPlayer); status != http.StatusOK {
		t.Fatalf("DeleteCampaignPlayer: %d", status)
	}
	if status, _ := getResourceHidden(t, player, pageID, "g1"); status != http.StatusNotFound {
		t.Fatalf("an unseated player still reads the guarded block: %d", status)
	}
	_, listed := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": campaignID}, handler.GetCampaignGuards)
	guards := make([]db.Guard, 0)
	if err := json.Unmarshal(listed.Data, &guards); err != nil || len(guards) != 1 || len(guards[0].UserIDs) != 0 {
		t.Fatalf("the unseated player still holds the guard: %s", string(listed.Data))
	}
}

const (
	openArea = `{"kind":"area","title":"The mire","fields":{"shape":"rect","points":[[0.1,0.1],[0.4,0.4]]}}`
	pinField = `{"x":0.5,"y":0.5,"kind":"camp"}`
)

func postMap(t *testing.T, campaignID, body string) string {
	t.Helper()
	status, made := call(t, dungeonMaster, http.MethodPost, "/", body, map[string]string{"id": campaignID}, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func postMapMark(t testing.TB, campaignID, mapID, body string) string {
	t.Helper()
	status, made := call(t, dungeonMaster, http.MethodPost, "/", body, map[string]string{"id": campaignID, "map_id": mapID}, handler.PostCampaignMapMark)
	if status != http.StatusCreated {
		t.Fatalf("PostCampaignMapMark: %d %+v", status, made.Error)
	}
	return id(t, made)
}

func getMapMark(t *testing.T, actor uuid.UUID, campaignID, mapID, markID string) (int, envelope) {
	t.Helper()
	return call(t, actor, http.MethodGet, "/", "", map[string]string{"id": campaignID, "map_id": mapID, "mark_id": markID}, handler.GetCampaignMapMark)
}

func getMapMarks(t *testing.T, actor uuid.UUID, campaignID, mapID string) (int, envelope) {
	t.Helper()
	return call(t, actor, http.MethodGet, "/", "", map[string]string{"id": campaignID, "map_id": mapID}, handler.GetCampaignMapMarks)
}

func putMapMark(t *testing.T, actor uuid.UUID, campaignID, mapID, markID, body string) (int, envelope) {
	t.Helper()
	return call(t, actor, http.MethodPut, "/", body, map[string]string{"id": campaignID, "map_id": mapID, "mark_id": markID}, handler.PutCampaignMapMark)
}

func refused(status int) bool {
	return status == http.StatusForbidden || status == http.StatusNotFound
}

func getMarkRead(t *testing.T, actor uuid.UUID, markID string) bool {
	t.Helper()
	_, err := sdb.Instance().MutationAccess(context.Background(), actor, uuid.MustParse(markID), db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ)
	if err != nil && !errors.Is(err, sdb.ErrNoAccess) && !errors.Is(err, sdb.ErrNotFound) {
		t.Fatalf("read access on %s: %v", markID, err)
	}
	return err == nil
}

func TestOnlyTheDungeonMasterMarksAMapAndTheTableReadsItsOpenAreas(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	stranger := uuid.New()
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}

	if status, _ := call(t, player, http.MethodPost, "/", openArea, mapParams, handler.PostCampaignMapMark); status != http.StatusForbidden {
		t.Fatalf("a seated player marked the map: %d", status)
	}
	if status, _ := call(t, stranger, http.MethodPost, "/", openArea, mapParams, handler.PostCampaignMapMark); !refused(status) {
		t.Fatalf("a stranger marked the map: %d", status)
	}
	areaID := postMapMark(t, campaignID, mapID, openArea)

	for who, actor := range map[string]uuid.UUID{"the dungeon master": dungeonMaster, "a seated player": player} {
		if status, answer := getMapMarks(t, actor, campaignID, mapID); status != http.StatusOK || !listed(t, answer, areaID) {
			t.Fatalf("%s does not list the open area of a shown map: %d", who, status)
		}
		if status, _ := getMapMark(t, actor, campaignID, mapID, areaID); status != http.StatusOK {
			t.Fatalf("%s was refused the open area of a shown map: %d", who, status)
		}
	}
	if status, _ := getMapMarks(t, stranger, campaignID, mapID); !refused(status) {
		t.Fatalf("a stranger listed the marks: %d", status)
	}
	if status, _ := getMapMark(t, stranger, campaignID, mapID, areaID); !refused(status) {
		t.Fatalf("a stranger read a mark: %d", status)
	}

	renamed := `{"title":"The black mire"}`
	if status, _ := putMapMark(t, player, campaignID, mapID, areaID, renamed); status != http.StatusForbidden {
		t.Fatalf("a seated player who reads the area changed it: %d", status)
	}
	if status, _ := putMapMark(t, stranger, campaignID, mapID, areaID, renamed); status != http.StatusNotFound {
		t.Fatalf("a stranger was answered %d, not 404, changing a mark", status)
	}
	if status, answer := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, renamed); status != http.StatusOK {
		t.Fatalf("the dungeon master could not change the area: %d %+v", status, answer.Error)
	}
	if _, answer := getMapMark(t, player, campaignID, mapID, areaID); getRow(t, answer)["title"] != "The black mire" {
		t.Fatalf("the next read does not answer the change: %s", string(answer.Data))
	}

	markParams := map[string]string{"id": campaignID, "map_id": mapID, "mark_id": areaID}
	if status, _ := call(t, player, http.MethodDelete, "/", "", markParams, handler.DeleteCampaignMapMark); status != http.StatusForbidden {
		t.Fatalf("a seated player deleted the area: %d", status)
	}
	if status, _ := call(t, stranger, http.MethodDelete, "/", "", markParams, handler.DeleteCampaignMapMark); status != http.StatusNotFound {
		t.Fatalf("a stranger was answered %d, not 404, deleting a mark", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", markParams, handler.DeleteCampaignMapMark); status != http.StatusOK {
		t.Fatalf("the dungeon master could not delete the area: %d", status)
	}
	if status, _ := getMapMark(t, dungeonMaster, campaignID, mapID, areaID); status != http.StatusNotFound {
		t.Fatalf("a deleted area is still read: %d", status)
	}
	if _, answer := getMapMarks(t, dungeonMaster, campaignID, mapID); listed(t, answer, areaID) {
		t.Fatalf("a deleted area is still listed")
	}
}

func TestAGuardedPinIsReadByItsGuardAlone(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	guardID := postCampaignGuard(t, campaignID, "Scouts")
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}

	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"kind":"pin","title":"Bare","fields":`+pinField+`}`, mapParams, handler.PostCampaignMapMark); status != http.StatusBadRequest {
		t.Fatalf("a pin without a guard answered %d", status)
	}
	pinID := postMapMark(t, campaignID, mapID, `{"kind":"pin","title":"The watchtower","fields":`+pinField+`,"guard_id":"`+guardID+`"}`)

	if status, _ := getMapMark(t, player, campaignID, mapID, pinID); status != http.StatusNotFound {
		t.Fatalf("a seated player without the guard was answered %d, not 404", status)
	}
	if _, answer := getMapMarks(t, player, campaignID, mapID); listed(t, answer, pinID) {
		t.Fatalf("a seated player without the guard lists the pin")
	}
	status, owned := getMapMark(t, dungeonMaster, campaignID, mapID, pinID)
	if guard, _ := getRow(t, owned)["guard"].(map[string]any); status != http.StatusOK || guard["name"] != "Scouts" {
		t.Fatalf("the dungeon master does not read the pin behind its guard: %d %s", status, string(owned.Data))
	}

	grantGuard(t, guardID, player)
	if status, _ := getMapMark(t, player, campaignID, mapID, pinID); status != http.StatusOK {
		t.Fatalf("a holder of the guard was refused the pin: %d", status)
	}
	if _, answer := getMapMarks(t, player, campaignID, mapID); !listed(t, answer, pinID) {
		t.Fatalf("a holder of the guard does not list the pin")
	}
	if status, _ := putMapMark(t, player, campaignID, mapID, pinID, `{"title":"Mine"}`); status != http.StatusForbidden {
		t.Fatalf("a holder of the guard changed the pin: %d", status)
	}
	if status, _ := putMapMark(t, dungeonMaster, campaignID, mapID, pinID, `{"guard_id":null}`); status != http.StatusBadRequest {
		t.Fatalf("a pin was opened from its guard: %d", status)
	}
	if status, _ := putMapMark(t, dungeonMaster, campaignID, mapID, pinID, `{"kind":"area"}`); status != http.StatusBadRequest {
		t.Fatalf("a pin was turned into an area: %d", status)
	}
}

func TestAMarkMovesBehindAnotherGuardAndAnOpenedAreaReachesTheTable(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	elders := postCampaignGuard(t, campaignID, "Elders")
	scouts := postCampaignGuard(t, campaignID, "Scouts")
	grantGuard(t, scouts, player)
	foreign := postCampaignGuard(t, postCampaign(t), "Elders")
	areaID := postMapMark(t, campaignID, mapID, `{"kind":"area","title":"The barrow","fields":{"shape":"circle","points":[[0.5,0.5],[0.6,0.6]]},"guard_id":"`+elders+`"}`)

	if status, _ := getMapMark(t, player, campaignID, mapID, areaID); status != http.StatusNotFound {
		t.Fatalf("a seated player without the guard was answered %d, not 404", status)
	}
	if status, _ := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, `{"guard_id":"`+foreign+`"}`); status != http.StatusBadRequest {
		t.Fatalf("an area moved behind another campaign's guard: %d", status)
	}
	if status, answer := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, `{"guard_id":"`+scouts+`"}`); status != http.StatusOK {
		t.Fatalf("the dungeon master could not move the area to another guard: %d %+v", status, answer.Error)
	}
	if status, _ := getMapMark(t, player, campaignID, mapID, areaID); status != http.StatusOK {
		t.Fatalf("a holder of the new guard was refused the area: %d", status)
	}
	if status, _ := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, `{"guard_id":"`+elders+`"}`); status != http.StatusOK {
		t.Fatalf("the dungeon master could not move the area back: %d", status)
	}
	if status, _ := getMapMark(t, player, campaignID, mapID, areaID); status != http.StatusNotFound {
		t.Fatalf("a holder of the guard the area left still reads it: %d", status)
	}

	status, opened := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, `{"guard_id":null}`)
	if status != http.StatusOK || getRow(t, opened)["guard"] != nil {
		t.Fatalf("the dungeon master could not open the area: %d %s", status, string(opened.Data))
	}
	if status, _ := getMapMark(t, player, campaignID, mapID, areaID); status != http.StatusOK {
		t.Fatalf("a seated player was refused an opened area of a shown map: %d", status)
	}
	if status, _ := putMapMark(t, dungeonMaster, campaignID, mapID, areaID, `{"guard_id":"`+elders+`"}`); status != http.StatusOK {
		t.Fatalf("the dungeon master could not guard the area again: %d", status)
	}
	if status, _ := getMapMark(t, player, campaignID, mapID, areaID); status != http.StatusNotFound {
		t.Fatalf("a seated player still reads an area put behind a guard: %d", status)
	}
}

func TestHidingAMapTakesItAndItsOpenAreasFromTheTableAndShowingGivesThemBack(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	mapID := postMap(t, campaignID, `{"title":"The undercroft"}`)
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}
	elders := postCampaignGuard(t, campaignID, "Elders")
	openID := postMapMark(t, campaignID, mapID, openArea)
	guardedID := postMapMark(t, campaignID, mapID, `{"kind":"area","title":"The ossuary","fields":{"shape":"rect","points":[[0.5,0.5],[0.9,0.9]]},"guard_id":"`+elders+`"}`)

	hidden := func(when string) {
		t.Helper()
		if _, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps); listed(t, seen, mapID) {
			t.Fatalf("%s: a seated player lists a hidden map", when)
		}
		if getMarkRead(t, player, mapID) {
			t.Fatalf("%s: a seated player holds read on a hidden map", when)
		}
		if status, _ := getMapMarks(t, player, campaignID, mapID); !refused(status) {
			t.Fatalf("%s: a seated player listed the marks of a hidden map: %d", when, status)
		}
		if getMarkRead(t, player, openID) {
			t.Fatalf("%s: a seated player holds read on an open area of a hidden map", when)
		}
		_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
		if row := found(t, all, mapID); row == nil || row["is_visible"] != false {
			t.Fatalf("%s: the dungeon master does not list the map as hidden: %v", when, row)
		}
	}
	shown := func(when string) {
		t.Helper()
		_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
		if row := found(t, seen, mapID); row == nil || row["is_visible"] != true {
			t.Fatalf("%s: a seated player does not list the map as shown: %v", when, row)
		}
		_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
		if row := found(t, all, mapID); row == nil || row["is_visible"] != true {
			t.Fatalf("%s: the dungeon master does not list the map as shown: %v", when, row)
		}
		status, marks := getMapMarks(t, player, campaignID, mapID)
		if status != http.StatusOK || !listed(t, marks, openID) {
			t.Fatalf("%s: a seated player does not list the open area of a shown map: %d", when, status)
		}
		if listed(t, marks, guardedID) {
			t.Fatalf("%s: showing the map opened a guarded area to the table", when)
		}
	}

	hidden("made hidden")
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"is_visible":true}`, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("PutMap show: %d %+v", status, answer.Error)
	}
	shown("shown")
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"is_visible":false}`, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("PutMap hide: %d", status)
	}
	hidden("hidden again")
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"is_visible":true}`, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("PutMap show again: %d", status)
	}
	shown("shown again")
}

func TestOnlyTheDungeonMasterSetsAMapsScale(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	mapParams := map[string]string{"id": campaignID, "map_id": mapID}

	for _, body := range []string{`{"unit":"ft"}`, `{"unit_per_px":0.5}`, `{"grid":5}`} {
		if status, _ := call(t, player, http.MethodPut, "/", body, mapParams, handler.PutMap); status != http.StatusForbidden {
			t.Fatalf("a seated player set the scale %s: %d", body, status)
		}
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"unit":"ft","unit_per_px":0.5,"grid":5}`, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("the dungeon master could not set the scale: %d %+v", status, answer.Error)
	}
	_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	row := found(t, seen, mapID)
	if row == nil || row["unit"] != "ft" || row["unit_per_px"] != 0.5 || row["grid"] != 5.0 {
		t.Fatalf("the next read does not answer the scale: %v", row)
	}
}

func TestTheMapRoutesNeverAnswerAPinOrAnArea(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	params := map[string]string{"id": campaignID}
	mapID := postMap(t, campaignID, `{"title":"The vale","is_visible":true}`)
	childID := postMap(t, campaignID, `{"title":"The keep","parent_map_id":"`+mapID+`"}`)
	guardID := postCampaignGuard(t, campaignID, "Scouts")
	pinID := postMapMark(t, campaignID, mapID, `{"kind":"pin","title":"The watchtower","fields":`+pinField+`,"guard_id":"`+guardID+`"}`)
	areaID := postMapMark(t, campaignID, mapID, openArea)

	_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
	if !listed(t, all, mapID) || !listed(t, all, childID) {
		t.Fatalf("the dungeon master misses a map or its child")
	}
	if listed(t, all, pinID) || listed(t, all, areaID) {
		t.Fatalf("the map list carries a pin or an area")
	}
	rows := make([]map[string]any, 0)
	if err := json.Unmarshal(all.Data, &rows); err != nil {
		t.Fatalf("maps: %v", err)
	}
	for _, row := range rows {
		if row["kind"] != "map" {
			t.Fatalf("the map list carries a %v row", row["kind"])
		}
	}
	for _, markID := range []string{pinID, areaID} {
		if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"title":"Taken"}`, map[string]string{"id": campaignID, "map_id": markID}, handler.PutMap); status != http.StatusNotFound {
			t.Fatalf("a mark was changed as a map: %d", status)
		}
		if status, _ := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"Under a mark","parent_map_id":"`+markID+`"}`, params, handler.PostMap); status != http.StatusBadRequest {
			t.Fatalf("a map was drawn under a mark: %d", status)
		}
	}
}
