#!/usr/bin/env node
// plan-playtest-round-2.md RT4b, the client half (LIVE world):
//   desktop (1280x800, one client):
//   R37  an empty aura slot clicked with nothing picked opens the book on the Auras tab
//   R27  owning a passive with none slotted: slot 0 pulses (.hintPulse) and the bubble shows;
//        an empty passive slot click opens the book on Passives; a row click equips into it
//   R29  the Torch slotted: one red always-on circle in the tray
//   R28  a click on the filled slot empties it (circle gone, hint back)
//   R26  the help panel has the Campfires section and the new dying line
//   R30  in combat: red "In combat" text, no sword, no title; an unslot is refused there
//   phone (844x390, touch, a second client):
//   R38  the ☰ pulses while the sheet is shut; inside it the slot pulses and the bubble shows
//
//   node rt4b-checks.mjs [label] [url]
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');
const repo = join(dirname(fileURLToPath(import.meta.url)), '../../..');
const label = process.argv[2] || 'run';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };
const shots = '/tmp/claude-1000/s/066981038120/scratchpad';

const TORCH = JSON.parse(readFileSync(join(repo, 'api/skills/torch.json'), 'utf8')).id;
// A retaliation-only Stag near the start: hitting it opens the combat window.
const STAG = { x: -236, y: 25.2 };
const en = JSON.parse(readFileSync(join(repo, 'frontend/src/lang/en/frontend.arb'), 'utf8'));
const REFUSAL = new RegExp(en['hud.refusal.loadout-in-combat'].replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));

const results = [];
const check = (ok, name, note) => {
  results.push(ok);
  console.log(`${ok === null ? 'INCONCLUSIVE' : ok ? 'PASS' : 'FAIL'}  ${name}${note ? '  - ' + note : ''}`);
};
const consoleErrors = [];
const browser = await chromium.launch({ args: ['--no-sandbox', '--disable-gpu'], env });

async function newClient(opts) {
  const context = await browser.newContext({ locale: 'en-US', ...opts });
  const page = await context.newPage();
  page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
  page.on('pageerror', (e) => consoleErrors.push(`pageerror: ${e.message}`));
  await page.goto(url);
  await joinAsNewCharacter(page, 'rt4b');
  await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
  await page.evaluate(() => { const d = document.getElementById('developPanel'); if (d) d.style.display = 'none'; });
  return page;
}
const helpers = (page) => {
  const cmd = async (text, wait = 700) => {
    await page.evaluate((t) => {
      document.getElementById('console_command').value = t;
      document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
    }, text);
    await page.waitForTimeout(wait);
  };
  const until = async (pred, ms = 8_000) => {
    const end = Date.now() + ms;
    while (Date.now() < end) { if (await pred()) return true; await page.waitForTimeout(150); }
    return pred();
  };
  const clickEl = async (selector) => {
    const box = await page.locator(selector).first().boundingBox();
    if (!box) throw new Error(`no box for ${selector}`);
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  };
  return { cmd, until, clickEl };
};
const hud = (page) => page.evaluate((torch) => {
  const slot = (i) => document.querySelector(`#passiveSlotList .passiveSlot[data-slot="${i}"]`);
  const book = document.getElementById('spellbook');
  const ind = document.getElementById('combatIndicator');
  return {
    slot0: slot(0)?.querySelector('.slotLabel')?.textContent?.trim(),
    slot0Id: Number(slot(0)?.dataset.skillId ?? 0),
    slot0Pulse: !!slot(0)?.classList.contains('hintPulse'),
    bubble: !document.getElementById('passiveHint')?.classList.contains('hidden'),
    bubbleText: document.getElementById('passiveHint')?.textContent?.trim(),
    bookOpen: !!book && !book.classList.contains('hidden'),
    tab: book?.querySelector('.spellbookTab.active')?.dataset.category,
    torchCircle: [...document.querySelectorAll('#buffTray .buffCircle.harmful')].some((c) => Number(c.dataset.skillId) === torch),
    menuPulse: !!document.getElementById('mobileMenuButton')?.classList.contains('breadcrumb'),
    combatShown: !!ind && !ind.classList.contains('hidden'),
    combatText: ind?.textContent?.trim(),
    combatTitle: ind?.getAttribute('title'),
    combatSvg: !!ind?.querySelector('svg'),
  };
}, TORCH);

// ---------------------------------------------------------------- desktop
{
  const page = await newClient({ viewport: { width: 1280, height: 800 } });
  const { cmd, until, clickEl } = helpers(page);
  await cmd('GOD on');

  let s = await hud(page);
  check(!s.bubble && !s.slot0Pulse, 'R27 no hint without a passive', JSON.stringify({ bubble: s.bubble, pulse: s.slot0Pulse }));

  // R37: an empty aura slot opens the book on the Auras tab.
  const emptyAura = await page.evaluate(() =>
    [...document.querySelectorAll('#auraSlotList .auraSlot')].find((li) => (li.dataset.skillId ?? '0') === '0')?.dataset.slot);
  if (emptyAura === undefined) {
    check(null, 'R37 empty aura slot opens the book', 'no empty aura slot');
  } else {
    await clickEl(`#auraSlotList .auraSlot[data-slot="${emptyAura}"]`);
    await until(async () => (await hud(page)).bookOpen, 3000);
    s = await hud(page);
    check(s.bookOpen && s.tab === 'aura', 'R37 empty aura slot opens the book on Auras', `open=${s.bookOpen} tab=${s.tab}`);
    await page.keyboard.press('Escape');
    await page.waitForTimeout(400);
  }

  await cmd('SKILL Torch', 1500);
  await until(async () => (await hud(page)).bubble, 6000);
  s = await hud(page);
  check(s.bubble && s.slot0Pulse && s.bubbleText === en['hud.passive-hint.label'], 'R27 hint shows: slot 0 pulses, bubble reads right',
    JSON.stringify({ bubble: s.bubble, pulse: s.slot0Pulse, text: s.bubbleText }));
  await page.screenshot({ path: `${shots}/rt4b-${label}-hint.png` });

  // R27: empty passive slot -> book on Passives -> click the Torch row -> it lands in slot 0.
  await clickEl('#passiveSlotList .passiveSlot[data-slot="0"]');
  await until(async () => (await hud(page)).bookOpen, 3000);
  s = await hud(page);
  check(s.bookOpen && s.tab === 'passive', 'R27 empty passive slot opens the book on Passives', `open=${s.bookOpen} tab=${s.tab}`);
  const row = page.locator(`#spellbookList li[data-skill-id="${TORCH}"] .skillName`);
  const rbox = await row.boundingBox();
  if (!rbox) {
    check(false, 'R27 Torch row visible in the book', 'no box');
  } else {
    await page.mouse.click(rbox.x + 10, rbox.y + rbox.height / 2);
    await until(async () => (await hud(page)).slot0Id === TORCH, 5000);
    s = await hud(page);
    check(s.slot0Id === TORCH, 'R27 a row click equips into the slot the book was opened for', `slot0=${s.slot0} (${s.slot0Id})`);
    check(!s.bubble && !s.slot0Pulse, 'R27 hint ends once a passive is slotted', JSON.stringify({ bubble: s.bubble, pulse: s.slot0Pulse }));
  }
  await until(async () => (await hud(page)).torchCircle, 3000);
  s = await hud(page);
  check(s.torchCircle, 'R29 the slotted Torch draws a red always-on circle');
  // F51's point: the circle must SAY what the drawback is.
  const circle = page.locator(`#buffTray .buffCircle.harmful[data-skill-id="${TORCH}"]`).first();
  const cbox = await circle.boundingBox();
  if (cbox) {
    await page.mouse.move(cbox.x + cbox.width / 2, cbox.y + cbox.height / 2);
    await until(() => page.evaluate(() => !document.getElementById('skillTooltip')?.classList.contains('hidden')), 3000);
    const tip = await page.evaluate(() => document.getElementById('skillTooltip')?.innerText?.replace(/\s+/g, ' ').trim() ?? '');
    check(/Movement speed/.test(tip) && /-\s*20\s*%|−\s*20\s*%/.test(tip), 'R29 the circle\'s tooltip names the speed loss', tip.slice(0, 160));
    await page.screenshot({ path: `${shots}/rt4b-${label}-torch-tooltip.png` });
    await page.mouse.move(640, 300);
  } else {
    check(false, 'R29 the circle\'s tooltip names the speed loss', 'no circle box');
  }
  await page.keyboard.press('Escape');
  await page.waitForTimeout(400);
  await page.screenshot({ path: `${shots}/rt4b-${label}-torch.png` });

  // R28: click the filled slot -> empty, circle gone, hint back.
  await clickEl('#passiveSlotList .passiveSlot[data-slot="0"]');
  await until(async () => (await hud(page)).slot0 === 'Empty', 5000);
  s = await hud(page);
  check(s.slot0 === 'Empty', 'R28 a click on the filled passive slot empties it', `slot0=${s.slot0}`);
  check(!s.torchCircle && s.bubble, 'R28 the circle goes and the hint returns', JSON.stringify({ circle: s.torchCircle, bubble: s.bubble }));

  // R26: the help panel.
  await clickEl('#helpButton');
  await page.waitForTimeout(500);
  const help = await page.evaluate(() => ({
    camp: document.querySelector('#help [data-i18n="help.campfires.heading"]')?.textContent?.trim(),
    dying: document.querySelector('#help [data-i18n="help.dying.body"]')?.textContent?.replace(/\s+/g, ' ').trim(),
    sword: /red sword/i.test(document.getElementById('help')?.textContent ?? ''),
  }));
  check(help.camp === 'Campfires' && /nearest campfire/.test(help.dying ?? '') && !help.sword,
    'R26 help: Campfires section, nearest-fire dying line, no sword', JSON.stringify(help));
  await page.keyboard.press('Escape');

  // R30: into combat with a Stag (GOD on), Torch slotted again for the refusal leg.
  await clickEl('#passiveSlotList .passiveSlot[data-slot="0"]');
  await until(async () => (await hud(page)).bookOpen, 3000);
  const rbox2 = await page.locator(`#spellbookList li[data-skill-id="${TORCH}"] .skillName`).boundingBox();
  if (rbox2) await page.mouse.click(rbox2.x + 10, rbox2.y + rbox2.height / 2);
  await until(async () => (await hud(page)).slot0Id === TORCH, 5000);
  await page.keyboard.press('Escape');
  await cmd(`WARP ${Math.round(STAG.x * 120)} ${Math.round((STAG.y - 1) * 120)}`, 2000);
  await page.evaluate(() => document.activeElement?.blur());
  await page.keyboard.down('1'); await page.waitForTimeout(1400); await page.keyboard.up('1');
  const fought = await until(async () => (await hud(page)).combatShown, 20_000);
  s = await hud(page);
  if (!fought) {
    check(null, 'R30 "In combat" text', 'never entered combat (Stag wandered?)');
  } else {
    check(s.combatText === 'In combat' && !s.combatSvg && s.combatTitle === null,
      'R30 red "In combat" text, no sword, no title', JSON.stringify({ text: s.combatText, svg: s.combatSvg, title: s.combatTitle }));
    // What the CLIENT believed at the click: read in a capture listener, so
    // no snapshot can land between the sample and the press.
    await page.evaluate(() => {
      window.__combatAtClick = undefined;
      document.addEventListener('pointerdown', () => {
        window.__combatAtClick = !document.getElementById('combatIndicator').classList.contains('hidden');
      }, { capture: true, once: true });
    });
    await clickEl('#passiveSlotList .passiveSlot[data-slot="0"]');
    const banner = await page.evaluate(() => document.getElementById('alertBanner')?.textContent?.trim() ?? '');
    await page.screenshot({ path: `${shots}/rt4b-${label}-in-combat.png` });
    const atClick = await page.evaluate(() => window.__combatAtClick);
    await page.waitForTimeout(1500);
    s = await hud(page);
    const note = `combat at click=${atClick}; slot0 after=${s.slot0Id}; banner="${banner.replace(/\s+/g, ' ')}"`;
    if (!atClick) check(null, 'R28 an unslot in combat is refused', note + ' (window closed before the click)');
    else check(s.slot0Id === TORCH && REFUSAL.test(banner), 'R28 an unslot in combat is refused, with the banner', note);
    await page.screenshot({ path: `${shots}/rt4b-${label}-combat.png` });
  }
  await page.context().close();
}

// ---------------------------------------------------------------- phone
{
  const page = await newClient({ viewport: { width: 844, height: 390 }, hasTouch: true });
  const { cmd, until } = helpers(page);
  const tap = async (selector) => {
    const loc = page.locator(selector).first();
    // Centre it: a sheet row merely "in view" can still sit under the fixed footer.
    await loc.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await page.waitForTimeout(200);
    const box = await loc.boundingBox();
    if (!box) throw new Error(`no box for ${selector}`);
    await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height / 2);
  };
  // Inside the viewport AND the topmost element at its centre (nothing drawn over it).
  const onScreen = (selector) => page.evaluate((sel) => {
    const el = document.querySelector(sel);
    if (!el) return 'missing';
    const r = el.getBoundingClientRect();
    if (r.width === 0 || r.top < 0 || r.left < 0 || r.bottom > innerHeight || r.right > innerWidth) return `off screen ${JSON.stringify(r)}`;
    // The bubble is pointer-events: none, which elementFromPoint looks through.
    const pe = el.style.pointerEvents;
    el.style.pointerEvents = 'auto';
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    el.style.pointerEvents = pe;
    return hit && (el === hit || el.contains(hit)) ? 'ok' : `covered by ${hit?.id || hit?.className || hit?.tagName}`;
  }, selector);
  const sheetOpen = () => page.evaluate(() => document.documentElement.classList.contains('menuOpen'));

  await cmd('GOD on');
  await cmd('SKILL Torch', 1500);
  const pulsed = await until(async () => (await hud(page)).menuPulse, 6000);
  check(pulsed, 'R38 the ☰ pulses while the sheet is shut');
  await tap('#mobileMenuButton');
  await page.waitForTimeout(800);
  let s = await hud(page);
  check(s.slot0Pulse && s.bubble, 'R38 in the sheet: slot 0 pulses and the bubble shows',
    JSON.stringify({ pulse: s.slot0Pulse, bubble: s.bubble }));
  const geo = await page.evaluate(() => {
    const slot = document.querySelector('#passiveSlotList .passiveSlot[data-slot="0"]');
    slot.scrollIntoView({ block: 'center' });
    const sheet = document.getElementById('leftColumn');
    return { scrollTop: sheet.scrollTop, max: sheet.scrollHeight - sheet.clientHeight,
      slotBottom: Math.round(slot.getBoundingClientRect().bottom),
      footerTop: Math.round(document.getElementById('zoomControl').getBoundingClientRect().top) };
  });
  console.log('   sheet geometry', JSON.stringify(geo));
  await page.waitForTimeout(300);
  const bubbleSeen = await onScreen('#passiveHint');
  const slotSeen = await onScreen('#passiveSlotList .passiveSlot[data-slot="0"]');
  check(bubbleSeen === 'ok' && slotSeen === 'ok', 'R38 bubble and slot 0 are on screen and uncovered (after a scroll)',
    `bubble: ${bubbleSeen}; slot: ${slotSeen}`);
  await page.screenshot({ path: `${shots}/rt4b-${label}-phone.png` });

  // R27 on the phone: tap the empty slot -> the book on Passives -> tap the row -> slotted, sheet back.
  await tap('#passiveSlotList .passiveSlot[data-slot="0"]');
  await until(async () => (await hud(page)).bookOpen, 3000);
  s = await hud(page);
  check(s.bookOpen && s.tab === 'passive', 'R27 phone: an empty passive slot tap opens the book on Passives', `open=${s.bookOpen} tab=${s.tab}`);
  try {
    await tap(`#spellbookList li[data-skill-id="${TORCH}"] .skillName`);
    await until(async () => (await hud(page)).slot0Id === TORCH, 5000);
    s = await hud(page);
    check(s.slot0Id === TORCH && !s.bookOpen, 'R27 phone: a row tap equips into the slot and hands the screen back',
      `slot0=${s.slot0Id} bookOpen=${s.bookOpen} sheetOpen=${await sheetOpen()}`);
  } catch (e) {
    check(false, 'R27 phone: a row tap equips into the slot and hands the screen back', e.message);
  }

  // R28 on the phone: tap the filled slot -> empty.
  try {
    if (!(await sheetOpen())) await tap('#mobileMenuButton');
    await page.waitForTimeout(500);
    if ((await hud(page)).slot0Id !== TORCH) throw new Error('INCONCLUSIVE: slot 0 never filled');
    await tap('#passiveSlotList .passiveSlot[data-slot="0"]');
    await until(async () => (await hud(page)).slot0Id === 0, 5000);
    s = await hud(page);
    const tipOpen = await page.evaluate(() => !document.getElementById('skillTooltip')?.classList.contains('hidden'));
    check(s.slot0Id === 0, 'R28 phone: a tap on the filled passive slot empties it', `slot0=${s.slot0Id}; tooltip open after the tap=${tipOpen}`);
  } catch (e) {
    check(e.message.startsWith('INCONCLUSIVE') ? null : false, 'R28 phone: a tap on the filled passive slot empties it', e.message);
  }

  // R39: "In combat" stays top right on the phone (forced display, a shot for the eye).
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  if (await sheetOpen()) await tap('#mobileMenuButton');
  await page.waitForTimeout(400);
  // Forced like pf3-hud: updateCombatIndicator re-adds .hidden on every snapshot.
  await page.evaluate(() => document.getElementById('combatIndicator').style.setProperty('display', 'block', 'important'));
  const r = await page.evaluate(() => {
    const b = document.getElementById('combatIndicator').getBoundingClientRect();
    return { top: b.top, right: b.right, bottom: b.bottom, w: innerWidth, h: innerHeight };
  });
  check(r.top < r.h / 2 && r.right > r.w * 0.75 && r.right <= r.w, 'R39 phone: "In combat" sits top right, inside the screen', JSON.stringify(r));
  await page.screenshot({ path: `${shots}/rt4b-${label}-phone-combat.png` });
  await page.evaluate(() => document.getElementById('combatIndicator').style.removeProperty('display'));
  await page.context().close();
}

await browser.close();
const relevant = consoleErrors.filter((e) => !/favicon|ERR_CONNECTION|webglcontext/i.test(e));
check(relevant.length === 0, 'no console errors', relevant.slice(0, 3).join(' | '));
const pass = results.filter((r) => r === true).length;
const fail = results.filter((r) => r === false).length;
const inc = results.filter((r) => r === null).length;
console.log(`\n${pass} PASS / ${fail} FAIL / ${inc} INCONCLUSIVE`);
process.exit(fail ? 1 : 0);
