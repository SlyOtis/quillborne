package handler

import (
	"context"
	"crypto/md5"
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

var resourceKinds = map[string]bool{
	"entries": true, "items": true, "locations": true, "maps": true, "sessions": true,
}

// lockedHeads names the kinds a table member may know of without reading, and the fields of the head they see.
var lockedHeads = map[string][]string{
	"items": {"category", "rarity"},
}

var resourceColumns = map[string]bool{
	"id": true, "kind": true, "name": true, "description": true, "user_id": true, "owner_id": true, "created_at": true, "updated_at": true,
	"share_users": true, "share_campaigns": true, "readers": true,
}

type BodyUpdate struct {
	Body string `json:"body"`
}

func getResourceRecord(resource db.Resource) map[string]any {
	record := map[string]any{}
	_ = json.Unmarshal(resource.Fields, &record)
	record["id"] = resource.ID
	record["kind"] = resource.Kind
	record["user_id"] = resource.UserID
	record["owner_id"] = resource.OwnerID
	record["name"] = resource.Name
	record["description"] = resource.Description
	record["share_users"] = resource.ShareUsers
	record["share_campaigns"] = resource.ShareCampaigns
	record["created_at"] = resource.CreatedAt
	record["updated_at"] = resource.UpdatedAt
	if resource.Access != nil {
		record["access"] = resource.Access
	}
	if resource.ParentID != resource.RootID {
		record["parent_id"] = resource.ParentID
	} else {
		record["parent_id"] = ""
	}
	for _, key := range []string{"share_users", "share_campaigns"} {
		if record[key] == nil {
			record[key] = []uuid.UUID{}
		}
	}
	return record
}

func getShareList(value any) ([]uuid.UUID, bool) {
	raw, ok := value.([]any)
	if !ok {
		return nil, false
	}
	ids := make([]uuid.UUID, 0, len(raw))
	for _, item := range raw {
		text, ok := item.(string)
		if !ok {
			return nil, false
		}
		id, err := uuid.Parse(text)
		if err != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

func putResourceRecord(resource *db.Resource, body map[string]any) (bool, error) {
	fields := map[string]any{}
	_ = json.Unmarshal(resource.Fields, &fields)
	shared := false
	for key, value := range body {
		switch key {
		case "share_users", "share_campaigns":
			if value == nil {
				value = []any{}
			}
			ids, ok := getShareList(value)
			if !ok {
				return false, errors.New(key + " must be a list of ids")
			}
			switch key {
			case "share_users":
				resource.ShareUsers = ids
			case "share_campaigns":
				resource.ShareCampaigns = ids
			}
			shared = true
			continue
		case "name":
			if text, ok := value.(string); ok {
				resource.Name = text
			}
		case "description":
			if text, ok := value.(string); ok {
				resource.Description = text
			}
		}
		if resourceColumns[key] || key == "parent_id" {
			continue
		}
		fields[key] = value
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return false, err
	}
	resource.Fields = encoded
	return shared, nil
}

func GetResources(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	kind := ctx.QueryParam("kind")
	if !resourceKinds[kind] {
		return respond.Error(ctx, http.StatusBadRequest, "kind must be one of the resource kinds")
	}
	switch ctx.QueryParam("reach") {
	case "":
	case "all":
		return getReachedResources(ctx, actorID, kind, withAccess)
	default:
		return respond.Error(ctx, http.StatusBadRequest, "reach must be all")
	}
	rctx := ctx.Request().Context()
	resources := make([]db.Resource, 0)
	q := db.Instance().NewSelect().Model(&resources).Where("kind = ?", kind).Where("resource.sa_parent_id <> resource.id")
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
			ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("resource.sa_owner_id = ?", ownerID)
	} else {
		userID := actorID
		if raw := ctx.QueryParam("user_id"); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return respond.Error(ctx, http.StatusBadRequest, "Invalid user_id, expected UUID")
			}
			userID = parsed
		}
		home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
		if err != nil {
			ctx.Logger().Error(errNoOwner.Error())
			return respond.ErrorInternal(ctx)
		}
		q = q.Where("resource.sa_owner_id = ?", home).Where("user_id = ?", userID)
	}
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("resource.name").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ids := make([]uuid.UUID, 0, len(resources))
	for _, resource := range resources {
		ids = append(ids, resource.ID)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_RESOURCE, ids)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	records := make([]map[string]any, 0, len(resources))
	for _, resource := range resources {
		resource.Share = shares[resource.ID].Share
		records = append(records, getResourceRecord(resource))
	}
	return respond.JSON(ctx, http.StatusOK, records, len(records))
}

func getReachedResources(ctx *echo.Context, actorID uuid.UUID, kind string, withAccess bool) error {
	rctx := ctx.Request().Context()
	resources := make([]db.Resource, 0)
	q := db.Instance().NewSelect().Model(&resources).Where("kind = ?", kind).Where("resource.sa_parent_id <> resource.id")
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ))
	} else {
		q = sdb.ObjectWhere(q, actorID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ, nil, nil, 0)
	}
	if err := q.OrderExpr("resource.name").Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	read := make([]uuid.UUID, 0, len(resources))
	for _, resource := range resources {
		read = append(read, resource.ID)
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_RESOURCE, read)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
		return respond.ErrorInternal(ctx)
	}
	records := make([]map[string]any, 0, len(resources))
	for _, resource := range resources {
		resource.Share = shares[resource.ID].Share
		records = append(records, getResourceRecord(resource))
	}
	if head, ok := lockedHeads[kind]; ok {
		locked, err := getLockedResources(rctx, actorID, kind, read)
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("GetResources: %v", err))
			return respond.ErrorInternal(ctx)
		}
		for _, resource := range locked {
			records = append(records, getLockedRecord(resource, head))
		}
	}
	return respond.JSON(ctx, http.StatusOK, records, len(records))
}

func getLockedResources(ctx context.Context, actorID uuid.UUID, kind string, read []uuid.UUID) ([]db.Resource, error) {
	tables := sdb.ObjectWhere(db.Instance().NewSelect().Model((*db.Campaign)(nil)).Column("id"), actorID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ, nil, nil, 0)
	locked := make([]db.Resource, 0)
	q := db.Instance().NewSelect().Model(&locked).Where("kind = ?", kind).Where("resource.sa_parent_id <> resource.id").Where("resource.sa_owner_id IN (?)", tables).Where("COALESCE((fields->>'group')::boolean, false) = false")
	if len(read) > 0 {
		q = q.Where("resource.id NOT IN (?)", bun.In(read))
	}
	return locked, q.OrderExpr("resource.name").Scan(ctx)
}

func getLockedRecord(resource db.Resource, head []string) map[string]any {
	fields := map[string]any{}
	_ = json.Unmarshal(resource.Fields, &fields)
	record := map[string]any{"id": resource.ID, "kind": resource.Kind, "name": resource.Name, "owner_id": resource.OwnerID, "locked": true}
	for _, key := range head {
		if value, ok := fields[key]; ok {
			record[key] = value
		}
	}
	return record
}

func GetResource(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	uc, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	resource := db.Resource{ID: resourceID}
	if err := db.Instance().NewSelect().Model(&resource).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if resource.ParentID == resource.ID {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_RESOURCE, []uuid.UUID{resource.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	resource.Share = shares[resource.ID].Share
	if withAccess {
		resource.Access = uc
	}
	return respond.JSON(ctx, http.StatusOK, getResourceRecord(resource), 1)
}

func PostResource(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	body := map[string]any{}
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	kind, _ := body["kind"].(string)
	if !resourceKinds[kind] {
		return respond.Error(ctx, http.StatusBadRequest, "kind must be one of the resource kinds")
	}
	rctx := ctx.Request().Context()
	resource := db.Resource{ID: uuid.New(), Kind: kind, UserID: actorID, Fields: json.RawMessage(`{}`)}
	var ownerID *uuid.UUID
	if raw, ok := body["owner_id"].(string); ok && raw != "" {
		campaignID, err := uuid.Parse(raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid owner_id, expected UUID")
		}
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, campaignID, db.OBJECT_TYPE_CAMPAIGN, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			if errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Forbidden")
			}
			ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
			return respond.ErrorInternal(ctx)
		}
		campaign := db.Campaign{ID: campaignID}
		if err := getCampaign(rctx, &campaign); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
			}
			ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
			return respond.ErrorInternal(ctx)
		}
		ownerID = &campaign.ID
	}
	if raw, ok := body["parent_id"].(string); ok && raw != "" {
		parentID, err := uuid.Parse(raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid parent_id, expected UUID")
		}
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, parentID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusBadRequest, "parent_id is not a resource you read")
			}
			ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
			return respond.ErrorInternal(ctx)
		}
		parent := db.Resource{ID: parentID}
		if err := db.Instance().NewSelect().Model(&parent).WherePK().Scan(rctx); err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "parent_id is not a resource you read")
		}
		resource.ParentID = parent.ID
		resource.RootID = parent.RootID
	}
	if _, err := putResourceRecord(&resource, body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	putShareBody(&resource.Share, BodyShare{})
	w, err := postWriter(rctx, actorID, ownerID)
	if err != nil {
		if errors.Is(err, errNoOwner) {
			ctx.Logger().Error(err.Error())
			return respond.ErrorInternal(ctx)
		}
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if resource.ParentID == uuid.Nil {
		if resource.RootID, err = putResourceRoot(rctx, w, resource.UserID); err != nil {
			ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
			return respond.ErrorInternal(ctx)
		}
		resource.ParentID = resource.RootID
	}
	resource.OwnerID = w.OwnerID
	resource.CreatedBy = w.Access.UserClaimID
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&resource).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostResource", "create", db.OBJECT_TYPE_RESOURCE, resource.ID, resource.OwnerID, w.Access.UserClaimID, resource.Name); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, resource.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		return putShare(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, resource.ID, &resource.Share, nil, nil)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusCreated, getResourceRecord(resource), 1)
}

func PutResource(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	body := map[string]any{}
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	resource := db.Resource{ID: resourceID}
	if err := db.Instance().NewSelect().Model(&resource).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if resource.ParentID == resource.ID {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	shares, err := getShares(rctx, db.OBJECT_TYPE_RESOURCE, []uuid.UUID{resource.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	resource.Share = shares[resource.ID].Share
	shared, err := putResourceRecord(&resource, body)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	columns := []string{"name", "description", "fields", "sa_updated_at"}
	var w *Writer
	if raw, found := body["parent_id"]; found {
		text, ok := raw.(string)
		if !ok {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid parent_id, expected UUID")
		}
		if text == "" {
			if resource.ParentID != getResourceRootID(resource.UserID, resource.OwnerID) {
				if w, err = postWriter(rctx, actorID, &resource.OwnerID); err != nil {
					if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
						return respond.Error(ctx, http.StatusForbidden, "Forbidden")
					}
					ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
					return respond.ErrorInternal(ctx)
				}
				rootID, err := putResourceRoot(rctx, w, resource.UserID)
				if err != nil {
					ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
					return respond.ErrorInternal(ctx)
				}
				if rootID != resource.RootID {
					if _, err := db.Instance().NewRaw(`SELECT claimius.migrate_root(?, ?, ?)`, db.OBJECT_TYPE_RESOURCE, resource.ID, rootID).Exec(rctx); err != nil {
						ctx.Logger().Warn(fmt.Sprintf("PutResource migrate_root: %v", err))
						return respond.Error(ctx, http.StatusForbidden, "Cross-root reparenting requires admin")
					}
				}
				resource.ParentID = rootID
				resource.RootID = rootID
			}
		} else {
			parentID, err := uuid.Parse(text)
			if err != nil {
				return respond.Error(ctx, http.StatusBadRequest, "Invalid parent_id, expected UUID")
			}
			if _, err := sdb.Instance().MutationAccess(rctx, actorID, parentID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
				if errors.Is(err, sdb.ErrNotFound) {
					return respond.Error(ctx, http.StatusNotFound, "Not found")
				}
				if errors.Is(err, sdb.ErrNoAccess) {
					return respond.Error(ctx, http.StatusForbidden, "Forbidden")
				}
				ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
				return respond.ErrorInternal(ctx)
			}
			parent := db.Resource{ID: parentID}
			if err := db.Instance().NewSelect().Model(&parent).WherePK().Scan(rctx); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return respond.Error(ctx, http.StatusNotFound, "Not found")
				}
				ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
				return respond.ErrorInternal(ctx)
			}
			ancestors, err := getResourceAncestors(rctx, parent.ID)
			if err != nil {
				ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
				return respond.ErrorInternal(ctx)
			}
			if parent.ID == resource.ID || slices.Contains(ancestors, resource.ID) {
				return respond.Error(ctx, http.StatusBadRequest, "A page moves only under a page that is not itself or below it")
			}
			if parent.RootID != resource.RootID {
				if _, err := db.Instance().NewRaw(`SELECT claimius.migrate_root(?, ?, ?)`, db.OBJECT_TYPE_RESOURCE, resource.ID, parent.RootID).Exec(rctx); err != nil {
					ctx.Logger().Warn(fmt.Sprintf("PutResource migrate_root: %v", err))
					return respond.Error(ctx, http.StatusForbidden, "Cross-root reparenting requires admin")
				}
			}
			resource.ParentID = parent.ID
			resource.RootID = parent.RootID
		}
		columns = append(columns, "sa_parent_id", "sa_root_id")
	}
	putShareBody(&resource.Share, BodyShare{})
	if shared {
		if resource.UserID != actorID {
			return respond.Error(ctx, http.StatusForbidden, "Only the owner shares a page")
		}
		if w == nil {
			if w, err = postWriter(rctx, actorID, &resource.OwnerID); err != nil {
				if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, errNoOwner) {
					return respond.Error(ctx, http.StatusForbidden, "Forbidden")
				}
				ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
				return respond.ErrorInternal(ctx)
			}
		}
	}
	resource.UpdatedAt = time.Now()
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if w != nil {
			if err := putShare(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, resource.ID, &resource.Share, nil, nil); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Model(&resource).Column(columns...).WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "PutResource", "update", db.OBJECT_TYPE_RESOURCE, resource.ID, resource.OwnerID, ac.UserClaimID, resource.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, getResourceRecord(resource), 1)
}

func DeleteResource(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_OWNER)
	if err != nil || ac == nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if err == nil || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	resource := db.Resource{ID: resourceID}
	if err := db.Instance().NewSelect().Model(&resource).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if resource.ParentID == resource.ID {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&resource).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*db.ResourceUpdate)(nil)).Where("resource_id = ?", resourceID).Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteResource", "delete", db.OBJECT_TYPE_RESOURCE, resource.ID, resource.OwnerID, ac.UserClaimID, resource.Name)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteResource: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func GetResourceUpdates(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("GetResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	updates := make([]db.ResourceUpdate, 0)
	q := db.Instance().NewSelect().Model(&updates).Where("resource_id = ?", resourceID).OrderExpr("created_at")
	if raw := ctx.QueryParam("after"); raw != "" {
		after, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return respond.Error(ctx, http.StatusBadRequest, "Invalid after, expected RFC3339")
		}
		q = q.Where("created_at > ?", after)
	}
	if err := q.Scan(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, updates, len(updates))
}

func PostResourceUpdate(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyUpdate
	if err := ctx.Bind(&body); err != nil || body.Body == "" {
		return respond.Error(ctx, http.StatusBadRequest, "body required")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceUpdate: %v", err))
		return respond.ErrorInternal(ctx)
	}
	update := db.ResourceUpdate{ResourceID: resourceID, AuthorID: actorID, Body: body.Body}
	if _, err := db.Instance().NewInsert().Model(&update).ExcludeColumn("id", "created_at").Returning("*").Exec(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostResourceUpdate: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.ResourceTopic(resourceID), broker.KindUpdate, update.ID.String(), broker.OpCreate)
	return respond.JSON(ctx, http.StatusCreated, update, 1)
}

func PutResourceUpdates(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyUpdate
	if err := ctx.Bind(&body); err != nil || body.Body == "" {
		return respond.Error(ctx, http.StatusBadRequest, "body required")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	update := db.ResourceUpdate{ResourceID: resourceID, AuthorID: actorID, Body: body.Body}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*db.ResourceUpdate)(nil)).Where("resource_id = ?", resourceID).Exec(tctx); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&update).ExcludeColumn("id", "created_at").Returning("*").Exec(tctx)
		return err
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.ResourceTopic(resourceID), broker.KindUpdate, update.ID.String(), broker.OpUpdate)
	return respond.JSON(ctx, http.StatusOK, update, 1)
}

func DeleteResourceUpdates(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	resourceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := db.Instance().NewDelete().Model((*db.ResourceUpdate)(nil)).Where("resource_id = ?", resourceID).Exec(rctx); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(ctx.Request().Context(), broker.ResourceTopic(resourceID), broker.KindUpdate, resourceID.String(), broker.OpDelete)
	return respond.NoContent(ctx, http.StatusOK)
}

func getResourceRootID(userID uuid.UUID, ownerID uuid.UUID) uuid.UUID {
	key := userID
	if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && ownerID != home {
		key = ownerID
	}
	return uuid.UUID(md5.Sum([]byte("quillborne:resource-root:" + key.String())))
}

func putResourceRoot(ctx context.Context, w *Writer, userID uuid.UUID) (uuid.UUID, error) {
	root := db.Resource{ID: getResourceRootID(userID, w.OwnerID)}
	err := db.Instance().NewSelect().Model(&root).Column("id").WherePK().Scan(ctx)
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return root.ID, err
	}
	root = db.Resource{ID: root.ID, Kind: "entries", UserID: userID, Fields: json.RawMessage(`{"group":true}`), OwnerID: w.OwnerID, ParentID: root.ID, RootID: root.ID, CreatedBy: w.Access.UserClaimID}
	putShareBody(&root.Share, BodyShare{})
	err = db.Instance().RunInTx(ctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&root).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostResource", "create", db.OBJECT_TYPE_RESOURCE, root.ID, root.OwnerID, w.Access.UserClaimID, root.Name); err != nil {
			return err
		}
		return postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, root.ID, sdb.ACCESS_MEMBER)
	})
	if err != nil && strings.Contains(err.Error(), "resource_pkey") {
		return putResourceRoot(ctx, w, userID)
	}
	return root.ID, err
}

func getResourceAncestors(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	ancestors := make([]uuid.UUID, 0)
	err := db.Instance().NewRaw("WITH RECURSIVE up AS (SELECT id, sa_parent_id FROM resource WHERE id = ? UNION SELECT r.id, r.sa_parent_id FROM resource r JOIN up ON r.id = up.sa_parent_id AND up.sa_parent_id <> up.id) SELECT id FROM up", id).Scan(ctx, &ancestors)
	return ancestors, err
}
