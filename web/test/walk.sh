#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.."

base="${WALK_BASE:-http://localhost:$((5173 + ${SERVER_PORT:-4290} - 4290))}"
[ -n "$(sed -n 's/^SAUTH_DEBUG_USER_ID=//p' ../.env)" ] || { echo "SAUTH_DEBUG_USER_ID is empty in .env: the walk signs in as the debug user"; exit 1; }
curl -sf -o /dev/null "$base/" || { echo "nothing answers at $base: run just dev first"; exit 1; }

failures=()
page=""

pw() { playwright-cli -s=walk --raw "$@" 2>/dev/null; }
js() {
  local out
  if ! out="$(pw eval "$1")"; then
    echo "playwright-cli: $out" >&2
    kill -s TERM $$
  fi
  jq -r . <<<"$out"
}
key() {
  local out
  if ! out="$(playwright-cli -s=walk --raw press "$1" 2>&1)"; then
    echo "playwright-cli: $out" >&2
    kill -s TERM $$
  fi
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
  local bar="$1" summary errors warnings w over
  summary="$(pw console | head -1)"
  errors="$(sed -E 's/.*Errors: ([0-9]+).*/\1/' <<<"$summary")"
  warnings="$(sed -E 's/.*Warnings: ([0-9]+).*/\1/' <<<"$summary")"
  if [ "${errors:-0}" != "0" ] || [ "${warnings:-0}" != "0" ]; then
    fail "console carries $errors errors and $warnings warnings"
    pw console warning | sed -n '/^\[/p' | sed 's/^/    /'
  fi
  for w in 360 640 900 1280 1600 2000; do
    pw resize "$w" 900 >/dev/null
    over="$(js "Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - window.innerWidth")"
    [ "$over" -gt 0 ] && fail "document is ${over}px wider than the viewport at $w"
  done
  pw resize 1600 900 >/dev/null
  if [ "$bar" = "out" ]; then
    key Meta+k; expect_search false "Cmd K while signed out"
    return 0
  fi
  key Meta+k; expect_search true "Cmd K"
  key Meta+k; expect_search false "a second Cmd K"
  key Meta+k; expect_search true "Cmd K"
  key Escape; expect_search false "Escape"
  [ "$bar" = "bar" ] || return 0
  pw click "getByTitle('Toggle the menu')" >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open .dnd-menu-search') !== null" "the search item at the top of the drawer"
  pw click "locator('.dnd-menu-search')" >/dev/null
  expect_search true "the drawer search item"
  key Escape; expect_search false "Escape on the drawer search"
  pw click "getByTitle('Toggle the menu')" >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open') === null" "the drawer to close after the search"
}

visit() {
  page="$1"
  pw goto "$base$1" >/dev/null
  wait_for "$2" "$3" || return 1
  local at
  at="$(js "location.pathname")"
  [ "$at" = "$1" ] || { fail "landed on $at"; return 1; }
}

first_href() { js "document.querySelector('$1')?.getAttribute('href') ?? ''"; }

realm_named() { echo "[...document.querySelectorAll('.realm')].find((e) => e.querySelector('.realm-name').textContent.trim() === '$1')"; }

sheet_tool() {
  [ "$(js "document.querySelector('.dnd-shell-drop') !== null")" = "true" ] || pw click "getByTitle(\"Open the sheet's tools\")" >/dev/null
  wait_for "document.querySelector('.dnd-shell-drop .sheet-tool') !== null" "the sheet's tools" || return 1
  pw click "locator('.dnd-shell-drop .sheet-tool', { hasText: '$1' })" >/dev/null
}

trap 'pw close >/dev/null' EXIT
pw open "$base/main" >/dev/null

hearth="document.querySelector('.hall-hero-name') !== null && document.querySelector('.dnd-loading') === null"
page="sign in"
pw goto "$base/main" >/dev/null
wait_for "$hearth" "the hearth as the debug user"
[ "$(js "$hearth")" = "true" ] || { echo "the debug user did not reach the hearth at $(js "location.href")"; exit 1; }
landed="$(js "location.pathname")"
case "$landed" in
  /|/main) ;;
  *) fail "sign in landed on $landed, neither the hearth nor its alias" ;;
esac

visit /main "$hearth" "the hearth" && check_page bar
page="/main at 1280 and 1600"
for w in 1280 1600; do
  pw resize "$w" 900 >/dev/null
  wait_for "document.querySelectorAll('.hall-grid > .dnd-section').length === 2 && document.querySelector('.hall-grid .dnd-loading') === null" "the two hearth regions at $w" || continue
  [ "$(js "document.querySelector('.hall-grid .hall-hero .hall-hero-name') !== null")" = "true" ] || fail "no hero over the regions at $w"
  regions="$(js "[...document.querySelectorAll('.hall-grid > .dnd-section')].map((e) => e.getAttribute('aria-label')).join(',')")"
  [ "$regions" = "Campaigns,Characters" ] || fail "the hearth regions are $regions at $w"
  plates="$(js "document.querySelectorAll('.hall-grid .dnd-panelbox-head, .hall-grid .dnd-rail-head, .hall-grid .dnd-rail-step').length")"
  [ "$plates" = "0" ] || fail "$plates header plates, rail heads or step arrows stand on the hearth at $w"
  gone="$(js "[...document.querySelectorAll('.hall-grid [aria-label]')].map((e) => e.getAttribute('aria-label')).filter((n) => /^(Party|Parties|Cast|Catalog)$/.test(n)).join(',')")"
  [ -z "$gone" ] || fail "the hearth still carries $gone at $w"
  laid="$(js "(() => { const g = document.querySelector('.hall-grid').getBoundingClientRect(); const c = document.querySelector('.hall-grid > .dnd-section[aria-label=\"Campaigns\"]').getBoundingClientRect(); const r = document.querySelector('.hall-grid > .dnd-section[aria-label=\"Characters\"]').getBoundingClientRect(); const wide = [c, r].every((e) => Math.abs(e.left - g.left) < 1 && Math.abs(e.right - g.right) < 1); const under = c.bottom <= r.top; return (wide ? 'wide' : 'narrow') + ':' + (under ? 'stacked' : 'shuffled') })()")"
  [ "${laid%%:*}" = "wide" ] || fail "campaigns and characters do not span the hearth's width at $w"
  [ "${laid##*:}" = "stacked" ] || fail "campaigns and characters do not stack in that order at $w"
  [ "$(js "document.querySelector('.hall-grid [aria-label=\"Friends\"]') === null")" = "true" ] || fail "the hearth still carries a friends column at $w"
  over="$(js "Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - window.innerWidth")"
  [ "$over" -le 0 ] || fail "the hearth is ${over}px wider than the viewport at $w"
  wide="$(js "[...document.querySelector('.hall-grid').querySelectorAll('*')].filter((e) => { const s = getComputedStyle(e); return (s.overflowX === 'auto' || s.overflowX === 'scroll') && e.scrollWidth > e.clientWidth }).length")"
  [ "$wide" = "0" ] || fail "$wide elements inside the hearth scroll sideways at $w"
  inner="$(js "[...document.querySelector('.hall-grid').querySelectorAll('*')].filter((e) => { const s = getComputedStyle(e); return (s.overflowY === 'auto' || s.overflowY === 'scroll') && e.scrollHeight > e.clientHeight }).length")"
  [ "$inner" = "0" ] || fail "$inner elements inside the hearth scroll within their cell at $w"
  clipped="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); return [...document.querySelectorAll('.hall-grid .dnd-card')].filter((e) => { const r = e.getBoundingClientRect(); return r.right > window.innerWidth + 1 || r.bottom > scroll.scrollHeight + scroll.getBoundingClientRect().top - scroll.scrollTop + 1 }).length })()")"
  [ "$clipped" = "0" ] || fail "$clipped cards on the hearth cannot be reached by the page's own scroll at $w"
  tall="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); return String(Math.ceil(scroll.scrollHeight + scroll.getBoundingClientRect().top)) })()")"
  pw resize "$w" "$tall" >/dev/null
  pw screenshot ".hall-grid" --filename=".playwright-cli/hearth-$w.png" >/dev/null
  pw resize "$w" 900 >/dev/null
done
page="/main at 420"
pw resize 420 900 >/dev/null
if wait_for "$hearth" "the hearth at 420"; then
  hero_laid="$(js "(() => { const box = (s) => document.querySelector(s)?.getBoundingClientRect(); const hero = box('.hall-hero'), word = box('.hall-hero-word'), flag = box('.hall-hero-flag'), face = box('.hall-hero-portrait'); return [Math.abs(word.width - hero.width) < 1, !flag || flag.top >= word.bottom, !flag || !face || flag.right <= face.left + 1].join(',') })()")"
  [ "${hero_laid%%,*}" = "true" ] || fail "the greeting and the name do not take the hero's full width at 420"
  [ "$(cut -d, -f2 <<<"$hero_laid")" = "true" ] || fail "the campaign flag does not follow under the greeting at 420"
  [ "${hero_laid##*,}" = "true" ] || fail "the campaign flag overlaps the character emblem at 420"
fi
pw resize 1600 900 >/dev/null

page="party in the chat"
pw click "getByTitle('Toggle the chat')" >/dev/null
if wait_for "document.querySelector('.dnd-shell-chat-open .dnd-sidebar-end [role=tablist]') !== null" "the chat panel with its tabs"; then
  tabs="$(js "[...document.querySelectorAll('.dnd-sidebar-end [role=tab]')].map((e) => e.textContent.trim().split(/\\s/)[0]).join(',')")"
  [ "$tabs" = "Chat,Party" ] || fail "the drawer tabs are $tabs, not Chat,Party"
  js "[...document.querySelectorAll('.dnd-sidebar-end [role=tab]')].find((e) => e.textContent.trim().startsWith('Party')).click() ?? null" >/dev/null
  wait_for "document.querySelector('.dnd-sidebar-end [role=tab][aria-selected=\"true\"]')?.textContent.trim().startsWith('Party') && document.querySelector('.dnd-sidebar-end .dnd-loading') === null" "the party tab to open"
  [ "$(js "document.querySelector('.dnd-sidebar-end .dnd-card') !== null || document.querySelector('.dnd-sidebar-end .dnd-empty') !== null")" = "true" ] || fail "the party list shows neither a friend nor its empty state"
  [ "$(js "document.querySelector('.dnd-sidebar-end #friend-address') !== null && [...document.querySelectorAll('.dnd-sidebar-end .dnd-button')].some((e) => e.textContent.trim() === 'Add')")" = "true" ] || fail "the party tab carries no add-a-friend field with its Add button"
  js "[...document.querySelectorAll('.dnd-sidebar-end [role=tab]')].find((e) => e.textContent.trim().startsWith('Chat')).click() ?? null" >/dev/null
  wait_for "document.querySelector('.dnd-sidebar-end textarea') !== null" "the chat tab to return"
  pw click "getByTitle('Toggle the menu')" >/dev/null
  wait_for "document.querySelector('.dnd-shell-menu-open') !== null && document.querySelector('.dnd-shell-chat-open') === null" "the menu to open and the chat to close"
  pw click "getByTitle('Toggle the chat')" >/dev/null
  wait_for "document.querySelector('.dnd-shell-chat-open') !== null && document.querySelector('.dnd-shell-menu-open') === null" "the chat to open and the menu to close"
  pw click "getByTitle('Toggle the chat')" >/dev/null
  wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
fi

page="encounter tracker"
campaign_id="$(js "(async () => { const { userCampaigns } = await import('/src/lib/stores/campaign.store.ts'); const { user } = await import('/src/lib/stores/auth.store.ts'); let held = []; let me = null; userCampaigns.subscribe((entries) => (held = entries))(); user.subscribe((one) => (me = one))(); return held.find((one) => one.dm_id === me?.user_id)?.id ?? '' })()")"
if [ -z "$campaign_id" ]; then
  fail "no campaign the debug player runs to track an encounter in"
else
  rows="[...document.querySelectorAll('.fray-row')]"
  pw goto "$base/main/campaign/$campaign_id?tab=encounter" >/dev/null
  wait_for "document.querySelector('.fray') !== null && document.querySelector('.dnd-loading') === null" "the encounter tab"
  encounter_id="$(js "(async () => { const { postCampaignEncounter } = await import('/src/lib/api/index.ts'); return postCampaignEncounter('$campaign_id', { title: 'Walk Ambush', is_active: true, is_known: true, round: 3, turn: 1, combatants: [{ id: 'w1', name: 'Goblin Cutter', kind: 'npc', npc_id: 'w-n1', initiative: 8, hit_points: 5, max_hit_points: 12, conditions: ['prone'], is_hit_points_known: true }, { id: 'w2', name: 'Walk Hero', kind: 'character', character_id: 'w-c1', initiative: 17, hit_points: 22, max_hit_points: 30, conditions: [], is_hit_points_known: true }, { id: 'w3', name: 'Dire Wolf', kind: 'npc', npc_id: 'w-n2', initiative: 12, hit_points: 9, max_hit_points: 26, conditions: [], is_hit_points_known: true }, { id: 'w4', name: 'Goblin Warrior 1', kind: 'monster', monster_slug: 'goblin-warrior', armor_class: 15, modifier: 2, initiative: 4, hit_points: 10, max_hit_points: 10, conditions: [], is_hit_points_known: false }] }) })()")"
  wait_for "(() => { const pick = document.querySelector('#fray-chosen'); if (!pick?.querySelector('option[value=\"$encounter_id\"]')) return false; pick.value = '$encounter_id'; pick.dispatchEvent(new Event('change', { bubbles: true })); return true })()" "the new encounter in the picker"
  if wait_for "$rows.length === 4 && document.querySelector('.fray').textContent.includes('Walk Ambush')" "the combatants to stream into the tracker"; then
    order="$(js "$rows.map((e) => e.querySelector('.fray-initiative').textContent.trim()).join(',')")"
    [ "$order" = "17,12,8,4" ] || fail "the combatants stand in $order, not in initiative order 17,12,8,4"
    current="$(js "String($rows.findIndex((e) => e.getAttribute('aria-current') === 'step'))")"
    [ "$current" = "1" ] || fail "turn 1 of the round points at row $current, not at the second in initiative order"
    [ "$(js "document.querySelector('.fray').textContent.includes('Walk Ambush')")" = "true" ] || fail "the tracker does not name the encounter it lists"
    [ "$(js "document.querySelector('.fray').textContent.includes('Round 3')")" = "true" ] || fail "the tracker does not show round 3"
    wait_for "(async () => { const held = await (await fetch('/sources/systems/monsters/dnd5e.json')).json(); const read = document.querySelector('.fray-difficulty')?.textContent ?? ''; return held.difficulties.some((one) => read.includes(one.name)) })()" "a difficulty from the monster system for the goblin against the party"
  fi
  js "(async () => { const { deleteCampaignEncounter } = await import('/src/lib/api/index.ts'); await deleteCampaignEncounter('$campaign_id', '$encounter_id'); return true })()" >/dev/null
  wait_for "!document.querySelector('.fray').textContent.includes('Walk Ambush')" "the struck encounter to leave the tracker"
fi

page="bestiary view"
if [ -n "$campaign_id" ]; then
  sheet_id="$(js "(async () => { const { getCampaignCharacters } = await import('/src/lib/api/index.ts'); const { user } = await import('/src/lib/stores/auth.store.ts'); let me = null; user.subscribe((one) => (me = one))(); const held = await getCampaignCharacters('$campaign_id'); return held.find((one) => one.user_id === me?.user_id)?.id ?? '' })()")"
  if [ -z "$sheet_id" ]; then
    fail "no sheet of the debug player in the campaign it runs"
  else
    pw goto "$base/main/character/$sheet_id" >/dev/null
    mark="document.querySelector('.sheet-mark[title=Bestiary]')"
    if wait_for "$mark !== null" "the Bestiary mark over the sheet"; then
      js "$mark.click() ?? null" >/dev/null
      wait_for "location.pathname === '/main/character/$sheet_id/bestiary'" "the bestiary view's own address"
      wait_for "document.querySelector('.sheet-bestiary .pages, .sheet-bestiary .slots') !== null" "the campaign bestiary or its unwritten pages"
    fi
  fi
fi

page="/main"
pw goto "$base/main" >/dev/null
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
  crown_names="$(js "/\b(Lancet|Ogee|Trefoil|Shield|Round)\b/.test(document.querySelector('.sheet-crown').textContent)")"
  [ "$crown_names" = "false" ] || fail "the crown names a frame"
  stat_boxes=".sheet-grid .dnd-grid-item[data-id^=\"slot/\"] .dnd-stat, .sheet-stats > .dnd-stat"
  lacking="$(js "(() => { const held = [...document.querySelectorAll('$stat_boxes')].map((e) => e.querySelector('.dnd-stat-name').textContent.trim()); return ['Initiative', 'Armor', 'Proficiency', 'Speed'].filter((name) => !held.includes(name)).join(', ') })()")"
  [ -z "$lacking" ] || fail "the sheet carries no stat box for $lacking"
  strip="$(js "/defen[cs]es/i.test(document.querySelector('.sheet-grid')?.textContent ?? '')")"
  [ "$strip" = "true" ] || fail "the defences block does not stand in the sheet grid"
  for w in 1280 1600 2000; do
    pw resize "$w" 900 >/dev/null
    spill="$(js "[...document.querySelectorAll('$stat_boxes')].flatMap((box) => [...box.querySelectorAll('*')].filter((e) => e.children.length === 0 && e.textContent.trim() && (() => { const b = box.getBoundingClientRect(), r = e.getBoundingClientRect(); return r.left < b.left - 1 || r.right > b.right + 1 })())).map((e) => e.textContent.trim()).join(', ')")"
    [ -z "$spill" ] || fail "the stat titles run outside their boxes at $w: $spill"
    short="$(js "String(Math.round(document.querySelector('.sheet-grid').getBoundingClientRect().right - document.querySelector('.sheet-tabs').getBoundingClientRect().right))")"
    [ "$short" = "0" ] || fail "the tabs panel stops ${short}px short of the grid's right edge at $w"
  done
  pw resize 1600 900 >/dev/null
  sheet_tool "Choose the portrait frame"
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Choose Your Frame'" "the frame dialog from the sheet's tools"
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

  pw click "getByTitle('Change design')" >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Choose Your Realm'" "the theme dialog from the gear by the name"
  worn_theme="$(js "document.documentElement.getAttribute('data-theme')")"
  worn_realm="$(js "document.querySelector('.realm-lit .realm-name').textContent.trim()")"
  js "$(realm_named "Golden Wood").click() ?? null" >/dev/null
  [ "$(js "document.documentElement.getAttribute('data-theme')")" = "grove" ] || fail "the document does not wear grove after Golden Wood is chosen"
  [ "$(js "$(realm_named "Golden Wood").getAttribute('aria-pressed')")" = "true" ] || fail "the dialog does not light Golden Wood after it is chosen"
  js "$(realm_named "$worn_realm").click() ?? null" >/dev/null
  [ "$(js "document.documentElement.getAttribute('data-theme')")" = "$worn_theme" ] || fail "the document does not return to $worn_theme when $worn_realm is chosen back"
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the theme dialog to close"

  sheet_tool "Import sources"
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Character Sources'" "the sources dialog from the sheet's tools"
  dialog="document.querySelector('[role=dialog]')"
  raw="$(js "[...$dialog.querySelectorAll('button')].filter((e) => !/dnd-/.test(e.className)).length")"
  [ "$raw" = "0" ] || fail "the sources dialog carries $raw raw buttons"
  emoji="$(js "/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}\u{2B00}-\u{2BFF}]/u.test($dialog.textContent)")"
  [ "$emoji" = "false" ] || fail "the sources dialog carries an emoji"
  painted="$(js "[...$dialog.querySelectorAll('*')].filter((e) => /#[0-9a-f]{3}|rgb/i.test(e.getAttribute('style') ?? '')).length")"
  [ "$painted" = "0" ] || fail "the sources dialog paints $painted elements with a literal colour"
  pw click "getByRole('button', { name: 'Import New Source' })" >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Import Character Source'" "the import dialog"
  [ "$(js "document.querySelector('#source-file') !== null")" = "true" ] || fail "the import dialog carries no file field"
  key Escape
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Character Sources'" "the sources dialog after Escape on the import dialog"
  key Escape
  wait_for "document.querySelector('#dialog-title') === null" "the sources dialog to close"

  pw click "getByTitle('Change design')" >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Choose Your Realm'" "the theme dialog before the new sheet"
  worn_realm="$(js "document.querySelector('.realm-lit .realm-name').textContent.trim()")"
  js "$(realm_named "Golden Wood").click() ?? null" >/dev/null
  key Escape
  if wait_for "document.querySelector('#dialog-title') === null && document.querySelector('.sheet-head .sheet-name')?.textContent.trim() === '$hero' && document.querySelector('.sheet-crown') === null" "the new sheet under Golden Wood"; then
    nav_hp="$(js "/\d+\/\d+/.test(document.querySelector('.sheet-nav .sheet-pills')?.textContent ?? '')")"
    [ "$nav_hp" = "true" ] || fail "the nav of the new sheet shows no hit point figure"
    nav_ac="$(js "/Armor \d+/.test(document.querySelector('.sheet-nav .sheet-pills')?.textContent ?? '')")"
    [ "$nav_ac" = "true" ] || fail "the nav of the new sheet shows no armor class figure"
    js "(() => { const scroll = document.querySelector('.dnd-shell-scroll'); scroll.scrollTop = scroll.scrollHeight; return null })()" >/dev/null
    nav_held="$(js "(() => { const scroll = document.querySelector('.dnd-shell-scroll').getBoundingClientRect(), nav = document.querySelector('.sheet-nav').getBoundingClientRect(); return nav.top >= scroll.top - 1 && nav.bottom <= scroll.bottom + 1 })()")"
    [ "$nav_held" = "true" ] || fail "the nav of the new sheet leaves the view when the sheet is scrolled"
    for leaf in Overview Actions Spells Features Gear Items Story; do
      pw click "locator('.sheet-nav').getByRole('tab', { name: '$leaf', exact: true })" >/dev/null
      wait_for "document.querySelector('.sheet-nav [role=tab][aria-selected=true]')?.textContent.trim() === '$leaf' && (new URLSearchParams(location.search).get('page') ?? 'overview') === '$leaf'.toLowerCase() && document.querySelector('.sheet-page')?.children.length > 0" "the $leaf page of the new sheet"
      case "$leaf" in
        Overview)
          [ "$(js "document.querySelector('.sheet-page .vitals .vitals-bar .dnd-meter') !== null && getComputedStyle(document.querySelector('.sheet-page .vitals-potion')).display === 'none'")" = "true" ] || fail "the hit point panel of the new sheet shows no flat bar in place of the potion"
          [ "$(js "document.querySelectorAll('.sheet-page .dnd-conditions-chips .dnd-chip').length > 0")" = "true" ] || fail "the overview of the new sheet lists no conditions to set"
          paired="$(js "(() => { const names = [...document.querySelectorAll('.sheet-page .skills .name:not(.head)')].slice(0, 2).map((e) => Math.round(e.getBoundingClientRect().top)); return names.length === 2 && names[0] === names[1] })()")"
          [ "$paired" = "true" ] || fail "the skills of the new sheet do not run in two columns at 1600"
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
          [ "$(js "document.querySelector('.sheet-page .root') !== null")" = "true" ] || fail "the items page of the new sheet shows no inventory"
          ;;
        Story)
          prose="$(js "(() => { const text = document.querySelector('.sheet-page .dnd-story-text'); return text !== null && document.querySelector('.sheet-page .dnd-story-side #character-notes') !== null && text.getBoundingClientRect().right <= document.querySelector('.sheet-page .dnd-story-side').getBoundingClientRect().left })()")"
          [ "$prose" = "true" ] || fail "the story page does not set the prose beside the notes at 1600"
          if [ "$(js "document.querySelector('.sheet-head .sheet-face img') !== null")" = "true" ]; then
            wait_for "document.querySelector('.sheet-page .dnd-story-side .dnd-story-picture img') !== null" "the portrait among the pictures beside the prose"
            js "document.querySelector('.sheet-page .dnd-story-picture').click() ?? null" >/dev/null
            wait_for "document.querySelector('.gallery .gallery-glass img') !== null" "a picture of the story to open the gallery"
            key Escape
            wait_for "document.querySelector('.gallery') === null" "the gallery to close"
          fi
          ;;
      esac
    done
    pw click "locator('.sheet-nav').getByRole('tab', { name: 'Overview', exact: true })" >/dev/null
    wait_for "document.querySelector('.sheet-nav [role=tab][aria-selected=true]')?.textContent.trim() === 'Overview' && document.querySelector('.sheet-page .vitals') !== null" "the overview of the new sheet after Story"
    pw click "getByTitle('Roll history', { exact: true })" >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') !== null" "the chat drawer from the roll history tool"
    pw click "getByTitle('Roll history', { exact: true })" >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
    pw resize 420 900 >/dev/null
    if wait_for "document.querySelectorAll('.sheet-mark').length > 0 && document.querySelector('.sheet-nav .sheet-pills') !== null" "the view marks over the narrow sheet"; then
      covered="$(js "(() => { const box = (e) => e.getBoundingClientRect(); const marks = [...document.querySelectorAll('.sheet-mark')].map(box); return [...document.querySelectorAll('.sheet-nav-tabs, .sheet-nav .sheet-pills')].filter((e) => marks.some((m) => m.left < box(e).right && m.right > box(e).left && m.top < box(e).bottom && m.bottom > box(e).top)).length })()")"
      [ "$covered" = "0" ] || fail "the view marks cover $covered of the tab row and the pills at 420"
    fi
    tab_shown="(() => { const list = document.querySelector('.sheet-nav .dnd-pagetab-list'), on = list?.querySelector('[role=tab][aria-selected=true]'); if (!on) return ''; const b = list.getBoundingClientRect(), a = on.getBoundingClientRect(), start = b.left + list.firstElementChild.getBoundingClientRect().width, end = b.right - list.lastElementChild.getBoundingClientRect().width; return a.left >= start - 1 && a.right <= end + 1 ? on.textContent.trim() : '' })()"
    pw goto "$base$sheet?page=gear" >/dev/null
    wait_for "$tab_shown === 'Gear'" "the Gear tab in view of the narrow tab row as the sheet opens"
    for leaf in Story Actions; do
      js "[...document.querySelectorAll('.sheet-nav [role=tab]')].find((e) => e.textContent.trim() === '$leaf').click() ?? null" >/dev/null
      wait_for "$tab_shown === '$leaf'" "the $leaf tab in view of the narrow tab row once chosen"
    done
    pw resize 1600 900 >/dev/null
    emblem="$(js "(() => { const img = document.querySelector('.sheet-head .sheet-face img'); if (!img?.getAttribute('src')?.startsWith('/sources/art/')) return 'no art emblem'; for (let at = img; at && !at.classList.contains('sheet-face'); at = at.parentElement) if (getComputedStyle(at).maskImage !== 'none') return 'an arch mask'; return getComputedStyle(img).filter.includes('dnd-fx-emblem') ? 'bare' : 'its dark ground' })()")"
    [ "$emblem" = "bare" ] || fail "the crest of the new sheet shows $emblem, not the art emblem bare of its arch"
    page="/main/monsters/adult-red-dragon under Golden Wood"
    pw goto "$base/main/monsters/adult-red-dragon" >/dev/null
    if wait_for "document.querySelector('.dnd-monster') !== null" "the SRD Adult Red Dragon under Golden Wood"; then
      flat="$(js "(() => { const block = document.querySelector('.dnd-monster'); const s = getComputedStyle(block); return s.backgroundImage === 'none' && s.boxShadow === 'none' && [...block.querySelectorAll('*')].every((e) => getComputedStyle(e).textShadow === 'none') })()")"
      [ "$flat" = "true" ] || fail "the monster block keeps a gradient, a rim or a lettering shadow under Golden Wood"
    fi
    page="$sheet"
    pw goto "$base$sheet" >/dev/null
    wait_for "document.querySelector('.sheet-head .sheet-name')?.textContent.trim() === '$hero'" "the new sheet after the flat monster block"
  fi
  pw click "getByTitle('Change design')" >/dev/null
  wait_for "document.querySelector('#dialog-title')?.textContent.trim() === 'Choose Your Realm'" "the theme dialog from the new sheet"
  js "$(realm_named "$worn_realm").click() ?? null" >/dev/null
  key Escape
  wait_for "document.querySelector('#dialog-title') === null && document.querySelector('.sheet-crown') !== null && document.querySelector('.sheet-head') === null" "the current sheet when $worn_realm is chosen back"
fi

page="George's gear under Golden Wood"
george_id="$(js "fetch('/api/character').then((r) => r.json()).then((b) => (b.data ?? b).find((one) => (one.metadata?.name ?? one.name) === 'George Gloomie')?.id ?? '')")"
if [ -z "$george_id" ]; then
  fail "no George Gloomie in the local table to walk the gear figure on"
else
  worn_theme="$(js "document.documentElement.getAttribute('data-theme')")"
  js "import('/src/lib/dialogs/theme.ts').then((m) => { m.setTheme('grove'); return true })" >/dev/null
  pw goto "$base/main/character/$george_id?page=gear" >/dev/null
  pins=".sheet-page .figure .figure-slot"
  if wait_for "document.querySelectorAll('$pins').length > 0 && document.querySelector('.sheet-page .item h4') !== null" "the gear figure beside the equipped items"; then
    check_page plain
    slots="$(js "fetch('/sources/systems/dnd5e.json').then((r) => r.json()).then((s) => String(s.items.slots.length))")"
    drawn="$(js "String(document.querySelectorAll('$pins').length)")"
    [ "$drawn" = "$slots" ] || fail "the gear figure draws $drawn pins for the $slots body slots of the system"
    [ "$(js "document.querySelector('.figure-slot[data-slot=\"mainhand\"]')?.classList.contains('figure-slot-held') && !document.querySelector('.figure-slot[data-slot=\"head\"]')?.classList.contains('figure-slot-held')")" = "true" ] || fail "the gear figure does not fill the main hand pin for Old Smoulder and leave the head empty"
    beside="$(js "document.querySelector('.sheet-page .figure').getBoundingClientRect().right <= document.querySelector('.sheet-page .gear > ul').getBoundingClientRect().left")"
    [ "$beside" = "true" ] || fail "the gear figure does not stand beside the equipped items at 1600"
    pw click "locator('.figure-slot[data-slot=\"offhand\"] rect')" >/dev/null
    wait_for "new URLSearchParams(location.search).get('slot') === 'offhand' && [...document.querySelectorAll('.sheet-page .item-on h4')].map((e) => e.textContent.trim()).join() === 'Warded Wooden Shield'" "the off hand pin to choose the shield in the list"
    js "[...document.querySelectorAll('.sheet-page .item .dnd-chip')].find((e) => e.textContent.trim() === 'Main hand').click() ?? null" >/dev/null
    wait_for "document.querySelector('.figure-slot-on')?.dataset.slot === 'mainhand' && new URLSearchParams(location.search).get('slot') === 'mainhand'" "the main hand chip of Old Smoulder to light its pin"
  fi

  page="George's statistics under Golden Wood"
  used="fetch('/api/character/$george_id').then((r) => r.json()).then((b) => String((b.data ?? b).character.feats.find((one) => one.id === 'hidden-step')?.use_count ?? 0))"
  pw goto "$base/main/character/$george_id?page=actions" >/dev/null
  card="[...document.querySelectorAll('.sheet-page .dnd-uses')].find((e) => e.textContent.includes('Hidden Step'))"
  if wait_for "$card?.querySelector('.dnd-uses-stamp') != null" "the Hidden Step card with its last use under it"; then
    js "import('/src/lib/engine.ts').then((m) => { m.putFeatureSpent('hidden-step', 0); return true })" >/dev/null
    before="$(js "$used")"
    pw click "getByTitle('Use Hidden Step', { exact: true })" >/dev/null
    wait_for "$used.then((n) => Number(n) === $before + 1)" "the use count of Hidden Step to rise from $before and reach the vault"
    wait_for "/^Last used .+ · $((before + 1)) uses?$/.test($card.querySelector('.dnd-uses-stamp').textContent.trim())" "the quiet line of Hidden Step to show the new count"
    js "import('/src/lib/engine.ts').then((m) => { m.putFeatureSpent('hidden-step', 0); return true })" >/dev/null
  fi
  js "import('/src/lib/dialogs/theme.ts').then((m) => { m.setTheme('$worn_theme'); return true })" >/dev/null
fi

page="/main/character/0dead000-0000-4000-8000-000000000000"
pw goto "$base$page" >/dev/null
wait_for "location.pathname === '$page' && document.querySelector('.sheet-alarm[role=alert]')?.textContent.trim() === 'That character does not exist, or it is not shared with you.' && document.querySelector('.sheet-crown') === null" "the unknown character message in place of the sheet"

visit /main "$hearth" "the hearth"
if [ "$(js "$campaign_card !== null")" = "true" ]; then
  js "$campaign_card.click() ?? null" >/dev/null
  wait_for "location.pathname.startsWith('/main/campaign/')" "a campaign"
  if visit "$(js "location.pathname")" "document.querySelector('.dnd-shell-chip') !== null && document.querySelector('.dnd-loading') === null" "the campaign"; then
    campaign_page="$page"
    page="campaign drawers"
    pw click "getByTitle('Toggle the menu')" >/dev/null
    wait_for "document.querySelector('.dnd-shell-menu-open .dnd-sidebar-start .dnd-menu') !== null" "the navigator drawer on the campaign"
    wait_for "/Campaigns/.test(document.querySelector('.dnd-sidebar-start .dnd-menu').textContent)" "the campaigns section in the campaign drawer"
    pw click "getByTitle('Toggle the menu')" >/dev/null
    wait_for "document.querySelector('.dnd-shell-menu-open') === null" "the navigator drawer to close"
    pw click "getByTitle('Toggle the chat')" >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open .dnd-sidebar-end textarea') !== null" "the chat composer on the campaign"
    rolls="document.querySelectorAll('.dnd-sidebar-end li.roll').length"
    before="$(js "$rolls")"
    pw fill ".dnd-sidebar-end textarea" "/roll 1d20" >/dev/null
    key Enter
    if wait_for "$rolls > $before" "the roll to show in the campaign chat"; then
      here_id="$(js "location.pathname.split('/')[3]")"
      logged="$(js "(async () => { const { getCampaignChatStream } = await import('/src/lib/api/index.ts'); const held = await new Promise((done) => { let stop = () => {}; stop = getCampaignChatStream('$here_id', (entries) => { stop(); done(entries) }) }); return String(held.filter((e) => e.kind === 'roll' && e.formula === '1d20').length) })()")"
      [ "${logged:-0}" -gt 0 ] || fail "the roll shows in the chat but the campaign log holds no 1d20 roll entry"
    fi
    pw click "getByTitle('Toggle the chat')" >/dev/null
    wait_for "document.querySelector('.dnd-shell-chat-open') === null" "the chat drawer to close"
    page="$campaign_page"
    check_page bar
  fi
else
  fail "no campaign on the hearth"
fi

if visit /main/create/character "document.querySelector('#character-name') !== null" "the character form"; then
  check_page bar
  pw fill "#character-name" "Walk" >/dev/null
  pw click "getByRole('button', { name: 'Continue' })" >/dev/null
  wait_for "location.pathname === '/main/create/character/class'" "the class page"
fi

catalog="document.querySelector('.dnd-catalog-more') !== null"
if visit /main/create/character/class "$catalog" "the class catalog"; then
  check_page plain
  visit "$(first_href '.dnd-catalog-more')" "document.querySelector('.source-crown') !== null" "the class detail" && check_page plain
  visit /main/create/character/class "$catalog" "the class catalog"
  pw click "locator('.dnd-catalog-row').first()" >/dev/null
  pw click "getByRole('button', { name: /^Continue as/ })" >/dev/null
  wait_for "location.pathname === '/main/create/character/race'" "the race page"
fi

if visit /main/create/character/race "$catalog" "the race catalog"; then
  check_page plain
  strays="$(js "(async () => { const { classes } = await (await fetch('/sources/classes/index.json')).json(); const held = new Set(classes); return [...document.querySelectorAll('.dnd-catalog-row .dnd-catalog-name')].map((e) => e.textContent.trim()).filter((name) => held.has(name.toLowerCase().replace(/ /g, '-'))).join(', ') })()")"
  [ -z "$strays" ] || fail "the race catalog offers a class as a race: $strays"
  visit "$(first_href '.dnd-catalog-more')" "document.querySelector('.source-crown') !== null" "the race detail" && check_page plain
fi

visit /main/create/campaign "document.querySelector('#campaign-title') !== null" "the campaign form" && check_page plain

lair="document.querySelector('.lair-roll') !== null && document.querySelector('.lair-roll .dnd-loading') === null"
visit /main/monsters "$lair && document.querySelector('.lair-roll .dnd-table-row') !== null" "the bestiary" && check_page plain

page="/main/monsters?source=srd-5.2"
pw goto "$base/main/monsters?source=srd-5.2" >/dev/null
if wait_for "$lair" "the bestiary narrowed to the SRD"; then
  [ "$(js "location.search")" = "?source=srd-5.2" ] || fail "the source filter left the address as $(js "location.search")"
  srd="$(js "(async () => String((await (await fetch('/sources/monsters/srd-5.2.json')).json()).monsters.length))()")"
  [ "$(js "String(document.querySelectorAll('.lair-roll .dnd-table-row').length)")" = "$srd" ] || fail "the SRD source does not show the $srd SRD monsters alone"
fi

if visit /main/monsters/adult-red-dragon "document.querySelector('.dnd-monster') !== null" "the SRD Adult Red Dragon"; then
  check_page plain
  [ "$(js "document.querySelector('.dnd-monster').textContent.includes('+14, reach 10 ft.')")" = "true" ] || fail "Rend does not read its to-hit of +14 from the formulas"
  [ "$(js "document.querySelector('[title^=\"Copy Adult Red Dragon\"]') !== null")" = "true" ] || fail "an SRD monster offers no copy to homebrew"
  [ "$(js "document.querySelector('[title=\"Edit this monster\"]') === null")" = "true" ] || fail "an SRD monster offers to be edited"
fi

if visit /main/monsters/new "[...document.querySelectorAll('button')].some((e) => e.textContent.trim() === 'Add action')" "the monster builder"; then
  pw click "getByRole('button', { name: 'Add action' })" >/dev/null
  wait_for "[...document.querySelectorAll('.forge-check span')].some((e) => e.textContent === 'Attack roll')" "an added action with its attack fields"
  check_page plain
fi

visit /main/user "document.querySelector('.user-crown') !== null" "the profile" && check_page plain

if [ "${#failures[@]}" -gt 0 ]; then
  printf '\n%d failed\n' "${#failures[@]}"
  printf '  %s\n' "${failures[@]}"
  exit 1
fi
echo "the walk is clean"
