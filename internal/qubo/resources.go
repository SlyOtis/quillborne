package qubo

import (
	"net/http"

	"github.com/nimling/nimbody/v2/cli"
	"github.com/nimling/nimbody/v2/mcp"
)

const (
	verbGet     = "get"
	verbCreate  = "create"
	verbReplace = "replace"
	verbDelete  = "delete"
	verbList    = "list"
	verbStream  = "stream"
	verbData    = "data"
	verbUpload  = "upload"
	verbMove    = "move"
	verbPlayed  = "played"
	verbSearch  = "search"
	verbAdd     = "add"
	verbSet     = "set"
	verbRemove  = "remove"
	verbTake    = "take"
	verbGive    = "give"
)

const (
	apiPrefix     = "/api"
	headerAppSlug = "SAuth-App-Slug"

	mePath        = apiPrefix + "/auth/me"
	loginPath     = apiPrefix + "/auth/login"
	cliTokenPath  = apiPrefix + "/auth/cli/token"
	cliRevokePath = apiPrefix + "/auth/cli/revoke"
	healthPath    = "/status/health/readiness"
)

const cliName = "qubo"

const (
	envEndpoint     = "QUBO_ENDPOINT"
	envAppSlug      = "QUBO_APP_SLUG"
	envClientID     = "QUBO_CLIENT_ID"
	envClientSecret = "QUBO_CLIENT_SECRET"
)

func getOp(short string, paths ...string) cli.Verb {
	return cli.Verb{Name: verbGet, Short: short, Method: http.MethodGet, Paths: paths}
}

func createOp(short string, paths ...string) cli.Verb {
	return cli.Verb{Name: verbCreate, Short: short, Method: http.MethodPost, Paths: paths, Body: true}
}

func replaceOp(short string, paths ...string) cli.Verb {
	return cli.Verb{Name: verbReplace, Short: short, Method: http.MethodPut, Paths: paths, Body: true}
}

func deleteOp(short string, paths ...string) cli.Verb {
	return cli.Verb{Name: verbDelete, Short: short, Method: http.MethodDelete, Paths: paths}
}

func readOp(name string, short string, paths ...string) cli.Verb {
	return cli.Verb{Name: name, Short: short, Method: http.MethodGet, Paths: paths}
}

func streamOp(short string, paths ...string) cli.Verb {
	return cli.Verb{Name: verbStream, Short: short, Method: http.MethodGet, Paths: paths, Stream: true}
}

func actionOp(name string, short string, paths ...string) cli.Verb {
	return cli.Verb{Name: name, Short: short, Method: http.MethodPost, Paths: paths, Body: true}
}

func putOp(name string, short string, paths ...string) cli.Verb {
	return cli.Verb{Name: name, Short: short, Method: http.MethodPut, Paths: paths, Body: true}
}

func Resources() []cli.Resource {
	return []cli.Resource{
		{
			Name:  "stream",
			Short: "One live stream that carries every topic it follows, campaign:<id>, character:<id>, vehicle:<id>, resource:<id> or profile",
			Verbs: []cli.Verb{
				streamOp("Open the stream; its first event names the stream id", apiPrefix+"/stream"),
				{Name: verbAdd, Short: "Follow a topic on an open stream; the stream answers with a stream event on that topic", Method: http.MethodPut, Paths: []string{"", "", apiPrefix + "/stream/{stream_id}/topic/{topic}"}, Access: mcp.AccessWrite, Example: `qubo stream add <stream_id> campaign:<campaign_id>`},
				{Name: verbRemove, Short: "Stop following a topic on an open stream", Method: http.MethodDelete, Paths: []string{"", "", apiPrefix + "/stream/{stream_id}/topic/{topic}"}, Access: mcp.AccessWrite, Example: `qubo stream remove <stream_id> campaign:<campaign_id>`},
			},
		},
		{
			Name:  "profile",
			Short: "The signed in player's profile, and the profiles the player reads",
			Verbs: []cli.Verb{
				getOp("Read your own profile, or a player's by user id", apiPrefix+"/profile", apiPrefix+"/profile/{user_id}"),
				createOp("Create your profile, body {email, display_name, description, photo_url, preferences}", apiPrefix+"/profile"),
				replaceOp("Change your profile, body {email, display_name, description, photo_url, preferences, friends}", apiPrefix+"/profile"),
				readOp(verbList, "Find profiles by ?email= or ?ids=", apiPrefix+"/profile/list"),
				streamOp("Follow your profile's events", apiPrefix+"/profile/stream"),
			},
			Children: []cli.Resource{
				{
					Name:  "details",
					Short: "The integration keys the player holds",
					Verbs: []cli.Verb{
						getOp("Read which keys are held", apiPrefix+"/profile/details"),
						replaceOp("Set or remove a key, body {replicate}", apiPrefix+"/profile/details"),
					},
				},
				{
					Name:  "friend",
					Short: "The player's friends",
					Verbs: []cli.Verb{
						createOp("Add a friend by email, body {email}", apiPrefix+"/profile/friend"),
						deleteOp("Remove a friend by user id", "", apiPrefix+"/profile/friend/{user_id}"),
					},
				},
			},
		},
		{
			Name:  "character",
			Short: "Character sheets",
			Verbs: []cli.Verb{
				getOp("List your characters, or read one", apiPrefix+"/character", apiPrefix+"/character/{id}"),
				createOp("Create a character, body {character, metadata, owner_id}", apiPrefix+"/character"),
				replaceOp("Change a character, body {character, metadata, revision}; a sheet change carries the revision it read and answers 409 when stale", "", apiPrefix+"/character/{id}"),
				deleteOp("Delete a character", "", apiPrefix+"/character/{id}"),
				putOp(verbPlayed, "Mark a character as played now", "", apiPrefix+"/character/{id}/played"),
				streamOp("Follow a character's events", "", apiPrefix+"/character/{id}/stream"),
			},
			Children: []cli.Resource{
				{
					Name:  "sources",
					Short: "The rule systems a character declares",
					Verbs: []cli.Verb{
						getOp("Read the sources of a character", "", apiPrefix+"/character/{character_id}/sources"),
						replaceOp("Set the sources of a character, body {sources}", "", apiPrefix+"/character/{character_id}/sources"),
					},
				},
				{
					Name:  "inventory",
					Short: "The items a character carries, one at a time",
					Verbs: []cli.Verb{
						{Name: verbAdd, Short: "Give a character an item, body {revision, item}; answers the whole character", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/character/{character_id}/inventory"}, Body: true, Access: mcp.AccessWrite, Example: `qubo character inventory add <character_id> --data '{"revision":3,"item":{"id":"potion-1","title":"Potion of Healing","type":"potion","quantity":1}}'`},
						{Name: verbSet, Short: "Change a carried item, body {revision, quantity, equipped, attuned, charges, container}; answers the whole character", Method: http.MethodPut, Paths: []string{"", "", apiPrefix + "/character/{character_id}/inventory/{item_id}"}, Body: true, Access: mcp.AccessWrite, Example: `qubo character inventory set <character_id> <item_id> --data '{"revision":4,"quantity":2,"equipped":true}'`},
						{Name: verbRemove, Short: "Take an item from a character, body {revision}; answers the whole character", Method: http.MethodDelete, Paths: []string{"", "", apiPrefix + "/character/{character_id}/inventory/{item_id}"}, Body: true, Access: mcp.AccessDestructive, Example: `qubo character inventory remove <character_id> <item_id> --data '{"revision":5}'`},
					},
				},
				{
					Name:  "currency",
					Short: "The coin a character carries",
					Verbs: []cli.Verb{
						{Name: verbSet, Short: "Set a character's coin, body {revision, currency {pp, gp, ep, sp, cp}}; answers the whole character", Method: http.MethodPut, Paths: []string{"", apiPrefix + "/character/{character_id}/currency"}, Body: true, Access: mcp.AccessWrite, Example: `qubo character currency set <character_id> --data '{"revision":6,"currency":{"gp":40,"sp":12}}'`},
					},
				},
			},
		},
		{
			Name:  "vehicle",
			Short: "The vessels the table sails",
			Verbs: []cli.Verb{
				getOp("List the vehicles you reach, or read one", apiPrefix+"/vehicle", apiPrefix+"/vehicle/{id}"),
				createOp("Build a vehicle, body {name, system, layout, template, components, crew, owner_id}", apiPrefix+"/vehicle"),
				replaceOp("Change a vehicle, body with revision for a components change", "", apiPrefix+"/vehicle/{id}"),
				deleteOp("Scuttle a vehicle", "", apiPrefix+"/vehicle/{id}"),
				streamOp("Follow a vehicle's events", "", apiPrefix+"/vehicle/{id}/stream"),
			},
		},
		{
			Name:  "monster",
			Short: "Monsters: the public bestiary, a campaign's bestiary and each player's own homebrew",
			Verbs: []cli.Verb{
				getOp("List the monsters you reach, or a campaign's with --query owner_id=..., or read one", apiPrefix+"/monster", apiPrefix+"/monster/{id}"),
				createOp("Make a monster, body {name, system, size, type, alignment, challenge, is_public, stats, description, image, owner_id}", apiPrefix+"/monster"),
				replaceOp("Change a monster you made", "", apiPrefix+"/monster/{id}"),
				deleteOp("Delete a monster you made", "", apiPrefix+"/monster/{id}"),
			},
		},
		{
			Name:  "spell",
			Short: "Spells: each player's own and each campaign's",
			Verbs: []cli.Verb{
				getOp("List your own spells, or a campaign's with --query owner_id=..., only the hand-made ones with --query homebrew=true, or read one", apiPrefix+"/spell", apiPrefix+"/spell/{id}"),
				createOp("Write a spell, body {name, level, casting_time, range_area, components, material, duration, is_concentration, is_ritual, is_homebrew, school, attack_save, damage_effect, description, higher_levels, tags, classes, source, source_page, source_url, owner_id}", apiPrefix+"/spell"),
				replaceOp("Change a spell", "", apiPrefix+"/spell/{id}"),
				deleteOp("Delete a spell", "", apiPrefix+"/spell/{id}"),
			},
		},
		{
			Name:  "song",
			Short: "The music library: a campaign's songs and each player's own",
			Verbs: []cli.Verb{
				getOp("List your own songs, or a campaign's with --query owner_id=..., or read one", apiPrefix+"/song", apiPrefix+"/song/{id}"),
				createOp("Add a song, body {title, address, duration, owner_id, share_users, share_campaigns}", apiPrefix+"/song"),
				replaceOp("Change a song", "", apiPrefix+"/song/{id}"),
				deleteOp("Delete a song", "", apiPrefix+"/song/{id}"),
			},
		},
		{
			Name:  "campaign",
			Short: "Campaigns, the tables of play",
			Verbs: []cli.Verb{
				getOp("List your campaigns, or read one", apiPrefix+"/campaign", apiPrefix+"/campaign/{id}"),
				createOp("Create a campaign, body {name, description, is_active, settings}", apiPrefix+"/campaign"),
				replaceOp("Change a campaign", "", apiPrefix+"/campaign/{id}"),
				deleteOp("Close a campaign", "", apiPrefix+"/campaign/{id}"),
				streamOp("Follow a campaign's events", "", apiPrefix+"/campaign/{id}/stream"),
			},
			Children: []cli.Resource{
				{
					Name:  "player",
					Short: "The players seated at the table",
					Verbs: []cli.Verb{
						createOp("Seat a player by email, body {email}", "", apiPrefix+"/campaign/{campaign_id}/player"),
						deleteOp("Unseat a player", "", "", apiPrefix+"/campaign/{campaign_id}/player/{user_id}"),
					},
				},
				{
					Name:  "character",
					Short: "The characters at the table",
					Verbs: []cli.Verb{
						getOp("List the characters of a campaign", "", apiPrefix+"/campaign/{campaign_id}/character"),
						actionOp(verbCreate, "Seat a character at the table", "", "", apiPrefix+"/campaign/{campaign_id}/character/{character_id}"),
						deleteOp("Take a character from the table", "", "", apiPrefix+"/campaign/{campaign_id}/character/{character_id}"),
					},
				},
				{
					Name:  "map",
					Short: "The maps of a campaign",
					Verbs: []cli.Verb{
						getOp("List the maps of a campaign", "", apiPrefix+"/campaign/{campaign_id}/map"),
						createOp("Draw a map, body {title, image_url, layers, markers, is_visible, plan, parent_map_id, unit, unit_per_px, grid}; is_visible false keeps it from the table", "", apiPrefix+"/campaign/{campaign_id}/map"),
						replaceOp("Change a map; is_visible shows it to the table or hides it, unit, unit_per_px and grid set its scale", "", "", apiPrefix+"/campaign/{campaign_id}/map/{map_id}"),
						deleteOp("Delete a map", "", "", apiPrefix+"/campaign/{campaign_id}/map/{map_id}"),
					},
					Children: []cli.Resource{
						{
							Name:  "mark",
							Short: "The pins and areas kept under a map as rows of their own: a pin behind a guard, an area behind a guard or read by whoever reads the map",
							Verbs: []cli.Verb{
								{Name: verbGet, Short: "List the marks of a map you read, or read one; answers 404 to a reader no claim binds to the mark", Method: http.MethodGet, Paths: []string{"", "", apiPrefix + "/campaign/{campaign_id}/map/{map_id}/mark", apiPrefix + "/campaign/{campaign_id}/map/{map_id}/mark/{mark_id}"}, Access: mcp.AccessRead, Example: `qubo campaign map mark get <campaign_id> <map_id>`},
								{Name: verbCreate, Short: "Mark a map, body {kind: pin|area, title, fields, guard_id}; a pin needs guard_id, an area without one is read by whoever reads the map", Method: http.MethodPost, Paths: []string{"", "", apiPrefix + "/campaign/{campaign_id}/map/{map_id}/mark"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign map mark create <campaign_id> <map_id> --data '{"kind":"area","title":"The old wood","fields":{"shape":"rect","points":[[0.1,0.1],[0.4,0.3]]}}'`},
								{Name: verbReplace, Short: "Change a mark's title or fields, or move it behind another guard with guard_id; guard_id null opens an area to whoever reads the map", Method: http.MethodPut, Paths: []string{"", "", "", apiPrefix + "/campaign/{campaign_id}/map/{map_id}/mark/{mark_id}"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign map mark replace <campaign_id> <map_id> <mark_id> --data '{"guard_id":"<guard_id>"}'`},
								{Name: verbDelete, Short: "Delete a mark", Method: http.MethodDelete, Paths: []string{"", "", "", apiPrefix + "/campaign/{campaign_id}/map/{map_id}/mark/{mark_id}"}, Access: mcp.AccessDestructive, Example: `qubo campaign map mark delete <campaign_id> <map_id> <mark_id>`},
							},
						},
					},
				},
				{
					Name:  "encounter",
					Short: "The encounters of a campaign",
					Verbs: []cli.Verb{
						getOp("List the encounters of a campaign, or read one", "", apiPrefix+"/campaign/{campaign_id}/encounter", apiPrefix+"/campaign/{campaign_id}/encounter/{encounter_id}"),
						createOp("Set up an encounter, body {title, combatants, round, turn, is_active, share_users, share_campaigns}", "", apiPrefix+"/campaign/{campaign_id}/encounter"),
						replaceOp("Change an encounter", "", "", apiPrefix+"/campaign/{campaign_id}/encounter/{encounter_id}"),
						deleteOp("Delete an encounter", "", "", apiPrefix+"/campaign/{campaign_id}/encounter/{encounter_id}"),
					},
				},
				{
					Name:  "chat",
					Short: "The messages and rolls of a campaign's table",
					Verbs: []cli.Verb{
						getOp("List the chat of a campaign", "", apiPrefix+"/campaign/{campaign_id}/chat"),
						createOp("Post a message or a roll, body {kind, body, is_hidden, formula, dice, roll, total}; is_hidden true keeps it from the table", "", apiPrefix+"/campaign/{campaign_id}/chat"),
						replaceOp("Edit your entry; is_hidden hides it from the table or shows it", "", "", apiPrefix+"/campaign/{campaign_id}/chat/{entry_id}"),
						deleteOp("Delete your entry", "", "", apiPrefix+"/campaign/{campaign_id}/chat/{entry_id}"),
					},
				},
				{
					Name:  "stash",
					Short: "The party stash of a campaign: the loot and coin the table shares",
					Verbs: []cli.Verb{
						{Name: verbGet, Short: "Read the stash of a campaign; revision 0 until the dungeon master opens it", Method: http.MethodGet, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash"}, Access: mcp.AccessRead, Example: `qubo campaign stash get <campaign_id>`},
						{Name: verbReplace, Short: "Set the stash's items and coin, body {revision, items, coin {pp, gp, ep, sp, cp}}; the first write by the dungeon master opens it", Method: http.MethodPut, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign stash replace <campaign_id> --data '{"revision":1,"coin":{"gp":120}}'`},
						{Name: verbTake, Short: "Move an item or coin from the stash into a sheet at this table, body {revision, character_id, character_revision, item_id, quantity, coin}", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash/take"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign stash take <campaign_id> --data '{"revision":2,"character_id":"<character_id>","character_revision":7,"item_id":"potion-1","quantity":1}'`},
						{Name: verbGive, Short: "Move an item or coin from a sheet at this table into the stash, body {revision, character_id, character_revision, item_id, quantity, coin}", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash/give"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign stash give <campaign_id> --data '{"revision":3,"character_id":"<character_id>","character_revision":8,"coin":{"gp":10}}'`},
						{Name: verbAdd, Short: "Put one item in the stash, body {revision, item}; the first write by the dungeon master opens it", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash/items"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign stash add <campaign_id> --data '{"revision":2,"item":{"id":"rope-1","title":"Hempen Rope","type":"adventuring gear","quantity":1}}'`},
						{Name: verbRemove, Short: "Take one item out of the stash, body {revision}", Method: http.MethodDelete, Paths: []string{"", "", apiPrefix + "/campaign/{campaign_id}/stash/items/{item_id}"}, Body: true, Access: mcp.AccessDestructive, Example: `qubo campaign stash remove <campaign_id> <item_id> --data '{"revision":3}'`},
					},
					Children: []cli.Resource{
						{
							Name:  "coin",
							Short: "The coin in a campaign's stash",
							Verbs: []cli.Verb{
								{Name: verbSet, Short: "Set the stash's coin, body {revision, coin {pp, gp, ep, sp, cp}}; only the coins named change, and the first write by the dungeon master opens it", Method: http.MethodPut, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/stash/coin"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign stash coin set <campaign_id> --data '{"revision":4,"coin":{"gp":125}}'`},
							},
						},
					},
				},
				{
					Name:  "guard",
					Short: "The guards of a campaign: claims of its organization made to hide and not to share, bound with the read bit alone",
					Verbs: []cli.Verb{
						{Name: verbGet, Short: "List the guards of a campaign with their holders; the owner of its organization only", Method: http.MethodGet, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/guard"}, Access: mcp.AccessRead, Example: `qubo campaign guard get <campaign_id>`},
						{Name: verbCreate, Short: "Make a guard on the campaign's organization, granted to nobody, body {name, description}; give it to players with qubo claim user", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/campaign/{campaign_id}/guard"}, Body: true, Access: mcp.AccessWrite, Example: `qubo campaign guard create <campaign_id> --data '{"name":"Elders","description":"The council knows"}'`},
					},
				},
			},
		},
		{
			Name:  "resource",
			Short: "Lore pages of the five kinds: entries, items, locations, maps and sessions",
			Verbs: []cli.Verb{
				getOp("List pages by ?kind= and ?owner_id= or ?user_id=, or with ?reach=all every page of the kind you read and the head of each item locked to you at a table you sit at; or read one", apiPrefix+"/resource", apiPrefix+"/resource/{id}"),
				createOp("Write a page, body {kind, name, description, owner_id, parent_id, share_users, share_campaigns, ...fields}", apiPrefix+"/resource"),
				replaceOp("Change a page", "", apiPrefix+"/resource/{id}"),
				deleteOp("Delete a page", "", apiPrefix+"/resource/{id}"),
				streamOp("Follow a page's events", "", apiPrefix+"/resource/{id}/stream"),
			},
			Children: []cli.Resource{
				{
					Name:  "update",
					Short: "The live editing updates of a page",
					Verbs: []cli.Verb{
						getOp("Read the updates of a page", "", apiPrefix+"/resource/{resource_id}/update"),
						createOp("Append an update, body {body}", "", apiPrefix+"/resource/{resource_id}/update"),
						replaceOp("Fold the updates of a page, body {body}", "", apiPrefix+"/resource/{resource_id}/update"),
						deleteOp("Drop the updates of a page", "", apiPrefix+"/resource/{resource_id}/update"),
					},
				},
				{
					Name:  "hidden",
					Short: "The guarded parts of a page, each kept under the page by the id of its guarded block and read only by those its guard binds",
					Verbs: []cli.Verb{
						{Name: verbGet, Short: "Read a guarded block's content and guard; answers 404 to a reader the guard does not bind", Method: http.MethodGet, Paths: []string{"", "", apiPrefix + "/resource/{resource_id}/hidden/{block}"}, Access: mcp.AccessRead, Example: `qubo resource hidden get <resource_id> <block>`},
						{Name: verbCreate, Short: "Hide a block of a page behind one of its campaign's guards, body {block, guard_id, content}", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/resource/{resource_id}/hidden"}, Body: true, Access: mcp.AccessWrite, Example: `qubo resource hidden create <resource_id> --data '{"block":"b1","guard_id":"<guard_id>","content":{"root":[],"blocks":{}}}'`},
						{Name: verbReplace, Short: "Change a guarded block's content or move it behind another guard, body {guard_id, content}", Method: http.MethodPut, Paths: []string{"", "", apiPrefix + "/resource/{resource_id}/hidden/{block}"}, Body: true, Access: mcp.AccessWrite, Example: `qubo resource hidden replace <resource_id> <block> --data '{"guard_id":"<guard_id>"}'`},
						{Name: verbDelete, Short: "Stop hiding a block: the guarded row is deleted, the content goes back into the page through the editor", Method: http.MethodDelete, Paths: []string{"", "", apiPrefix + "/resource/{resource_id}/hidden/{block}"}, Access: mcp.AccessDestructive, Example: `qubo resource hidden delete <resource_id> <block>`},
					},
				},
			},
		},
		{
			Name:  "asset",
			Short: "Files, block documents and folders",
			Verbs: []cli.Verb{
				getOp("List the assets you reach, or read one", apiPrefix+"/asset", apiPrefix+"/asset/{id}"),
				cli.Verb{Name: verbCreate, Short: "Store an asset: a json body {name, mime_type, parent_id, owner_id, document} or --upload with name and mime_type", Method: http.MethodPost, Paths: []string{apiPrefix + "/asset"}, Body: true, Upload: true},
				replaceOp("Change an asset's name, description, index, icon, banner or properties", "", apiPrefix+"/asset/{id}"),
				deleteOp("Delete an asset", "", apiPrefix+"/asset/{id}"),
				readOp(verbData, "Read the bytes of an asset", "", apiPrefix+"/asset/{id}/data"),
				cli.Verb{Name: verbUpload, Short: "Replace the bytes of an asset with --upload", Method: http.MethodPost, Paths: []string{"", apiPrefix + "/asset/{id}"}, Body: true, Upload: true},
				actionOp(verbMove, "Move assets within their root, body {ids, target_id}", apiPrefix+"/file/move"),
			},
			Children: []cli.Resource{
				{
					Name:  "object",
					Short: "The attachment of an asset to a row",
					Verbs: []cli.Verb{
						getOp("List the attachments by ?object_type= and ?object_id=", apiPrefix+"/asset/object"),
						createOp("Attach an asset, body {object_type, object_id, properties}", "", apiPrefix+"/asset/{asset_id}/object"),
						replaceOp("Change an attachment", "", apiPrefix+"/asset/{asset_id}/object"),
						deleteOp("Detach an asset from a row", "", "", apiPrefix+"/asset/{asset_id}/object/{object_id}"),
					},
				},
			},
		},
		{
			Name:  "file",
			Short: "The folder tree",
			Verbs: []cli.Verb{
				getOp("List the roots you reach, or the children of a folder", apiPrefix+"/file", apiPrefix+"/file/{id}"),
			},
		},
		{
			Name:  "tag",
			Short: "Tags on any row",
			Verbs: []cli.Verb{
				getOp("List the tags, or read one", apiPrefix+"/tag", apiPrefix+"/tag/{id}"),
				createOp("Make a tag, body {name}", apiPrefix+"/tag"),
				replaceOp("Rename a tag", "", apiPrefix+"/tag/{id}"),
				deleteOp("Delete a tag", "", apiPrefix+"/tag/{id}"),
			},
			Children: []cli.Resource{
				{
					Name:  "object",
					Short: "The rows a tag is on",
					Verbs: []cli.Verb{
						createOp("Tag a row, body {object_type, object_id}", "", apiPrefix+"/tag/{tag_id}/object"),
						deleteOp("Untag a row, ?object_type= and ?object_id=", "", apiPrefix+"/tag/{tag_id}/object"),
					},
				},
			},
		},
		{
			Name:  "catalog",
			Short: "The shared class and race readings",
			Verbs: []cli.Verb{
				getOp("List the entries of a kind, classes or races, or read one by slug", "", apiPrefix+"/catalog/{kind}", apiPrefix+"/catalog/{kind}/{slug}"),
				replaceOp("Write an entry, body {name, description, digest, ...entry}", "", "", apiPrefix+"/catalog/{kind}/{slug}"),
			},
		},
		{
			Name:  "search",
			Short: "The shared search over everything you reach",
			Verbs: []cli.Verb{
				readOp(verbGet, "Search with ?q=, ?object_types=, ?tag_ids=", apiPrefix+"/search"),
				actionOp(verbSearch, "Search with a body {q, object_types, ids, exclude_ids, tag_ids, parent_id, parent_type, limit}", apiPrefix+"/search"),
			},
		},
		{
			Name:  "claim",
			Short: "The claims that decide who reads what",
			Verbs: []cli.Verb{
				getOp("Read a claim", "", apiPrefix+"/claim/{id}"),
				createOp("Make a claim, body {name, description, access}", apiPrefix+"/claim"),
			},
			Children: []cli.Resource{
				{
					Name:  "user",
					Short: "The players a claim is granted to",
					Verbs: []cli.Verb{
						createOp("Grant a claim, body {user_id}", "", apiPrefix+"/claim/{claim_id}/user"),
						deleteOp("Revoke a claim", "", "", apiPrefix+"/claim/{claim_id}/user/{user_id}"),
					},
				},
				{
					Name:  "object",
					Short: "The rows a claim is bound to",
					Verbs: []cli.Verb{
						getOp("List the claims bound to a row, by type and id", "", "", apiPrefix+"/{type}/{id}/claim"),
						createOp("Bind a claim, body {object_type, object_id, access}", "", apiPrefix+"/claim/{claim_id}/object"),
						deleteOp("Unbind a claim", "", "", apiPrefix+"/claim/{claim_id}/object/{object_id}"),
					},
				},
			},
		},
	}
}
