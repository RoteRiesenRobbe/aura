#!/usr/bin/env node
// The vertical slice's VS2 at the game surface, on the LIVE world (boot WITHOUT
// -debug-zones): plan-vertical-slice.md VS2, the playtest border signs.
//
// For each of the six PlaytestBorder placements (api/zones/world.json):
//   a  walking into range speaks the ambient line "END OF PLAYTEST AREA"
//      (a speech bubble in the scene graph);
//   b  E opens a conversation on "Playtest Border" with the end-of-area line.
// The player warps 8 u away first (outside the 4.0 talk range), then 2.5 u
// away on the slice side, so the second warp is a rising edge.
//
// ⚑ Restart aurad first and run this script ALONE (standing conversant rule).
//
// Usage: node .claude/skills/verify/vs2-playtest-border.mjs [label] [url]
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');

const label = process.argv[2] || 'run';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

const AMBIENT = 'END OF PLAYTEST AREA';
const LINE = 'You have reached the end of the playtest area. Come back here later.';

// shield, a far point (out of range) and a near point (in range), slice side.
const SHIELDS = [
  { name: 'City -> Northgate', at: { x: -49.4, y: -38.5 }, far: { x: -49.4, y: -30.5 }, near: { x: -49.4, y: -36.0 } },
  { name: 'City -> Southgate (south of the Warlord arena, VS-F1)', at: { x: -59.5, y: 64 }, far: { x: -59.5, y: 56 }, near: { x: -59.5, y: 61.5 } },
  { name: 'Sorrowfen -> Southgate', at: { x: -89.5, y: 92.9 }, far: { x: -97.5, y: 92.9 }, near: { x: -92, y: 92.9 } },
  { name: 'Sorrowfen -> Fallow Reach', at: { x: -136.8, y: 110.5 }, far: { x: -136.8, y: 102.5 }, near: { x: -136.8, y: 108 } },
  { name: 'Sorrowfen -> Fallow Reach (east gap, no road)', at: { x: -103.2, y: 110.5 }, far: { x: -103.2, y: 102.5 }, near: { x: -103.2, y: 108 } },
  { name: 'Grimwatch arrival', at: { x: 27.6, y: -16.9 }, far: { x: 38.1, y: -16.9 }, near: { x: 30.1, y: -16.9 } }, // east of the shield: at the arrival point the tunnel exit (1.8 u) is nearer than the shield (2.4 u),
];

const browser = await chromium.launch({ args: ['--no-sandbox'], env });
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
const consoleErrors = [];
page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
page.on('pageerror', (e) => consoleErrors.push('pageerror: ' + e.message));

const results = [];
const check = (name, pass, detail) => results.push({ check: name, pass, detail });

await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
await joinAsNewCharacter(page, 'vs2border');
await page.waitForFunction(() => !!window.game?.character, null, { timeout: 120_000 });
await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
await page.evaluate(() => {
  const p = document.getElementById('developPanel'); if (p) p.style.display = 'none';
  let r = window.game.character.plate.parent; while (r.parent) r = r.parent; window.__auraRoot = r;
});

const cmd = async (text) => {
  await page.evaluate((t) => {
    document.getElementById('console_command').value = t;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, text);
  await page.waitForTimeout(900);
};
const warpTo = (p) => cmd(`WARP ${Math.round(p.x * 120)} ${Math.round(p.y * 120)}`);
const pos = () => page.evaluate(() => ({
  x: +(window.game.character.getX() / 120).toFixed(2), y: +(window.game.character.getY() / 120).toFixed(2),
}));
const worldHas = (needle) => page.evaluate((n) => {
  let hit = false;
  const walk = (c) => { if (hit) return; if (typeof c?.text === 'string' && c.text.includes(n)) hit = true; (c?.children || []).forEach(walk); };
  walk(window.__auraRoot);
  return hit;
}, needle);
const panel = () => page.evaluate(() => {
  const el = document.getElementById('conversation');
  if (!el || el.classList.contains('hidden')) return null;
  return {
    actor: el.querySelector('.conversationActor')?.textContent?.trim() ?? '',
    lines: el.querySelector('.conversationLines')?.textContent?.trim() ?? '',
  };
});
const press = async (key) => {
  await page.evaluate(() => document.activeElement?.blur());
  await page.keyboard.down(key); await page.waitForTimeout(1400); await page.keyboard.up(key);
  await page.waitForTimeout(900);
};

await cmd('GOD on');

for (const s of SHIELDS) {
  await warpTo(s.far);
  await page.waitForTimeout(2500);
  const farHeard = await worldHas(AMBIENT);
  await warpTo(s.near);
  let heard = false;
  for (let i = 0; i < 30 && !heard; i++) { heard = await worldHas(AMBIENT); if (!heard) await page.waitForTimeout(300); }
  const at = await pos();
  check(`${s.name}: the ambient line on approach`, !farHeard && heard,
    `out of range: ${farHeard}, in range: ${heard}, player at ${JSON.stringify(at)}`);

  let p = null;
  for (let i = 0; i < 3 && !(p && p.actor === 'Playtest Border'); i++) {
    if (p) await press('e');
    await press('e');
    p = await panel();
  }
  check(`${s.name}: E opens the Playtest Border with its line`,
    !!p && p.actor === 'Playtest Border' && p.lines.includes(LINE), JSON.stringify(p));
  await page.screenshot({ path: `/tmp/claude-1000/s/433882007602/scratchpad/vs2-${label}-${SHIELDS.indexOf(s)}.png` });
  if (p) await press('e');
}

await browser.close();
let fails = 0;
for (const r of results) {
  if (!r.pass) fails++;
  console.log(`${r.pass ? 'PASS' : 'FAIL'}  ${r.check}\n      ${r.detail}`);
}
console.log(`\n${results.length - fails}/${results.length} passed; console errors: ${consoleErrors.length}`);
consoleErrors.slice(0, 5).forEach((e) => console.log('  ' + e));
process.exit(fails ? 1 : 0);
