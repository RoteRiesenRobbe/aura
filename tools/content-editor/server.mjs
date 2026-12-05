#!/usr/bin/env node
/**
 * The content editor: a local, standalone tool for hand-authored NPC
 * dialogue trees (api/mobs/*.json's `interaction` block) and quest stage
 * graphs (api/quests/*.json). Run from the repo root:
 *
 *     node tools/content-editor/server.mjs
 *
 * then open http://localhost:4610. Reads api/mobs, api/quests and api/skills
 * straight off disk on every request (no build step, no dependencies, and no
 * running game server) and writes edits straight back (the Skills tab
 * writes through the aurad seam below, spell builder C3,
 * plan-content-editor.md §B5), the same posture as
 * tools/tiled/generate-palette.mjs: an adjacent authoring tool, never
 * shipped to players, deriving its pick-lists from api/ instead of
 * duplicating them.
 *
 * See docs/archive/plan-content-editor.md for the design (D1: custom, not an
 * adapted external tool; scope; what this deliberately does not cover).
 *
 * ⭐ THE TEXT LIVES IN api/lang/en/ (plan-localization.md D27): the content JSON
 * keeps structure and ids. Every mob, quest and skill is HYDRATED as it is read
 * (its English filled in, its renameable ids remembered) and planned back apart
 * on save (content-lang.mjs), so the forms and validate.mjs see one object
 * with its text in it, and a rename moves its keys in every locale (L23).
 *
 * ⚑ ONE endpoint breaks the no-aurad rule, deliberately: POST
 * /api/validate/candidate runs the BUILT `backend/aurad -validate` over a temp
 * copy of api/ so a candidate is judged by the real loader rather than by a JS
 * port of its rules (C2, §B4.9). It still needs no running server and no
 * database - only `make -C backend build` having been run at some point.
 *
 * Scope reminder: NPC dialogue trees, quest stage graphs, full mob/NPC stat
 * fields (tier/factors/body/skills/unlocks/faction/entityType), faction
 * definitions, recipes (api/recipes/*.json) and the milestone-unlock table
 * (api/milestones/milestone-unlocks.json — ONE shared file, not one per
 * entry). Zone spawn placement, new-EntityType/art wiring and Go
 * registry-count pins stay out of scope — this tool never touches them and
 * flags what it can (see validate.mjs) rather than pretending to.
 */
import { readFileSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { validateAll, buildIndex, validateInteraction, validateQuest, validateMob, validateFaction, validateRecipe, validateMilestones } from './validate.mjs';
import { prettyJson } from './format.mjs';
import { readInteractionVocabulary, readSkillVocabulary, readValidatorVocabulary } from './vocabulary.mjs';
import { listJsonFiles } from './files.mjs';
import { readSkillIcons } from './skill-icons.mjs';
import { langStatus, validateCandidate } from './aurad-validate.mjs';
import { saveSkill, saveSkillVisual } from './save-skill.mjs';
import { readSkillFxBodies, readSkillFxPalette, SKILL_FX_BODIES_DIR } from './skill-fx.mjs';
import { ensureName, hydrate, loadLang, mintIds, planSave, sharedPhrases, writeSave } from './content-lang.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(HERE, '..', '..');
const MOBS_DIR = path.join(ROOT, 'api', 'mobs');
const QUESTS_DIR = path.join(ROOT, 'api', 'quests');
const SKILLS_DIR = path.join(ROOT, 'api', 'skills');
const FACTIONS_DIR = path.join(ROOT, 'api', 'factions');
const RECIPES_DIR = path.join(ROOT, 'api', 'recipes');
const MILESTONES_FILE = path.join(ROOT, 'api', 'milestones', 'milestone-unlocks.json');
const ENTITY_TYPE_TS = path.join(ROOT, 'api', 'schema', 'js', 'aura-api', 'entity-type.ts');
const SKILL_VOCABULARY_FILE = path.join(ROOT, 'api', 'skill-vocabulary.json');
const SHARED_CONSTANTS_FILE = path.join(ROOT, 'api', 'shared-constants.json');
const PUBLIC_DIR = path.join(HERE, 'public');
const PORT = Number(process.env.PORT) || 4610;

// Every reader hands back the HYDRATED object (D27): its English from
// api/lang/en/, read fresh with the file.
function readHydrated(dir, domain, lang = loadLang(ROOT)) {
  return listJsonFiles(dir).map((abs) => ({
    file: path.relative(ROOT, abs).split(path.sep).join('/'),
    abs,
    raw: hydrate(domain, JSON.parse(readFileSync(abs, 'utf8')), lang),
  }));
}

function readMobs(lang) {
  return readHydrated(MOBS_DIR, 'mob', lang);
}

function readQuests(lang) {
  return readHydrated(QUESTS_DIR, 'quest', lang);
}

// BOTH folders: api/skills/*.json (player skills, the Skills tab's scope) and
// api/skills/mobs/*.json (mob-embedded, hidden from the tab but sharing its
// id and name space - §B10 L6). The client filters by path.
function readSkills(lang) {
  return readHydrated(SKILLS_DIR, 'skill', lang);
}
function readSkillDefs() {
  return readSkills().map((s) => s.raw);
}
// The shared tick cadence, for the seconds the Skills tab shows beside every
// tick field (D5). A constant, not a vocabulary list, so it rides /api/data on
// its own rather than through vocabulary.mjs's merge.
function readTicksPerSecond() {
  const shared = JSON.parse(readFileSync(SHARED_CONSTANTS_FILE, 'utf8'));
  if (typeof shared.ticksPerSecond !== 'number') throw new Error(`${SHARED_CONSTANTS_FILE} has no numeric "ticksPerSecond"`);
  return shared.ticksPerSecond;
}
function readSkillNames() {
  return readSkillDefs().map((d) => d.name).filter(Boolean);
}
// Recipe ingredient levels are checked against the skill's OWN maxLevel
// (recipe.go), so recipe validation needs this in addition to the bare name
// set readSkillNames() gives everyone else.
function readSkillMaxLevels() {
  const out = {};
  for (const d of readSkillDefs()) if (d.name) out[d.name] = d.maxLevel;
  return out;
}

function readFactions() {
  return listJsonFiles(FACTIONS_DIR).map((abs) => ({
    file: path.relative(ROOT, abs).split(path.sep).join('/'),
    abs,
    raw: JSON.parse(readFileSync(abs, 'utf8')),
  }));
}

function readRecipes() {
  return listJsonFiles(RECIPES_DIR).map((abs) => ({
    file: path.relative(ROOT, abs).split(path.sep).join('/'),
    abs,
    raw: JSON.parse(readFileSync(abs, 'utf8')),
  }));
}

// Unlike every other content kind, this is ONE file holding a JSON array
// rather than one-file-per-entry — saveMilestones() below rewrites the whole
// array rather than routing through saveOne()'s per-file KIND_DIRS machinery.
function readMilestonesEntry() {
  return {
    file: path.relative(ROOT, MILESTONES_FILE).split(path.sep).join('/'),
    abs: MILESTONES_FILE,
    raw: JSON.parse(readFileSync(MILESTONES_FILE, 'utf8')),
  };
}

// api/schema/js/aura-api/entity-type.ts is FlatBuffers-generated (`do not
// modify`) — read straight off it rather than hand-duplicating the enum, so
// this list can never drift from what ResolveEntityType actually accepts.
function readEntityTypes() {
  const src = readFileSync(ENTITY_TYPE_TS, 'utf8');
  return [...src.matchAll(/^\s{2}(\w+)\s*=\s*\d+,?$/gm)].map((m) => m[1]);
}

function writeJson(abs, obj) {
  writeFileSync(abs, prettyJson(obj) + '\n', 'utf8');
}

function sendJson(res, status, body) {
  const buf = Buffer.from(JSON.stringify(body), 'utf8');
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', 'Content-Length': buf.length });
  res.end(buf);
}

const STATIC_TYPES = { '.html': 'text/html', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css', '.png': 'image/png' };

function serveStatic(res, abs) {
  try {
    const buf = readFileSync(abs);
    const type = STATIC_TYPES[path.extname(abs)] || 'application/octet-stream';
    // A charset only means something on text: a PNG served as
    // "image/png; charset=utf-8" is a lie some consumers choke on.
    const contentType = type.startsWith('text/') ? `${type}; charset=utf-8` : type;
    res.writeHead(200, { 'Content-Type': contentType, 'Content-Length': buf.length });
    res.end(buf);
  } catch {
    res.writeHead(404); res.end('not found');
  }
}

function readBody(req) {
  return new Promise((resolve, reject) => {
    let data = '';
    req.on('data', (c) => { data += c; if (data.length > 10_000_000) req.destroy(); });
    req.on('end', () => { try { resolve(data ? JSON.parse(data) : {}); } catch (e) { reject(e); } });
    req.on('error', reject);
  });
}

const KIND_DIRS = { mob: MOBS_DIR, quest: QUESTS_DIR, faction: FACTIONS_DIR, recipe: RECIPES_DIR };
// Faction filenames use the same snake_case as their `name` field
// (wildlife_predator.json), unlike mobs/quests/recipes' kebab-case slugs. A
// recipe's filename has no fixed relationship to its `result` field at all
// (e.g. `barrier-home.json` results in "Barrier") — it's just a slug.
const KIND_PATTERNS = {
  mob: /^api\/mobs\/[a-z0-9-]+\.json$/,
  quest: /^api\/quests\/[a-z0-9-]+\.json$/,
  faction: /^api\/factions\/[a-z0-9_]+\.json$/,
  recipe: /^api\/recipes\/[a-z0-9-]+\.json$/,
};

// Saves one mob/quest/faction file: re-validates against the CURRENT state
// of the rest of the content (with this one file's would-be content
// substituted in), refuses to write on a structural error, writes and
// returns any warnings otherwise. The full raw object round-trips through
// the client so `_comment` and unrelated fields are preserved (JS object key
// order survives JSON.parse -> mutate -> JSON.stringify for non-numeric
// keys).
//
// `isNew` (client sets this for a file created via a sidebar "+ New" button)
// permits creating `file` from scratch instead of requiring it to already
// exist on disk — and, as a race guard, refuses if it turns out to already
// exist (two tabs picking the same name). `file` is constrained to a flat
// `api/<kind-dir>/<slug>.json` shape so it can never walk outside its
// directory.
function saveOne({ kind, file, raw, isNew }) {
  const lang = loadLang(ROOT);
  const mobs = readMobs(lang);
  const quests = readQuests(lang);
  const skillNames = readSkillNames();
  const skillMaxLevels = readSkillMaxLevels();
  const factions = readFactions();
  const recipes = readRecipes();
  const factionNames = factions.map((f) => f.raw.name);
  const entityTypes = readEntityTypes();

  const dir = KIND_DIRS[kind];
  if (!dir || !KIND_PATTERNS[kind].test(file)) throw new Error(`invalid ${kind} file path ${file}`);
  const abs = path.join(ROOT, ...file.split('/'));
  if (path.dirname(abs) !== dir) throw new Error(`invalid ${kind} file path ${file}`);

  // A new dialogue line, option or grant line gets its slug (or the shared
  // phrase it matches) BEFORE validation, so the rules see the ids it will have.
  const texted = kind === 'mob' || kind === 'quest';
  if (texted) {
    mintIds(kind, raw, lang);
    ensureName(kind, raw, lang);
  }

  const list = kind === 'mob' ? mobs : kind === 'quest' ? quests : kind === 'faction' ? factions : recipes;
  let target = list.find((e) => e.file === file);
  const onDisk = target && texted ? JSON.parse(readFileSync(target.abs, 'utf8')) : undefined;
  if (target) {
    if (isNew) return { ok: false, errors: [`${file} already exists — reload and edit it directly instead of creating a duplicate.`] };
    target.raw = raw;
  } else {
    target = { file, abs, raw };
    list.push(target);
  }

  const idx = buildIndex(mobs, quests, skillNames, { factionNames, entityTypes, skillMaxLevels, recipes, sharedPhrases: sharedPhrases(lang), ...readValidatorVocabulary(ROOT) });
  // A mob is validated at the mob level ALWAYS (tier/factors/body/skills/
  // unlocks), plus at the interaction level whenever it carries one — an NPC
  // is just a mob with an interaction block, never a separate schema.
  let errors;
  if (kind === 'mob') errors = [...validateMob(raw, idx), ...(raw.interaction ? validateInteraction(raw, idx) : [])];
  else if (kind === 'quest') errors = validateQuest(raw, idx);
  else if (kind === 'faction') errors = validateFaction(raw, idx);
  else errors = validateRecipe(raw, idx);
  if (errors.length > 0) return { ok: false, errors: errors.map((e) => e.message) };

  if (!texted) {
    writeJson(target.abs, raw);
  } else {
    // The JSON without its text, and the English (plus every locale a rename
    // or a deletion touches) into api/lang.
    const plan = planSave(kind, raw, onDisk, lang);
    writeJson(target.abs, plan.raw);
    writeSave(plan.files);
    target.raw = hydrate(kind, plan.raw, loadLang(ROOT));
  }
  // Re-run the full pass post-write for warnings (e.g. "offered by nobody"),
  // informational only — never blocks a save.
  const milestones = readMilestonesEntry();
  const full = validateAll(mobs, quests, skillNames, { factionNames, entityTypes, factions, recipes, milestones, skillMaxLevels, sharedPhrases: sharedPhrases(lang), ...readValidatorVocabulary(ROOT) });
  // The saved object comes back re-hydrated: its new slugs and ids are what
  // the next save compares against.
  return { ok: true, warnings: full.warnings.map((w) => w.message), raw: target.raw, ...(texted ? owedAfterSave() : {}) };
}

// "German owed" (plan-localization.md D25): after a save, what every
// translation now lacks, from the built aurad (never a JS port). A failure to
// answer never fails the save that already happened; it is reported instead.
function owedAfterSave() {
  try {
    return { owed: langStatus() };
  } catch (err) {
    return { owedError: String(err?.message || err) };
  }
}

// Milestones is one shared file holding a JSON array, not one-file-per-entry
// — the whole array round-trips through the client and gets rewritten
// wholesale on save, same preserve-unrelated-fields posture as saveOne but
// with no per-entry file identity to race-guard.
function saveMilestones(raw) {
  const mobs = readMobs();
  const quests = readQuests();
  const skillNames = readSkillNames();
  const skillMaxLevels = readSkillMaxLevels();
  const factions = readFactions();
  const recipes = readRecipes();
  const factionNames = factions.map((f) => f.raw.name);
  const entityTypes = readEntityTypes();

  const idx = buildIndex(mobs, quests, skillNames, { factionNames, entityTypes, skillMaxLevels, recipes, ...readValidatorVocabulary(ROOT) });
  const errors = validateMilestones(raw, idx);
  if (errors.length > 0) return { ok: false, errors: errors.map((e) => e.message) };

  writeJson(MILESTONES_FILE, raw);
  const milestones = { file: path.relative(ROOT, MILESTONES_FILE).split(path.sep).join('/'), raw };
  const full = validateAll(mobs, quests, skillNames, { factionNames, entityTypes, factions, recipes, milestones, skillMaxLevels, ...readValidatorVocabulary(ROOT) });
  return { ok: true, warnings: full.warnings.map((w) => w.message) };
}

const server = createServer(async (req, res) => {
  const url = new URL(req.url, `http://localhost:${PORT}`);
  try {
    if (req.method === 'GET' && url.pathname === '/api/data') {
      const lang = loadLang(ROOT);
      const mobs = readMobs(lang).map(({ file, raw }) => ({ file, raw }));
      const quests = readQuests(lang).map(({ file, raw }) => ({ file, raw }));
      const skills = readSkills(lang).map(({ file, raw }) => ({ file, raw }));
      const skillNames = skills.map((s) => s.raw.name).filter(Boolean);
      const skillMaxLevels = readSkillMaxLevels();
      const factions = readFactions().map(({ file, raw }) => ({ file, raw }));
      const recipes = readRecipes().map(({ file, raw }) => ({ file, raw }));
      const milestones = readMilestonesEntry();
      const entityTypes = readEntityTypes();
      // The skill-authoring vocabulary, merged from the generated fixture and
      // shared-constants (vocabulary.mjs). Served whole so the Skills tab can
      // render its form from Go's own key table rather than a hand copy.
      // ⚑ readSkillVocabulary throws on a missing/broken fixture, and that
      // takes down this whole response on purpose (C0 finding): a stale
      // vocabulary is a loud failure, not a Skills-tab-only one.
      const skillVocabulary = readSkillVocabulary(ROOT);
      // The condition kinds a gate may author (plan-character-entries D15),
      // same posture: a missing fixture takes the response down.
      const interactionVocabulary = readInteractionVocabulary(ROOT);
      const ticksPerSecond = readTicksPerSecond();
      // The vendored glyph set the icon picker offers (C4, §B4.4), parsed off
      // the generated client artifact. ⚑ Same posture as the vocabulary above:
      // a broken parse throws and takes this whole response down, because an
      // empty icon picker that silently offers nothing is the worse failure.
      const skillIcons = readSkillIcons(ROOT);
      // The Visuals section's body stems and the engine's colour rule
      // (plan-skill-vfx.md §12f.5 C3b). ⚑ Same posture again: a missing or
      // empty body manifest, or a palette that no longer parses to exactly the
      // fixture's damage types, throws and takes this whole response down.
      const skillFxBodies = readSkillFxBodies(ROOT);
      const skillFxPalette = readSkillFxPalette(ROOT);
      return sendJson(res, 200, {
        mobs, quests, skills, skillNames, skillMaxLevels, factions, recipes,
        milestones: { file: milestones.file, raw: milestones.raw }, entityTypes,
        skillVocabulary, interactionVocabulary, skillIcons, ticksPerSecond, skillFxBodies, skillFxPalette,
        // The shared phrases a dialogue line may name instead of its own text (D28).
        sharedPhrases: sharedPhrases(lang),
      });
    }
    if (req.method === 'GET' && url.pathname === '/api/validate') {
      const lang = loadLang(ROOT);
      const mobs = readMobs(lang).map(({ file, raw }) => ({ file, raw }));
      const quests = readQuests(lang).map(({ file, raw }) => ({ file, raw }));
      const skillNames = readSkillNames();
      const skillMaxLevels = readSkillMaxLevels();
      const factions = readFactions().map(({ file, raw }) => ({ file, raw }));
      const recipes = readRecipes().map(({ file, raw }) => ({ file, raw }));
      const factionNames = factions.map((f) => f.raw.name);
      const entityTypes = readEntityTypes();
      const milestones = readMilestonesEntry();
      const { errors, warnings } = validateAll(mobs, quests, skillNames, { factionNames, entityTypes, factions, recipes, milestones, skillMaxLevels, sharedPhrases: sharedPhrases(lang), ...readValidatorVocabulary(ROOT) });
      return sendJson(res, 200, {
        errors: errors.map((e) => ({ file: e.file, message: e.message })),
        warnings: warnings.map((w) => ({ file: w.file, message: w.message })),
      });
    }
    if (req.method === 'POST' && url.pathname === '/api/save/mob') {
      const body = await readBody(req);
      return sendJson(res, 200, saveOne({ kind: 'mob', file: body.file, raw: body.raw, isNew: !!body.isNew }));
    }
    if (req.method === 'POST' && url.pathname === '/api/save/quest') {
      const body = await readBody(req);
      return sendJson(res, 200, saveOne({ kind: 'quest', file: body.file, raw: body.raw, isNew: !!body.isNew }));
    }
    if (req.method === 'POST' && url.pathname === '/api/save/faction') {
      const body = await readBody(req);
      return sendJson(res, 200, saveOne({ kind: 'faction', file: body.file, raw: body.raw, isNew: !!body.isNew }));
    }
    if (req.method === 'POST' && url.pathname === '/api/save/recipe') {
      const body = await readBody(req);
      return sendJson(res, 200, saveOne({ kind: 'recipe', file: body.file, raw: body.raw, isNew: !!body.isNew }));
    }
    // ⭐ The save seam, DRY-RUN ONLY (spell builder C2, plan-content-editor.md
    // §B4.9). Takes a candidate file + object, asks the real loader through
    // `aurad -validate` over a temp copy of api/, and answers {ok, findings}.
    // It writes NOTHING - C3 is the chunk that gates /api/save/skill on it.
    //
    // ⚑ Deliberately NOT wired into saveOne for the four existing kinds: those
    // keep their JS ports until §B11 Q7 is ruled, and silently doubling their
    // save latency is not this chunk's call to make.
    //
    // ⚑ A THROW here is 500, not a refusal: a missing or stale binary means the
    // seam could not answer, and reporting that as "no findings" would be the
    // silent pass D9 exists to prevent.
    if (req.method === 'POST' && url.pathname === '/api/validate/candidate') {
      const body = await readBody(req);
      const { ok, findings } = validateCandidate(body.file === undefined ? {} : { file: body.file, raw: body.raw });
      return sendJson(res, 200, { ok, findings });
    }
    // ⭐ The Skills tab's save (spell builder C3, `isNew` added by C4). Unlike
    // the four kinds above it runs NO JS rule port: its gate is the real loader
    // through the C2 seam (D9). save-skill.mjs holds the logic so it is
    // testable without a server, and answers with the post-save checklist.
    //
    // ⚑ A THROW from here is a 500 by the catch below, and that is the L12
    // contract: a missing or stale binary means the seam could not answer, and
    // the client must not render that as a clean pass or as a finding list.
    if (req.method === 'POST' && url.pathname === '/api/save/skill') {
      const body = await readBody(req);
      const saved = saveSkill({ file: body.file, raw: body.raw, isNew: !!body.isNew }, {
        root: ROOT, readMobs, readRecipes, readMilestonesEntry, validateCandidate,
      });
      return sendJson(res, 200, saved.ok ? { ...saved, ...owedAfterSave() } : saved);
    }
    // The Mobs tab's look editor (plan-skill-vfx.md §12f.5 C3b): writes ONLY the
    // `visual` key of one api/skills/mobs/<slug>.json, through the same seam.
    // ⚑ A throw is a 500 by the catch below, the same L12 contract as above.
    if (req.method === 'POST' && url.pathname === '/api/save/skill-visual') {
      const body = await readBody(req);
      return sendJson(res, 200, saveSkillVisual({ file: body.file, visual: body.visual }, { root: ROOT, validateCandidate }));
    }
    if (req.method === 'POST' && url.pathname === '/api/save/milestones') {
      const body = await readBody(req);
      return sendJson(res, 200, saveMilestones(body.raw));
    }
    if (req.method === 'GET' && url.pathname === '/validate.mjs') {
      return serveStatic(res, path.join(HERE, 'validate.mjs'));
    }
    if (req.method === 'GET' && url.pathname === '/skill-presentation.mjs') {
      return serveStatic(res, path.join(HERE, 'skill-presentation.mjs'));
    }
    if (req.method === 'GET' && url.pathname === '/skill-visual-hints.mjs') {
      return serveStatic(res, path.join(HERE, 'skill-visual-hints.mjs'));
    }
    if (req.method === 'GET' && url.pathname === '/skill-references.mjs') {
      return serveStatic(res, path.join(HERE, 'skill-references.mjs'));
    }
    // The content-text rules (keys, slugs, notes), shared with the extract tool.
    if (req.method === 'GET' && url.pathname === '/content-text.mjs') {
      return serveStatic(res, path.join(ROOT, 'tools', 'lang', 'content-text.mjs'));
    }
    // A body thumbnail (C3b). The stem must be IN the generated manifest,
    // verbatim, or it is a 404: no listing, no other extension, and no path
    // arithmetic on user input (the manifest lookup is the whole guard).
    const bodyPng = /^\/api\/skill-fx\/body\/([^/]+)\.png$/.exec(url.pathname);
    if (req.method === 'GET' && bodyPng) {
      if (!readSkillFxBodies(ROOT).includes(bodyPng[1])) { res.writeHead(404); return res.end('not found'); }
      return serveStatic(res, path.join(ROOT, SKILL_FX_BODIES_DIR, `${bodyPng[1]}.png`));
    }
    if (req.method === 'GET') {
      const rel = url.pathname === '/' ? '/index.html' : url.pathname;
      const abs = path.join(PUBLIC_DIR, rel);
      if (!abs.startsWith(PUBLIC_DIR)) { res.writeHead(403); return res.end('forbidden'); }
      return serveStatic(res, abs);
    }
    res.writeHead(405); res.end('method not allowed');
  } catch (err) {
    sendJson(res, 500, { ok: false, errors: [String(err?.message || err)] });
  }
});

server.listen(PORT, () => {
  console.log(`content-editor: http://localhost:${PORT}`);
  console.log(`  reading  ${path.relative(ROOT, MOBS_DIR)}, ${path.relative(ROOT, QUESTS_DIR)}, ${path.relative(ROOT, SKILLS_DIR)}, ${path.relative(ROOT, SKILL_VOCABULARY_FILE)}`);
});
