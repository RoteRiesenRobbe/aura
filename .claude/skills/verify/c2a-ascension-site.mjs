// The ascension site in the world (docs/archive/plan-ascension.md §12.4, C2a step 1).
//
// What this owns that no Go test can: the site is a mob definition plus a zone
// spawn plus a gated dialogue tree, and every one of those layers is pinned in
// Go (the census, the placement, the gated nodes) while
// nothing pins that a PLAYER standing in the world is offered the stone and
// gets the right greeting from it. The gate in particular only ever runs on the
// present() path, per tick, for a real conversing player.
//
// ⚑ THE SHAPE IS BEFORE/AFTER ON ONE CHARACTER, and the before-leg is the
// design. "The stone says you may ascend" proves nothing on its own - it is the
// first node in the file, and a broken condition engine that passed everything
// would show it too. So the run first proves a LEVEL-1 character gets the
// preview, then raises only the level, then proves the greeting swapped. The
// only thing that changed is the number the gate reads.
//
// ⚑ IT MUST BE THE STONE THAT ANSWERS. The interact offer goes to the NEAREST
// eligible conversant and zone 1 stands them in clusters - the verify skill's
// own worked example is a warp aimed at the Farmer being answered by the
// Hermit. The stone's nearest neighbour is the TownCrier at 5.2 units, well
// outside the 2.0 talk range, and the actor name is asserted anyway: a run that
// measured the crier would go green and prove nothing.
//
// ⚑ THE REWARD LIST IS GENERATED, so the panel is the only place it can be seen
// at all: those rows exist in no file, and every Go test on the path feeds the
// source a fake catalog. This is therefore the only thing that proves the REAL
// catalog is wired (core/game.go's SetRowSource), because forgetting that call
// shows an empty stone and fails no Go test.
//
// ⭐ THE PROBE IS RETIRED (C3 step 4, 2026-08-10). api/ascension/ used to ship
// README-only, so this script installed a throwaway entry and every reward leg
// was conditional on it. The seed catalog now ships eight real entries, so the
// legs run unconditionally against the content players actually meet, and BOTH
// halves run in one pass instead of needing two runs with the probe's
// `conditions` swapped:
//
//   - FrostShield is authored GATED (bloodline_ascensions >= 3), which is the
//     locked-row / tier-B leg.
//   - RimeBurst is authored UNGATED, which is the pick-and-ceremony leg. It also
//     carries a `displayName` override ("Rime-Burst"), so matching it proves the
//     client renders the catalog's display name rather than the authored key.
//
// ⚑ c2a-probe-reward.json was DELETED rather than left lying about: it authored
// FrostShield with the same gate the real entry now carries, so copying it into
// api/ascension/ as the old header instructed would hard-fail the boot on a
// duplicate unlock key. A stale setup step that panics the server is worse than
// no setup step.
//
// Boundary: this owns whether the SITE stands in the world and greets
// correctly. What its rows do belongs to later steps of C2a; whether a
// bloodline unlock reaches a joining character is `c1-bloodline-seed.mjs`.

import { execFileSync } from 'child_process';
import { readFileSync } from 'fs';
import { createRequire } from 'module';
import { join } from 'path';
import { harnessCharacterName, joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');

const label = process.argv[2] || 'run';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

// The stone stands at (-57.6, 17.1); WARP takes whole units (×120), so the
// player lands 1.4 units west of it - inside the 2.0 talk range and outside
// the two bodies' radii, which a warp onto the spawn itself would not be.
const WARP_TO = 'WARP -7080 2040';
const ACTOR = 'Ascension Stone';
// ⚑ RE-WORDED BY C2 (was 'Needs a max-level character'): the preview's lines
// stopped naming the price, because the locked row below them composes it live
// and prose beside a gate goes stale the moment the gate moves.
const PREVIEW_LINE = 'Your character can ascend here';
const READY_LINE = 'strong enough to ascend here';
// The price and the curve are read from content and conf, never typed here.
const readJson = (path) => JSON.parse(readFileSync(new URL(`../../../${path}`, import.meta.url), 'utf8'));
const PRICE = readJson('api/mobs/ascension-stone.json').interaction.nodes
  .find((n) => n.id === 'ready').conditions.find((c) => c.kind === 'minLevel').value;
const CURVE = readJson('backend/conf.default.json').game.player;
// player.go experienceForNextLevel: float32 growth, rounded per level.
const xpToReach = (level) => {
  let total = 0;
  for (let l = 1; l < level; l++) {
    total += Math.round(CURVE.levelUpXPBase * Math.fround(CURVE.levelUpXPGrowthFactor) ** (l - 1));
  }
  return total;
};
const CATALOG_ROW = 'Show me the rewards';
const CATALOG_LINE = 'Every future character in this slot keeps it';
// plan-appearance.md C5b: the main stone's bonus look, granted on any pick.
const BONUS_LINE = 'may also wear the Gold Amulet';
const BONUS_LOOK = 'gold-amulet';
const EMPTY_PICK = 'Ascend without a reward';
// FrostShield is the probe reward on purpose: it is a Troll DROP, so it is also
// the finding-4 case, a skill the spellbook can know without the bloodline ever
// having bought it. The client renders DISPLAY names, so it arrives spaced.
// The two authored rows this script drives, one per state (C3 step 4).
const GATED_ROW = 'Frost Shield';   // gated: bloodline_ascensions >= 3
const GIFT_ID = 143;                // RimeBurst's skill id, api/skills/rime-burst.json
const UNGATED_ROW = 'Rime-Burst';   // ungated, and a displayName override
const REPICK_ROW = 'Frostbite';     // a second ungated reward, for the re-pick leg (AC1)
const CONFIRM_ROW = 'Ascend.';      // the summary's Confirm (plan-ascension-ceremony.md D6)
// plan-ascension-ceremony.md AC2: the main stone's two look steps (D7, D11).
const STEP_PORTRAITS = ['crowned-heir', 'elder-sage'];
const STEP_RINGS = ['ring-heirloom'];
const PICKED_PORTRAIT = 'elder-sage';
const PICKED_PORTRAIT_NAME = 'Elder Sage';
const TAKE_LOOK = 'Take this look.';
const NO_LOOK = 'No new look.';

const results = [];
const check = (name, pass, detail) => {
  results.push({ check: name, pass, detail });
  console.log(`${pass === null ? '~' : pass ? '✓' : '✗'} ${name}${detail ? ` — ${detail}` : ''}`);
};

const browser = await chromium.launch({ args: ['--no-sandbox'], env });
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
const consoleErrors = [];
page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
page.on('pageerror', (e) => consoleErrors.push('pageerror: ' + e.message));
// ⚑ A bare "Failed to load resource" console line does not say WHICH resource,
// which is useless when one appears. Record the URL alongside it.
page.on('response', (r) => {
  if (r.status() >= 400) consoleErrors.push(`HTTP ${r.status()} ${r.url()}`);
});

await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
const characterName = await joinAsNewCharacter(page, 'stone');
await page.waitForFunction(() => !!window.game?.character, null, { timeout: 120_000 });
await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
// Where a fresh character wakes, before any WARP: the city stone authors no
// heirHome, so its heir must wake here too (plan-vertical-slice.md VS4).
const freshSpawn = await page.evaluate(() => ({ x: window.game.character.getX(), y: window.game.character.getY() }));

// The develop panel is a large draggable table over the right-hand side; a real
// mouse click under it hits the table instead of the element, silently.
await page.evaluate(() => {
  const p = document.getElementById('developPanel');
  if (p) p.style.display = 'none';
});

const cmd = async (text) => {
  await page.evaluate((t) => {
    const input = document.getElementById('console_command');
    input.value = t;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, text);
  await page.waitForTimeout(600);
};

const primeRoot = () => page.evaluate(() => {
  if (!window.__auraRoot) {
    let r = window.game.character.plate.parent;
    while (r.parent) r = r.parent;
    window.__auraRoot = r;
  }
  return true;
});

// The badge is read off the rendered scene graph: window.game is a four-method
// façade and every "is something offered" getter on it reads undefined.
const badgeCount = () => page.evaluate(() => {
  let n = 0;
  const walk = (c) => {
    if (c?.visible === false) return;
    if (typeof c?.text === 'string' && c.text.trim() === 'E') n++;
    (c?.children || []).forEach(walk);
  };
  walk(window.__auraRoot);
  return n;
});

const panel = () => page.evaluate(() => {
  const el = document.getElementById('conversation');
  if (!el || el.classList.contains('hidden')) return null;
  return {
    actor: el.querySelector('.conversationActor')?.textContent?.trim() ?? '',
    lines: el.querySelector('.conversationLines')?.textContent?.trim() ?? '',
    // ⚑ The synthetic "Leave." row is EXCLUDED. Back and Leave are automatic
    // and never authored (D15), so a panel with nothing to offer still renders
    // one <li> - counting it scored the correct empty preview as a failure on
    // this script's first green run.
    rows: [...el.querySelectorAll('.conversationRows li')]
      .filter((li) => !li.classList.contains('conversationLeaveRow'))
      .map((li) => li.textContent.trim()),
    locked: [...el.querySelectorAll('.conversationRows li')]
      .filter((li) => !li.classList.contains('conversationLeaveRow'))
      .filter((li) => li.classList.contains('locked'))
      .map((li) => li.textContent.trim()),
  };
});

// ⚑ ~1.4 s HOLD, never keyboard.press(). The interact key is edge-triggered
// from Controls.update, whose clock is rAF-driven, and a headless page throttles
// rAF hard - a short down/up pair can fall entirely between two samples, so the
// key registers in the KeyboardManager and no action ever fires. The first run
// of this script used press() and reported "no panel" four times against a
// perfectly working stone.
const pressInteract = async () => {
  await page.evaluate(() => document.activeElement?.blur());
  await page.keyboard.down('e');
  await page.waitForTimeout(1400);
  await page.keyboard.up('e');
  await page.waitForTimeout(1200);
};

// A real mouse click on a panel row, located by visible text. Synthetic
// dispatch is unreliable inside the SimpleBar-wrapped panel, and the row list is
// rebuilt as the tree refreshes, so a handle can go stale between locating and
// clicking.
const missedClicks = [];

// ⛑ SCROLLS FIRST, AND NAMES WHAT IT ACTUALLY HIT. Both halves were forced by
// C3 step 4: the seed catalog put EIGHT rows in a panel that used to hold one,
// so the list overflows its SimpleBar scroll area and a row's bounding box can
// sit outside the visible region entirely. A mouse click at those coordinates
// then lands on whatever is painted there, silently, and the run reports "the
// pick opened no modal" against a perfectly healthy game.
//
// ⚑ This is C2b's lesson applied one file over: "the click was delivered" and
// "the click reached the row" are different facts, and only the second one
// matters. elementFromPoint is what tells them apart.
const clickRow = async (needle) => {
  const handle = await page.evaluateHandle((n) => {
    const rows = [...document.querySelectorAll('#conversation .conversationRows li')];
    const row = rows.find((li) => li.textContent.includes(n)) ?? null;
    row?.scrollIntoView({ block: 'center' });
    return row;
  }, needle);
  const el = handle.asElement();
  if (!el) { missedClicks.push(`row not found: ${needle}`); return false; }
  await page.waitForTimeout(150);
  const box = await el.boundingBox();
  if (!box) { missedClicks.push(`row detached before the click: ${needle}`); return false; }
  const x = box.x + box.width / 2;
  const y = box.y + box.height / 2;
  const hit = await page.evaluate(([px, py, n]) => {
    const el = document.elementFromPoint(px, py);
    const li = el?.closest('#conversation .conversationRows li');
    return { onRow: !!li && li.textContent.includes(n), what: (el?.textContent ?? '(nothing)').slice(0, 60) };
  }, [x, y, needle]);
  if (!hit.onRow) {
    missedClicks.push(`click for "${needle}" would land on: ${hit.what}`);
    return false;
  }
  await page.mouse.click(x, y);
  await page.waitForTimeout(900);
  return true;
};

// hoverRow parks the pointer on a catalog row and reads the shared skill
// tooltip (plan-ascension.md §13.7 item 3).
//
// ⚑ A REAL pointer move, never a synthetic PointerEvent: the hover is delegated
// off `pointerover` on the rows container, and a dispatched event would prove
// the listener exists while saying nothing about whether the row is reachable
// under the panel's own layout, which is the half a tooltip can lose to a
// z-index or an overflow container.
//
// ⚑ It parks the pointer OFF the panel afterwards. attachTooltips ignores a
// pointerover for the element it is already anchored to, so two hovers in a row
// without leaving in between would read the FIRST row's tooltip twice.
const hoverRow = async (needle, shot) => {
  const handle = await page.evaluateHandle((n) => {
    const rows = [...document.querySelectorAll('#conversation .conversationRows li')];
    const row = rows.find((li) => li.textContent.includes(n)) ?? null;
    row?.scrollIntoView({ block: 'center' });
    return row;
  }, needle);
  const el = handle.asElement();
  if (!el) return null;
  await page.waitForTimeout(150);
  const box = await el.boundingBox();
  if (!box) return null;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.waitForTimeout(400);
  const tip = await page.evaluate(() => {
    const el = document.getElementById('skillTooltip');
    if (!el || el.classList.contains('hidden')) return null;
    return {
      title: el.querySelector('.tooltipTitle')?.textContent?.trim() ?? '',
      subtitle: el.querySelector('.tooltipSubtitle')?.textContent?.trim() ?? '',
      body: el.textContent.replace(/\s+/g, ' ').trim().slice(0, 140),
    };
  });
  // ⚑ The screenshot is taken WHILE the pointer is still on the row: parking
  // first hides the very thing the image is for.
  if (shot) {
    await page.screenshot({ path: shot });
  }
  await page.mouse.move(4, 4);
  await page.waitForTimeout(200);
  return tip;
};

// The cast bar is the ceremony's only client surface until step 6: the utility
// label plus a running countdown.
// ⚑ #castBar hides with `visibility` and NOT with `.hidden`, so it always keeps
// its slot in the column (the conversation panel must not jump when a cast
// starts, L25). The `casting` class HUD.updateCastBar toggles is the signal.
const castBar = () => page.evaluate(() => {
  const el = document.getElementById('castBar');
  if (!el || !el.classList.contains('casting')) return null;
  return el.querySelector('.barText')?.textContent?.trim() ?? '';
});

const confirmModal = () => page.evaluate(() => {
  const el = document.getElementById('confirmRow');
  if (!el || el.classList.contains('hidden')) return null;
  const btn = el.querySelector('.confirmRowConfirm');
  return {
    body: el.querySelector('.confirmRowBody')?.textContent?.trim() ?? '',
    confirm: btn?.textContent?.trim() ?? '',
    disabled: !!btn?.classList.contains('disabled'),
  };
});

const clickConfirm = async () => {
  const el = await page.$('#confirmRow .confirmRowConfirm');
  if (!el) { missedClicks.push('confirm button not found'); return false; }
  const b = await el.boundingBox();
  if (!b) { missedClicks.push('confirm button not laid out'); return false; }
  await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2);
  await page.waitForTimeout(900);
  return true;
};

// The panel's own Back button (D15; the ceremony's Back, PO 2026-11-18).
const clickBack = async () => {
  const el = await page.$('#conversation .conversationBack');
  const b = el && await el.boundingBox();
  if (!b) { missedClicks.push('back button not laid out'); return false; }
  await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2);
  await page.waitForTimeout(600);
  return true;
};

// A look step (plan-ascension-ceremony.md D8): the picker drawn in place of the
// rows. Null when the panel is not on one.
const lookStep = () => page.evaluate(() => {
  const step = document.querySelector('#conversation .conversationRows li.conversationLookStep');
  if (!step) return null;
  const take = document.querySelector('#conversation .conversationLookTake');
  return {
    slots: [...step.querySelectorAll('.lookOptions')].map((e) => e.dataset.slot),
    tiles: [...step.querySelectorAll('.lookOption')].map((e) => e.dataset.item),
    selected: [...step.querySelectorAll('.lookOption.selected')].map((e) => e.dataset.item),
    preview: step.querySelector('.lookPreview .medallion')?.dataset.portrait ?? '',
    takeLocked: !!take?.classList.contains('locked'),
    take: take?.textContent?.trim() ?? '',
    skip: document.querySelector('#conversation .conversationLookSkip')?.textContent?.trim() ?? '',
  };
});

// A real mouse click on a look tile (pointerdown, like every HUD control).
const clickTile = async (item) => {
  const el = await page.$(`#conversation .conversationLookStep .lookOption[data-item="${item}"]`);
  if (el) await el.scrollIntoViewIfNeeded();
  const b = el && await el.boundingBox();
  if (!b) { missedClicks.push(`tile not laid out: ${item}`); return false; }
  await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2);
  await page.waitForTimeout(500);
  return true;
};

// The two look steps the quick way: take the portrait, skip the ring.
const walkLookSteps = async () => {
  await clickTile(PICKED_PORTRAIT);
  await clickRow(TAKE_LOOK);
  await clickRow(NO_LOOK);
  await page.waitForTimeout(600); // the server's draft lands a tick after the click
};

const xpText = () => page.evaluate(() =>
  document.querySelector('#xpBar .barText')?.textContent?.trim()
  ?? document.getElementById('xpBar')?.textContent?.trim() ?? '');

// GOD because the run stands still for a while beside a village full of aggro
// radii, and a dead player nulls character.plate - every scene-graph read then
// throws mid-assertion and reads exactly like a crash in the feature.
await cmd('GOD on');
await cmd(WARP_TO);
// The camera interpolates slowly across a large jump; the badge is server
// state and arrives sooner, but settle anyway so a screenshot is honest.
await page.waitForTimeout(6000);
await primeRoot();

// --- leg 1: the site is offered -------------------------------------------
await page.waitForFunction(() => true, null, { timeout: 5_000 });
const badge = await badgeCount();
check('the site offers an interaction', badge > 0, `${badge} badge(s) lit`);

// --- leg 2: a level-1 character gets the PREVIEW ---------------------------
await pressInteract();
const low = await panel();
check('the panel opens', low !== null, low ? `actor "${low.actor}"` : 'no panel');
check('and it is the STONE that answered',
  !!low && low.actor.includes(ACTOR),
  low ? `actor "${low.actor}"` : 'no panel');
check('below the cap the greeting is the preview',
  !!low && low.lines.includes(PREVIEW_LINE) && !low.lines.includes(READY_LINE),
  low ? low.lines.replace(/\s+/g, ' ').slice(0, 90) : 'no panel');
// ⭐ FLIPPED BY plan-ascension-sites.md C2 (was: "the preview offers no rows").
// Below the cap there is still nothing to DO here (the row is inert and clicking
// it does nothing), but there is now something to READ: the price, composed live
// from the catalog node's own gate instead of hand-typed into the lines beside it.
check('⭐ the preview offers ONE locked row, and it names the price (C2)',
  !!low && low.locked.length === 1 && low.locked[0].includes(`level ${PRICE}`),
  low ? `locked: ${low.locked.join(' | ') || '(none)'}` : 'no panel');
check('...and the lines beside it no longer hand-type that number',
  !!low && !low.lines.includes(String(PRICE)),
  low ? low.lines.replace(/\s+/g, ' ').slice(0, 90) : 'no panel');

await page.screenshot({ path: `.claude/skills/verify/c2a-site-preview-${label}.png` });

// --- leg 3: raise ONLY the level -------------------------------------------
// Leave first: the client owns POSITION in the tree, so a panel left open would
// keep rendering the node it is standing on even after the entry node moves.
// Closing and reopening is what asks the server the question again.
await page.keyboard.press('Escape');
await page.waitForTimeout(600);

const xpBefore = await xpText();
// Leg 3b (plan-vertical-slice.md R12): both sides of the stone's price. One
// level short is still refused; landing exactly on it opens the stone.
await cmd(`XP ${xpToReach(PRICE - 1)}`);
await page.waitForTimeout(1500);
await pressInteract();
const short = await panel();
check('one level below the price the stone still refuses, and counts',
  !!short && !short.lines.includes(READY_LINE) && short.locked.length === 1
    && short.locked[0].includes(`(${PRICE - 1}/${PRICE})`),
  short ? `locked: ${short.locked.join(' | ') || '(none)'}` : 'no panel');
await page.keyboard.press('Escape');
await page.waitForTimeout(600);
await cmd(`XP ${xpToReach(PRICE) - xpToReach(PRICE - 1)}`);
await page.waitForTimeout(1500);
const xpAfter = await xpText();
check('the XP cheat landed (the premise of leg 4)',
  xpBefore !== xpAfter,
  `"${xpBefore}" → "${xpAfter}"`);

// --- leg 4: exactly at the price the gated greeting replaces it -------------
await pressInteract();
const high = await panel();
check('exactly at the price the stone greets differently',
  !!high && high.lines.includes(READY_LINE) && !high.lines.includes(PREVIEW_LINE),
  high ? high.lines.replace(/\s+/g, ' ').slice(0, 90) : 'no panel');
check('and it is still the stone',
  !!high && high.actor.includes(ACTOR),
  high ? `actor "${high.actor}"` : 'no panel');

check('...and offers the way to the reward list',
  !!high && high.rows.some((r) => r.includes(CATALOG_ROW)),
  high ? `rows: ${high.rows.join(' | ') || '(none)'}` : 'no panel');

await page.screenshot({ path: `.claude/skills/verify/c2a-site-ready-${label}.png` });

// --- leg 5: the GENERATED rows ---------------------------------------------
// Everything above this line is authored content. This row leads to a node
// whose rows exist in no file at all, so reaching it is the only proof the
// catalog is wired to the panel: forgetting core/game.go's SetRowSource shows an
// empty stone and fails no Go test.
await clickRow(CATALOG_ROW);
const catalog = await panel();
check('the catalog node opens', !!catalog && catalog.lines.includes(CATALOG_LINE),
  catalog ? catalog.lines.replace(/\s+/g, ' ').slice(0, 80) : 'no panel');
// plan-appearance.md C5b: the stone says what it gives on top of the pick.
check('the catalog names the stone\'s bonus look', !!catalog && catalog.lines.includes(BONUS_LINE),
  catalog ? catalog.lines.replace(/\s+/g, ' ').slice(0, 160) : 'no panel');

const rows = catalog ? catalog.rows : [];
const ungatedRow = rows.find((r) => r.includes(UNGATED_ROW));
const emptyRow = rows.find((r) => r.includes(EMPTY_PICK));

const lockedRows = catalog ? catalog.locked : [];
const gatedLocked = lockedRows.find((r) => r.includes(GATED_ROW));

// ⭐ THE REAL SEED CATALOG, which is what changed at C3 step 4: a first life at
// the cap meets five pickable rows and three locked ones, so the gated leg and
// the ceremony leg both have a real subject in the same pass.
check('a gated entry is SHOWN locked, never hidden (D18)', !!gatedLocked,
  gatedLocked ?? `locked rows: ${lockedRows.join(' | ') || '(none)'}`);
check('...with the gate named and its progress composed for this player',
  !!gatedLocked && /0\s*\/\s*3/.test(gatedLocked) && /ascension/i.test(gatedLocked),
  gatedLocked ?? '(no gated row)');
check('...and no bogus "level 0" wall is drawn beside it',
  !!gatedLocked && !/level\s*0/i.test(gatedLocked), gatedLocked ?? '(no gated row)');

// ⭐ INVERTED AT C3 STEP 4, and the inversion is the D14 rule rather than a
// tweak: the ascend-anyway row is offered ONLY when nothing is pickable, so
// beside five real choices it must be ABSENT. Against the old one-entry probe
// catalog nothing was pickable and this asserted the opposite: the same rule,
// read against the content that now exists.
check('the ascend-anyway row is NOT offered while real picks are on screen (D14)',
  emptyRow === undefined, `rows: ${rows.join(' | ')}`);

// ⭐ THE ORDER ON SCREEN IS THE ORDER THE STONE AUTHORED (sites C3 / D3, P8).
// The catalog is sorted by unlock key, so until C3 the rows arrived
// alphabetically whatever anyone wanted; now the site names its list and the
// panel must follow it. The city stone authors its six takeable rewards
// first and its three walls last, which is BOTH the design (a player who can
// take something meets it before the locks) and the test: alphabetically
// Blight and Frost Shield would be interleaved among the pickable rows.
//
// ⛑ This is the only place a browser can see C3 at all. The two stones' lists
// differ, but the front stone's catalog sits behind an orc gate no harness can
// pay (C1), so "a site owns its rewards" reaches the screen HERE or nowhere.
const firstLocked = rows.findIndex((r) => lockedRows.some((l) => l === r));
const lastPickable = rows.reduce((acc, r, i) => (lockedRows.some((l) => l === r) ? acc : i), -1);
check('⭐ the rows arrive in the order the STONE authored, not alphabetically (C3)',
  firstLocked > 0 && lastPickable >= 0 && firstLocked > lastPickable,
  `rows: ${rows.join(' | ')}`);

// --- leg 5b: the row says what the ability DOES (§13.7 item 3) --------------
// The wire carries the row's `skill_id` and the client feeds the spellbook's own
// by-id tooltip, so this leg is the whole feature end to end: a Go pin proves
// the id rides the row, and nothing but a browser proves the id becomes words a
// player can read beside the panel.
const pickTip = await hoverRow(UNGATED_ROW);
check('hovering a pickable reward shows the ability tooltip',
  pickTip?.title === UNGATED_ROW,
  pickTip ? `"${pickTip.title}" / ${pickTip.subtitle}` : 'no tooltip appeared');
check('...as the LEVEL 1 preview, which is what a pick actually hands over',
  !!pickTip && /Lv\s*1\s*\//.test(pickTip.subtitle),
  pickTip?.subtitle ?? '(no tooltip)');

// ⭐ THE LOCKED ROW IS THE POINT OF THE FEATURE. A gate is only worth showing
// instead of hiding if the player can find out what is behind it: an
// unreadable named wall is indistinguishable from one that is merely hard. It
// is also the row most likely to lose the tooltip by accident: the locked
// branch rewrites the text, empties the reply and binds no click handler.
const lockedTip = await hoverRow(GATED_ROW, `.claude/skills/verify/c2a-catalog-tooltip-${label}.png`);
check('⭐ ...and a LOCKED row carries its tooltip too',
  lockedTip?.title === GATED_ROW,
  lockedTip ? `"${lockedTip.title}" / ${lockedTip.subtitle}` : 'no tooltip appeared');
check('...with real effect text, not just a name',
  !!lockedTip && lockedTip.body.length > lockedTip.title.length + lockedTip.subtitle.length + 4,
  lockedTip?.body ?? '(no tooltip)');

if (ungatedRow) {
  // ⚑ Matching the DISPLAY name proves the client rendered what /skills served:
  // this row is authored `RimeBurst` and must reach the panel as `Rime-Burst`.
  check('an ungated entry renders under its authored displayName', true, ungatedRow);

  // ⭐ plan-ascension-ceremony.md AC1: a pick is only REMEMBERED. It opens no
  // countdown and starts nothing; it walks to the generated summary, whose one
  // Confirm is the only thing that starts the channel (D1, L3).
  await clickRow(UNGATED_ROW);
  check('⭐ a gift pick opens no countdown (AC1)', (await confirmModal()) === null, 'no modal on the pick');
  check('...and starts nothing', (await castBar()) === null, 'no cast bar after the pick');
  await page.waitForTimeout(600); // the server's draft lands a tick after the click

  // ⭐ plan-ascension-ceremony.md AC2 (D7, D8): the gift leads to the portrait
  // step, drawn as the look picker with ONLY the stone's portraits, one slot.
  // The panel as a player first sees it, unscrolled (what fits above the fold).
  const shotTop = (name) => page.evaluate(() => {
    const body = document.querySelector('#conversation .conversationBody');
    const scroller = body?.querySelector('.simplebar-content-wrapper') ?? body;
    if (scroller) scroller.scrollTop = 0;
  }).then(() => page.waitForTimeout(200))
    .then(() => page.screenshot({ path: `.claude/skills/verify/c2a-${name}-top-${label}.png` }));
  await shotTop('portrait-step');
  const portraitStep = await lookStep();
  check('⭐ the gift leads to the portrait step, drawn as the look picker (AC2)',
    !!portraitStep && portraitStep.slots.join() === 'portrait'
      && portraitStep.tiles.join() === STEP_PORTRAITS.join(),
    portraitStep ? `slots ${portraitStep.slots.join()} tiles ${portraitStep.tiles.join()}` : 'no picker');
  check('...nothing selected, the take row inert, "No new look." offered',
    !!portraitStep && portraitStep.selected.length === 0 && portraitStep.takeLocked && portraitStep.skip === NO_LOOK,
    portraitStep ? `selected [${portraitStep.selected}] take "${portraitStep.take}" skip "${portraitStep.skip}"` : 'no picker');
  await clickTile(PICKED_PORTRAIT);
  const selectedStep = await lookStep();
  check('...a tile selects and previews, and sends nothing',
    !!selectedStep && selectedStep.selected.join() === PICKED_PORTRAIT && selectedStep.preview === PICKED_PORTRAIT
      && !selectedStep.takeLocked && selectedStep.take === TAKE_LOOK,
    selectedStep ? `selected [${selectedStep.selected}] preview ${selectedStep.preview}` : 'no picker');
  await page.screenshot({ path: `.claude/skills/verify/c2a-portrait-step-${label}.png` });
  await clickRow(TAKE_LOOK);
  const ringStep = await lookStep();
  check('⭐ taking it opens the ring step, the stone\'s ring only',
    !!ringStep && ringStep.slots.join() === 'ring' && ringStep.tiles.join() === STEP_RINGS.join(),
    ringStep ? `slots ${ringStep.slots.join()} tiles ${ringStep.tiles.join()}` : 'no picker');
  await clickRow(NO_LOOK);
  await page.waitForTimeout(600);

  const summary = await panel();
  check('⭐ the summary names every pick in order (D6)',
    !!summary && summary.locked.join(' | ')
      === `Gift: ${UNGATED_ROW} | Portrait: ${PICKED_PORTRAIT_NAME} | Ring: none`,
    summary ? `locked: ${summary.locked.join(' | ') || '(none)'}` : 'no panel');
  check('...and offers Confirm', !!summary && summary.rows.some((r) => r.includes(CONFIRM_ROW)),
    summary ? `rows: ${summary.rows.join(' | ')}` : 'no panel');
  await page.screenshot({ path: `.claude/skills/verify/c2a-summary-${label}.png` });
  await shotTop('summary');

  // Back from the summary reopens the ring step (the panel's own Back).
  await clickBack();
  const ringAgain = await lookStep();
  check('Back from the summary reopens the ring step', !!ringAgain && ringAgain.slots.join() === 'ring',
    ringAgain ? `slots ${ringAgain.slots.join()}` : 'no picker');

  // Back twice more returns to the gift list, and a re-pick replaces the line.
  await clickBack();
  await clickBack();
  const again = await panel();
  check('Back returns to the gift list', !!again && again.rows.some((r) => r.includes(REPICK_ROW)),
    again ? `rows: ${again.rows.join(' | ')}` : 'no panel');
  await clickRow(REPICK_ROW);
  await walkLookSteps();
  const repicked = await panel();
  check('...and a re-pick changes the summary line',
    !!repicked && repicked.locked.some((r) => r.includes(`Gift: ${REPICK_ROW}`))
      && !repicked.locked.some((r) => r.includes(UNGATED_ROW)),
    repicked ? `locked: ${repicked.locked.join(' | ') || '(none)'}` : 'no panel');
  // Back to the reward the rest of this run is about.
  await clickBack();
  await clickBack();
  await clickBack();
  await clickRow(UNGATED_ROW);
  await walkLookSteps();

  // ⭐ D21 on the summary: Confirm opens the COUNTDOWN and sends nothing until
  // it is confirmed; the modal lists the picks and names who ends (Q1).
  await clickRow(CONFIRM_ROW);
  const modal = await confirmModal();
  check('Confirm opens the countdown, listing the pick (D6)',
    modal !== null && modal.body.includes(`Gift: ${UNGATED_ROW}`)
      && modal.body.includes(`Portrait: ${PICKED_PORTRAIT_NAME}`) && /journey ends here\./.test(modal.body),
    modal ? modal.body.replace(/\s+/g, ' ').slice(0, 90) : 'no modal');
  check('...with the confirm button counting down and disabled',
    !!modal && modal.disabled && /\(\d\)/.test(modal.confirm), modal ? modal.confirm : 'no modal');
  check('...and nothing has started yet', (await castBar()) === null, 'no cast bar while it waits');

  // The countdown is 5 s; wait it out and confirm.
  await page.waitForTimeout(6200);
  const armed = await confirmModal();
  check('...the button arms when the countdown runs out',
    !!armed && !armed.disabled, armed ? `"${armed.confirm}" disabled=${armed.disabled}` : 'no modal');

  await clickConfirm();
  const bar = await castBar();
  check('confirming starts the ceremony channel',
    bar !== null && /ascend/i.test(bar), bar ?? 'no cast bar');

  // ⭐ FOLLOW-UP ②: the ceremony gets the stage to itself. The server ends the
  // session the tick the channel starts (refreshConversations), so the panel is
  // gone from the very next snapshot and the motes have the screen. ⚑ Asserted
  // against the SERVER's close, not a client hide: a client that merely hid the
  // panel would still be in a session the server believed was open.
  const duringChannel = await panel();
  check('...and the ceremony closes the panel that started it',
    duringChannel === null, duringChannel ? `panel still open: ${duringChannel.rows.join(' | ')}` : 'closed');

  // Mid-channel: the motes are collapsing, which is the only moment the effect
  // can be seen at all. The E press costs 2.6 s of the ten and proves the
  // second half of the rule — refreshConversations clears a session stamped by
  // handleInteracts in the same Update, so a player cannot talk their way out
  // of a ceremony they started.
  await pressInteract();
  check('...and E during the ceremony reopens nothing', (await panel()) === null,
    'no panel mid-channel');
  // ⚑ Shot at ~6 s of the 10, deliberately: the swarm's collapse is eased, so a
  // frame grabbed at 1 s shows motes still parked three character-widths out
  // and reads as "the effect barely exists". This is the frame to judge it on.
  await page.waitForTimeout(3_000);
  await page.screenshot({ path: `.claude/skills/verify/c2a-channelling-${label}.png` });

  // ⭐ THE WHOLE LOOP, and the only place it can be seen: stand still for the
  // channel and the character is spent. The server ends the session and closes
  // the socket with NO message, so a client that did not ask whose rows the
  // truth lives in would show "Connection lost" after ten seconds of pageantry
  // (P13). Landing on character-select is what says the ceremony worked.
  await page.waitForTimeout(14_000);
  const ended = await page.evaluate(() => {
    const sel = document.getElementById('characterSelect');
    const banner = document.getElementById('alertBanner');
    return {
      onSelect: !!sel && !sel.classList.contains('hidden'),
      banner: banner && !banner.classList.contains('hidden') ? banner.textContent.trim() : '',
    };
  });
  check('the completed ceremony lands on character select (P13)', ended.onSelect,
    `banner: ${ended.banner || '(none)'}`);
  check('...and never shows the "Connection lost" banner',
    !/connection lost/i.test(ended.banner), ended.banner || '(none)');
  await page.screenshot({ path: `.claude/skills/verify/c2a-ascended-${label}.png` });

  // ⭐ plan-appearance.md C5b (D21c): the stone's bonus look rides the
  // sacrifice's transaction. The row is the unambiguous proof (bloodline scope,
  // this slot); the heir's creation picker offering the tile is what a player
  // sees. ⚑ SELECT only: the dev DB is read, never written, here.
  try {
    const row = execFileSync('docker', ['exec', 'aura-dev-db', 'psql', '-U', 'aura', '-d', 'aura', '-tAc',
      `SELECT u.scope || ':' || u.slot_index FROM game.appearance_unlocks u
         JOIN game.characters c ON c.account_id = u.account_id AND c.slot_index = u.slot_index
        WHERE c.name = '${characterName}' AND u.item_key = '${BONUS_LOOK}'`], { encoding: 'utf8' }).trim();
    check('the stone\'s bonus look is granted to the line (C5b)', /^bloodline:\d+$/.test(row), row || 'no row');
    // plan-ascension-ceremony.md AC2: the picked portrait rides the same
    // transaction; the skipped ring and the other portrait do not.
    const picked = execFileSync('docker', ['exec', 'aura-dev-db', 'psql', '-U', 'aura', '-d', 'aura', '-tAc',
      `SELECT string_agg(u.item_key || ':' || u.scope, ',' ORDER BY u.item_key) FROM game.appearance_unlocks u
         JOIN game.characters c ON c.account_id = u.account_id AND c.slot_index = u.slot_index
        WHERE c.name = '${characterName}' AND u.item_key IN ('crowned-heir', 'elder-sage', 'ring-heirloom')`],
      { encoding: 'utf8' }).trim();
    check('⭐ the picked portrait is granted to the line, nothing else of the steps (AC2)',
      picked === `${PICKED_PORTRAIT}:bloodline`, picked || 'no row');
  } catch (e) {
    check('the stone\'s bonus look is granted to the line (C5b)', null, `no docker DB: ${String(e).slice(0, 80)}`);
  }
  const offered = async () => page.$$eval('#characterCreation .lookOption', (els) => els.map((e) => e.dataset.item));
  try {
    await page.click('#characterSelect .slotCard[data-slot-index="0"]');
    // ⚑ ATTACHED, not visible: creation keeps its tiles behind "Change look",
    // so a visible wait timed out on a healthy screen (red since before AC1).
    await page.waitForSelector('#characterCreation .lookOption.selected', { state: 'attached', timeout: 30_000 });
    const tiles = await offered();
    const worn = await page.$$eval('#characterCreation .lookOption.selected', (els) => els.map((e) => e.dataset.item));
    check('the heir\'s creation offers the bonus look (C5b)', tiles.includes(BONUS_LOOK), tiles.join(' '));
    check('...without wearing it (the predecessor never did)', !worn.includes(BONUS_LOOK), worn.join(' + '));
    check('⭐ ...and offers the picked portrait, not worn, not the other (AC2, R8)',
      tiles.includes(PICKED_PORTRAIT) && !worn.includes(PICKED_PORTRAIT) && !tiles.includes('crowned-heir'),
      tiles.join(' '));
    await page.screenshot({ path: `.claude/skills/verify/c2a-heir-${label}.png` });

    // ⭐ THE HEIR IN THE WORLD (plan-vertical-slice.md VS4, the heir walk's
    // mechanical half). c1-bloodline-seed proves a hand-inserted row reaches a
    // join; this proves the CEREMONY's row does: the heir created on the screen
    // above joins at level 1, wakes where a fresh character wakes (the city
    // stone authors no heirHome), and finds the gift in the spellbook at 1.
    const heirName = harnessCharacterName('heir');
    // ⚑ window.game.character is the ANCESTOR until the heir's player arrives:
    // the façade is only reassigned on a new player, so waiting for "a
    // character" passes at once on the stale one. Wait for a different object.
    await page.evaluate(() => { window.__ancestor = window.game?.character; });
    await page.fill('#characterCreation .characterNameInput', heirName);
    await page.click('#characterCreation .characterCreateSubmit');
    await page.waitForSelector('#accountScreens.hidden', { state: 'attached', timeout: 120_000 });
    await page.waitForFunction(() => !!window.game?.character && window.game.character !== window.__ancestor,
      null, { timeout: 120_000 });
    await page.waitForSelector(`#spellbookList li[data-skill-id="${GIFT_ID}"]`, { state: 'attached', timeout: 30_000 })
      .catch(() => {});
    const heir = await page.evaluate((id) => ({
      x: window.game.character.getX(),
      y: window.game.character.getY(),
      xp: document.querySelector('#xpBar .barText')?.textContent?.trim() ?? '',
      gift: document.querySelector(`#spellbookList li[data-skill-id="${id}"] .skillLevel`)?.textContent?.trim() ?? '',
    }), GIFT_ID);
    check('⭐ the heir joins at level 1 (VS4)', /^XP 0\/300$/.test(heir.xp), heir.xp || '(no XP bar)');
    check('⭐ ...with the gift in the spellbook at level 1 (VS4)', /^1\/\d+$/.test(heir.gift),
      heir.gift ? `${UNGATED_ROW} ${heir.gift}` : `no ${UNGATED_ROW} row`);
    const woke = Math.hypot(heir.x - freshSpawn.x, heir.y - freshSpawn.y) / 120;
    check('...and wakes where a fresh character wakes (no heirHome on this stone)', woke <= 3,
      `${woke.toFixed(1)} u from the fresh spawn (${(freshSpawn.x / 120).toFixed(1)}, ${(freshSpawn.y / 120).toFixed(1)})`);
  } catch (e) {
    // Dump what the creation screen holds before anyone theorises.
    const dom = await page.evaluate(() => {
      const c = document.getElementById('characterCreation');
      return c ? `hidden=${c.classList.contains('hidden')} tiles=${c.querySelectorAll('.lookOption').length}`
        + ` selected=${c.querySelectorAll('.lookOption.selected').length}`
        + ` sel-hidden=${document.getElementById('characterSelect')?.classList.contains('hidden')}`
        : 'no #characterCreation';
    }).catch((err) => String(err));
    check('the heir\'s creation offers the bonus look (C5b)', false, `${String(e).slice(0, 80)} | ${dom}`);
  }
} else {
  // ⚑ RED, not SKIP. Before C3 step 4 an absent reward row was the correct
  // answer to an empty catalog; now the seed ships and this row is authored, so
  // its absence means the bloodline already spent it, the catalog stopped
  // loading, or the row source came unwired. All three are failures.
  const why = `no ungated ${UNGATED_ROW} row. rows: ${rows.join(' | ') || '(none)'}`;
  check('an ungated entry renders under its authored displayName', false, why);
  check('⭐ a gift pick opens no countdown (AC1)', false, why);
  check('⭐ the pick leads to the summary, which names it (D6)', false, why);
  check('Confirm opens the countdown, listing the pick (D6)', false, why);
  check('...with the confirm button counting down and disabled', false, why);
  check('...and nothing has started yet', false, why);
  check('...the button arms when the countdown runs out', false, why);
  check('confirming starts the ceremony channel', false, why);
  check('...and the ceremony closes the panel that started it', false, why);
  check('...and E during the ceremony reopens nothing', false, why);
  check('the completed ceremony lands on character select (P13)', false, why);
  check('...and never shows the "Connection lost" banner', false, why);
}

await page.screenshot({ path: `.claude/skills/verify/c2a-catalog-${label}.png` });

check('no console errors', consoleErrors.length === 0,
  consoleErrors.slice(0, 3).join(' | ') || 'clean');
if (missedClicks.length) {
  console.log(`  ! undelivered clicks: ${missedClicks.join(' | ')}`);
}

const passed = results.filter((r) => r.pass === true).length;
const skipped = results.filter((r) => r.pass === null).length;
console.log(`\n${passed}/${results.length - skipped} checks passed${skipped ? `, ${skipped} skipped` : ''}`);
await browser.close();
process.exit(passed + skipped === results.length ? 0 : 1);
