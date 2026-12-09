#!/usr/bin/env node
// plan-playtest-round-2.md RT2, R11 (PT-1206 F22: "after a right click, some
// icons get a white background until a reload"). Report-style repro: right
// clicks every icon surface with REAL input, then a left click on the world,
// and prints for each what changed (the DOM selection, the focused element,
// the target's classes and computed background) plus before/after crops.
//
//   node rt2-rightclick.mjs [base]   (base default http://localhost:2000)
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { mkdirSync } from 'node:fs';
import { joinAsNewCharacter } from './lib/join.mjs';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium, firefox } = require('playwright');
const base = process.argv[2] || 'http://localhost:2000';
const out = process.env.OUT || '/tmp/rt2';
mkdirSync(out, { recursive: true });
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
// BROWSER=firefox runs Playwright's Firefox; its LD_LIBRARY_PATH must put the
// firefox dir first, set on the node process too (reference-firefox-harness).
const useFirefox = process.env.BROWSER === 'firefox';
const env = useFirefox
  ? { ...process.env }
  : { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };

const browser = useFirefox
  ? await firefox.launch({ env })
  : await chromium.launch({ args: ['--no-sandbox'], env });
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
await page.goto(`${base}/?token=plz&wsUrl=${base.replace('http', 'ws')}/game&develop`);
await joinAsNewCharacter(page, 'rt2click');
await page.waitForSelector('#console_command', { state: 'attached' });
await page.evaluate(() => { const d = document.getElementById('developPanel'); if (d) d.style.display = 'none'; });
const cmd = async (c) => {
  await page.evaluate((c) => {
    document.getElementById('console_command').value = c;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, c);
  await page.waitForTimeout(400);
};
await cmd('GOD on');
await cmd('WIZARD');
await page.waitForTimeout(3000);

// One sample = one evaluate: everything about the moment at once.
const sample = (sel) => page.evaluate((sel) => {
  const el = document.querySelector(sel);
  const s = window.getSelection();
  const a = document.activeElement;
  const cs = el ? getComputedStyle(el) : null;
  return {
    selection: s ? { text: s.toString().slice(0, 40), ranges: s.rangeCount, type: s.type, onTarget: !!(el && s.rangeCount && s.containsNode(el, true)) } : null,
    active: a ? `${a.tagName}#${a.id}.${[...a.classList].join('.')}` : null,
    classes: el ? [...el.classList].join(' ') : null,
    bg: cs ? `${cs.backgroundColor} ${cs.backgroundImage.slice(0, 40)}` : null,
    outline: cs ? `${cs.outlineStyle} ${cs.outlineColor}` : null,
  };
}, sel);

const shot = async (sel, name) => {
  const box = await page.locator(sel).first().boundingBox();
  if (!box) return;
  const pad = 6;
  await page.screenshot({ path: `${out}/${name}.png`, clip: { x: Math.max(0, box.x - pad), y: Math.max(0, box.y - pad), width: box.width + 2 * pad, height: box.height + 2 * pad } });
};

const targets = [
  '#auraSlotList li[data-slot="0"]',
  '#cooldownSlotList li[data-slot="0"]',
  '#utilityList li:first-child',
  '#passiveSlotList li:first-child',
  '#mapButton', '#spellbookButton', '#questTrackerJournal', '#appearanceButton', '#helpButton',
  '#zoomInButton',
];

const run = async (sel, tag) => {
  const box = await page.locator(sel).first().boundingBox().catch(() => null);
  if (!box) { console.log(`  - ${sel}: no box, skipped`); return; }
  const cx = box.x + box.width / 2, cy = box.y + box.height / 2;
  const before = await sample(sel);
  await shot(sel, `${tag}-0-before`);
  await page.mouse.click(cx, cy, { button: 'right' });
  await page.waitForTimeout(400);
  await page.mouse.move(640, 300);
  await page.waitForTimeout(300);
  const after = await sample(sel);
  await shot(sel, `${tag}-1-afterRight`);
  await page.mouse.click(640, 300);
  await page.waitForTimeout(400);
  const later = await sample(sel);
  await shot(sel, `${tag}-2-afterLeftOnWorld`);
  console.log(`--- ${sel}`);
  console.log(`  before      ${JSON.stringify(before)}`);
  console.log(`  afterRight  ${JSON.stringify(after)}`);
  console.log(`  afterLeft   ${JSON.stringify(later)}`);
  await page.evaluate(() => window.getSelection()?.removeAllRanges());
};

let i = 0;
for (const sel of targets) await run(sel, `t${i++}`);

// The spellbook's icons: open it, right-click the first visible row's icon.
await page.keyboard.press('b');
await page.waitForTimeout(800);
const rowIcon = await page.evaluate(() => {
  const rows = [...document.querySelectorAll('#spellbookList li')].filter((li) => li.offsetParent);
  const li = rows[0];
  if (!li) return null;
  const icon = li.querySelector('svg, img, .skillIcon, [class*="icon" i]');
  (icon || li).setAttribute('data-rt2', 'row');
  return (icon || li).tagName;
});
console.log(`spellbook row icon element: ${rowIcon}`);
if (rowIcon) await run('[data-rt2="row"]', 'sb');

await page.screenshot({ path: `${out}/full.png` });
await browser.close();
console.log(`shots in ${out}`);
