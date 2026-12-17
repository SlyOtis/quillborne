package db

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

const (
	OBJECT_TYPE_PROFILE       = "public.profile"
	OBJECT_TYPE_CAMPAIGN      = "public.campaign"
	OBJECT_TYPE_CAMPAIGN_MAP  = "public.campaign_map"
	OBJECT_TYPE_ENCOUNTER     = "public.encounter"
	OBJECT_TYPE_CHAT_ENTRY    = "public.chat_entry"
	OBJECT_TYPE_SONG          = "public.song"
	OBJECT_TYPE_CHARACTER     = "public.character"
	OBJECT_TYPE_RESOURCE      = "public.resource"
	OBJECT_TYPE_ASSET         = "public.asset"
	OBJECT_TYPE_OBJECT_ASSET  = "public.object_asset"
	OBJECT_TYPE_TAG           = "public.tag"
	OBJECT_TYPE_TAG_OBJECT    = "public.tag_object"
	OBJECT_TYPE_CATALOG_ENTRY = "public.catalog_entry"
	OBJECT_TYPE_VEHICLE       = "public.vehicle"
	OBJECT_TYPE_MONSTER       = "public.monster"
	OBJECT_TYPE_SPELL         = "public.spell"
	OBJECT_TYPE_STASH         = "public.stash"
)

const (
	MIME_TYPE_FOLDER   = "inode/directory"
	MIME_TYPE_DOCUMENT = "application/vnd.mar.document+json"
)

const (
	MAP_TOOL_ADD    = "write"
	MAP_TOOL_PINS   = "write"
	MAP_TOOL_LAYERS = "write"
	MAP_TOOL_REVEAL = "write"
	MAP_TOOL_PLAN   = "write"
	MAP_TOOL_DELETE = "owner"
)

const (
	CAMPAIGN_MAP_KIND_MAP  = "map"
	CAMPAIGN_MAP_KIND_PIN  = "pin"
	CAMPAIGN_MAP_KIND_AREA = "area"
)

type Profile struct {
	bun.BaseModel `json:"-" bun:"table:profile"`

	ID          uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"-"`
	UserID      uuid.UUID        `bun:"user_id" json:"user_id"`
	Email       string           `bun:"email" json:"email"`
	DisplayName string           `bun:"display_name" json:"display_name"`
	Description string           `bun:"description" json:"description"`
	PhotoURL    string           `bun:"photo_url" json:"photo_url"`
	Preferences json.RawMessage  `bun:"preferences,type:jsonb" json:"preferences"`
	Friends     []uuid.UUID      `bun:"friends,array" json:"friends"`
	KeyClaimID  *uuid.UUID       `bun:"key_claim_id" json:"-"`
	OwnerID     uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy   *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt   time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt   time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt   bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access      *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Campaign struct {
	bun.BaseModel `json:"-" bun:"table:campaign"`

	ID           uuid.UUID        `bun:"id,pk" json:"id"`
	DmID         uuid.UUID        `bun:"-" json:"dm_id"`
	Name         string           `bun:"-" json:"name"`
	Description  string           `bun:"-" json:"description"`
	IsActive     bool             `bun:"is_active" json:"is_active"`
	Settings     json.RawMessage  `bun:"settings,type:jsonb" json:"settings"`
	PlayerIDs    []uuid.UUID      `bun:"-" json:"player_ids"`
	CharacterIDs []uuid.UUID      `bun:"-" json:"character_ids"`
	OwnerID      uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy    *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt    time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt    time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt    bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access       *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type CampaignMap struct {
	bun.BaseModel `json:"-" bun:"table:campaign_map"`

	ID          uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	Kind        string           `bun:"kind" json:"kind"`
	UserID      uuid.UUID        `bun:"user_id" json:"user_id"`
	Title       string           `bun:"title" json:"title"`
	ImageURL    string           `bun:"image_url" json:"image_url"`
	Layers      json.RawMessage  `bun:"layers,type:jsonb" json:"layers"`
	Markers     json.RawMessage  `bun:"markers,type:jsonb" json:"markers"`
	IsVisible   bool             `bun:"is_visible" json:"is_visible"`
	MinZoom     float64          `bun:"min_zoom" json:"min_zoom"`
	MaxZoom     float64          `bun:"max_zoom" json:"max_zoom"`
	Plan        json.RawMessage  `bun:"plan,type:jsonb,nullzero" json:"plan"`
	Fields      json.RawMessage  `bun:"fields,type:jsonb" json:"fields"`
	Unit        string           `bun:"unit" json:"unit"`
	UnitPerPx   float64          `bun:"unit_per_px" json:"unit_per_px"`
	Grid        float64          `bun:"grid" json:"grid"`
	ParentMapID *uuid.UUID       `bun:"-" json:"parent_map_id,omitempty"`
	Guard       *Guard           `bun:"-" json:"guard,omitempty"`
	OwnerID     uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	ParentID    uuid.UUID        `bun:"sa_parent_id" json:"-"`
	RootID      uuid.UUID        `bun:"sa_root_id" json:"-"`
	CreatedBy   *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt   time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt   time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt   bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access      *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Share struct {
	ShareUsers     []uuid.UUID `bun:"share_users,array" json:"share_users"`
	ShareCampaigns []uuid.UUID `bun:"share_campaigns,array" json:"share_campaigns"`
	ReaderClaimID  *uuid.UUID  `bun:"reader_claim_id" json:"-"`
}

type Encounter struct {
	bun.BaseModel `json:"-" bun:"table:encounter"`

	ID         uuid.UUID       `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID       `bun:"user_id" json:"user_id"`
	Title      string          `bun:"title" json:"title"`
	Combatants json.RawMessage `bun:"combatants,type:jsonb" json:"combatants"`
	Round      int             `bun:"round" json:"round"`
	Turn       int             `bun:"turn" json:"turn"`
	IsActive   bool            `bun:"is_active" json:"is_active"`
	Share      `tstype:",extends"`
	OwnerID    uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy  *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt  time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt  time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt  bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access     *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Vehicle struct {
	bun.BaseModel `json:"-" bun:"table:vehicle"`

	ID              uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID        `bun:"user_id" json:"user_id"`
	Name            string           `bun:"name" json:"name"`
	System          string           `bun:"system" json:"system"`
	Template        string           `bun:"template" json:"template"`
	TemplateVersion int              `bun:"template_version" json:"template_version"`
	Layout          string           `bun:"layout" json:"layout"`
	Components      json.RawMessage  `bun:"components,type:jsonb" json:"components"`
	States          json.RawMessage  `bun:"states,type:jsonb" json:"states"`
	Stats           json.RawMessage  `bun:"stats,type:jsonb" json:"stats"`
	Rulings         json.RawMessage  `bun:"rulings,type:jsonb" json:"rulings"`
	Overlay         json.RawMessage  `bun:"overlay,type:jsonb" json:"overlay"`
	Crew            json.RawMessage  `bun:"crew,type:jsonb" json:"crew"`
	Revision        int              `bun:"revision" json:"revision"`
	History         json.RawMessage  `bun:"history,type:jsonb" json:"history"`
	CrewClaimID     *uuid.UUID       `bun:"crew_claim_id" json:"-"`
	OwnerID         uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy       *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt       time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt       time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt       bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access          *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Monster struct {
	bun.BaseModel `json:"-" bun:"table:monster"`

	ID          uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID        `bun:"user_id" json:"user_id"`
	IsPublic    bool             `bun:"is_public" json:"is_public"`
	System      string           `bun:"system" json:"system"`
	Name        string           `bun:"name" json:"name"`
	Size        string           `bun:"size" json:"size"`
	Type        string           `bun:"type" json:"type"`
	Alignment   string           `bun:"alignment" json:"alignment"`
	Challenge   float64          `bun:"challenge" json:"challenge"`
	Stats       json.RawMessage  `bun:"stats,type:jsonb" json:"stats"`
	Description string           `bun:"description" json:"description"`
	Image       string           `bun:"image" json:"image"`
	OwnerID     uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy   *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt   time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt   time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt   bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access      *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Spell struct {
	bun.BaseModel `json:"-" bun:"table:spell"`

	ID              uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID        `bun:"user_id" json:"user_id"`
	IsPublic        bool             `bun:"is_public" json:"is_public"`
	Name            string           `bun:"name" json:"name"`
	Level           int              `bun:"level" json:"level"`
	CastingTime     string           `bun:"casting_time" json:"casting_time"`
	RangeArea       string           `bun:"range_area" json:"range_area"`
	Components      []string         `bun:"components,array" json:"components"`
	Material        string           `bun:"material" json:"material"`
	Duration        string           `bun:"duration" json:"duration"`
	IsConcentration bool             `bun:"is_concentration" json:"is_concentration"`
	IsRitual        bool             `bun:"is_ritual" json:"is_ritual"`
	IsHomebrew      bool             `bun:"is_homebrew" json:"is_homebrew"`
	School          string           `bun:"school" json:"school"`
	AttackSave      string           `bun:"attack_save" json:"attack_save"`
	DamageEffect    string           `bun:"damage_effect" json:"damage_effect"`
	Description     string           `bun:"description" json:"description"`
	HigherLevels    string           `bun:"higher_levels" json:"higher_levels"`
	Tags            []string         `bun:"tags,array" json:"tags"`
	Classes         []string         `bun:"classes,array" json:"classes"`
	Source          string           `bun:"source" json:"source"`
	SourcePage      int              `bun:"source_page" json:"source_page"`
	SourceURL       string           `bun:"source_url" json:"source_url"`
	OwnerID         uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy       *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt       time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt       time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt       bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access          *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type ChatEntry struct {
	bun.BaseModel `json:"-" bun:"table:chat_entry"`

	ID         uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	AuthorID   uuid.UUID        `bun:"author_id" json:"author_id"`
	AuthorName string           `bun:"author_name" json:"author_name"`
	Kind       string           `bun:"kind" json:"kind"`
	Body       string           `bun:"body" json:"body"`
	Query      string           `bun:"query" json:"query"`
	IsHidden   bool             `bun:"is_hidden" json:"is_hidden"`
	CardKind   string           `bun:"card_kind" json:"card_kind"`
	RollKind   string           `bun:"roll_kind" json:"roll_kind"`
	Formula    string           `bun:"formula" json:"formula"`
	Dice       json.RawMessage  `bun:"dice,type:jsonb" json:"dice"`
	Roll       float64          `bun:"roll" json:"roll"`
	Total      float64          `bun:"total" json:"total"`
	OwnerID    uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy  *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt  time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt  time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt  bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access     *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Song struct {
	bun.BaseModel `json:"-" bun:"table:song"`

	ID        uuid.UUID `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `bun:"user_id" json:"user_id"`
	Title     string    `bun:"title" json:"title"`
	Address   string    `bun:"address" json:"address"`
	Duration  float64   `bun:"duration" json:"duration"`
	Share     `tstype:",extends"`
	OwnerID   uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access    *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Character struct {
	bun.BaseModel `json:"-" bun:"table:character"`

	ID           uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID        `bun:"user_id" json:"user_id"`
	Name         string           `bun:"name" json:"name"`
	Description  string           `bun:"description" json:"description"`
	Sheet        json.RawMessage  `bun:"sheet,type:jsonb" json:"character"`
	Metadata     json.RawMessage  `bun:"metadata,type:jsonb" json:"metadata"`
	Sources      json.RawMessage  `bun:"sources,type:jsonb" json:"-"`
	IsPublic     bool             `bun:"is_public" json:"-"`
	LastPlayedAt *time.Time       `bun:"last_played_at" json:"-"`
	Revision     int              `bun:"revision" json:"revision"`
	OwnerID      uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy    *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt    time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"-"`
	UpdatedAt    time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"-"`
	DeletedAt    bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access       *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Stash struct {
	bun.BaseModel `json:"-" bun:"table:stash"`

	ID        uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	Items     json.RawMessage  `bun:"items,type:jsonb" json:"items"`
	Coin      json.RawMessage  `bun:"coin,type:jsonb" json:"coin"`
	Revision  int              `bun:"revision" json:"revision"`
	OwnerID   uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access    *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type Resource struct {
	bun.BaseModel `json:"-" bun:"table:resource"`

	ID          uuid.UUID       `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	Kind        string          `bun:"kind" json:"kind"`
	UserID      uuid.UUID       `bun:"user_id" json:"user_id"`
	Name        string          `bun:"name" json:"name"`
	Description string          `bun:"description" json:"description"`
	Fields      json.RawMessage `bun:"fields,type:jsonb" json:"-"`
	Share       `tstype:",extends"`
	OwnerID     uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	ParentID    uuid.UUID        `bun:"sa_parent_id" json:"-"`
	RootID      uuid.UUID        `bun:"sa_root_id" json:"-"`
	CreatedBy   *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt   time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt   time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt   bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access      *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

const RESOURCE_KIND_HIDDEN = "hidden"

type Guard struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	UserIDs     []uuid.UUID `json:"user_ids"`
}

type Hidden struct {
	ID      uuid.UUID       `json:"id"`
	PageID  uuid.UUID       `json:"page_id"`
	Block   string          `json:"block"`
	Content json.RawMessage `json:"content"`
	Guard   *Guard          `json:"guard"`
}

type ResourceUpdate struct {
	bun.BaseModel `json:"-" bun:"table:resource_update"`

	ID         uuid.UUID `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	ResourceID uuid.UUID `bun:"resource_id" json:"resource_id"`
	AuthorID   uuid.UUID `bun:"author_id" json:"by"`
	Body       string    `bun:"body" json:"body"`
	CreatedAt  time.Time `bun:"created_at,nullzero,default:now()" json:"at"`
}

type Asset struct {
	bun.BaseModel `json:"-" bun:"table:asset"`

	ID               uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	ObjectID         *uuid.UUID       `bun:"object_id,nullzero" json:"object_id"`
	ObjectType       *string          `bun:"object_type,nullzero" json:"object_type"`
	Document         json.RawMessage  `bun:"document,type:jsonb,nullzero" json:"document"`
	YjsState         []byte           `bun:"yjs_state,type:bytea,nullzero" json:"-"`
	Name             string           `bun:"name" json:"name"`
	Description      *string          `bun:"description,nullzero" json:"description"`
	MimeType         string           `bun:"mime_type,nullzero" json:"mime_type"`
	BlobURL          *string          `bun:"blob_url,nullzero" json:"blob_url"`
	Path             string           `bun:"path,nullzero" json:"path"`
	ParentID         uuid.UUID        `bun:"sa_parent_id,nullzero" json:"parent_id"`
	RootID           uuid.UUID        `bun:"sa_root_id,nullzero" json:"root_id"`
	Index            int              `bun:"index" json:"index"`
	SizeBytes        *int64           `bun:"size_bytes,nullzero" json:"size_bytes"`
	Etag             *string          `bun:"etag,nullzero" json:"etag"`
	Type             *string          `bun:"type,nullzero" json:"type"`
	UploadedBy       uuid.UUID        `bun:"uploaded_by" json:"uploaded_by"`
	Reserved         bool             `bun:"reserved" json:"reserved"`
	Slug             *string          `bun:"slug,nullzero" json:"slug"`
	BannerID         *uuid.UUID       `bun:"banner_id,nullzero" json:"banner_id"`
	Icon             *string          `bun:"icon,nullzero" json:"icon"`
	Properties       json.RawMessage  `bun:"properties,type:jsonb,nullzero" json:"properties"`
	BannerProperties json.RawMessage  `bun:"banner_properties,scanonly,nullzero" json:"banner_properties,omitempty"`
	Tags             []Tag            `bun:"m2m:tag_object,join:Asset=Tag" json:"tags,omitempty"`
	OwnerID          uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy        *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt        time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt        time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt        bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access           *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type ObjectAsset struct {
	bun.BaseModel `json:"-" bun:"table:object_asset"`

	ID         uuid.UUID       `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	ObjectType string          `bun:"object_type" json:"object_type"`
	ObjectID   uuid.UUID       `bun:"object_id" json:"object_id"`
	AssetID    uuid.UUID       `bun:"asset_id" json:"asset_id"`
	Asset      *Asset          `bun:"rel:belongs-to,join:asset_id=id" json:"asset,omitempty"`
	Properties json.RawMessage `bun:"properties,type:jsonb,nullzero" json:"properties"`
	OwnerID    uuid.UUID       `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy  *uuid.UUID      `bun:"sa_created_by" json:"-"`
	CreatedAt  time.Time       `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt  time.Time       `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt  bun.NullTime    `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
}

type Tag struct {
	bun.BaseModel `json:"-" bun:"table:tag"`

	ID        uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	Name      string           `bun:"name" json:"name"`
	ObjectIDs []uuid.UUID      `bun:"object_ids,array,scanonly" json:"object_ids,omitempty"`
	OwnerID   uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access    *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}

type TagObject struct {
	bun.BaseModel `json:"-" bun:"table:tag_object"`

	ID         uuid.UUID    `bun:"id,pk,default:gen_random_uuid()" json:"id"`
	TagID      uuid.UUID    `bun:"tag_id" json:"tag_id"`
	Tag        *Tag         `bun:"rel:belongs-to,join:tag_id=id" json:"tag,omitempty"`
	ObjectType string       `bun:"object_type" json:"object_type"`
	ObjectID   uuid.UUID    `bun:"object_id" json:"object_id"`
	Asset      *Asset       `bun:"rel:belongs-to,join:object_id=id" json:"asset,omitempty"`
	OwnerID    uuid.UUID    `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy  *uuid.UUID   `bun:"sa_created_by" json:"-"`
	CreatedAt  time.Time    `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt  time.Time    `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt  bun.NullTime `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
}

type CatalogEntry struct {
	bun.BaseModel `json:"-" bun:"table:catalog_entry"`

	ID          uuid.UUID        `bun:"id,pk,default:gen_random_uuid()" json:"-"`
	Kind        string           `bun:"kind" json:"kind"`
	UserID      uuid.UUID        `bun:"user_id" json:"user_id"`
	Slug        string           `bun:"slug" json:"id"`
	Name        string           `bun:"name" json:"name"`
	Description string           `bun:"description" json:"description"`
	Entry       json.RawMessage  `bun:"entry,type:jsonb" json:"-"`
	Digest      string           `bun:"digest" json:"digest"`
	OwnerID     uuid.UUID        `bun:"sa_owner_id" json:"owner_id"`
	CreatedBy   *uuid.UUID       `bun:"sa_created_by" json:"-"`
	CreatedAt   time.Time        `bun:"sa_created_at,nullzero,default:now()" json:"created_at"`
	UpdatedAt   time.Time        `bun:"sa_updated_at,nullzero,default:now()" json:"updated_at"`
	DeletedAt   bun.NullTime     `bun:"sa_deleted_at,soft_delete,nullzero" json:"-"`
	Access      *sdb.AccessClaim `bun:"embed:access_" json:"access,omitempty"`
}
