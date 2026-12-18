package state

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	nstate "github.com/nimling/nimbody/v2/state"
)

const (
	GroupResource = "resource"
	GroupHidden   = "hidden"
)

type ResourceData struct {
	Kind           string          `json:"kind"`
	UserID         string          `json:"user_id"`
	OwnerID        *string         `json:"owner_id,omitempty"`
	ParentID       *string         `json:"parent_id,omitempty"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	ShareUsers     []string        `json:"share_users"`
	ShareCampaigns []string        `json:"share_campaigns"`
	Fields         json.RawMessage `json:"fields,omitempty"`
}

func getResourceGroup() nstate.Group[ResourceData] {
	return nstate.Group[ResourceData]{
		Name: GroupResource,
		Schema: getSchema(map[string]any{
			"kind":            getProperty("string", "Which of the five kinds the page is: entries, items, locations, maps or sessions. A weapon or armor is an item."),
			"user_id":         getOwner("The player who wrote it down."),
			"owner_id":        getRef(GroupCampaign),
			"parent_id":       getRef(GroupResource),
			"name":            getProperty("string", "The name shown at the head."),
			"description":     getProperty("string", "The lede under the name."),
			"share_users":     getList("The players it is shared with by name."),
			"share_campaigns": getList("The campaigns whose tables read it."),
			"fields":          getJSON("Everything else the page carries: tags, facts, pictures, frame, block document and the fields of its own kind, an item's grants among them."),
		}, "kind", "user_id", "name"),
		DependsOn: []string{GroupCampaign},
		Refs:      map[string]string{"owner_id": GroupCampaign, "parent_id": GroupResource},
		Filters:   []string{"owner_id", "user_id"},
		Export:    exportResources,
		Import:    importResource,
		Delete:    deleteResource,
	}
}

func exportResources(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[ResourceData], error) {
	rows := make([]db.Resource, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_RESOURCE, "resource", &rows, "resource.sa_created_at ASC, resource.id ASC"); err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(row db.Resource) bool { return row.ParentID == row.ID || row.Kind == db.RESOURCE_KIND_HIDDEN })
	for i := range rows {
		share, err := getRowShare(ctx, "/api/resource/"+rows[i].ID.String())
		if err != nil {
			return nil, err
		}
		rows[i].Share = share
	}
	return getRecords(ctx, GroupResource, query, rows, func(row db.Resource) uuid.UUID { return row.ID }, func(row db.Resource) ResourceData {
		data := ResourceData{
			Kind:           row.Kind,
			UserID:         row.UserID.String(),
			Name:           row.Name,
			Description:    row.Description,
			ShareUsers:     getStrings(row.ShareUsers),
			ShareCampaigns: getShareKeys(ctx.Request().Context(), row.ShareCampaigns),
			Fields:         getRaw(row.Fields),
		}
		if home, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID")); err == nil && row.OwnerID != home {
			data.OwnerID = getText(&row.OwnerID)
		}
		if row.ParentID != row.RootID {
			data.ParentID = getText(&row.ParentID)
		}
		return data
	})
}

func importResource(ctx *nstate.Context, record nstate.Record[ResourceData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	body := map[string]any{}
	if record.Data.Fields != nil {
		if err := json.Unmarshal(record.Data.Fields, &body); err != nil {
			return "", echo.NewHTTPError(http.StatusBadRequest, "fields must be an object")
		}
	}
	rctx := ctx.Request().Context()
	share, err := getShare(rctx, record.Data.ShareUsers, record.Data.ShareCampaigns)
	if err != nil {
		return "", err
	}
	for key, value := range share {
		body[key] = value
	}
	if mapID, ok := body["map_id"].(string); ok && mapID != "" {
		if id, err := (resolver{}).GetID(rctx, GroupCampaignMap, mapID); err == nil && id != "" {
			body["map_id"] = id
		}
	}
	body["kind"] = record.Data.Kind
	body["name"] = record.Data.Name
	body["description"] = record.Data.Description
	if record.Data.OwnerID != nil {
		body["owner_id"] = *record.Data.OwnerID
	}
	if record.Data.ParentID != nil {
		body["parent_id"] = *record.Data.ParentID
	}
	target, method := "/api/resource", http.MethodPost
	if record.ID != "" {
		target, method = "/api/resource/"+record.ID, http.MethodPut
	}
	data, err := call(ctx, actor, method, target, body)
	if err != nil {
		return "", err
	}
	id, err := getID(data)
	if err != nil {
		return "", err
	}
	return id.String(), putKey(ctx.Request().Context(), GroupResource, record.Key, id)
}

func deleteResource(ctx *nstate.Context, id string) error {
	actor, err := getCaller(ctx)
	if err != nil {
		return err
	}
	_, err = call(ctx, actor, http.MethodDelete, "/api/resource/"+id, nil)
	return err
}

type HiddenData struct {
	ParentID string          `json:"parent_id"`
	UserID   string          `json:"user_id"`
	Block    string          `json:"block"`
	Guard    string          `json:"guard"`
	Content  json.RawMessage `json:"content,omitempty"`
}

func getHiddenGroup() nstate.Group[HiddenData] {
	return nstate.Group[HiddenData]{
		Name: GroupHidden,
		Schema: getSchema(map[string]any{
			"parent_id": getRef(GroupResource),
			"user_id":   getOwner("The player who hid it."),
			"block":     getProperty("string", "The id of the guarded block in its page's document."),
			"guard":     getProperty("string", "The name of the guard it hides behind, one of the guards of the page's campaign."),
			"content":   getJSON("The hidden block document."),
		}, "parent_id", "user_id", "block", "guard"),
		DependsOn: []string{GroupResource, GroupCampaign},
		Refs:      map[string]string{"parent_id": GroupResource},
		Filters:   []string{"owner_id", "user_id"},
		Export:    exportHidden,
		Import:    importHidden,
		Delete:    deleteHidden,
	}
}

func exportHidden(ctx *nstate.Context, query nstate.Query) ([]nstate.Record[HiddenData], error) {
	rows := make([]db.Resource, 0)
	if err := getRows(ctx, query, db.OBJECT_TYPE_RESOURCE, "resource", &rows, "resource.sa_created_at ASC, resource.id ASC"); err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(row db.Resource) bool { return row.Kind != db.RESOURCE_KIND_HIDDEN })
	caller, err := getCaller(ctx)
	if err != nil {
		return nil, err
	}
	held := make(map[uuid.UUID]db.Hidden, len(rows))
	for _, row := range rows {
		fields := struct {
			Block string `json:"block"`
		}{}
		_ = json.Unmarshal(row.Fields, &fields)
		data, err := call(ctx, caller, http.MethodGet, "/api/resource/"+row.ParentID.String()+"/hidden/"+url.PathEscape(fields.Block), nil)
		if err != nil {
			return nil, err
		}
		hidden := db.Hidden{}
		if err := json.Unmarshal(data, &hidden); err != nil {
			return nil, err
		}
		held[row.ID] = hidden
	}
	return getRecords(ctx, GroupHidden, query, rows, func(row db.Resource) uuid.UUID { return row.ID }, func(row db.Resource) HiddenData {
		hidden := held[row.ID]
		data := HiddenData{ParentID: row.ParentID.String(), UserID: row.UserID.String(), Block: hidden.Block, Content: getRaw(hidden.Content)}
		if hidden.Guard != nil {
			data.Guard = hidden.Guard.Name
		}
		return data
	})
}

func importHidden(ctx *nstate.Context, record nstate.Record[HiddenData]) (string, error) {
	owner, err := getOptionalID(&record.Data.UserID, "user_id")
	if err != nil {
		return "", err
	}
	actor, err := getActor(ctx, owner)
	if err != nil {
		return "", err
	}
	data, err := call(ctx, actor, http.MethodGet, "/api/resource/"+record.Data.ParentID, nil)
	if err != nil {
		return "", err
	}
	page := struct {
		OwnerID string `json:"owner_id"`
	}{}
	if err := json.Unmarshal(data, &page); err != nil {
		return "", err
	}
	guardID, err := getHiddenGuardID(ctx, actor, page.OwnerID, record.Data.Guard)
	if err != nil {
		return "", err
	}
	body := map[string]any{"guard_id": guardID, "content": record.Data.Content}
	target, method := "/api/resource/"+record.Data.ParentID+"/hidden", http.MethodPost
	if record.ID != "" {
		target, method = target+"/"+url.PathEscape(record.Data.Block), http.MethodPut
	} else {
		body["block"] = record.Data.Block
	}
	data, err = call(ctx, actor, method, target, body)
	if err != nil {
		return "", err
	}
	id, err := getID(data)
	if err != nil {
		return "", err
	}
	return id.String(), putKey(ctx.Request().Context(), GroupHidden, record.Key, id)
}

func deleteHidden(ctx *nstate.Context, id string) error {
	actor, err := getCaller(ctx)
	if err != nil {
		return err
	}
	rowID, err := uuid.Parse(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "id invalid")
	}
	row := db.Resource{ID: rowID}
	if err := db.Instance().NewSelect().Model(&row).WherePK().Where("kind = ?", db.RESOURCE_KIND_HIDDEN).Scan(ctx.Request().Context()); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Not found")
	}
	fields := struct {
		Block string `json:"block"`
	}{}
	_ = json.Unmarshal(row.Fields, &fields)
	_, err = call(ctx, actor, http.MethodDelete, "/api/resource/"+row.ParentID.String()+"/hidden/"+url.PathEscape(fields.Block), nil)
	return err
}

func getHiddenGuardID(ctx *nstate.Context, actor uuid.UUID, campaignID, name string) (string, error) {
	guards, err := getCampaignGuards(ctx, actor, campaignID)
	if err != nil {
		return "", err
	}
	for _, guard := range guards {
		if guard.Name == name {
			return guard.ID.String(), nil
		}
	}
	return "", echo.NewHTTPError(http.StatusUnprocessableEntity, "the campaign has no guard named "+name)
}
