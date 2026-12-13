#!/usr/bin/env node
// plan-playtest-round-2.md RT4a, the browser half (one client, LIVE world):
//   R23  Flora offers "Warm by the Fire"; at her fire the quest row (with its
//        quest glyph) stands in for Bind & Restock; taking it binds (the wire's
//        home campfire) and the plain row returns; Flora's turn-in closes it.
//   R22  a death near a second discovered fire wakes at THAT fire, not the
//        bound one, and the bind is unchanged.
//   R25  resting at a PERMANENT fire gives the player their own rest trait
//        (a damage buff bought for the run) within a few seconds (2 s rest).
//
//   node rt4a-checks.mjs [label] [url]
// Venues come from the zone files (Flora's spawn, spawnpoint-1, spawnpoint-31).
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');
const repo = join(dirname(fileURLToPath(import.meta.url)), '../../..');
const fb = await import(join(repo, 'frontend/node_modules/flatbuffers/mjs/flatbuffers.js'));
const label = process.argv[2] || 'run';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

const DAMAGE_TRAIT = 183; // camp-damage-buff

// --- wire offsets from the generated bindings (the ct1/ct3 pattern) -----------------
const gsSrc = readFileSync(join(repo, 'api/schema/js/aura-api/game-state.ts'), 'utf8');
const off = (fn) => {
  const m = new RegExp(`^${fn}\\([^)]*\\)[^{]*\\{\\s*const offset = this\\.bb!\\.__offset\\(this\\.bb_pos, (\\d+)\\)`, 'm').exec(gsSrc);
  if (!m) throw new Error(`no offset for GameState.${fn}`);
  return +m[1];
};
const O = { points: off('campPoints'), home: off('homeCampfire') };
const bodyEnum = (file, name) => +new RegExp(`${name} = (\\d+)`).exec(readFileSync(join(repo, `api/schema/js/aura-api/${file}`), 'utf8'))[1];
const GAME_STATE = bodyEnum('server-message-body.ts', 'GameState');
const SPEND = bodyEnum('client-message-body.ts', 'SpendSkillPoint');
const spendBytes = (id) => {
  const b = new fb.Builder(64);
  b.startObject(2); b.addFieldInt16(0, id, 0); b.addFieldInt8(1, 0, 0);
  const body = b.endObject();
  b.startObject(2); b.addFieldInt8(0, SPEND, 0); b.addFieldOffset(1, body, 0);
  b.finish(b.endObject());
  return [...b.asUint8Array()];
};

// --- venues --------------------------------------------------------------------------
const world = JSON.parse(readFileSync(join(repo, 'api/zones/world.json'), 'utf8'));
const fires = {};
const spawns = [];
const walk = (v) => {
  if (Array.isArray(v)) return v.forEach(walk);
  if (v && typeof v === 'object') {
    (v.bindPoints || []).forEach((p) => { fires[p.id] = p; });
    if (v.mob && typeof v.x === 'number') spawns.push(v);
    Object.values(v).forEach(walk);
  }
};
walk(world);
const flora = spawns.find((s) => s.mob === 'Flora');
const home = fires['spawnpoint-1'];
const second = fires['spawnpoint-31'];
// Flora's far side from her fire, inside her talk range and out of the fire's.
const away = { x: flora.x - home.x, y: flora.y - home.y };
const len = Math.hypot(away.x, away.y);
const floraSpot = { x: flora.x + (away.x / len) * 1.5, y: flora.y + (away.y / len) * 1.5 };

const results = [];
const check = (ok, name, note) => {
  results.push(ok);
  console.log(`${ok === null ? 'INCONCLUSIVE' : ok ? 'PASS' : 'FAIL'}  ${name}${note ? '  - ' + note : ''}`);
};
const consoleErrors = [];
const browser = await chromium.launch({ args: ['--no-sandbox', '--disable-gpu'], env });
const context = await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } });
const page = await context.newPage();
const wire = { points: null, home: '' };
page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
page.on('pageerror', (e) => consoleErrors.push(`pageerror: ${e.message}`));
page.on('websocket', (ws) => {
  if (!ws.url().includes('/game')) return;
  ws.on('framereceived', ({ payload }) => {
    if (typeof payload === 'string') return;
    const bb = new fb.ByteBuffer(new Uint8Array(payload));
    const root = bb.readInt32(bb.position()) + bb.position();
    const t = bb.__offset(root, 4);
    if (!t || bb.readUint8(root + t) !== GAME_STATE) return;
    const gs = bb.__indirect(root + bb.__offset(root, 6));
    const p = bb.__offset(gs, O.points);
    wire.points = p ? bb.readUint16(gs + p) : 0;
    const h = bb.__offset(gs, O.home);
    if (h) wire.home = bb.__string(gs + h); // published on change only
  });
});
await page.addInitScript(() => {
  const Orig = window.WebSocket;
  window.WebSocket = class extends Orig {
    constructor(...a) { super(...a); if (String(a[0]).includes('/game')) window.__gameWs = this; }
  };
});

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
const pos = () => page.evaluate(() => ({ x: window.game.character.getX() / 120, y: window.game.character.getY() / 120 }));
const dist = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);
const warpTo = async (p) => { await cmd(`WARP ${Math.round(p.x * 120)} ${Math.round(p.y * 120)}`, 1500); };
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
const restCircle = () => page.evaluate((id) => !!document.querySelector(`#buffTray .buffCircle[data-skill-id="${id}"]`), DAMAGE_TRAIT);
const texts = (p) => (p?.rows || []).map((r) => r.text);

try {
  await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
  await joinAsNewCharacter(page, 'rt4a');
  await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
  await page.evaluate(() => { const p = document.getElementById('developPanel'); if (p) p.style.display = 'none'; });
  await page.waitForTimeout(1200);
  await cmd('PING');
  await cmd('GOD on');

  // --- R23: the bind quest ------------------------------------------------------------
  await warpTo(floraSpot);
  let p = await open(/Flora/);
  check(!!p && texts(p).some((t) => t.includes('Can I sit by your fire?')), 'Flora offers the fire row', JSON.stringify(texts(p)));
  await clickRow('Can I sit by your fire?');
  p = await panel();
  check(!!p && /frozen/.test(p.lines), 'her offer node speaks', p?.lines);
  check(await clickRow("I'll do it"), 'the quest is accepted');
  await closePanel();

  // Every fire shares the Campfire definition, and markers are per definition.
  // While `warm` runs, does a far fire wear a `?` overhead? (Map markers come
  // from zone spawns, which hold no campfire.) Report, for the PO.
  await page.evaluate(() => {
    let r = window.game.character.plate.parent;
    while (r.parent) r = r.parent;
    window.__auraRoot = r;
  });
  await cmd('WARP spawnpoint-31', 6000);
  const glyphs = await page.evaluate(() => {
    const out = [];
    const shown = (n) => { for (let c = n; c; c = c.parent) if (c.visible === false) return false; return true; };
    const walk = (n, d) => {
      if (!n || d > 40) return;
      if ((n.text === '?' || n.text === '!') && shown(n)) {
        const g = n.getGlobalPosition();
        out.push(`${n.text}@(${Math.round(g.x)},${Math.round(g.y)})`);
      }
      (n.children || []).forEach((c) => walk(c, d + 1));
    };
    walk(window.__auraRoot, 0);
    return out;
  });
  await page.screenshot({ path: `/tmp/rt4a-${label}-fire31-markers.png` });
  console.log(`REPORT  overhead quest glyphs beside spawnpoint-31 while "warm" runs: ${JSON.stringify(glyphs)}`);

  await cmd('WARP spawnpoint-1', 2500);
  p = await open(/Campfire|Fire/i);
  const questRow = p?.rows.find((r) => r.text.includes('Warm up and make this my home'));
  check(!!questRow, 'the fire shows the quest row', JSON.stringify(p?.rows));
  check(!!questRow && questRow.glyph !== '', 'the quest row wears its quest glyph', questRow?.glyph);
  check(!!p && !texts(p).includes('Bind & Restock'), 'Bind & Restock steps aside while the stage runs');
  const homeBefore = wire.home;
  await clickRow('Warm up and make this my home');
  check(await until(() => wire.home === 'spawnpoint-1'), 'taking it binds the fire (wire home campfire)', `before "${homeBefore}" after "${wire.home}"`);
  await closePanel();
  p = await open(/Campfire|Fire/i);
  check(!!p && texts(p).includes('Bind & Restock') && !texts(p).some((t) => t.includes('Warm up')),
    'afterwards the plain row is back and the quest row gone', JSON.stringify(texts(p)));
  await closePanel();

  await warpTo(floraSpot);
  p = await open(/Flora/);
  check(await clickRow('About the fire.'), 'Flora has the progress row');
  p = await panel();
  check(await clickRow("I'm warm again."), 'and the turn-in', JSON.stringify(texts(p)));
  p = await panel();
  check(!p || /nearest fire/.test(p.lines + JSON.stringify(p)), 'her answer explains the nearest-fire respawn', p?.lines);
  await closePanel();
  p = await open(/Flora/);
  check(!!p && !texts(p).some((t) => t.includes('About the fire') || t.includes('Can I sit')), 'the quest is closed: neither row remains', JSON.stringify(texts(p)));
  await closePanel();

  // --- R22: respawn at the nearest discovered fire -----------------------------------
  // ⚑ window.game.character is set ONCE (BrowserConsole's PlayerCreatedEvent
  // subscriber unsubscribes), so after a respawn it is the dead character, frozen
  // at the death spot. The own nameplate is found in the scene graph instead,
  // from a root cached while alive.
  const ownName = await page.evaluate(() => {
    let r = window.game.character.plate.parent;
    while (r.parent) r = r.parent;
    window.__auraRoot = r;
    return window.game.character.name ?? null;
  });
  const platePos = () => page.evaluate((name) => {
    const hits = [];
    const walk = (n, depth) => {
      if (!n || depth > 40) return;
      if (typeof n.text === 'string' && name && n.text.includes(name) && n.parent?.visible !== false) {
        const g = n.parent.parent.toLocal(n.getGlobalPosition());
        hits.push({ x: n.parent.position.x / 120, y: n.parent.position.y / 120, gx: g.x / 120, gy: g.y / 120 });
      }
      (n.children || []).forEach((c) => walk(c, depth + 1));
    };
    walk(window.__auraRoot, 0);
    return hits;
  }, ownName);
  await cmd('WARP spawnpoint-31', 2500);
  const deathSpot = { x: second.x + 6, y: second.y };
  await warpTo(deathSpot);
  await page.waitForTimeout(2000);
  await cmd('DAMAGE 100', 500);
  await page.waitForSelector('#endScreen.showing', { timeout: 20_000 });
  await page.waitForTimeout(2500);
  await page.evaluate(() => document.querySelector('#endForm').dispatchEvent(new Event('submit', { cancelable: true })));
  await page.waitForFunction(() => !!window.game?.character, null, { timeout: 30_000 });
  await page.waitForTimeout(3000);
  const plates = await platePos();
  console.log(`  own name ${ownName}, plates ${JSON.stringify(plates)}`);
  const woke = plates.length ? { x: plates[plates.length - 1].x, y: plates[plates.length - 1].y } : await pos();
  check(dist(woke, second) < 2.5, 'the death wakes at the nearest discovered fire (spawnpoint-31)',
    `at (${woke.x.toFixed(1)}, ${woke.y.toFixed(1)}), ${dist(woke, second).toFixed(1)} from 31, ${dist(woke, home).toFixed(1)} from the bound fire`);
  check(wire.home === 'spawnpoint-1', 'the bind is unchanged', wire.home);

  // --- R25: own rest buff at a permanent fire ----------------------------------------
  // The respawn put the player AT spawnpoint-31. No trait yet, so no circle;
  // buy one there and the next rest beat must land it (2 s rest).
  await cmd('GOD on');
  const bare = await restCircle();
  check(!bare, 'no rest circle before owning a trait');
  await until(() => (wire.points ?? 0) >= 1);
  await page.evaluate((b) => window.__gameWs.send(new Uint8Array(b)), spendBytes(DAMAGE_TRAIT));
  const t0 = Date.now();
  const got = await until(restCircle, 15_000);
  check(got, 'resting at a permanent fire gives your own damage buff',
    `points ${wire.points}, circle after ${((Date.now() - t0) / 1000).toFixed(1)} s (spend + 2 s rest clock + headless frames)`);

  // A trait raised while resting at the fire: the next beat lands the raised
  // level and the tray shows it (the strongest stream), never the first one.
  await until(() => (wire.points ?? 0) >= 1, 4_000);
  const pointsLeft = wire.points;
  if (pointsLeft >= 1) {
    await page.evaluate((b) => window.__gameWs.send(new Uint8Array(b)), spendBytes(DAMAGE_TRAIT));
    await page.waitForTimeout(4_000);
    const el = await page.$(`#buffTray .buffCircle[data-skill-id="${DAMAGE_TRAIT}"]`);
    const bb = el ? await el.boundingBox() : null;
    let tip = '';
    if (bb) {
      await page.mouse.move(bb.x + bb.width / 2, bb.y + bb.height / 2);
      await page.waitForTimeout(700);
      tip = await page.evaluate(() => {
        const t = document.getElementById('skillTooltip');
        return t && !t.classList.contains('hidden') ? t.textContent.replace(/\s+/g, ' ').trim() : '';
      });
      await page.mouse.move(640, 300);
    }
    check(/Lv 2\/15/.test(tip), 'raised to 2 at the fire, the tray tooltip reads the raised level', `points ${pointsLeft} -> ${wire.points}; ${tip.slice(0, 120)}`);
  } else {
    check(null, 'raised to 2 at the fire, the tray tooltip reads the raised level', 'no second camp point');
  }

  // --- R22 through the real boot: a fire-less interior --------------------------------
  // wolfDen has no fire; by its exit the nearest is spawnpoint-52. A straight
  // line from the den (a far origin) would pick spawnpoint-13 (the underworld),
  // so both are discovered: the wake says which rule ran. Read off the server
  // log's respawn line (the client's window.game.character is stale after death).
  await cmd('WARP spawnpoint-52', 2500);
  await cmd('WARP spawnpoint-13', 2500);
  await cmd(`WARP ${5986 * 120} ${5000 * 120}`, 3000);
  await cmd('DAMAGE 100', 500);
  await page.waitForSelector('#endScreen.showing', { timeout: 20_000 });
  await page.waitForTimeout(2500);
  await page.evaluate(() => document.querySelector('#endForm').dispatchEvent(new Event('submit', { cancelable: true })));
  await page.waitForTimeout(5000);
  const logPath = process.env.AURA_LOG || '/tmp/aura-dev/server.log';
  const wake = readFileSync(logPath, 'utf8').split('\n').filter((l) => l.includes(`'${ownName}' respawned at`)).pop() || '';
  const fire = /respawned at \\"([^\\]+)\\"/.exec(wake)?.[1] ?? '';
  check(fire === 'spawnpoint-52', 'a death in fire-less wolfDen wakes at the fire past its exit (spawnpoint-52, not the straight-line spawnpoint-13)', fire || wake.slice(0, 160));
} catch (e) {
  check(false, 'the run completed', e.message);
} finally {
  const real = consoleErrors.filter((e) => !/favicon|webglcontextlost/i.test(e));
  check(real.length === 0, 'no console errors', real.slice(0, 3).join(' | '));
  await page.screenshot({ path: `/tmp/rt4a-${label}.png` }).catch(() => {});
  await browser.close();
  const failed = results.filter((r) => r === false).length;
  console.log(`\n[rt4a-checks ${label}] ${results.filter((r) => r).length}/${results.length} passed, ${failed} failed`);
  process.exit(failed ? 1 : 0);
}
