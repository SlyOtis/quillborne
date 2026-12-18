package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/respond"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

type BodySpell struct {
	OwnerID         *uuid.UUID `json:"owner_id"`
	IsPublic        *bool      `json:"is_public"`
	Name            *string    `json:"name"`
	Level           *int       `json:"level"`
	CastingTime     *string    `json:"casting_time"`
	RangeArea       *string    `json:"range_area"`
	Components      *[]string  `json:"components"`
	Material        *string    `json:"material"`
	Duration        *string    `json:"duration"`
	IsConcentration *bool      `json:"is_concentration"`
	IsRitual        *bool      `json:"is_ritual"`
	IsHomebrew      *bool      `json:"is_homebrew"`
	School          *string    `json:"school"`
	AttackSave      *string    `json:"attack_save"`
	DamageEffect    *string    `json:"damage_effect"`
	Description     *string    `json:"description"`
	HigherLevels    *string    `json:"higher_levels"`
	Tags            *[]string  `json:"tags"`
	Classes         *[]string  `json:"classes"`
	Source          *string    `json:"source"`
	SourcePage      *int       `json:"source_page"`
	SourceURL       *string    `json:"source_url"`
}

func putSpellBody(item *db.Spell, body BodySpell) []string {
	columns := make([]string, 0, 20)
	if body.Name != nil {
		item.Name = strings.TrimSpace(*body.Name)
		columns = append(columns, "name")
	}
	if body.Level != nil {
		item.Level = *body.Level
		columns = append(columns, "level")
	}
	if body.CastingTime != nil {
		item.CastingTime = *body.CastingTime
		columns = append(columns, "casting_time")
	}
	if body.RangeArea != nil {
		item.RangeArea = *body.RangeArea
		columns = append(columns, "range_area")
	}
	if body.Components != nil {
		item.Components = *body.Components
		columns = append(columns, "components")
	}
	if body.Material != nil {
		item.Material = *body.Material
		columns = append(columns, "material")
	}
	if body.Duration != nil {
		item.Duration = *body.Duration
		columns = append(columns, "duration")
	}
	if body.IsConcentration != nil {
		item.IsConcentration = *body.IsConcentration
		columns = append(columns, "is_concentration")
	}
	if body.IsRitual != nil {
		item.IsRitual = *body.IsRitual
		columns = append(columns, "is_ritual")
	}
	if body.IsHomebrew != nil {
		item.IsHomebrew = *body.IsHomebrew
		columns = append(columns, "is_homebrew")
	}
	if body.School != nil {
		item.School = *body.School
		columns = append(columns, "school")
	}
	if body.AttackSave != nil {
		item.AttackSave = *body.AttackSave
		columns = append(columns, "attack_save")
	}
	if body.DamageEffect != nil {
		item.DamageEffect = *body.DamageEffect
		columns = append(columns, "damage_effect")
	}
	if body.Description != nil {
		item.Description = *body.Description
		columns = append(columns, "description")
	}
	if body.HigherLevels != nil {
		item.HigherLevels = *body.HigherLevels
		columns = append(columns, "higher_levels")
	}
	if body.Tags != nil {
		item.Tags = *body.Tags
		columns = append(columns, "tags")
	}
	if body.Classes != nil {
		item.Classes = *body.Classes
		columns = append(columns, "classes")
	}
	if body.Source != nil {
		item.Source = *body.Source
		columns = append(columns, "source")
	}
	if body.SourcePage != nil {
		item.SourcePage = *body.SourcePage
		columns = append(columns, "source_page")
	}
	if body.SourceURL != nil {
		item.SourceURL = *body.SourceURL
		columns = append(columns, "source_url")
	}
	if item.Components == nil {
		item.Components = []string{}
	}
	if item.Tags == nil {
		item.Tags = []string{}
	}
	if item.Classes == nil {
		item.Classes = []string{}
	}
	return columns
}

func GetSpells(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	spells := make([]db.Spell, 0)
	q := db.Instance().NewSelect().Model(&spells)
	if raw := ctx.QueryParam("owner_id"); raw != "" {
		ownerID, err := uuid.Parse(raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid owner_id, expected UUID")
		}
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, ownerID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("GetSpells: %v", err))
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("spell.sa_owner_id = ?", ownerID)
	} else {
		home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
		if err != nil {
			ctx.Logger().Error(errNoOwner.Error())
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("spell.sa_owner_id = ?", home)
		if raw := ctx.QueryParam("user_id"); raw != "" {
			userID, err := uuid.Parse(raw)
			if err != nil {
				return respond.Error(ctx, http.StatusBadRequest, "Invalid user_id, expected UUID")
			}
			q = q.Where("user_id = ?", userID)
		}
	}
	if raw := ctx.QueryParam("homebrew"); raw != "" {
		homebrew, err := strconv.ParseBool(raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Homebrew must be true or false")
		}
		q = q.Where("spell.is_homebrew = ?", homebrew)
	}
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("spell.name ASC, spell.id ASC").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetSpells: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, spells, len(spells))
}

func GetSpell(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	spellID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, spellID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Spell{ID: spellID}
	q := db.Instance().NewSelect().Model(&item).WherePK()
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_READ))
	}
	if err := q.Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func PostSpell(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	var body BodySpell
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.OwnerID != nil && body.IsPublic != nil && *body.IsPublic {
		return respond.Error(ctx, http.StatusBadRequest, "A campaign's spell is never public")
	}
	rctx := ctx.Request().Context()
	var campaign *db.Campaign
	var ownerID *uuid.UUID
	if body.OwnerID != nil {
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.OwnerID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PostSpell: %v", err))
			return respond.ErrorInternal(ctx)
		}
		campaign = &db.Campaign{ID: *body.OwnerID}
		if err := getCampaign(rctx, campaign); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("PostSpell: %v", err))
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
		ctx.Logger().Error(fmt.Sprintf("PostSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Spell{
		UserID:    actorID,
		OwnerID:   w.OwnerID,
		CreatedBy: w.Access.UserClaimID,
	}
	putSpellBody(&item, body)
	if item.Name == "" {
		item.Name = "Unnamed spell"
	}
	if body.IsPublic != nil {
		item.IsPublic = *body.IsPublic
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&item).ExcludeColumn("id", "sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostSpell", "create", db.OBJECT_TYPE_SPELL, item.ID, item.OwnerID, w.Access.UserClaimID, item.Name); err != nil {
			return err
		}
		if err := putPublicBinding(tctx, tx, w, db.OBJECT_TYPE_SPELL, item.ID, item.IsPublic); err != nil {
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
			want[*ownerClaim] = sdb.ACCESS_ALL
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
			want[*memberClaim] = sdb.ACCESS_READ
		}
		return putBindings(tctx, tx, w, db.OBJECT_TYPE_SPELL, item.ID, want, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusCreated, item, 1)
}

func PutSpell(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	spellID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodySpell
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, spellID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Spell{ID: spellID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
	if err != nil {
		ctx.Logger().Error(errNoOwner.Error())
		return respond.ErrorInternal(ctx)
	}
	if body.IsPublic != nil && *body.IsPublic && item.OwnerID != home {
		return respond.Error(ctx, http.StatusBadRequest, "A campaign's spell is never public")
	}
	changed := putSpellBody(&item, body)
	if item.Name == "" {
		item.Name = "Unnamed spell"
	}
	columns := append([]string{"sa_updated_at"}, changed...)
	public := body.IsPublic != nil && *body.IsPublic != item.IsPublic
	if public {
		item.IsPublic = *body.IsPublic
		columns = append(columns, "is_public")
	}
	item.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&item).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if public {
			w, err := postWriter(tctx, actorID, nil)
			if err != nil {
				return err
			}
			if err := putPublicBinding(tctx, tx, w, db.OBJECT_TYPE_SPELL, item.ID, item.IsPublic); err != nil {
				return err
			}
		}
		return sdb.Write(tctx, tx, "PutSpell", "update", db.OBJECT_TYPE_SPELL, item.ID, item.OwnerID, ac.UserClaimID, item.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, item, 1)
}

func DeleteSpell(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	spellID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, spellID, db.OBJECT_TYPE_SPELL, sdb.ACCESS_OWNER)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	item := db.Spell{ID: spellID}
	if err := db.Instance().NewSelect().Model(&item).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&item).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteSpell", "delete", db.OBJECT_TYPE_SPELL, item.ID, item.OwnerID, ac.UserClaimID, item.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteSpell: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}
