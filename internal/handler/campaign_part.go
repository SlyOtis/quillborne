package handler

import (
	"bytes"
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
	"github.com/nimling/nimbody/v2"
	"github.com/nimling/nimbody/v2/query"
	"github.com/nimling/nimbody/v2/respond"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

type BodyMap struct {
	Title       *string          `json:"title"`
	ImageURL    *string          `json:"image_url"`
	Layers      *json.RawMessage `json:"layers"`
	Markers     *json.RawMessage `json:"markers"`
	IsVisible   *bool            `json:"is_visible"`
	MinZoom     *float64         `json:"min_zoom"`
	MaxZoom     *float64         `json:"max_zoom"`
	Plan        *json.RawMessage `json:"plan"`
	ParentMapID *uuid.UUID       `json:"parent_map_id"`
	Unit        *string          `json:"unit"`
	UnitPerPx   *float64         `json:"unit_per_px"`
	Grid        *float64         `json:"grid"`
}

type BodyShare struct {
	ShareUsers     *[]uuid.UUID `json:"share_users"`
	ShareCampaigns *[]uuid.UUID `json:"share_campaigns"`
}

type BodyEncounter struct {
	Title      *string          `json:"title"`
	Combatants *json.RawMessage `json:"combatants"`
	Round      *int             `json:"round"`
	Turn       *int             `json:"turn"`
	IsActive   *bool            `json:"is_active"`
	BodyShare
}

type BodySong struct {
	Title    *string    `json:"title"`
	OwnerID  *uuid.UUID `json:"owner_id"`
	Address  *string    `json:"address"`
	Duration *float64   `json:"duration"`
	BodyShare
}

type BodyChatEntry struct {
	AuthorName *string          `json:"author_name"`
	Kind       *string          `json:"kind"`
	Body       *string          `json:"body"`
	Query      *string          `json:"query"`
	IsHidden   *bool            `json:"is_hidden"`
	CardKind   *string          `json:"card_kind"`
	RollKind   *string          `json:"roll_kind"`
	Formula    *string          `json:"formula"`
	Dice       *json.RawMessage `json:"dice"`
	Roll       *float64         `json:"roll"`
	Total      *float64         `json:"total"`
}

type BodyStash struct {
	Revision *int             `json:"revision"`
	Items    *json.RawMessage `json:"items"`
	Coin     map[string]int   `json:"coin"`
}

type BodyStashItem struct {
	Revision *int             `json:"revision"`
	Item     *json.RawMessage `json:"item"`
}

type BodyStashCoin struct {
	Revision *int           `json:"revision"`
	Coin     map[string]int `json:"coin"`
}

type BodyStashMove struct {
	Revision          *int           `json:"revision"`
	CharacterID       *uuid.UUID     `json:"character_id"`
	CharacterRevision *int           `json:"character_revision"`
	ItemID            *string        `json:"item_id"`
	Quantity          *int           `json:"quantity"`
	Coin              map[string]int `json:"coin"`
}

var errStaleStash = errors.New("the stash changed since you opened it")

var errStashMove = errors.New("the move is more than its source holds")

func putShareBody(share *db.Share, body BodyShare) bool {
	if body.ShareUsers != nil {
		share.ShareUsers = *body.ShareUsers
	}
	if body.ShareCampaigns != nil {
		share.ShareCampaigns = *body.ShareCampaigns
	}
	if share.ShareUsers == nil {
		share.ShareUsers = []uuid.UUID{}
	}
	if share.ShareCampaigns == nil {
		share.ShareCampaigns = []uuid.UUID{}
	}
	return body.ShareUsers != nil || body.ShareCampaigns != nil
}

func GetMaps(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetMaps: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetMaps: %v", err))
		return respond.ErrorInternal(ctx)
	}
	maps := make([]db.CampaignMap, 0)
	q := db.Instance().NewSelect().Model(&maps).Where("campaign_map.sa_owner_id = ?", campaign.ID).Where("campaign_map.kind = ?", db.CAMPAIGN_MAP_KIND_MAP)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("campaign_map.sa_created_at").Scan(ctx.Request().Context()); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetMaps: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(maps))
	for _, item := range maps {
		ids = append(ids, item.ID)
	}
	visible, err := GetVisible(ctx.Request().Context(), db.OBJECT_TYPE_CAMPAIGN_MAP, campaign.ID, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetMaps: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range maps {
		maps[i].IsVisible = visible[maps[i].ID]
		if maps[i].ParentID != maps[i].ID {
			parent := maps[i].ParentID
			maps[i].ParentMapID = &parent
		}
	}
	return respond.JSON(ctx, http.StatusOK, maps, len(maps))
}

func PostMap(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, getToolAccess(db.MAP_TOOL_ADD)); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var body BodyMap
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.CampaignMap{
		ID:        uuid.New(),
		Kind:      db.CAMPAIGN_MAP_KIND_MAP,
		UserID:    actorID,
		Layers:    json.RawMessage(`[]`),
		Markers:   json.RawMessage(`[]`),
		Fields:    json.RawMessage(`{}`),
		MinZoom:   1,
		MaxZoom:   8,
		OwnerID:   w.OwnerID,
		CreatedBy: w.Access.UserClaimID,
	}
	item.ParentID = item.ID
	item.RootID = item.ID
	if body.ParentMapID != nil {
		parent := db.CampaignMap{ID: *body.ParentMapID}
		if err := db.Instance().NewSelect().Model(&parent).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "parent_map_id is not a map of this campaign")
		}
		item.ParentID = parent.ID
		item.RootID = parent.RootID
	}
	if body.Title != nil {
		item.Title = *body.Title
	}
	if body.ImageURL != nil {
		item.ImageURL = *body.ImageURL
	}
	if body.Layers != nil {
		item.Layers = *body.Layers
	}
	if body.Markers != nil {
		item.Markers = *body.Markers
	}
	if body.IsVisible != nil {
		item.IsVisible = *body.IsVisible
	}
	if body.MinZoom != nil {
		item.MinZoom = *body.MinZoom
	}
	if body.MaxZoom != nil {
		item.MaxZoom = *body.MaxZoom
	}
	if body.Plan != nil {
		item.Plan = *body.Plan
	}
	if body.Unit != nil {
		item.Unit = *body.Unit
	}
	if body.UnitPerPx != nil {
		item.UnitPerPx = *body.UnitPerPx
	}
	if body.Grid != nil {
		item.Grid = *body.Grid
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&item).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostMap", "create", db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, item.OwnerID, w.Access.UserClaimID, item.Title); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			want[*ownerClaim] = sdb.ACCESS_ALL
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil && item.IsVisible {
			want[*memberClaim] = sdb.ACCESS_READ
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, want, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if item.ParentID != item.ID {
		parent := item.ParentID
		item.ParentMapID = &parent
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindMap, item.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, item, 1)
}

func PutMap(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	var body BodyMap
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	need := getToolAccess(db.MAP_TOOL_PINS)
	if body.Unit != nil || body.UnitPerPx != nil || body.Grid != nil {
		need |= getToolAccess(db.MAP_TOOL_PLAN)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, mapID, db.OBJECT_TYPE_CAMPAIGN_MAP, need)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.CampaignMap{ID: mapID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	columns := []string{"sa_updated_at"}
	if body.Title != nil {
		item.Title = *body.Title
		columns = append(columns, "title")
	}
	if body.ImageURL != nil {
		item.ImageURL = *body.ImageURL
		columns = append(columns, "image_url")
	}
	if body.Layers != nil {
		item.Layers = *body.Layers
		columns = append(columns, "layers")
	}
	if body.Markers != nil {
		item.Markers = *body.Markers
		columns = append(columns, "markers")
	}
	if body.MinZoom != nil {
		item.MinZoom = *body.MinZoom
		columns = append(columns, "min_zoom")
	}
	if body.MaxZoom != nil {
		item.MaxZoom = *body.MaxZoom
		columns = append(columns, "max_zoom")
	}
	if body.Plan != nil {
		item.Plan = *body.Plan
		columns = append(columns, "plan")
	}
	if body.Unit != nil {
		item.Unit = *body.Unit
		columns = append(columns, "unit")
	}
	if body.UnitPerPx != nil {
		item.UnitPerPx = *body.UnitPerPx
		columns = append(columns, "unit_per_px")
	}
	if body.Grid != nil {
		item.Grid = *body.Grid
		columns = append(columns, "grid")
	}
	var w *Writer
	var held membership
	if body.IsVisible != nil {
		if w, err = postWriter(rctx, actorID, &item.OwnerID); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
			return respond.ErrorInternal(ctx)
		}
		memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
			return respond.ErrorInternal(ctx)
		}
		held = memberships[campaign.ID]
	}
	visible, err := GetVisible(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, campaign.ID, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	shown := visible[item.ID]
	item.IsVisible = shown
	if w != nil && held.memberClaim != nil {
		item.IsVisible = *body.IsVisible
	}
	item.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&item).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PutMap", "update", db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, item.OwnerID, ac.UserClaimID, item.Title); err != nil {
			return err
		}
		if w == nil || held.memberClaim == nil {
			return nil
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if *body.IsVisible {
			want[*held.memberClaim] = sdb.ACCESS_READ
		}
		if err := putBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, want, []uuid.UUID{*held.memberClaim}); err != nil {
			return err
		}
		areas := make([]uuid.UUID, 0)
		if err := tx.NewSelect().Model((*db.CampaignMap)(nil)).Column("id").Where("sa_parent_id = ?", item.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_AREA).Scan(tctx, &areas); err != nil {
			return err
		}
		guards, err := getHiddenGuards(tctx, db.OBJECT_TYPE_CAMPAIGN_MAP, item.OwnerID, areas)
		if err != nil {
			return err
		}
		for _, area := range areas {
			if guards[area] != nil {
				continue
			}
			if err := putHiddenBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, area, nil, *body.IsVisible, held); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if item.ParentID != item.ID {
		parent := item.ParentID
		item.ParentMapID = &parent
	}
	eventID := item.ID.String()
	if shown && !item.IsVisible {
		eventID = campaign.ID.String()
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindMap, eventID, broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func DeleteMap(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, mapID, db.OBJECT_TYPE_CAMPAIGN_MAP, getToolAccess(db.MAP_TOOL_DELETE))
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.CampaignMap{ID: mapID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Table("campaign_map").Set("sa_deleted_at = NOW()").Where("sa_root_id = ? AND (id = ? OR sa_parent_id = ?)", item.RootID, item.ID, item.ID).Where("sa_deleted_at IS NULL").Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteMap", "delete", db.OBJECT_TYPE_CAMPAIGN_MAP, item.ID, item.OwnerID, ac.UserClaimID, item.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteMap: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindMap, campaign.ID.String(), broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

type BodyMark struct {
	Kind    *string          `json:"kind"`
	Title   *string          `json:"title"`
	Fields  *json.RawMessage `json:"fields"`
	GuardID *uuid.UUID       `json:"guard_id"`
}

func getMarkFields(kind string, raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil, errors.New("fields must be an object")
	}
	if kind != db.CAMPAIGN_MAP_KIND_AREA {
		return json.RawMessage(trimmed), nil
	}
	area := struct {
		Shape  string       `json:"shape"`
		Points [][2]float64 `json:"points"`
	}{}
	if err := json.Unmarshal(trimmed, &area); err != nil {
		return nil, errors.New("an area's points are [x, y] pairs")
	}
	if !slices.Contains([]string{"rect", "circle", "oval", "free"}, area.Shape) {
		return nil, errors.New("an area's shape is rect, circle, oval or free")
	}
	return json.RawMessage(trimmed), nil
}

func GetCampaignMapMarks(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMarks: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, mapID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMarks: %v", err))
		return respond.ErrorInternal(ctx)
	}
	marks := make([]db.CampaignMap, 0)
	q := db.Instance().NewSelect().Model(&marks).
		Where("campaign_map.sa_owner_id = ?", campaign.ID).
		Where("campaign_map.sa_parent_id = ?", mapID).
		Where("campaign_map.kind <> ?", db.CAMPAIGN_MAP_KIND_MAP)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("campaign_map.sa_created_at").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMarks: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(marks))
	for _, mark := range marks {
		ids = append(ids, mark.ID)
	}
	guards, err := getHiddenGuards(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, campaign.ID, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMarks: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range marks {
		parent := marks[i].ParentID
		marks[i].ParentMapID = &parent
		marks[i].Guard = guards[marks[i].ID]
	}
	return respond.JSON(ctx, http.StatusOK, marks, len(marks))
}

func GetCampaignMapMark(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	markID, err := uuid.Parse(ctx.Param("mark_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid mark_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, markID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark := db.CampaignMap{ID: markID}
	q := db.Instance().NewSelect().Model(&mark).WherePK().
		Where("campaign_map.sa_owner_id = ?", campaign.ID).
		Where("campaign_map.sa_parent_id = ?", mapID).
		Where("campaign_map.kind <> ?", db.CAMPAIGN_MAP_KIND_MAP)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ))
	}
	if err := q.Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	guards, err := getHiddenGuards(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, mark.OwnerID, []uuid.UUID{mark.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark.ParentMapID = &mapID
	mark.Guard = guards[mark.ID]
	return respond.JSON(ctx, http.StatusOK, mark, 1)
}

func PostCampaignMapMark(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	var body BodyMark
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Kind == nil || (*body.Kind != db.CAMPAIGN_MAP_KIND_PIN && *body.Kind != db.CAMPAIGN_MAP_KIND_AREA) {
		return respond.Error(ctx, http.StatusBadRequest, "kind must be pin or area")
	}
	if body.Fields == nil {
		return respond.Error(ctx, http.StatusBadRequest, "fields required")
	}
	fields, err := getMarkFields(*body.Kind, *body.Fields)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	if *body.Kind == db.CAMPAIGN_MAP_KIND_PIN && body.GuardID == nil {
		return respond.Error(ctx, http.StatusBadRequest, "a pin is kept as a mark only behind a guard, guard_id required")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, mapID, db.OBJECT_TYPE_CAMPAIGN_MAP, getToolAccess(db.MAP_TOOL_PINS)); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if body.GuardID != nil {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.GuardID, sdb.OBJECT_TYPE_CLAIM, sdb.ACCESS_WRITE); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	item := db.CampaignMap{ID: mapID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	held := memberships[campaign.ID]
	var guard *db.Guard
	if body.GuardID != nil {
		if guard = getGuard(held.guards, *body.GuardID); guard == nil {
			return respond.Error(ctx, http.StatusBadRequest, "guard_id is not a guard of the map's campaign")
		}
	}
	visible, err := GetVisible(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, campaign.ID, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark := db.CampaignMap{
		ID:        uuid.New(),
		Kind:      *body.Kind,
		UserID:    actorID,
		Fields:    fields,
		ParentID:  item.ID,
		RootID:    item.RootID,
		OwnerID:   w.OwnerID,
		CreatedBy: w.Access.UserClaimID,
	}
	if body.Title != nil {
		mark.Title = *body.Title
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&mark).ExcludeColumn("image_url", "layers", "markers", "min_zoom", "max_zoom", "plan", "unit", "unit_per_px", "grid", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostCampaignMapMark", "create", db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, mark.OwnerID, w.Access.UserClaimID, mark.Title); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		return putHiddenBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, body.GuardID, visible[item.ID], held)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark.ParentMapID = &mapID
	if guard != nil {
		mark.Guard = &db.Guard{ID: guard.ID, Name: guard.Name, Description: guard.Description, UserIDs: []uuid.UUID{}}
	}
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindMap, mark.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, mark, 1)
}

func PutCampaignMapMark(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	markID, err := uuid.Parse(ctx.Param("mark_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid mark_id, expected UUID")
	}
	var body BodyMark
	val, err := nimbody.Bind(ctx, &body)
	if err != nil || val.IsEmpty() {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, markID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, markID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if body.GuardID != nil {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.GuardID, sdb.OBJECT_TYPE_CLAIM, sdb.ACCESS_WRITE); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	item := db.CampaignMap{ID: mapID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("kind = ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark := db.CampaignMap{ID: markID}
	if err := db.Instance().NewSelect().Model(&mark).WherePK().Where("sa_parent_id = ?", item.ID).Where("kind <> ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if body.Kind != nil && *body.Kind != mark.Kind {
		return respond.Error(ctx, http.StatusBadRequest, "kind is set when the mark is made")
	}
	columns := []string{"sa_updated_at"}
	if body.Title != nil {
		mark.Title = *body.Title
		columns = append(columns, "title")
	}
	if body.Fields != nil {
		if mark.Fields, err = getMarkFields(mark.Kind, *body.Fields); err != nil {
			return respond.Error(ctx, http.StatusBadRequest, err.Error())
		}
		columns = append(columns, "fields")
	}
	rebound := val.HasKey("guard_id")
	if rebound && body.GuardID == nil && mark.Kind == db.CAMPAIGN_MAP_KIND_PIN {
		return respond.Error(ctx, http.StatusBadRequest, "a pin is kept as a mark only behind a guard, guard_id required")
	}
	var held membership
	var w *Writer
	visible := map[uuid.UUID]bool{}
	if rebound {
		memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
			return respond.ErrorInternal(ctx)
		}
		held = memberships[campaign.ID]
		if body.GuardID != nil && getGuard(held.guards, *body.GuardID) == nil {
			return respond.Error(ctx, http.StatusBadRequest, "guard_id is not a guard of the map's campaign")
		}
		if visible, err = GetVisible(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, campaign.ID, []uuid.UUID{item.ID}); err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
			return respond.ErrorInternal(ctx)
		}
		if w, err = postWriter(rctx, actorID, &mark.OwnerID); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	mark.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&mark).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PutCampaignMapMark", "update", db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, mark.OwnerID, ac.UserClaimID, mark.Title); err != nil {
			return err
		}
		if w == nil {
			return nil
		}
		return putHiddenBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, body.GuardID, visible[item.ID], held)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	guards, err := getHiddenGuards(rctx, db.OBJECT_TYPE_CAMPAIGN_MAP, mark.OwnerID, []uuid.UUID{mark.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark.ParentMapID = &mapID
	mark.Guard = guards[mark.ID]
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindMap, mark.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, mark, 1)
}

func DeleteCampaignMapMark(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	mapID, err := uuid.Parse(ctx.Param("map_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid map_id, expected UUID")
	}
	markID, err := uuid.Parse(ctx.Param("mark_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid mark_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, markID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, markID, db.OBJECT_TYPE_CAMPAIGN_MAP, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	mark := db.CampaignMap{ID: markID}
	if err := db.Instance().NewSelect().Model(&mark).WherePK().Where("sa_owner_id = ?", campaign.ID).Where("sa_parent_id = ?", mapID).Where("kind <> ?", db.CAMPAIGN_MAP_KIND_MAP).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&mark).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteCampaignMapMark", "delete", db.OBJECT_TYPE_CAMPAIGN_MAP, mark.ID, mark.OwnerID, ac.UserClaimID, mark.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignMapMark: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindMap, mapID.String(), broker.OpUpdate)
	return respond.NoContent(ctx, http.StatusOK)
}

func GetEncounters(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetEncounters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetEncounters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	encounters := make([]db.Encounter, 0)
	q := db.Instance().NewSelect().Model(&encounters).Where("encounter.sa_owner_id = ?", campaign.ID)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_ENCOUNTER, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_ENCOUNTER, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("encounter.sa_created_at DESC").Scan(ctx.Request().Context()); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetEncounters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(encounters))
	for _, item := range encounters {
		ids = append(ids, item.ID)
	}
	shares, err := getShares(ctx.Request().Context(), db.OBJECT_TYPE_ENCOUNTER, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetEncounters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range encounters {
		encounters[i].Share = shares[encounters[i].ID].Share
	}
	return respond.JSON(ctx, http.StatusOK, encounters, len(encounters))
}

func GetEncounter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	encounterID, err := uuid.Parse(ctx.Param("encounter_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid encounter_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	uc, err := sdb.Instance().MutationAccess(rctx, actorID, encounterID, db.OBJECT_TYPE_ENCOUNTER, sdb.ACCESS_READ)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Encounter{ID: encounterID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaignID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_ENCOUNTER, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item.Share = shares[item.ID].Share
	if withAccess {
		item.Access = uc
	}
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func PostEncounter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var body BodyEncounter
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, errNoOwner) {
			ctx.Logger().Error(err.Error())
			return respond.ErrorInternal(ctx)
		}
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Encounter{
		UserID:     actorID,
		Title:      "Untitled encounter",
		Combatants: json.RawMessage(`[]`),
		Round:      1,
		OwnerID:    w.OwnerID,
		CreatedBy:  w.Access.UserClaimID,
	}
	if body.Title != nil {
		item.Title = *body.Title
	}
	if body.Combatants != nil {
		item.Combatants = *body.Combatants
	}
	if body.Round != nil {
		item.Round = *body.Round
	}
	if body.Turn != nil {
		item.Turn = *body.Turn
	}
	if body.IsActive != nil {
		item.IsActive = *body.IsActive
	}
	putShareBody(&item.Share, body.BodyShare)
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&item).ExcludeColumn("id", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostEncounter", "create", db.OBJECT_TYPE_ENCOUNTER, item.ID, item.OwnerID, w.Access.UserClaimID, item.Title); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_ENCOUNTER, item.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		fixed := map[uuid.UUID]sdb.ClaimAccess{}
		managed := []uuid.UUID{}
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			fixed[*ownerClaim] = sdb.ACCESS_ALL
			managed = append(managed, *ownerClaim)
		}
		return putShare(tctx, tx, w, db.OBJECT_TYPE_ENCOUNTER, item.ID, &item.Share, fixed, managed)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindEncounter, item.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, item, 1)
}

func PutEncounter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	encounterID, err := uuid.Parse(ctx.Param("encounter_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid encounter_id, expected UUID")
	}
	var body BodyEncounter
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, encounterID, db.OBJECT_TYPE_ENCOUNTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Encounter{ID: encounterID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_ENCOUNTER, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item.Share = shares[item.ID].Share
	columns := []string{"sa_updated_at"}
	if body.Title != nil {
		item.Title = *body.Title
		columns = append(columns, "title")
	}
	if body.Combatants != nil {
		item.Combatants = *body.Combatants
		columns = append(columns, "combatants")
	}
	if body.Round != nil {
		item.Round = *body.Round
		columns = append(columns, "round")
	}
	if body.Turn != nil {
		item.Turn = *body.Turn
		columns = append(columns, "turn")
	}
	if body.IsActive != nil {
		item.IsActive = *body.IsActive
		columns = append(columns, "is_active")
	}
	var w *Writer
	if putShareBody(&item.Share, body.BodyShare) {
		if w, err = postWriter(rctx, actorID, &item.OwnerID); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	item.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if w != nil {
			memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
			if err != nil {
				return err
			}
			fixed := map[uuid.UUID]sdb.ClaimAccess{}
			managed := []uuid.UUID{}
			if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
				fixed[*ownerClaim] = sdb.ACCESS_ALL
				managed = append(managed, *ownerClaim)
			}
			if err := putShare(tctx, tx, w, db.OBJECT_TYPE_ENCOUNTER, item.ID, &item.Share, fixed, managed); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Model(&item).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PutEncounter", "update", db.OBJECT_TYPE_ENCOUNTER, item.ID, item.OwnerID, ac.UserClaimID, item.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindEncounter, item.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func DeleteEncounter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	encounterID, err := uuid.Parse(ctx.Param("encounter_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid encounter_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, encounterID, db.OBJECT_TYPE_ENCOUNTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Encounter{ID: encounterID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Where("sa_owner_id = ?", campaign.ID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&item).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteEncounter", "delete", db.OBJECT_TYPE_ENCOUNTER, item.ID, item.OwnerID, ac.UserClaimID, item.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteEncounter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindEncounter, campaign.ID.String(), broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

func GetSongs(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	songs := make([]db.Song, 0)
	q := db.Instance().NewSelect().Model(&songs)
	if raw := ctx.QueryParam("owner_id"); raw != "" {
		campaign := &db.Campaign{}
		if campaign.ID, ok = getUUID(raw); !ok {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid owner_id, expected UUID")
		}
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("GetSongs: %v", err))
			return respond.ErrorInternal(ctx)
		}
		if err := getCampaign(rctx, campaign); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("GetSongs: %v", err))
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("song.sa_owner_id = ?", campaign.ID)
	} else {
		home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
		if err != nil {
			ctx.Logger().Error(errNoOwner.Error())
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("song.sa_owner_id = ?", home).Where("song.user_id = ?", actorID)
	}
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_SONG, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_SONG, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("song.title").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetSongs: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(songs))
	for _, item := range songs {
		ids = append(ids, item.ID)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_SONG, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetSongs: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range songs {
		songs[i].Share = shares[songs[i].ID].Share
	}
	return respond.JSON(ctx, http.StatusOK, songs, len(songs))
}

func GetSong(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	songID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	uc, err := sdb.Instance().MutationAccess(rctx, actorID, songID, db.OBJECT_TYPE_SONG, sdb.ACCESS_READ)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Song{ID: songID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_SONG, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item.Share = shares[item.ID].Share
	if withAccess {
		item.Access = uc
	}
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func PostSong(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	var body BodySong
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	var ownerID *uuid.UUID
	if body.OwnerID != nil {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.OwnerID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PostSong: %v", err))
			return respond.ErrorInternal(ctx)
		}
		campaign := &db.Campaign{ID: *body.OwnerID}
		if err := getCampaign(rctx, campaign); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("PostSong: %v", err))
			return respond.ErrorInternal(ctx)
		}
		ownerID = &campaign.ID
	}
	w, err := postWriter(rctx, actorID, ownerID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Song{UserID: actorID, OwnerID: w.OwnerID, CreatedBy: w.Access.UserClaimID}
	if body.Title != nil {
		item.Title = *body.Title
	}
	if body.Address != nil {
		item.Address = *body.Address
	}
	if body.Duration != nil {
		item.Duration = *body.Duration
	}
	putShareBody(&item.Share, body.BodyShare)
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&item).ExcludeColumn("id", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostSong", "create", db.OBJECT_TYPE_SONG, item.ID, item.OwnerID, w.Access.UserClaimID, item.Title); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_SONG, item.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		return putShare(tctx, tx, w, db.OBJECT_TYPE_SONG, item.ID, &item.Share, nil, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && item.OwnerID != home {
		broker.Post(rctx, broker.CampaignTopic(item.OwnerID), broker.KindSong, item.ID.String(), broker.OpCreate)
	}
	return respond.JSON(ctx, http.StatusCreated, item, 1)
}

func PutSong(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	songID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodySong
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, songID, db.OBJECT_TYPE_SONG, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Song{ID: songID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_SONG, []uuid.UUID{item.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item.Share = shares[item.ID].Share
	columns := []string{"sa_updated_at"}
	if body.Title != nil {
		item.Title = *body.Title
		columns = append(columns, "title")
	}
	if body.Address != nil {
		item.Address = *body.Address
		columns = append(columns, "address")
	}
	if body.Duration != nil {
		item.Duration = *body.Duration
		columns = append(columns, "duration")
	}
	var w *Writer
	if putShareBody(&item.Share, body.BodyShare) {
		if w, err = postWriter(rctx, actorID, &item.OwnerID); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutSong: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	item.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if w != nil {
			if err := putShare(tctx, tx, w, db.OBJECT_TYPE_SONG, item.ID, &item.Share, nil, nil); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Model(&item).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PutSong", "update", db.OBJECT_TYPE_SONG, item.ID, item.OwnerID, ac.UserClaimID, item.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && item.OwnerID != home {
		broker.Post(rctx, broker.CampaignTopic(item.OwnerID), broker.KindSong, item.ID.String(), broker.OpUpdate)
	}
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func DeleteSong(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	songID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, songID, db.OBJECT_TYPE_SONG, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Song{ID: songID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&item).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteSong", "delete", db.OBJECT_TYPE_SONG, item.ID, item.OwnerID, ac.UserClaimID, item.Title)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteSong: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && item.OwnerID != home {
		broker.Post(rctx, broker.CampaignTopic(item.OwnerID), broker.KindSong, item.OwnerID.String(), broker.OpDelete)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func GetChatEntries(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetChatEntries: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetChatEntries: %v", err))
		return respond.ErrorInternal(ctx)
	}
	entries := make([]db.ChatEntry, 0)
	q := db.Instance().NewSelect().Model(&entries).Where("chat_entry.sa_owner_id = ?", campaign.ID)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CHAT_ENTRY, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CHAT_ENTRY, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("chat_entry.sa_created_at").Scan(ctx.Request().Context()); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetChatEntries: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	visible, err := GetVisible(ctx.Request().Context(), db.OBJECT_TYPE_CHAT_ENTRY, campaign.ID, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetChatEntries: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range entries {
		entries[i].IsHidden = !visible[entries[i].ID]
	}
	return respond.JSON(ctx, http.StatusOK, entries, len(entries))
}

func PostChatEntry(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var body BodyChatEntry
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	entry := db.ChatEntry{AuthorID: actorID, Kind: "message", Dice: json.RawMessage(`[]`), OwnerID: w.OwnerID, CreatedBy: w.Access.UserClaimID}
	if body.AuthorName != nil {
		entry.AuthorName = *body.AuthorName
	}
	if body.Kind != nil {
		if *body.Kind != "message" && *body.Kind != "roll" {
			return respond.Error(ctx, http.StatusBadRequest, "kind must be message or roll")
		}
		entry.Kind = *body.Kind
	}
	if body.Body != nil {
		entry.Body = *body.Body
	}
	if body.Query != nil {
		entry.Query = *body.Query
	}
	if body.IsHidden != nil {
		entry.IsHidden = *body.IsHidden
	}
	if body.CardKind != nil {
		entry.CardKind = *body.CardKind
	}
	if body.RollKind != nil {
		entry.RollKind = *body.RollKind
	}
	if body.Formula != nil {
		entry.Formula = *body.Formula
	}
	if body.Dice != nil {
		entry.Dice = *body.Dice
	}
	if body.Roll != nil {
		entry.Roll = *body.Roll
	}
	if body.Total != nil {
		entry.Total = *body.Total
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&entry).ExcludeColumn("id", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostChatEntry", "create", db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, entry.OwnerID, w.Access.UserClaimID, entry.Kind); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			want[*ownerClaim] = sdb.ACCESS_ALL
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil && !entry.IsHidden {
			want[*memberClaim] = sdb.ACCESS_READ
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, want, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindChat, entry.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, entry, 1)
}

func PutChatEntry(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	entryID, err := uuid.Parse(ctx.Param("entry_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid entry_id, expected UUID")
	}
	var body BodyChatEntry
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	entry := db.ChatEntry{ID: entryID}
	if err := db.Instance().NewSelect().Model(&entry).WherePK().Where("sa_owner_id = ?", campaign.ID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, entryID, db.OBJECT_TYPE_CHAT_ENTRY, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if err == nil || errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	columns := []string{"sa_updated_at"}
	if body.Body != nil {
		entry.Body = *body.Body
		columns = append(columns, "body")
	}
	if body.Query != nil {
		entry.Query = *body.Query
		columns = append(columns, "query")
	}
	if body.CardKind != nil {
		entry.CardKind = *body.CardKind
		columns = append(columns, "card_kind")
	}
	var w *Writer
	var held membership
	if body.IsHidden != nil {
		if w, err = postWriter(rctx, actorID, &entry.OwnerID); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
			return respond.ErrorInternal(ctx)
		}
		memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
			return respond.ErrorInternal(ctx)
		}
		held = memberships[campaign.ID]
	}
	visible, err := GetVisible(rctx, db.OBJECT_TYPE_CHAT_ENTRY, campaign.ID, []uuid.UUID{entry.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	wasHidden := !visible[entry.ID]
	entry.IsHidden = wasHidden
	if w != nil && held.memberClaim != nil {
		entry.IsHidden = *body.IsHidden
	}
	entry.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&entry).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PutChatEntry", "update", db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, entry.OwnerID, ac.UserClaimID, entry.Kind); err != nil {
			return err
		}
		if w == nil || held.memberClaim == nil {
			return nil
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if !*body.IsHidden {
			want[*held.memberClaim] = sdb.ACCESS_READ
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, want, []uuid.UUID{*held.memberClaim})
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	eventID := entry.ID.String()
	if !wasHidden && entry.IsHidden {
		eventID = campaign.ID.String()
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindChat, eventID, broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, entry, 1)
}

func DeleteChatEntry(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaign := &db.Campaign{}
	if campaign.ID, ok = getUUID(ctx.Param("id")); !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	if _, err := sdb.Instance().MutationAccess(ctx.Request().Context(), actorID, campaign.ID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaign(ctx.Request().Context(), campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	entryID, err := uuid.Parse(ctx.Param("entry_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid entry_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	entry := db.ChatEntry{ID: entryID}
	if err := db.Instance().NewSelect().Model(&entry).WherePK().Where("sa_owner_id = ?", campaign.ID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, entryID, db.OBJECT_TYPE_CHAT_ENTRY, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if err == nil || errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&entry).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteChatEntry", "delete", db.OBJECT_TYPE_CHAT_ENTRY, entry.ID, entry.OwnerID, ac.UserClaimID, entry.Kind)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteChatEntry: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.CampaignTopic(campaign.ID), broker.KindChat, campaign.ID.String(), broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

func getUUID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	return id, err == nil
}

func getToolAccess(verb string) sdb.ClaimAccess {
	switch verb {
	case "owner":
		return sdb.ACCESS_OWNER
	case "write":
		return sdb.ACCESS_WRITE
	}
	return sdb.ACCESS_READ
}

func getWithAccess(ctx *echo.Context) (bool, error) {
	tokens, err := query.ParseWith(ctx.QueryParams()["with"])
	if err != nil {
		return false, err
	}
	access := false
	for _, tok := range tokens {
		if tok.Name != "access" {
			return false, fmt.Errorf("unsupported with object: %s", tok.Name)
		}
		if len(tok.Filters) > 0 {
			return false, fmt.Errorf("filters not supported on with=%s", tok.Name)
		}
		access = true
	}
	return access, nil
}

func getItems(raw json.RawMessage) ([]map[string]any, bool) {
	items := make([]map[string]any, 0)
	if len(raw) > 0 && json.Unmarshal(raw, &items) != nil {
		return nil, false
	}
	seen := map[string]bool{}
	for _, item := range items {
		id, _ := item["id"].(string)
		if id == "" || seen[id] {
			return nil, false
		}
		seen[id] = true
	}
	return items, true
}

func getStoredCoin(raw json.RawMessage) map[string]int {
	coin := map[string]int{}
	for _, kind := range coinKinds {
		coin[kind] = 0
	}
	stored := map[string]int{}
	_ = json.Unmarshal(raw, &stored)
	for kind, amount := range stored {
		coin[kind] = amount
	}
	return coin
}

func getQuantity(item map[string]any) int {
	if quantity, ok := item["quantity"].(float64); ok {
		return int(quantity)
	}
	return 1
}

func putMove(from, to *[]map[string]any, itemID string, quantity *int) error {
	index := getItemIndex(*from, itemID)
	if index < 0 {
		return sql.ErrNoRows
	}
	item := (*from)[index]
	held := getQuantity(item)
	moved := held
	if quantity != nil {
		moved = *quantity
	}
	if moved > held {
		return errStashMove
	}
	if moved == held {
		*from = slices.Delete(*from, index, index+1)
	} else {
		item["quantity"] = held - moved
	}
	if into := getItemIndex(*to, itemID); into >= 0 {
		(*to)[into]["quantity"] = getQuantity((*to)[into]) + moved
		return nil
	}
	copied := map[string]any{}
	for key, value := range item {
		copied[key] = value
	}
	delete(copied, "inside")
	copied["equipped"] = false
	if bond, ok := copied["attunement"].(map[string]any); ok {
		copied["attunement"] = map[string]any{"required": bond["required"], "attuned": false}
	}
	copied["quantity"] = moved
	*to = append(*to, copied)
	return nil
}

func putCoinMove(from, to map[string]int, coin map[string]int) error {
	for kind, amount := range coin {
		if from[kind] < amount {
			return errStashMove
		}
	}
	for kind, amount := range coin {
		from[kind] -= amount
		to[kind] += amount
	}
	return nil
}

func putStash(ctx context.Context, tx bun.Tx, stash *db.Stash, columns ...string) error {
	base := stash.Revision
	stash.Revision = base + 1
	res, err := tx.NewUpdate().Model(stash).Column(append(columns, "revision")...).WherePK().Where("revision = ?", base).Exec(ctx)
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return errStaleStash
	}
	return nil
}

func GetStash(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	stash := db.Stash{}
	err = db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Error(fmt.Sprintf("GetStash: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("GetStash: %v", err))
			return respond.ErrorInternal(ctx)
		}
		coin, _ := json.Marshal(getStoredCoin(nil))
		empty := db.Stash{Items: json.RawMessage(`[]`), Coin: coin, OwnerID: campaignID}
		return respond.JSON(ctx, http.StatusOK, empty, 1)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetStash: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if withAccess {
		if err := db.Instance().NewSelect().Model(&stash).WherePK().Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_STASH, sdb.ACCESS_READ)).Scan(rctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("GetStash: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}

func PutStash(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyStash
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	var items []map[string]any
	if body.Items != nil {
		var valid bool
		if items, valid = getItems(*body.Items); !valid {
			return respond.Error(ctx, http.StatusBadRequest, "items must be a list of items, each with its own id")
		}
	}
	coin, valid := getCoin(body.Coin)
	if !valid {
		return respond.Error(ctx, http.StatusBadRequest, "coin takes pp, gp, ep, sp and cp of zero or more")
	}
	rctx := ctx.Request().Context()
	stash := db.Stash{}
	err := db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Error(fmt.Sprintf("PutStash: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return postStash(ctx, "PutStash", actorID, campaignID, *body.Revision, items, coin)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutStash: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != stash.Revision {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	columns := []string{"sa_updated_at"}
	if items != nil {
		if stash.Items, err = json.Marshal(items); err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutStash: %v", err))
			return respond.ErrorInternal(ctx)
		}
		columns = append(columns, "items")
	}
	if len(coin) > 0 {
		held := getStoredCoin(stash.Coin)
		for kind, amount := range coin {
			held[kind] = amount
		}
		if stash.Coin, err = json.Marshal(held); err != nil {
			ctx.Logger().Error(fmt.Sprintf("PutStash: %v", err))
			return respond.ErrorInternal(ctx)
		}
		columns = append(columns, "coin")
	}
	stash.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putStash(tctx, tx, &stash, columns...); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PutStash", "update", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, ac.UserClaimID, "Changed the stash")
	}); err != nil {
		if errors.Is(err, errStaleStash) {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PutStash: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaignID), broker.KindStash, stash.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}

func postStash(ctx *echo.Context, name string, actorID, campaignID uuid.UUID, revision int, items []map[string]any, coin map[string]int) error {
	rctx := ctx.Request().Context()
	if ac, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE); err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if revision != 0 {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	held := getStoredCoin(nil)
	for kind, amount := range coin {
		held[kind] = amount
	}
	if items == nil {
		items = make([]map[string]any, 0)
	}
	stash := db.Stash{
		ID:        uuid.New(),
		Revision:  1,
		OwnerID:   w.OwnerID,
		CreatedBy: w.Access.UserClaimID,
	}
	if stash.Items, err = json.Marshal(items); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if stash.Coin, err = json.Marshal(held); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&stash).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, name, "create", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, w.Access.UserClaimID, "Opened the stash"); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_STASH, stash.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			want[*ownerClaim] = sdb.ACCESS_ALL
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
			want[*memberClaim] = sdb.ACCESS_READ | sdb.ACCESS_WRITE
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_STASH, stash.ID, want, nil)
	}); err != nil {
		var pgErr pgdriver.Error
		if errors.As(err, &pgErr) && pgErr.Field('C') == "23505" && pgErr.Field('n') == "idx_stash_owner" {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindStash, stash.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, stash, 1)
}

func PostStashTake(ctx *echo.Context) error {
	return postStashMove(ctx, "PostStashTake", true)
}

func PostStashGive(ctx *echo.Context) error {
	return postStashMove(ctx, "PostStashGive", false)
}

func postStashMove(ctx *echo.Context, name string, take bool) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyStashMove
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	if body.CharacterID == nil {
		return respond.Error(ctx, http.StatusBadRequest, "character_id required")
	}
	if body.CharacterRevision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "character_revision required")
	}
	if body.ItemID == nil && len(body.Coin) == 0 {
		return respond.Error(ctx, http.StatusBadRequest, "item_id or coin required")
	}
	if body.Quantity != nil && *body.Quantity < 1 {
		return respond.Error(ctx, http.StatusBadRequest, "quantity must be at least 1")
	}
	coin, valid := getCoin(body.Coin)
	if !valid {
		return respond.Error(ctx, http.StatusBadRequest, "coin takes pp, gp, ep, sp and cp of zero or more")
	}
	rctx := ctx.Request().Context()
	stash := db.Stash{}
	if err := db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	characterAccess, err := sdb.Instance().MutationAccess(rctx, actorID, *body.CharacterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || characterAccess == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	character := db.Character{ID: *body.CharacterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Where("sa_owner_id = ?", campaignID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != stash.Revision {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	if *body.CharacterRevision != character.Revision {
		return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
	}
	stashItems, _ := getItems(stash.Items)
	if stashItems == nil {
		stashItems = make([]map[string]any, 0)
	}
	inventory := make([]map[string]any, 0)
	if err := getSheetPart(&character, "inventory", &inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	stashCoin := getStoredCoin(stash.Coin)
	currency := map[string]int{}
	if err := getSheetPart(&character, "currency", &currency); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	from, to := &stashItems, &inventory
	coinFrom, coinTo := stashCoin, currency
	if !take {
		from, to = &inventory, &stashItems
		coinFrom, coinTo = currency, stashCoin
	}
	if body.ItemID != nil {
		if err := putMove(from, to, *body.ItemID, body.Quantity); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			return respond.Error(ctx, http.StatusBadRequest, "quantity is more than is held")
		}
	}
	if err := putCoinMove(coinFrom, coinTo, coin); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "coin is more than is held")
	}
	if stash.Items, err = json.Marshal(stashItems); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if stash.Coin, err = json.Marshal(stashCoin); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheetPart(&character, "inventory", inventory); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	if err := putSheetPart(&character, "currency", currency); err != nil {
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	stash.UpdatedAt = time.Now()
	character.UpdatedAt = stash.UpdatedAt
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putStash(tctx, tx, &stash, "items", "coin", "sa_updated_at"); err != nil {
			return err
		}
		if err := putCharacter(tctx, tx, &character, "sheet", "sa_updated_at"); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, name, "update", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, ac.UserClaimID, "Moved from the stash"); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, name, "update", db.OBJECT_TYPE_CHARACTER, character.ID, character.OwnerID, characterAccess.UserClaimID, "Moved with the stash")
	}); err != nil {
		if errors.Is(err, errStaleStash) {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		if errors.Is(err, errStaleSheet) {
			return respond.Error(ctx, http.StatusConflict, "The sheet changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("%s: %v", name, err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaignID), broker.KindStash, stash.ID.String(), broker.OpUpdate)
	postCharacterEvents(rctx, &character, broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}

func PostStashItem(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyStashItem
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	var item map[string]any
	if body.Item == nil || json.Unmarshal(*body.Item, &item) != nil || item == nil {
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
	stash := db.Stash{}
	err := db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Error(fmt.Sprintf("PostStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return postStash(ctx, "PostStashItem", actorID, campaignID, *body.Revision, []map[string]any{item}, nil)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != stash.Revision {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	items, _ := getItems(stash.Items)
	if items == nil {
		items = make([]map[string]any, 0)
	}
	if getItemIndex(items, itemID) >= 0 {
		return respond.Error(ctx, http.StatusBadRequest, "item id is already in the stash")
	}
	if stash.Items, err = json.Marshal(append(items, item)); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	stash.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putStash(tctx, tx, &stash, "items", "sa_updated_at"); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PostStashItem", "update", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, ac.UserClaimID, "Put an item in the stash")
	}); err != nil {
		if errors.Is(err, errStaleStash) {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PostStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaignID), broker.KindStash, stash.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}

func DeleteStashItem(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	itemID := ctx.Param("item_id")
	var body BodyStashItem
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	rctx := ctx.Request().Context()
	stash := db.Stash{}
	if err := db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != stash.Revision {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	items, _ := getItems(stash.Items)
	index := getItemIndex(items, itemID)
	if index < 0 {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	if stash.Items, err = json.Marshal(slices.Delete(items, index, index+1)); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	stash.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putStash(tctx, tx, &stash, "items", "sa_updated_at"); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteStashItem", "update", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, ac.UserClaimID, "Took an item out of the stash")
	}); err != nil {
		if errors.Is(err, errStaleStash) {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteStashItem: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaignID), broker.KindStash, stash.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}

func PutStashCoin(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, ok := getUUID(ctx.Param("id"))
	if !ok {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyStashCoin
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Revision == nil {
		return respond.Error(ctx, http.StatusBadRequest, "revision required")
	}
	coin, valid := getCoin(body.Coin)
	if !valid || len(coin) == 0 {
		return respond.Error(ctx, http.StatusBadRequest, "coin takes pp, gp, ep, sp and cp of zero or more")
	}
	rctx := ctx.Request().Context()
	stash := db.Stash{}
	err := db.Instance().NewSelect().Model(&stash).Where("sa_owner_id = ?", campaignID).Scan(rctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Error(fmt.Sprintf("PutStashCoin: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return postStash(ctx, "PutStashCoin", actorID, campaignID, *body.Revision, nil, coin)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, stash.ID, db.OBJECT_TYPE_STASH, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutStashCoin: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if *body.Revision != stash.Revision {
		return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
	}
	held := getStoredCoin(stash.Coin)
	for kind, amount := range coin {
		held[kind] = amount
	}
	if stash.Coin, err = json.Marshal(held); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutStashCoin: %v", err))
		return respond.ErrorInternal(ctx)
	}
	stash.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if err := putStash(tctx, tx, &stash, "coin", "sa_updated_at"); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PutStashCoin", "update", db.OBJECT_TYPE_STASH, stash.ID, stash.OwnerID, ac.UserClaimID, "Set the stash's coin")
	}); err != nil {
		if errors.Is(err, errStaleStash) {
			return respond.Error(ctx, http.StatusConflict, "The stash changed since you opened it")
		}
		ctx.Logger().Error(fmt.Sprintf("PutStashCoin: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaignID), broker.KindStash, stash.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, stash, 1)
}
