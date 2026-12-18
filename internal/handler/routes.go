package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func GetEcho(config echo.Config) *echo.Echo {
	config.Router = echo.NewRouter(echo.RouterConfig{UnescapePathParamValues: true, AllowOverwritingRoute: true})
	return echo.NewWithConfig(config)
}

func PutRoutes(api *echo.Group, userAuth echo.MiddlewareFunc) {
	stream := api.Group("/stream", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetStream},
		{Method: http.MethodPut, Path: "/:id/topic/:topic", Handler: PutStreamTopic},
		{Method: http.MethodDelete, Path: "/:id/topic/:topic", Handler: DeleteStreamTopic},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := stream.AddRoute(route); err != nil {
			panic(err)
		}
	}

	profile := api.Group("/profile", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetProfile},
		{Method: http.MethodPost, Path: "", Handler: PostProfile},
		{Method: http.MethodPut, Path: "", Handler: PutProfile},
		{Method: http.MethodGet, Path: "/stream", Handler: GetProfileStream},
		{Method: http.MethodGet, Path: "/list", Handler: GetProfiles},
		{Method: http.MethodGet, Path: "/details", Handler: GetProfileDetails},
		{Method: http.MethodPut, Path: "/details", Handler: PutProfileDetails},
		{Method: http.MethodPost, Path: "/friend", Handler: PostProfileFriend},
		{Method: http.MethodDelete, Path: "/friend/:user_id", Handler: DeleteProfileFriend},
		{Method: http.MethodGet, Path: "/:user_id", Handler: GetProfileUser},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := profile.AddRoute(route); err != nil {
			panic(err)
		}
	}

	character := api.Group("/character", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetCharacters},
		{Method: http.MethodPost, Path: "", Handler: PostCharacter},
		{Method: http.MethodGet, Path: "/:id", Handler: GetCharacter},
		{Method: http.MethodPut, Path: "/:id", Handler: PutCharacter},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteCharacter},
		{Method: http.MethodPut, Path: "/:id/played", Handler: PutCharacterPlayed},
		{Method: http.MethodGet, Path: "/:id/sources", Handler: GetCharacterSources},
		{Method: http.MethodPut, Path: "/:id/sources", Handler: PutCharacterSources},
		{Method: http.MethodPost, Path: "/:id/inventory", Handler: PostCharacterInventory},
		{Method: http.MethodPut, Path: "/:id/inventory/:item_id", Handler: PutCharacterInventory},
		{Method: http.MethodDelete, Path: "/:id/inventory/:item_id", Handler: DeleteCharacterInventory},
		{Method: http.MethodPut, Path: "/:id/currency", Handler: PutCharacterCurrency},
		{Method: http.MethodGet, Path: "/:id/stream", Handler: GetCharacterStream},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := character.AddRoute(route); err != nil {
			panic(err)
		}
	}

	vehicle := api.Group("/vehicle", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetVehicles},
		{Method: http.MethodPost, Path: "", Handler: PostVehicle},
		{Method: http.MethodGet, Path: "/:id", Handler: GetVehicle},
		{Method: http.MethodPut, Path: "/:id", Handler: PutVehicle},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteVehicle},
		{Method: http.MethodGet, Path: "/:id/stream", Handler: GetVehicleStream},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := vehicle.AddRoute(route); err != nil {
			panic(err)
		}
	}

	monster := api.Group("/monster", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetMonsters},
		{Method: http.MethodPost, Path: "", Handler: PostMonster},
		{Method: http.MethodGet, Path: "/:id", Handler: GetMonster},
		{Method: http.MethodPut, Path: "/:id", Handler: PutMonster},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteMonster},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := monster.AddRoute(route); err != nil {
			panic(err)
		}
	}

	spell := api.Group("/spell", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetSpells},
		{Method: http.MethodPost, Path: "", Handler: PostSpell},
		{Method: http.MethodGet, Path: "/:id", Handler: GetSpell},
		{Method: http.MethodPut, Path: "/:id", Handler: PutSpell},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteSpell},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := spell.AddRoute(route); err != nil {
			panic(err)
		}
	}

	song := api.Group("/song", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetSongs},
		{Method: http.MethodPost, Path: "", Handler: PostSong},
		{Method: http.MethodGet, Path: "/:id", Handler: GetSong},
		{Method: http.MethodPut, Path: "/:id", Handler: PutSong},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteSong},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := song.AddRoute(route); err != nil {
			panic(err)
		}
	}

	campaign := api.Group("/campaign", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetCampaigns},
		{Method: http.MethodPost, Path: "", Handler: PostCampaign},
		{Method: http.MethodGet, Path: "/:id", Handler: GetCampaign},
		{Method: http.MethodPut, Path: "/:id", Handler: PutCampaign},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteCampaign},
		{Method: http.MethodPost, Path: "/:id/player", Handler: PostCampaignPlayer},
		{Method: http.MethodDelete, Path: "/:id/player/:user_id", Handler: DeleteCampaignPlayer},
		{Method: http.MethodGet, Path: "/:id/character", Handler: GetCampaignCharacters},
		{Method: http.MethodPost, Path: "/:id/character/:character_id", Handler: PostCampaignCharacter},
		{Method: http.MethodDelete, Path: "/:id/character/:character_id", Handler: DeleteCampaignCharacter},
		{Method: http.MethodGet, Path: "/:id/stream", Handler: GetCampaignStream},
		{Method: http.MethodGet, Path: "/:id/map", Handler: GetMaps},
		{Method: http.MethodPost, Path: "/:id/map", Handler: PostMap},
		{Method: http.MethodPut, Path: "/:id/map/:map_id", Handler: PutMap},
		{Method: http.MethodDelete, Path: "/:id/map/:map_id", Handler: DeleteMap},
		{Method: http.MethodGet, Path: "/:id/map/:map_id/mark", Handler: GetCampaignMapMarks},
		{Method: http.MethodPost, Path: "/:id/map/:map_id/mark", Handler: PostCampaignMapMark},
		{Method: http.MethodGet, Path: "/:id/map/:map_id/mark/:mark_id", Handler: GetCampaignMapMark},
		{Method: http.MethodPut, Path: "/:id/map/:map_id/mark/:mark_id", Handler: PutCampaignMapMark},
		{Method: http.MethodDelete, Path: "/:id/map/:map_id/mark/:mark_id", Handler: DeleteCampaignMapMark},
		{Method: http.MethodGet, Path: "/:id/encounter", Handler: GetEncounters},
		{Method: http.MethodPost, Path: "/:id/encounter", Handler: PostEncounter},
		{Method: http.MethodGet, Path: "/:id/encounter/:encounter_id", Handler: GetEncounter},
		{Method: http.MethodPut, Path: "/:id/encounter/:encounter_id", Handler: PutEncounter},
		{Method: http.MethodDelete, Path: "/:id/encounter/:encounter_id", Handler: DeleteEncounter},
		{Method: http.MethodGet, Path: "/:id/chat", Handler: GetChatEntries},
		{Method: http.MethodPost, Path: "/:id/chat", Handler: PostChatEntry},
		{Method: http.MethodPut, Path: "/:id/chat/:entry_id", Handler: PutChatEntry},
		{Method: http.MethodDelete, Path: "/:id/chat/:entry_id", Handler: DeleteChatEntry},
		{Method: http.MethodGet, Path: "/:id/stash", Handler: GetStash},
		{Method: http.MethodPut, Path: "/:id/stash", Handler: PutStash},
		{Method: http.MethodPost, Path: "/:id/stash/take", Handler: PostStashTake},
		{Method: http.MethodPost, Path: "/:id/stash/give", Handler: PostStashGive},
		{Method: http.MethodPost, Path: "/:id/stash/items", Handler: PostStashItem},
		{Method: http.MethodDelete, Path: "/:id/stash/items/:item_id", Handler: DeleteStashItem},
		{Method: http.MethodPut, Path: "/:id/stash/coin", Handler: PutStashCoin},
		{Method: http.MethodGet, Path: "/:id/guard", Handler: GetCampaignGuards},
		{Method: http.MethodPost, Path: "/:id/guard", Handler: PostCampaignGuard},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := campaign.AddRoute(route); err != nil {
			panic(err)
		}
	}

	resource := api.Group("/resource", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetResources},
		{Method: http.MethodPost, Path: "", Handler: PostResource},
		{Method: http.MethodGet, Path: "/:id", Handler: GetResource},
		{Method: http.MethodPut, Path: "/:id", Handler: PutResource},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteResource},
		{Method: http.MethodGet, Path: "/:id/stream", Handler: GetResourceStream},
		{Method: http.MethodGet, Path: "/:id/update", Handler: GetResourceUpdates},
		{Method: http.MethodPost, Path: "/:id/update", Handler: PostResourceUpdate},
		{Method: http.MethodPut, Path: "/:id/update", Handler: PutResourceUpdates},
		{Method: http.MethodDelete, Path: "/:id/update", Handler: DeleteResourceUpdates},
		{Method: http.MethodPost, Path: "/:id/hidden", Handler: PostResourceHidden},
		{Method: http.MethodGet, Path: "/:id/hidden/:block", Handler: GetResourceHidden},
		{Method: http.MethodPut, Path: "/:id/hidden/:block", Handler: PutResourceHidden},
		{Method: http.MethodDelete, Path: "/:id/hidden/:block", Handler: DeleteResourceHidden},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := resource.AddRoute(route); err != nil {
			panic(err)
		}
	}

	asset := api.Group("/asset", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetAssets},
		{Method: http.MethodPost, Path: "", Handler: PostAsset},
		{Method: http.MethodGet, Path: "/object", Handler: GetObjectAssets},
		{Method: http.MethodGet, Path: "/:id", Handler: GetAsset},
		{Method: http.MethodPost, Path: "/:id", Handler: PostAssetUpload},
		{Method: http.MethodPut, Path: "/:id", Handler: PutAsset},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteAsset},
		{Method: http.MethodGet, Path: "/:id/data", Handler: GetAssetData},
		{Method: http.MethodHead, Path: "/:id/data", Handler: GetAssetData},
		{Method: http.MethodPost, Path: "/:id/object", Handler: PostObjectAsset},
		{Method: http.MethodPut, Path: "/:id/object", Handler: PutObjectAsset},
		{Method: http.MethodDelete, Path: "/:id/object/:object_id", Handler: DeleteObjectAsset},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := asset.AddRoute(route); err != nil {
			panic(err)
		}
	}

	file := api.Group("/file", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetFiles},
		{Method: http.MethodGet, Path: "/:id", Handler: GetFile},
		{Method: http.MethodPost, Path: "/move", Handler: PostAssetMove},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := file.AddRoute(route); err != nil {
			panic(err)
		}
	}

	tag := api.Group("/tag", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "", Handler: GetTags},
		{Method: http.MethodPost, Path: "", Handler: PostTag},
		{Method: http.MethodGet, Path: "/:id", Handler: GetTag},
		{Method: http.MethodPut, Path: "/:id", Handler: PutTag},
		{Method: http.MethodDelete, Path: "/:id", Handler: DeleteTag},
		{Method: http.MethodPost, Path: "/:id/object", Handler: PostTagObject},
		{Method: http.MethodDelete, Path: "/:id/object", Handler: DeleteTagObject},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := tag.AddRoute(route); err != nil {
			panic(err)
		}
	}

	ai := api.Group("/ai", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "/*", Handler: PostAI},
		{Method: http.MethodPost, Path: "/*", Handler: PostAI},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := ai.AddRoute(route); err != nil {
			panic(err)
		}
	}

	catalog := api.Group("/catalog", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "/:kind", Handler: GetCatalogEntries},
		{Method: http.MethodGet, Path: "/:kind/:slug", Handler: GetCatalogEntry},
		{Method: http.MethodPut, Path: "/:kind/:slug", Handler: PutCatalogEntry},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := catalog.AddRoute(route); err != nil {
			panic(err)
		}
	}

	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "/search", Handler: GetSearch, Middlewares: []echo.MiddlewareFunc{userAuth}},
		{Method: http.MethodPost, Path: "/search", Handler: GetSearch, Middlewares: []echo.MiddlewareFunc{userAuth}},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := api.AddRoute(route); err != nil {
			panic(err)
		}
	}

	claim := api.Group("/claim", userAuth)
	for _, route := range []echo.Route{
		{Method: http.MethodPost, Path: "", Handler: PostClaim},
		{Method: http.MethodGet, Path: "/:id", Handler: GetClaim},
		{Method: http.MethodPost, Path: "/:id/user", Handler: PostClaimUser},
		{Method: http.MethodDelete, Path: "/:id/user/:user_id", Handler: DeleteClaimUser},
		{Method: http.MethodPost, Path: "/:id/object", Handler: PostClaimObject},
		{Method: http.MethodDelete, Path: "/:id/object/:object_id", Handler: DeleteClaimObject},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := claim.AddRoute(route); err != nil {
			panic(err)
		}
	}

	for _, route := range []echo.Route{
		{Method: http.MethodGet, Path: "/:type/:id/claim", Handler: GetObjectClaims, Middlewares: []echo.MiddlewareFunc{userAuth}},
	} {
		route.Name = echo.HandlerName(route.Handler)
		if _, err := api.AddRoute(route); err != nil {
			panic(err)
		}
	}
}
