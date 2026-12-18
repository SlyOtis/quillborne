package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/respond"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

var errStaleSheet = errors.New("the sheet changed since you opened it")

var coinKinds = []string{"pp", "gp", "ep", "sp", "cp"}

type BodyCharacter struct {
	Character *json.RawMessage `json:"character"`
	Metadata  map[string]any   `json:"metadata"`
	OwnerID   *uuid.UUID       `json:"owner_id"`
	Revision  *int             `json:"revision"`
}

type BodyInventory struct {
	Revision  *int             `json:"revision"`
	Item      *json.RawMessage `json:"item"`
	Quantity  *int             `json:"quantity"`
	Equipped  *bool            `json:"equipped"`
	Attuned   *bool            `json:"attuned"`
	Charges   *int             `json:"charges"`
	Container *string          `json:"container"`
}

type BodyCurrency struct {
	Revision *int           `json:"revision"`
	Currency map[string]int `json:"currency"`
}

type BodySources struct {
	Sources []string `json:"sources"`
}

func putCharacterMetadata(character *db.Character) {
	metadata := map[string]any{}
	_ = json.Unmarshal(character.Metadata, &metadata)
	metadata["is_public"] = character.IsPublic
	metadata["created_at"] = character.CreatedAt
	metadata["updated_at"] = character.UpdatedAt
	if character.LastPlayedAt != nil {
		metadata["last_played_at"] = *character.LastPlayedAt
	}
	if _, ok := metadata["tags"]; !ok {
		metadata["tags"] = []string{}
	}
	character.Metadata, _ = json.Marshal(metadata)
	if len(character.Sheet) == 0 {
		character.Sheet = json.RawMessage(`{}`)
	}
}

func getStoredMetadata(metadata map[string]any) (json.RawMessage, *bool) {
	stored := map[string]any{}
	var public *bool
	for key, value := range metadata {
		switch key {
		case "created_at", "updated_at", "last_played_at":
			continue
		case "is_public":
			if flag, ok := value.(bool); ok {
				public = &flag
			}
			continue
		}
		stored[key] = value
	}
	encoded, _ := json.Marshal(stored)
	return encoded, public
}

func putCharacterName(character *db.Character) {
	var sheet struct {
		Info struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"info"`
	}
	_ = json.Unmarshal(character.Sheet, &sheet)
	var metadata struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(character.Metadata, &metadata)
	character.Name = metadata.Name
	if character.Name == "" {
		character.Name = sheet.Info.Name
	}
	character.Description = sheet.Info.Description
}

func putCharacter(ctx context.Context, tx bun.Tx, character *db.Character, columns ...string) error {
	base := character.Revision
	character.Revision = base + 1
	res, err := tx.NewUpdate().Model(character).Column(append(columns, "revision")...).WherePK().Where("revision = ?", base).Exec(ctx)
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return errStaleSheet
	}
	return nil
}

func putSheet(ctx context.Context, character *db.Character, name, message string, claimID *uuid.UUID) error {
	character.UpdatedAt = time.Now()
	return db.Instance().RunInTx(ctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putCharacter(tctx, tx, character, "sheet", "sa_updated_at"); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, name, "update", db.OBJECT_TYPE_CHARACTER, character.ID, character.OwnerID, claimID, message)
	})
}

func postCharacterEvents(ctx context.Context, character *db.Character, op string) {
	broker.Post(ctx, broker.CharacterTopic(character.ID), broker.KindCharacter, character.ID.String(), op)
	if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && character.OwnerID != home {
		eventID := character.ID.String()
		if op == broker.OpDelete {
			eventID = character.OwnerID.String()
		}
		broker.Post(ctx, broker.CampaignTopic(character.OwnerID), broker.KindCharacter, eventID, op)
	}
}

func getSheetPart(character *db.Character, part string, into any) error {
	sheet := map[string]json.RawMessage{}
	if err := json.Unmarshal(character.Sheet, &sheet); err != nil {
		return err
	}
	if raw, ok := sheet[part]; ok && string(raw) != "null" {
		return json.Unmarshal(raw, into)
	}
	return nil
}

func putSheetPart(character *db.Character, part string, value any) error {
	sheet := map[string]json.RawMessage{}
	if err := json.Unmarshal(character.Sheet, &sheet); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	sheet[part] = raw
	character.Sheet, err = json.Marshal(sheet)
	return err
}

func getCoin(raw map[string]int) (map[string]int, bool) {
	coin := map[string]int{}
	for kind, amount := range raw {
		if !slices.Contains(coinKinds, kind) || amount < 0 {
			return nil, false
		}
		coin[kind] = amount
	}
	return coin, true
}

func getItemIndex(items []map[string]any, itemID string) int {
	return slices.IndexFunc(items, func(item map[string]any) bool {
		id, _ := item["id"].(string)
		return id == itemID
	})
}

func putPublicBinding(ctx context.Context, tx bun.Tx, w *Writer, objectType string, objectID uuid.UUID, public bool) error {
	access := sdb.ACCESS_MEMBER
	if public {
		access = sdb.ACCESS_MEMBER | sdb.ACCESS_READ
	}
	return putBindings(ctx, tx, w, objectType, objectID, map[uuid.UUID]sdb.ClaimAccess{*w.Access.ClaimID: access}, []uuid.UUID{*w.Access.ClaimID})
}

func GetCharacters(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	userID := actorID
	if raw := ctx.QueryParam("user_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid user_id, expected UUID")
		}
		userID = parsed
	}
	characters := make([]db.Character, 0)
	q := db.Instance().NewSelect().Model(&characters).Where("user_id = ?", userID)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("character.sa_updated_at DESC").Scan(ctx.Request().Context()); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCharacters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range characters {
		putCharacterMetadata(&characters[i])
	}
	return respond.JSON(ctx, http.StatusOK, characters, len(characters))
}

func GetCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	q := db.Instance().NewSelect().Model(&character).WherePK()
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ))
	}
	if err := q.Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}

func PostCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	var body BodyCharacter
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Character == nil {
		return respond.Error(ctx, http.StatusBadRequest, "character required")
	}
	rctx := ctx.Request().Context()
	var campaign *db.Campaign
	var ownerID *uuid.UUID
	if body.OwnerID != nil {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.OwnerID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PostCharacter: %v", err))
			return respond.ErrorInternal(ctx)
		}
		campaign = &db.Campaign{ID: *body.OwnerID}
		if err := getCampaign(rctx, campaign); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("PostCharacter: %v", err))
			return respond.ErrorInternal(ctx)
		}
		ownerID = &campaign.ID
	}
	w, err := postWriter(rctx, actorID, ownerID)
	if err != nil {
		if errors.Is(err, errNoOwner) {
			ctx.Logger().Error(err.Error())
			return respond.ErrorInternal(ctx)
		}
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	metadata, public := getStoredMetadata(body.Metadata)
	character := db.Character{
		UserID:    actorID,
		Sheet:     *body.Character,
		Metadata:  metadata,
		Sources:   json.RawMessage(`[]`),
		Revision:  1,
		OwnerID:   w.OwnerID,
		CreatedBy: w.Access.UserClaimID,
	}
	if public != nil {
		character.IsPublic = *public
	}
	putCharacterName(&character)
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&character).ExcludeColumn("id", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostCharacter", "create", db.OBJECT_TYPE_CHARACTER, character.ID, character.OwnerID, w.Access.UserClaimID, "Created a character"); err != nil {
			return err
		}
		if err := putPublicBinding(tctx, tx, w, db.OBJECT_TYPE_CHARACTER, character.ID, character.IsPublic); err != nil {
			return err
		}
		if campaign == nil {
			return nil
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			want[*ownerClaim] = sdb.ACCESS_READ | sdb.ACCESS_WRITE
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
			want[*memberClaim] = sdb.ACCESS_READ
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_CHARACTER, character.ID, want, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusCreated, character, 1)
}

func PutCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyCharacter
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Character != nil && body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	columns := []string{"sa_updated_at"}
	if body.Character != nil {
		if *body.Revision != character.Revision {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		character.Sheet = *body.Character
		now := time.Now()
		character.LastPlayedAt = &now
		columns = append(columns, "sheet", "last_played_at")
	}
	var public *bool
	if body.Metadata != nil {
		merged := map[string]any{}
		_ = json.Unmarshal(character.Metadata, &merged)
		for key, value := range body.Metadata {
			merged[key] = value
		}
		var stored json.RawMessage
		stored, public = getStoredMetadata(merged)
		character.Metadata = stored
		columns = append(columns, "metadata")
		if public != nil && *public != character.IsPublic {
			if character.UserID != actorID {
				return respond.Error(ctx, http.StatusForbidden, "Only the owner shares a sheet")
			}
			character.IsPublic = *public
			columns = append(columns, "is_public")
		} else {
			public = nil
		}
	}
	putCharacterName(&character)
	columns = append(columns, "name", "description")
	character.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if body.Character != nil {
			if err := putCharacter(tctx, tx, &character, columns...); err != nil {
				return err
			}
		} else if _, err := tx.NewUpdate().Model(&character).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if public != nil {
			w, err := postWriter(tctx, actorID, &character.OwnerID)
			if err != nil {
				return err
			}
			if err := putPublicBinding(tctx, tx, w, db.OBJECT_TYPE_CHARACTER, character.ID, *public); err != nil {
				return err
			}
		}
		return sdb.Write(tctx, tx, "PutCharacter", "update", db.OBJECT_TYPE_CHARACTER, character.ID, character.OwnerID, ac.UserClaimID, "Changed a character")
	}); err != nil {
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}

func PutCharacterPlayed(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterPlayed: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := db.Instance().NewUpdate().Table("character").Set("last_played_at = NOW()").Where("id = ?", characterID).Exec(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterPlayed: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func DeleteCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_OWNER)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&character).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteCharacter", "delete", db.OBJECT_TYPE_CHARACTER, character.ID, character.OwnerID, ac.UserClaimID, "Deleted a character")
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

func GetCharacterSources(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_OWNER); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCharacterSources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).Column("sources").WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCharacterSources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	sources := make([]string, 0)
	_ = json.Unmarshal(character.Sources, &sources)
	return respond.JSON(ctx, http.StatusOK, sources, len(sources))
}

func PutCharacterSources(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodySources
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_OWNER); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterSources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if body.Sources == nil {
		body.Sources = []string{}
	}
	encoded, _ := json.Marshal(body.Sources)
	if _, err := db.Instance().NewUpdate().Table("character").Set("sources = ?", string(encoded)).Set("sa_updated_at = NOW()").Where("id = ?", characterID).Exec(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterSources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, body.Sources, len(body.Sources))
}

func PostCharacterInventory(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyInventory
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	item := map[string]any{}
	if body.Item == nil || json.Unmarshal(*body.Item, &item) != nil {
		return respond.Error(ctx, http.StatusBadRequest, "item required")
	}
	itemID, _ := item["id"].(string)
	if itemID == "" {
		return respond.Error(ctx, http.StatusBadRequest, "item id required")
	}
	if quantity, held := item["quantity"]; held {
		if count, ok := quantity.(float64); !ok || count < 1 || count != math.Trunc(count) {
			return respond.Error(ctx, http.StatusBadRequest, "quantity must be a whole number of at least 1")
		}
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != character.Revision {
		return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
	}
	inventory := make([]map[string]any, 0)
	if err := getSheetPart(&character, "inventory", &inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if getItemIndex(inventory, itemID) >= 0 {
		return respond.Error(ctx, http.StatusBadRequest, "item id is already carried")
	}
	if err := putSheetPart(&character, "inventory", append(inventory, item)); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheet(rctx, &character, "PostCharacterInventory", "Gave an item", ac.UserClaimID); err != nil {
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}

func PutCharacterInventory(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	itemID := ctx.Param("item_id")
	var body BodyInventory
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	if body.Quantity != nil && *body.Quantity < 1 {
		return respond.Error(ctx, http.StatusBadRequest, "quantity must be at least 1")
	}
	if body.Charges != nil && *body.Charges < 0 {
		return respond.Error(ctx, http.StatusBadRequest, "charges must be zero or more")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != character.Revision {
		return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
	}
	inventory := make([]map[string]any, 0)
	if err := getSheetPart(&character, "inventory", &inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	index := getItemIndex(inventory, itemID)
	if index < 0 {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	if body.Container != nil && *body.Container != "" && (*body.Container == itemID || getItemIndex(inventory, *body.Container) < 0) {
		return respond.Error(ctx, http.StatusBadRequest, "container is not another carried item")
	}
	item := inventory[index]
	if body.Quantity != nil {
		item["quantity"] = *body.Quantity
	}
	if body.Equipped != nil {
		item["equipped"] = *body.Equipped
	}
	if body.Attuned != nil {
		attunement, _ := item["attunement"].(map[string]any)
		if attunement == nil {
			attunement = map[string]any{"required": false}
		}
		attunement["attuned"] = *body.Attuned
		item["attunement"] = attunement
	}
	if body.Charges != nil {
		item["spent"] = *body.Charges
	}
	if body.Container != nil {
		if *body.Container == "" {
			delete(item, "inside")
		} else {
			item["inside"] = *body.Container
		}
	}
	if err := putSheetPart(&character, "inventory", inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheet(rctx, &character, "PutCharacterInventory", "Changed an item", ac.UserClaimID); err != nil {
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}

func DeleteCharacterInventory(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	itemID := ctx.Param("item_id")
	var body BodyInventory
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != character.Revision {
		return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
	}
	inventory := make([]map[string]any, 0)
	if err := getSheetPart(&character, "inventory", &inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	index := getItemIndex(inventory, itemID)
	if index < 0 {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	if err := putSheetPart(&character, "inventory", slices.Delete(inventory, index, index+1)); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheet(rctx, &character, "DeleteCharacterInventory", "Removed an item", ac.UserClaimID); err != nil {
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCharacterInventory: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}

func PutCharacterCurrency(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	characterID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyCurrency
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	coin, valid := getCoin(body.Currency)
	if !valid {
		return respond.Error(ctx, http.StatusBadRequest, "currency takes pp, gp, ep, sp and cp of zero or more")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterCurrency: %v", err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterCurrency: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != character.Revision {
		return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
	}
	currency := map[string]any{}
	if err := getSheetPart(&character, "currency", &currency); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterCurrency: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for kind, amount := range coin {
		currency[kind] = amount
	}
	if err := putSheetPart(&character, "currency", currency); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCharacterCurrency: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheet(rctx, &character, "PutCharacterCurrency", "Set coin", ac.UserClaimID); err != nil {
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCharacterCurrency: %v", err))
		return respond.ErrorInternal(ctx)
	}
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	putCharacterMetadata(&character)
	return respond.JSON(ctx, http.StatusOK, character, 1)
}
