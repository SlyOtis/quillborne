package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/respond"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

type BodyCampaign struct {
	Name        *string          `json:"name"`
	Description *string          `json:"description"`
	IsActive    *bool            `json:"is_active"`
	Settings    *json.RawMessage `json:"settings"`
}

type BodyPlayer struct {
	Email string `json:"email"`
}

const defaultCampaignSettings = `{"allow_character_editing":false,"share_character_sheets":true,"private_notes":true,"experience_mode":"individual"}`

const (
	ownerAccess  = sdb.ACCESS_ALL | sdb.ACCESS_MEMBER
	memberAccess = sdb.ACCESS_MEMBER | sdb.ACCESS_READ | sdb.ACCESS_WRITE
)

func getCampaignView(ctx context.Context, campaigns []db.Campaign) error {
	if len(campaigns) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(campaigns))
	for _, campaign := range campaigns {
		ids = append(ids, campaign.ID)
	}
	organizations, err := sdb.Instance().GetOrganizationsMany(ctx, ids, nil, nil)
	if err != nil {
		return err
	}
	memberships, err := getMemberships(ctx, ids)
	if err != nil {
		return err
	}
	type held struct {
		ID      uuid.UUID `bun:"id"`
		OwnerID uuid.UUID `bun:"sa_owner_id"`
	}
	rows := make([]held, 0)
	if err := db.Instance().NewSelect().Table("character").Column("id", "sa_owner_id").Where("sa_owner_id IN (?)", bun.In(ids)).Where("sa_deleted_at IS NULL").Scan(ctx, &rows); err != nil {
		return err
	}
	for i := range campaigns {
		for _, organization := range organizations {
			if organization.ID == campaigns[i].ID {
				campaigns[i].Name = organization.Name
				if organization.Description != nil {
					campaigns[i].Description = *organization.Description
				}
			}
		}
		campaigns[i].CharacterIDs = []uuid.UUID{}
		for _, row := range rows {
			if row.OwnerID == campaigns[i].ID {
				campaigns[i].CharacterIDs = append(campaigns[i].CharacterIDs, row.ID)
			}
		}
		if owners := memberships[campaigns[i].ID].owners; len(owners) > 0 {
			campaigns[i].DmID = owners[0]
		}
		campaigns[i].PlayerIDs = append([]uuid.UUID{}, memberships[campaigns[i].ID].members...)
	}
	return nil
}

func getCampaigns(ctx context.Context, ids []uuid.UUID) ([]db.Campaign, error) {
	campaigns := make([]db.Campaign, 0)
	if len(ids) == 0 {
		return campaigns, nil
	}
	if err := db.Instance().NewSelect().Model(&campaigns).Where("id IN (?)", bun.In(ids)).Scan(ctx); err != nil {
		return nil, err
	}
	return campaigns, getCampaignView(ctx, campaigns)
}

func getCampaign(ctx context.Context, campaign *db.Campaign) error {
	campaigns, err := getCampaigns(ctx, []uuid.UUID{campaign.ID})
	if err != nil {
		return err
	}
	if len(campaigns) == 0 {
		return sql.ErrNoRows
	}
	*campaign = campaigns[0]
	return nil
}

func GetCampaigns(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	campaigns := make([]db.Campaign, 0)
	q := db.Instance().NewSelect().Model(&campaigns)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("campaign.sa_updated_at DESC").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaigns: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := getCampaignView(rctx, campaigns); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaigns: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, campaigns, len(campaigns))
}

func GetCampaign(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	q := db.Instance().NewSelect().Model(&campaign).WherePK()
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ))
	}
	if err := q.Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaigns := []db.Campaign{campaign}
	if err := getCampaignView(rctx, campaigns); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, campaigns[0], 1)
}

func PostCampaign(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	var body BodyCampaign
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Name == nil || strings.TrimSpace(*body.Name) == "" {
		return respond.Error(ctx, http.StatusBadRequest, "name required")
	}
	rctx := ctx.Request().Context()
	w, err := postWriter(rctx, actorID, nil)
	if err != nil {
		if errors.Is(err, errNoOwner) {
			ctx.Logger().Error(err.Error())
			return respond.ErrorInternal(ctx)
		}
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	home, err := sdb.Instance().GetOrganization(rctx, w.OwnerID)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	kind := "campaign"
	campaign := db.Campaign{
		DmID:      actorID,
		Name:      strings.TrimSpace(*body.Name),
		IsActive:  true,
		Settings:  json.RawMessage(defaultCampaignSettings),
		CreatedBy: w.Access.UserClaimID,
	}
	if body.Description != nil {
		campaign.Description = *body.Description
	}
	if body.IsActive != nil {
		campaign.IsActive = *body.IsActive
	}
	if body.Settings != nil {
		campaign.Settings = *body.Settings
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		organization := sdb.Organization{Name: campaign.Name, Description: &campaign.Description, Kind: &kind, OwnerID: home.ID, RootID: home.RootID, Level: home.Level + 1}
		if err := sdb.Instance().NewInsert().Model(&organization).Access(w.Access).Conn(tx).Scan(tctx, &organization); err != nil {
			return err
		}
		campaign.ID = organization.ID
		campaign.OwnerID = organization.ID
		w.OwnerID = organization.ID
		w.Access.OwnerID = organization.ID
		if _, err := tx.NewInsert().Model(&campaign).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostCampaign", "create", db.OBJECT_TYPE_CAMPAIGN, campaign.ID, campaign.OwnerID, w.Access.UserClaimID, campaign.Name); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN, campaign.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		inherits := false
		owner, err := sdb.Instance().CreateClaim(tctx, tx, w.Access, sdb.CreateClaimParams{
			Name:     "Owner",
			Access:   ownerAccess,
			Inherits: &inherits,
			Type:     sdb.CLAIM_TYPE_VIRTUAL,
		})
		if err != nil {
			return err
		}
		ownerClaim := owner.ID
		if _, err := postGrant(tctx, tx, w, ownerClaim, actorID); err != nil {
			return err
		}
		memberClaim, err := postClaim(tctx, tx, w, "Player", "Plays at the table of "+campaign.Name, memberAccess)
		if err != nil {
			return err
		}
		if err := putBindings(tctx, tx, w, sdb.OBJECT_TYPE_ORGANIZATION, organization.ID, map[uuid.UUID]sdb.ClaimAccess{ownerClaim: ownerAccess, memberClaim: sdb.ACCESS_MEMBER | sdb.ACCESS_EXECUTE}, nil); err != nil {
			return err
		}
		if err := putBindings(tctx, tx, w, db.OBJECT_TYPE_CAMPAIGN, campaign.ID, map[uuid.UUID]sdb.ClaimAccess{ownerClaim: sdb.ACCESS_ALL, memberClaim: sdb.ACCESS_READ}, nil); err != nil {
			return err
		}
		folder, err := postFolder(tctx, tx, w, "PostCampaign", campaign.Name, "campaign-"+campaign.ID.String())
		if err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_ASSET, folder.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		if err := putBindings(tctx, tx, w, db.OBJECT_TYPE_ASSET, folder.ID, map[uuid.UUID]sdb.ClaimAccess{ownerClaim: sdb.ACCESS_ALL, memberClaim: sdb.ACCESS_READ}, nil); err != nil {
			return err
		}
		return nil
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign.PlayerIDs = []uuid.UUID{}
	campaign.CharacterIDs = []uuid.UUID{}
	return respond.JSON(ctx, http.StatusCreated, campaign, 1)
}

func PutCampaign(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyCampaign
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	columns := []string{"sa_updated_at"}
	if body.Name != nil {
		if strings.TrimSpace(*body.Name) == "" {
			return respond.Error(ctx, http.StatusBadRequest, "name cannot be empty")
		}
		campaign.Name = strings.TrimSpace(*body.Name)
	}
	if body.Description != nil {
		campaign.Description = *body.Description
	}
	if body.IsActive != nil {
		campaign.IsActive = *body.IsActive
		columns = append(columns, "is_active")
	}
	if body.Settings != nil {
		campaign.Settings = *body.Settings
		columns = append(columns, "settings")
	}
	campaign.UpdatedAt = time.Now()
	var organizationAccess *sdb.AccessClaim
	if body.Name != nil || body.Description != nil {
		organizationAccess, err = sdb.Instance().MutationAccess(rctx, actorID, campaign.ID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_OWNER)
		if err != nil || organizationAccess == nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if err == nil || errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PutCampaign: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&campaign).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		if body.Name != nil || body.Description != nil {
			organization := sdb.Organization{ID: campaign.ID, Name: campaign.Name, Description: &campaign.Description}
			if _, err := sdb.Instance().NewUpdate().Model(&organization).Access(organizationAccess).ID(organization.ID).Column("name", "description").Conn(tx).Returning("*").Exec(tctx); err != nil {
				return err
			}
		}
		return sdb.Write(tctx, tx, "PutCampaign", "update", db.OBJECT_TYPE_CAMPAIGN, campaign.ID, campaign.OwnerID, ac.UserClaimID, campaign.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaigns := []db.Campaign{campaign}
	if err := getCampaignView(rctx, campaigns); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, campaigns[0], 1)
}

func DeleteCampaign(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_OWNER)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	organizationAccess, err := sdb.Instance().MutationAccess(rctx, actorID, campaign.ID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_OWNER)
	if err != nil || organizationAccess == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		held := make([]db.Character, 0)
		if err := tx.NewSelect().Model(&held).Where("sa_owner_id = ?", campaignID).Scan(tctx); err != nil {
			return err
		}
		for _, character := range held {
			if err := deleteCampaignCharacterTx(tctx, tx, w, &campaign, character.ID); err != nil {
				return err
			}
		}
		for _, table := range []string{"campaign_map", "encounter", "chat_entry", "song", "monster", "stash"} {
			if _, err := tx.NewUpdate().Table(table).Set("sa_deleted_at = NOW()").Where("sa_owner_id = ?", campaignID).Where("sa_deleted_at IS NULL").Exec(tctx); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Table("resource").Set("sa_deleted_at = NOW()").Where("sa_owner_id = ?", campaignID).Where("sa_deleted_at IS NULL").Exec(tctx); err != nil {
			return err
		}
		if _, err := tx.NewRaw("WITH RECURSIVE down AS (SELECT id FROM asset WHERE slug = ? AND sa_deleted_at IS NULL UNION SELECT a.id FROM asset a JOIN down ON a.sa_parent_id = down.id AND a.id <> down.id) UPDATE asset SET sa_deleted_at = NOW() WHERE id IN (SELECT id FROM down) AND sa_deleted_at IS NULL", "campaign-"+campaignID.String()).Exec(tctx); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model(&campaign).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		organization := sdb.Organization{ID: campaign.ID}
		if err := sdb.Instance().NewDelete().Model(&organization).Access(organizationAccess).Conn(tx).Scan(tctx, &organization); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteCampaign", "delete", db.OBJECT_TYPE_CAMPAIGN, campaign.ID, campaign.OwnerID, ac.UserClaimID, campaign.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaign: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func PostCampaignPlayer(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyPlayer
	if err := ctx.Bind(&body); err != nil || strings.TrimSpace(body.Email) == "" {
		return respond.Error(ctx, http.StatusBadRequest, "email required")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var found db.Profile
	q := db.Instance().NewSelect().Model(&found).Where("lower(email) = ?", strings.TrimSpace(strings.ToLower(body.Email))).Limit(1)
	q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_PROFILE, sdb.ACCESS_READ, nil, nil, 0)
	if err := q.Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Nobody signs in with that address.")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if found.UserID == campaign.DmID {
		return respond.Error(ctx, http.StatusBadRequest, "That is the dungeon master.")
	}
	memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	memberClaim := memberships[campaign.ID].memberClaim
	for _, player := range memberships[campaign.ID].members {
		if player == found.UserID {
			return respond.Error(ctx, http.StatusConflict, "They are already at the table.")
		}
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if memberClaim == nil {
		return respond.Error(ctx, http.StatusForbidden, "Forbidden")
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := postGrant(tctx, tx, w, *memberClaim, found.UserID); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model(&campaign).Set("sa_updated_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PostCampaignPlayer", "update", db.OBJECT_TYPE_CAMPAIGN, campaign.ID, campaign.OwnerID, w.Access.UserClaimID, "Seated "+found.Email)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusCreated, found, 1)
}

func DeleteCampaignPlayer(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	playerID, err := uuid.Parse(ctx.Param("user_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid user_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	memberships, err := getMemberships(rctx, []uuid.UUID{campaign.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	memberClaim := memberships[campaign.ID].memberClaim
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if memberClaim == nil {
		return respond.Error(ctx, http.StatusForbidden, "Forbidden")
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		held := make([]db.Character, 0)
		if err := tx.NewSelect().Model(&held).Where("sa_owner_id = ?", campaignID).Where("user_id = ?", playerID).Scan(tctx); err != nil {
			return err
		}
		for _, character := range held {
			if err := deleteCampaignCharacterTx(tctx, tx, w, &campaign, character.ID); err != nil {
				return err
			}
		}
		if err := deleteGrant(tctx, tx, w, *memberClaim, playerID); err != nil {
			return err
		}
		for _, guard := range memberships[campaign.ID].guards {
			if !slices.Contains(guard.UserIDs, playerID) {
				continue
			}
			if err := deleteGrant(tctx, tx, w, guard.ID, playerID); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Model(&campaign).Set("sa_updated_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteCampaignPlayer", "update", db.OBJECT_TYPE_CAMPAIGN, campaign.ID, campaign.OwnerID, w.Access.UserClaimID, "Unseated a player")
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignPlayer: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func GetCampaignCharacters(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetCampaignCharacters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	characters := make([]db.Character, 0)
	q := db.Instance().NewSelect().Model(&characters).Where("character.sa_owner_id = ?", campaignID)
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetCampaignCharacters: %v", err))
		return respond.ErrorInternal(ctx)
	}
	for i := range characters {
		putCharacterMetadata(&characters[i])
	}
	return respond.JSON(ctx, http.StatusOK, characters, len(characters))
}

func PostCampaignCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	characterID, err := uuid.Parse(ctx.Param("character_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid character_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, characterID, db.OBJECT_TYPE_CHARACTER, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var previous *db.Campaign
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		character := db.Character{ID: characterID}
		if err := tx.NewSelect().Model(&character).WherePK().Scan(tctx); err != nil {
			return err
		}
		home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
		if err != nil {
			return errNoOwner
		}
		if character.OwnerID != home && character.OwnerID != campaignID {
			left := db.Campaign{ID: character.OwnerID}
			if err := getCampaign(tctx, &left); err == nil {
				if err := deleteCampaignCharacterTx(tctx, tx, w, &left, characterID); err != nil {
					return err
				}
				previous = &left
			}
		}
		if _, err := tx.NewUpdate().Model(&character).Set("sa_owner_id = ?", campaign.ID).Set("sa_updated_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		memberships, err := getMemberships(tctx, []uuid.UUID{campaign.ID})
		if err != nil {
			return err
		}
		want := map[uuid.UUID]sdb.ClaimAccess{}
		managed := make([]uuid.UUID, 0, 2)
		if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
			want[*ownerClaim] = sdb.ACCESS_READ | sdb.ACCESS_WRITE
			managed = append(managed, *ownerClaim)
		}
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
			want[*memberClaim] = sdb.ACCESS_READ
			managed = append(managed, *memberClaim)
		}
		if err := putBindings(tctx, tx, w, db.OBJECT_TYPE_CHARACTER, characterID, want, managed); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PostCampaignCharacter", "update", db.OBJECT_TYPE_CHARACTER, characterID, character.OwnerID, w.Access.UserClaimID, "Joined "+campaign.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if previous != nil {
		broker.Post(rctx, broker.CampaignTopic(previous.ID), broker.KindCharacter, previous.ID.String(), broker.OpUpdate)
	}
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindCharacter, characterID.String(), broker.OpUpdate)
	broker.Post(rctx, broker.CharacterTopic(characterID), broker.KindCharacter, characterID.String(), broker.OpUpdate)
	return respond.NoContent(ctx, http.StatusOK)
}

func DeleteCampaignCharacter(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	campaignID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	characterID, err := uuid.Parse(ctx.Param("character_id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid character_id, expected UUID")
	}
	rctx := ctx.Request().Context()
	_, campaignErr := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_WRITE)
	character := db.Character{ID: characterID}
	if err := db.Instance().NewSelect().Model(&character).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if campaignErr != nil && character.UserID != actorID {
		if errors.Is(campaignErr, sdb.ErrNotFound) || errors.Is(campaignErr, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignCharacter: %v", campaignErr))
		return respond.ErrorInternal(ctx)
	}
	campaign := db.Campaign{ID: campaignID}
	if err := getCampaign(rctx, &campaign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	w, err := postWriter(rctx, actorID, &campaign.ID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		return deleteCampaignCharacterTx(tctx, tx, w, &campaign, characterID)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteCampaignCharacter: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.CampaignTopic(campaign.ID), broker.KindCharacter, campaign.ID.String(), broker.OpUpdate)
	broker.Post(rctx, broker.CharacterTopic(characterID), broker.KindCharacter, characterID.String(), broker.OpUpdate)
	return respond.NoContent(ctx, http.StatusOK)
}

func deleteCampaignCharacterTx(ctx context.Context, tx bun.Tx, w *Writer, campaign *db.Campaign, characterID uuid.UUID) error {
	memberships, err := getMemberships(ctx, []uuid.UUID{campaign.ID})
	if err != nil {
		return err
	}
	managed := make([]uuid.UUID, 0, 2)
	for _, claimID := range []*uuid.UUID{memberships[campaign.ID].ownerClaim, memberships[campaign.ID].memberClaim} {
		if claimID != nil {
			managed = append(managed, *claimID)
		}
	}
	if err := putBindings(ctx, tx, w, db.OBJECT_TYPE_CHARACTER, characterID, map[uuid.UUID]sdb.ClaimAccess{}, managed); err != nil {
		return err
	}
	home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
	if err != nil {
		return errNoOwner
	}
	_, err = tx.NewUpdate().Table("character").Set("sa_owner_id = ?", home).Set("sa_updated_at = NOW()").Where("id = ?", characterID).Where("sa_owner_id = ?", campaign.ID).Exec(ctx)
	return err
}
