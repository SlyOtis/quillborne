package test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun/driver/pgdriver"
)

var (
	dungeonMaster = uuid.MustParse("1d0c0000-0000-4000-8000-000000000001")
	player        = uuid.MustParse("1d0c0000-0000-4000-8000-000000000002")
	reachable     bool
)

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func TestMain(m *testing.M) {
	if os.Getenv("PGHOST") == "" || os.Getenv("SAUTH_DEBUG_USER_ID") == "" {
		os.Exit(m.Run())
	}
	sslMode := os.Getenv("PGSSLMODE")
	if sslMode == "" {
		sslMode = "verify-full"
	}
	admin := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(fmt.Sprintf("postgres://%s:%s@%s:%s/postgres?sslmode=%s", os.Getenv("PGUSER"), os.Getenv("PGPASSWORD"), os.Getenv("PGHOST"), os.Getenv("PGPORT"), sslMode))))
	if admin.Ping() != nil {
		os.Exit(m.Run())
	}
	name := os.Getenv("PGDATABASE") + "_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		fmt.Fprintln(os.Stderr, "create the test database:", err)
		os.Exit(1)
	}
	code := 1
	defer func() {
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			fmt.Fprintln(os.Stderr, "drop the test database:", err)
			code = 1
		}
		admin.Close()
		os.Exit(code)
	}()
	for _, step := range []string{"upgrade", "up"} {
		migrate := exec.Command("just", "migrate", step, "--yes")
		migrate.Dir = "../.."
		migrate.Env = append(os.Environ(), "PGDATABASE="+name)
		if out, err := migrate.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "migrate the test database: %v\n%s", err, out)
			return
		}
	}
	os.Setenv("PGDATABASE", name)
	e := echo.New()
	if err := db.Init(e.Logger); err != nil {
		fmt.Fprintln(os.Stderr, "open the test database:", err)
		return
	}
	if _, err := sdb.Init(e.Logger); err != nil {
		fmt.Fprintln(os.Stderr, "open claimius on the test database:", err)
		return
	}
	reachable = db.Instance().Ping() == nil
	code = m.Run()
	if broker.Instance() != nil {
		_ = broker.Instance().Close()
	}
	db.Instance().Close()
}

func requireStack(t testing.TB) {
	t.Helper()
	if !reachable {
		t.Skip("no local debug database, run just dev-db first")
	}
}

func call(t testing.TB, actor uuid.UUID, method, target, body string, params map[string]string, run echo.HandlerFunc) (int, envelope) {
	t.Helper()
	e := echo.New()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)
	values := echo.PathValues{}
	for name, value := range params {
		values = append(values, echo.PathValue{Name: name, Value: value})
	}
	ctx.SetPathValues(values)
	ctx.Set("user_id", actor)
	if err := run(ctx); err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	var answer envelope
	_ = json.Unmarshal(rec.Body.Bytes(), &answer)
	return rec.Code, answer
}

func id(t testing.TB, answer envelope) string {
	t.Helper()
	var one struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(answer.Data, &one); err != nil || one.ID == "" {
		t.Fatalf("no id in %s", string(answer.Data))
	}
	return one.ID
}

func ensureProfile(t testing.TB, actor uuid.UUID, email string) {
	t.Helper()
	status, _ := call(t, actor, http.MethodGet, "/api/profile", "", nil, handler.GetProfile)
	if status == http.StatusOK {
		return
	}
	status, answer := call(t, actor, http.MethodPost, "/api/profile", `{"email":"`+email+`","display_name":"`+email+`"}`, nil, handler.PostProfile)
	if status != http.StatusCreated {
		t.Fatalf("PostProfile: %d %s", status, string(answer.Data))
	}
}

func postCampaign(t testing.TB) string {
	t.Helper()
	status, answer := call(t, dungeonMaster, http.MethodPost, "/api/campaign", `{"name":"Test table `+uuid.NewString()[:8]+`"}`, nil, handler.PostCampaign)
	if status != http.StatusCreated {
		t.Fatalf("PostCampaign: %d %+v", status, answer.Error)
	}
	return id(t, answer)
}

func seatPlayer(t testing.TB, campaignID string) {
	t.Helper()
	ensureProfile(t, player, "pip@quillborne.local")
	status, answer := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/player", `{"email":"pip@quillborne.local"}`, map[string]string{"id": campaignID}, handler.PostCampaignPlayer)
	if status != http.StatusCreated {
		t.Fatalf("PostCampaignPlayer: %d %+v", status, answer.Error)
	}
}

func listed(t *testing.T, answer envelope, wanted string) bool {
	t.Helper()
	rows := make([]map[string]any, 0)
	if err := json.Unmarshal(answer.Data, &rows); err != nil {
		t.Fatalf("not a list: %s", string(answer.Data))
	}
	for _, row := range rows {
		if row["id"] == wanted {
			return true
		}
	}
	return false
}

func TestAPlayerReadsACampaignOnlyOnceSeated(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	params := map[string]string{"id": campaignID}

	if status, _ := call(t, player, http.MethodGet, "/api/campaign/"+campaignID, "", params, handler.GetCampaign); status == http.StatusOK {
		t.Fatalf("a player not at the table read the campaign")
	}
	seatPlayer(t, campaignID)
	if status, answer := call(t, player, http.MethodGet, "/api/campaign/"+campaignID, "", params, handler.GetCampaign); status != http.StatusOK {
		t.Fatalf("a seated player was refused the campaign: %d %+v", status, answer.Error)
	}
	_, answer := call(t, player, http.MethodGet, "/api/campaign", "", nil, handler.GetCampaigns)
	if !listed(t, answer, campaignID) {
		t.Fatalf("the seated player's campaign list lacks the campaign")
	}
	if status, _ := call(t, player, http.MethodPut, "/api/campaign/"+campaignID, `{"name":"Taken"}`, params, handler.PutCampaign); status != http.StatusForbidden {
		t.Fatalf("a player changed the campaign: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/api/campaign/"+campaignID+"/player/"+player.String(), "", map[string]string{"id": campaignID, "user_id": player.String()}, handler.DeleteCampaignPlayer); status != http.StatusOK {
		t.Fatalf("DeleteCampaignPlayer: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/api/campaign/"+campaignID, "", params, handler.GetCampaign); status == http.StatusOK {
		t.Fatalf("an unseated player still read the campaign")
	}
}

func TestAHiddenRollIsReadByTheDungeonMasterAlone(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}

	_, open := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"message","body":"Open"}`, params, handler.PostChatEntry)
	_, hidden := call(t, dungeonMaster, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"DM","kind":"roll","is_hidden":true,"formula":"1d20","dice":[3],"roll":3,"total":3}`, params, handler.PostChatEntry)
	status, own := call(t, player, http.MethodPost, "/api/campaign/"+campaignID+"/chat", `{"author_name":"Pip","kind":"message","body":"Hello"}`, params, handler.PostChatEntry)
	if status != http.StatusCreated {
		t.Fatalf("a seated player could not post: %d %+v", status, own.Error)
	}

	_, seen := call(t, player, http.MethodGet, "/api/campaign/"+campaignID+"/chat", "", params, handler.GetChatEntries)
	if !listed(t, seen, id(t, open)) || !listed(t, seen, id(t, own)) {
		t.Fatalf("the player misses an open entry")
	}
	if listed(t, seen, id(t, hidden)) {
		t.Fatalf("the player read a hidden roll")
	}
	_, all := call(t, dungeonMaster, http.MethodGet, "/api/campaign/"+campaignID+"/chat", "", params, handler.GetChatEntries)
	if !listed(t, all, id(t, hidden)) || !listed(t, all, id(t, own)) {
		t.Fatalf("the dungeon master misses an entry")
	}
	ownID := id(t, own)
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", map[string]string{"id": campaignID, "entry_id": ownID}, handler.DeleteChatEntry); status != http.StatusOK {
		t.Fatalf("the dungeon master could not delete a player's entry: %d", status)
	}
}

func TestOnlyTheDungeonMasterDrawsMaps(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}

	if status, _ := call(t, player, http.MethodPost, "/", `{"title":"Mine"}`, params, handler.PostMap); status != http.StatusForbidden {
		t.Fatalf("a player drew a map: %d", status)
	}
	status, made := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The vale","is_visible":true}`, params, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap: %d %+v", status, made.Error)
	}
	_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	if !listed(t, seen, id(t, made)) {
		t.Fatalf("a seated player misses the map")
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"title":"Renamed"}`, map[string]string{"id": campaignID, "map_id": id(t, made)}, handler.PutMap); status != http.StatusForbidden {
		t.Fatalf("a player changed a map: %d", status)
	}
	mapParams := map[string]string{"id": campaignID, "map_id": id(t, made)}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"plan":{"name":"The vale","levels":[]}}`, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("the dungeon master could not draw a plan: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"plan":{"name":"Mine","levels":[]}}`, mapParams, handler.PutMap); status != http.StatusForbidden {
		t.Fatalf("a player changed a plan: %d", status)
	}
	_, drawn := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	rows := make([]map[string]any, 0)
	if err := json.Unmarshal(drawn.Data, &rows); err != nil {
		t.Fatalf("maps: %v", err)
	}
	for _, row := range rows {
		if row["id"] != id(t, made) {
			continue
		}
		if plan, _ := row["plan"].(map[string]any); plan["name"] != "The vale" {
			t.Fatalf("a seated player misses the plan: %v", row["plan"])
		}
		return
	}
	t.Fatalf("a seated player misses the map")
}

func TestASheetIsReadByTheTableOnlyOnceItJoins(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/character", `{"character":{"info":{"name":"Brann"}},"metadata":{"name":"Brann","level":1}}`, nil, handler.PostCharacter)
	if status != http.StatusCreated {
		t.Fatalf("PostCharacter: %d %+v", status, made.Error)
	}
	characterID := id(t, made)
	params := map[string]string{"id": characterID}

	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetCharacter); status == http.StatusOK {
		t.Fatalf("a player read a private sheet")
	}
	if status, _ := call(t, dungeonMaster, http.MethodPost, "/", "", map[string]string{"id": campaignID, "character_id": characterID}, handler.PostCampaignCharacter); status != http.StatusOK {
		t.Fatalf("PostCampaignCharacter: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetCharacter); status != http.StatusOK {
		t.Fatalf("a seated player was refused a sheet at the table: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"character":{"info":{"name":"Stolen"}},"revision":1}`, params, handler.PutCharacter); status != http.StatusForbidden {
		t.Fatalf("a player changed another's sheet: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", params, handler.DeleteCharacter); status != http.StatusForbidden {
		t.Fatalf("a player deleted another's sheet: %d", status)
	}
}

func expectShare(t *testing.T, what string, row map[string]any, users, campaigns []string) {
	t.Helper()
	if row == nil {
		t.Fatalf("%s: no row", what)
	}
	for key, wanted := range map[string][]string{"share_users": users, "share_campaigns": campaigns} {
		values, ok := row[key].([]any)
		if !ok {
			t.Fatalf("%s: %s is %v, not a list", what, key, row[key])
		}
		held := make([]string, 0, len(values))
		for _, value := range values {
			held = append(held, fmt.Sprint(value))
		}
		slices.Sort(held)
		want := slices.Sorted(slices.Values(wanted))
		if !slices.Equal(held, want) {
			t.Fatalf("%s: %s is %v, not %v", what, key, held, want)
		}
	}
}

func getReadersClaims(t *testing.T, objectType, objectID string) []string {
	t.Helper()
	ctx := context.Background()
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.ObjectType(objectType), ObjectIDs: []uuid.UUID{uuid.MustParse(objectID)}})
	if err != nil {
		t.Fatalf("GetBindings: %v", err)
	}
	bound := make([]uuid.UUID, 0)
	for _, binding := range bindings {
		if binding.DeletedAt == nil && !slices.Contains(bound, binding.ClaimID) {
			bound = append(bound, binding.ClaimID)
		}
	}
	readers := make([]string, 0)
	if len(bound) == 0 {
		return readers
	}
	claims, err := sdb.Instance().GetClaimsMany(ctx, bound, nil)
	if err != nil {
		t.Fatalf("GetClaimsMany: %v", err)
	}
	for _, claim := range claims {
		if claim.DeletedAt == nil && claim.Name == "Readers" {
			readers = append(readers, claim.ID.String())
		}
	}
	return readers
}

func getReadingClaim(t *testing.T, actor uuid.UUID, resourceID string) string {
	t.Helper()
	status, answer := call(t, actor, http.MethodGet, "/?with=access", "", map[string]string{"id": resourceID}, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("a reader was refused the page: %d %+v", status, answer.Error)
	}
	access, _ := getRow(t, answer)["access"].(map[string]any)
	claimID, _ := access["claim_id"].(string)
	if claimID == "" {
		t.Fatalf("the page answers no claim it is read through: %v", access)
	}
	return claimID
}

func TestAPageIsReadByThoseItIsSharedWith(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Secret lore","body":"{}"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource: %d %+v", status, made.Error)
	}
	resourceID := id(t, made)
	params := map[string]string{"id": resourceID}
	expectShare(t, "a new page", getRow(t, made), []string{}, []string{})

	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a player read an unshared page")
	}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}
	pip := []string{player.String()}
	expectShare(t, "the share's answer", getRow(t, answer), pip, []string{})
	_, read := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the owner's read of the page", getRow(t, read), pip, []string{})
	_, own := call(t, dungeonMaster, http.MethodGet, "/api/resource?kind=entries", "", nil, handler.GetResources)
	expectShare(t, "the owner's list of pages", found(t, own, resourceID), pip, []string{})
	status, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("a player named in the share was refused: %d", status)
	}
	expectShare(t, "the reader's read of the page", getRow(t, seen), pip, []string{})
	if status, _ := call(t, player, http.MethodPut, "/", `{"title":"Mine now"}`, params, handler.PutResource); status != http.StatusForbidden {
		t.Fatalf("a reader changed the page: %d", status)
	}
	status, renamed := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Secret lore, revised"}`, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource rename: %d %+v", status, renamed.Error)
	}
	expectShare(t, "a change that names no share", getRow(t, renamed), pip, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("a change that names no share took the page from its reader: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource unshare: %d", status)
	}
	_, unshared := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the owner's read of an unshared page", getRow(t, unshared), []string{}, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a player read a page no longer shared")
	}
}

func postGrant(t *testing.T, actor, holder uuid.UUID, name, objectID string, access sdb.ClaimAccess) {
	t.Helper()
	mask := fmt.Sprint(int(access))
	status, made := call(t, actor, http.MethodPost, "/api/claim", `{"name":"`+name+`","access":`+mask+`}`, nil, handler.PostClaim)
	if status != http.StatusCreated {
		t.Fatalf("PostClaim: %d %+v", status, made.Error)
	}
	params := map[string]string{"id": id(t, made)}
	if status, answer := call(t, actor, http.MethodPost, "/", `{"object_type":"resource","object_id":"`+objectID+`","access":`+mask+`}`, params, handler.PostClaimObject); status != http.StatusCreated {
		t.Fatalf("PostClaimObject: %d %+v", status, answer.Error)
	}
	if status, answer := call(t, actor, http.MethodPost, "/", `{"user_id":"`+holder.String()+`"}`, params, handler.PostClaimUser); status != http.StatusCreated {
		t.Fatalf("PostClaimUser: %d %+v", status, answer.Error)
	}
}

func TestAPageIsSharedByTheHoldersOfItsOwnerClaimAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	pageID := postResource(t, player, `{"kind":"entries","name":"Pip's ledger"}`)
	params := map[string]string{"id": pageID}
	share := `{"share_users":["` + dungeonMaster.String() + `"]}`

	postGrant(t, player, dungeonMaster, "Ledger writers", pageID, sdb.ACCESS_WRITE|sdb.ACCESS_READ)
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"name":"Pip's ledger, amended"}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a holder of the write claim was refused an edit: %d %+v", status, answer.Error)
	}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", share, params, handler.PutResource)
	if status != http.StatusForbidden || answer.Error == nil || answer.Error.Message != "Only the owner shares a page" {
		t.Fatalf("a writer who does not hold the owner claim shared the page: %d %+v", status, answer.Error)
	}
	if status, answer := call(t, player, http.MethodPut, "/", share, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("the page's owner was refused sharing it: %d %+v", status, answer.Error)
	}

	postGrant(t, player, dungeonMaster, "Ledger keepers", pageID, sdb.ACCESS_OWNER|sdb.ACCESS_WRITE|sdb.ACCESS_READ)
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a holder of the owner claim was refused sharing the page: %d %+v", status, answer.Error)
	}
}

func TestAWriterBindsNoMoreThanTheyHoldOnAPage(t *testing.T) {
	requireStack(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	pageID := postResource(t, player, `{"kind":"entries","name":"Pip's ledger"}`)
	postGrant(t, player, dungeonMaster, "Ledger writers", pageID, sdb.ACCESS_WRITE|sdb.ACCESS_READ)

	mask := fmt.Sprint(int(sdb.ACCESS_OWNER | sdb.ACCESS_WRITE | sdb.ACCESS_READ))
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/claim", `{"name":"Ledger usurpers","access":`+mask+`}`, nil, handler.PostClaim)
	if status != http.StatusCreated {
		t.Fatalf("PostClaim: %d %+v", status, made.Error)
	}
	claimParams := map[string]string{"id": id(t, made)}
	status, answer := call(t, dungeonMaster, http.MethodPost, "/", `{"object_type":"resource","object_id":"`+pageID+`","access":`+mask+`}`, claimParams, handler.PostClaimObject)
	if status != http.StatusForbidden || answer.Error == nil || answer.Error.Message != "Forbidden" {
		t.Fatalf("a writer bound the owner mask on a page they only write: %d %+v", status, answer.Error)
	}

	status, answer = call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+dungeonMaster.String()+`"]}`, map[string]string{"id": pageID}, handler.PutResource)
	if status != http.StatusForbidden || answer.Error == nil || answer.Error.Message != "Only the owner shares a page" {
		t.Fatalf("a writer refused the owner binding still shared the page: %d %+v", status, answer.Error)
	}
}

func TestASecondShareKeepsTheOneShareClaimAndAnswersTheSameLists(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	resourceID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Twice told"}`)
	params := map[string]string{"id": resourceID}
	pip := []string{player.String()}
	share := `{"share_users":["` + player.String() + `"]}`

	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", share, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}
	first := getReadersClaims(t, db.OBJECT_TYPE_RESOURCE, resourceID)
	if len(first) != 1 {
		t.Fatalf("a shared page carries %d share claims, not one", len(first))
	}
	if claimID := getReadingClaim(t, player, resourceID); claimID != first[0] {
		t.Fatalf("the reader reads through %s, not the share claim %s", claimID, first[0])
	}

	status, again := call(t, dungeonMaster, http.MethodPut, "/", share, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource share again: %d %+v", status, again.Error)
	}
	expectShare(t, "the second share's answer", getRow(t, again), pip, []string{})
	_, read := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the read after a second share", getRow(t, read), pip, []string{})
	if second := getReadersClaims(t, db.OBJECT_TYPE_RESOURCE, resourceID); !slices.Equal(second, first) {
		t.Fatalf("a second share made share claims %v over %v", second, first)
	}

	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource unshare: %d", status)
	}
	_, emptied := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the read of a share emptied", getRow(t, emptied), []string{}, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a player read a page whose share was emptied")
	}
	if kept := getReadersClaims(t, db.OBJECT_TYPE_RESOURCE, resourceID); !slices.Equal(kept, first) {
		t.Fatalf("an emptied share left share claims %v, not %v", kept, first)
	}

	status, back := call(t, dungeonMaster, http.MethodPut, "/", share, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource share back: %d %+v", status, back.Error)
	}
	expectShare(t, "the share given back", getRow(t, back), pip, []string{})
	if returned := getReadersClaims(t, db.OBJECT_TYPE_RESOURCE, resourceID); !slices.Equal(returned, first) {
		t.Fatalf("a share given back made share claims %v over %v", returned, first)
	}
	if claimID := getReadingClaim(t, player, resourceID); claimID != first[0] {
		t.Fatalf("the share given back is read through %s, not the first share claim %s", claimID, first[0])
	}
}

func TestALiveEditNeedsWriteOnItsPage(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Shared draft"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource: %d %+v", status, made.Error)
	}
	resourceID := id(t, made)
	params := map[string]string{"id": resourceID}
	target := "/api/resource/" + resourceID + "/update"
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}

	status, posted := call(t, dungeonMaster, http.MethodPost, target, `{"body":"AQID"}`, params, handler.PostResourceUpdate)
	if status != http.StatusCreated {
		t.Fatalf("the owner was refused a live edit: %d %+v", status, posted.Error)
	}
	if status, answer := call(t, player, http.MethodGet, target, "", params, handler.GetResourceUpdates); status != http.StatusOK || !listed(t, answer, id(t, posted)) {
		t.Fatalf("a reader was refused the page's updates: %d", status)
	}
	if status, _ := call(t, player, http.MethodPost, target, `{"body":"BAUG"}`, params, handler.PostResourceUpdate); status != http.StatusForbidden {
		t.Fatalf("a reader posted a live edit: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, target, `{"body":"BAUG"}`, params, handler.PutResourceUpdates); status != http.StatusForbidden {
		t.Fatalf("a reader replaced the live edits: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, target, "", params, handler.DeleteResourceUpdates); status != http.StatusForbidden {
		t.Fatalf("a reader cleared the live edits: %d", status)
	}

	if status, answer := call(t, dungeonMaster, http.MethodGet, target, "", params, handler.GetResourceUpdates); status != http.StatusOK || !listed(t, answer, id(t, posted)) {
		t.Fatalf("the owner was refused the page's updates: %d", status)
	}
	status, replaced := call(t, dungeonMaster, http.MethodPut, target, `{"body":"BwgJ"}`, params, handler.PutResourceUpdates)
	if status != http.StatusOK {
		t.Fatalf("the owner was refused replacing the live edits: %d %+v", status, replaced.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, target, "", params, handler.DeleteResourceUpdates); status != http.StatusOK {
		t.Fatalf("the owner was refused clearing the live edits: %d", status)
	}
	if status, answer := call(t, player, http.MethodGet, target, "", params, handler.GetResourceUpdates); status != http.StatusOK || listed(t, answer, id(t, replaced)) {
		t.Fatalf("cleared live edits are still read: %d", status)
	}
}

func TestAPageSharedWithACampaignReachesItsTable(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Old Moss","owner_id":"`+campaignID+`"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource: %d %+v", status, made.Error)
	}
	resourceID := id(t, made)
	params := map[string]string{"id": resourceID}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a player read a page the dungeon master kept to themself")
	}
	status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":["`+campaignID+`"]}`, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource share campaign: %d %+v", status, answer.Error)
	}
	table := []string{campaignID}
	pip := []string{player.String()}
	expectShare(t, "the share's answer", getRow(t, answer), []string{}, table)
	_, read := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the dungeon master's read of the page", getRow(t, read), []string{}, table)
	_, kept := call(t, dungeonMaster, http.MethodGet, "/api/resource?kind=entries&owner_id="+campaignID, "", nil, handler.GetResources)
	expectShare(t, "the campaign's list of pages", found(t, kept, resourceID), []string{}, table)
	status, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("a seated player was refused a page shared with the table: %d", status)
	}
	expectShare(t, "the seated player's read of the page", getRow(t, seen), []string{}, table)
	_, reached := call(t, player, http.MethodGet, "/api/resource?kind=entries&reach=all", "", nil, handler.GetResources)
	expectShare(t, "the seated player's reach of pages", found(t, reached, resourceID), []string{}, table)

	status, named := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource share user: %d %+v", status, named.Error)
	}
	expectShare(t, "a share of players alone", getRow(t, named), pip, table)
	_, both := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the read after a share of players alone", getRow(t, both), pip, table)

	status, untabled := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":[]}`, params, handler.PutResource)
	if status != http.StatusOK {
		t.Fatalf("PutResource unshare campaign: %d %+v", status, untabled.Error)
	}
	expectShare(t, "a share of campaigns alone", getRow(t, untabled), pip, []string{})
	_, left := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource)
	expectShare(t, "the read after a share of campaigns alone", getRow(t, left), pip, []string{})
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("a player named in the share lost the page with the table's share: %d", status)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource unshare user: %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a seated player read a page shared with neither them nor the table")
	}
}

func found(t *testing.T, answer envelope, wanted string) map[string]any {
	t.Helper()
	rows := make([]map[string]any, 0)
	if err := json.Unmarshal(answer.Data, &rows); err != nil {
		t.Fatalf("not a list: %s", string(answer.Data))
	}
	for _, row := range rows {
		if row["id"] == wanted {
			return row
		}
	}
	return nil
}

func TestALockedItemShowsTheTableItsHeadAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	campaignID := postCampaign(t)
	itemID := postResource(t, dungeonMaster, `{"kind":"items","name":"Sealed Reliquary","description":"A saint's finger bone","owner_id":"`+campaignID+`","category":"wondrous item","rarity":"rare","body":"It hums near the dead.","grants":{"features":[{"name":"Hush","text":"The dead fall quiet."}]}}`)
	params := map[string]string{"id": itemID}
	reach := "/api/resource?kind=items&reach=all"

	if status, _ := call(t, player, http.MethodGet, "/api/resource?kind=items&reach=some", "", nil, handler.GetResources); status != http.StatusBadRequest {
		t.Fatalf("an unknown reach answered %d", status)
	}
	if _, away := call(t, player, http.MethodGet, reach, "", nil, handler.GetResources); listed(t, away, itemID) {
		t.Fatalf("a player away from the table knows of its locked item")
	}

	seatPlayer(t, campaignID)
	status, seated := call(t, player, http.MethodGet, reach, "", nil, handler.GetResources)
	head := found(t, seated, itemID)
	if status != http.StatusOK || head == nil {
		t.Fatalf("a seated player does not know of the table's locked item: %d", status)
	}
	if head["locked"] != true || head["name"] != "Sealed Reliquary" || head["category"] != "wondrous item" || head["rarity"] != "rare" || head["owner_id"] != campaignID {
		t.Fatalf("a locked item's head is wrong: %v", head)
	}
	for _, key := range []string{"description", "body", "grants", "user_id", "share_users", "share_campaigns"} {
		if _, ok := head[key]; ok {
			t.Fatalf("a locked item carries its %s to a player who may not read it", key)
		}
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusForbidden {
		t.Fatalf("a seated player opened a locked item: %d", status)
	}
	_, own := call(t, dungeonMaster, http.MethodGet, reach, "", nil, handler.GetResources)
	if mine := found(t, own, itemID); mine == nil || mine["locked"] != nil {
		t.Fatalf("the maker's own item is not open to them: %v", mine)
	}

	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_campaigns":["`+campaignID+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share campaign: %d", status)
	}
	_, unlocked := call(t, player, http.MethodGet, reach, "", nil, handler.GetResources)
	if open := found(t, unlocked, itemID); open == nil || open["locked"] != nil || open["body"] != "It hums near the dead." {
		t.Fatalf("an item shared with the table is not open to it: %v", open)
	}
}

func TestACampaignsAttachedAssetIsReadByItsTable(t *testing.T) {
	requireBlob(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	campaignID := postCampaign(t)
	status, picture := postStoredFile(t, dungeonMaster, map[string]string{"name": "crest.png", "mime_type": "image/png"}, "crest")
	if status != http.StatusCreated {
		t.Fatalf("PostAsset: %d", status)
	}
	params := map[string]string{"id": picture.ID}
	status, attached := call(t, dungeonMaster, http.MethodPost, "/api/asset/"+picture.ID+"/object", `{"object_type":"campaign","object_id":"`+campaignID+`"}`, params, handler.PostObjectAsset)
	if status != http.StatusCreated {
		t.Fatalf("PostObjectAsset: %d %+v", status, attached.Error)
	}
	if rec := getData(t, player, http.MethodGet, picture.ID, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("a player away from the table read the campaign's picture: %d", rec.Code)
	}
	seatPlayer(t, campaignID)
	if rec := getData(t, player, http.MethodGet, picture.ID, nil); rec.Code != http.StatusOK || rec.Body.String() != "crest" {
		t.Fatalf("a seated player was refused the campaign's picture: %d", rec.Code)
	}
	if status, _ := call(t, player, http.MethodGet, "/api/asset/"+picture.ID, "", params, handler.GetAsset); status != http.StatusOK {
		t.Fatalf("a seated player was refused the campaign's asset: %d", status)
	}
	linkID := id(t, attached)
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/api/asset/"+picture.ID+"/object/"+linkID, "", map[string]string{"id": picture.ID, "object_id": linkID}, handler.DeleteObjectAsset); status != http.StatusOK {
		t.Fatalf("DeleteObjectAsset: %d", status)
	}
	if rec := getData(t, player, http.MethodGet, picture.ID, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("a player still read a picture taken off the campaign: %d", rec.Code)
	}
	if rec := getData(t, dungeonMaster, http.MethodGet, picture.ID, nil); rec.Code != http.StatusOK {
		t.Fatalf("the dungeon master lost their own picture: %d", rec.Code)
	}
}

func TestIntegrationKeysAreReadByTheirOwnerAlone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	ensureProfile(t, player, "pip@quillborne.local")
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"replicate_api_key":"r8_test"}`, nil, handler.PutProfileDetails); status != http.StatusOK {
		t.Fatalf("PutProfileDetails: %d %+v", status, answer.Error)
	}
	_, mine := call(t, dungeonMaster, http.MethodGet, "/", "", nil, handler.GetProfileDetails)
	held := map[string]bool{}
	if err := json.Unmarshal(mine.Data, &held); err != nil || !held["replicate_api_key"] {
		t.Fatalf("the owner does not see that their key is held: %s", string(mine.Data))
	}
	if strings.Contains(string(mine.Data), "r8_test") {
		t.Fatalf("the key value left the service")
	}
	_, theirs := call(t, player, http.MethodGet, "/", "", map[string]string{"user_id": dungeonMaster.String()}, handler.GetProfileUser)
	if strings.Contains(string(theirs.Data), "r8_test") {
		t.Fatalf("another player read the key")
	}
	_, own := call(t, player, http.MethodGet, "/", "", nil, handler.GetProfileDetails)
	if strings.Contains(string(own.Data), "replicate_api_key") {
		t.Fatalf("another player holds the owner's key: %s", string(own.Data))
	}
}

func TestAPageMovesOnlyUnderAPageItsMoverReads(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Hidden shelf","body":"{}"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource shelf: %d %+v", status, made.Error)
	}
	shelfID := id(t, made)
	status, made = call(t, player, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Pip's note","body":"{}"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource note: %d %+v", status, made.Error)
	}
	noteID := id(t, made)
	status, made = call(t, player, http.MethodPost, "/api/resource", `{"kind":"entries","name":"Pip's footnote","body":"{}","parent_id":"`+noteID+`"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource footnote: %d %+v", status, made.Error)
	}
	footnoteID := id(t, made)
	note := map[string]string{"id": noteID}
	footnote := map[string]string{"id": footnoteID}
	var record struct {
		ParentID string `json:"parent_id"`
	}

	if status, _ := call(t, player, http.MethodPut, "/", `{"parent_id":"`+shelfID+`"}`, note, handler.PutResource); status != http.StatusForbidden {
		t.Fatalf("a player moved a page under a page they cannot read: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, map[string]string{"id": shelfID}, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"parent_id":"`+noteID+`"}`, note, handler.PutResource); status != http.StatusBadRequest {
		t.Fatalf("a page moved under itself: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"parent_id":"`+footnoteID+`"}`, note, handler.PutResource); status != http.StatusBadRequest {
		t.Fatalf("a page moved under its own sub page: %d", status)
	}
	if status, answer := call(t, player, http.MethodPut, "/", `{"parent_id":"`+shelfID+`"}`, note, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a reader of the parent was refused the move: %d %+v", status, answer.Error)
	}
	_, read := call(t, player, http.MethodGet, "/", "", note, handler.GetResource)
	if err := json.Unmarshal(read.Data, &record); err != nil || record.ParentID != shelfID {
		t.Fatalf("the move did not persist: %q %v", record.ParentID, err)
	}
	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"parent_id":""}`, note, handler.PutResource); status != http.StatusForbidden {
		t.Fatalf("a reader moved a page that is not theirs to the top level: %d", status)
	}
	if status, answer := call(t, player, http.MethodPut, "/", `{"parent_id":"`+shelfID+`"}`, footnote, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a sub page was refused a move within its tree: %d %+v", status, answer.Error)
	}
	_, read = call(t, player, http.MethodGet, "/", "", footnote, handler.GetResource)
	if err := json.Unmarshal(read.Data, &record); err != nil || record.ParentID != shelfID {
		t.Fatalf("the move within the tree did not persist: %q %v", record.ParentID, err)
	}
	if status, answer := call(t, player, http.MethodPut, "/", `{"parent_id":""}`, note, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a page was refused the move to the top level: %d %+v", status, answer.Error)
	}
	_, read = call(t, player, http.MethodGet, "/", "", note, handler.GetResource)
	if err := json.Unmarshal(read.Data, &record); err != nil || record.ParentID != "" {
		t.Fatalf("the move to the top level did not persist: %q %v", record.ParentID, err)
	}
	if status, answer := call(t, player, http.MethodPut, "/", `{"parent_id":"`+noteID+`"}`, footnote, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a sub page was refused the move back under a top level page: %d %+v", status, answer.Error)
	}
	if status, answer := call(t, player, http.MethodPut, "/", `{"parent_id":""}`, footnote, handler.PutResource); status != http.StatusOK {
		t.Fatalf("a sub page was refused the move to the top level: %d %+v", status, answer.Error)
	}
	_, read = call(t, player, http.MethodGet, "/", "", footnote, handler.GetResource)
	if err := json.Unmarshal(read.Data, &record); err != nil || record.ParentID != "" {
		t.Fatalf("the sub page did not reach the top level: %q %v", record.ParentID, err)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", note, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a page moved to the top level opened to a player it is not shared with: %d", status)
	}
}

func getAccess(t *testing.T, row map[string]any) sdb.ClaimAccess {
	t.Helper()
	access, ok := row["access"].(map[string]any)
	if !ok {
		t.Fatalf("the row carries no access: %v", row)
	}
	bits, ok := access["access"].(float64)
	if !ok {
		t.Fatalf("the access carries no mask: %v", access)
	}
	return sdb.ClaimAccess(bits)
}

func getRow(t *testing.T, answer envelope) map[string]any {
	t.Helper()
	row := map[string]any{}
	if err := json.Unmarshal(answer.Data, &row); err != nil {
		t.Fatalf("not a row: %s", string(answer.Data))
	}
	return row
}

func wantAccess(t *testing.T, who string, access sdb.ClaimAccess, write bool) {
	t.Helper()
	if access&sdb.ACCESS_READ == 0 {
		t.Fatalf("%s is answered no read: %d", who, access)
	}
	if (access&sdb.ACCESS_WRITE != 0) != write {
		t.Fatalf("%s is answered write %v: %d", who, access&sdb.ACCESS_WRITE != 0, access)
	}
}

func TestASheetAnswersEachReaderWhatTheyMayDoWithIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	characterID := postCharacter(t, dungeonMaster, "Brann")
	params := map[string]string{"id": characterID}
	target := "/api/character/" + characterID + "?with=access"

	if status, _ := call(t, dungeonMaster, http.MethodGet, "/api/character/"+characterID+"?with=owner", "", params, handler.GetCharacter); status != http.StatusBadRequest {
		t.Fatalf("an unknown with answered %d", status)
	}
	if status, _ := call(t, player, http.MethodGet, target, "", params, handler.GetCharacter); status != http.StatusForbidden {
		t.Fatalf("an outsider read a private sheet with its access: %d", status)
	}
	if _, away := call(t, player, http.MethodGet, "/api/character?user_id="+dungeonMaster.String()+"&with=access", "", nil, handler.GetCharacters); listed(t, away, characterID) {
		t.Fatalf("an outsider lists a private sheet with its access")
	}
	status, own := call(t, dungeonMaster, http.MethodGet, target, "", params, handler.GetCharacter)
	if status != http.StatusOK {
		t.Fatalf("the owner was refused their sheet: %d", status)
	}
	wantAccess(t, "the owner", getAccess(t, getRow(t, own)), true)
	if _, plain := call(t, dungeonMaster, http.MethodGet, "/api/character/"+characterID, "", params, handler.GetCharacter); getRow(t, plain)["access"] != nil {
		t.Fatalf("a read without with=access carries the access")
	}

	seatPlayer(t, campaignID)
	postCampaignCharacter(t, dungeonMaster, campaignID, characterID)
	status, seated := call(t, player, http.MethodGet, target, "", params, handler.GetCharacter)
	if status != http.StatusOK {
		t.Fatalf("a seated player was refused the sheet at the table: %d", status)
	}
	wantAccess(t, "a seated player", getAccess(t, getRow(t, seated)), false)

	table := map[string]string{"id": campaignID}
	_, theirs := call(t, player, http.MethodGet, "/api/campaign/"+campaignID+"/character?with=access", "", table, handler.GetCampaignCharacters)
	row := found(t, theirs, characterID)
	if row == nil {
		t.Fatalf("a seated player does not list the sheet at the table")
	}
	wantAccess(t, "a seated player's list", getAccess(t, row), false)
	_, mine := call(t, dungeonMaster, http.MethodGet, "/api/campaign/"+campaignID+"/character?with=access", "", table, handler.GetCampaignCharacters)
	if row = found(t, mine, characterID); row == nil {
		t.Fatalf("the owner does not list their sheet at the table")
	}
	wantAccess(t, "the owner's list", getAccess(t, row), true)
}

func TestACampaignAnswersEachReaderWhatTheyMayDoWithIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	params := map[string]string{"id": campaignID}
	target := "/api/campaign/" + campaignID + "?with=access"

	if status, _ := call(t, player, http.MethodGet, target, "", params, handler.GetCampaign); status != http.StatusForbidden {
		t.Fatalf("an outsider read the campaign with its access: %d", status)
	}
	if _, away := call(t, player, http.MethodGet, "/api/campaign?with=access", "", nil, handler.GetCampaigns); listed(t, away, campaignID) {
		t.Fatalf("an outsider lists the campaign with its access")
	}
	status, own := call(t, dungeonMaster, http.MethodGet, target, "", params, handler.GetCampaign)
	if status != http.StatusOK {
		t.Fatalf("the dungeon master was refused the campaign: %d", status)
	}
	wantAccess(t, "the dungeon master", getAccess(t, getRow(t, own)), true)

	seatPlayer(t, campaignID)
	status, seated := call(t, player, http.MethodGet, target, "", params, handler.GetCampaign)
	if status != http.StatusOK {
		t.Fatalf("a seated player was refused the campaign: %d", status)
	}
	wantAccess(t, "a seated player", getAccess(t, getRow(t, seated)), false)
	_, theirs := call(t, player, http.MethodGet, "/api/campaign?with=access", "", nil, handler.GetCampaigns)
	row := found(t, theirs, campaignID)
	if row == nil {
		t.Fatalf("a seated player does not list the campaign")
	}
	wantAccess(t, "a seated player's list", getAccess(t, row), false)
	_, mine := call(t, dungeonMaster, http.MethodGet, "/api/campaign?with=access", "", nil, handler.GetCampaigns)
	if row = found(t, mine, campaignID); row == nil {
		t.Fatalf("the dungeon master does not list the campaign")
	}
	wantAccess(t, "the dungeon master's list", getAccess(t, row), true)
}

func TestAPageAnswersEachReaderWhatTheyMayDoWithIt(t *testing.T) {
	requireStack(t)
	ensureProfile(t, player, "pip@quillborne.local")
	resourceID := postResource(t, dungeonMaster, `{"kind":"entries","name":"Ledger of debts"}`)
	params := map[string]string{"id": resourceID}
	target := "/api/resource/" + resourceID + "?with=access"
	list := "/api/resource?kind=entries&user_id=" + dungeonMaster.String() + "&with=access"

	if status, _ := call(t, player, http.MethodGet, target, "", params, handler.GetResource); status != http.StatusForbidden {
		t.Fatalf("an outsider read an unshared page with its access: %d", status)
	}
	if _, away := call(t, player, http.MethodGet, list, "", nil, handler.GetResources); listed(t, away, resourceID) {
		t.Fatalf("an outsider lists an unshared page with its access")
	}
	status, own := call(t, dungeonMaster, http.MethodGet, target, "", params, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("the owner was refused their page: %d", status)
	}
	wantAccess(t, "the owner", getAccess(t, getRow(t, own)), true)

	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+player.String()+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}
	status, shared := call(t, player, http.MethodGet, target, "", params, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("a player the page is shared with was refused: %d", status)
	}
	wantAccess(t, "a reader", getAccess(t, getRow(t, shared)), false)
	_, theirs := call(t, player, http.MethodGet, list, "", nil, handler.GetResources)
	row := found(t, theirs, resourceID)
	if row == nil {
		t.Fatalf("a reader does not list the page shared with them")
	}
	wantAccess(t, "a reader's list", getAccess(t, row), false)
	_, mine := call(t, dungeonMaster, http.MethodGet, list, "", nil, handler.GetResources)
	if row = found(t, mine, resourceID); row == nil {
		t.Fatalf("the owner does not list their page")
	}
	wantAccess(t, "the owner's list", getAccess(t, row), true)
}

func TestAPinDoesNotOpenAPageTheReaderCannotRead(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	status, made := call(t, dungeonMaster, http.MethodPost, "/api/resource", `{"kind":"entries","name":"The hidden vault","owner_id":"`+campaignID+`"}`, nil, handler.PostResource)
	if status != http.StatusCreated {
		t.Fatalf("PostResource: %d %+v", status, made.Error)
	}
	pageID := id(t, made)
	params := map[string]string{"id": campaignID}
	status, drawn := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The vale","is_visible":true}`, params, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap: %d %+v", status, drawn.Error)
	}
	mapID := id(t, drawn)
	pin := `{"markers":[{"id":"vault","title":"The hidden vault","kind":"note","x":0.5,"y":0.5,"is_visible":true,"min_zoom":1,"max_zoom":8,"record_kind":"entry","record_id":"` + pageID + `"}]}`
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", pin, map[string]string{"id": campaignID, "map_id": mapID}, handler.PutMap); status != http.StatusOK {
		t.Fatalf("PutMap pin: %d %+v", status, answer.Error)
	}
	_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	row := found(t, seen, mapID)
	markers, _ := row["markers"].([]any)
	if len(markers) != 1 {
		t.Fatalf("a seated player reads the pins %v", row["markers"])
	}
	if marker, _ := markers[0].(map[string]any); marker["record_kind"] != "entry" || marker["record_id"] != pageID {
		t.Fatalf("the pin stands for %v %v, not the page %s", marker["record_kind"], marker["record_id"], pageID)
	}
	if status, _ := call(t, player, http.MethodGet, "/", "", map[string]string{"id": pageID}, handler.GetResource); status == http.StatusOK {
		t.Fatalf("a seated player read a page the dungeon master kept to themself through its pin")
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", map[string]string{"id": pageID}, handler.GetResource); status != http.StatusOK {
		t.Fatalf("the dungeon master could not read the page the pin stands for: %d", status)
	}
}

func TestAPlayerWhoReadsAMapCanNeitherPinNorRevealNorDeleteIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	status, drawn := call(t, dungeonMaster, http.MethodPost, "/", `{"title":"The vale","is_visible":true}`, params, handler.PostMap)
	if status != http.StatusCreated {
		t.Fatalf("PostMap: %d %+v", status, drawn.Error)
	}
	mapParams := map[string]string{"id": campaignID, "map_id": id(t, drawn)}
	_, seen := call(t, player, http.MethodGet, "/?with=access", "", params, handler.GetMaps)
	row := found(t, seen, id(t, drawn))
	access, _ := row["access"].(map[string]any)
	if mask, _ := access["access"].(float64); int(mask)&int(sdb.ACCESS_READ) == 0 || int(mask)&int(sdb.ACCESS_WRITE) != 0 {
		t.Fatalf("a seated player holds %v on the map, not read alone", row["access"])
	}
	pin := `{"markers":[{"id":"camp","title":"Camp","kind":"camp","x":0.5,"y":0.5,"is_visible":true,"min_zoom":1,"max_zoom":8}]}`
	if status, _ := call(t, player, http.MethodPut, "/", pin, mapParams, handler.PutMap); status != http.StatusForbidden {
		t.Fatalf("a player who reads the map dropped a pin: %d", status)
	}
	if status, _ := call(t, player, http.MethodPut, "/", `{"is_visible":false}`, mapParams, handler.PutMap); status != http.StatusForbidden {
		t.Fatalf("a player who reads the map hid it: %d", status)
	}
	if status, _ := call(t, player, http.MethodDelete, "/", "", mapParams, handler.DeleteMap); status != http.StatusForbidden {
		t.Fatalf("a player who reads the map deleted it: %d", status)
	}
	if status, answer := call(t, dungeonMaster, http.MethodPut, "/", pin, mapParams, handler.PutMap); status != http.StatusOK {
		t.Fatalf("the owner could not drop a pin: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodDelete, "/", "", mapParams, handler.DeleteMap); status != http.StatusOK {
		t.Fatalf("the owner could not delete the map: %d", status)
	}
}

func TestASeatedPlayerMakesAnItemOfTheirOwnThatNoOneElseReads(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	itemID := postResource(t, player, `{"kind":"items","name":"Pip's lucky knucklebone"}`)
	params := map[string]string{"id": itemID}

	if status, answer := call(t, player, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("the maker was refused their own item: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("the dungeon master read a player's own item: %d", status)
	}
	if status, _ := call(t, uuid.New(), http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("another player read a player's own item: %d", status)
	}
}

func TestAPlayerSharesTheirItemWithTheDungeonMasterAndTheNextShareReplacesIt(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	itemID := postResource(t, player, `{"kind":"items","name":"Borrowed lockpicks"}`)
	params := map[string]string{"id": itemID}

	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":["`+dungeonMaster.String()+`"],"share_campaigns":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("the maker could not share their item with the dungeon master: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("the dungeon master was refused an item shared with them: %d", status)
	}

	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":["`+uuid.NewString()+`"],"share_campaigns":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("the maker could not share their item with one other player: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("the dungeon master still read an item now shared with another player alone: %d", status)
	}
}

func TestAPlayerSharesTheirItemWithThePartyAndAPlayerAwayFromTheTableReadsNone(t *testing.T) {
	requireStack(t)
	ensureProfile(t, dungeonMaster, "testy@quillborne.local")
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	itemID := postResource(t, player, `{"kind":"items","name":"Party tent"}`)
	params := map[string]string{"id": itemID}

	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":[],"share_campaigns":["`+campaignID+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("the maker could not share their item with the party: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("the dungeon master was refused an item shared with the party: %d", status)
	}

	status, other := call(t, player, http.MethodPost, "/api/campaign", `{"name":"Pip's table `+uuid.NewString()[:8]+`"}`, nil, handler.PostCampaign)
	if status != http.StatusCreated {
		t.Fatalf("PostCampaign: %d %+v", status, other.Error)
	}
	otherID := id(t, other)
	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":[],"share_campaigns":["`+otherID+`"]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("the maker could not share their item with their other party: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("a player away from the table read an item shared with it: %d", status)
	}
	if status, answer := call(t, player, http.MethodPost, "/", `{"email":"testy@quillborne.local"}`, map[string]string{"id": otherID}, handler.PostCampaignPlayer); status != http.StatusCreated {
		t.Fatalf("PostCampaignPlayer: %d %+v", status, answer.Error)
	}
	if status, _ := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetResource); status != http.StatusOK {
		t.Fatalf("a player seated at the party was refused an item shared with it: %d", status)
	}
}

func TestAPlayerAnItemIsSharedWithCannotShareItOn(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	itemID := postResource(t, player, `{"kind":"items","name":"Signet of the Ferryman"}`)
	params := map[string]string{"id": itemID}
	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":["`+dungeonMaster.String()+`"],"share_campaigns":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}

	if status, _ := call(t, dungeonMaster, http.MethodPut, "/", `{"share_users":["`+dungeonMaster.String()+`"],"share_campaigns":["`+campaignID+`"]}`, params, handler.PutResource); status != http.StatusForbidden {
		t.Fatalf("a player the item is shared with shared it on: %d", status)
	}
	status, answer := call(t, player, http.MethodGet, "/", "", params, handler.GetResource)
	if status != http.StatusOK {
		t.Fatalf("the maker was refused their item: %d", status)
	}
	if shared := getRow(t, answer)["share_campaigns"].([]any); len(shared) != 0 {
		t.Fatalf("a refused share reached the party: %v", shared)
	}
}

func TestTheReachedItemsAnswerTheMakerWriteAndAPlayerItIsSharedWithReadAlone(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	itemID := postResource(t, player, `{"kind":"items","name":"Waterskin of the Long Road"}`)
	params := map[string]string{"id": itemID}
	if status, answer := call(t, player, http.MethodPut, "/", `{"share_users":["`+dungeonMaster.String()+`"],"share_campaigns":[]}`, params, handler.PutResource); status != http.StatusOK {
		t.Fatalf("PutResource share: %d %+v", status, answer.Error)
	}
	reach := "/api/resource?kind=items&reach=all&with=access"

	status, mine := call(t, player, http.MethodGet, reach, "", nil, handler.GetResources)
	row := found(t, mine, itemID)
	if status != http.StatusOK || row == nil {
		t.Fatalf("the maker's reached items lack their item: %d", status)
	}
	wantAccess(t, "the maker", getAccess(t, row), true)
	status, theirs := call(t, dungeonMaster, http.MethodGet, reach, "", nil, handler.GetResources)
	if row = found(t, theirs, itemID); status != http.StatusOK || row == nil {
		t.Fatalf("the reached items of the player it is shared with lack the item: %d", status)
	}
	wantAccess(t, "a player it is shared with", getAccess(t, row), false)
}

func TestAMapPostedWithItsLayersAndPinsAnswersThemOnRead(t *testing.T) {
	requireStack(t)
	campaignID := postCampaign(t)
	seatPlayer(t, campaignID)
	params := map[string]string{"id": campaignID}
	pins := `"layers":[{"id":"ground","title":"Ground"}],"markers":[{"id":"camp","title":"Camp","kind":"camp","x":0.5,"y":0.5,"is_visible":true,"min_zoom":1,"max_zoom":8}]`
	post := func(title string, shown bool) string {
		t.Helper()
		body := `{"title":"` + title + `","is_visible":` + fmt.Sprint(shown) + `,` + pins + `}`
		status, made := call(t, dungeonMaster, http.MethodPost, "/", body, params, handler.PostMap)
		if status != http.StatusCreated {
			t.Fatalf("PostMap: %d %+v", status, made.Error)
		}
		return id(t, made)
	}
	shownID := post("The vale", true)
	hiddenID := post("The crypt", false)

	for who, actor := range map[string]uuid.UUID{"the dungeon master": dungeonMaster, "a seated player": player} {
		_, seen := call(t, actor, http.MethodGet, "/", "", params, handler.GetMaps)
		row := found(t, seen, shownID)
		if row == nil {
			t.Fatalf("%s does not list the shown map", who)
		}
		layers, _ := row["layers"].([]any)
		markers, _ := row["markers"].([]any)
		if len(layers) != 1 || len(markers) != 1 {
			t.Fatalf("%s reads layers %v and markers %v, not the ones posted", who, row["layers"], row["markers"])
		}
		if marker, _ := markers[0].(map[string]any); marker["id"] != "camp" {
			t.Fatalf("%s reads the marker %v, not camp", who, marker)
		}
	}
	_, seen := call(t, player, http.MethodGet, "/", "", params, handler.GetMaps)
	if listed(t, seen, hiddenID) {
		t.Fatalf("a seated player lists a hidden map posted with its markers")
	}
	_, all := call(t, dungeonMaster, http.MethodGet, "/", "", params, handler.GetMaps)
	if !listed(t, all, hiddenID) {
		t.Fatalf("the dungeon master does not list the hidden map")
	}
}
