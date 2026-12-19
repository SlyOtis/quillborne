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
	"github.com/uptrace/bun/driver/pgdriver"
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResource: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	withAccess, err := getWithAccess(ctx)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, resourceID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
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
	q := db.Instance().NewSelect().Model(&resource).WherePK()
	if withAccess {
		q = q.Apply(db.ApplyWithAccess(actorID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ))
	}
	if err := q.Scan(rctx); err != nil {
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
	inherited := db.Share{}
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
		if err := db.Instance().NewSelect().Model(&parent).WherePK().Scan(rctx); err != nil || parent.Kind == db.RESOURCE_KIND_HIDDEN {
			return respond.Error(ctx, http.StatusBadRequest, "parent_id is not a resource you read")
		}
		resource.ParentID = parent.ID
		resource.RootID = parent.RootID
		shares, err := getShares(rctx, db.OBJECT_TYPE_RESOURCE, []uuid.UUID{parent.ID})
		if err != nil {
			ctx.Logger().Error(fmt.Sprintf("PostResource: %v", err))
			return respond.ErrorInternal(ctx)
		}
		inherited = shares[parent.ID].Share
	}
	if _, err := putResourceRecord(&resource, body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	for _, userID := range inherited.ShareUsers {
		if !slices.Contains(resource.ShareUsers, userID) {
			resource.ShareUsers = append(resource.ShareUsers, userID)
		}
	}
	for _, campaignID := range inherited.ShareCampaigns {
		if !slices.Contains(resource.ShareCampaigns, campaignID) {
			resource.ShareCampaigns = append(resource.ShareCampaigns, campaignID)
		}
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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
			if parent.Kind == db.RESOURCE_KIND_HIDDEN {
				return respond.Error(ctx, http.StatusNotFound, "Not found")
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
		if _, err := sdb.Instance().MutationAccess(rctx, actorID, resource.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_OWNER); err != nil {
			if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
				return respond.Error(ctx, http.StatusForbidden, "Only the owner shares a page")
			}
			ctx.Logger().Error(fmt.Sprintf("PutResource: %v", err))
			return respond.ErrorInternal(ctx)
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteResource: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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
		hidden := make([]uuid.UUID, 0)
		if err := tx.NewUpdate().Model((*db.Resource)(nil)).Set("sa_deleted_at = NOW()").Where("kind = ?", db.RESOURCE_KIND_HIDDEN).Where("sa_parent_id = ?", resourceID).Returning("id").Scan(tctx, &hidden); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		for _, hiddenID := range hidden {
			if err := sdb.Write(tctx, tx, "DeleteResource", "delete", db.OBJECT_TYPE_RESOURCE, hiddenID, resource.OwnerID, ac.UserClaimID, resource.Name); err != nil {
				return err
			}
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostResourceUpdate: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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
	if kind, err := getResourceKind(ctx.Request().Context(), resourceID); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceUpdates: %v", err))
		return respond.ErrorInternal(ctx)
	} else if kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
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

type BodyHidden struct {
	Block   *string          `json:"block"`
	GuardID *uuid.UUID       `json:"guard_id"`
	Content *json.RawMessage `json:"content"`
}

var errNoCampaign = errors.New("only a campaign's page hides a block, behind one of its guards")

func getHiddenRow(ctx context.Context, pageID uuid.UUID, block string) (db.Resource, error) {
	row := db.Resource{}
	err := db.Instance().NewSelect().Model(&row).
		Where("kind = ?", db.RESOURCE_KIND_HIDDEN).
		Where("resource.sa_parent_id = ?", pageID).
		Where("resource.fields ->> 'block' = ?", block).
		Limit(1).Scan(ctx)
	return row, err
}

func getHiddenMembership(ctx context.Context, ownerID uuid.UUID) (membership, error) {
	home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
	if err != nil {
		return membership{}, errNoOwner
	}
	if ownerID == home {
		return membership{}, errNoCampaign
	}
	memberships, err := getMemberships(ctx, []uuid.UUID{ownerID})
	if err != nil {
		return membership{}, err
	}
	return memberships[ownerID], nil
}

func getHiddenGuards(ctx context.Context, objectType string, ownerID uuid.UUID, objectIDs []uuid.UUID) (map[uuid.UUID]*db.Guard, error) {
	guards := make(map[uuid.UUID]*db.Guard, len(objectIDs))
	if len(objectIDs) == 0 {
		return guards, nil
	}
	held, err := getHiddenMembership(ctx, ownerID)
	if errors.Is(err, errNoCampaign) {
		return guards, nil
	}
	if err != nil || len(held.guards) == 0 {
		return guards, err
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.ObjectType(objectType), ObjectIDs: objectIDs})
	if err != nil {
		return nil, err
	}
	for _, binding := range bindings {
		if binding.DeletedAt != nil || binding.ObjectID == nil {
			continue
		}
		if guard := getGuard(held.guards, binding.ClaimID); guard != nil {
			guards[*binding.ObjectID] = &db.Guard{ID: guard.ID, Name: guard.Name, Description: guard.Description, UserIDs: []uuid.UUID{}}
		}
	}
	return guards, nil
}

func getHiddenRecord(row db.Resource, guard *db.Guard) db.Hidden {
	fields := struct {
		Block   string          `json:"block"`
		Content json.RawMessage `json:"content"`
	}{}
	_ = json.Unmarshal(row.Fields, &fields)
	return db.Hidden{ID: row.ID, PageID: row.ParentID, Block: fields.Block, Content: fields.Content, Guard: guard}
}

func getHiddenFields(block string, content json.RawMessage) (json.RawMessage, error) {
	return json.Marshal(map[string]any{"block": block, "content": content})
}

func isHiddenContent(content *json.RawMessage) bool {
	return content != nil && json.Valid(*content) && strings.HasPrefix(strings.TrimSpace(string(*content)), "{")
}

func putHiddenBindings(ctx context.Context, tx bun.Tx, w *Writer, objectType string, rowID uuid.UUID, guardID *uuid.UUID, shown bool, held membership) error {
	want := map[uuid.UUID]sdb.ClaimAccess{}
	if guardID != nil {
		want[*guardID] = sdb.ACCESS_READ
	}
	managed := make([]uuid.UUID, 0, len(held.guards)+2)
	for _, guard := range held.guards {
		managed = append(managed, guard.ID)
	}
	if held.ownerClaim != nil {
		want[*held.ownerClaim] = sdb.ACCESS_ALL
		managed = append(managed, *held.ownerClaim)
	}
	if held.memberClaim != nil {
		if guardID == nil && shown {
			want[*held.memberClaim] = sdb.ACCESS_READ
		}
		managed = append(managed, *held.memberClaim)
	}
	return putBindings(ctx, tx, w, objectType, rowID, want, managed)
}

func isHiddenTwice(err error) bool {
	var pgErr pgdriver.Error
	return errors.As(err, &pgErr) && pgErr.Field('C') == "23505" && pgErr.Field('n') == "idx_resource_parent_block"
}

func GetResourceHidden(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	pageID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	row, err := getHiddenRow(rctx, pageID, ctx.Param("block"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, row.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("GetResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	guards, err := getHiddenGuards(rctx, db.OBJECT_TYPE_RESOURCE, row.OwnerID, []uuid.UUID{row.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, getHiddenRecord(row, guards[row.ID]), 1)
}

func PostResourceHidden(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	pageID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyHidden
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Block == nil || strings.TrimSpace(*body.Block) == "" || body.GuardID == nil {
		return respond.Error(ctx, http.StatusBadRequest, "block and guard_id required")
	}
	if !isHiddenContent(body.Content) {
		return respond.Error(ctx, http.StatusBadRequest, "content must be a block document")
	}
	rctx := ctx.Request().Context()
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, pageID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, *body.GuardID, sdb.OBJECT_TYPE_CLAIM, sdb.ACCESS_WRITE); err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	page := db.Resource{ID: pageID}
	if err := db.Instance().NewSelect().Model(&page).WherePK().Scan(rctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if page.ParentID == page.ID || page.Kind == db.RESOURCE_KIND_HIDDEN {
		return respond.Error(ctx, http.StatusNotFound, "Not found")
	}
	held, err := getHiddenMembership(rctx, page.OwnerID)
	if errors.Is(err, errNoCampaign) {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	guard := getGuard(held.guards, *body.GuardID)
	if guard == nil {
		return respond.Error(ctx, http.StatusBadRequest, "guard_id is not a guard of the page's campaign")
	}
	w, err := postWriter(rctx, actorID, &page.OwnerID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	fields, err := getHiddenFields(*body.Block, *body.Content)
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	row := db.Resource{
		ID: uuid.New(), Kind: db.RESOURCE_KIND_HIDDEN, UserID: actorID, Fields: fields,
		Share:    db.Share{ShareUsers: []uuid.UUID{}, ShareCampaigns: []uuid.UUID{}},
		ParentID: page.ID, RootID: page.RootID, OwnerID: w.OwnerID, CreatedBy: w.Access.UserClaimID,
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&row).ExcludeColumn("sa_created_at", "sa_updated_at", "sa_deleted_at").Returning("*").Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PostResourceHidden", "create", db.OBJECT_TYPE_RESOURCE, row.ID, row.OwnerID, w.Access.UserClaimID, *body.Block); err != nil {
			return err
		}
		if err := postOwnerBinding(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, row.ID, sdb.ACCESS_MEMBER); err != nil {
			return err
		}
		if err := putHiddenBindings(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, row.ID, &guard.ID, false, held); err != nil {
			return err
		}
		_, err := tx.NewDelete().Model((*db.ResourceUpdate)(nil)).Where("resource_id = ?", pageID).Exec(tctx)
		return err
	}); err != nil {
		if isHiddenTwice(err) {
			return respond.Error(ctx, http.StatusConflict, "the block is already hidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PostResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	broker.Post(rctx, broker.ResourceTopic(pageID), broker.KindUpdate, pageID.String(), broker.OpDelete)
	return respond.JSON(ctx, http.StatusCreated, getHiddenRecord(row, &db.Guard{ID: guard.ID, Name: guard.Name, Description: guard.Description, UserIDs: []uuid.UUID{}}), 1)
}

func PutResourceHidden(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	pageID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	var body BodyHidden
	if err := ctx.Bind(&body); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid JSON body")
	}
	if body.Content != nil && !isHiddenContent(body.Content) {
		return respond.Error(ctx, http.StatusBadRequest, "content must be a block document")
	}
	rctx := ctx.Request().Context()
	row, err := getHiddenRow(rctx, pageID, ctx.Param("block"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, row.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, row.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_WRITE)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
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
			ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
			return respond.ErrorInternal(ctx)
		}
	}
	held, err := getHiddenMembership(rctx, row.OwnerID)
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	var guard *db.Guard
	if body.GuardID != nil {
		if guard = getGuard(held.guards, *body.GuardID); guard == nil {
			return respond.Error(ctx, http.StatusBadRequest, "guard_id is not a guard of the page's campaign")
		}
	}
	record := getHiddenRecord(row, nil)
	if body.Content != nil {
		record.Content = *body.Content
	}
	if row.Fields, err = getHiddenFields(record.Block, record.Content); err != nil {
		return respond.Error(ctx, http.StatusBadRequest, err.Error())
	}
	w, err := postWriter(rctx, actorID, &row.OwnerID)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&row).Column("fields").Set("sa_updated_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		if err := sdb.Write(tctx, tx, "PutResourceHidden", "update", db.OBJECT_TYPE_RESOURCE, row.ID, row.OwnerID, ac.UserClaimID, record.Block); err != nil {
			return err
		}
		if guard == nil {
			return nil
		}
		return putHiddenBindings(tctx, tx, w, db.OBJECT_TYPE_RESOURCE, row.ID, &guard.ID, false, held)
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	answered, err := getHiddenGuards(rctx, db.OBJECT_TYPE_RESOURCE, row.OwnerID, []uuid.UUID{row.ID})
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("PutResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.JSON(ctx, http.StatusOK, getHiddenRecord(row, answered[row.ID]), 1)
}

func DeleteResourceHidden(ctx *echo.Context) error {
	actorID, ok := ctx.Get("user_id").(uuid.UUID)
	if !ok {
		return respond.Error(ctx, http.StatusUnauthorized, "Unauthorized")
	}
	pageID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		return respond.Error(ctx, http.StatusBadRequest, "Invalid id, expected UUID")
	}
	rctx := ctx.Request().Context()
	row, err := getHiddenRow(rctx, pageID, ctx.Param("block"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if _, err := sdb.Instance().MutationAccess(rctx, actorID, row.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_READ); err != nil {
		if errors.Is(err, sdb.ErrNotFound) || errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	ac, err := sdb.Instance().MutationAccess(rctx, actorID, row.ID, db.OBJECT_TYPE_RESOURCE, sdb.ACCESS_OWNER)
	if err != nil {
		if errors.Is(err, sdb.ErrNotFound) {
			return respond.Error(ctx, http.StatusNotFound, "Not found")
		}
		if errors.Is(err, sdb.ErrNoAccess) {
			return respond.Error(ctx, http.StatusForbidden, "Forbidden")
		}
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	if err := db.Instance().RunInTx(rctx, nil, func(tctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(&row).Set("sa_deleted_at = NOW()").WherePK().Exec(tctx); err != nil {
			return err
		}
		return sdb.Write(tctx, tx, "DeleteResourceHidden", "delete", db.OBJECT_TYPE_RESOURCE, row.ID, row.OwnerID, ac.UserClaimID, ctx.Param("block"))
	}); err != nil {
		ctx.Logger().Error(fmt.Sprintf("DeleteResourceHidden: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return respond.NoContent(ctx, http.StatusOK)
}

func getGuard(guards []db.Guard, id uuid.UUID) *db.Guard {
	for _, guard := range guards {
		if guard.ID == id {
			return &guard
		}
	}
	return nil
}

func getResourceKind(ctx context.Context, id uuid.UUID) (string, error) {
	var kind string
	err := db.Instance().NewSelect().Model((*db.Resource)(nil)).Column("kind").Where("id = ?", id).Scan(ctx, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return kind, err
}
