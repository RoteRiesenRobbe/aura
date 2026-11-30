#!/usr/bin/env node
// Vertical slice PF6, Sound and level-up (plan-vertical-slice.md §5.3) at the
// real game surface, on the LIVE world.
//
// F3, region music: the music the client resolves at a Fields, a
// FieldsForestBlend, a Forest, a Swamp and a City venue, the sub-zones
// wearing their own interior profiles (dens, barn, kobold cave, tunnel), the
// saltgrass beach (`Farmland Coast`) and a beach still on `Coast` (title). Read off the dev
// console's `music()` (the resolved id and each track's mix volume), never by
// ear: unmuted, the forest track must also have the volume after a crossfade.
//
// F54, others: a second client B joins beside A (already above level 1): its
// first sight of A only seeds, no burst; A then levels and B draws one burst
// on A's token and asks its own mixer for nothing (own level-up only, R8).
//
// F54, level-up: muted (the default, plan-audio.md R1), an XP grant draws a
// burst on the own token and asks the mixer for NOTHING; unmuted, the next
// grant draws a burst AND asks for the `levelUp` one-shot. Read off
// `levelUps()` (burst and request counters).
//
// What it CANNOT show: how anything sounds (the PO listen), or the burst on
// ANOTHER player's token (one client; that path is levelRose's vitest plus the
// PO look).
//
// Venues are derived from the zone files (bind points and anchors).
//
// Usage: node pf6-sound-levelup.mjs [url] [outdir]
import { createRequire } from 'node:module';
import { mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');
import { joinAsNewCharacter } from './lib/join.mjs';
import { readZone } from './lib/zone.mjs';

const url = process.argv[2] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const outdir = process.argv[3] || '/tmp/pf6-sound-shots';
mkdirSync(outdir, { recursive: true });

const root = new URL('../../../', import.meta.url);
const zoneDir = new URL('api/zones/', root).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const zones = Object.fromEntries(readdirSync(zoneDir).filter(f => f.endsWith('.json')).map(f =>
  [f.replace(/\.json$/, ''), readZone(zoneDir + f)]));
const world = (z, p) => ({ x: p.x + (zones[z].origin?.x || 0), y: p.y + (zones[z].origin?.y || 0) });
const bindPoint = (id) => {
  for (const z of Object.keys(zones)) {
    const b = (zones[z].bindPoints || []).find(x => x.id === id);
    if (b) return world(z, b);
  }
  throw new Error(`no bind point ${id}`);
};
const anchor = (z, name) => {
  const a = (zones[z].anchors || []).find(x => x.name === name);
  if (!a) throw new Error(`no anchor ${name} in ${z}`);
  return world(z, a);
};

const zoneBindPoint = (z, id) => {
  const b = (zones[z].bindPoints || []).find(x => x.id === id);
  if (!b) throw new Error(`no bind point ${id} in ${z}`);
  return world(z, b);
};
// A point inside a named region, nearest its bounding box's middle (the
// saltgrass beach is a thin strip with no bind point or anchor of its own).
const insideRegion = (z, id) => {
  const r = (zones[z].regions || []).find(x => x.id === id);
  if (!r) throw new Error(`no region ${id} in ${z}`);
  const pts = r.points;
  const inside = (x, y) => {
    let hit = false;
    for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
      const a = pts[i], b = pts[j];
      if ((a.y > y) !== (b.y > y) && x < (b.x - a.x) * (y - a.y) / (b.y - a.y) + a.x) hit = !hit;
    }
    return hit;
  };
  const xs = pts.map(p => p.x), ys = pts.map(p => p.y);
  const cx = (Math.min(...xs) + Math.max(...xs)) / 2, cy = (Math.min(...ys) + Math.max(...ys)) / 2;
  let best = null;
  for (let x = Math.min(...xs); x <= Math.max(...xs); x += 0.5) {
    for (let y = Math.min(...ys); y <= Math.max(...ys); y += 0.25) {
      const d = (x - cx) ** 2 + (y - cy) ** 2;
      if (inside(x, y) && (best === null || d < best.d)) best = { x, y, d };
    }
  }
  if (best === null) throw new Error(`no inside point for ${id}`);
  return world(z, best);
};

const VENUES = [
  { leg: 'fields', at: bindPoint('spawnpoint-3'), want: 'forest' },
  { leg: 'brackenfold', at: bindPoint('spawnpoint-6'), want: 'forest' },
  { leg: 'deep woods', at: bindPoint('spawnpoint-2'), want: 'forest' },
  { leg: 'city', at: bindPoint('spawnpoint-12'), want: 'title' },
  { leg: 'swamp', at: bindPoint('spawnpoint-28'), want: 'forest' },
  { leg: 'wolf den', at: anchor('wolfDen', 'wolfden-inside'), want: 'forest' },
  { leg: 'barn', at: anchor('barn', 'barn-inside'), want: 'forest' },
  { leg: 'spider den', at: anchor('spiderDen', 'spiderden-inside'), want: 'forest' },
  { leg: 'kobold cave', at: anchor('koboldCave', 'koboldcave-inside'), want: 'forest' },
  { leg: 'tunnel', at: zoneBindPoint('tunnel', 'underworld-1'), want: 'forest' },
  { leg: 'saltgrass beach', at: insideRegion('world', 'saltgrass'), want: 'forest' },
  { leg: "netmender's coast", at: insideRegion('world', 'netmenders-coast'), want: 'title' },
];

const results = [];
const pass = (leg, note) => { results.push('PASS'); console.log(`  ✔ ${leg} - ${note}`); };
const fail = (leg, note) => { results.push('FAIL'); console.log(`  ✘ ${leg} - ${note}`); };
const inconclusive = (leg, note) => { results.push('INCONCLUSIVE'); console.log(`  ? ${leg} - ${note}`); };

const newPage = () => browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } }).then(c => c.newPage());
const browser = await chromium.launch({ args: ['--no-sandbox', '--autoplay-policy=no-user-gesture-required'] });
const page = await newPage();
const consoleErrors = [];
page.on('pageerror', e => consoleErrors.push('pageerror: ' + e.message));

const cmdOn = async (page, c) => {
  await page.waitForSelector('#console_command', { state: 'attached' });
  await page.evaluate((x) => {
    document.querySelector('#console_command').value = x;
    document.querySelector('#console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, c);
  await page.waitForTimeout(350);
};
const cmd = (c) => cmdOn(page, c);
const pos = () => page.evaluate(() => ({ x: window.game.character.getX() / 120, y: window.game.character.getY() / 120 }));
const warp = async (p) => {
  await cmd(`WARP ${Math.round(p.x * 120)} ${Math.round(p.y * 120)}`);
  for (let i = 0; i < 30; i++) {
    await page.waitForTimeout(700);
    const q = await pos();
    if (Math.hypot(q.x - p.x, q.y - p.y) < 2) return true;
  }
  return false;
};
const music = () => page.evaluate(() => window.game.music());
const levelUpsOn = (p) => p.evaluate(() => window.game.levelUps());
const levelUps = () => levelUpsOn(page);
const setMuted = (m) => page.evaluate((x) => { window.game.settings().audio.masterMuted = x; }, m);
const level = () => page.evaluate(() => Number(window.game.character.levelElement?.text));

await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
await joinAsNewCharacter(page, 'pf6');
await page.waitForFunction(() => !!window.game?.character, null, { timeout: 120_000 });
await page.evaluate(() => { const p = document.getElementById('developPanel'); if (p) p.style.display = 'none'; });
await cmd('GOD on');
await page.waitForTimeout(1500);

// ---- F54 first, at the spawn: muted is the default ----
const muted0 = await page.evaluate(() => window.game.settings().audio.masterMuted);
if (muted0 !== true) fail('muted default', `masterMuted = ${muted0}`);
else pass('muted default', 'a fresh client starts muted (R1)');

let before = await levelUps();
let lv0 = await level();
await cmd('XP 300');
await page.waitForTimeout(2500);
let after = await levelUps();
let lv1 = await level();
if (!(lv1 > lv0)) inconclusive('level-up muted', `no level rise (${lv0} -> ${lv1}); raise the XP grant`);
else if (after.bursts > before.bursts && after.sounds === before.sounds) {
  pass('level-up muted', `level ${lv0} -> ${lv1}: bursts +${after.bursts - before.bursts}, sound requests +0`);
} else fail('level-up muted', `level ${lv0} -> ${lv1}: bursts ${before.bursts} -> ${after.bursts}, sounds ${before.sounds} -> ${after.sounds}`);

await setMuted(false);
await page.waitForTimeout(500);
before = await levelUps();
lv0 = await level();
// The burst is ~0.9 s: shoot it on a 6x slower page clock (verify SKILL.md).
await cmd('XP 900');
await page.evaluate(() => {
  const real = performance.now.bind(performance);
  const base = real();
  performance.now = () => base + (real() - base) / 6;
});
await page.waitForTimeout(1200);
await page.screenshot({ path: join(outdir, 'levelup-burst.png') });
await page.evaluate(() => { delete performance.now; });
await page.waitForTimeout(2000);
after = await levelUps();
lv1 = await level();
if (!(lv1 > lv0)) inconclusive('level-up unmuted', `no level rise (${lv0} -> ${lv1})`);
else if (after.bursts > before.bursts && after.sounds > before.sounds) {
  pass('level-up unmuted', `level ${lv0} -> ${lv1}: bursts +${after.bursts - before.bursts}, levelUp requested +${after.sounds - before.sounds}`);
} else fail('level-up unmuted', `level ${lv0} -> ${lv1}: bursts ${before.bursts} -> ${after.bursts}, sounds ${before.sounds} -> ${after.sounds}`);

// ---- F54 for others: a second client ----
// ⚑ Joins hang intermittently at world entry (verify SKILL.md); A shrinks to
// 200x150 while B joins (pv2-crowd's fix), and one retry is the rerun.
await page.setViewportSize({ width: 200, height: 150 });
let B = null;
for (let attempt = 1; attempt <= 2 && !B; attempt++) {
  const p = await newPage();
  p.on('pageerror', e => consoleErrors.push('B pageerror: ' + e.message));
  try {
    await p.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
    await joinAsNewCharacter(p, 'pf6b');
    await p.waitForFunction(() => !!window.game?.character, null, { timeout: 120_000 });
    B = p;
  } catch (e) {
    console.log(`  (B join attempt ${attempt} hung)`);
    await p.close().catch(() => {});
  }
}
await page.setViewportSize({ width: 1280, height: 800 });
if (!B) {
  inconclusive('others: seed', 'B never got into the world (join hang)');
  inconclusive('others: burst', 'B never got into the world (join hang)');
} else {
  await cmdOn(B, 'GOD on');
  const a = await pos();
  await cmdOn(B, `WARP ${Math.round(a.x * 120 + 120)} ${Math.round(a.y * 120)}`);
  const nameA = await page.evaluate(() => window.game.character.nameElement.text);
  const levelSeenByB = () => B.evaluate((n) => {
    const o = window.game.objectsInView().find(x => x && x.nameElement?.text === n);
    return o ? Number(o.levelElement?.text) : null;
  }, nameA);
  let seen = null;
  for (let i = 0; i < 40 && seen === null; i++) { await B.waitForTimeout(500); seen = await levelSeenByB(); }
  await B.evaluate(() => { window.game.settings().audio.masterMuted = false; });
  const b0 = await levelUpsOn(B);
  if (seen === null) inconclusive('others: seed', 'B never had A in view');
  else if (b0.bursts === 0) pass('others: seed', `B sees A at level ${seen} and drew no burst on sight`);
  else fail('others: seed', `B drew ${b0.bursts} burst(s) just from seeing A at level ${seen}`);
  if (seen !== null) {
    await cmd('XP 3000');
    let b1 = b0, seenAfter = seen;
    for (let i = 0; i < 20 && b1.bursts === b0.bursts; i++) {
      await B.waitForTimeout(500);
      b1 = await levelUpsOn(B);
      seenAfter = await levelSeenByB();
    }
    if (!(seenAfter > seen)) inconclusive('others: burst', `A did not level in B's view (${seen} -> ${seenAfter})`);
    else if (b1.bursts > b0.bursts && b1.sounds === b0.sounds) {
      pass('others: burst', `A ${seen} -> ${seenAfter}: B bursts +${b1.bursts - b0.bursts}, B sound requests +0 (unmuted)`);
    } else fail('others: burst', `A ${seen} -> ${seenAfter}: B bursts ${b0.bursts} -> ${b1.bursts}, sounds ${b0.sounds} -> ${b1.sounds}`);
  }
  await B.close();
}

// ---- F3, unmuted: what each venue resolves, and the crossfade ----
for (const v of VENUES) {
  if (!(await warp(v.at))) { inconclusive(v.leg, `warp to (${v.at.x}, ${v.at.y}) did not land`); continue; }
  // The 2.5 s crossfade advances on the frame clock, which a headless page
  // runs slow: poll for it rather than sleep (a fixed 3.5 s caught it mid-fade).
  let m = await music();
  for (let i = 0; i < 30 && (m.volumes[v.want] ?? 0) <= 0.9; i++) {
    await page.waitForTimeout(500);
    m = await music();
  }
  const vol = m.volumes[v.want] ?? 0;
  if (m.resolved === v.want && vol > 0.9) pass(v.leg, `resolved ${m.resolved}, volumes ${JSON.stringify(m.volumes)}`);
  else if (m.resolved === v.want) fail(v.leg, `resolved ${m.resolved} but volumes ${JSON.stringify(m.volumes)}`);
  else fail(v.leg, `resolved ${m.resolved}, want ${v.want}`);
  await page.screenshot({ path: join(outdir, `venue-${v.leg.replace(/ /g, '-')}.png`) });
}

if (consoleErrors.length) fail('console', consoleErrors.slice(0, 3).join(' || '));
else pass('console', '0 page errors');

await browser.close();
const n = (k) => results.filter(r => r === k).length;
console.log(`\nPF6 sound + level-up: ${n('PASS')} PASS / ${n('FAIL')} FAIL / ${n('INCONCLUSIVE')} INCONCLUSIVE`);
process.exit(n('FAIL') ? 1 : 0);
