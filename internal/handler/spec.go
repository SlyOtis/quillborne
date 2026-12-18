package handler

import (
	"encoding"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/version"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/nimling/nimbody/v2/respond"
	saecho "github.com/nimling/samna-auth-middleware/v2/disciple/echo"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

type specOperation struct {
	handler  echo.HandlerFunc
	query    []string
	body     any
	response any
	status   int
	with     bool
	record   bool
	stream   bool
	blob     bool
	form     any
	bare     bool
}

var specStatus = map[string]int{http.MethodPost: http.StatusCreated}

var specStringParams = map[string]bool{"topic": true, "kind": true, "slug": true, "item_id": true, "type": true, "block": true, "path": true}

var specMethods = map[string]bool{
	http.MethodGet: true, http.MethodHead: true, http.MethodPost: true, http.MethodPut: true, http.MethodPatch: true, http.MethodDelete: true,
}

var specOperations = []specOperation{
	{handler: GetHealthLiveness, response: map[string]string{}, bare: true},
	{handler: GetHealthReadiness, response: map[string]string{}, bare: true},
	{handler: GetVersion, response: map[string]string{}, bare: true},

	{handler: saecho.GetMe, response: sdb.SamnaUser{}},
	{handler: saecho.PutMe, body: sdb.SamnaUser{}, response: sdb.SamnaUser{}, status: http.StatusOK},
	{handler: saecho.PatchMe, body: sdb.SamnaUser{}, response: sdb.SamnaUser{}},
	{handler: saecho.GetMeClaims, response: []sdb.Claim{}},
	{handler: saecho.GetMeOrganizations, response: []sdb.Organization{}},

	{handler: GetStream, stream: true},
	{handler: PutStreamTopic, status: http.StatusOK},
	{handler: DeleteStreamTopic},

	{handler: GetProfile, response: db.Profile{}, with: true},
	{handler: PostProfile, body: BodyProfile{}, response: db.Profile{}},
	{handler: PutProfile, body: BodyProfile{}, response: db.Profile{}},
	{handler: GetProfileStream, stream: true},
	{handler: GetProfiles, query: []string{"email", "ids"}, response: []db.Profile{}, with: true},
	{handler: GetProfileDetails, response: map[string]bool{}},
	{handler: PutProfileDetails, body: map[string]string{}, response: map[string]bool{}},
	{handler: PostProfileFriend, body: BodyFriend{}, response: db.Profile{}},
	{handler: DeleteProfileFriend},
	{handler: GetProfileUser, response: db.Profile{}, with: true},

	{handler: GetCharacters, query: []string{"user_id"}, response: []db.Character{}, with: true},
	{handler: PostCharacter, body: BodyCharacter{}, response: db.Character{}},
	{handler: GetCharacter, response: db.Character{}, with: true},
	{handler: PutCharacter, body: BodyCharacter{}, response: db.Character{}},
	{handler: DeleteCharacter},
	{handler: PutCharacterPlayed},
	{handler: GetCharacterSources, response: []string{}},
	{handler: PutCharacterSources, body: BodySources{}, response: []string{}},
	{handler: PostCharacterInventory, body: BodyInventory{}, response: db.Character{}, status: http.StatusOK},
	{handler: PutCharacterInventory, body: BodyInventory{}, response: db.Character{}},
	{handler: DeleteCharacterInventory, body: BodyInventory{}, response: db.Character{}},
	{handler: PutCharacterCurrency, body: BodyCurrency{}, response: db.Character{}},
	{handler: GetCharacterStream, stream: true},

	{handler: GetVehicles, query: []string{"owner_id"}, response: []db.Vehicle{}, with: true},
	{handler: PostVehicle, body: BodyVehicle{}, response: db.Vehicle{}},
	{handler: GetVehicle, response: db.Vehicle{}, with: true},
	{handler: PutVehicle, body: BodyVehicle{}, response: db.Vehicle{}},
	{handler: DeleteVehicle},
	{handler: GetVehicleStream, stream: true},

	{handler: GetMonsters, query: []string{"owner_id"}, response: []db.Monster{}, with: true},
	{handler: PostMonster, body: BodyMonster{}, response: db.Monster{}},
	{handler: GetMonster, response: db.Monster{}, with: true},
	{handler: PutMonster, body: BodyMonster{}, response: db.Monster{}},
	{handler: DeleteMonster},

	{handler: GetSpells, query: []string{"owner_id", "user_id", "homebrew"}, response: []db.Spell{}, with: true},
	{handler: PostSpell, body: BodySpell{}, response: db.Spell{}},
	{handler: GetSpell, response: db.Spell{}, with: true},
	{handler: PutSpell, body: BodySpell{}, response: db.Spell{}},
	{handler: DeleteSpell},

	{handler: GetSongs, query: []string{"owner_id"}, response: []db.Song{}, with: true},
	{handler: PostSong, body: BodySong{}, response: db.Song{}},
	{handler: GetSong, response: db.Song{}, with: true},
	{handler: PutSong, body: BodySong{}, response: db.Song{}},
	{handler: DeleteSong},

	{handler: GetCampaigns, response: []db.Campaign{}, with: true},
	{handler: PostCampaign, body: BodyCampaign{}, response: db.Campaign{}},
	{handler: GetCampaign, response: db.Campaign{}, with: true},
	{handler: PutCampaign, body: BodyCampaign{}, response: db.Campaign{}},
	{handler: DeleteCampaign},
	{handler: PostCampaignPlayer, body: BodyPlayer{}, response: db.Profile{}},
	{handler: DeleteCampaignPlayer},
	{handler: GetCampaignCharacters, response: []db.Character{}, with: true},
	{handler: PostCampaignCharacter, status: http.StatusOK},
	{handler: DeleteCampaignCharacter},
	{handler: GetCampaignStream, stream: true},
	{handler: GetMaps, response: []db.CampaignMap{}, with: true},
	{handler: PostMap, body: BodyMap{}, response: db.CampaignMap{}},
	{handler: PutMap, body: BodyMap{}, response: db.CampaignMap{}},
	{handler: DeleteMap},
	{handler: GetCampaignMapMarks, response: []db.CampaignMap{}, with: true},
	{handler: PostCampaignMapMark, body: BodyMark{}, response: db.CampaignMap{}},
	{handler: GetCampaignMapMark, response: db.CampaignMap{}, with: true},
	{handler: PutCampaignMapMark, body: BodyMark{}, response: db.CampaignMap{}},
	{handler: DeleteCampaignMapMark},
	{handler: GetEncounters, response: []db.Encounter{}, with: true},
	{handler: PostEncounter, body: BodyEncounter{}, response: db.Encounter{}},
	{handler: GetEncounter, response: db.Encounter{}, with: true},
	{handler: PutEncounter, body: BodyEncounter{}, response: db.Encounter{}},
	{handler: DeleteEncounter},
	{handler: GetChatEntries, response: []db.ChatEntry{}, with: true},
	{handler: PostChatEntry, body: BodyChatEntry{}, response: db.ChatEntry{}},
	{handler: PutChatEntry, body: BodyChatEntry{}, response: db.ChatEntry{}},
	{handler: DeleteChatEntry},
	{handler: GetStash, response: db.Stash{}, with: true},
	{handler: PutStash, body: BodyStash{}, response: db.Stash{}},
	{handler: PostStashTake, body: BodyStashMove{}, response: db.Stash{}, status: http.StatusOK},
	{handler: PostStashGive, body: BodyStashMove{}, response: db.Stash{}, status: http.StatusOK},
	{handler: PostStashItem, body: BodyStashItem{}, response: db.Stash{}, status: http.StatusOK},
	{handler: DeleteStashItem, body: BodyStashItem{}, response: db.Stash{}},
	{handler: PutStashCoin, body: BodyStashCoin{}, response: db.Stash{}},
	{handler: GetCampaignGuards, response: []db.Guard{}},
	{handler: PostCampaignGuard, body: BodyGuard{}, response: db.Guard{}},

	{handler: GetResources, query: []string{"kind", "reach", "owner_id", "user_id"}, response: []db.Resource{}, with: true, record: true},
	{handler: PostResource, body: map[string]any{}, response: db.Resource{}, record: true},
	{handler: GetResource, response: db.Resource{}, with: true, record: true},
	{handler: PutResource, body: map[string]any{}, response: db.Resource{}, record: true},
	{handler: DeleteResource},
	{handler: GetResourceStream, stream: true},
	{handler: GetResourceUpdates, query: []string{"after"}, response: []db.ResourceUpdate{}},
	{handler: PostResourceUpdate, body: BodyUpdate{}, response: db.ResourceUpdate{}},
	{handler: PutResourceUpdates, body: BodyUpdate{}, response: db.ResourceUpdate{}},
	{handler: DeleteResourceUpdates},
	{handler: PostResourceHidden, body: BodyHidden{}, response: db.Hidden{}},
	{handler: GetResourceHidden, response: db.Hidden{}},
	{handler: PutResourceHidden, body: BodyHidden{}, response: db.Hidden{}},
	{handler: DeleteResourceHidden},

	{handler: GetAssets, query: []string{"mime_type", "q", "type", "exclude_types", "exclude_object_types", "reserved", "tag", "tag_id", "parent_id", "offset", "limit", "column", "order"}, response: []db.Asset{}, with: true},
	{handler: PostAsset, body: BodyAsset{}, response: db.Asset{}, form: struct {
		Name        string               `json:"name"`
		MimeType    string               `json:"mime_type"`
		Description string               `json:"description,omitempty"`
		Index       int                  `json:"index,omitempty"`
		Type        string               `json:"type,omitempty"`
		ParentID    uuid.UUID            `json:"parent_id,omitempty"`
		OwnerID     uuid.UUID            `json:"owner_id,omitempty"`
		File        multipart.FileHeader `json:"file"`
	}{}},
	{handler: GetObjectAssets, query: []string{"object_type", "object_id"}, response: []db.ObjectAsset{}},
	{handler: GetAsset, response: db.Asset{}, with: true},
	{handler: PostAssetUpload, response: db.Asset{}, form: struct {
		File multipart.FileHeader `json:"file"`
	}{}, status: http.StatusOK},
	{handler: PutAsset, body: BodyAsset{}, response: db.Asset{}},
	{handler: DeleteAsset, response: db.Asset{}},
	{handler: GetAssetData, blob: true},
	{handler: PostObjectAsset, body: BodyObjectAsset{}, response: db.ObjectAsset{}},
	{handler: PutObjectAsset, body: BodyObjectAsset{}, response: db.ObjectAsset{}},
	{handler: DeleteObjectAsset, response: db.ObjectAsset{}},

	{handler: GetFiles, query: []string{"parent_id"}, response: []db.Asset{}, with: true},
	{handler: GetFile, response: db.Asset{}, with: true},
	{handler: PostAssetMove, body: BodyAssetMove{}, response: map[string]string{}, status: http.StatusOK},

	{handler: GetTags, query: []string{"object_type", "object_id", "q", "offset", "limit"}, response: []db.Tag{}, with: true},
	{handler: PostTag, body: BodyTag{}, response: db.Tag{}},
	{handler: GetTag, response: db.Tag{}, with: true},
	{handler: PutTag, body: BodyTag{}, response: db.Tag{}},
	{handler: DeleteTag, response: db.Tag{}},
	{handler: PostTagObject, body: BodyTagObject{}, response: db.TagObject{}},
	{handler: DeleteTagObject, query: []string{"object_type", "object_id"}, response: db.TagObject{}},

	{handler: PostAI, body: map[string]any{}, response: map[string]any{}, bare: true},

	{handler: GetCatalogEntries, query: []string{"digest"}, response: []db.CatalogEntry{}, with: true, record: true},
	{handler: GetCatalogEntry, response: db.CatalogEntry{}, with: true, record: true},
	{handler: PutCatalogEntry, body: map[string]any{}, response: db.CatalogEntry{}, record: true},

	{handler: GetSearch, body: BodySearch{}, response: []ResponseSearch{}, status: http.StatusOK},

	{handler: PostClaim, body: BodyClaim{}, response: sdb.Claim{}},
	{handler: GetClaim, response: sdb.Claim{}},
	{handler: PostClaimUser, body: BodyClaimUser{}},
	{handler: DeleteClaimUser},
	{handler: PostClaimObject, body: BodyClaimObject{}},
	{handler: DeleteClaimObject, query: []string{"object_type"}},
	{handler: GetObjectClaims, response: []sdb.Claim{}},
}

type specSchemas struct {
	schemas map[string]any
	types   map[string]reflect.Type
	bodies  map[reflect.Type]bool
	records map[string]bool
	err     error
}

var (
	specUUID      = reflect.TypeFor[uuid.UUID]()
	specTime      = reflect.TypeFor[time.Time]()
	specNullTime  = reflect.TypeFor[bun.NullTime]()
	specRaw       = reflect.TypeFor[json.RawMessage]()
	specMarshaler = reflect.TypeFor[json.Marshaler]()
	specText      = reflect.TypeFor[encoding.TextMarshaler]()
	specFile      = reflect.TypeFor[multipart.FileHeader]()
)

func getSpecRef(name string) map[string]any {
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

func (s *specSchemas) getSchema(t reflect.Type, body bool) map[string]any {
	switch {
	case t == specUUID:
		return map[string]any{"type": "string", "format": "uuid"}
	case t == specTime:
		return map[string]any{"type": "string", "format": "date-time"}
	case t == specNullTime:
		return map[string]any{"type": "string", "format": "date-time", "nullable": true}
	case t == specRaw:
		return map[string]any{}
	case t == specFile:
		return map[string]any{"type": "string", "format": "binary"}
	}
	if t.Kind() == reflect.Pointer {
		inner := s.getSchema(t.Elem(), body)
		if _, ok := inner["$ref"]; ok {
			return map[string]any{"allOf": []any{inner}, "nullable": true}
		}
		inner["nullable"] = true
		return inner
	}
	if t.Implements(specMarshaler) || reflect.PointerTo(t).Implements(specMarshaler) {
		return map[string]any{}
	}
	if t.Implements(specText) || reflect.PointerTo(t).Implements(specText) {
		return map[string]any{"type": "string"}
	}
	switch t.Kind() {
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{"type": "array", "items": s.getSchema(t.Elem(), body)}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": s.getSchema(t.Elem(), body)}
	case reflect.Struct:
		if t.Name() == "" {
			return s.getObject(t, body)
		}
		return getSpecRef(s.putComponent(t, body))
	}
	return map[string]any{}
}

func (s *specSchemas) putComponent(t reflect.Type, body bool) string {
	name := t.Name()
	if held, ok := s.types[name]; ok {
		if held != t && s.err == nil {
			s.err = fmt.Errorf("two types answer as %s: %s and %s", name, held, t)
		}
		if body && !s.bodies[t] {
			s.bodies[t] = true
			if object, ok := s.schemas[name].(map[string]any); ok {
				delete(object, "required")
			}
		}
		return name
	}
	s.types[name] = t
	s.bodies[t] = body
	s.schemas[name] = map[string]any{}
	object := s.getObject(t, body)
	properties, _ := object["properties"].(map[string]any)
	if _, ok := properties["id"]; ok && !body {
		object["x-entity"] = map[string]any{"key": []string{"id"}}
	}
	if s.records[name] {
		object["additionalProperties"] = true
	}
	if name == reflect.TypeFor[respond.ReturnObject]().Name() {
		object["x-envelope"] = map[string]any{"payload": "data", "error": "error"}
	}
	s.schemas[name] = object
	return name
}

func (s *specSchemas) getObject(t reflect.Type, body bool) map[string]any {
	properties := map[string]any{}
	required := make([]string, 0)
	s.putFields(t, body, properties, &required)
	object := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		sort.Strings(required)
		object["required"] = required
	}
	return object
}

func (s *specSchemas) putFields(t reflect.Type, body bool, properties map[string]any, required *[]string) {
	for i := range t.NumField() {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if field.Anonymous && name == "" {
			inner := field.Type
			if inner.Kind() == reflect.Pointer {
				inner = inner.Elem()
			}
			if inner.Kind() == reflect.Struct {
				s.putFields(inner, body, properties, required)
				continue
			}
		}
		if !field.IsExported() {
			continue
		}
		if name == "" {
			name = field.Name
		}
		properties[name] = s.getSchema(field.Type, body)
		omitted := strings.Contains(options, "omitempty") || strings.Contains(options, "omitzero")
		if !body && !omitted && field.Type.Kind() != reflect.Pointer {
			*required = append(*required, name)
		}
	}
}

func getSpecPath(path string) (string, []string) {
	parts := strings.Split(path, "/")
	params := make([]string, 0)
	for i, part := range parts {
		if part == "*" {
			part = ":path"
		}
		if name, ok := strings.CutPrefix(part, ":"); ok {
			parts[i] = "{" + name + "}"
			params = append(params, name)
		}
	}
	return strings.Join(parts, "/"), params
}

func getSpecParameter(name, in string, required bool, schema map[string]any) map[string]any {
	return map[string]any{"name": name, "in": in, "required": required, "schema": schema}
}

func (s *specSchemas) getEnvelope(payload map[string]any) map[string]any {
	envelope := getSpecRef(s.putComponent(reflect.TypeFor[respond.ReturnObject](), false))
	if payload == nil {
		return envelope
	}
	return map[string]any{"allOf": []any{envelope, map[string]any{"type": "object", "properties": map[string]any{"data": payload}, "required": []string{"data"}}}}
}

func (s *specSchemas) getOperation(route echo.RouteInfo, op specOperation, verb string) (string, map[string]any) {
	path, params := getSpecPath(route.Path)
	id := op.handler
	operationID := getSpecHandler(echo.HandlerName(id))
	if route.Method != verb {
		operationID += "_" + strings.ToLower(route.Method)
	}
	segments := strings.Split(strings.TrimPrefix(route.Path, "/api/"), "/")
	operation := map[string]any{"operationId": operationID, "tags": []string{segments[0]}}
	parameters := make([]any, 0)
	for _, name := range params {
		schema := map[string]any{"type": "string", "format": "uuid"}
		if specStringParams[name] {
			schema = map[string]any{"type": "string"}
		}
		parameters = append(parameters, getSpecParameter(name, "path", true, schema))
	}
	for _, name := range op.query {
		parameters = append(parameters, getSpecParameter(name, "query", false, map[string]any{"type": "string"}))
	}
	read := route.Method == http.MethodGet || route.Method == http.MethodHead
	if op.body != nil && read {
		t := reflect.TypeOf(op.body)
		if t.Kind() == reflect.Struct {
			for i := range t.NumField() {
				if name := t.Field(i).Tag.Get("query"); name != "" {
					parameters = append(parameters, getSpecParameter(name, "query", false, s.getSchema(t.Field(i).Type, true)))
				}
			}
		}
	}
	if op.with {
		parameters = append(parameters, getSpecParameter("with", "query", false, map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []string{"access"}}}))
		operation["x-expansions"] = map[string]any{"param": "with", "tokens": map[string]any{"access": []string{"access"}}}
	}
	if len(parameters) > 0 {
		operation["parameters"] = parameters
	}
	content := map[string]any{}
	if op.body != nil && !read {
		content[echo.MIMEApplicationJSON] = map[string]any{"schema": s.getSchema(reflect.TypeOf(op.body), true)}
	}
	if op.form != nil {
		content[echo.MIMEMultipartForm] = map[string]any{"schema": s.getSchema(reflect.TypeOf(op.form), false)}
	}
	if len(content) > 0 {
		operation["requestBody"] = map[string]any{"content": content}
	}
	status := op.status
	if status == 0 {
		status = specStatus[route.Method]
	}
	if status == 0 {
		status = http.StatusOK
	}
	var answer map[string]any
	switch {
	case op.stream:
		answer = map[string]any{"text/event-stream": map[string]any{"schema": s.getObject(reflect.TypeFor[broker.Event](), false)}}
	case op.blob:
		answer = map[string]any{"application/octet-stream": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}}}
	case op.bare:
		answer = map[string]any{echo.MIMEApplicationJSON: map[string]any{"schema": s.getSchema(reflect.TypeOf(op.response), false)}}
	default:
		var payload map[string]any
		if op.response != nil {
			payload = s.getSchema(reflect.TypeOf(op.response), false)
		}
		answer = map[string]any{echo.MIMEApplicationJSON: map[string]any{"schema": s.getEnvelope(payload)}}
	}
	responses := map[string]any{fmt.Sprint(status): map[string]any{"description": http.StatusText(status), "content": answer}}
	refused := map[string]any{"description": "Error", "content": map[string]any{echo.MIMEApplicationJSON: map[string]any{"schema": s.getEnvelope(nil)}}}
	switch {
	case op.bare:
	case op.stream || op.blob:
		responses["4XX"] = refused
		responses[fmt.Sprint(http.StatusInternalServerError)] = refused
	default:
		responses["default"] = refused
	}
	operation["responses"] = responses
	return path, operation
}

func getSpecHandler(name string) string {
	return name[strings.LastIndex(name, ".")+1:]
}

func getSpecVerb(name string) string {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if strings.HasPrefix(name, method[:1]+strings.ToLower(method[1:])) {
			return method
		}
	}
	return ""
}

func GetSpecDocument(routes echo.Routes) (map[string]any, error) {
	operations := map[string]specOperation{}
	for _, op := range specOperations {
		operations[echo.HandlerName(op.handler)] = op
	}
	s := &specSchemas{schemas: map[string]any{}, types: map[string]reflect.Type{}, bodies: map[reflect.Type]bool{}, records: map[string]bool{}}
	for _, op := range specOperations {
		if op.record && op.response != nil {
			t := reflect.TypeOf(op.response)
			if t.Kind() == reflect.Slice {
				t = t.Elem()
			}
			s.records[t.Name()] = true
		}
	}
	sorted := routes.Clone()
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Path != sorted[j].Path {
			return sorted[i].Path < sorted[j].Path
		}
		return sorted[i].Method < sorted[j].Method
	})
	paths := map[string]any{}
	for _, route := range sorted {
		op, ok := operations[route.Name]
		if !ok || !specMethods[route.Method] {
			continue
		}
		path, operation := s.getOperation(route, op, getSpecVerb(getSpecHandler(route.Name)))
		item, _ := paths[path].(map[string]any)
		if item == nil {
			item = map[string]any{}
			paths[path] = item
		}
		item[strings.ToLower(route.Method)] = operation
	}
	if s.err != nil {
		return nil, s.err
	}
	return map[string]any{
		"openapi":    "3.0.3",
		"info":       map[string]any{"title": "Quillborne", "version": version.Version},
		"paths":      paths,
		"components": map[string]any{"schemas": s.schemas},
	}, nil
}

func GetSpec(ctx *echo.Context) error {
	document, err := GetSpecDocument(ctx.Echo().Router().Routes())
	if err != nil {
		ctx.Logger().Error(fmt.Sprintf("GetSpec: %v", err))
		return respond.ErrorInternal(ctx)
	}
	return ctx.JSON(http.StatusOK, document)
}

func init() {
	specOperations = append(specOperations, specOperation{handler: GetSpec, response: map[string]any{}, bare: true})
}
