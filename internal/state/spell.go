package state

import (
	"net/http"
	"os"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	nstate "github.com/nimling/nimbody/v2/state"
)

const GroupSpell = "spell"

type SpellData struct {
	UserID          string   `json:"user_id"`
	IsPublic        bool     `json:"is_public"`
	OwnerID         *string  `json:"owner_id,omitempty"`
	Name            string   `json:"name"`
	Level           int      `json:"level"`
	CastingTime     string   `json:"casting_time"`
	RangeArea       string   `json:"range_area"`
	Components      []string `json:"components"`
	Material        string   `json:"material,omitempty"`
	Duration        string   `json:"duration"`
	IsConcentration bool     `json:"is_concentration"`
	IsRitual        bool     `json:"is_ritual"`
	IsHomebrew      bool     `json:"is_homebrew"`
	School          string   `json:"school"`
	AttackSave      string   `json:"attack_save,omitempty"`
	DamageEffect    string   `json:"damage_effect,omitempty"`
	Description     string   `json:"description,omitempty"`
	HigherLevels    string   `json:"higher_levels,omitempty"`
	Tags            []string `json:"tags"`
	Classes         []string `json:"classes"`
	Source          string   `json:"source,omitempty"`
	SourcePage      int      `json:"source_page"`
	SourceURL       string   `json:"source_url,omitempty"`
}

func getSpellGroup() nstate.Group[SpellData] {
	return nstate.Group[SpellData]{
		Name: GroupSpell,
		Schema: getSchema(map[string]any{
			"user_id":          getOwner("The player who wrote it."),
			"is_public":        getProperty("boolean", "Whether every signed in player reads it; a campaign's spell is never public."),
			"owner_id":         getRef(GroupCampaign),
			"name":             getProperty("string", "The spell name."),
			"level":            getProperty("integer", "The spell level, 0 for a cantrip."),
			"casting_time":     getProperty("string", "The casting time as written, 1 Action or 1 Bonus Action."),
			"range_area":       getProperty("string", "The range and area as written, 120 ft. or Self (15 ft. cone)."),
			"components":       getJSON("The components, each of V, S and M."),
			"material":         getProperty("string", "What the material component names."),
			"duration":         getProperty("string", "The duration as written, Instantaneous or 1 Minute."),
			"is_concentration": getProperty("boolean", "Whether the spell needs concentration."),
			"is_ritual":        getProperty("boolean", "Whether the spell can be cast as a ritual."),
			"is_homebrew":      getProperty("boolean", "Whether a player made the spell by hand in the spell builder; unset for one imported from a source."),
			"school":           getProperty("string", "The school of magic."),
			"attack_save":      getProperty("string", "The attack or the saving throw, Ranged or WIS Save."),
			"damage_effect":    getProperty("string", "The damage type or the effect, Radiant or Healing."),
			"description":      getProperty("string", "What the spell does, as a block document."),
			"higher_levels":    getProperty("string", "What casting it with a higher slot changes."),
			"tags":             getJSON("The spell tags, Damage or Buff."),
			"classes":          getJSON("The classes and subclasses the spell is available for."),
			"source":           getProperty("string", "The book it comes from."),
			"source_page":      getProperty("integer", "The page in that book, 0 when unknown."),
			"source_url":       getProperty("string", "The address it was read from."),
		}, "user_id", "name"),
		DependsOn: []string{GroupCampaign},
		Refs:      map[string]string{"owner_id": GroupCampaign},
		Filters:   []string{"owner_id", "user_id"},
		Export:    exportSpells,
		Import:    importSpell,
		Delete:    deleteSpell,
	}
}

func exportSpells(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[SpellData], error) {
	rows := make([]db.Spell, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_SPELL, "spell", &rows, "spell.sa_created_at ASC, spell.id ASC"); err != nil {
		return nil, err
	}
	return getRecords(ctx, GroupSpell, query, rows, func(row db.Spell) uuid.UUID { return row.ID }, func(row db.Spell) SpellData {
		data := SpellData{
			UserID:          row.UserID.String(),
			IsPublic:        row.IsPublic,
			Name:            row.Name,
			Level:           row.Level,
			CastingTime:     row.CastingTime,
			RangeArea:       row.RangeArea,
			Components:      row.Components,
			Material:        row.Material,
			Duration:        row.Duration,
			IsConcentration: row.IsConcentration,
			IsRitual:        row.IsRitual,
			IsHomebrew:      row.IsHomebrew,
			School:          row.School,
			AttackSave:      row.AttackSave,
			DamageEffect:    row.DamageEffect,
			Description:     row.Description,
			HigherLevels:    row.HigherLevels,
			Tags:            row.Tags,
			Classes:         row.Classes,
			Source:          row.Source,
			SourcePage:      row.SourcePage,
			SourceURL:       row.SourceURL,
		}
		if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && row.OwnerID != home {
			data.OwnerID = getText(&row.OwnerID)
		}
		return data
	})
}

func importSpell(ctx *nstate.Context, record nstate.Record[SpellData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"is_public":        record.Data.IsPublic,
		"name":             record.Data.Name,
		"level":            record.Data.Level,
		"casting_time":     record.Data.CastingTime,
		"range_area":       record.Data.RangeArea,
		"material":         record.Data.Material,
		"duration":         record.Data.Duration,
		"is_concentration": record.Data.IsConcentration,
		"is_ritual":        record.Data.IsRitual,
		"is_homebrew":      record.Data.IsHomebrew,
		"school":           record.Data.School,
		"attack_save":      record.Data.AttackSave,
		"damage_effect":    record.Data.DamageEffect,
		"description":      record.Data.Description,
		"higher_levels":    record.Data.HigherLevels,
		"source":           record.Data.Source,
		"source_page":      record.Data.SourcePage,
		"source_url":       record.Data.SourceURL,
	}
	for name, list := range map[string][]string{"components": record.Data.Components, "tags": record.Data.Tags, "classes": record.Data.Classes} {
		if list != nil {
			body[name] = list
		}
	}
	rctx := ctx.Request().Context()
	if record.ID == "" {
		if record.Data.OwnerID != nil {
			body["owner_id"] = *record.Data.OwnerID
		}
		data, err := call(ctx, actor, http.MethodPost, "/api/spell", body)
		if err != nil {
			return "", err
		}
		id, err := getID(data)
		if err != nil {
			return "", err
		}
		return id.String(), putKey(rctx, GroupSpell, record.Key, id)
	}
	id, err := getRecordID(record.ID)
	if err != nil {
		return "", err
	}
	if _, err := call(ctx, actor, http.MethodPut, "/api/spell/"+record.ID, body); err != nil {
		return "", err
	}
	return record.ID, putKey(rctx, GroupSpell, record.Key, id)
}

func deleteSpell(ctx *nstate.Context, id string) error {
	actor, err := getCaller(ctx)
	if err != nil {
		return err
	}
	_, err = call(ctx, actor, http.MethodDelete, "/api/spell/"+id, nil)
	return err
}
