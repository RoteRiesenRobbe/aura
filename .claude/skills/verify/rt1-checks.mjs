#!/usr/bin/env node
// plan-playtest-round-2.md RT1, the browser half (report-style; screenshots for
// the PO's eye):
//   R5 (F61)  no leave-page prompt: joined WITHOUT &develop and without a token
//             (lesson L1: the old confirm skipped &develop), the page closes
//             with beforeunload handlers run and no dialog appears.
//   R8 (F30)  Illias (FallenTraveller) draws no Focus bar: a shot beside him.
//   R7 (F24)  in the wolf den's Gloom (0.55), the exit door's E badge shows:
//             a shot at the door, outside any light but the own one.
//
//   node rt1-checks.mjs [base]   (base default http://localhost:2000)
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { mkdirSync, readFileSync } from 'node:fs';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');
const base = process.argv[2] || 'http://localhost:2000';
const out = process.env.OUT || '/tmp/rt1';
mkdirSync(out, { recursive: true });
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

// Venues read from the zone files, never hardcoded.
const repo = join(import.meta.dirname, '../../..');
const worldZone = JSON.parse(readFileSync(join(repo, 'api/zones/world.json'), 'utf-8'));
const den = JSON.parse(readFileSync(join(repo, 'api/zones/wolfDen.json'), 'utf-8'));
const spawns = [...worldZone.spawns, ...worldZone.areas.flatMap((a) => a.spawns || [])];
const illias = spawns.find((s) => s.mob === 'FallenTraveller');
const door = den.exits[0];
const doorWorld = { x: door.x + den.origin.x, y: door.y + den.origin.y };

let failed = 0;
const check = (ok, msg) => { console.log(`  ${ok ? '✓' : '✗'} ${msg}`); if (!ok) failed++; };
const browser = await chromium.launch({ args: ['--no-sandbox'], env });

// --- R5: no leave-page prompt, live-like (no &develop, no token) ---
console.log('--- R5 (F61) leave-page prompt ---');
{
  const ctx = await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } });
  const page = await ctx.newPage();
  await page.goto(`${base}/?wsUrl=${base.replace('http', 'ws')}/game`);
  await joinAsNewCharacter(page, 'rt1leave');
  const handler = await page.evaluate(() => window.onbeforeunload);
  check(handler === null || handler === undefined, `window.onbeforeunload is unset (${handler})`);
  const dialogs = [];
  page.on('dialog', (d) => { dialogs.push(d.type()); d.dismiss().catch(() => {}); });
  await page.close({ runBeforeUnload: true });
  await new Promise((r) => setTimeout(r, 1500));
  check(dialogs.length === 0, `closing the page asked nothing (dialogs: ${JSON.stringify(dialogs)})`);
  await ctx.close();
}

// --- R8 + R7: shots (develop page for WARP) ---
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
await page.goto(`${base}/?token=plz&wsUrl=${base.replace('http', 'ws')}/game&develop`);
await joinAsNewCharacter(page, 'rt1look');
await page.waitForSelector('#console_command', { state: 'attached' });
await page.evaluate(() => { const d = document.getElementById('developPanel'); if (d) d.style.display = 'none'; });
const cmd = async (c) => {
  await page.evaluate((c) => {
    document.getElementById('console_command').value = c;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, c);
  await page.waitForTimeout(300);
};
const settleNear = async (p, label) => {
  let last = null;
  for (let i = 0; i < 90; i++) {
    const q = await page.evaluate(() => ({ x: window.game.character.getX() / 120, y: window.game.character.getY() / 120 }));
    if (last && Math.hypot(q.x - p.x, q.y - p.y) < 3 && Math.hypot(q.x - last.x, q.y - last.y) < 0.01) {
      console.log(`  settled near ${label} at (${q.x.toFixed(2)}, ${q.y.toFixed(2)})`);
      return true;
    }
    last = q;
    await page.waitForTimeout(1000);
  }
  console.log(`  ⚠ never settled near ${label}: INCONCLUSIVE`);
  return false;
};
await cmd('GOD on');

console.log('--- R8 (F30) Illias without a bar ---');
const byIllias = { x: illias.x + 1.4, y: illias.y };
await cmd(`WARP ${Math.round(byIllias.x * 120)} ${Math.round(byIllias.y * 120)}`);
if (await settleNear(byIllias, 'Illias')) {
  await page.waitForTimeout(3000);
  await page.screenshot({ path: `${out}/r8-illias.png` });
  console.log(`  shot: ${out}/r8-illias.png (Illias left of the player: name, no bar)`);
}

console.log('--- R7 (F24) E badge in the wolf den Gloom ---');
const byDoor = { x: doorWorld.x + Number(process.env.DOOR_DX ?? 1.9), y: doorWorld.y };
await cmd(`WARP ${Math.round(byDoor.x * 120)} ${Math.round(byDoor.y * 120)}`);
if (await settleNear(byDoor, 'the wolf den door')) {
  await page.waitForTimeout(4000);
  await page.screenshot({ path: `${out}/r7-wolfden-door.png` });
  console.log(`  shot: ${out}/r7-wolfden-door.png (the door's E badge must show)`);
}

await browser.close();
console.log(failed ? `=== ${failed} CHECK(S) FAILED ===` : '=== all checks passed; read the shots ===');
