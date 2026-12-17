package state

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	nstate "github.com/nimling/nimbody/v2/state"
)

const (
	GroupCampaignMap = "campaign_map"
	GroupEncounter   = "encounter"
	GroupSong        = "song"
	GroupChatEntry   = "chat_entry"
	GroupStash       = "stash"
	GroupGuard       = "guard"
)

var markerGroups = map[string]string{
	"place":     GroupResource,
	"item":      GroupResource,
	"session":   GroupResource,
	"entry":     GroupResource,
	"character": GroupCharacter,
}

type CampaignMapData struct {
	OwnerID     string          `json:"owner_id"`
	UserID      string          `json:"user_id"`
	Title       string          `json:"title"`
	ImageURL    string          `json:"image_url,omitempty"`
	Layers      json.RawMessage `json:"layers,omitempty"`
	Markers     json.RawMessage `json:"markers,omitempty"`
	IsVisible   bool            `json:"is_visible"`
	MinZoom     float64         `json:"min_zoom"`
	MaxZoom     float64         `json:"max_zoom"`
	Plan        json.RawMessage `json:"plan,omitempty"`
	ParentMapID *string         `json:"parent_map_id,omitempty"`
}

type EncounterData struct {
	OwnerID        string          `json:"owner_id"`
	UserID         string          `json:"user_id"`
	Title          string          `json:"title"`
	Combatants     json.RawMessage `json:"combatants,omitempty"`
	Round          int             `json:"round"`
	Turn           int             `json:"turn"`
	IsActive       bool            `json:"is_active"`
	ShareUsers     []string        `json:"share_users"`
	ShareCampaigns []string        `json:"share_campaigns"`
}

type SongData struct {
	OwnerID        *string  `json:"owner_id,omitempty"`
	UserID         string   `json:"user_id"`
	Title          string   `json:"title"`
	Address        string   `json:"address"`
	Duration       float64  `json:"duration"`
	ShareUsers     []string `json:"share_users"`
	ShareCampaigns []string `json:"share_campaigns"`
}

type ChatEntryData struct {
	OwnerID    string          `json:"owner_id"`
	AuthorID   string          `json:"author_id"`
	AuthorName string          `json:"author_name"`
	Kind       string          `json:"kind"`
	Body       string          `json:"body"`
	Query      string          `json:"query,omitempty"`
	IsHidden   bool            `json:"is_hidden"`
	CardKind   string          `json:"card_kind,omitempty"`
	RollKind   string          `json:"roll_kind,omitempty"`
	Formula    string          `json:"formula,omitempty"`
	Dice       json.RawMessage `json:"dice,omitempty"`
	Roll       float64         `json:"roll"`
	Total      float64         `json:"total"`
}

type StashData struct {
	OwnerID string          `json:"owner_id"`
	UserID  string          `json:"user_id,omitempty"`
	Items   json.RawMessage `json:"items,omitempty"`
	Coin    json.RawMessage `json:"coin,omitempty"`
}

func getShareKeys(ctx context.Context, campaigns []uuid.UUID) []string {
	keys := make([]string, 0, len(campaigns))
	for _, campaign := range campaigns {
		key, err := resolver{}.GetKey(ctx, GroupCampaign, campaign.String())
		if err != nil {
			key = campaign.String()
		}
		keys = append(keys, key)
	}
	return keys
}

func getShare(ctx context.Context, users, campaigns []string) (map[string]any, error) {
	if users == nil {
		users = []string{}
	}
	resolved := make([]string, 0, len(campaigns))
	for _, campaign := range campaigns {
		id, err := resolver{}.GetID(ctx, GroupCampaign, campaign)
		if err != nil {
			return nil, err
		}
		if id == "" {
			id = campaign
		}
		resolved = append(resolved, id)
	}
	return map[string]any{"share_users": users, "share_campaigns": resolved}, nil
}

func importPart(ctx *nstate.Context, group string, owner *uuid.UUID, campaignID string, record, key string, part string, body map[string]any) (string, error) {
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	if _, err := uuid.Parse(campaignID); err != nil {
		return "", echo.NewHTTPError(http.StatusBadRequest, "owner_id invalid")
	}
	target, method := "/api/campaign/"+campaignID+"/"+part, http.MethodPost
	if record != "" {
		target, method = target+"/"+record, http.MethodPut
	}
	data, err := call(ctx, actor, method, target, body)
	if err != nil {
		return "", err
	}
	id, err := getID(data)
	if err != nil {
		return "", err
	}
	return id.String(), putKey(ctx.Request().Context(), group, key, id)
}

func deletePart[R any](ctx *nstate.Context, id string, part string, campaign func(*R) uuid.UUID) error {
	actor, err := getCaller(ctx)
	if err != nil {
		return err
	}
	rowID, err := getRecordID(id)
	if err != nil {
		return err
	}
	var row R
	if err := db.Instance().NewSelect().Model(&row).Where("id = ?", rowID).Scan(ctx.Request().Context()); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Not found")
	}
	_, err = call(ctx, actor, http.MethodDelete, "/api/campaign/"+campaign(&row).String()+"/"+part+"/"+id, nil)
	return err
}

func getCampaignMapGroup() nstate.Group[CampaignMapData] {
	return nstate.Group[CampaignMapData]{
		Name: GroupCampaignMap,
		Schema: getSchema(map[string]any{
			"owner_id":      getRef(GroupCampaign),
			"user_id":       getOwner("The dungeon master who drew it."),
			"title":         getProperty("string", "The map title."),
			"image_url":     getProperty("string", "The stored address of the map picture."),
			"layers":        getJSON("The image layers drawn over the map."),
			"markers":       getJSON("The markers placed on the map, each pointing at a record by record_kind and record_id; the ids are those of the export and are mapped on import."),
			"is_visible":    getProperty("boolean", "Whether the players see the map."),
			"min_zoom":      getProperty("number", "The smallest zoom the map allows."),
			"max_zoom":      getProperty("number", "The largest zoom the map allows."),
			"plan":          getJSON("The drawn plan as a nimap document, shown in 3D."),
			"parent_map_id": getRef(GroupCampaignMap),
		}, "owner_id", "user_id", "title"),
		DependsOn: []string{GroupCampaign, GroupCharacter, GroupResource},
		Refs:      map[string]string{"owner_id": GroupCampaign, "parent_map_id": GroupCampaignMap},
		Filters:   []string{"owner_id"},
		Export:    exportCampaignMaps,
		Import:    importCampaignMap,
		Delete: func(ctx *nstate.Context, id string) error {
			return deletePart(ctx, id, "map", func(row *db.CampaignMap) uuid.UUID { return row.OwnerID })
		},
	}
}

func exportCampaignMaps(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[CampaignMapData], error) {
	rows := make([]db.CampaignMap, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_CAMPAIGN_MAP, "campaign_map", &rows, "campaign_map.sa_created_at ASC, campaign_map.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupCampaignMap, query, rows, func(row db.CampaignMap) uuid.UUID { return row.ID }, func(row db.CampaignMap) CampaignMapData {
		data := CampaignMapData{
			OwnerID:   row.OwnerID.String(),
			UserID:    row.UserID.String(),
			Title:     row.Title,
			ImageURL:  row.ImageURL,
			Layers:    getRaw(row.Layers),
			Markers:   getRaw(row.Markers),
			IsVisible: row.IsVisible,
			MinZoom:   row.MinZoom,
			MaxZoom:   row.MaxZoom,
			Plan:      getRaw(row.Plan),
		}
		if row.ParentID != row.ID && row.ParentID != uuid.Nil {
			data.ParentMapID = getText(&row.ParentID)
		}
		return data
	})
}

func importCampaignMap(ctx *nstate.Context, record nstate.Record[CampaignMapData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	markers, err := putIDs(ctx.Request().Context(), record.Data.Markers, "record_id", func(entry map[string]any) string {
		kind, _ := entry["record_kind"].(string)
		return markerGroups[kind]
	})
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"title":      record.Data.Title,
		"image_url":  record.Data.ImageURL,
		"is_visible": record.Data.IsVisible,
		"min_zoom":   record.Data.MinZoom,
		"max_zoom":   record.Data.MaxZoom,
	}
	if record.Data.Layers != nil {
		body["layers"] = record.Data.Layers
	}
	if markers != nil {
		body["markers"] = markers
	}
	if record.Data.Plan != nil {
		body["plan"] = record.Data.Plan
	}
	if record.Data.ParentMapID != nil {
		body["parent_map_id"] = *record.Data.ParentMapID
	}
	return importPart(ctx, GroupCampaignMap, owner, record.Data.OwnerID, record.ID, record.Key, "map", body)
}

func getEncounterGroup() nstate.Group[EncounterData] {
	return nstate.Group[EncounterData]{
		Name: GroupEncounter,
		Schema: getSchema(map[string]any{
			"owner_id":        getRef(GroupCampaign),
			"user_id":         getOwner("The player who set it up."),
			"title":           getProperty("string", "The encounter title."),
			"combatants":      getJSON("Every combatant with its kind, initiative, hit points and conditions; its character_id and monster_id are those of the export and are mapped on import, and a monster_slug names a shipped monster and is kept."),
			"round":           getProperty("integer", "The current round."),
			"turn":            getProperty("integer", "The index of the combatant whose turn it is."),
			"is_active":       getProperty("boolean", "Whether the encounter is running."),
			"share_users":     getList("The players it is shared with by name."),
			"share_campaigns": getList("The campaigns whose tables read it."),
		}, "owner_id", "user_id", "title"),
		DependsOn: []string{GroupCampaign, GroupCharacter, GroupMonster},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id"},
		Export:    exportEncounters,
		Import:    importEncounter,
		Delete: func(ctx *nstate.Context, id string) error {
			return deletePart(ctx, id, "encounter", func(row *db.Encounter) uuid.UUID { return row.OwnerID })
		},
	}
}

func exportEncounters(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[EncounterData], error) {
	rows := make([]db.Encounter, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_ENCOUNTER, "encounter", &rows, "encounter.sa_created_at ASC, encounter.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupEncounter, query, rows, func(row db.Encounter) uuid.UUID { return row.ID }, func(row db.Encounter) EncounterData {
		return EncounterData{
			OwnerID:        row.OwnerID.String(),
			UserID:         row.UserID.String(),
			Title:          row.Title,
			Combatants:     getRaw(row.Combatants),
			Round:          row.Round,
			Turn:           row.Turn,
			IsActive:       row.IsActive,
			ShareUsers:     getStrings(row.ShareUsers),
			ShareCampaigns: getShareKeys(ctx.Request().Context(), row.ShareCampaigns),
		}
	})
}

func importEncounter(ctx *nstate.Context, record nstate.Record[EncounterData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	combatants, err := putIDs(ctx.Request().Context(), record.Data.Combatants, "character_id", func(map[string]any) string { return GroupCharacter })
	if err != nil {
		return "", err
	}
	combatants, err = putIDs(ctx.Request().Context(), combatants, "monster_id", func(map[string]any) string { return GroupMonster })
	if err != nil {
		return "", err
	}
	body, err := getShare(ctx.Request().Context(), record.Data.ShareUsers, record.Data.ShareCampaigns)
	if err != nil {
		return "", err
	}
	body["title"] = record.Data.Title
	body["round"] = record.Data.Round
	body["turn"] = record.Data.Turn
	body["is_active"] = record.Data.IsActive
	if combatants != nil {
		body["combatants"] = combatants
	}
	return importPart(ctx, GroupEncounter, owner, record.Data.OwnerID, record.ID, record.Key, "encounter", body)
}

func getSongGroup() nstate.Group[SongData] {
	return nstate.Group[SongData]{
		Name: GroupSong,
		Schema: getSchema(map[string]any{
			"owner_id":        getRef(GroupCampaign),
			"user_id":         getOwner("The player who added it."),
			"title":           getProperty("string", "The song title."),
			"address":         getProperty("string", "The stored address of the audio file."),
			"duration":        getProperty("number", "The length in seconds."),
			"share_users":     getList("The players it is shared with by name."),
			"share_campaigns": getList("The campaigns whose tables hear it."),
		}, "user_id", "title"),
		DependsOn: []string{GroupCampaign},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id"},
		Export:    exportSongs,
		Import:    importSong,
		Delete:    deleteSong,
	}
}

func exportSongs(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[SongData], error) {
	rows := make([]db.Song, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_SONG, "song", &rows, "song.sa_created_at ASC, song.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupSong, query, rows, func(row db.Song) uuid.UUID { return row.ID }, func(row db.Song) SongData {
		data := SongData{
			UserID:         row.UserID.String(),
			Title:          row.Title,
			Address:        row.Address,
			Duration:       row.Duration,
			ShareUsers:     getStrings(row.ShareUsers),
			ShareCampaigns: getShareKeys(ctx.Request().Context(), row.ShareCampaigns),
		}
		if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && row.OwnerID != home {
			data.OwnerID = getText(&row.OwnerID)
		}
		return data
	})
}

func importSong(ctx *nstate.Context, record nstate.Record[SongData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	rctx := ctx.Request().Context()
	body, err := getShare(rctx, record.Data.ShareUsers, record.Data.ShareCampaigns)
	if err != nil {
		return "", err
	}
	body["title"] = record.Data.Title
	body["address"] = record.Data.Address
	body["duration"] = record.Data.Duration
	target, method := "/api/song", http.MethodPost
	if record.ID != "" {
		target, method = "/api/song/"+record.ID, http.MethodPut
	} else if record.Data.OwnerID != nil {
		body["owner_id"] = *record.Data.OwnerID
	}
	data, err := call(ctx, actor, method, target, body)
	if err != nil {
		return "", err
	}
	id, err := getID(data)
	if err != nil {
		return "", err
	}
	return id.String(), putKey(rctx, GroupSong, record.Key, id)
}

func deleteSong(ctx *nstate.Context, id string) error {
	actor, err := getCaller(ctx)
	if err != nil {
		return err
	}
	_, err = call(ctx, actor, http.MethodDelete, "/api/song/"+id, nil)
	return err
}

func getChatEntryGroup() nstate.Group[ChatEntryData] {
	return nstate.Group[ChatEntryData]{
		Name: GroupChatEntry,
		Schema: getSchema(map[string]any{
			"owner_id":    getRef(GroupCampaign),
			"author_id":   getOwner("The user id of the author."),
			"author_name": getProperty("string", "The name the author posted under."),
			"kind":        getProperty("string", "message or roll."),
			"body":        getProperty("string", "The message text."),
			"query":       getProperty("string", "The question asked of the assistant."),
			"is_hidden":   getProperty("boolean", "Whether only the dungeon master and the author read the entry."),
			"card_kind":   getProperty("string", "The card the entry is drawn as."),
			"roll_kind":   getProperty("string", "What the roll was for."),
			"formula":     getProperty("string", "The dice formula rolled."),
			"dice":        getJSON("Each die as it landed."),
			"roll":        getProperty("number", "The sum of the dice."),
			"total":       getProperty("number", "The roll with its modifiers."),
		}, "owner_id", "author_id", "kind"),
		DependsOn: []string{GroupCampaign},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id"},
		Export:    exportChatEntries,
		Import:    importChatEntry,
		Delete: func(ctx *nstate.Context, id string) error {
			return deletePart(ctx, id, "chat", func(row *db.ChatEntry) uuid.UUID { return row.OwnerID })
		},
	}
}

func exportChatEntries(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[ChatEntryData], error) {
	rows := make([]db.ChatEntry, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_CHAT_ENTRY, "chat_entry", &rows, "chat_entry.sa_created_at ASC, chat_entry.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupChatEntry, query, rows, func(row db.ChatEntry) uuid.UUID { return row.ID }, func(row db.ChatEntry) ChatEntryData {
		return ChatEntryData{
			OwnerID:    row.OwnerID.String(),
			AuthorID:   row.AuthorID.String(),
			AuthorName: row.AuthorName,
			Kind:       row.Kind,
			Body:       row.Body,
			Query:      row.Query,
			IsHidden:   row.IsHidden,
			CardKind:   row.CardKind,
			RollKind:   row.RollKind,
			Formula:    row.Formula,
			Dice:       getRaw(row.Dice),
			Roll:       row.Roll,
			Total:      row.Total,
		}
	})
}

func importChatEntry(ctx *nstate.Context, record nstate.Record[ChatEntryData]) (string, error) {
	author, err := getOptionalID(&record.Data.AuthorID, "author_id")
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"author_name": record.Data.AuthorName,
		"kind":        record.Data.Kind,
		"body":        record.Data.Body,
		"query":       record.Data.Query,
		"is_hidden":   record.Data.IsHidden,
		"card_kind":   record.Data.CardKind,
		"roll_kind":   record.Data.RollKind,
		"formula":     record.Data.Formula,
		"roll":        record.Data.Roll,
		"total":       record.Data.Total,
	}
	if record.Data.Dice != nil {
		body["dice"] = record.Data.Dice
	}
	return importPart(ctx, GroupChatEntry, author, record.Data.OwnerID, record.ID, record.Key, "chat", body)
}

func getStashGroup() nstate.Group[StashData] {
	return nstate.Group[StashData]{
		Name: GroupStash,
		Schema: getSchema(map[string]any{
			"owner_id": getRef(GroupCampaign),
			"user_id":  map[string]any{"type": "string", "format": "uuid", "description": "The dungeon master a local import opens the stash as; not exported."},
			"items":    getJSON("The items in the stash, each in the shape of a carried item; the origin id of a homebrew item is the export's and is mapped on import."),
			"coin":     getJSON("The coin in the stash by pp, gp, ep, sp and cp."),
		}, "owner_id"),
		DependsOn: []string{GroupCampaign, GroupResource},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id"},
		Export:    exportStashes,
		Import:    importStash,
	}
}

func exportStashes(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[StashData], error) {
	rows := make([]db.Stash, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_STASH, "stash", &rows, "stash.sa_created_at ASC, stash.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupStash, query, rows, func(row db.Stash) uuid.UUID { return row.ID }, func(row db.Stash) StashData {
		return StashData{
			OwnerID: row.OwnerID.String(),
			Items:   getRaw(row.Items),
			Coin:    getRaw(row.Coin),
		}
	})
}

func putOrigins(ctx context.Context, raw json.RawMessage) (json.RawMessage, error) {
	items := make([]map[string]any, 0)
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "items must be a list")
	}
	for _, item := range items {
		origin, _ := item["origin"].(map[string]any)
		if source, _ := origin["source"].(string); source != "homebrew" {
			continue
		}
		exported, _ := origin["id"].(string)
		if exported == "" {
			continue
		}
		id, err := resolver{}.GetID(ctx, GroupResource, exported)
		if err != nil {
			return nil, err
		}
		if id != "" {
			origin["id"] = id
		}
	}
	return json.Marshal(items)
}

func importStash(ctx *nstate.Context, record nstate.Record[StashData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	campaignID, err := uuid.Parse(record.Data.OwnerID)
	if err != nil {
		return "", echo.NewHTTPError(http.StatusBadRequest, "owner_id invalid")
	}
	rctx := ctx.Request().Context()
	body := map[string]any{"revision": 0}
	if record.Data.Items != nil {
		items, err := putOrigins(rctx, record.Data.Items)
		if err != nil {
			return "", err
		}
		body["items"] = items
	}
	if record.Data.Coin != nil {
		body["coin"] = record.Data.Coin
	}
	current := db.Stash{}
	if err := db.Instance().NewSelect().Model(&current).Column("revision").Where("sa_owner_id = ?", campaignID).Scan(rctx); err == nil {
		body["revision"] = current.Revision
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	data, err := call(ctx, actor, http.MethodPut, "/api/campaign/"+campaignID.String()+"/stash", body)
	if err != nil {
		return "", err
	}
	id, err := getID(data)
	if err != nil {
		return "", err
	}
	return id.String(), putKey(rctx, GroupStash, record.Key, id)
}

type GuardData struct {
	OwnerID     string   `json:"owner_id"`
	UserID      string   `json:"user_id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	UserIDs     []string `json:"user_ids"`
}

func getGuardGroup() nstate.Group[GuardData] {
	return nstate.Group[GuardData]{
		Name: GroupGuard,
		Schema: getSchema(map[string]any{
			"owner_id":    getRef(GroupCampaign),
			"user_id":     getOwner("The owner of the campaign's organization the import makes the guard as."),
			"name":        getProperty("string", "The guard's name, offered when something is hidden."),
			"description": getProperty("string", "What the guard is for."),
			"user_ids":    getList("The players the guard is granted to."),
		}, "owner_id", "name"),
		DependsOn: []string{GroupCampaign},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id"},
		Export:    exportGuards,
		Import:    importGuard,
	}
}

func exportGuards(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[GuardData], error) {
	caller, err := getCaller(ctx)
	if err != nil {
		return nil, err
	}
	views, err := getCampaignViews(ctx, caller, "/api/campaign")
	if err != nil {
		return nil, err
	}
	type held struct {
		campaign uuid.UUID
		guard    db.Guard
	}
	rows := make([]held, 0)
	for _, view := range views {
		if campaignID, ok := query.Filter["owner_id"]; ok && campaignID != view.ID.String() {
			continue
		}
		data, err := call(ctx, caller, http.MethodGet, "/api/campaign/"+view.ID.String()+"/guard", nil)
		if err != nil {
			var refused *echo.HTTPError
			if errors.As(err, &refused) && (refused.Code == http.StatusForbidden || refused.Code == http.StatusNotFound) {
				continue
			}
			return nil, err
		}
		guards := make([]db.Guard, 0)
		if err := json.Unmarshal(data, &guards); err != nil {
			return nil, err
		}
		for _, guard := range guards {
			rows = append(rows, held{campaign: view.ID, guard: guard})
		}
	}
	return getRecords(ctx, GroupGuard, query, rows, func(row held) uuid.UUID { return row.guard.ID }, func(row held) GuardData {
		users := make([]string, 0, len(row.guard.UserIDs))
		for _, user := range row.guard.UserIDs {
			users = append(users, user.String())
		}
		return GuardData{OwnerID: row.campaign.String(), Name: row.guard.Name, Description: row.guard.Description, UserIDs: users}
	})
}

func importGuard(ctx *nstate.Context, record nstate.Record[GuardData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	if _, err := uuid.Parse(record.Data.OwnerID); err != nil {
		return "", echo.NewHTTPError(http.StatusBadRequest, "owner_id invalid")
	}
	rctx := ctx.Request().Context()
	guard := db.Guard{}
	if record.ID != "" {
		guard.ID, err = uuid.Parse(record.ID)
		if err != nil {
			return "", echo.NewHTTPError(http.StatusBadRequest, "id invalid")
		}
		data, err := call(ctx, actor, http.MethodGet, "/api/campaign/"+record.Data.OwnerID+"/guard", nil)
		if err != nil {
			return "", err
		}
		guards := make([]db.Guard, 0)
		if err := json.Unmarshal(data, &guards); err != nil {
			return "", err
		}
		for _, one := range guards {
			if one.ID == guard.ID {
				guard = one
			}
		}
	} else {
		data, err := call(ctx, actor, http.MethodPost, "/api/campaign/"+record.Data.OwnerID+"/guard", map[string]any{"name": record.Data.Name, "description": record.Data.Description})
		if err != nil {
			return "", err
		}
		if err := json.Unmarshal(data, &guard); err != nil {
			return "", err
		}
	}
	for _, raw := range record.Data.UserIDs {
		user, err := uuid.Parse(raw)
		if err != nil {
			return "", echo.NewHTTPError(http.StatusBadRequest, "user_ids must be a list of ids")
		}
		if slices.Contains(guard.UserIDs, user) {
			continue
		}
		if _, err := call(ctx, actor, http.MethodPost, "/api/claim/"+guard.ID.String()+"/user", map[string]any{"user_id": user}); err != nil {
			return "", err
		}
	}
	return guard.ID.String(), putKey(rctx, GroupGuard, record.Key, guard.ID)
}
