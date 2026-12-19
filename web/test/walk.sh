#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.."

base="${WALK_BASE:-http://localhost:$((5173 + ${SERVER_PORT:-4290} - 4290))}"
[ -n "$(sed -n 's/^SAUTH_DEBUG_USER_ID=//p' ../.env)" ] || { echo "SAUTH_DEBUG_USER_ID is empty in .env: the walk signs in as the debug user"; exit 1; }
curl -sf -o /dev/null "$base/" || { echo "nothing answers at $base: run just dev first"; exit 1; }

failures=()
page=""
root="$(cd .. && pwd)"
session="walk-$(basename "$root")"

nim() { nimon --session "$session" --no-banner "$@" 2>/dev/null; }
js() {
  local out
  if ! out="$(nimon --session "$session" --no-banner eval "() => ($1)" 2>&1)"; then
    echo "$out" >&2
    kill -s TERM $$
  fi
  jq -r . <<<"$out"
}
key() {
  local out
  if ! out="$(nimon --session "$session" --no-banner press "$1" 2>&1)"; then
    echo "$out" >&2
    kill -s TERM $$
  fi
}
goto() {
  nim go about:blank >/dev/null
  nim inspect clear >/dev/null
  nim go "$1" >/dev/null
}
fail() { failures+=("$page: $1"); echo "FAIL $page: $1"; }

wait_for() {
  local tries=0
  until [ "$(js "$1")" = "true" ]; do
    tries=$((tries + 1))
    [ "$tries" -ge 60 ] && { fail "timed out waiting for $2"; return 1; }
    sleep 0.5
  done
}

search_open() { js "document.querySelector('[role=dialog] input[aria-label=\"Search\"]') !== null"; }

expect_search() {
  local want="$1" after="$2" tries=0
  until [ "$(search_open)" = "$want" ]; do
    tries=$((tries + 1))
    [ "$tries" -ge 10 ] && { fail "search dialog open=$(search_open) after $after, wanted $want"; return 1; }
    sleep 0.2
  done
}

check_page() {
  local bar="$1" logged errors warnings w over
  logged="$(nim inspect console)"
  errors="$(jq '[.[] | select(.kind == "error" or .kind == "exception")] | length' <<<"$logged")"
  warnings="$(jq '[.[] | select(.kind == "warn")] | length' <<<"$logged")"
  if [ "${errors:-0}" != "0" ] || [ "${warnings:-0}" != "0" ]; then
    fail "console carries $errors errors and $warnings warnings"
    jq -r '.[] | select(.kind == "error" or .kind == "exception" or .kind == "warn") | "    [\(.kind)] \(.text)"' <<<"$logged"
  fi
  for w in 360 640 900 1280 1600 2000; do
    nim resize "${w}x900" >/dev/null
    over="$(js "Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - window.innerWidth")"
    [ "$over" -gt 0 ] && fail "document is ${over}px wider than the viewport at $w"
  done
  nim resize 1600x900 >/dev/null
  if [ "$bar" = "out" ]; then
    key Meta+k; expect_search false "Cmd K while signed out"
    return 0
  fi
  key Meta+k; expect_search true "Cmd K"
  key Meta+k; expect_search false "a second Cmd K"
  key Meta+k; expect_search true "Cmd K"
  key Escape; expect_search false "Escape"
  [ "$bar" = "bar" ] || return 0
  nim click 'title="Toggle the menu"' >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open .dnd-menu-search') !== null" "the search item at the top of the drawer"
  nim click "css=.dnd-menu-search" >/dev/null
  expect_search true "the drawer search item"
  key Escape; expect_search false "Escape on the drawer search"
  nim click 'title="Toggle the menu"' >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open') === null" "the drawer to close after the search"
}

visit() {
  page="$1"
  goto "$base$1"
  wait_for "$2" "$3" || return 1
  local at
  at="$(js "location.pathname + location.search")"
  [ "$(js "(() => { const want = new URL('$1', location.origin); const held = new URLSearchParams(location.search); return location.pathname === want.pathname && [...want.searchParams].every(([key, value]) => held.get(key) === value) })()")" = "true" ] || { fail "landed on $at"; return 1; }
}

first_href() { js "document.querySelector('$1')?.getAttribute('href') ?? ''"; }

realm_named() { echo "[...document.querySelectorAll('.realm')].find((e) => e.querySelector('.realm-name').textContent.trim() === '$1')"; }

sheet_tool() {
  [ "$(js "document.querySelector('.dnd-drawer-open .sheet-setting') !== null")" = "true" ] || nim click "title=\"Character settings\"" >/dev/null
  wait_for "document.querySelector('.dnd-drawer-open .sheet-setting .sheet-tool') !== null" "the character settings" || return 1
  nim click "css=.dnd-drawer-open .sheet-setting .sheet-tool >> has-text=$1" >/dev/null
}

sheet_layout() {
  [ "$(js "document.querySelector('.dnd-drawer-open .sheet-setting') !== null")" = "true" ] || nim click "title=\"Character settings\"" >/dev/null
  wait_for "document.querySelector('.dnd-drawer-open .sheet-setting [title^=\"$1:\"]') !== null" "the $1 layout in the character settings" || return 1
  nim click "css=.dnd-drawer-open .sheet-setting [title^=\"$1:\"]" >/dev/null
}

close_browser() {
  local tries=0
  nim close --browser >/dev/null
  until [ "$(nimon --no-banner browsers --jq "[.[] | select(.data_dir | endswith(\"/$session\"))] | length")" = "0" ] || [ "$tries" -ge 50 ]; do
    tries=$((tries + 1))
    sleep 0.2
  done
}

trap close_browser EXIT
NIMON_BROWSER=Brave NIMON_BROWSER_ARGS=--disable-features=BackForwardCache nim open "$base/main" --headless --profile "$session" --new-tab --owner $$ >/dev/null

hearth="document.querySelector('.hall-hero-name') !== null && document.querySelector('.dnd-loader') === null"
page="sign in"
goto "$base/main"
wait_for "$hearth" "the hearth as the debug user"
[ "$(js "$hearth")" = "true" ] || { echo "the debug user did not reach the hearth at $(js "location.href")"; exit 1; }
landed="$(js "location.pathname")"
case "$landed" in
  /|/main) ;;
  *) fail "sign in landed on $landed, neither the hearth nor its alias" ;;
esac

visit /main "$hearth" "the hearth" && check_page bar
page="a row the reader holds no grant on"
goto "$base/main/character/00000000-0000-4000-8000-000000000000"
wait_for "location.pathname === '/main' && $hearth" "the not found fallback to send a refused row home"
page="/main at 1280 and 1600"
for w in 1280 1600; do
  nim resize "${w}x900" >/dev/null
  wait_for "document.querySelectorAll('.hall-grid > .dnd-section').length === 3 && document.querySelector('.dnd-loader') === null" "the three hearth regions at $w" || continue
  [ "$(js "document.querySelector('.hall-grid > .hall-hero:first-child .hall-hero-name') !== null")" = "true" ] || fail "no hero over the regions at $w"
  regions="$(js "[...document.querySelectorAll('.hall-grid > .dnd-section')].map((e) => e.getAttribute('aria-label')).join(',')")"
  [ "$regions" = "Campaigns,Characters,Friends" ] || fail "the hearth regions are $regions at $w"
  plates="$(js "document.querySelectorAll('.hall-grid .dnd-panelbox-head').length")"
  [ "$plates" = "0" ] || fail "$plates header plates stand on the hearth at $w"
  gone="$(js "[...document.querySelectorAll('.hall-grid [aria-label]')].map((e) => e.getAttribute('aria-label')).filter((n) => /^(Party|Parties|Cast|Catalog)$/.test(n)).join(',')")"
  [ -z "$gone" ] || fail "the hearth still carries $gone at $w"
  order="$(js "[...document.querySelectorAll('.hall-grid > *')].map((e) => e.classList.contains('hall-hero') ? 'Hero' : e.getAttribute('aria-label')).join(',')")"
  [ "$order" = "Hero,Featured campaign,Campaigns,Characters,Friends" ] || fail "the hearth stands as $order at $w, not the hero, the featured campaign, then campaigns, characters and friends"
  laid="$(js "(() => { const g = document.querySelector('.hall-grid').getBoundingClientRect(); const parts = [...document.querySelectorAll('.hall-grid > *')].map((e) => e.getBoundingClientRect()); const wide = parts.every((e) => Math.abs(e.left - g.left) < 1 && Math.abs(e.right - g.right) < 1); const under = parts.every((e, at) => at === 0 || parts[at - 1].bottom <= e.top); return (wide ? 'wide' : 'narrow') + ':' + (under ? 'stacked' : 'shuffled') })()")"
  [ "${laid%%:*}" = "wide" ] || fail "the hero, the featured campaign and the regions do not span the hearth's width at $w"
  [ "${laid##*:}" = "stacked" ] || fail "the hero, the featured campaign and the regions do not stack in that order at $w"
  [ "$(js "[...document.querySelectorAll('.hall-grid > .dnd-section[aria-label=\"Friends\"] .dnd-section-divide .dnd-button')].some((e) => e.textContent.trim() === 'Add friend') && document.querySelector('.hall-grid #friend-search') === null")" = "true" ] || fail "the friends region carries no Add friend action in its head, or still an inline field, at $w"
  folded="$(js "(() => { const list = document.querySelector('.hall-grid > .dnd-section[aria-label=\"Characters\"] .dnd-section-fold > :first-child'); const cards = [...(list?.querySelectorAll('.dnd-card') ?? [])]; if (cards.length === 0) return 'none'; const bottom = list.parentElement.getBoundingClientRect().bottom; const tops = [...new Set(cards.map((e) => Math.round(e.getBoundingClientRect().top)))].sort((a, b) => a - b); const first = cards.filter((e) => Math.round(e.getBoundingClientRect().top) === tops[0]); return first.every((e) => e.getBoundingClientRect().bottom <= bottom + 1) && (tops.length < 3 || tops[2] >= bottom - 1) ? 'first' : 'more' })()")"
  [ "$folded" != "more" ] || fail "the characters on the hearth open past their first row at $w"
  over="$(js "Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - window.innerWidth")"
  [ "$over" -le 0 ] || fail "the hearth is ${over}px wider than the viewport at $w"
  wide="$(js "[...document.querySelector('.hall-grid').querySelectorAll('*')].filter((e) => { const s = getComputedStyle(e); return (s.overflowX === 'auto' || s.overflowX === 'scroll') && e.scrollWidth > e.clientWidth }).length")"
  [ "$wide" = "0" ] || fail "$wide elements inside the hearth scroll sideways at $w"
  inner="$(js "[...document.querySelector('.hall-grid').querySelectorAll('*')].filter((e) => { const s = getComputedStyle(e); return (s.overflowY === 'auto' || s.overflowY === 'scroll') && e.scrollHeight > e.clientHeight }).length")"
  [ "$inner" = "0" ] || fail "$inner elements inside the hearth scroll within their cell at $w"
  clipped="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); return [...document.querySelectorAll('.hall-grid .dnd-card')].filter((e) => { if (e.closest('.dnd-section-shut')) return false; const r = e.getBoundingClientRect(); return r.right > window.innerWidth + 1 || r.bottom > scroll.scrollHeight + scroll.getBoundingClientRect().top - scroll.scrollTop + 1 }).length })()")"
  [ "$clipped" = "0" ] || fail "$clipped cards on the hearth cannot be reached by the page's own scroll at $w"
  tall="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); return String(Math.ceil(scroll.scrollHeight + scroll.getBoundingClientRect().top)) })()")"
  nim resize "${w}x${tall}" >/dev/null
  nim shot "css=.hall-grid" --clean --file "$root/.nimon/walk/shots/hearth-$w.png" >/dev/null
  nim resize "${w}x900" >/dev/null
done
page="/main at 420"
nim resize 420x900 >/dev/null
if wait_for "$hearth" "the hearth at 420"; then
  hero_laid="$(js "(() => { const box = (s) => document.querySelector(s).getBoundingClientRect(); const inner = (s) => { const e = document.querySelector(s), style = getComputedStyle(e); return e.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight) }; const hero = box('.hall-hero'), word = box('.hall-hero-word'), feature = box('.hall-feature'), picture = box('.hall-feature-picture'), body = box('.hall-feature-body'); return [Math.abs(word.width - inner('.hall-hero')) < 1, feature.top >= hero.bottom, picture.bottom <= body.top && Math.abs(picture.width - inner('.hall-feature')) < 1 && Math.abs(body.width - inner('.hall-feature')) < 1].join(',') })()")"
  [ "${hero_laid%%,*}" = "true" ] || fail "the greeting and the name do not take the hero's full width at 420"
  [ "$(cut -d, -f2 <<<"$hero_laid")" = "true" ] || fail "the featured campaign does not follow under the greeting at 420"
  [ "${hero_laid##*,}" = "true" ] || fail "the featured campaign's picture does not stack over its name at the feature's full width at 420"
fi
nim resize 1600x900 >/dev/null

page="add a friend"
nim click 'title="Add a friend by email"' >/dev/null
if wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Add a friend' && document.querySelector('#friend-search') !== null" "the add a friend dialog from the friends head"; then
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the add a friend dialog to close"
fi

page="the chat drawer"
nim click 'title="Toggle the chat"' >/dev/null
if wait_for "document.querySelector('.dnd-shell-chat-open .dnd-sidebar-end textarea') !== null" "the chat panel with its composer"; then
  [ "$(js "document.querySelector('.dnd-sidebar-end #friend-search') === null && ![...document.querySelectorAll('.dnd-sidebar-end [role=tab]')].some((e) => e.textContent.trim().startsWith('Party'))")" = "true" ] || fail "the chat drawer still carries the party"
  nim click 'title="Your roll statistics"' >/dev/null
  wait_for "document.querySelectorAll('.dnd-sidebar-end .pane-stats .dnd-stat').length === 10" "the ten roll statistics over the roll history"
  nim click 'title="Your roll statistics"' >/dev/null
  wait_for "document.querySelector('.dnd-sidebar-end .pane-stats') === null" "the roll statistics to fold away"
  nim click 'title="Toggle the menu"' >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open') !== null && document.querySelector('.dnd-shell-chat-open') === null" "the menu to open and the chat to close"
  nim click 'title="Toggle the chat"' >/dev/null
  wait_for "document.querySelector('.dnd-shell-chat-open') !== null && document.querySelector('.dnd-shell-menu-open') === null" "the chat to open and the menu to close"
  nim click 'title="Toggle the chat"' >/dev/null
  wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
fi

page="encounter tracker"
campaign_id="$(js "(async () => { const { postCampaign } = await import('/src/lib/api/index.ts'); return postCampaign({ name: 'Walk Table', description: '', is_active: true, settings: { allow_character_editing: true, share_character_sheets: true, private_notes: true, experience_mode: 'milestone' } }) })()")"
walk_hero_id=""
[ -n "$campaign_id" ] && walk_hero_id="$(js "(async () => { const { postCharacter } = await import('/src/lib/api/index.ts'); const { getAbilities, getEmptyCharacter } = await import('/src/lib/engine.ts'); const { getSystemStack } = await import('/src/lib/rules/system.ts'); const empty = getEmptyCharacter(); const system = await getSystemStack(empty.systems); return postCharacter({ ...empty, info: { ...empty.info, name: 'Walk Hero' }, abilities: getAbilities(Object.fromEntries(system.attributes.map((spec) => [spec.id, spec.default]))) }, {}, '$campaign_id') })()")"
if [ -z "$campaign_id" ] || [ -z "$walk_hero_id" ]; then
  fail "the debug player could not set up a campaign of its own with a sheet in it to track an encounter in"
else
  rows="[...document.querySelectorAll('.fray-row')]"
  goto "$base/main/campaign/$campaign_id?tab=encounter"
  wait_for "document.querySelector('.fray') !== null && document.querySelector('.dnd-loader') === null" "the encounter tab"
  encounter_id="$(js "(async () => { const { postCampaignEncounter } = await import('/src/lib/api/index.ts'); return postCampaignEncounter('$campaign_id', { title: 'Walk Ambush', is_active: true, is_known: true, round: 3, turn: 1, combatants: [{ id: 'w1', name: 'Goblin Cutter', kind: 'npc', npc_id: 'w-n1', initiative: 8, hit_points: 5, max_hit_points: 12, conditions: ['prone'], is_hit_points_known: true }, { id: 'w2', name: 'Walk Hero', kind: 'character', character_id: 'w-c1', initiative: 17, hit_points: 22, max_hit_points: 30, conditions: [], is_hit_points_known: true }, { id: 'w3', name: 'Dire Wolf', kind: 'npc', npc_id: 'w-n2', initiative: 12, hit_points: 9, max_hit_points: 26, conditions: [], is_hit_points_known: true }, { id: 'w4', name: 'Goblin Warrior 1', kind: 'monster', monster_slug: 'goblin-warrior', armor_class: 15, modifier: 2, initiative: 4, hit_points: 10, max_hit_points: 10, conditions: [], is_hit_points_known: false }] }) })()")"
  wait_for "(() => { const pick = document.querySelector('#fray-chosen'); if (!pick?.querySelector('option[value=\"$encounter_id\"]')) return false; pick.value = '$encounter_id'; pick.dispatchEvent(new Event('change', { bubbles: true })); return true })()" "the new encounter in the picker"
  if wait_for "$rows.length === 4 && document.querySelector('.fray').textContent.includes('Walk Ambush')" "the combatants to stream into the tracker"; then
    order="$(js "$rows.map((e) => e.querySelector('.fray-initiative').textContent.trim()).join(',')")"
    [ "$order" = "17,12,8,4" ] || fail "the combatants stand in $order, not in initiative order 17,12,8,4"
    current="$(js "String($rows.findIndex((e) => e.getAttribute('aria-current') === 'step'))")"
    [ "$current" = "1" ] || fail "turn 1 of the round points at row $current, not at the second in initiative order"
    [ "$(js "document.querySelector('.fray').textContent.includes('Walk Ambush')")" = "true" ] || fail "the tracker does not name the encounter it lists"
    [ "$(js "document.querySelector('.fray').textContent.includes('Round 3')")" = "true" ] || fail "the tracker does not show round 3"
    nim click 'title="Toggle the chat"' >/dev/null
    nim click 'title="The order of the fight"' >/dev/null
    wait_for "document.querySelectorAll('.dnd-sidebar-end .pane-order .order-row').length > 0" "the order of the fight in the chat drawer"
    nim click 'title="Toggle the chat"' >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close after the order"
    wait_for "(async () => { const held = await (await fetch('/sources/systems/monsters/dnd5e.json')).json(); const read = document.querySelector('.fray-difficulty')?.textContent ?? ''; return held.difficulties.some((one) => read.includes(one.name)) })()" "a difficulty from the monster system for the goblin against the party"
  fi
  js "(async () => { const { deleteCampaignEncounter } = await import('/src/lib/api/index.ts'); await deleteCampaignEncounter('$campaign_id', '$encounter_id'); return true })()" >/dev/null
  wait_for "!document.querySelector('.fray').textContent.includes('Walk Ambush')" "the struck encounter to leave the tracker"
fi

page="menu"
if [ -n "$campaign_id" ]; then
  open_menu() { js "(async () => { const { uiStore } = await import('/src/lib/stores/ui.store.ts'); uiStore.openMenu(); return null })()" >/dev/null; }
  part() { echo "document.querySelector('.dnd-menu section[aria-label=\"$1\"]')"; }
  fold_named() { echo "[...($(part "$1"))?.querySelectorAll('.dnd-fold') ?? []].find((e) => e.querySelector('.dnd-fold-title')?.textContent.trim() === '$2')"; }

  for stop in "Characters|/main|#characters" "Monsters|/main/monsters|" "Bestiary|/main/bestiary|" "Spells|/main/spells|" "Items|/main/items|" "Vehicles|/main/vehicles|" "Maps|/main/maps|" "Places|/main/places|" "Sessions|/main/sessions|"; do
    IFS='|' read -r title path hash <<<"$stop"
    goto "$base/main"
    open_menu
    lower="$(tr '[:upper:]' '[:lower:]' <<<"$title")"
    opener="$(part Content)?.querySelector('[title=\"Open the $lower\"]')"
    if wait_for "$opener != null" "the list button of $title under Content"; then
      js "$opener.click() ?? null" >/dev/null
      wait_for "location.pathname === '$path' && location.hash === '$hash'" "the list $title opens from Content"
      [ "$title" = Bestiary ] && wait_for "document.querySelector('.dnd-shell-hold .pages, .dnd-shell-hold .dnd-empty') !== null" "the reader's own beasts or the empty bestiary"
    fi
  done

  goto "$base/main"
  open_menu
  beasts="$(fold_named Content Monsters)"
  if wait_for "$beasts != null" "the Monsters fold under Content"; then
    js "$beasts.querySelector('.dnd-fold-head').click() ?? null" >/dev/null
    wait_for "$beasts.classList.contains('dnd-fold-open') && $beasts.querySelector('.dnd-loader') === null" "the Monsters fold to open on its tree"
    wait_for "(new URLSearchParams(location.search).get('folds') ?? '').split(',').includes('monsters')" "the open Monsters fold kept in the address"
    goto "$(js "location.href")"
    open_menu
    wait_for "$beasts?.classList.contains('dnd-fold-open') === true" "an open fold stays open after a reload"
  fi

  goto "$base/main/campaign/$campaign_id"
  open_menu
  fleet="$(part 'In play')?.querySelector('[title=\"Open the vehicles\"]')"
  if wait_for "$fleet != null" "the campaign's Vehicles under In play"; then
    js "$fleet.click() ?? null" >/dev/null
    wait_for "location.pathname === '/main/campaign/$campaign_id/vehicles'" "the campaign's vehicles open from In play"
  fi
  goto "$base/main/campaign/$campaign_id"
  open_menu
  charts="$(part 'In play')?.querySelector('[title=\"Open the maps\"]')"
  if wait_for "$charts != null" "the campaign's Maps under In play"; then
    js "$charts.click() ?? null" >/dev/null
    wait_for "location.pathname === '/main/campaign/$campaign_id' && new URLSearchParams(location.search).get('tab') === 'maps'" "the campaign's maps open from In play"
  fi
  wait_for "$(fold_named 'In play' Bestiary) != null" "the campaign's Bestiary under In play"

  goto "$base/main"
  open_menu
  news="[...($(part Lore))?.querySelectorAll('.dnd-tree-stem') ?? []].find((e) => e.textContent.trim() === 'What is new')"
  if wait_for "$news != null" "What is new at the end of Lore"; then
    js "$news.click() ?? null" >/dev/null
    wait_for "location.pathname === '/main/changelog'" "the changelog opens from Lore"
  fi

  goto "$base/main"
  js "(async () => { const { deleteCampaign, deleteCharacter } = await import('/src/lib/api/index.ts'); if ('$walk_hero_id') await deleteCharacter('$walk_hero_id'); await deleteCampaign('$campaign_id'); return true })()" >/dev/null
fi

page="/main"
goto "$base/main"
roll_card="document.querySelector('.hall-grid > .dnd-section[aria-label=\"Characters\"] .dnd-card')"
wait_for "$roll_card?.querySelector('.dnd-card-title') != null" "a character on the hearth"
hero="$(js "$roll_card.querySelector('.dnd-card-title').textContent.trim()")"
js "$roll_card.click() ?? null" >/dev/null
wait_for "location.pathname.startsWith('/main/character/')" "the character sheet"
sheet="$(js "location.pathname")"
campaign_card="document.querySelector('section[aria-label=\"Campaigns\"] .dnd-card')"

if visit "$sheet" "document.querySelector('.sheet-name')?.textContent.trim() === '$hero'" "$hero's sheet"; then
  check_page bar
  crown_pickers="$(js "document.querySelector('.sheet-crown').querySelectorAll('select, .trace').length")"
  [ "$crown_pickers" = "0" ] || fail "the crown carries $crown_pickers frame picker controls"
  crown_names="$(js "/\b(Arch|Round|Square|Shield)\b/.test(document.querySelector('.sheet-crown').textContent)")"
  [ "$crown_names" = "false" ] || fail "the crown names a frame"
  layout_worn="$(js "document.querySelector('.sheet-board, .sheet-grid') ? 'One page' : 'Tabs'")"
  sheet_layout "One page"
  if wait_for "document.querySelector('.sheet-board-desk.sheet-tabs .sheet-desk') !== null" "the whole sheet on one page from the layout toggle"; then
    stat_boxes=".sheet-vitals .dnd-stat, .sheet-stats > .dnd-stat"
    lacking="$(js "(() => { const held = [...document.querySelectorAll('$stat_boxes')].map((e) => e.querySelector('.dnd-stat-name').textContent.trim()); return ['Initiative', 'Armor', 'Proficiency', 'Speed'].filter((name) => !held.includes(name)).join(', ') })()")"
    [ -z "$lacking" ] || fail "the sheet carries no stat box for $lacking"
    strip="$(js "/defen[cs]es/i.test(document.querySelector('.sheet-board-left')?.textContent ?? '')")"
    [ "$strip" = "true" ] || fail "the defences block does not stand in the sheet's left column"
    for w in 1280 1600 2000; do
      nim resize "${w}x900" >/dev/null
      spill="$(js "[...document.querySelectorAll('$stat_boxes')].flatMap((box) => [...box.querySelectorAll('*')].filter((e) => e.children.length === 0 && e.textContent.trim() && (() => { const b = box.getBoundingClientRect(), r = e.getBoundingClientRect(); return r.left < b.left - 1 || r.right > b.right + 1 })())).map((e) => e.textContent.trim()).join(', ')")"
      [ -z "$spill" ] || fail "the stat titles run outside their boxes at $w: $spill"
      short="$(js "String(Math.round(document.querySelector('.sheet-board').getBoundingClientRect().right - document.querySelector('.sheet-board-desk').getBoundingClientRect().right))")"
      [ "$short" = "0" ] || fail "the tabs panel stops ${short}px short of the board's right edge at $w"
      ragged="$(js "(() => { const end = (s) => Math.round(document.querySelector(s).getBoundingClientRect().bottom); return Math.abs(end('.sheet-board-left') - end('.sheet-board-skills')) + Math.abs(end('.sheet-board-under') - end('.sheet-board-desk')) })()")"
      [ "$ragged" = "0" ] || fail "the one page columns end ${ragged}px apart at $w"
    done
    nim resize 1600x900 >/dev/null
  fi
  sheet_layout "Tabs"
  wait_for "document.querySelector('.sheet-nav [role=tab][aria-selected=true]') !== null && document.querySelector('.sheet-board, .sheet-grid') === null" "the tabbed sheet from the layout toggle"
  sheet_tool "Portrait frame"
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Portrait frame'" "the frame dialog from the sheet's tools"
  crown_clip="document.querySelector('.sheet-crown .dnd-portrait-glass').getAttribute('style')"
  taken="$(js "document.querySelector('.trace-lit .trace-name').textContent.trim()")"
  worn="$(js "$crown_clip")"
  js "[...document.querySelectorAll('.trace')].find((e) => !e.classList.contains('trace-lit')).click() ?? null" >/dev/null
  [ "$(js "$crown_clip")" = "$worn" ] && fail "the crown keeps $worn after another frame is chosen"
  [ "$(js "document.querySelector('.trace-lit .trace-name').textContent.trim()")" = "$taken" ] && fail "the dialog still lights $taken after another frame is chosen"
  js "[...document.querySelectorAll('.trace')].find((e) => e.querySelector('.trace-name').textContent.trim() === '$taken').click() ?? null" >/dev/null
  [ "$(js "$crown_clip")" = "$worn" ] || fail "the crown does not return to $worn when $taken is chosen back"
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the frame dialog to close"

  nim click 'title="Change design"' >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Theme'" "the theme dialog from the gear by the name"
  worn_theme="$(js "document.documentElement.getAttribute('data-theme')")"
  worn_realm="$(js "document.querySelector('.realm-lit .realm-name').textContent.trim()")"
  js "$(realm_named "Grove").click() ?? null" >/dev/null
  [ "$(js "document.documentElement.getAttribute('data-theme')")" = "grove" ] || fail "the document does not wear grove after Grove is chosen"
  [ "$(js "$(realm_named "Grove").getAttribute('aria-pressed')")" = "true" ] || fail "the dialog does not light Grove after it is chosen"
  js "$(realm_named "$worn_realm").click() ?? null" >/dev/null
  [ "$(js "document.documentElement.getAttribute('data-theme')")" = "$worn_theme" ] || fail "the document does not return to $worn_theme when $worn_realm is chosen back"
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the theme dialog to close"

  sheet_tool "Import sources"
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Character sources'" "the sources dialog from the sheet's tools"
  dialog="document.querySelector('[role=dialog]')"
  raw="$(js "[...$dialog.querySelectorAll('button')].filter((e) => !/dnd-/.test(e.className)).length")"
  [ "$raw" = "0" ] || fail "the sources dialog carries $raw raw buttons"
  emoji="$(js "/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}\u{2B00}-\u{2BFF}]/u.test($dialog.textContent)")"
  [ "$emoji" = "false" ] || fail "the sources dialog carries an emoji"
  painted="$(js "[...$dialog.querySelectorAll('*')].filter((e) => /#[0-9a-f]{3}|rgb/i.test(e.getAttribute('style') ?? '')).length")"
  [ "$painted" = "0" ] || fail "the sources dialog paints $painted elements with a literal colour"
  nim click 'role=button[name="Import a source"]' >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Import a character source'" "the import dialog"
  [ "$(js "document.querySelector('#source-file') !== null")" = "true" ] || fail "the import dialog carries no file field"
  key Escape
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Character sources'" "the sources dialog after Escape on the import dialog"
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the sources dialog to close"

  nim click 'title="Change design"' >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Theme'" "the theme dialog before the tabbed sheet"
  worn_realm="$(js "document.querySelector('.realm-lit .realm-name').textContent.trim()")"
  js "$(realm_named "Grove").click() ?? null" >/dev/null
  key Escape
  if wait_for "document.querySelector('#dialog-title') === null && document.documentElement.getAttribute('data-theme') === 'grove' && document.querySelector('.sheet-crown .sheet-name')?.textContent.trim() === '$hero' && document.querySelector('.sheet-nav [role=tab]') !== null" "the tabbed sheet under Grove"; then
    nav_hp="$(js "/\d+\/\d+/.test(document.querySelector('.sheet-nav .sheet-pills')?.textContent ?? '')")"
    [ "$nav_hp" = "true" ] || fail "the nav of the tabbed sheet shows no hit point figure"
    nav_ac="$(js "/Armor \d+/.test(document.querySelector('.sheet-nav .sheet-pills')?.textContent ?? '')")"
    [ "$nav_ac" = "true" ] || fail "the nav of the tabbed sheet shows no armor class figure"
    js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); scroll.scrollTop = scroll.scrollHeight; return null })()" >/dev/null
    nav_held="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll').getBoundingClientRect(), nav = document.querySelector('.sheet-nav').getBoundingClientRect(); return nav.top >= scroll.top - 1 && nav.bottom <= scroll.bottom + 1 })()")"
    [ "$nav_held" = "true" ] || fail "the nav of the tabbed sheet leaves the view when the sheet is scrolled"
    for leaf in Overview Actions Spells Features Items Story; do
      nim click "css=.sheet-nav >> role=tab[name=\"$leaf\"][exact]" >/dev/null
      wait_for "document.querySelector('.sheet-nav [role=tab][aria-selected=true]')?.textContent.trim() === '$leaf' && document.querySelectorAll('.sheet-page .sheet-leaf').length === 1 && document.querySelector('.sheet-page .sheet-leaf').children.length > 0" "the $leaf page of the tabbed sheet"
      case "$leaf" in
        Overview)
          [ "$(js "document.querySelector('.sheet-page .sheet-vitals .vitals .vitals-bar .dnd-meter') !== null && document.querySelector('.vitals-potion') === null")" = "true" ] || fail "the hit point tile of the vitals row shows no flat bar, or still a potion"
          [ "$(js "document.querySelectorAll('.sheet-page .dnd-conditions-chips .dnd-chip').length > 0")" = "true" ] || fail "the overview of the tabbed sheet lists no conditions to set"
          paired="$(js "(() => { const names = [...document.querySelectorAll('.sheet-page .skills .name:not(.head)')].slice(0, 2).map((e) => Math.round(e.getBoundingClientRect().top)); return names.length === 2 && names[0] === names[1] })()")"
          [ "$paired" = "true" ] || fail "the skills of the tabbed sheet do not run in two columns at 1600"
          lone="$(js "(() => { const rolls = [...document.querySelectorAll('.sheet-page .skills [title^=\"Roll \"], .sheet-page .saves [title^=\"Roll \"]')]; return rolls.length > 0 && rolls.every((e) => e.tagName === 'BUTTON' && /^[+-]\d+$/.test(e.textContent.trim())) && document.querySelectorAll('.sheet-page .skills button .name, .sheet-page .saves button .save-short').length === 0 })()")"
          [ "$lone" = "true" ] || fail "a skill or save row rolls from more than its figure"
          level="$(js "(() => { const columns = [...document.querySelectorAll('.sheet-page .sheet-columns > *')].map((e) => Math.round((e.classList.contains('sheet-stack') ? e.lastElementChild : e).getBoundingClientRect().bottom)); return columns.length === 3 && columns.every((bottom) => Math.abs(bottom - columns[0]) <= 1) })()")"
          [ "$level" = "true" ] || fail "the columns of the overview do not all reach the foot of the row at 1600"
          ;;
        Actions)
          wait_for "document.querySelector('.sheet-page .dnd-attacks .dnd-attack .dnd-attack-figure b, .sheet-page .groups .note, .sheet-page .forms, .sheet-page .special') !== null && document.querySelector('.sheet-page .dnd-table') === null" "the attack cards with their figures, or the line that says there are none"
          beside="$(js "(() => { const uses = document.querySelector('.sheet-page .forms .dnd-uses'), groups = document.querySelector('.sheet-page .groups'); return !uses || uses.getBoundingClientRect().left >= groups.getBoundingClientRect().right })()")"
          [ "$beside" = "true" ] || fail "the limited use features do not stand beside the attack cards at 1600"
          ;;
        Spells)
          if [ "$(js "document.querySelectorAll('.sheet-page .spell').length > 0")" = "true" ]; then
            stuck="$(js "getComputedStyle(document.querySelector('.sheet-page .casting')).position")"
            [ "$stuck" = "sticky" ] || fail "the casting panel of the spells page is $stuck, not sticky"
            heads="$(js "String(document.querySelectorAll('.sheet-page .list .divider').length)")"
            js "document.querySelector('.sheet-page .filter .dnd-chip:nth-child(2)').click() ?? null" >/dev/null
            wait_for "document.querySelectorAll('.sheet-page .list > .divider').length < $heads || $heads <= 1" "the level chip to narrow the spell list to one level"
            js "document.querySelector('.sheet-page .filter .dnd-chip').click() ?? null" >/dev/null
            js "document.querySelector('.sheet-page .spell .spell-title .dnd-button').click() ?? null" >/dev/null
            wait_for "document.querySelector('.sheet-page .spell .spell-detail') !== null" "a spell row to open its detail"
            linked="$(js "fetch('/api/character/' + location.pathname.split('/')[3]).then((r) => r.json()).then((b) => String((b.data ?? b).character.spells.some((s) => s.spell_id)))")"
            if [ "$linked" = "true" ]; then
              wait_for "document.querySelector('.sheet-page .spell-name .spell-sub + .spell-sub') !== null" "a linked spell row to show its casting time, range, duration and components"
              timed="[...document.querySelectorAll('.sheet-page .filter .dnd-chip')].find((e) => ['Action', 'Bonus action', 'Reaction', 'Ritual', 'Longer'].includes(e.textContent.trim()))"
              wait_for "$timed !== undefined" "a casting time chip over the spell list"
              js "$timed.click() ?? null" >/dev/null
              wait_for "(() => { const titles = [...document.querySelectorAll('.sheet-page .spell-title')]; return titles.length > 0 && titles.every((e) => e.parentElement.querySelector('.spell-sub + .spell-sub') !== null) })()" "the casting time chip to keep only the spells whose row says it"
              js "[...document.querySelectorAll('.sheet-page .filter .dnd-chip')].find((e) => e.textContent.trim() === 'Any').click() ?? null" >/dev/null
            fi
          fi
          ;;
        Features)
          if [ "$(js "document.querySelectorAll('.sheet-page .dnd-features-grid .dnd-fold').length > 0")" = "true" ]; then
            folds="document.querySelectorAll('.sheet-page .dnd-features-grid .dnd-fold').length"
            all="$(js "String($folds)")"
            js "document.querySelector('.sheet-page .dnd-features-kinds .dnd-chip:nth-child(2)').click() ?? null" >/dev/null
            wait_for "$folds <= $all && document.querySelector('.sheet-page .dnd-features-kinds .dnd-chip:nth-child(2)').getAttribute('aria-pressed') !== 'false'" "the kind chip to filter the features"
            js "document.querySelector('.sheet-page .dnd-features-kinds .dnd-chip').click() ?? null" >/dev/null
          fi
          ;;
        Items)
          [ "$(js "document.querySelector('.sheet-page .root') !== null")" = "true" ] || fail "the items page of the tabbed sheet shows no inventory"
          ;;
        Story)
          prose="$(js "(() => { const text = document.querySelector('.sheet-page .dnd-story-text'); return text !== null && document.querySelector('.sheet-page .dnd-story-side #character-notes') !== null && text.getBoundingClientRect().right <= document.querySelector('.sheet-page .dnd-story-side').getBoundingClientRect().left })()")"
          [ "$prose" = "true" ] || fail "the story page does not set the prose beside the notes at 1600"
          if [ "$(js "document.querySelector('.sheet-crown .sheet-face img') !== null")" = "true" ]; then
            wait_for "document.querySelector('.sheet-page .dnd-story-side .dnd-story-picture img') !== null" "the portrait among the pictures beside the prose"
            js "document.querySelector('.sheet-page .dnd-story-picture').click() ?? null" >/dev/null
            wait_for "document.querySelector('.gallery .gallery-glass img') !== null" "a picture of the story to open the gallery"
            key Escape
            wait_for "document.querySelector('.gallery') === null" "the gallery to close"
          fi
          ;;
      esac
    done
    nim click 'css=.sheet-nav >> role=tab[name="Overview"][exact]' >/dev/null
    wait_for "document.querySelector('.sheet-nav [role=tab][aria-selected=true]')?.textContent.trim() === 'Overview' && document.querySelector('.sheet-page .sheet-vitals') !== null" "the overview of the tabbed sheet after Story"
    nim click 'css=[title="Roll history"]' >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') !== null" "the chat drawer from the roll history tool"
    nim click 'css=[title="Roll history"]' >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
    nim resize 420x900 >/dev/null
    tab_shown="(() => { const list = document.querySelector('.sheet-nav .dnd-pagetab-list'), on = list?.querySelector('[role=tab][aria-selected=true]'); if (!on) return ''; const b = list.getBoundingClientRect(), a = on.getBoundingClientRect(); return a.left >= b.left - 1 && a.right <= b.right + 1 ? on.textContent.trim() : '' })()"
    for leaf in Items Story Actions; do
      js "[...document.querySelectorAll('.sheet-nav [role=tab]')].find((e) => e.textContent.trim() === '$leaf').click() ?? null" >/dev/null
      wait_for "$tab_shown === '$leaf'" "the $leaf tab in view of the narrow tab row once chosen"
    done
    nim resize 1600x900 >/dev/null
    emblem="$(js "(() => { const img = document.querySelector('.sheet-crown .sheet-face img'); if (!img?.getAttribute('src')?.startsWith('/sources/art/')) return 'no art emblem'; for (let at = img; at && !at.classList.contains('sheet-face'); at = at.parentElement) if (getComputedStyle(at).maskImage !== 'none' && !at.classList.contains('dnd-portrait-glass')) return 'a mask of its own'; return getComputedStyle(img).filter.includes('dnd-fx-emblem') ? 'keyed' : 'its dark ground' })()")"
    [ "$emblem" = "keyed" ] || fail "the crest of the tabbed sheet shows $emblem, not the art emblem keyed off its dark ground inside the portrait frame alone"
    page="/main/monsters/adult-red-dragon under Grove"
    goto "$base/main/monsters/adult-red-dragon"
    if wait_for "document.querySelector('.dnd-monster') !== null" "the SRD Adult Red Dragon under Grove"; then
      flat="$(js "(() => { const block = document.querySelector('.dnd-monster'); const s = getComputedStyle(block); return s.backgroundImage === 'none' && s.boxShadow === 'none' && [...block.querySelectorAll('*')].every((e) => getComputedStyle(e).textShadow === 'none') })()")"
      [ "$flat" = "true" ] || fail "the monster block keeps a gradient, a rim or a lettering shadow under Grove"
    fi
    page="$sheet"
    goto "$base$sheet"
    wait_for "document.querySelector('.sheet-crown .sheet-name')?.textContent.trim() === '$hero'" "the tabbed sheet after the flat monster block"
  fi
  nim click 'title="Change design"' >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Theme'" "the theme dialog from the tabbed sheet"
  js "$(realm_named "$worn_realm").click() ?? null" >/dev/null
  key Escape
  wait_for "document.querySelector('#dialog-title') === null && document.documentElement.getAttribute('data-theme') === '$worn_theme'" "the sheet when $worn_realm is chosen back"
  if [ -n "$layout_worn" ]; then
    sheet_layout "$layout_worn"
    wait_for "document.querySelector('.dnd-shell-drop [aria-pressed=true][title^=\"$layout_worn:\"]') !== null" "the $layout_worn layout chosen back"
  fi
fi

page="George's gear under Grove"
george_id="$(js "fetch('/api/character').then((r) => r.json()).then((b) => (b.data ?? b).find((one) => (one.metadata?.name ?? one.name) === 'George Gloomie')?.id ?? '')")"
if [ -z "$george_id" ]; then
  fail "no George Gloomie in the local table to walk the gear figure on"
else
  worn_theme="$(js "document.documentElement.getAttribute('data-theme')")"
  js "import('/src/lib/dialogs/theme.ts').then((m) => { m.setTheme('grove'); return true })" >/dev/null
  goto "$base/main/character/$george_id"
  wait_for "document.querySelector('.sheet-nav [role=tab]') !== null" "George's tabbed sheet"
  nim click 'css=.sheet-nav >> role=tab[name="Items"][exact]' >/dev/null
  pins=".sheet-page .figure .figure-slot"
  if wait_for "document.querySelectorAll('$pins').length > 0 && document.querySelector('.sheet-page .worn') !== null" "the gear figure beside the equipped items"; then
    check_page plain
    slots="$(js "fetch('/sources/systems/dnd5e.json').then((r) => r.json()).then((s) => String(s.items.slots.length))")"
    drawn="$(js "String(document.querySelectorAll('$pins').length)")"
    [ "$drawn" = "$slots" ] || fail "the gear figure draws $drawn pins for the $slots body slots of the system"
    [ "$(js "document.querySelector('.figure-slot[data-slot=\"mainhand\"]')?.classList.contains('figure-slot-held') && !document.querySelector('.figure-slot[data-slot=\"head\"]')?.classList.contains('figure-slot-held')")" = "true" ] || fail "the gear figure does not fill the main hand pin for Old Smoulder and leave the head empty"
    beside="$(js "document.querySelector('.sheet-page .figure').getBoundingClientRect().right <= document.querySelector('.sheet-page .worn').getBoundingClientRect().left")"
    [ "$beside" = "true" ] || fail "the gear figure does not stand beside the equipped items at 1600"
    nim click 'css=.figure-slot[data-slot="offhand"] .figure-box' >/dev/null
    wait_for "document.querySelector('.dnd-drawer-open')?.textContent.includes('Warded Wooden Shield') && document.querySelector('.figure-slot-on') === null" "the off hand pin to open the shield in the detail panel, choosing nothing"
    key Escape
    wait_for "document.querySelector('.dnd-drawer-open') === null" "the detail panel to slide out"
    js "[...document.querySelectorAll('.sheet-page .card .dnd-chip')].find((e) => e.textContent.trim() === 'Main hand').click() ?? null" >/dev/null
    wait_for "location.hash === '#main-hand'" "the main hand chip of Old Smoulder to reach its row by its hash"
    nim click 'css=.sheet-nav >> role=tab[name="Story"][exact]' >/dev/null
    wait_for "document.querySelector('.sheet-page #character-notes')?.textContent.includes('Ledger: the imp at the gate')" "George's notes in their block editor on the Story tab"
  fi

  page="George's statistics under Grove"
  used="fetch('/api/character/$george_id').then((r) => r.json()).then((b) => String((b.data ?? b).character.feats.find((one) => one.id === 'hidden-step')?.use_count ?? 0))"
  goto "$base/main/character/$george_id"
  wait_for "document.querySelector('.sheet-nav [role=tab]') !== null" "George's tabbed sheet"
  nim click 'css=.sheet-nav >> role=tab[name="Actions"][exact]' >/dev/null
  card="[...document.querySelectorAll('.sheet-page .dnd-uses')].find((e) => e.textContent.includes('Hidden Step'))"
  if wait_for "$card?.querySelector('.dnd-uses-stamp') != null" "the Hidden Step card with its last use under it"; then
    js "import('/src/lib/engine.ts').then((m) => { m.putFeatureSpent('hidden-step', 0); return true })" >/dev/null
    before="$(js "$used")"
    nim click 'css=[title="Use Hidden Step"]' >/dev/null
    wait_for "$used.then((n) => Number(n) === $before + 1)" "the use count of Hidden Step to rise from $before and reach the vault"
    wait_for "/^Last used .+ · $((before + 1)) uses?$/.test($card.querySelector('.dnd-uses-stamp').textContent.trim())" "the quiet line of Hidden Step to show the new count"
    js "import('/src/lib/engine.ts').then((m) => { m.putFeatureSpent('hidden-step', 0); return true })" >/dev/null
  fi
  js "import('/src/lib/dialogs/theme.ts').then((m) => { m.setTheme('$worn_theme'); return true })" >/dev/null
fi

page="/main/character/0dead000-0000-4000-8000-000000000000"
goto "$base$page"
wait_for "location.pathname === '$page' && document.querySelector('.sheet-alarm[role=alert]')?.textContent.trim() === 'That character does not exist, or it is not shared with you.' && document.querySelector('.sheet-crown') === null" "the unknown character message in place of the sheet"

visit /main "$hearth" "the hearth"
if [ "$(js "$campaign_card !== null")" = "true" ]; then
  js "$campaign_card.click() ?? null" >/dev/null
  wait_for "location.pathname.startsWith('/main/campaign/')" "a campaign"
  if visit "$(js "location.pathname")" "document.querySelector('.dnd-shell-chip') !== null && document.querySelector('.dnd-loader') === null" "the campaign"; then
    campaign_page="$page"
    page="campaign drawers"
    nim click 'title="Toggle the menu"' >/dev/null
    wait_for "document.querySelector('.dnd-shell-menu-open .dnd-sidebar-start .dnd-menu') !== null" "the navigator drawer on the campaign"
    wait_for "/Campaigns/.test(document.querySelector('.dnd-sidebar-start .dnd-menu').textContent)" "the campaigns section in the campaign drawer"
    nim click 'title="Toggle the menu"' >/dev/null
    wait_for "document.querySelector('.dnd-shell-menu-open') === null" "the navigator drawer to close"
    nim click 'title="Toggle the chat"' >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open .dnd-sidebar-end textarea') !== null" "the chat composer on the campaign"
    rolls="document.querySelectorAll('.dnd-sidebar-end li.roll').length + [...document.querySelectorAll('.dnd-sidebar-end li.earlier')].reduce((all, e) => all + Number(e.dataset.earlier), 0)"
    before="$(js "$rolls")"
    nim fill "css=.dnd-sidebar-end textarea" "/roll 1d20" >/dev/null
    key Enter
    if wait_for "$rolls > $before" "the roll to show in the campaign chat"; then
      here_id="$(js "location.pathname.split('/')[3]")"
      logged="$(js "(async () => { const { getCampaignChatStream } = await import('/src/lib/api/index.ts'); const held = await new Promise((done) => { let stop = () => {}; stop = getCampaignChatStream('$here_id', (entries) => { stop(); done(entries) }) }); return String(held.filter((e) => e.kind === 'roll' && e.formula === '1d20').length) })()")"
      [ "${logged:-0}" -gt 0 ] || fail "the roll shows in the chat but the campaign log holds no 1d20 roll entry"
    fi
    nim click 'title="Toggle the chat"' >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
    page="$campaign_page"
    check_page bar
  fi
else
  fail "no campaign on the hearth"
fi

if visit /main/create/character "document.querySelector('#character-name') !== null" "the character form"; then
  check_page bar
  nim fill "css=#character-name" "Walk" >/dev/null
  nim click 'role=button[name="Continue"]' >/dev/null
  wait_for "new URLSearchParams(location.search).get('step') === 'class'" "the class step"
fi

catalog="document.querySelector('.dnd-catalog-more') !== null"
if visit "/main/create/character?step=class" "$catalog" "the class catalog"; then
  check_page plain
  visit "$(first_href '.dnd-catalog-more')" "document.querySelector('.source-crown') !== null" "the class detail" && check_page plain
  visit "/main/create/character?step=class" "$catalog" "the class catalog"
  nim click "css=.dnd-catalog-row >> first" >/dev/null
  wait_for "new URLSearchParams(location.search).get('class') !== null" "the chosen class in the address"
  nim go --reload >/dev/null
  wait_for "document.querySelector('.dnd-catalog-seat-taken') !== null" "the chosen class after a reload"
  nim click 'role=button[name="Continue as"]' >/dev/null
  wait_for "new URLSearchParams(location.search).get('step') === 'race'" "the race step"
  nim go --back >/dev/null
  wait_for "new URLSearchParams(location.search).get('step') === 'class' && document.querySelector('.dnd-catalog-seat-taken') !== null" "the class step and its choice on back"
  nim go --forward >/dev/null
  wait_for "new URLSearchParams(location.search).get('step') === 'race'" "the race step on forward"
fi

if visit "/main/create/character?step=race" "$catalog" "the race catalog"; then
  check_page plain
  strays="$(js "(async () => { const { classes } = await (await fetch('/sources/classes/index.json')).json(); const held = new Set(classes); return [...document.querySelectorAll('.dnd-catalog-row .dnd-catalog-name')].map((e) => e.textContent.trim()).filter((name) => held.has(name.toLowerCase().replace(/ /g, '-'))).join(', ') })()")"
  [ -z "$strays" ] || fail "the race catalog offers a class as a race: $strays"
  visit "$(first_href '.dnd-catalog-more')" "document.querySelector('.source-crown') !== null" "the race detail" && check_page plain
fi

visit /main/create/campaign "document.querySelector('#campaign-title') !== null" "the campaign form" && check_page plain

lair="document.querySelector('.lair-roll') !== null && document.querySelector('.dnd-loader') === null"
visit /main/monsters "$lair && document.querySelector('.lair-roll .dnd-table-row') !== null" "the bestiary" && check_page plain

page="/main/monsters?source=srd-5.2"
goto "$base/main/monsters?source=srd-5.2"
if wait_for "$lair" "the bestiary narrowed to the SRD"; then
  [ "$(js "location.search")" = "?source=srd-5.2" ] || fail "the source filter left the address as $(js "location.search")"
  srd="$(js "(async () => String((await (await fetch('/sources/monsters/srd-5.2.json')).json()).monsters.length))()")"
  [ "$(js "String(document.querySelectorAll('.lair-roll .dnd-table-row').length)")" = "$srd" ] || fail "the SRD source does not show the $srd SRD monsters alone"
fi

if visit "/main/monsters?layout=tree" "$lair && document.querySelector('.lair-roll .dnd-table-row-branch') !== null" "the bestiary as a tree"; then
  [ "$(js "String(document.querySelectorAll('.lair-roll .dnd-table-head').length)")" = "1" ] || fail "the tree draws more than one column header"
  [ "$(js "String(document.querySelectorAll('.lair-roll .dnd-table-row-branch[aria-expanded=\"true\"]').length)")" = "1" ] || fail "the tree does not open on its first group alone"
  js "document.querySelector('.lair-roll .dnd-table-row-branch[aria-expanded=\"false\"]').click()" >/dev/null
  [ "$(js "String(document.querySelectorAll('.lair-roll .dnd-table-row-branch[aria-expanded=\"true\"]').length)")" = "2" ] || fail "pressing a folded group does not unfold it"
fi

if visit /main/monsters/adult-red-dragon "document.querySelector('.dnd-monster') !== null" "the SRD Adult Red Dragon"; then
  check_page plain
  [ "$(js "document.querySelector('.dnd-monster').textContent.includes('+14, reach 10 ft.')")" = "true" ] || fail "Rend does not read its to-hit of +14 from the formulas"
  [ "$(js "document.querySelector('[title^=\"Copy Adult Red Dragon\"]') !== null")" = "true" ] || fail "an SRD monster offers no copy to homebrew"
  [ "$(js "document.querySelector('[title=\"Edit this monster\"]') === null")" = "true" ] || fail "an SRD monster offers to be edited"
fi

if visit /main/monsters/new "[...document.querySelectorAll('button')].some((e) => e.textContent.trim() === 'Add action')" "the monster builder"; then
  nim click 'role=button[name="Add action"]' >/dev/null
  wait_for "[...document.querySelectorAll('.forge-check span')].some((e) => e.textContent === 'Attack roll')" "an added action with its attack fields"
  check_page plain
fi

me="$(sed -n 's/^SAUTH_DEBUG_USER_ID=//p' ../.env)"
visit "/main/player/$me?tab=settings" "document.querySelector('.user-settings') !== null" "the settings" && check_page plain
goto "$base/main/user"
wait_for "location.pathname === '/main/player/$me' && new URLSearchParams(location.search).get('tab') === 'settings'" "the profile address to land on the settings"

if [ "${#failures[@]}" -gt 0 ]; then
  printf '\n%d failed\n' "${#failures[@]}"
  printf '  %s\n' "${failures[@]}"
  exit 1
fi
echo "the walk is clean"
