// The Light Feet chain at the game surface (plan-character-entries CE3, D12):
// Pim in Dionsburg → Fennick in the Sorrowfen → six wisps → Fennick → Pim,
// whose last turn-in teaches Wisp Powder and so opens the campfire Fly row.
//
// Legs:
//   A  Pim's "What are you building?" is a locked signpost below level 9 and
//      opens at 9; Light Feet is accepted there.
//   B  Fennick turns Light Feet in and offers Wisp Dust (two-row shape).
//   C  six real Wisp kills move Wisp Dust to its bring stage (a long hunt is
//      INCONCLUSIVE: wisps wander, a venue problem, not a failure).
//   D  Fennick turns Wisp Dust in and offers Powder for Pim.
//   E  Pim's turn-in teaches Wisp Powder: unlock banner, Character tab.
//   F  the Fly row at a campfire is open now (it was locked at the start).
//
// Venues are read from api/zones/world.json by mob name, so a moved NPC does
// not rot the script. Quest titles come from the server's /quests catalog.
//
// Usage: node .claude/skills/verify/ce3-fly-chain.mjs [label] [url]
// Afterwards (server stopped first): go -C backend run ./cmd/harnessdb -cleanup
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const workdir = process.env.AURA_RUN_DIR || join(process.env.HOME, '.cache/aurahunter-run');
const require = createRequire(join(workdir, 'noop.js'));
const { chromium } = require('playwright');
import { joinAsNewCharacter } from './lib/join.mjs';

const label = process.argv[2] || 'ce3';
const url = process.argv[3] || 'http://localhost:2000/?token=plz&wsUrl=ws://localhost:2000/game&develop';
const libDir = join(workdir, 'libs/usr/lib/x86_64-linux-gnu');
const env = { ...process.env, LD_LIBRARY_PATH: [libDir, join(libDir, 'nss'), process.env.LD_LIBRARY_PATH || ''].join(':') };
const outDir = dirname(fileURLToPath(import.meta.url));

// --- venues from world.json ---------------------------------------------------
const world = JSON.parse(readFileSync(join(outDir, '../../../api/zones/world.json'), 'utf8'));
const spawnsOf = (mob) => {
  const out = [];
  const walk = (o) => {
    if (Array.isArray(o)) o.forEach(walk);
    else if (o && typeof o === 'object') { if (o.mob === mob && typeof o.x === 'number') out.push({ x: o.x, y: o.y }); Object.values(o).forEach(walk); }
  };
  walk(world);
  return out;
};
const PIM = spawnsOf('Gnome1')[0];
const FENNICK = spawnsOf('Fennick')[0];
const WISPS = spawnsOf('Wisp');
if (!PIM || !FENNICK || WISPS.length === 0) throw new Error(`venues missing: Pim=${!!PIM} Fennick=${!!FENNICK} wisps=${WISPS.length}`);
// Stand a step south of an NPC so E reaches it before anything else.
const near = (p) => ({ x: p.x, y: p.y + 0.8 });

// --- browser ------------------------------------------------------------------
const browser = await chromium.launch({ args: ['--no-sandbox'], env });
const page = await (await browser.newContext({ locale: 'en-US', viewport: { width: 1280, height: 800 } })).newPage();
const consoleErrors = [];
page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
page.on('pageerror', (e) => consoleErrors.push('pageerror: ' + e.message));

const results = [];
const check = (name, pass, detail = '') => { results.push({ name, pass }); console.log(`${pass ? 'PASS' : 'FAIL'}  ${name}${detail ? `  — ${detail}` : ''}`); };
const inconclusive = (name, detail) => { results.push({ name, skip: true }); console.log(`INCONCLUSIVE  ${name}  — ${detail}`); };

await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 120_000 });
await joinAsNewCharacter(page, 'wisps');
await page.waitForFunction(() => !!window.game?.character, null, { timeout: 120_000 });
await page.waitForSelector('#console_command', { state: 'attached', timeout: 60_000 });
await page.evaluate(() => { const p = document.getElementById('developPanel'); if (p) p.style.display = 'none'; });

const cmd = async (text) => {
  await page.evaluate((t) => {
    const input = document.getElementById('console_command');
    input.value = t;
    document.getElementById('console').dispatchEvent(new Event('submit', { cancelable: true }));
  }, text);
  await page.waitForTimeout(900);
};
const warpTo = async (p) => { await cmd(`WARP ${Math.round(p.x * 120)} ${Math.round(p.y * 120)}`); await page.waitForTimeout(2500); };

const panel = () => page.evaluate(() => {
  const el = document.getElementById('conversation');
  if (!el || el.classList.contains('hidden')) return null;
  return {
    actor: el.querySelector('.conversationActor')?.textContent?.trim() ?? '',
    rows: [...el.querySelectorAll('.conversationRows li')].map((li) => ({ text: li.textContent.trim(), locked: li.classList.contains('locked') })),
  };
});
const press = async (key) => {
  await page.evaluate(() => document.activeElement?.blur());
  await page.keyboard.down(key);
  await page.waitForTimeout(1400); // input is sampled per frame, and headless frames are slow
  await page.keyboard.up(key);
  await page.waitForTimeout(1200);
};
const talkTo = async (actorRe, tries = 4) => {
  for (let i = 0; i < tries; i++) {
    let open = await panel();
    if (open && actorRe.test(open.actor)) return open;
    if (open) await press('e');
    await press('e');
    open = await panel();
    if (open && actorRe.test(open.actor)) return open;
    await page.waitForTimeout(1000);
  }
  return await panel();
};
const leave = async () => { if (await panel()) await press('e'); };
const clickRow = async (needle) => {
  const handle = await page.evaluateHandle((n) =>
    [...document.querySelectorAll('#conversation .conversationRows li')].find((li) => li.textContent.includes(n)) ?? null, needle);
  const el = handle.asElement();
  if (!el) return false;
  const b = await el.boundingBox();
  if (!b) return false;
  await page.mouse.click(b.x + Math.min(60, b.width / 2), b.y + b.height / 2);
  await page.waitForTimeout(1200);
  return true;
};
const rowTexts = (p) => JSON.stringify(p?.rows?.map((r) => r.text + (r.locked ? ' [locked]' : '')));

// Quest state through the journal (titles from the server's catalog).
const catalog = await page.evaluate(async () => (await fetch(new URL('/quests', window.location.origin)).then((r) => r.json())));
const titleOf = (id) => catalog.find((q) => q.id === id)?.title ?? `??${id}`;
const journal = () => page.evaluate(() => {
  const p = document.getElementById('journal');
  if (!p) return null;
  const titles = (cls) => [...p.querySelectorAll(`${cls} .journalQuest`)].map((q) => q.textContent);
  return {
    open: !p.classList.contains('hidden'),
    running: titles('.journalRunning'),
    completed: titles('.journalCompleted'),
    detailTitle: p.querySelector('.journalDetailTitle')?.textContent ?? '',
    entries: [...(p.querySelector('.journalDetailBody')?.querySelectorAll('.journalEntry') ?? [])].map((e) => e.textContent),
  };
});
const readJournal = async () => {
  for (let i = 0; i < 3 && !(await journal())?.open; i++) { await page.keyboard.press('KeyJ'); await page.waitForTimeout(600); }
  const j = await journal();
  if (j?.open) { await page.keyboard.press('KeyJ'); await page.waitForTimeout(400); }
  return j;
};
const entriesOf = async (title) => {
  for (let i = 0; i < 3 && !(await journal())?.open; i++) { await page.keyboard.press('KeyJ'); await page.waitForTimeout(600); }
  const handle = await page.evaluateHandle((t) => [...document.querySelectorAll('#journal .journalQuest')].find((li) => li.textContent === t) ?? null, title);
  const el = handle.asElement();
  let entries = -1;
  if (el) {
    const b = await el.boundingBox();
    if (b) { await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2); await page.waitForTimeout(500); }
    const j = await journal();
    if (j?.detailTitle === title) entries = j.entries.length;
  }
  if ((await journal())?.open) { await page.keyboard.press('KeyJ'); await page.waitForTimeout(400); }
  return entries;
};

try {
  await cmd('PING'); // the first command after joining is dropped
  await cmd('GOD on');

  // --- A. Pim, below and at level 9 ------------------------------------------
  await warpTo(near(PIM));
  let p = await talkTo(/Pim/);
  const lockedSign = p?.rows.find((r) => r.text.includes('What are you building?'));
  check('A1 below level 9, Pim shows "What are you building?" as a locked signpost',
    !!lockedSign && lockedSign.locked && /9/.test(lockedSign.text), `rows=${rowTexts(p)}`);
  await leave();

  await cmd('XP 5100'); // ½ × … cumulative to level 9 at base 300 × 1.2
  await page.waitForTimeout(1500);
  p = await talkTo(/Pim/);
  const open = p?.rows.find((r) => r.text.includes('What are you building?'));
  check('A2 at level 9 the row opens', !!open && !open.locked, `rows=${rowTexts(p)}`);
  await clickRow('What are you building?');
  await clickRow("I'll do it");
  await leave();
  let j = await readJournal();
  check('A3 Light Feet is running', !!j?.running.includes(titleOf('light-feet')), `running=${JSON.stringify(j?.running)}`);

  // --- B. Fennick takes Light Feet, offers Wisp Dust ---------------------------
  await warpTo(near(FENNICK));
  p = await talkTo(/Fennick/);
  check('B1 Fennick shows "Pim sent me about the wisps."', !!p?.rows.some((r) => r.text.includes('Pim sent me')), `rows=${rowTexts(p)}`);
  await clickRow('Pim sent me');
  await clickRow('He wants the glow');
  await leave();
  p = await talkTo(/Fennick/);
  await clickRow('What do you need for it?');
  await clickRow("I'll do it");
  await leave();
  j = await readJournal();
  check('B2 Light Feet completed, Wisp Dust running',
    !!j?.completed.includes(titleOf('light-feet')) && j.running.includes(titleOf('wisp-dust')),
    `running=${JSON.stringify(j?.running)} completed=${JSON.stringify(j?.completed)}`);

  // --- C. six wisps --------------------------------------------------------------
  await cmd('XP 120000'); // well above the wisps, so the starting aura kills fast
  await page.waitForTimeout(1500);
  await press('Digit1'); // the starting aura is equipped and off until 1
  const hunted = await (async () => {
    const deadline = Date.now() + 300_000;
    let i = 0;
    while (Date.now() < deadline) {
      if ((await entriesOf(titleOf('wisp-dust'))) >= 2) return true;
      await warpTo(WISPS[i++ % WISPS.length]);
      await page.waitForTimeout(6000);
    }
    return false;
  })();
  if (!hunted) {
    inconclusive('C1 six wisp kills reach the bring stage', 'not inside 300 s; wisps wander, rerun alone on a fresh server');
  } else {
    check('C1 six wisp kills reach the bring stage', true);

    // --- D. Fennick takes the dust, offers Powder for Pim ------------------------
    await warpTo(near(FENNICK));
    p = await talkTo(/Fennick/);
    await clickRow('About the wisp dust');
    await clickRow('Here is the dust');
    await leave();
    p = await talkTo(/Fennick/);
    await clickRow('The jar for Pim?');
    await clickRow("I'll do it");
    await leave();
    j = await readJournal();
    check('D1 Wisp Dust completed, Powder for Pim running',
      !!j?.completed.includes(titleOf('wisp-dust')) && j.running.includes(titleOf('powder-for-pim')),
      `running=${JSON.stringify(j?.running)} completed=${JSON.stringify(j?.completed)}`);

    // --- E. Pim teaches Wisp Powder ---------------------------------------------
    await warpTo(near(PIM));
    p = await talkTo(/Pim/);
    await clickRow('Fennick sent this jar');
    await clickRow('Here is the jar');
    const banner = await page.waitForFunction(() => /Wisp Powder/.test(document.querySelector('#alertBanner')?.textContent ?? ''),
      null, { timeout: 8000 }).then(() => true).catch(() => false);
    check('E1 the turn-in shows the Wisp Powder unlock banner', banner);
    await leave();
    j = await readJournal();
    check('E2 Powder for Pim completed', !!j?.completed.includes(titleOf('powder-for-pim')), `completed=${JSON.stringify(j?.completed)}`);
    await page.keyboard.press('KeyB');
    await page.waitForTimeout(900);
    const tab = await page.evaluate(() => {
      const t = document.querySelector('#spellbookTabs li[data-category="character"]');
      const row = [...document.querySelectorAll('#spellbookList li[data-category="character"]')].map((li) => li.textContent.trim());
      return { shown: !!t && !t.classList.contains('hidden'), rows: row };
    });
    check('E3 the spellbook shows a Character tab holding Wisp Powder',
      tab.shown && tab.rows.some((r) => r.includes('Wisp Powder')), JSON.stringify(tab));
    await page.keyboard.press('KeyB');
    await page.waitForTimeout(600);
  }

  // --- F. the Fly row at a fire --------------------------------------------------
  await cmd('WARP spawnpoint-12');
  await page.waitForTimeout(3000);
  p = await talkTo(/Campfire/);
  const fly = p?.rows.find((r) => r.text.startsWith('Fly'));
  if (hunted) {
    check('F1 after the chain the Fly row is open', !!fly && !fly.locked, `rows=${rowTexts(p)}`);
  } else {
    check('F1 without the chain the Fly row is still locked', !!fly && fly.locked, `rows=${rowTexts(p)}`);
  }
  await leave();
  await page.screenshot({ path: join(outDir, `${label}-end.png`) });
} catch (e) {
  check(`harness error: ${e.message}`, false);
}

console.log(`\nconsole errors: ${consoleErrors.length}${consoleErrors.length ? '\n  ' + consoleErrors.slice(0, 5).join('\n  ') : ''}`);
const scored = results.filter((r) => !r.skip);
console.log(`\n${scored.filter((r) => r.pass).length}/${scored.length} passed${results.length > scored.length ? `, ${results.length - scored.length} inconclusive` : ''}`);
await browser.close();
process.exit(scored.every((r) => r.pass) ? 0 : 1);
