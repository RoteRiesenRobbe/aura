// The progression census (docs/plan-vertical-slice.md D2, R50): what a region
// offers to fight, what each quest pays, and where a player who does every
// quest in the slice ends up.
//
//   node tools/progression/census.mjs [--conf backend/conf.default.json] [area-or-zone ...]
//
// The arguments name the slice: world.json area ids and sub-zone file names.
// Without them it uses SLICE below. Everything else is read from api/:
//   - fighting spawns: placed mobs that pay XP and are not harvestables
//     (factors.xpFactor 0 and factors.gateKeys are left out);
//   - a quest's XP: every grant_xp on a conversation option that also advances
//     that quest, summed over all givers (the same sum TestContent_QuestXPBudget pins);
//   - a quest is IN the slice when a mob placed in the slice offers it;
//   - the stone level: the city stone's minLevel gate.
//
// ⚑ The "required kills" line is an ESTIMATE: each quest's kill objectives are
// priced as at-level kills at the quest's level (award base × growth^(L−1) ×
// tier). A player above the quest level is paid less, so it reads high. The
// timed run measures, this only compares before and after.
import fs from "node:fs";
import path from "node:path";

const ROOT = path.resolve(path.dirname(new URL(import.meta.url).pathname), "../..");
const API = path.join(ROOT, "api");

// The slice as ruled (plan-vertical-slice.md R8, R20): five world areas and
// the sub-zones entered from them. The level-14 tunnels (tunnel, underworld)
// are Q14's and stay out until it is ruled.
const SLICE = [
  "farmlands", "deep-woods", "city-hub", "sorrowfen", "wreckers-bluff",
  "barn", "koboldCave", "wolfDen", "spiderDen",
];

const args = process.argv.slice(2);
let confPath = path.join(ROOT, "backend/conf.default.json");
const ci = args.indexOf("--conf");
if (ci >= 0) { confPath = path.resolve(args[ci + 1]); args.splice(ci, 2); }
const slice = new Set(args.length ? args : SLICE);

const readJSON = (p) => JSON.parse(fs.readFileSync(p, "utf8"));

// --- mobs ------------------------------------------------------------------
const mobs = new Map();
for (const f of fs.readdirSync(path.join(API, "mobs"))) {
  if (!f.endsWith(".json")) continue;
  const d = readJSON(path.join(API, "mobs", f));
  if (d.name) mobs.set(d.name, d);
}
const fights = (name) => {
  const f = mobs.get(name)?.factors ?? {};
  return (f.xpFactor ?? 1) !== 0 && !f.gateKeys;
};

// --- spawns per region -----------------------------------------------------
const spawnsBy = new Map(); // region -> spawns
const world = readJSON(path.join(API, "zones/world.json"));
for (const a of world.areas) spawnsBy.set(a.id, a.spawns ?? []);
for (const f of fs.readdirSync(path.join(API, "zones"))) {
  if (!f.endsWith(".json") || f === "world.json") continue;
  const z = readJSON(path.join(API, "zones", f));
  const id = f.replace(/\.json$/, "");
  spawnsBy.set(id, [...(z.spawns ?? []), ...(z.areas ?? []).flatMap((a) => a.spawns ?? [])]);
}
for (const id of slice) if (!spawnsBy.has(id)) throw new Error(`unknown area or zone: ${id}`);

const placedIn = new Map(); // mob name -> set of regions
for (const [region, spawns] of spawnsBy) {
  for (const s of spawns) {
    if (!placedIn.has(s.mob)) placedIn.set(s.mob, new Set());
    placedIn.get(s.mob).add(region);
  }
}

// --- quest XP and offers, from the conversations ------------------------------
const questXP = new Map();
const offeredBy = new Map(); // quest -> set of mob names
function walk(node, mobName) {
  if (Array.isArray(node)) return node.forEach((n) => walk(n, mobName));
  if (!node || typeof node !== "object") return;
  if (Array.isArray(node.grants)) {
    const quest = node.grants.find((g) => g.kind === "advance_quest")?.quest;
    const xp = node.grants.filter((g) => g.kind === "grant_xp").reduce((s, g) => s + g.xp, 0);
    if (quest && xp) questXP.set(quest, (questXP.get(quest) ?? 0) + xp);
    for (const g of node.grants) {
      if (g.kind !== "offer_quest") continue;
      if (!offeredBy.has(g.quest)) offeredBy.set(g.quest, new Set());
      offeredBy.get(g.quest).add(mobName);
    }
  }
  for (const v of Object.values(node)) walk(v, mobName);
}
for (const [name, d] of mobs) walk(d.interaction, name);

// --- conf ------------------------------------------------------------------
const player = readJSON(confPath).game.player;
const k = player.killXP;
const levelStep = (n) => player.levelUpXPBase * player.levelUpXPGrowthFactor ** (n - 1); // n → n+1
const xpToReach = (n) => { let s = 0; for (let i = 1; i < n; i++) s += levelStep(i); return s; };
const levelAt = (xp) => { let n = 1; while (xpToReach(n + 1) <= xp) n++; return n + (xp - xpToReach(n)) / levelStep(n); };
const tierFactor = (t) => ({ elite: k.tierElite, boss: k.tierBoss }[t] ?? 1);
const stone = mobs.get("AscensionStone");
const stoneLevel = JSON.stringify(stone).match(/"kind":"minLevel","value":(\d+)/)?.[1];

// --- report ----------------------------------------------------------------
const out = [];
out.push(`# Progression census (${[...slice].join(", ")})`, "");
out.push("## Fighting spawns per region", "", "| Region | Spawns | Levels (count) |", "|---|---|---|");
for (const region of slice) {
  const lv = new Map();
  for (const s of spawnsBy.get(region)) if (fights(s.mob)) lv.set(s.level ?? 0, (lv.get(s.level ?? 0) ?? 0) + 1);
  const total = [...lv.values()].reduce((a, b) => a + b, 0);
  const levels = [...lv].sort((a, b) => a[0] - b[0]).map(([l, n]) => `${l || "?"} (${n})`).join(" · ");
  out.push(`| ${region} | ${total} | ${levels || "-"} |`);
}

const quests = fs.readdirSync(path.join(API, "quests")).filter((f) => f.endsWith(".json"))
  .map((f) => readJSON(path.join(API, "quests", f)));
const inSlice = (q) => [...(offeredBy.get(q.id) ?? [])].some((m) => [...(placedIn.get(m) ?? [])].some((r) => slice.has(r)));

let questTotal = 0, killTotal = 0;
out.push("", "## Quests offered in the slice", "", "| Quest | Level | XP paid | Required kills (est. XP) |", "|---|---|---|---|");
const rows = quests.filter(inSlice).sort((a, b) => a.level - b.level || a.id.localeCompare(b.id));
for (const q of rows) {
  let kills = 0;
  for (const st of q.stages) for (const o of st.objectives ?? []) {
    if (o.kind !== "kill") continue;
    const tier = mobs.get(o.species)?.tier;
    kills += (o.count ?? 1) * k.base * k.growth ** (q.level - 1) * tierFactor(tier);
  }
  const xp = questXP.get(q.id) ?? 0;
  questTotal += xp; killTotal += kills;
  out.push(`| ${q.id} | ${q.level} | ${xp} | ${kills ? Math.round(kills) : "-"} |`);
}
const outside = quests.filter((q) => !inSlice(q)).map((q) => q.id).sort();

const fmt = (n) => Math.round(n).toLocaleString("en");
out.push("", "## A completer", "");
out.push(`- Stone level: ${stoneLevel} (${fmt(xpToReach(+stoneLevel))} XP)`);
out.push(`- Every slice quest: ${fmt(questTotal)} XP → level ${levelAt(questTotal).toFixed(1)}`);
out.push(`- + their required kills (estimate, reads high): ${fmt(questTotal + killTotal)} XP → level ${levelAt(questTotal + killTotal).toFixed(1)}`);
out.push("", `Not offered in the slice: ${outside.join(", ")}`);
console.log(out.join("\n"));
