---
name: add-content
description: Author or replace game content — a mob, ability (aura/passive/cooldown), faction, recipe, prop, NPC, effect type, or scripted encounter. Use whenever adding/editing anything under api/ that the game loads. Surfaces the silent-break landmines (wire hand-sync, registry pins) and the verification tail on top of the authoritative manual.
---

The authoritative how-to is **`docs/manual-content-authoring.md`** — read the
section for your content type and follow it. This skill is the **pre-flight
landmine list + the verification tail**, not a replacement for the manual. Its
whole reason to exist is that the manual's steps are easy to half-complete, and
a half-complete content add fails *silently* (invisible entity, red suite at
HEAD, skill shows as "Skill #id").

## Step 0 — read the manual section

`docs/manual-content-authoring.md`: §1 new mob · §1b prop · §1c NPC sprite ·
§2 ability · §3 VFX · §4 icons · §5 encounter · "Factions" · the wire table at
the bottom. Trust the code over the manual if a path has drifted.

## Silent-break landmines (the stuff the manual warns about, collected)

- **New mob art = the 5-file wire path, in order:** append the enum entry at
  the **END** of `api/schema/server.fbs` `EntityType` → `cd api/schema &&
  ./make.sh` (regens Go **and** TS) → SVG → a render class → **a
  `gameObjectClasses` entry for the new enum key** (`GameStateMessage.ts`; the
  map is an enum-keyed `Record`, so a missing entry is a **compile error**, not
  a silent desync — `npm run typecheck` catches it). Reused art via an
  `entityType` override needs **none** of this.
- **A prop with no special behavior skips the render-class step entirely**
  (`Props.ts`'s generic `SimpleProp`, `docs/manual-content-authoring.md` §1b):
  name the art file in the prop's own `sprite` JSON field, and — for genuinely
  new art — enum append + regen + **one** `gameObjectClasses` line pointing at
  `Props.genericPropClasses.<EntityType>`. Reusing an existing entityType is
  pure JSON, no frontend touch at all. A prop needing real behavior (decal,
  custom rotation policy, anything stateful) still gets a hand-written class
  extending `Resource` in `Props.ts`, excluded from the generic path via its
  `BESPOKE_ENTITY_TYPES` set.
- **A new frontend layer is TWO edits in `core/logic/Game.ts`** —
  `createNamedContainer(...)` **and** `cameraGroup.addChild(...)`. Miss the
  second and the sprite renders off-stage (invisible but functional). Reusing a
  layer needs neither.
- **A skill's `_comment` is an authoring note, not a session ledger** (PO
  ruling 2026-09-11, `docs/manual-content-authoring.md` "The `_comment`
  field"): what the skill is, which values are placeholder, at most one
  landmine sentence with a doc pointer; under ~400 characters; no dates,
  hashes, chunk names, rulings, glyphs, history or placement claims (where
  it is obtained lives in the mob/milestone/recipe files). The ledger prose you are
  tempted to write there goes in the plan doc.
- **A campfire trait (`"category": "camp"`, `api/skills/camp/`) is granted only
  by an ascension or a milestone** (plan-campfire-traits R23): the loader
  refuses one as a kill drop, a `teach_skill` grant or a recipe result. Its
  rules (the `campTrait` block, no effects, no visual) are in the manual's
  "Campfire traits" section.
- **A character entry (`"category": "character"`) is a permanent, slotless
  level-1 mark that may carry a `capability`** (`fly` opens campfire flight;
  plan-character-entries D1-D4): granted by a quest/NPC `teach_skill`, an
  ascension pick or a milestone, refused as a kill drop or in a recipe. Rules
  in the manual's "Character entries" section. Since CE5 a gate may ask for a
  capability: `{"kind": "capability", "capability": "fly"}` (has-only, no
  `skill`/`value`; the wall names the lowest-id carrier; a capability nothing
  carries fails the load), and a grant kind that needs one declares it in Go
  (`GrantKind.RequiredCapability`), never in content.
- **A skill with no `visual` draws no LAYER** (`plan-skill-vfx.md` C2a + C2b +
  C3a, PO 2026-09-19/20/21). The old cadence-derived slash/fire lever
  (`hitStyle`) is deleted end to end and no engine fallback replaced it, so
  **every new aura and cooldown that CAN author a look authors one** - not only
  the damaging ones. ⭐ Since C3b (2026-09-25) the look is BUILT IN THE EDITOR:
  the Skills tab's Visuals section for a player skill, the "Skill looks" block
  on the mob's page for a mob skill; its pickers only offer what the loader
  accepts, and the save runs through the seam. Hand-authoring stays fine.
  ⛔ **NEVER AUTHOR A HIT MARK - THE ENGINE DRAWS IT** (PO ruling 2026-09-21,
  `plan-skill-vfx.md` §12g). Every landed damage hit gets a round mark on the
  victim in the damage type's colour, from code, with no content involved; the
  `impact` kind is REMOVED from the vocabulary and authoring it hard-fails at
  load. ⚑ Since §12h (PO 2026-09-23) **every skill carries at least a
  placeholder `visual`**, except the passives that never record a landing
  (see below).
  ⭐ **Every damaging MOB skill authors an attack that stems from the mob**
  (same ruling; a written rule, **no validator** - the loader accepts a bare
  damaging mob skill, so the reviewer is the gate). A place or a totem too: a
  pool spits, a totem reaches out, a bomb's blast reaches each victim. Five
  shapes: a `strike` (a weapon-wielder's hit - `thrust` spear / `swing` blade /
  `overhead` hammer, chosen by `curve`, which also picks the placeholder); a
  `lunge` PLUS a `maul` (a mob attacking with its BODY: the `lunge` jabs its
  token at the victim and snaps back, draws nothing, keys `kind`/`on`/`ms`/`scale`
  only, plays even at density `off`; the `maul` draws the weapon's mark ON the
  victim, screen-aligned, `curve` `bite` teeth / `pincer` fangs / `gore` tusks /
  `claw` rakes / `kick` hoof; never a borrowed `thrust`/`swing` on an animal,
  and `strike` `bite`/`pincer` hard-fail since `plan-natural-weapons.md` C2);
  a `projectile` (a volley or a spit, ALONE - the arrival needs no
  layer); a `beam` (`extend` a tongue of flame, `flash` a bolt); or a `wave`
  (`on: fired` only, `ms` + `count` 1-3 rings from the caster to the skill's
  reach, for an AoE stomp). A non-damaging aura or cooldown dresses its own
  moment instead: an `emitter` (`swirl` / `rise` / `burst` particles), an
  `orbit` (N bodies circling), a `cast-pose` (a body worn at RELEASE, never a
  wind-up).
  ⚑ Every attack kind is anchored at the ATTACKER - there is no victim-anchored
  kind any more. ⚑ `curve` belongs to the KIND and `chain` is the `beam`'s
  alone and VISUAL ONLY - it changes no targeting. ⚑ Author no
  `tint` on anything that carries damage tags (the palette derives it).
  ⚑ **`body` is optional and CHECKED since C3a** (2026-09-21): it names a PNG
  in `frontend/src/features/skill-fx/assets/bodies/` (`"body": "arrow"` →
  `arrow.png`), and an unknown name is a `-validate` / boot ERROR, not a silent
  placeholder. Omitting it draws the kind's procedural placeholder, which is
  still fine. Adding a new one = drop the PNG, run
  `node tools/make-skill-fx-manifest.mjs`, `make -C backend build`. ⚑ A
  resolved body turns the damage-type palette tint OFF (art carries its own
  colour), so do not put one shared white body on a damage-tagged layer.
  Artist contract: `docs/art/skill-vfx-asset-spec.md`.
  ⭐ **An over-time effect draws on `applied`, never on `hit`** (§12h, PO
  2026-09-23): the fourth moment `applied` plays once per victim each time a
  `dot_aura` / `instant_dot` / `hot_aura` / `instant_hot` is applied OR
  refreshed, anchored exactly like `hit`; the ticks draw the engine's mark
  alone. So a spit or a fireball that lights a DoT goes on `applied`, and a
  skill with a `damage_aura` beside its DoT authors the direct look on `hit`.
  `-validate` refuses `applied` on a skill with none of those four effects;
  `wave` and `orbit` take no `applied`; a passive none (D2).
  ⚑ **A passive gets the `hit` moment alone** (D2, load-enforced), so a passive
  that never records a landing - Hardy, Tough, Strong, Thick Hide, Keen Eye,
  Discipline, Antivenom, Torch, Frost Shield (damageless `retaliate_slow`) -
  stays WITHOUT `visual`, by rule, not by oversight. Fire Shield and Omni
  Passive reflect a real hit under their own id, so they can draw on `hit`.
  `docs/manual-content-authoring.md` §2 "Visuals" has the tables.
- **A mob attack hits ONE target unless the world explains more** (PO ruling
  2026-09-19, `docs/manual-content-authoring.md` §2 "Mob attacks hit one
  target"). Author `"selector": "nearest"` + `"maxTargets"` explicitly on every
  mob damage/DoT effect: 1 by default, 2 for two visible weapons, 3 for a
  cleave; uncapped only for a PLACE (pool, barricade, totem) or a telegraphed
  AoE event (a stomp, a bomb), written as `"selector": "all"`. ⚑ An absent `maxTargets` silently means "hits
  everyone", so a forgotten cap loads clean.
- **A `stat_multiplier` on an active aura is a while-active self modifier**
  (`plan-aura-drawbacks.md` C1, manual §2 "While active"): it folds only while
  that aura is switched on, both signs load, bounded per stat at every level.
  ⚑ **L4: on a MOB aura it re-prices the mob the moment the aura switches on**
  (pool, speed, damage taken or dealt), outside the tier + baseline pricing
  and invisible to the placement numbers; nothing ships one, so authoring the
  first is a re-price of every placement of that species, not a tweak.
- **A mob-cast spawn fires only while the mob is in combat**
  (`plan-aura-drawbacks.md` C2, A5): a mob cooldown containing `spawn`,
  `spawn_at_anchor` or `projectile` waits for an aggro target or recent damage,
  because placing an entity always counts as a hit. Every other mob cooldown
  fires whenever it is ready and is consumed only when it selects a target. A
  mob may equip a PLAYER cooldown file as is (the giant spider's `Paralyze`):
  mobs pay no cost.
- **A new mob needs a sprite, so it is a wire change** (the 5-file path above)
  unless it reuses art through `entityType`. Budget the enum value and the
  regen in the plan; the aura-drawbacks design session missed it.
- **A new effect TYPE goes in `api/shared-constants.json` `effectTypes` too**,
  besides the Go tables and the vocabulary golden; Go's
  `skills/shared_constants_test.go` and the frontend's
  `SharedConstants.test.ts` both pin that list.
- **A new effect KIND that wants an indicator on the medallion takes a row in
  `frontend/src/features/game-objects/logic/TokenState.ts`** (`STATE_ROWS`,
  `plan-entity-presentation.md` §4): a new `applied_effects` bit, then an angle
  from a spare slot on its side (harmful to the wearer right, helpful left),
  and a glyph once one is picked (until then its colour disc stands in).
  `TokenState.test.ts` fails a bit with no row. Never move an existing angle:
  a position means one state for good (R5).
- **Stuns diminish, for players and mobs** (manual §2, "Crowd control on
  players"): 100 %, 50 %, 25 %, then refused until 540 ticks after the last
  stun ended. A design that chains stuns (two sources, several players) will
  not hold a target down. Slows never diminish. Players can be slowed and
  stunned since C2; GOD refuses both, so test CC with GOD off.
- **A skill file is never deleted, an `id` never changes, a `maxLevel` never
  decreases** (PO ruling 2026-09-18, `docs/manual-content-authoring.md`,
  "Retiring a skill: never delete the file"). Skill ids and levels are
  persisted per character and nothing reconciles a spellbook row against the
  content at load. Retire a skill by removing it from every unlock source (mob
  `unlocks[]`, milestones, NPC `teach_skill`, recipes) and leaving the file on
  disk; re-pricing a level is how you weaken a skill, not a lower cap.
- **New skill = NO client-side edit.** The old `Skills.ts` triple map is gone
  (plan-ui-polish C1): the client fetches skill metadata from the aurad sidecar
  (`GET /skills`) at startup, so the backend registry is the single source. No
  `.fbs` regen for skills either.
- **Mob health is tier+baseline** (`tier` + `curveLevel` + `factors.baseMaxHealth`);
  author skill damage/heal HP as curve-position-1 baselines too. Raw
  `factors.maxHealth` **hard-fails at load** — a review reject.
- **Gated damage tags:** combat mobs need **no** harvest/resistance entry; only
  gate obstacles opt in (`{"*":0,"<tag>":1}`, e.g. turnip `harvest`, rockfall
  `smash`). The `"*"` wildcard does not opt in.
- ~~**`milestone-unlocks.json` is embedded**~~ **stale since 2026-07-21
  (`d7460462`):** it moved from `backend/pkg/aura/skills/` into ordinary
  `api/milestones/`, so it now loads exactly like every other `api/` content
  kind — `-content ../api` + restart picks it up, no rebuild needed. It's
  still one shared file (a JSON array), not one file per entry like mobs/
  quests/recipes/factions.
- **A new `api/props/*.json` file needs the Tiled palette regenerated too**,
  separately from the game-side wiring above: `node
  tools/tiled/generate-palette.mjs` then `bash tools/tiled/verify.sh`
  (`docs/manual-tiled-editor.md` §6). It reads the prop's own `sprite` field —
  no separate map to maintain any more, but a missing/empty `sprite` hard-fails
  at server boot (`world/props.go`), before this script would ever see it.
  Also list the prop under its folder in `tools/tiled/prop-groups.json` (the
  Templates view's folders); unlisted, it lands in `Other`. A renamed or deleted
  prop must leave that file too, or the generator fails.
- **A new zone AREA is one line in `api/areas/areas.json`** (`plan-prop-draw-order.md`
  P4b, D15), then `node tools/tiled/generate-palette.mjs` so Tiled's `AuraAreaId`
  dropdown offers it (commit the palette files). A zone naming an unlisted area
  refuses the boot. The id is the short name a player would call the place,
  lowercase, words joined by `-` (`deep-woods`), and it never changes once
  used; never remove one a zone still names.
- **A prop TYPE has no draw layer; its PLACEMENT does** (`plan-prop-draw-order.md`
  P3). A zone's `props` is four arrays — `underfoot` · `default` · `buildings` ·
  `canopy`, bottom to top — and which one a placement sits in is where it draws
  (manual §1b has the table). Never author `underfoot` on an `api/props/*.json`
  file: the key is gone and refuses the boot by name. ⛔ A `crossesPaths` type's
  placements must sit in `props.underfoot`, or the boot and the Tiled save refuse.
- **A ROOF prop authors `"roof": {}` (or `{"revealAlpha": 0.25}`) plus
  `"blocksMovement": false`** (`plan-roof-props.md`, manual §1b). Its placements go in
  `props.buildings`; the boot refuses one in `underfoot` or overridden to block, and
  refuses two types of one `entityType` that disagree on `roof`. Walls are separate
  solid props or a `structures` polygon.
- **A change to the SKILL tables in `backend/pkg/aura/skills/definition.go`
  or `visual.go` needs the vocabulary fixture regenerated** (`effectKeys`,
  `effectCategories`, `costKeys`, the categories, the top-level key list, and
  the nine VFX lists `visualKinds`, `visualTriggers`, `visualKeys`,
  `visualTriggersByKind`, `visualCurves` - keyed BY KIND since C2a, because a
  strike curves `thrust`/`swing`/`overhead`, a maul `bite`/`pincer`/`gore`/`claw`/`kick`,
  a beam `flash`/`extend` and a wave not at all - `visualMotions`, and since C3b `visualTriggersByCategory`,
  `visualCountMaxByKind`, `visualAppliedEffectTypes`, which the editor's
  pickers read): the golden test fails
  until you run `UPDATE_SKILL_VOCABULARY=1 go test -count=1
  ./pkg/aura/skills/` from `backend/` and commit `api/skill-vocabulary.json`.
  The content editor's Skills tab renders its whole form from that fixture, so
  a stale one means a new key cannot be authored there and `npm run smoke` in
  `tools/content-editor/` reddens on the drift. ⭐ **A player skill can be
  authored in the content editor's Skills tab** ("+ New" in the Skills sidebar,
  spell builder C4), which runs the REAL loader on save (`aurad -validate`, so
  `make -C backend build` must be current) and hands you the post-save
  checklist: the registry pin below, the inventory row, placement, restart.
- **A new quest's rows go in the two-row shape** (manual §6 "The two-row
  shape", plan-quest-dialogue.md D11): an offer row → brief + Accept only, an
  "About the ..." progress row → the turn-in plus "I am on it." gated on the
  working stage. ⚑ Without that stage answer the giver shows NO row while the
  quest runs. `TestContent_EveryQuestTurnsInBehindAProgressRow` reddens on a
  turn-in left on root or a progress row that outlives its band; run
  `make -C backend cp-defs` first, it reads the embedded copy.
- **Every quest authors `"level"`** (the target player level, ≥ 1; the loader
  hard-fails without it): the level its turn-in XP is priced for. It tints the
  giver's `!` and the quest title (`plan-quest-giver-markers.md`).
- **Quest and stage ids are slugs** (a-z, 0-9, `-`; the loader refuses
  `bring_it_back`): they go verbatim into the dotted text keys, and a stage id
  is persisted in quest progress, so never rename one casually.
- **A new/changed mob, quest, faction, recipe, or milestone field or
  validation rule needs `tools/content-editor/` updated by hand** (`docs/manual-content-authoring.md`
  "Known hand-sync points"): `validate.mjs` (the JS port of the Go rule),
  `public/app.js` (the form field), and the README's scope section. ⚑ The
  condition KINDS are no longer typed there: both read
  `api/interaction-vocabulary.json` (regenerate it, see the verification tail);
  a new kind still needs its form row and validator case by hand. The editor
  reads `api/` fresh off disk, so it never crashes on an unrecognized field —
  it just silently can't author or validate it, which only surfaces as "why
  didn't the editor warn me about this."
- **⭐ English lives in `api/lang/en/*.arb`, not in the content JSON
  (plan-localization.md D27, C5a).** A mob, quest, skill or region file keeps
  structure and ids only; its text (quest titles, journals, trackers, mob
  names, dialogue lines, options, grant lines, skill names and descriptions,
  region titles) is in the English ARB under a dotted key with the ids as
  authored (D29: `quest.<id>.<stage>.journal`, `mob.<Name>.name`,
  `conv.<NPC>.<slug>`, ...).
  The boot REFUSES inline text in a content file and a string with no English,
  naming file and key. Two ways to write English, one result:
  1. **the content editor** (`tools/content-editor/`), which writes the JSON and
     the English ARB together, mints a dialogue line's slug at its first save,
     moves keys in every locale on a rename (L23), and shows "German owed"
     after a save; or
  2. **by hand / by Claude:** write the text INLINE in the JSON as a draft
     (`"title": "Rats in the Cellar"`, a line as `"Hello."` or
     `{"text": "Hello."}`), then run `node tools/lang/extract-english.mjs`: it
     mints slugs (or names the shared phrase whose English matches exactly,
     D28: `{"stock": "quest_accept"}`), moves the text into the ARB with a
     translator note, and strips the JSON format-preservingly.
     `node tools/lang/extract-english.mjs --check` exits 1 if inline text is left.
  A dialogue slug is FROZEN once saved: rewording keeps it (the German stays
  attached); only an explicit re-slug in the editor renames it, in every locale.
  ⭐ **Generic lines are shared phrases** (PO 2026-10-15): a plain teach grant
  says `{"stock": "teach-skill"}` ("I'll teach you {skill}.", filled per
  language; `{skill}` is refused anywhere else) and a teaching option carries
  no label (the row shows the skill's name). Dialogue and `stock.*` live in
  `api/lang/<locale>/conversations.arb`, mob names in `mobs.arb`.
- **Every player-visible string is translated (D23).** Write the German into
  `api/lang/de/<domain>.arb` in the SAME change (Claude drafts, the PO reviews),
  following `docs/manual-localization-de.md` (du, the glossary,
  gender-neutral). Text in CODE (an effect type's tooltip line, a server
  message, a new code list) follows `docs/manual-localization.md`. After checking it, refresh the translated-from records:
  `cd backend && UPDATE_LANG=1 go test -count=1 -run TestLang ./cmd/aurad/`;
  then the same command without `UPDATE_LANG` must pass: it names missing,
  orphaned, outdated and too-long German keys (and orphaned or note-less
  English ones). `aurad -lang-status -content ../api` prints the same report as
  JSON. Text may not contain `{`, `}`, `<` or `>` outside a field's
  placeholders (`{n}`/`{m}` in trackers): ICU reads them as syntax, and the
  loader refuses them (L14). **A mob a kill or harvest objective counts needs
  its plural in its name** (D24): `{count, plural, one {Wolf} other {Wolves}}`
  (German may use the same shape with its own forms); talk_to/reach objectives
  need a `tracker` unless their stage has one. Some keys carry a length limit
  (`x-maxLength`, D30: mob names 26, skill names 30, quest titles 30, region
  titles 24 [PLACEHOLDER]s), English and German both. There is no allowlist
  (removed 2026-10-14, PO): an emergency English fix that must ship before its
  German ships with the German pin red, and the German follows in the next
  change. `api/lang/` is synced by cp-defs like every content dir.

## Registry pins — the thing that leaves the suite RED at HEAD

Adding skills/recipes without bumping their pinned counts makes `go test` fail
at HEAD (this bit C2 — "Part 1 never bumped the pinned count"). After adding:

- **Skills:** `backend/pkg/aura/skills/registry_test.go` →
  `assert.Len(t, r.All(), N)` (~line 168). Bump `N` by skills added.
- **Recipes:** `backend/pkg/aura/skills/recipe_test.go` →
  `assert.Len(t, rr.All(), N)` (~line 168, `TestRecipes_C7Net`). Bump by recipes
  added, and extend the cascade assertions if the net changed. Recipe `id`s
  are author-picked and must be globally unique — the loader hard-fails on a
  collision, it does not auto-assign one.
- **Milestones:** `backend/pkg/aura/skills/milestones_test.go` →
  `TestMilestoneUnlocksFromFS_PinnedTable` asserts the exact resolved
  `{skillName: level}` map. Adding, removing, or re-leveling any entry in
  `api/milestones/milestone-unlocks.json` breaks it until hand-updated.
- **Mobs: THREE content censuses in `backend/pkg/aura/items/mobs`**, and a new
  def trips every one it belongs to (measured, ascension-sites C1):
  `interaction_content_test.go` (the named list of conversants — any def with an
  `interaction` block), `role_content_test.go` (`assert.Len(byRole[RoleCreature],
  N)` — an NPC or a talking object is a **creature that authors speed 0**, never a
  structure), and `xpfactor_test.go` (`assert.Len(free, N)` — every `xpFactor: 0`
  species). They are *supposed* to break; add the name and bump the counts with a
  line saying what the def is. ⚑ They read `api/` from disk, so **`go test
  -count=1`** or a stale green hides all three.
- **Any new skill file (player or mob) regenerates the Tiled palette:** the
  zone editor's `AuraEffect` dropdown lists every skill the server loads, and
  `frontend/.../AuraTiledConvert.test.ts` ("offers every skill the SERVER
  loads") reddens until `node tools/tiled/generate-palette.mjs` rewrites
  `tools/tiled/palette/*.json` + `aura.tiled-project` (commit those).
- **Sim-harness presets** auto-derive player auras (§A "never a surprise") —
  if you added a player-facing aura/recipe result, confirm the preset appears
  (see the run-simharness skill).

## Verification tail — do NOT declare done without these

1. **Build:** `make -C backend build` (Go/`.fbs`/embedded change), **or**
   `-content ../api` + server restart for JSON-only edits.
   **Generated fixtures, next to `-validate`:** a new skill category, top-level
   key, effect key or capability needs
   `UPDATE_SKILL_VOCABULARY=1 go test -count=1 ./pkg/aura/skills/`, and a new
   condition kind needs
   `UPDATE_INTERACTION_VOCABULARY=1 go test -count=1 ./pkg/aura/items/mobs/`
   (both from `backend/`); commit `api/skill-vocabulary.json` /
   `api/interaction-vocabulary.json`, or the Go pins and the editor smoke
   (`node tools/content-editor/smoke.mjs`) go red. Then
   `./aurad -validate -content ../api` (after `make -C backend cp-defs`).
2. **Test:** `cd backend && go test -timeout 60s ./...` — the pins live here; a
   stale pin = red suite. Run `-race` on the affected packages for logic.
3. **Boot-count check:** restart and confirm each `Loaded … definitions count=`
   line went up by exactly what you added — see the **Boot-count sanity check**
   section of the `verify` skill for the exact grep. A stale `aurad`
   process silently masks new content.
4. **In-game smoke:** the `verify` skill (real client, HUD-driven).
5. **Optional: refresh `docs/content-skill-inventory.md`** with `npm run
   inventory` in `tools/content-editor/`. It rewrites the whole file from
   `api/`: every player and mob-only skill, its authored fields, its sources,
   and the reachability summary (which the script derives, so there is no
   sweep to re-run by hand). **The doc is allowed to lag behind the content**:
   it is a snapshot for reading, not a pin, and nothing breaks while it is
   stale. Run it when you want a current picture.

   The six source kinds it derives: a milestone row, a mob `unlocks[]` entry,
   a `teach_skill` grant inside a mob's `interaction` tree (NPC teaching has
   no `teachings[]` list; that section died with entity-model chunk 3a), a
   `teach_skill` grant riding a quest turn-in row, a recipe result, and an
   ascension stone's `rewards`. A skill named by none of them is cheat-only,
   and the doc's Reachability section lists those split into unplaced content,
   test rigs and parked prototypes.

   The three design catalogs (`content-auras.md` / `content-passives.md` /
   `content-cooldowns.md`) deliberately **do not** repeat sources or numbers —
   they point here. Don't "helpfully" add drop chances back into them.
