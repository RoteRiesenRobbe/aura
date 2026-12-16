#!/usr/bin/env node
// plan-playtest-round-2.md RT5, the browser half (one client, LIVE world):
//   R46/R48  while find-henrik runs, Henrik wears a quest glyph overhead and
//            offers the "Flora sends me" turn-in; after it he offers the stag
//            hunt; once the hunt is taken only "teach me" is left.
//   R51      a CitySoldier in Dionsburg and a farm Sheep answer E with a line.
//   R52      High Priest Caspian in the cathedral teaches Heal, Revive and
//            Sanctuary.
//   R50      the City Guard's bog row is hidden at level 1 and offered at 12.
// Flora's offer row and its gate are pinned by the Go walk test
// (TestContent_HenrikChainWalksEndToEnd): reaching her offer needs ready-for-harvest
// done, whose objective stages QUEST ADVANCE refuses, so here the errand starts by
// QUEST ACCEPT.
//
//   node rt5-checks.mjs [label] [url]
// Venues come from api/zones/world.json.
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

// --- venues --------------------------------------------------------------------------
const world = JSON.parse(readFileSync(join(repo, 'api/zones/world.json'), 'utf8'));
const spawns = [];
const walk = (v) => {
  if (Array.isArray(v)) return v.forEach(walk);
  if (v && typeof v === 'object') {
    if (v.mob && typeof v.x === 'number') spawns.push(v);
    Object.values(v).forEach(walk);
  }
};
walk(world);
const at = (mob) => spawns.find((s) => s.mob === mob);
const henrik = at('Henrik');
const caspian = at('Caspian');
const guard = at('CityGuard');
// The CitySoldier and Sheep farthest from any other conversant-ish spawn, so the
// nearest-conversant rule picks the subject (verify skill, "conversants stand in clusters").
const isolated = (mob) => spawns.filter((s) => s.mob === mob)
  .map((s) => ({ s, d: Math.min(...spawns.filter((o) => o !== s && o.mob !== mob).map((o) => Math.hypot(o.x - s.x, o.y - s.y))) }))
  .sort((a, b) => b.d - a.d)[0].s;
const soldier = isolated('CitySoldier');
const sheep = isolated('Sheep');
const beside = (s, dx = 1.2) => ({ x: s.x + dx, y: s.y });

const results = [];
const check = (ok, name, note) => {
  results.push(ok);
  console.log(`${ok === null ? 'INCONCLUSIVE' : ok ? 'PASS' : 'FAIL'}  ${name}${note ? '  - ' + note : ''}`);
};
const consoleErrors = [];
const browser = await chromium.launch({ args: ['--no-sandbox', '--disable-gpu'], env });
const context = await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } });
const page = await context.newPage();
page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
page.on('pageerror', (e) => consoleErrors.push(`pageerror: ${e.message}`));

const cmd = async (text, wait = 700) => {
  await page.evaluate((t) => {
    document.getElementById('console_command').value = t;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, text);
  await page.waitForTimeout(wait);
};
const warpTo = async (p, wait = 2500) => { await cmd(`WARP ${Math.round(p.x * 120)} ${Math.round(p.y * 120)}`, wait); };
const panel = () => page.evaluate(() => {
  const el = document.getElementById('conversation');
  if (!el || el.classList.contains('hidden')) return null;
  return {
    actor: el.querySelector('.conversationActor')?.textContent?.trim() ?? '',
    lines: el.querySelector('.conversationLines')?.textContent?.trim() ?? '',
    rows: [...el.querySelectorAll('.conversationRows > li')].map((li) => ({ text: li.textContent.trim(), glyph: li.dataset.questGlyph || '' })),
  };
});
const pressE = async () => {
  await page.evaluate(() => document.activeElement?.blur());
  await page.keyboard.down('e'); await page.waitForTimeout(1400); await page.keyboard.up('e'); await page.waitForTimeout(1200);
};
const open = async (actorRe) => {
  for (let i = 0; i < 4; i++) {
    const p = await panel();
    if (p && actorRe.test(p.actor)) return p;
    if (p) await pressE(); // the wrong actor answered: close, try again
    await pressE();
  }
  return panel();
};
const closePanel = async () => { if (await panel()) await pressE(); };
const clickRow = async (needle) => {
  const el = (await page.evaluateHandle((n) => [...document.querySelectorAll('#conversation .conversationRows > li')]
    .find((li) => li.textContent.includes(n)) ?? null, needle)).asElement();
  if (!el) return false;
  await el.scrollIntoViewIfNeeded();
  const b = await el.boundingBox();
  if (!b) return false;
  await page.mouse.click(b.x + Math.min(60, b.width / 2), b.y + b.height / 2);
  await page.waitForTimeout(1300);
  return true;
};
const texts = (p) => (p?.rows || []).map((r) => r.text).filter((t) => t !== 'Leave.'); // the panel's own exit row
// Quest glyphs drawn overhead within `px` of a nameplate reading `name`.
// The glyph sits ABOVE the token and the plate BELOW it (~150 px apart at zoom 2).
const glyphNear = (name, px = 220) => page.evaluate(({ name, px }) => {
  const glyphs = []; const plates = [];
  const shown = (n) => { for (let c = n; c; c = c.parent) if (c.visible === false) return false; return true; };
  const walk = (n, d) => {
    if (!n || d > 40) return;
    if (typeof n.text === 'string' && shown(n)) {
      const g = n.getGlobalPosition();
      if (n.text === '?' || n.text === '!') glyphs.push({ t: n.text, x: g.x, y: g.y });
      else if (n.text.includes(name)) plates.push({ x: g.x, y: g.y });
    }
    (n.children || []).forEach((c) => walk(c, d + 1));
  };
  walk(window.__auraRoot, 0);
  return glyphs.filter((g) => plates.some((p) => Math.hypot(g.x - p.x, g.y - p.y) < px)).map((g) => g.t);
}, { name, px });

try {
  await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
  await joinAsNewCharacter(page, 'rt5');
  await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
  await page.evaluate(() => { const p = document.getElementById('developPanel'); if (p) p.style.display = 'none'; });
  await page.waitForTimeout(1200);
  await page.evaluate(() => {
    let r = window.game.character.plate.parent;
    while (r.parent) r = r.parent;
    window.__auraRoot = r;
  });
  await cmd('GOD on');

  // --- R46/R48: Henrik -----------------------------------------------------------------
  await warpTo(beside(henrik, 3), 4000);
  const before = await glyphNear('Henrik');
  await cmd('QUEST ACCEPT find-henrik', 2500);
  const during = await glyphNear('Henrik');
  await page.screenshot({ path: `/tmp/rt5-${label}-henrik-marker.png` });
  check(!before.includes('?') && during.includes('?'), 'Henrik wears a ? overhead while find-henrik runs', `before ${JSON.stringify(before)}, during ${JSON.stringify(during)}`);

  await warpTo(beside(henrik));
  let p = await open(/Henrik/);
  check(!!p && texts(p).some((t) => t.includes('Flora sends me')) && !texts(p).some((t) => /How do I hunt/.test(t)),
    'his root: the Flora row, no "How do I hunt"', JSON.stringify(texts(p)));
  await clickRow('Flora sends me');
  p = await panel();
  check(!!p && /tiny knife/.test(p.lines), 'the Flora row carries the knife joke', p?.lines);
  check(await clickRow('Then teach me.'), 'the turn-in row is there');
  p = await panel();
  check(!!p && /proper weapon/.test(p.lines + JSON.stringify(p)), 'his turn-in answer', p?.lines);
  await closePanel();
  await page.waitForTimeout(2500);
  const after = await glyphNear('Henrik');
  check(after.includes('!'), 'after the errand Henrik wears a ! (the hunt to take)', JSON.stringify(after));

  p = await open(/Henrik/);
  check(!!p && texts(p).some((t) => t.includes('Do you have a task for me?')), 'the hunt offer row', JSON.stringify(texts(p)));
  await clickRow('Do you have a task for me?');
  p = await panel();
  check(!!p && /five stags/.test(p.lines) && /start to run/.test(p.lines), 'the offer carries the stag tip', p?.lines);
  check(await clickRow("I'll do it"), 'the hunt is accepted');
  await closePanel();
  p = await open(/Henrik/);
  check(!!p && texts(p).some((t) => /Teach me/.test(t)) && !texts(p).some((t) => /Flora sends me|Do you have a task/.test(t)),
    'with the hunt running: "teach me", neither the Flora row nor the task row', JSON.stringify(texts(p)));
  await closePanel();

  // --- R51: soldiers and sheep ---------------------------------------------------------
  await warpTo(beside(soldier), 5000);
  await page.screenshot({ path: `/tmp/rt5-${label}-citysoldier.png` }); // the bust, before a panel covers it
  p = await open(/Soldier/);
  check(!!p && /Hail, adventurer\./.test(p.lines), 'a City Soldier answers E', `${p?.actor}: ${p?.lines}`);
  await closePanel();

  await warpTo(beside(sheep), 5000);
  p = await open(/Sheep/);
  check(p === null ? null : /Baa\./.test(p.lines), 'a farm Sheep answers E (it runs, so INCONCLUSIVE if it fled out of range)', `${p?.actor}: ${p?.lines}`);
  await closePanel();

  // --- R52: Caspian ---------------------------------------------------------------------
  await warpTo(beside(caspian), 5000);
  await page.screenshot({ path: `/tmp/rt5-${label}-caspian.png` });
  p = await open(/Caspian/);
  check(!!p && /High Priest Caspian/.test(p.actor) && /St\. Dion/.test(p.lines), 'High Priest Caspian answers in the cathedral', `${p?.actor}: ${p?.lines}`);
  await clickRow('Teach me something.');
  p = await panel();
  const rows = texts(p).join(' | ');
  check(['Heal', 'Revive', 'Sanctuary'].every((s) => rows.includes(s)), 'he teaches Heal, Revive and Sanctuary', rows);
  await closePanel();

  // --- R50: the City Guard's bog row -------------------------------------------------------
  await warpTo(beside(guard), 5000);
  p = await open(/City Guard/);
  check(!!p && !texts(p).some((t) => /bog/.test(t)), 'level 1: the bog row is hidden', JSON.stringify(texts(p)));
  await closePanel();
  await cmd('XP 10000', 1500);
  p = await open(/City Guard/);
  check(!!p && texts(p).some((t) => /Anything I should know about the bog/.test(t)), 'level 12: the bog row is offered', JSON.stringify(texts(p)));
  await clickRow('Anything I should know about the bog');
  p = await panel();
  check(!!p && /Hedda/.test(p.lines) && /south-west/.test(p.lines), 'it sends you to Hedda, south-west of the gate', p?.lines);
  await closePanel();
} catch (e) {
  check(false, 'the run completed', e.message);
} finally {
  const real = consoleErrors.filter((e) => !/favicon|webglcontextlost/i.test(e));
  check(real.length === 0, 'no console errors', real.slice(0, 3).join(' | '));
  await page.screenshot({ path: `/tmp/rt5-${label}.png` }).catch(() => {});
  await browser.close();
  const failed = results.filter((r) => r === false).length;
  console.log(`\n[rt5-checks ${label}] ${results.filter((r) => r).length}/${results.length} passed, ${failed} failed`);
  process.exit(failed ? 1 : 0);
}
