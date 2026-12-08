#!/usr/bin/env node
// plan-playtest-round-2.md R9 (F29/F59): text burned into the ground. The PO's
// screenshot shows "+88 XP" drawn black and blurred where the Pit structure
// (black, no texture, a feathered blend mask) stands, and no pit at all: the
// pit's mask held the text instead of the pit's shape.
//
// Experiment (report-style): stand at the Pit, raise XP popups, then lose and
// restore the WebGL context while they are live (the 2026-11-22 "450" in the
// Wreckers Bluff pit followed a context loss). Screenshots before and after.
//
//   node f29-pit-mask.mjs [label] [url]   (MODE=ctx default, MODE=none = control)
//
// MODE=gc is the one that reproduces F29 (2026-12-08): it makes Pixi's texture
// GC unload pooled text textures within frames, re-bakes the terrain, and reads
// every blend mask back against a clean bake. Results at the time:
//   before the fix (GC on)          21 of 186 masks changed, 2 runs
//   GC off (control)                 0 of 186, 2 runs
//   the fix (PooledTextureGc.ts),   0 of 186 with GC=force, 4 runs (the GC
//     still unloads other textures: 9-27 per run, 0 stale targets)
// ⚑ MODE=gc needs a TEMPORARY hook the game does not ship: add to Game's
// constructor, right after `new Application()`, and never commit it:
//   (window as any).__f29 = {app: this.application, game: this};
// GC=on keeps the app's own GC setting, GC=force turns it on, GC=off disables it.
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { mkdirSync } from 'node:fs';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');

const label = process.argv[2] || 'f29';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const mode = process.env.MODE || 'ctx';
const out = process.env.OUT || '/tmp/f29';
mkdirSync(out, { recursive: true });
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

// The Pit at x -141..-131, y 151..161 (world.json structures); stand just north.
const PIT = { x: -136, y: 156 };
const STAND = { x: Number(process.env.SX ?? -136), y: Number(process.env.SY ?? 150.5) };

const browser = await chromium.launch({ args: ['--no-sandbox'], env });
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
const errors = [];
page.on('pageerror', (e) => errors.push(e.message));
page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text().slice(0, 200)); });

await page.addInitScript(() => {
  window.__gl = [];
  const orig = HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.getContext = function (type, ...rest) {
    const ctx = orig.call(this, type, ...rest);
    if (/webgl/.test(type) && ctx) window.__gl.push({ ctx, canvas: this });
    return ctx;
  };
});

async function cmd(c) {
  await page.evaluate((c) => {
    const input = document.getElementById('console_command');
    input.value = c;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, c);
  await page.waitForTimeout(250);
}

async function settle() {
  let last = null;
  for (let i = 0; i < 120; i++) {
    const p = await page.evaluate(() => ({ x: window.game.character.getX() / 120, y: window.game.character.getY() / 120 }));
    if (last && Math.abs(p.x - STAND.x) < 3 && Math.abs(p.y - STAND.y) < 3
      && Math.hypot(p.x - last.x, p.y - last.y) < 0.01) return p;
    last = p;
    await page.waitForTimeout(1000);
  }
  return last;
}

await page.goto(url);
await joinAsNewCharacter(page, label);
await page.waitForSelector('#console_command', { state: 'attached' });
await page.evaluate(() => { const d = document.getElementById('developPanel'); if (d) d.style.display = 'none'; });
await cmd('GOD on');
await cmd(`WARP ${STAND.x * 120} ${STAND.y * 120}`);
console.log('settled at', await settle());
await page.waitForTimeout(3000);
await page.screenshot({ path: `${out}/${label}-${mode}-0-before.png` });

// Popups up: several XP grants in a row, each a "+N XP" Text on the own player.
for (const n of [88, 77, 450]) await cmd(`XP ${n}`);
await page.waitForTimeout(150);

if (mode === 'ctx') {
  const res = await page.evaluate(async () => {
    const live = window.__gl.filter((g) => g.canvas.isConnected && !g.ctx.isContextLost());
    const lose = live.map((g) => g.ctx.getExtension('WEBGL_lose_context')).filter(Boolean);
    lose.forEach((ext) => ext.loseContext());
    await new Promise((r) => setTimeout(r, 400));
    lose.forEach((ext) => ext.restoreContext());
    return { live: live.length, lost: lose.length };
  });
  console.log('context cycle', res);
  // Popups again right after the restore, while the re-bake runs.
  for (const n of [88, 77]) await cmd(`XP ${n}`);
}
if (mode === 'gc') {
  // The texture-GC chain (R9 hypothesis), compressed from minutes to frames.
  // Needs the temporary window.__f29 hook in Game.ts. GC=off is the control.
  const res = await page.evaluate(async (gcOn) => {
    const { app, game } = window.__f29;
    const r = app.renderer;
    const frames = (n) => new Promise((done) => {
      let k = 0;
      const tick = () => (++k >= n ? done() : requestAnimationFrame(tick));
      requestAnimationFrame(tick);
    });
    if (gcOn) {
      // GC=on keeps whatever the app chose (the fix sets textureGCActive false);
      // GC=force switches the collector back on to show the mechanism.
      if (gcOn === 'force') r.textureGC.active = true;
      r.textureGC.maxIdle = 3;
      r.textureGC.checkCountMax = 2;
    } else {
      r.textureGC.active = false;
    }
    // Any Text in the scene gives us the class.
    const find = (c) => (c.constructor?.name === 'Text' || ('_style' in c && 'text' in c && c.renderPipeId === 'text'))
      ? c : (c.children || []).map(find).find(Boolean);
    const sample = find(app.stage);
    if (!sample) return { error: 'no Text in the scene' };
    const TextClass = sample.constructor;
    const layer = app.stage;
    let made = 0;
    // Instruments: which sources the GC unloaded, which a bake bound as target.
    const unloaded = new Set();
    let unloads = 0, staleTargets = 0, targets = 0;
    const findSrc = (c) => c.texture?.source ? c.texture.source : (c.children || []).map(findSrc).find(Boolean);
    const SourceProto = Object.getPrototypeOf(findSrc(app.stage));
    let proto = SourceProto;
    while (proto && !Object.prototype.hasOwnProperty.call(proto, 'unload')) proto = Object.getPrototypeOf(proto);
    const origUnload = proto.unload;
    proto.unload = function () { unloads++; unloaded.add(this.uid); return origUnload.call(this); };
    const rt = r.renderTarget;
    const origBind = rt.bind.bind(rt);
    let baking = false;
    rt.bind = (surface, ...rest) => {
      if (baking) {
        const src = surface?.source ?? surface;
        targets++;
        if (src && unloaded.has(src.uid)) staleTargets++;
      }
      return origBind(surface, ...rest);
    };
    const bake = () => { baking = true; try { game.paintTerrainSurfaces(); } finally { baking = false; } };
    // Readback: one fingerprint per mask in Game.regionMasks, in paint order.
    const fingerprints = () => game.regionMasks.map((tex) => {
      const { pixels } = r.extract.pixels(tex);
      let h = 0;
      for (let i = 0; i < pixels.length; i += 7) h = (h * 31 + pixels[i]) >>> 0;
      return h;
    });
    const gcActive = r.textureGC.active;
    r.textureGC.active = false;
    bake();
    await frames(3);
    const reference = fingerprints();
    r.textureGC.active = gcActive;
    for (let round = 0; round < 6; round++) {
      bake();                                // filter targets: framebuffers cached
      await frames(3);
      const texts = [];
      for (let i = 0; i < 60; i++) {
        const t = new TextClass({
          text: `+${round}${i} XP`,
          style: { fontFamily: 'Arial', fontWeight: 'bold', fontSize: 10 + (i % 30) * 6, fill: 0xb07cff,
            stroke: { color: 0, width: 4 } },
        });
        t.position.set(-99999, -99999);     // drawn but off-screen
        layer.addChild(t);
        texts.push(t);
        made++;
      }
      await frames(2);                       // textures created + uploaded
      texts.forEach((t) => { t.visible = false; });
      await frames(12);                      // idle long enough for the GC
      texts.forEach((t) => { t.visible = true; });
      await frames(2);                       // re-upload into fresh GL textures
      texts.forEach((t) => { layer.removeChild(t); t.destroy(); });
      bake();                                // a bake borrows the returned ones
      await frames(3);
    }
    const after = fingerprints();
    const changed = after.filter((h, i) => h !== reference[i]).length;
    return { made, gc: gcOn, unloads, unloadedSources: unloaded.size, targets, staleTargets,
      masks: after.length, sameCount: after.length === reference.length, masksChanged: changed };
  }, process.env.GC === 'off' ? false : (process.env.GC === 'force' ? 'force' : true));
  console.log('gc run', res);
}
if (mode === 'storm') {
  // Text churn: a new popup with a fresh label every 20 ms, so pooled text
  // textures are taken and returned all through the re-bakes below.
  await page.evaluate(() => {
    let i = 0;
    window.__storm = setInterval(() => {
      i++;
      window.game.character.showFloatingText(`+${(i * 37) % 900} XP`, 0xb07cff, 1 + (i % 3) * 0.4);
    }, 20);
  });
  for (let cycle = 0; cycle < 3; cycle++) {
    await page.waitForTimeout(1500);
    await page.evaluate(async () => {
      const live = window.__gl.filter((g) => g.canvas.isConnected && !g.ctx.isContextLost());
      const lose = live.map((g) => g.ctx.getExtension('WEBGL_lose_context')).filter(Boolean);
      lose.forEach((ext) => ext.loseContext());
      await new Promise((r) => setTimeout(r, 300));
      lose.forEach((ext) => ext.restoreContext());
    });
  }
  await page.waitForTimeout(3000);
  await page.evaluate(() => clearInterval(window.__storm));
}
await page.waitForTimeout(4000);
await page.screenshot({ path: `${out}/${label}-${mode}-1-after.png` });
await cmd('XP 5');
await page.waitForTimeout(8000);
await page.screenshot({ path: `${out}/${label}-${mode}-2-later.png` });

console.log('errors', errors.length, errors.slice(0, 5));
console.log('shots in', out, '(pit centre', PIT, ')');
await browser.close();
