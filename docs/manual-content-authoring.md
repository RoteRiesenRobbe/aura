# Content Authoring Manual

How to add or replace content by hand: **new mobs**, **new abilities**
(auras / passives / cooldowns), **ability VFX**, **mob / player icons**, and
**scripted encounters / boss fights**.

This is a how-to reference (`manual-` prefix). Current as of 2026-07-19
(post-C7 content pass). File paths and array orderings drift — if a step
doesn't match, trust the code. This manual is the **definition/art half**;
placing things in the world (props, spawns, campfires, dark areas, NPCs,
anchors — all via the in-game editor) is `docs/manual-zone-editor.md`.

## Conventions & build basics

- **Content lives in `api/`** (`api/mobs/`, `api/skills/`, `api/recipes/`,
  `api/props/`, `api/zones/`) as JSON; the FlatBuffers schemas live in
  `api/schema/`.
- **Two ways to load content:**
  - `make -C backend build` runs `cp-defs` (copies `api/*` into
    `backend/pkg/api/` for `go:embed`) then builds the binary. Required for any
    Go or `.fbs` change, and for anything embedded (see `milestone-unlocks.json`).
  - `./aurad -dev -content ../api` reads the repo `api/` directly —
    JSON-only edits skip **both** `cp-defs` and the rebuild. A **restart still
    applies them**. The boot log prints the content source.
- **Numbers are placeholders.** Every stat/radius/chance is `[PLACEHOLDER]` until
  a balance pass. Level scaling is always `base + (level−1) × perLevel`.
- **Sync gotcha:** always check the boot log counts after a restart
  (`Loaded skill definitions count=…`). A stale `aurad` process silently
  masks new content — `pkill aurad`, rebuild, re-check.
- **⭐ Player-visible English lives in `api/lang/en/*.arb`, not in the content
  JSON** (plan-localization.md D27). A mob, quest, skill or region file keeps
  structure and ids; its text (names, titles, journals, trackers, dialogue
  lines, options, grant lines, skill descriptions, region titles) sits in the
  English ARB under a dotted key (`quest.<id>.<stage>.journal`,
  `mob.<Name>.name`, `conv.<NPC>.<slug>`). The boot refuses inline text in a
  content file. **The examples in this manual show text INLINE, as a draft:**
  write it like that, then run `node tools/lang/extract-english.mjs`, which
  moves it into the ARB with a translator note, gives every dialogue line a
  frozen slug (`{"id": "fields_need_work"}`) or names the shared phrase its
  English matches (`{"stock": "quest_accept"}`), and strips the JSON. The
  content editor does the same on save, and moves a renamed id's keys in every
  language. German goes into `api/lang/de/` in the same change (D23); see the
  `add-content` skill for the steps and `docs/manual-localization-de.md` for
  the style. Dialogue and shared phrases live in `conversations.arb`, a mob's
  name in `mobs.arb`.
- **Generic dialogue is a shared phrase, never a fresh line** (PO 2026-10-15).
  A plain teach grant says `{"stock": "teach-skill"}` ("I'll teach you
  {skill}.", the skill filled in per language); a teaching option needs no
  label, the row shows the skill's own name. Write an own line only when the
  NPC says more than that. The phrases: `stock.*` in
  `api/lang/en/conversations.arb`.
- **Accept and turn-in replies come from a pool** (PO 2026-10-25): there is no
  plain "Good." any more. After an accept the NPC says one of the `accept-*`
  phrases (`accept-good-luck`, `accept-come-back`, `accept-careful`,
  `accept-counting`, `accept-off-you-go`, `accept-thank-you`,
  `accept-well-met`), after a turn-in one of the `thanks-*` phrases
  (`thanks-well-done`, `thanks-fine-work`, `thanks-weight-off`,
  `thanks-knew-it`); pick the one that fits the NPC's voice. Extend the pool in
  the ARB rather than writing a one-off line, unless the NPC says more.
- **A mob a kill or harvest objective counts carries its plural in its name**
  (D24): `"mob_Wolf_name": "{count, plural, one {Wolf} other {Wolves}}"`. Every
  other mob name is plain text. The old `namePlural` field is retired.

---

## 1. New mob

A mob's JSON `name` is resolved **directly against the `EntityType` enum**
(`backend/pkg/aura/model/mob/mob.go`, `types[d.Name]` — `log.Fatal` if the
name has no matching enum entry). So a **genuinely new mob type requires a new
`EntityType`** — the same "5-file path" the props work used.

**Variant mobs reusing existing art need NO wire/frontend work (chunk 9):**
give the def its own `name` plus an **`entityType`** key naming the sprite's
enum entry (e.g. `"name": "ScriptedBoss", "entityType": "OrcWarlord"`). The
override is validated against the enum at load time; absent = the name
resolves, as before. This is how encounter/boss variants get their own stats,
faction and skills without a schema append (see §5).

### Backend / data

1. **`api/mobs/newmob.json`** — copy `api/mobs/wolf.json`:
   - `id`, `name` (must equal the enum name added in step 2), `type: "MOB"`
   - ⚑ **A mob's `name` IS its player-facing name.** Unlike skills (§2), mobs
     have **no `displayName` override**: `mobs.CatalogJSON` always derives the
     label with `skills.DeriveDisplayName` (CamelCase→spaces), and nameplates,
     quest objective prose and `GET /mobs` all read that derivation. So one
     string does three jobs — enum member, content join key (`api/zones/`
     spawns, quest targets, `spawn` effects) and the label on screen — and
     re-flavouring a species means moving all three together. Adding an
     override would be a small change mirroring the skill side; nothing has
     wanted one yet.
   - optional `faction`: a faction name from `api/factions/` (see
     "Factions" below; absent = the built-in `hostile` default — attacks
     players, ignores all mobs)
   - **`tier` + `curveLevel` + `factors.baseMaxHealth` — the C0
     tier+baseline rule (REQUIRED for content):** `tier` is a pure
     classification label (`normal`/`elite`/`boss` — eliteness lives in the
     baseline numbers, the tier multiplies nothing); `curveLevel` is the
     mob's position on the shared `f(L)` curve (zone number = curve
     position). The loader stores `baseMaxHealth` **verbatim** and
     `*Mob.MaxHealth()` derives the pool live as `baseMaxHealth × f(Level()) ×
     MaxHealthFactor()` (entity-model chunk 1b — for a **summon**, `Level()` is
     the *owner's* current level, so its pool tracks the owner as they ding).
     The same `f(Level())` applies to the mob's skill HP values at cast time —
     so **author the mob's skills (damage/heal HP) as curve-position-1
     baselines too**, and a growth change re-derives everything with one conf
     knob. Raw `factors.maxHealth` **hard-fails at
     load**; raw absolute numbers sized to a zone are a review reject.
     (Absent `tier`/`curveLevel` default to `normal`/1 — for synthetic/test
     defs only, content always authors them explicitly.)
   - **`role` — what the actor IS** (`creature` / `structure`; absent =
     `creature`). `creature` chases what it aggros and its aura runs only
     while it has a target; `structure` does not chase and its aura is
     **always on** (totems, campfires, gate obstacles). ⭐ **There is no role
     for a pet** (plan-summon-follows.md C2, 2026-09-13, PO: one concept, not
     two). A summon follows its caster because its SPELL authors
     `follows: true` on the `spawn` effect, so any mob in the picker is a
     candidate and the four companion mobs are ordinary creatures. A third
     role, `follower`, used to carry that permission and was retired once the
     spell key took it over. ⚑ **Role is not a speed.** A stationary creature
     (a hazard that gates its aura on aggro) and a moving structure are both
     legal and neither is warned about — author the role you mean. Before
     chunk 2 this was inferred (`speed: 0` = structure), which is why old defs
     carried a dummy `aggroRadius`.
   - ⭐ **THE ARCHETYPE RULE — the Wolf is the unit, and strength must be paid
     for** (D6, `plan-world-replacement.md` §3.8, PO 2026-08-06). Read every
     species' numbers as **ratios to one reference mob**:

     | axis | the unit (Wolf) | where it lives |
     | --- | --- | --- |
     | HP | **55** | `factors.baseMaxHealth` |
     | damage | **7.5 dps** | its skill: 6 `damageHP` / 24 `tickInterval` |
     | speed | **0.7** | `factors.speed` |
     | aggro | **3.0** | `body.aggroRadius` |

     > **A species above 1.5 × the unit's HP must pay with `speed` ≤ 0.8 × or
     > damage ≤ 0.8 ×.**

     A species may be *differently shaped*, never simply **bigger**. The Bear is
     the worked example: 3.49 × HP, 1.07 × damage, **0.57 × speed** — tankier
     than a wolf, hits about as hard, and slower. Enforced by
     `TestGuardrails_ArchetypeTrade` (`cmd/simharness/guardrail_test.go`), which
     asserts the **whole catalog** — a new mob is checked by default and
     exempting one means writing the reason into `archetypeExempt` beside the
     single entry already there.
     ⚑ **The ratios are level-independent, which is why this is not a
     `curveLevel` question.** `MaxHealth = baseMaxHealth × f(L)` and skill
     damage = `damageHP × f(L)` — the same `f` on both sides, so it cancels and
     `base / 55` is the shape at *every* level. `curveLevel` says only **where
     the fight belongs**; these ratios say **what shape it is**. Keeping the two
     apart is the whole point (it is landmine L1 in that plan).
   - `factors`: `baseMaxHealth`, `maxHealthVariance`, `xpFactor`, `speed`,
     `deltaPhi`, `turnRate`, `ccImmune`, optional `resistances` / `damageTags`
   - ⚑ **`xpFactor` is RELATIVE, and absolute `experience` hard-fails**
     (`plan-xp-formula.md` C1, the `maxHealth` precedent): kill XP is computed
     from the *killer's* level, so a per-mob XP number is not a smaller balance
     input, it is a stale one. Absent → **1** = a full at-level kill for its
     tier; `0` = pays nothing (every NPC, structure, totem, summon, sign) and
     also takes it off the nameplate path; fractions for species whose fight is
     nothing like a normal one (the Turnip is 0.05, and the Session-⑥ kite rule
     now reads "kite mobs author `xpFactor` 0.5").
   - ⚑ **`ccImmune` is REQUIRED at tier ≥ elite** (`plan-cc-and-retaliation.md`
     C1, D1/A1): an elite or boss definition that omits the key does not boot.
     `true` refuses every crowd-control effect — slow, calm, charm — at the
     entity's own doors, so anything added to the CC family later inherits it.
     Absent → `false` (CC-able), which is what every normal-tier mob is unless
     it opts in; a deliberately CC-able elite authors `false` and boots fine —
     that escape hatch is the reason the flag is authored per mob instead of
     derived from `tier`, which stays a label that multiplies nothing.
     ⚑ Unrelated to a `resistances` entry of `0`: this stops *effects*, not
     damage. It is also invisible in-game — an immune mob simply shows no pip.
     The nine elite/boss definitions all author `true` today, and the census pin
     is `TestCCImmune_ContentCensus`.
   - **Chore/gate keys are opt-in (C1; the vocabulary split is D4):**
     gate-style damage (Harvest) carries `"gateKey": "harvest"` on its effect,
     and a mob opts in by listing that key in **`factors.gateKeys`**. Combat
     mobs therefore need no entry at all; things the gate aura should affect
     opt in, like the turnip (`"resistances": { "*": 0 }` +
     `"gateKeys": ["harvest"]`, see `api/mobs/turnip.json`), the C2 bramble
     walls and the C3 rockfall (`"gateKeys": ["smash"]`).
   - ⚑ **`resistances` and `gateKeys` are DIFFERENT QUESTIONS and must not be
     mixed.** `resistances` maps a **damage type** to an incoming multiplier
     (`0.5` half, `1.5` vulnerable, `0` immune, `"*"` the per-type fallback);
     `gateKeys` is a list of locks. Both vocabularies are closed and each
     rejects the other's words by name, because until D4 they shared one map —
     which meant "a turnip resists everything except harvest" and "a troll takes
     half damage from bleed" were written identically, and a mistyped key
     shipped as a skill that silently hit nothing.
   - ⚑ **A `"*"` wildcard covers damage types that do not exist yet.** A mob at
     `{"*": 0}` is automatically immune to any type added later — right for a
     turnip, wrong the first time someone uses the wildcard as shorthand for
     "tough".
   - ⚑ **Think twice before authoring a `physical` resistance.** The C8 tier
     guardrail drives its bot with authored `Damage` at L1, which is physical,
     so a physical entry anywhere re-calibrates the tier thresholds — a test
     (`TestNoCuratedResistanceTouchesPhysical`) makes that a deliberate act
     rather than a surprise.
   - `body`: `radius`, `aggroRadius` (required and `> 0` for a `creature`,
     which is every mob that is not a `structure`, pets included; **omit it on
     a `structure`** — a structure acquires nothing, and requiring one is what
     produced the old `0.1` dummies). ⚑ It is the radius against a player at or
     below the mob's level: each level the player is above takes 10 % off,
     floor 50 % (`plan-playtest-round-2.md` R21), so author it for an at-level
     player.
   - **Solid-obstacle mobs (campfire/bramble pattern):** optional
     `body.collisionLayer` / `collisionMask` override the defaults (layer
     34 = Viewport|Action, mask 80 = MobStatic|Border). Campfire `32/16` =
     unhittable, non-blocking scenery hazard; Bramble `99/16` (PlayerStatic
     1 + Action 2 + Viewport 32 + MobStatic 64) = blocks players AND mobs
     while staying aura-hittable, and mask 16 (Border only) means nothing
     pushes it. Pair with `role: "structure"` + `speed: 0`, XP 0 and opt-in
     `resistances` for a destructible aura-gated wall (`api/mobs/bramble.json`,
     `api/mobs/rockfall.json`); the campfire form reskins as any always-on
     hazard (`api/mobs/poison-pool.json`).
   - `skills[]`: the mob's aura(s) by `skillName` (must exist in `api/skills/`)
   - optional `unlocks[]`: `{skillName, chance}` kill-drop payloads
   - optional `onDeath[]`: `{skillName, level}`, the `skills[]` shape, naming
     COOLDOWN skills the mob fires from where it dies (an `instant_damage`
     explosion, `spawn` adds). They fire on every death, a summon's timer
     running out included, but not when a summon is retired because its owner
     left. No cost, no cooldown, no in-combat gate; kill credit is unchanged.
     A `spawn` from a death needs a `ttlTicks` like any spawn, and the adds
     belong to nobody. A mob whose triggers fired stays one more snapshot,
     so a `fired` layer on the trigger skill draws at the spot it died, with
     hit marks and the owner's damage numbers (`api/mobs/brood-mother.json`,
     `burst-totem.json`).
2. **`api/schema/server.fbs`** — add the mob's name to the `EntityType` enum.
   **Append at the end** to keep the wire compatible.
3. **Regenerate bindings:** `cd api/schema && ./make.sh` (writes **both** Go and
   TS FlatBuffers).
4. If the mob uses a **new** aura, author that skill first (see §2).
5. **Make it spawn:** mobs only spawn from `zone.spawns`. Add a spawn referencing
   the mob's name via the in-game zone editor (`docs/manual-zone-editor.md`) or
   by hand-editing the zone file (`api/zones/world.json`, the live world).
6. **Build:** `make -C backend build`, or run `-content ../api` + restart.

### Frontend / art

7. **Art:** `frontend/src/features/game-objects/assets/mobs/newmob.svg`.
8. **`frontend/src/client-data/Graphics.ts`** — new entry in the `mobs:` block:
   `file: require('.../mobs/newmob.svg')`, `minSize`/`maxSize`, `anchor`.
   (The aura ring needs NO entry since mob-depth chunk 3c: it is wire-driven
   via `Mob.aura_radius` — 0 while the aura is gated — and sized
   automatically.)
9. **`frontend/src/features/game-objects/logic/Mobs.ts`** — a new `Mob`
   subclass (constructor picks a `Game.layers.mobs.*` layer), plus a
   `Preloading.registerGameObjectSVG(...)` line. Mirror `Wolf`.
   **⚠ A new layer is a TWO-step edit in `core/logic/Game.ts`:** the
   `createNamedContainer(...)` entry in the `layers.mobs` block AND the
   matching `this.cameraGroup.addChild(...)` in the "// Mobs" block below it.
   Miss the second and the mob is fully functional but **invisible** — its
   sprite renders into a container that is never on stage (bit the Totem,
   2026-07-09). Reusing an existing layer needs neither.
10. **`frontend/src/features/backend/logic/messages/incoming/GameStateMessage.ts`**
    — add a `[AuraApi.EntityType.YourMob]: Mobs.YourMob` entry to the
    `gameObjectClasses` record. It is keyed by the generated enum, so a missing
    (or extra) entry is a compile error — `npm run typecheck` catches it.

> A new mob type is the only one of these four workflows that touches the wire
> (`.fbs` + regen) and the `gameObjectClasses` record.

---

### Herd animals (`plan-herding.md`)

`"herd": { "pen": "<region id>" }` makes a mob run from every player within its
`body.aggroRadius` (the run radius, centre to centre; no second knob) and, when it
stands 2 s inside the pen region, credits every player it ran from in the last
10 s on its species counter, then leaves and respawns at its spawn after
`respawnTicks`. `"herd": {}` only runs. It needs `factors.speed > 0`, and a
`collisionMask` that includes MobStatic (64), or fences do not hold it. The pen is a
region listed in `api/regions/regions.json` (boot refuses an unlisted one) and
drawn on the zone's regions layer. A herd animal that talks holds still while its
conversation is open. Personality is numbers: `speed` and `aggroRadius` (see the
three strays).

### Factions (mob-vs-mob hostility, chunk 6.6)

Mob allegiances live in **`api/factions/*.json`**, one file per faction:

```json
{ "name": "wildlife_predator", "hostileTo": ["aligned", "wildlife_prey"] }
```

- `hostileTo` is **required**: who this faction attacks on sight AND may
  damage. Use `[]` for a passive faction (retaliates and flees per its own
  rules when hit, like any mob). Asymmetry is legal: the wolf hunts the
  boar, the boar lists nobody.
- ⚑ **Factions have a `displayName`, and its fallback rule differs from the
  skill one.** `name` is the key mobs and skills reference; `displayName` is
  what a tooltip prints. Absent, it falls back to `name` **verbatim** —
  *not* CamelCase→spaces like skills and mobs — because faction keys are
  snake_case (`wildlife_predator`), which that rule would not fix anyway.
  Every faction file authors one today, so the fallback is effectively
  untested by content; author it.
- Two **built-in, undeclarable** names exist and may be referenced:
  `aligned` (players + summons) and `hostile` (the default of every mob
  without a `faction` key: attacks players, ignores all mobs). Declaring a
  faction never changes mobs that don't opt in.
- **Mob-cast harm is two-layered:** a mob's damaging effects only hit
  factions in its `hostileTo` set (static) or entities on its threat table
  (dynamic — whoever hurt it is fair game, so retaliation always works).
  Neutral factions never splash each other into fights, and hazards never
  burn mobs that couldn't hurt them back. Same faction = never harmed.
  Player-sourced damage (including your summons) stays "different faction
  = may harm".
- Validation is boot-time hard-fail: unknown/self `hostileTo` references,
  duplicate/reserved names, a mob `faction` that matches no file, or
  `faction: "aligned"` (summon-only, set at spawn).
- Kill rewards: players recorded as damage participants get full XP/drops
  no matter who lands the killing blow; a pure mob-vs-mob kill grants
  nothing.
- ⚑ **`slow_aura` does not honour any of the above.** `applySlowAura`
  (`sys/skills.go:1544`) slows every entity in range that can be slowed, with
  no faction check and no hostility gate — the one aura path that skips both.
  Harmless today because no mob authors a slow aura and players cannot be
  slowed at all, and **nothing but a comment pins that**. If you are the first
  to give a mob a `slow_aura`, expect it to slow its own pack mates, and route
  the effect through `eligibleByTargetFlags[slowable]` first (backlog §25).
  **Stale, corrected at plan-aura-drawbacks.md C2:** `applySlowAura` already
  routes through `eligibleByTargetFlags[slowable]`, so a mob's slow honours the
  same faction and hostility rules as its damage and spares its own side. And
  players CAN be slowed (and stunned) since C2; see "Crowd control on players"
  in §2. The first mob slow aura is the spider web's (`SpiderWebAura`).

---

## 1b. New prop (circle or rectangle)

Props are static world objects from the authored zone (no HP, no gameplay
behavior — movement blockers + visuals). One JSON per type in `api/props/`:

```json
{ "name": "Rock",  "entityType": "Stone", "sprite": "stone.png", "body": { "radius": 0.5 } }
{ "name": "House", "entityType": "House", "sprite": "house.svg", "body": { "width": 4, "height": 3 } }
```

- **Body is exactly one form** (validated at boot): a circle (`radius`) or an
  axis-aligned rectangle (`width` + `height`, C1 rect-prop lift —
  `phy.SolidAABB` pushes players AND mobs out, and mob steering paths around
  it). **Rect bodies never rotate** — a zone prop's `rotation` is ignored for
  them (it isn't applied server-side for circles either, yet).
- `entityType` picks the sprite **on the wire** — it's the only thing a prop
  instance sends, so it's what a client build resolves back to art. `sprite`
  names the actual art file (bare filename, relative to
  `frontend/src/features/game-objects/assets/resources/`) — required,
  boot-fails if empty.
- **Reusing an existing entityType is pure JSON** — drop a new `api/props/*.json`
  file naming an entityType that already has a render class (the scaffold
  Tree/Rock way) and nothing else changes; no client code, no `gameObjectClasses`
  edit.
- **A genuinely new entityType** (art nothing existing prop uses) is: append it
  at the **end** of `server.fbs`'s `EntityType` → `cd api/schema && ./make.sh`
  → drop the SVG/PNG in `assets/resources/` → name it in the new prop's
  `sprite` → **one line** in `gameObjectClasses`
  (`GameStateMessage.ts`) pointing at `Props.genericPropClasses.<EntityType>`.
  That's it for a prop with no special behavior — `Props.ts`'s generic
  `SimpleProp` class discovers the def (via `require.context` over
  `api/props/`) and derives everything else: the render class, the preload
  call, and the `maxSize` it rasterises at (`body units × 120`, the same
  px/unit the WARP cheat uses). **No `Resources.ts` class to write.**
- A prop needing actual behavior beyond drawing its sprite (today only
  `PropPlaceholder`, drawn procedurally) gets a hand-written class extending
  `Resource` in `Props.ts`, added to its `BESPOKE_ENTITY_TYPES` exclusion set,
  and its own `gameObjectClasses` line — the generic path is additive, never a
  ceiling. (`Resources.ts` and its Tree/Stone classes are gone since
  `plan-prop-draw-order.md` P2.)
- The wire carries a single size scalar (max half-extent for rects); a
  non-square rect prop's aspect comes from its own `body` in `api/props/`,
  read at build time — no schema change needed to retune it.
- ⭐ **`blocksMovement` is a fact about the TYPE, and absent means `true`.** A
  prop is solid unless its definition says otherwise, so none of the shipped
  props author the key at all. A decorative type — a flowerbed, a rug, a fallen
  leaf pile — authors `"blocksMovement": false` once, for every placement there
  will ever be.
  - ⛔ **A `crossesPaths` type MUST author `"blocksMovement": false`**, and the
    boot refuses it otherwise. A bridge that blocks is a bridge you cannot
    cross: it clears the water under its deck and then walls that same deck with
    its own body.
- ⭐ **`lightFraction` makes a prop type a STATIC LIGHT** (absent = no light): every
  placement lights that fraction of the campfire's light radius, so it follows the
  campfire when that is retuned. `Torch` authors `0.3`. The client punches the hole
  in the darkness from it and the server maps that pocket from the same key
  (`plan-map-fog-darkness.md` C1); negative refuses the boot. [PLACEHOLDER] values.
- ⭐ **`roof` makes a prop type a ROOF** (`plan-roof-props.md`; absent = not a roof):
  `"roof": {}` or `"roof": {"revealAlpha": 0.25}`. While the local player stands
  under one, it fades to `revealAlpha` (absent = `0`, fully hidden), together with
  every roof piece touching it, so a building of several pieces opens whole. Only
  the local player's view changes; everyone else still sees the roof.
  - ⛔ A roof MUST author `"blocksMovement": false` (you have to get under it), and
    `revealAlpha` must be within `[0, 1]`; the boot refuses either otherwise.
  - ⛔ Two types sharing an `entityType` must agree on `roof` (the client knows a
    prop only by its entityType); `PropPlaceholder` types are exempt.
  - The roof is only the lid. The walls are separate: solid props or a
    `structures` polygon, leaving a doorway gap.
- ⚑ **A prop type carries NO draw layer.** There is no `underfoot` key on a
  definition any more (`plan-prop-draw-order.md` P3, D4): where a prop draws is
  where its PLACEMENT sits (below), and a definition still authoring
  `underfoot` refuses the boot by name.
- ⚑ **Areas** (`plan-prop-draw-order.md` P4): a zone may also carry
  `areas: [{id, …}]`, each entry holding any subset of the zone's object arrays
  (`props` in the same four-array shape) and nothing else. Loaders flatten them
  away (zone level first, then each area in file order; props by layer first),
  so a placement behaves the same wherever it is grouped. `id` must be one of
  `api/areas/areas.json` (P4b, D15: a lowercase slug, never an array name,
  unique in the zone), or the boot refuses. A new area is one line there plus
  `node tools/tiled/generate-palette.mjs`; an id never changes once a zone
  uses it. See `manual-tiled-editor.md` §3 Areas.
- Placement: `zone.props` is an **object of four arrays, one per prop layer**
  (`plan-prop-draw-order.md` D1/D3), each entry `type`, `x`, `y`, `rotation`,
  optional `blocksMovement` / `scale`. In Tiled these are the four sub-layers
  of the `props` group; the in-game zone editor puts a new placement in
  `default`.

  | Layer | Draws | Usually holds |
  | --- | --- | --- |
  | `canopy` | over everything below | tree crowns |
  | `buildings` | over `default` | houses, walls, gates, a cave mouth, a wall-mounted torch |
  | `default` | over characters | everything else: crates, carts, rocks, stumps, torches |
  | `underfoot` | **under** every character and mob | bridges, rugs, debris, a dock |

  - A higher layer always draws over a lower one; inside a layer, the later
    entry draws on top (Tiled's Raise/Lower). The type table is a convention,
    not a rule: any prop may sit in any layer, and `underfoot` changes ONLY the
    draw order — a blocking prop there still blocks.
  - ⛔ **A `crossesPaths` placement MUST sit in `underfoot`**, and the boot (and
    the Tiled save) refuses it otherwise: a deck you walk across has to draw
    below the character on it.
  - ⛔ **A `roof` placement must NOT sit in `underfoot`, nor override
    `blocksMovement` to `true`**; the boot refuses both. Roofs go in `buildings`.
  - ⚑ The order is SPAWN order (layer, then file order), so a reorder shows only
    after a server restart, like any zone edit.
  - ⚑ The placement `blocksMovement` is a **tri-state OVERRIDE**: absent inherits the type.
    That is what makes re-typing a prop move every placement of it — the same
    property `scale` has by being a multiplier. Author it only where one
    particular rock really is different from every other rock.
  - Rect props draw and hit-test as rectangles in the zone editor.
- **Every new `api/props/*.json` file needs the Tiled palette regenerated**,
  regardless of whether the entityType is new or reused: `node
  tools/tiled/generate-palette.mjs` (`docs/manual-tiled-editor.md` §6), then
  `bash tools/tiled/verify.sh`. It reads each prop's `sprite` field directly —
  a missing `sprite` boot-fails server-side long before this script could run
  against it.

## 1c. NPC sprite & size

⚑ **Rewritten for the actor merge (entity-model chunk 3a).** There is no such
thing as an NPC type any more. **An NPC is an ordinary mob definition carrying
an `interaction` block**, placed as an ordinary `zone.spawns` entry. The
`model/npc` package, the `zone.npcs` array and the zone editor's NPC mode are
all **deleted** — if you find a doc telling you to author `zone.npcs`, it is
stale and the JSON will hard-fail at boot.

So authoring an NPC is §1a (a new mob) plus an `interaction` block. What is
specific to the talking half:

- **Sprite binding.** Same as any mob: `"entityType"` on the **mob**
  definition, validated against the `EntityType` enum at load. Since NPCs now
  ride the **Mob** wire path, the sprite class lives in `Mobs.ts`, not
  `Resources.ts`. Omit it and you get the name-based fallback; author
  `"entityType": "NpcPlaceholder"` for the deliberate missing-art marker.
- **Collision and draw order** (plan-vertical-slice.md F55). A talking person
  or animal authors `collisionLayer` **96** (Viewport 32 + MobStatic 64):
  players walk through it, mobs steer around it, and its class sits on
  `layers.mobs.npcs`, over the player. A talking object (sign, stone, remains,
  door, chest) and a boss author **97** (+ PlayerStatic 1) and draw under the
  player (`layers.mobs.fixtures`). `NpcPlaceholder` always draws under: hostile
  species share it. Pins: `talker_collision_content_test.go` (a new object type
  needs a row there) and `Mobs.layers.test.ts`.
- **Visual size.** NPCs are the one actor kind that sizes from the **wire**
  rather than from `GraphicsConfig` — `body.radius` is both the sensor and the
  drawn size. (`Mob.radius` had been in the schema unwritten since the project
  began; 3a's one-NPC pilot is what found it.)
- **Health bars.** NPCs get them, accepted deliberately (D3). Nameplates and
  tier frames are gated off for free.
- **Talk range.** `interaction.range` (all 14 currently author `2.0`
  **[PLACEHOLDER]**). The sensor is `max(body.aggroRadius, interaction.range)`;
  a conversant with neither hard-fails at boot. Range is enforced continuously —
  walking out of it **tears down** an open conversation.
- **The conversation itself** is a tree of `nodes`, each with `lines` and
  `options`; an option either `grants` something or navigates via `next`. See
  `api/mobs/emberkeeper.json` for the fullest authored example (a teaching list
  plus a directions branch) and `api/mobs/town-crier.json` for the only
  `ambient` lines in the game.
- **Unknown keys are rejected at boot** (as of the R1 hygiene pass) — a typo
  fails by name rather than silently dropping the line you wrote.
- **New art.** The usual 5-file path: enum append → regen → SVG → a **Mob**
  render class (`Mobs.ts`) → `gameObjectClasses` slot, plus its `Graphics.ts`
  `npcs:` entry. Follow the portrait style checklist in §4.

## 2. New ability (aura / passive / cooldown)

⭐ **A player ability can now be authored in the content editor's Skills tab**
(`node tools/content-editor/server.mjs`, spell builder C4): "+ New" writes
`api/skills/<kebab-name>.json`, the form offers only what the loader accepts
(its field lists are generated from Go's own tables), the icon and `spawnMob`
values are picked from the real sets, the look (`visual`, the Visuals section
below) is built from the same generated tables, the save is validated by the
real loader through `aurad -validate`, and the post-save checklist names the
registry pin and the other bookkeeping below. Hand-authoring the JSON is still perfectly
fine, and everything in this section is what the tab writes.

If it composes an **already-supported effect type**, this is mostly JSON with no
wire changes — skills ride the existing spellbook stream. A **brand-new effect
type** is Go work (payload struct + `effectKeys` allowlist + validator in
`backend/pkg/aura/skills/definition.go`, plus a dispatch case in
`backend/pkg/aura/sys/skills.go`) **and two hand-synced frontend edits** — the
params interface in `frontend/src/client-data/Skills.ts` and a case in
`SkillTooltip.ts`. Without them the skill works and its tooltip renders a bare
`(your_type)` with a console warning; the warning is the tripwire, not a build
error. If the type also puts a buff on an entity, it needs a pip decision in
`applied_effects.go` (compile-enforced) and a matching entry in `EffectPips.ts`.

Existing effect `type`s to compose (the authoritative list is `effectTypeMap` in
`backend/pkg/aura/skills/definition.go`, 41 since plan-effect-types-round-2.md
C6 added `stealth`):
`damage_aura`, `instant_damage`, `heal_aura`, `self_heal`, `hot_aura`,
`instant_hot`, `dot_aura`, `instant_dot`, `shield_aura`, `instant_shield`,
`slow_aura`, `resist_aura`, `resist_passive`, `instant_resist`,
`stat_multiplier`, `light_aura`, `taunt`, `detaunt`, `spawn`,
`spawn_at_anchor`, `recall`, `revive`, `dash`, `tick_rate`, `calm`, `charm`,
`stun`, `speed_aura`, `speed_burst`, `lifesteal_burst`, `retaliate_slow`,
`retaliate_damage`, `retaliate_burst`, `projectile`, `instant_slow`,
`stat_aura`, `instant_stat`, `charge`, `empower`, `fear`, `stealth`.

⚑ This list had drifted: `retaliate_slow` and `stun` were missing since their
own chunks (recorded at effect-types C2), and `retaliate_damage` /
`retaliate_burst` never arrived either. All five are added here with
`instant_resist` (2026-08-17). The count is the count of `effectTypeMap`
entries, so re-derive it rather than incrementing it.

Each type has its **own allowlist of legal fields** (`effectKeys`), enforced at
load: an unknown or renamed key hard-fails the boot naming the field and its
replacement, rather than silently reading as zero. Authoring against the wrong
type is therefore a boot error, not a mystery in play.

### Which category consumes which types (limit-test pass, 2026-08-18)

⚑ **Category-vs-type pairing is validated NOWHERE.** The parser accepts any
effect type on any category; whether it *does* anything is decided by three
separate dispatch sites, and an effect authored on the wrong category is a
**silent no-op** (the cooldown switch has no default arm, the passive fold
ignores unknown types, the aura switch likewise). The authoritative lists are
the dispatch sites themselves:

- **`active_aura`** (`sys.applyAuraEffect`): `damage_aura`, `heal_aura`,
  `dot_aura`, `hot_aura`, `shield_aura`, `slow_aura`, `resist_aura`,
  `speed_aura`, `stat_aura` - plus `light_aura`, which never ticks (rendering-only, streams
  as the wire `light_radius`), and `stat_multiplier`, which never ticks either:
  it is the **while-active self modifier** below (`recomputeDerived`, since
  plan-aura-drawbacks.md C1).
- **`cooldown`** (`sys.fireCooldown`): `instant_damage`, `instant_dot`,
  `instant_hot`, `instant_shield`, `instant_resist`, `self_heal`, `spawn`,
  `spawn_at_anchor`, `projectile`, `taunt`, `detaunt`, `calm`, `stun`, `charm`,
  `dash`, `tick_rate`, `speed_burst`, `lifesteal_burst`, `retaliate_burst`,
  `recall`, `revive`, `instant_slow`, `instant_stat`, `charge`, `empower`,
  `fear`, `stealth`.
- **`passive`** (`SkillComponent.recomputeDerived`): `stat_multiplier` (closed
  seven-stat vocabulary: `movementSpeed`, `maxHealth`, `damageReduction`,
  `critChance`, `damageDealt`, `costReduction`, `threat`), `resist_passive`,
  `retaliate_slow`, `retaliate_damage` - plus `light_aura` (the Torch pattern;
  light is read per equipped skill, so passives glow too). Passives have no
  cadence and no fire: a `costFractionOfMax` on a passive effect parses but can
  never charge (pinned by `TestNoCostOnAnEffectThatCanNeverBeCharged`).

⚑ Since 2026-09-12 the pairing IS validated: the loader refuses any type on a
category `effectCategories` (`skills/definition.go`) does not list, and the
editor's picker reads the same table from `api/skill-vocabulary.json`. The
paragraph above describes why the table exists; the lists above are what it says.

#### While active: `stat_multiplier` on an aura (plan-aura-drawbacks.md C1)

A `stat_multiplier` on an `active_aura` folds into the caster's derived stats
**while that aura is the active one**, beside the passives, and drops out the
instant the aura is switched off, switched to another slot, unequipped or
replaced (`SetActiveAura` and the aura equip/unequip recompute). An equipped
aura that is not switched on costs nothing. Both signs are legal: a negative
bonus is a **drawback** that offsets a stronger aura (a slower walk, a smaller
pool, more damage taken, dearer costs), a positive one is a stance bonus.
Balance is content judgement; the loader only bounds the degenerate values,
at **every level** from 1 to `maxLevel` [PLACEHOLDER bounds]:

| Stat | Legal bonus on an aura | Why |
| --- | --- | --- |
| `movementSpeed`, `maxHealth` | `[-0.9, +1]` | -1 would be a stun or a dead pool through the back door |
| `damageReduction`, `costReduction` | `[-1, +1]` | damage taken and cost cap at 2x; +1 is fully mitigated / free |
| `damageDealt`, `critChance` | unbounded | no degenerate value |

The passive form keeps its old rule (any non-zero bonus loads). Things to know
before authoring one:

- **Max health clamps, with hysteresis.** A `maxHealth` drawback shrinks the
  pool at switch-on and current HP is clamped to it on the next tick (the
  player's per-tick clamp, the mob's rule). Switching off does NOT refill: HP
  stays where it is and regenerates into the restored pool.
- **Costs interact both ways.** A negative `costReduction` multiplies every
  cost (the aura's own and every cooldown's): the aura still never kills its
  caster (the never-kill floor), but a cooldown whose multiplied cost is not
  affordable is REJECTED at the press, so a doubled cost can make a cooldown
  uncastable at low HP. The other way round, every cost is a fraction of max
  HP, so a `maxHealth` drawback lowers every cost proportionally.
- **It shows on the tooltip only.** No pip, no ring change, no `visual` row.
- **Mobs share it.** A mob aura carrying a `stat_multiplier` re-prices that
  mob (pool, speed, damage) the moment it switches on; see the `add-content`
  skill.
- The rig: `api/skills/overcharge-aura.json` (`SKILL OverchargeAura`, no
  unlock source) carries one drawback of each bounded stat.
- A `resist_aura` with `targetsSelf` and a factor above 1 (a per-tag
  self-curse) also loads, but no shipped file authors it and a census test
  (`cmd/aurad/self_curse_content_test.go`) makes the first one a decision.

**Living reference content:** the three cheat-only kitchen-sink skills author
every one of these at once (the landmine notes they used to carry in their
`_comment`s live in the gotchas list below, since the 2026-09-11 comment
ruling) -
`api/skills/omni-aura.json` (all 9 aura types, every damage rider),
`api/skills/omni-passive.json` (the full passive fold),
`api/skills/omni-strike.json` (17 cooldown types in one cast, `instant_slow`
included since plan-aura-drawbacks.md C2). `SKILL OmniAura`
/ `OmniPassive` / `OmniStrike`; no unlock source, ever.

### The `_comment` field: authoring notes, not a session ledger

*(PO ruling 2026-09-11, during the spell builder C1 look: the shipped
comments had grown into chunk retrospectives, 832 characters at the median,
unreadable as content.)* A skill file's `_comment` is read by the next
person who opens the file, in the content editor or an IDE. It answers two
questions and nothing else:

1. **What is this skill**, in one or two sentences an author can check
   against the fields below it (which effect does what, to whom, how often).
2. **Which values are placeholder** (usually "all values placeholder").

Plus, only when a number in THIS file depends on something non-obvious,
**at most one landmine sentence** with a pointer to the doc that holds the
reasoning (ThrowBomb's `ttlTicks = armTicks + 1`, SummonCompanion's
cooldown-at-least-the-TTL convention).

Banned in a `_comment`: dates, commit hashes, session or chunk names, "PO
ruled", the ⚑ ⭐ ⛔ glyphs, ALL-CAPS emphasis, em dashes, any history of how
the numbers got there, and **where the skill is obtained** ("cheat-only",
"dropped by wolves", "milestone at 5"): placement lives in the mob, milestone
and recipe files and goes stale here (the rewrite pass found two such claims
already wrong). That record belongs in the plan doc's ledger; a
content file is not where a session writes its memoirs. Keep it under ~400
characters, and write it in English like every other field (the repo's base
language, `README.md` "Base language"; German belongs to localization only). `_comment` is also not `description`: that field is the
player-facing tooltip line, this one is for authors.

The loader ignores the field; nothing reads it but people.

Multi-effect gotchas the limit-test pass hit, beyond the ordering rule below:

- ⚑ **`recall` and `revive` gate the WHOLE cast.** `activationPrecondition`
  rejects the entire activation when any effect's requirement is unmet (recall:
  bound campfire anchor; revive: corpse in range) - nothing fires, including
  the other 15 effects. A multi-effect skill containing either only ever works
  when the precondition holds; that is why OmniStrike excludes both.
- ⚑ **`targetFactions` scopes the ENTIRE skill, not just calm/charm.** The two
  faction-scoped types force the skill to author the allowlist, but the
  resolved mask is stamped onto EVERY effect and checked in the shared
  eligibility predicate. A skill with ally-targeted effects must therefore
  include `"aligned"` (the player faction, resolvable by name) or those effects
  silently reach nobody.
- ⚑ **A new player `tick_rate` is guardrail-frozen in BOTH directions.** A
  second haste (factor < 1) is modeled STACKED with Haste by
  `TestAuraCostDrainIsSurvivableAtLevelOne` (factors multiply, worst duty
  wins), re-pricing the drain bound for every shipped aura. A tick-slow
  (factor > 1) trips `TestMaintainedBuffsNeverExpireOnATargetInRange`, the
  deliberate tombstone for a real engine gap: maintained buffs (resist / slow /
  shield auras) live `interval + 1` derived at factor 1, so a slowed caster
  re-applies later than the buff lives and every such buff in the game
  flickers. Authoring either direction is a design conversation, not content.
- ⚑ **New content can shift guardrails that never mention it.** Both cases
  above fail on SHIPPED skills (Heal first), not on the new one - the guards
  derive their worst case from ALL authored content. A slow-carrying aura also
  joins the pinned census in `TestSlowAuraResponsivenessIsWithinTheRuledBound`
  (interval ≤ 40 ruled bound).
- `gateKey` and `damageTags` are mutually exclusive on one effect (a gated hit
  declares no damage type), so no single effect can author the full damage
  payload - the omni skills author `damageTags` and leave gating to the
  harvest/smash content.
- Effects resolve **sequentially in authored order** at fire time too, not just
  for cost: OmniStrike authors `detaunt` before `taunt` so the net state is
  taunted, and `dash` LAST so every query circle centers on the cast position
  (the spawned totem also lands there, not at the dash destination). `charge`
  is the opposite case: author it FIRST, and the effects after it (Charge's
  stun) query from the landing spot.
- `empower` (players only) arms the caster's NEXT cooldown with any mix of
  `empowerInstant`, `empowerFree`, `empowerCrit` and `empowerFactor` (damage
  and healing), standing for `empowerDurationTicks`. That cooldown spends it;
  a cancelled cast does not, and an empower skill's own cast never reads one.
  One empower at a time: a new one replaces the live one. A DoT never crits,
  so `empowerCrit` does nothing for a DoT-only cooldown.
- `stealth` (players only, self) hides the caster from mobs for up to
  `stealthDurationTicks` and makes every mob forget them. Any hit that moves
  HP, dealt or taken, ends it (a fully absorbed or resisted one does not), and
  that hit lands and writes threat as usual. Mobs neither acquire nor hit a
  stealthed player, auras included, and a heal from stealth writes no threat.
  A damaging aura reveals the caster on its first tick, so sneaking means
  switching to a harmless aura first. Other players still see the caster; the
  token draws translucent for everyone, the caster included.
- `charge` authors only `radius` / `radiusPerLevel`, the search distance. It
  always picks the nearest enemy (no selector, cap or target flags), moves the
  caster to touching it along dash's wall probe, and refuses the cast when no
  enemy is in range (no cost, no cooldown). Player casters only; on a mob it
  does nothing.

⚑ **The two healing types do NOT target alike, and it is not authorable.**
`heal_aura` only ever affects a **wounded** ally (`HealthRatio() < 1`, hardcoded
in `applyHealAura`); `hot_aura`, `instant_hot` and every other type affect
eligible targets regardless of health. The asymmetry is deliberate (backlog §33,
PO 2026-07-31): the gate exists because a heal aura authors a `costFractionOfMax`
per healing tick and typically `maxTargets: 1`, so a tick spent on a full-HP
target bills the caster real HP and burns its only slot. A heal-over-time
typically authors neither, so it is free to **pre-hot** — placing the buff
before the damage arrives, which is legitimate support play. (The cost used to
be a heal-only `selfDamageHP`; the numbers rewrite moved it onto the effect so
any effect type can be priced, but the reasoning is unchanged.)

Two consequences when authoring:

- **A `heal_aura` with `maxTargets: 0` still cannot top anybody off.** If you
  want "keeps the party topped up", that is a `hot_aura`.
- **A HoT on a full-health target is inert, not wasted.** `tickHotEvents` drops
  any tick healing ≤ 0 *before* participation XP, healer threat and combat
  entry, so a pre-hot generates no credit and pulls nothing until real damage
  lands.

⚑ **The ORDER of a multi-effect skill's `effects[]` array carries meaning near
the resource floor** (plan-resource-costs-feedback §3.7 — documented rather than
engineered away, PO 2026-08-01). Effects charge **sequentially within one tick**,
each pricing against the health the previous one left, and `auraEffectCost`
skips an effect the caster cannot afford (L4 — a cost may never kill its caster).
So on a nearly-dead caster **the effect authored first is the one that still
fires**, and the one authored last is the one that gets skipped. Nothing
validates or surfaces this: reordering the array is a silent balance change.

Two things keep the surface small, and neither removes it:

- **One shared beat.** Since R3/F5 every multi-effect aura authors the same
  `tickInterval` on all its effects, so they price against the same health in
  the same tick rather than drifting in and out of each other. Ordering now
  decides only *which* effect wins the last affordable charge, not which of them
  sees a stale pool.
- **The free floor.** The base damage aura is permanently free (D6) and is never
  the effect being skipped.

⇒ When authoring a multi-effect skill, put the effect the skill is *for* first.
A Warbanner that heals before it damages is a different skill at 5 % health than
one that damages before it heals.

### Mob attacks hit one target (PO ruling 2026-09-19)

A mob fights one versus one, WoW style. **Every mob attack authors
`"selector": "nearest"` and `"maxTargets"` explicitly, and the cap is 1 unless
the world itself explains more.** "Nearest" is the ruled pick (not the aggro
target): a mob may chase one player and hit the one who steps in between, which
is the intended body-block.

| Cap | Needs this in-world reason | Examples |
|---|---|---|
| 1 | none, the default | every beast (one mouth, one horn), one-weapon humanoids, a single shot (`BanditVolley`, `KoboldVolley`), `GiantVenomSpit` |
| 2 | two weapons, visible on the portrait | `BanditBlades`, `SoldierBlades` |
| 3 | a sweeping cleave | `OrcCleave`, `WarlordCleave` |
| uncapped | a PLACE or an AoE EVENT, not an attacker | `PoisonPoolAura`, `SpikeBarricadeAura`, the fire totem and fire elemental, `BombBurst`, `AngryMammothStomp` (a telegraphed ground stomp) |

An uncapped attack writes `"selector": "all"`, so every mob attack carries a
`selector` line and a forgotten cap is greppable. The loader itself still reads
an absent `maxTargets` as "everything in range" and loads it clean, so check it
in review. The rule covers damage and DoT
effects; heal and shield auras keep their own caps. It applies to mob-vs-mob
and summons as well, since it is the same effect path. A cap cuts a mob's total
output against a group, so an elite or boss meant to threaten several players
needs a lore-backed multi-target attack, not an uncapped bite.

### Crowd control on players (plan-aura-drawbacks.md C2)

Since C2 **players can be slowed and stunned** by anything hostile to them: a
mob's `slow_aura` or `instant_slow`, a mob's `stun`. Before it, every CC effect
was a mob-only target and no content could put one on a player. What content
authors should know:

- **GOD refuses both.** A GOD player is never slowed or stunned (the `takeDamage`
  short-circuit's twin), so test a CC fight with GOD off.
- **Both are combat.** A slowed or stunned player is in combat (no regen) from
  the moment it lands, even before the first hit.
- **A stun on a player** stops movement, stops the player's aura from ticking
  and freezes their cooldown timers (the mob rule). It cancels a running cast
  (a slot cast, Recall, the ascension channel) with no cooldown consumed and no
  cost paid. While stunned the player cannot press a cooldown or a utility,
  take off, or interact; the press is refused with the "Stunned" reason and the
  HUD floats "Stunned". Switching auras is still allowed (it is a state flip;
  the new aura does not tick until the stun ends). The pip is the slow pip.
- **Stuns diminish, for players AND mobs.** Successive landed stuns on one
  entity hold 100 %, 50 %, 25 % of the asked duration (floor 1 tick) and the
  fourth is refused. The ladder resets 540 ticks after the last landed stun
  ended. Both numbers are [PLACEHOLDER] constants, `StunDRImmuneAfter` and
  `StunDRResetTicks` in `backend/pkg/aura/skills/buffs.go`. A `ccImmune`
  species stays fully immune, and an immune refusal does not advance its
  ladder; a cleanse does not reset it. So a design that relies on chaining
  stuns (several players, or two stun sources on one mob) will not hold a
  target down; plan around one full stun per 18 s.
- **A fear** (`fear`, plan-effect-types-round-2.md C5) is a moving stun, both
  ways: the target runs from the caster at its own walking speed and cannot
  cast, press, take off or interact (the "Feared" reason). Damage does not
  break it; the duration does. On a player the SERVER moves them and ignores
  their movement keys. It shares the stun ladder: a stun and a fear on one
  target are steps on the SAME 100 / 50 / 25 % ladder. `ccImmune` and GOD
  refuse it. It has its own pip and a harmful tray circle.
- **Slows never diminish.** An aura re-applies its slow every interval, so a
  ladder would make a player immune to the web they stand in. The strongest
  slow wins; slows from different sources do not stack.
- **A mob may equip a player cooldown file** as it is, with no mob twin, when
  its target flags already fit (the giant spider equips `Paralyze`, the same
  file players get from it): mobs pay no cost, so the cost keys are inert on a
  mob caster. A mob's cooldown fires whenever it is ready and is consumed only
  when it selects a target, so a mob `stun` or `instant_slow` waits for someone
  in range (a stun refused by the target's door still counts as used).
- **A mob-cast spawn fires only in combat.** A mob fires a cooldown containing
  `spawn`, `spawn_at_anchor` or `projectile` only while it is in combat (it
  holds an aggro target, or was damaged recently). Placing an entity always
  "hits", so without this guard a mob would drop its summon every time the
  cooldown came up, in or out of a fight; the same rule keeps a sleeping mob
  from placing anything. A mob-cast summon fights under the caster's faction,
  binds no owner and lands on the summon ring beside the caster; its
  `ttlTicks` is its only end.

### Visuals: the `visual` key

*(`plan-skill-vfx.md` C0 + C2a + C2b + C3a + C3a-ii + C3b and `plan-natural-weapons.md`
C1 + C2, `plan-effect-types-round-2.md` C3, last amended 2026-10-07. All ten
kinds work; none is a stub any more, the eighth, `lunge`, draws nothing by
design, the ninth, `maul`, is the one authored look drawn ON the victim, and
the tenth, `rush`, is the charge's glide.)*

⭐ **Since C3b the look is authored in the content editor too**: the Skills
tab's Visuals section for a player skill, a per-skill block on the mob's page
in the Mobs tab for a mob skill (that block writes only the skill file's
`visual` key). The pickers offer only what the loader accepts and the save runs
through `aurad -validate`; hand-authoring the JSON below stays perfectly fine
and produces the same file.
Each layer row also has a "Preview" toggle that draws that layer live with the
game's own renderer (unsaved edits included), and "Show all kinds" in the
section header draws one example of every kind; both need the frontend dev
server on 2001 (`./scripts/dev-restart.sh frontend`).

⭐ **Two moments, and only one of them is yours** (PO ruling 2026-09-21,
`plan-skill-vfx.md` §12g). An **attack** is drawn from the ATTACKER, facing the
enemy, for players and mobs alike: that is what you author. A **hit** is the
round mark on the victim, and the **engine draws it automatically** on every
landed damage hit, coloured by the damage type. The old victim-anchored
`impact` kind is gone from the vocabulary; a file that still authors it
hard-fails at load. ⭐ The one exception is the natural weapon (below): a mob
fighting with its body authors a `lunge` for its attack and a `maul` for its
weapon's mark ON the victim, drawn beside the engine's mark.

A skill may carry one optional top-level `visual` block, placed immediately
before `effects` (which for a plain aura is right after `maxLevel`, and for a
cooldown after `targetFactions`). It says what the skill LOOKS like, on the
SKILL and never per effect: a skill with a damage effect and a slow effect has
one look. Mobs use the same key on their own files, so a visual on
`api/skills/mobs/wolf-bite.json` dresses every wolf.

```json
"visual": {
  "layers": [
    { "kind": "cast-pose", "on": "hit", "body": "bow", "ms": 250 },
    { "kind": "projectile", "on": "hit", "speed": 650, "body": "arrow" }
  ]
}
```

Each layer names a **kind** (what moves) and an **`on`** (the moment it
plays). The nine kinds are ENGINE code and the set is CLOSED: each one is a
renderer class with its own math, so a tenth is a plan amendment, not a
content decision. Everything else is a parameter.

| kind | plays on | its own keys | what it is |
|---|---|---|---|
| `strike` | hit, applied | `ms`, `curve` | a weapon that starts at the ATTACKER and travels into the victim |
| `wave` | fired | `ms`, `count` | rings spreading from the CASTER out to the skill's reach and fading, once per cast |
| `projectile` | hit, applied | `speed` | a body flying caster→victim at constant speed (px/s, absent = 500); every bolt is drawn 1.3× its size by an engine knob (PO 2026-09-23) |
| `beam` | hit, applied | `ms`, `width`, `curve`, `chain` | a body stretched caster→victim with an envelope |
| `cast-pose` | fired, hit, applied | `ms` | a body shown ON the caster at RELEASE, `ms` of follow-through (the bow). On `hit` it AIMS at the victim and shows only when something was hit |
| `orbit` | fired, ambient | `ms`, `count` | N bodies circling the caster |
| `emitter` | ambient, fired, hit, applied | `ms`, `count`, `motion` | particles from a point or a disc |
| `lunge` | hit, applied | `ms` | the ATTACKER's own token jabs toward the victim and snaps back; draws nothing, and still plays with the VFX density slider at `off` (below) |
| `maul` | hit, applied | `ms`, `curve` | the natural weapon's mark drawn ON the victim, screen-aligned: teeth, fangs, tusk gashes, claw rakes, a hoof (below) |
| `rush` | fired | `ms` | the CASTER's own token glides from where it stood before a server jump (a `charge`) onto where it landed; draws nothing, needs a jump that tick (else it does nothing), and plays at density `off` like the lunge |

Legal on every layer: `kind` and `on` (both required), plus `body`, `tint`
(lowercase `#rrggbb`) and `scale`. ⚑ **Except a `lunge`**, which reads only
`kind`, `on`, `ms` and `scale`: it draws nothing, so `body` and `tint` are keys
it does not read, and a key a kind does not read is a hard-fail. A `rush`
reads only `kind`, `on` and `ms`, for the same reason (its distance is the
server's jump). Every number is a **[PLACEHOLDER]** like all
the others; `ms`, `speed`, `width` and `scale` must be > 0 when authored and
`count` >= 1, and omitting one means "the kind's own default" rather than zero.
**Units are screen-space: `speed` is px per second, `width` is px** (a world
unit is 120 px; a lightning bolt is ~5, a flame pillar ~14), `ms` is
milliseconds, `scale` is a plain multiplier.

⭐ **`tint` only where the palette has no answer.** A layer's colour derives
from the skill's first damage-tagged effect (`fire`, `frost`, `nature`,
`poison`, `bleed`, `physical`), so a damaging skill authors no `tint` and gets
recoloured for free when its tags are retuned. Heals, shields, wards, summons,
portals and control cooldowns carry no damage type, so those DO author one -
and so does a debuff that wants to read as a debuff rather than as its element.
⚑ Check the effect, not the flavour: Retribution's `retaliate_burst` authors
`damageTags`, so it takes the palette's fire and needs no `tint`, while
Bloodthirst's `lifesteal_burst` carries no tags and does.

**Closed value sets, and `curve` belongs to the KIND** (C2a): a `strike` curves
`thrust` / `swing` / `overhead` (absent = `thrust`), a `maul` curves `bite` /
`pincer` / `gore` / `claw` / `kick` (absent = `bite`), a `beam` curves
`flash` (attack → peak → fade, the lightning envelope) or `extend` (extend →
retract, the flame pillar), absent = `flash`. A `wave` has no curve at all.
Borrowing another kind's word is a hard-fail naming both sets, because
a beam authoring `thrust` would otherwise load clean and draw its default
forever. `motion` is one of `swirl` / `rise` / `burst` and is the `emitter`'s
alone.

⭐ **The `strike`'s style also picks the weapon.** There is one placeholder per
style and the style chooses it: a **spear** for `thrust` (a quick straight stab
out and back), a **blade** for `swing` (the weapon pivots at the attacker and
sweeps through the victim), and a **hammer** for `overhead` (a visible wind-up
above the attacker, then down onto the victim, slow and heavy). **A `body` is optional**: without one the style's
placeholder draws, with one the named PNG is held in the hand instead, scaled
so its LENGTH equals the skill's reach. `ms` is the whole motion ([PLACEHOLDER]
today: thrust 200, swing 280, overhead 460). A `strike` is anchored at the
ATTACKER, always.

⚑ **A `strike` is a HELD weapon only.** Its old `bite` and `pincer` curves
moved to the `maul` (`plan-natural-weapons.md` C2): a file still authoring
`strike` `bite` or `strike` `pincer` hard-fails at load, and the message names
the `maul`.

⭐ **`wave` is the AoE attack that has no weapon** (2026-09-21, the mammoth
stomp). One to three rings spread from the caster out to the skill's reach and
fade. It is **`fired` only** - once per cast, never once per victim - and is
code-drawn and palette-tinted, so no artist draws one:

```json
{ "kind": "wave", "on": "fired", "ms": 500, "count": 2 }
```

`count` is the number of rings, staggered ([PLACEHOLDER] default 1, max 3).

⭐ **`lunge` is the natural weapon's attack: the mob's own body moves**
(`plan-natural-weapons.md` §3.1, PO 2026-09-27). Nothing is drawn: the
attacker's whole token (portrait, species border and tier frame) jabs a fixed
distance toward the victim and snaps back, while its health bar, aura ring and
nameplate stay where the server says the mob is. The mob never changes
position; it is purely visual.

```json
{ "kind": "lunge", "on": "hit", "ms": 220 }
```

It plays on `hit` or `applied`, and takes four keys: `kind`, `on`, `ms` (the
whole jab, out and back, [PLACEHOLDER] default 220) and `scale` (multiplies the
distance, which is the attacker's own radius × 0.8 [PLACEHOLDER] and never
reads the gap, so a long-reach bite ends short of its victim by design). No
`body`, no `tint`, no `curve`. The engine's hit mark waits for the jab's
contact moment, so the mark appears when the body gets there. One jab per
attacker at a time; a new one restarts it. ⭐ **It is readability, not
dressing**: it still plays with the VFX density slider at `off` (where every
other authored layer is hidden) and it is never evicted by the Fx budget.

⭐ **`maul` is the natural weapon's MARK on the victim** (`plan-natural-weapons.md`
§3.3, PO 2026-09-28). The lunge says who struck; the maul says with what. It is
drawn centred ON the victim and **screen-aligned** (D10): it never turns toward
the attacker, so a bite looks the same from every side. It starts when the
jab's contact moment lands, beside the engine's round mark, and like every
other authored layer it is hidden at density `off`. Its `curve` picks the
weapon, each with a code-drawn placeholder tinted by the damage type:

| curve | the mark | a `body` is | default `ms` [PLACEHOLDER] |
|---|---|---|---|
| `bite` (absent) | a row of teeth above the centre and one below, closing onto it (the PO's reference: the Pokemon "Bite") | the UPPER row seen from the front, drawn twice (`wolf-jaw`) | 180 |
| `pincer` | a fang hinged on the victim's rim at screen left and one at screen right, gaping toward the top and swinging down to meet at the centre | ONE fang, drawn twice (`spider-fang`) | 260 |
| `gore` | two tusk gashes driven in side by side on a fixed diagonal | ONE gash, drawn twice | 200 |
| `claw` | three claw rakes on a fixed diagonal, one after the other | ONE rake, drawn three times | 240 |
| `kick` | one upright hoof print punched in with a pop | the print | 180 |

It is sized to the VICTIM (its radius × `scale`), never to the reach. Keys:
the common ones (`body`, `tint`, `scale`) plus `ms` and `curve`. A natural
weapon authors the pair:

```json
{ "kind": "lunge", "on": "hit", "ms": 220 },
{ "kind": "maul", "on": "hit", "body": "wolf-jaw", "curve": "bite" }
```

The body contracts (which way up, which point is held) are in
`docs/art/skill-vfx-asset-spec.md` §4.

`chain` (bool) is the `beam`'s alone: one tick's hits of one caster and one
skill draw as a single caster→v1→v2→v3 polyline instead of a fan, each hop a
short delay after the last. ⛑ **VISUAL ONLY.** Every victim is already inside
the caster's ring and the server never reads the key; it does not add range, a
jump distance, or a target. A real chain selector would be gameplay work, and
nobody has asked for it.

The four moments:

- **`ambient`** - while this is the actor's running aura.
- **`fired`** - a cast or an aura tick went off, targets or not.
- **`hit`** - once per victim of a direct landing. A `hit` layer on an aura
  that strikes three targets draws three times in one tick; that is the
  intent, not a special case.
- **`applied`** - once per victim each time an over-time effect (`dot_aura`,
  `instant_dot`, `hot_aura`, `instant_hot`) is applied **or refreshed** on it
  (PO 2026-09-23, `plan-skill-vfx.md` §12h). It anchors exactly like `hit`
  (the victim end: a projectile or beam runs caster to victim, a cast-pose
  aims at the victim, an emitter sits on the victim); only the moment differs.
  A dot_aura refreshes every `tickInterval` while its target stays in range,
  so the look redraws at that cadence.

⭐ **An over-time effect's TICKS draw no authored layer.** A DoT tick draws the
engine's hit mark alone (and its red number), a HoT tick only its green number.
So the spit, the fireball or the ember of a DoT belongs on `applied`, never on
`hit`: on `hit` it would only ever play for the skill's direct damage. A skill
that carries both (a `damage_aura` beside a `dot_aura`) authors its direct look
on `hit` and its application look on `applied`, and the two never double-draw.
⛔ The loader refuses an `applied` layer on a skill with none of the four
over-time effects: nothing would ever be applied, so it would never draw.
`wave` and `orbit` have no victim end and take no `applied`.

⭐ **Nothing AUTHORED draws by default.** A skill with no `visual` draws no
layer at all - the old cadence-derived slash/fire lever (`hitStyle`) is gone,
and C2a deliberately shipped no engine fallback in its place (PO 2026-09-19).
⚑ **One exception since 2026-09-21, and only one:** the engine's hit mark,
which lands on every damage hit whatever the file says (below). So
**every aura and cooldown that CAN author a look authors one** (PO 2026-09-20,
C2b's batch scope), by reach and flavour.

⛔ **NEVER AUTHOR A HIT MARK. THE ENGINE DRAWS IT** (PO ruling 2026-09-21).
Every landed damage hit gets a round mark on the victim, in the damage type's
colour, without a single line of content. There is no kind for it and no way to
ask for one: the `impact` kind was removed from the vocabulary and a file that
authors it hard-fails at load. What you author is the **attack**, and the
attack always stems from the attacker.

⚑ **The corollary, and it looks like a regression until you know the rule:** a
skill whose entire look WAS the mark authors **no mark of its own**. Twelve
player skills (Blight, Ignite, Immolate, NovaBurst, Shockwave, Wildfire and
their kin) went from one layer to none in the §12g amendment and looked exactly
the same in-game; since C3a-ii (PO 2026-09-23, "every skill gets a placeholder
`visual`") each carries an ATTACK again, a bolt on `applied` or a `wave` on
`fired`, and the mark still comes from the engine. The only skills with no
`visual` at all are the nine passives that never record a landing (see the
bare-passive rule under the per-category table below).

⭐ **Every damaging MOB skill authors an attack that stems from the mob** (PO
ruling 2026-09-21, a written rule with no validator behind it - the loader will
happily accept a damaging mob skill with no `visual`, and the reviewer is what
catches it). A place or a totem is not exempt: a poison pool spits a glob, a
fire totem reaches out with a tongue of flame, a bomb's blast reaches each
victim. Pick one of five:

- **A weapon-wielder's hit is a `strike`.** A spear or a stab is `thrust`, a
  blade or a cleave is `swing`, a maul or a pick is `overhead`. The swing plus
  the number plus the engine's mark is the whole hit, the WoW model.
- **A mob that attacks with its body authors a `lunge`**, never a borrowed
  weapon `strike`: a bite, tusks, a paw swipe, a kick. It wields nothing, so
  nothing should leave it; its token jabs instead, and that is what says which
  of four wolves bit. A `thrust` or `swing` on a boar, a bear or a stag draws a
  spear or a blade the animal does not own. Beside the lunge it authors a
  **`maul`**, the weapon's mark ON the victim: `bite` for teeth, `pincer` for
  a spider's fangs, `gore` for tusks, `claw` for a paw swipe, `kick` for a
  hoof (`plan-natural-weapons.md` C2).
- **Reach at a distance is a `projectile` or a `beam`.** Volleys and spits fly
  (`projectile`, alone now - the arrival needs no layer); a tongue of flame or
  a bolt from a totem stretches (`beam`, `extend` or `flash`).
- **An AoE that comes off the ground is a `wave`** on `fired`: the stomp, and
  anything else where the whole ring should feel it at once.

**The three ambient / fired kinds, and what their numbers mean** (C2b, the
§12d.3 table). All distances are PIXELS, all durations milliseconds, and
nothing is random: a layer's particles are index-seeded, so two clients draw
the same thing.

| kind | key | meaning |
|---|---|---|
| `emitter` | `count` | `ambient`: particles ALIVE at once, a steady loop · `fired` / `hit` / `applied`: particles in the one burst. Default 8. |
| `emitter` | `ms` | ONE particle's lifetime, on every trigger. Default 900. A `fired` / `hit` / `applied` emitter lives exactly `ms`. |
| `emitter` | `motion` | `swirl` circles the anchor at ~70 % of its radius, drifting outward · `rise` starts inside the anchor's disc and drifts UP ~40 px · `burst` flies radially outward ~1.5× the anchor radius. All fade. Default `rise`. |
| `emitter` | anchor | `ambient` / `fired`: the caster · `hit` / `applied`: the victim. |
| `orbit` | `count` | bodies, evenly spaced. Default 2. |
| `orbit` | `ms` | `fired`: the layer's whole DURATION, fading in and out inside it · `ambient`: **ignored**, the layer lives as long as the aura runs, so leave it unauthored there. Default 1200. |
| `orbit` | speed | not authored: one revolution per 800 ms, radius = anchor radius + 14 px, both [PLACEHOLDER]. |
| `cast-pose` | `ms` | how long the body shows AFTER its moment (the cast, or the landing). Default 500. |
| all three | `scale` | multiplies the body size (particle radius, orbit body, pose body). |

⭐ **`cast-pose` shows at RELEASE, not during a wind-up.** FIRED is emitted when
a cast is CONSUMED (and on an aura beat), so the bow appears as the arrow
leaves and `ms` is its follow-through. Nothing draws a pre-cast pose; a cast
BAR is `plan-entity-presentation.md`'s, not this key's.

⭐ **A weapon pose belongs on `hit`, not `fired`** (PO 2026-09-20, the bow). On
`hit` the pose rotates toward the victim, never shows on a beat that hit
nobody, and a multi-target beat draws ONE pose (aimed at the first victim)
while every victim still gets its arrow. On `fired` it cannot aim (a cast names
no direction) and faces +X; and on an AURA a `fired` layer costs a FIRED event
per beat on the wire. Keep `fired` for a cooldown's pose that needs no aim.

⭐ **Two bodies means two layers.** A body list does not exist, so the heal
idiom is a pair of `emitter` / `rise` layers on one skill: a slow wide mist
(higher `scale`, longer `ms`, fewer particles) and quicker small motes
(`scale` under 1, shorter `ms`), each with its own `tint`. The same pair in
warm orange is the campfire.

⭐ **D2, enforced at load:** `ambient` is legal only on an **active aura** (it
is the only category that is ever "running"), and a **passive** may author
`hit` layers only (it is neither switched on nor cast, so its hit moments are
all it has). A **cooldown** may author `fired`, `hit` and `applied`; an
**active aura** all four. The loader hard-fails
anything else, naming the skill and the layer index, because the alternative is
a file that loads clean and draws nothing.

⚑ **Some skills are undressable, and that is the rule working.** A passive gets
the `hit` moment alone, so **a passive that never records a landing has no
moment and stays without `visual`** (PO 2026-09-23): Hardy, Tough, Strong,
Thick Hide, Keen Eye, Discipline, Antivenom, Torch (a passive `light_aura`
cannot be given the glow Lantern gets) and Frost Shield (its `retaliate_slow`
deals no damage, so no hit event is ever recorded for it). Fire Shield and
Omni Passive are the exceptions that prove it: their reflect lands a real hit
under their own skill id, so they CAN draw on `hit`. Every other skill carries
at least a placeholder `visual` (§12h, for testing).
Do not reach for `ambient` to work around this - the loader refuses it. If a
passive genuinely needs a look, the fix is a plan amendment, not a layer.

⭐ **`body` names a PNG, and the name is the whole link** (C3a, 2026-09-21,
which reversed the old "author no `body`" rule). `"body": "arrow"` draws
`arrow.png` from `frontend/src/features/skill-fx/assets/bodies/`; an absent
`body` still draws the kind's procedural placeholder, which stays a perfectly
good thing to author. **An unknown name is a hard error**: `aurad -validate`
and the boot both reject a skill naming a body the folder does not carry,
saying which skill and which layer index. There is no silent fallback in
shipped content.

**Adding a body is three steps and none of them is code:**

1. Commit the PNG into `frontend/src/features/skill-fx/assets/bodies/`.
   Lowercase, hyphens, no spaces, no underscores, transparent background.
2. Run `node tools/make-skill-fx-manifest.mjs`, which rewrites
   `api/skill-fx/bodies.json` (the server's copy of the folder listing). A Go
   test fails if the two drift, so this step is not optional.
3. `make -C backend build`, so `cp-defs` copies the new list into the embedded
   content. (Or boot with `-content ../api` and skip it, as with any other
   `api/` edit.)

⭐ **A body is drawn in FULL COLOUR and shown AS DRAWN** (PO 2026-09-21), so a
layer that resolves a body gets **no damage-type palette tint** - the palette
colours placeholders, not art. An authored `tint` still applies to either, as a
multiply, which is why the one white-art idiom works: a near-white PNG plus a
per-skill `tint` makes one drawing serve several elements. ⚑ The corollary
bites where it is least expected: putting one shared white body on a
damage-tagged skill's `projectile` or `emitter` REPLACES its element colour
with white. Check what the layer looks like today before naming a body on it.
The engine's hit mark is unaffected either way: it is never a body and always
takes the damage type's colour.

⚑ **Frame playback is not built.** `<body>_0.png`, `<body>_1.png`, … is
RESERVED naming only; the manifest lists file stems verbatim, so `sword_0.png`
would simply be a body called `sword_0`. The full artist-facing contract,
including the orientation and anchor rule per kind, is
`docs/art/skill-vfx-asset-spec.md`.

⚑ The content editor's Skills tab does NOT render `visual` until C3b. It is
hidden and preserved untouched on round trip, exactly like `legacy`, so a
hand-authored block survives a save from the tab.

### Campfire traits: the `camp` category (plan-campfire-traits.md)

A campfire trait is a skill file under `api/skills/camp/` with
`"category": "camp"`, a `campTrait` block and `"effects": []`:

```json
"campTrait": { "kind": "duration" | "heal" | "charges" | "buff", "stat": "...", "perLevel": 30 }
```

- `kind` is what the trait changes about its owner's camp; `perLevel` is in
  the kind's unit (duration: ticks of lifetime; heal: CampAura levels;
  charges: charges on the owner's cap; buff: a stat fraction). `stat` is
  only legal on a `buff` and must be `maxHealth`, `damageDealt` or
  `movementSpeed`. The loader refuses anything else, an effect on a trait,
  any `visual` layer, and a `campTrait` block on another category.
- A trait is bought with **campfire points** (one per discovered fire) at a
  flat 1 per level, starting from 0. It is never equipped.
- **Only an ascension (a stone's `unlockKey`) or a milestone may grant a
  trait** (R23): a grant is a free level 1 that no respec removes, rebuilt at
  every join from the bloodline keys and the level. The loader refuses a trait
  as a kill drop, a `teach_skill` grant (NPC teaching and quest rewards) or a
  recipe result. Reading a trait's level (a stone's `skill_level` condition, a
  recipe ingredient) works like any skill.
- `SKILL <name>` refuses a trait and `SKILL all` / WIZARD skip them: buy
  traits through the spellbook's campfire section (CT2).

### Character entries: the `character` category (plan-character-entries.md)

A character entry is a permanent mark in the spellbook: something the
character *has*, not something it casts. It is a skill file with
`"category": "character"`, `"maxLevel": 1`, `"effects": []` and an optional
`capability`:

```json
{ "id": 185, "name": "WispPowder", "category": "character", "maxLevel": 1, "capability": "fly", "effects": [] }
```

- `capability` names what the entry lets its owner do, from a closed Go list
  (`fly` today: the campfire Fly row and flight itself). The game asks "does
  this character have `fly`?", never for the entry by name, so a second entry
  carrying the same capability is legal and opens the same doors. A new
  capability is a Go change (`skills/character.go`) plus its gate.
- Discovery is its only level: it costs no skill point, no respec touches
  it, and it never goes into a slot (the server refuses). The loader refuses
  `maxLevel` other than 1, any effect, any `visual` layer, a `campTrait`
  block, and `capability` on another category.
- **Who may grant one:** a quest turn-in or NPC (`teach_skill`), an ascension
  pick (a stone's `rewards` + `api/ascension/<entry>.json`) or a milestone.
  The loader refuses one as a kill drop, a recipe result or a recipe
  ingredient. `SKILL <name>`, `SKILL all` and WIZARD grant it.
- Every capability must have a carrier (`TestContent_EveryCapabilityHasACarrier`),
  and a campfire Fly row refuses to load without one, so the lock can never
  become permanent.
- **Gating on a capability** (CE5): a dialogue node or line, an ascension
  entry or a site may author
  `{"kind": "capability", "capability": "fly"}`. It is has-only: it passes
  while any entry carrying the capability is held; there is no "lacks" form
  (put the else-branch below it, by node order), and it takes no `skill` or
  `value`. The loader resolves its lowest-id carrier, so the locked row reads
  "learn Wisp Powder" (the carrier's `skill_level` wall at level 1), and a
  capability nothing carries fails the load. A *row* that needs a capability is
  declared in Go per grant kind (`GrantKind.RequiredCapability`: `fly` today),
  never in content, so a granting row cannot forget it. ⚑ No shipped content
  gates on a capability yet; one on an ascension reward or site needs a PO
  ruling first (plan-character-entries L16).
- A new capability also needs
  `UPDATE_SKILL_VOCABULARY=1 go test -count=1 ./pkg/aura/skills/` (the
  editor's dropdown reads `capabilities` from the fixture).

### Retiring a skill: never delete the file

*(PO ruling 2026-09-18, `plan-content-editor.md` §B12 C5, which replaced the
planned registry lock with this rule.)* A skill's `id` and its level are
**persisted per character** (`game.character_spellbook`). Nothing in the game
reconciles a spellbook row against the content at load (`backlog.md` §61 is
unbuilt), so the content tree has to hold still under the rows instead. Three
rules, and they are the whole mechanism:

1. **A skill file is never deleted.** A skill nobody should obtain any more
   stays on disk and is retired by removing it from every unlock source
   instead: the mob `unlocks[]` entries, `api/milestones/`, an NPC's
   `teach_skill` row, and any recipe that produces it. It then still exists for
   the loader, for the `SKILL` cheat and for every character who already holds
   it, and for nobody else. (Check the sources with
   `tools/content-editor/skill-references.mjs`, or grep the `name` across
   `api/`.)
2. **An `id` never changes**, and because of rule 1 it is never re-minted
   either: with nothing ever leaving the disk, "highest id on disk plus one" is
   a safe new id, which is exactly how the content editor assigns one. A
   re-minted id would hand a stranger's skill to every character that held the
   old one, silently, at their next load.
3. **`maxLevel` never decreases.** Adjust the per-level numbers instead. A
   lowered cap orphans every persisted row above it, and nothing clamps them.
   The editor's confirm on a lowering save is the reminder, not a gate.

The `name` key is different: it is the internal reference key (mob unlocks,
milestones, NPC teaching, recipes, the `SKILL` cheat) and may change freely as
long as every reference moves in the same edit. The editor refuses a rename
while references exist, for that reason. `displayName` is the player-facing
label and derives from `name` when absent.

⚑ History, so the restored files are not mistaken for dead weight: seven skill
files were deleted before this rule existed and were restored 2026-09-18 (Wild
id 3, Recall id 28, and the five mob-only skills ids 101-105, whose species
are no longer in the roster). Two further deletions were renames that kept the id
(Light 6 became Lantern, TurnipPull 41 became Harvest) and needed nothing.

### Backend / data

1. **`api/skills/newskill.json`** — copy `api/skills/damage.json`:
   - `id`, `name`, `category` (`active_aura` / `passive` / `cooldown`), `maxLevel`
   - ⚑ **`name` is a KEY, not a label — `displayName` is what players read.**
     `name` is what `api/recipes/` (`ingredients[].skill`, `result`),
     `api/milestones/milestone-unlocks.json` (`skillName`), a mob's `skills[]`
     and `unlocks[]` (`skillName`), NPC teach blocks, the `SKILL <name>` cheat
     and a couple dozen Go test files all join on. The player-facing string is the
     optional `displayName` override, else derived server-side by
     CamelCase→spaces (`skills.DeriveDisplayName`) and served over
     `GET /skills` — the client reads **only** that
     (`Skills.ts` → `displayName ?? "Skill #<id>"`). Four skills author an
     override today, for the cases where the split reads badly:
     `HoldTheLine` → "Hold the Line" · `LongRangeStrike` → "Long-Range Strike"
     · `CallForAid` → "Call for Aid" · `DamageBurst` → "Damage-Burst".
   - ⇒ **Re-flavouring an ability is a one-line `displayName` edit in one
     file.** Renaming `name` instead sweeps every join site listed above. That
     path is safe — the derivation follows, and a missed reference **hard-fails
     at registry load** rather than shipping something silently inert — but it
     buys nothing a `displayName` does not. Keep `name` boring and frozen; a
     structural key like `Damage` is *supposed* to survive the flavour pass
     that renames it to something evocative on screen.
   - **`maxLevel` is drawn from a closed vocabulary: `{1, 5, 10}`**
     (plan-numbers-rewrite D2/D11, authored 2026-07-31). **10** = a
     build-defining core aura, the kind a build is named after — today Damage,
     Heal, Immolate, LongRangeStrike, Reaper plus the four combo ceilings
     (Vanguard, Spearhead, Lifewarden, Warbanner). **5** = everything
     supporting. **1** = a binary ability with nothing to scale (Recall,
     Revive, Haste, Recover).
   - ⚑ **The cap is a PRICE, not just a ceiling.** Point cost is *cap-relative*
     (D10): the first half of a skill's levels cost 1 point, the third quarter
     2, the last quarter 3 — so maxing a cap-10 skill costs **16** points and a
     cap-5 skill **7**, against a ~29-point level-30 budget. Raising a cap
     without re-deriving the `*PerLevel` slopes therefore both inflates the
     ceiling *and* re-prices the skill.
   - ⚑ **Raising a cap silently re-times every recipe that names the skill.**
     `recipe.go` only checks `level ≤ maxLevel`, so `Damage 5` stays valid when
     Damage moves to cap 10 — it just stops meaning "maxed" and starts meaning
     "half-way". Re-read `api/recipes/` after any cap change.
   - `effects[]`: one payload per effect; params follow
     `base + (level−1) × perLevel` (e.g. `damageHP` + `damageHPPerLevel`)
   - targeting is faction-relative: `targetsEnemies` / `targetsAllies`
     (+ `selector`, `maxTargets`, `tickInterval`, optional `variance`,
     `damageTags`)
2. **Pick an unlock source:**
   - **Milestone** — add to `api/milestones/milestone-unlocks.json`.
     (Moved out of `backend/pkg/aura/skills/` on 2026-07-21 — it is now ordinary
     `api/` content, covered by `-content ../api` like everything else, so a
     restart suffices and no rebuild is needed.)
   - **Kill drop** — add `{skillName, chance}` to a mob's `unlocks[]`.
   - **Combination** — add `api/recipes/newcombo.json`
     (`result` + `ingredients[]` by name+level; curated/secret/backend-only).
3. **Build:** `make -C backend build`, or `-content ../api` + restart.

### Frontend — nothing to do

**Retired 2026-07-21 (UI-polish chunk 1, `ae51d8b5`).** This step used to be two
hand-synced edits; both are gone:

- ~~`Skills.ts` `SkillNames` / `SkillMaxLevels` / `SkillCategories`~~ — the client
  now fetches the server's **parsed** registry once at startup over
  `GET /skills`, so name, maxLevel, category *and* the full effect numbers for
  tooltips stay correct through every retune and every `-content` iteration.
  The name it renders is the catalog's `displayName` — the authored override if
  present, else CamelCase→spaces off `name` (see the `displayName` note under
  "Backend / data" above). There is no client-side name table to touch.
- ~~`*_SKILL_ID` ring-style constants + `Character.setActiveSkill`~~ — **retired
  2026-07-21 (`e8b67289`)**: the aura ring is category-driven off the wire
  (`aura_category`, derived server-side from `EffectDef.Type`) and drawn by the
  shared `AuraRingStack`. All eight constants are deleted.

If a skill renders as `Skill #<id>`, the catalog fetch failed — that is a
connectivity/CORS symptom, not a missing frontend entry.

> No `.fbs` / FlatBuffers regen is needed for new skills, and no frontend edit
> at all. A new ability is **pure JSON + restart**.

### Authored key → catalog path (two vocabularies for the same data)

What you author is **not** what `GET /skills` serves, and both halves are
deliberate: content JSON is **flat and prefixed** (`damageHP`, `resistTags`) so
an effect is one readable block; the catalog is **nested** (`damage.hp`,
`resist.tags`) so the payload matching `type` is the only non-nil one. The cost
is that a key you see in devtools cannot be grepped back to the file you author
— hence this table (backlog §27.3.4).

**The general rule:** the type prefix moves into the payload name and drops off
the key. `damageHP` → `damage.hp`. `PerLevel` suffixes always survive intact.

**Flat keys that stay flat** (they live on `EffectDef` itself, not in a
payload): `radius`, `radiusPerLevel`, `tickInterval`, `tickIntervalPerLevel`,
`selector`, `maxTargets`, `maxTargetsPerLevel`, `targetsEnemies`,
`targetsAllies`, `targetsStructures`.

| Authored (content JSON) | Served (`GET /skills`) | Effect types |
|---|---|---|
| `damageHP` / `damageHPPerLevel` | `damage.hp` / `damage.hpPerLevel` | damage_aura, instant_damage |
| `damageTags` | `damage.tags` | ⚑ also `dot.tags` on the dot types. **Closed vocabulary** (D4): `physical` `fire` `frost` `nature` `poison` `bleed` — anything else hard-fails |
| `gateKey` (string) | `damage.gateKey` | ⚑ the lock-and-key mechanism, **not** a damage type. Closed vocabulary: `harvest` `smash`. Mutually exclusive with `damageTags` — a gated hit declares no type |
| `variance` | `<payload>.variance` | damage / dot / heal / hot / selfHeal |
| `structureDamageFraction` | `damage.structureDamageFraction` | damage_aura, instant_damage |
| `executeBelowFraction`, `executeBonusFactor`, `berserkerMaxBonusFactor`, `critChance`, `critChancePerLevel`, `critFactor`, `lifestealFraction` | `damage.<same name>` | damage_aura, instant_damage |
| `damageHP` / `damageHPPerLevel` | `dot.hp` / `dot.hpPerLevel` | ⚑ dot_aura, instant_dot — **same authored key, different path** |
| `dotTicks` / `dotTickInterval` | `dot.tickCount` / `dot.interval` | dot_aura, instant_dot |
| `healHP` / `healHPPerLevel` | `heal.hp` / `heal.hpPerLevel` | heal_aura |
| `healHP` / `healHPPerLevel` | `selfHeal.healHp` / `selfHeal.healHpPerLevel` | ⚑ self_heal — the payload keeps the `heal` prefix here |
| `healHP` / `healHPPerLevel` | `hot.hp` / `hot.hpPerLevel` | hot_aura, instant_hot |
| `healFractionOfMax` / `…PerLevel` | `heal.fractionOfMax` / `selfHeal.fractionOfMax` | heal_aura / self_heal |
| `costFractionOfMax` / `…PerLevel` | `costFractionOfMax` / `costFractionOfMaxPerLevel` | ⚑ the ONE key that is not inside a payload — it sits on the effect itself and is valid on **every** effect type, so it is checked outside `effectKeys` |
| `hotTicks` / `hotTickInterval` | `hot.tickCount` / `hot.interval` | hot_aura, instant_hot |
| `shieldHP` / `shieldHPPerLevel` | `shield.hp` / `shield.hpPerLevel` | shield_aura, instant_shield |
| `shieldDurationTicks` | `shield.durationTicks` | instant_shield only |
| `slowFraction` / `slowFractionPerLevel` | `slow.fraction` / `slow.fractionPerLevel` | slow_aura, instant_slow. The loader wants the fraction in (0, 1] at every level 1..maxLevel on both (1 roots the target). ⚑ On `retaliate_slow` the same two keys land in the `retaliate` payload instead |
| `slowDurationTicks` / `slowDurationTicksPerLevel` | `slow.durationTicks` / `slow.durationTicksPerLevel` | instant_slow only (the `resistDurationTicks` twin; the aura form derives its lifetime from the cadence, interval + 1). At least 1 at every level; the buff lives the authored ticks + 1. ⚑ `retaliate_slow` authors the same keys into its `retaliate` payload |
| `resistTags` / `resistFactor` / `resistFactorPerLevel` | `resist.tags` / `resist.factor` / `resist.factorPerLevel` | resist_aura, resist_passive, instant_resist. ⚑ `resistTags` is NOT the closed damage vocabulary: it also accepts the reserved wildcard `"*"`, which covers every hit tag (factor 0 with it = invulnerability). A wildcard must be the ONLY entry - mixed with named tags it would apply twice to those tags, and that hard-fails |
| `resistDurationTicks` | `resist.durationTicks` | instant_resist only (the `shieldDurationTicks` twin; the aura form derives its lifetime from the cadence) |
| `buffLifetimeMatchesInterval` | `resist.buffLifetimeMatchesInterval` | ⚑ resist_aura only, and it is a PRICING lever, not a duration knob: it drops the standard interval + 1 buff lifetime so every application at base cadence is fresh work and is charged (plan-effect-types.md D7). Default false = the shipped behaviour |
| `stat` / `statBonus` / `statBonusPerLevel` | `stat.name` / `stat.bonus` / `stat.bonusPerLevel` | stat_multiplier, stat_aura, instant_stat. On the two "on others" types only `damageDealt`, `damageReduction`, `critChance` and `threat` load; the bonus may be either sign (the sign picks buff or debuff) but never 0 at any level, and `damageReduction` stays in [-1, 1] (plan-effect-types-round-2.md C1) |
| `statDurationTicks` | `stat.durationTicks` | instant_stat only (the `resistDurationTicks` twin; the aura form derives its lifetime from the cadence + 1) |
| `targetsSelf` | `<payload>.targetsSelf` | ⚑ resist / shield / hot — inside the payload, unlike the other target flags (also speed_burst, stat, and `retaliateBurst` since effect-types-round-2 C2) |
| `spawnMob` / `ttlTicks` / `ttlTicksPerLevel` / `powerPerOwnerLevel` / `requiresAnchor` / `follows` | `spawn.mobName` / `spawn.ttlTicks` / … | ⚑ spawn AND spawn_at_anchor share the `spawn` payload, but NOT the key row. `spawn` takes all six: `requiresAnchor` is its OPT-IN campfire gate (the portal's destination is the caster's fire, while FireTotem must keep casting unbound), and ⭐ `follows: true` is what makes the summon a PET (plan-summon-follows.md D1) - it trails its caster and takes its fights, and any mob in the picker qualifies, because nothing on the MOB grants or withholds the permission (C2 retired the `follower` role that once did). `follows` is on the `spawn` row ALONE: a portal is a door, a bomb is a bomb, so authoring it on `spawn_at_anchor` or `projectile` hard-fails. `spawn_at_anchor` takes only the first three - it places its summon AT the anchor, so the gate is inherent to the TYPE and authoring `requiresAnchor` (either value) hard-fails, as does `powerPerOwnerLevel` (nothing placed at a campfire fights). Its placement is a 2.5 u ring around the fire that never overlaps a bind circle (`sys.anchorSpawnOffset`, plan-portal-spells.md D8). ⚑ **`ttlTicks` is not the only end**: every OWNED summon - pet, totem, portal, thrown bomb - expires the moment its owner leaves the world, whether they die, disconnect or take a flight (plan-summon-follows.md C3, PO 2026-09-13: one rule, so nothing a player placed outlives them) |
| `threatMargin` | `threat.margin` | taunt (detaunt ignores it) |
| `reviveHealthFraction` | `revive.healthFraction` | revive |
| `dashDistance` / `dashDistancePerLevel` | `dash.distance` / `dash.distancePerLevel` | dash |
| `tickRateFactor` / `tickRateDurationTicks` | `tickRate.factor` / `tickRate.durationTicks` | tick_rate |
| `speedFactor` / `speedDurationTicks` (+`PerLevel`) | `speed.factor` / `speed.durationTicks` | ⚑ speed_burst — the payload is `speed`, not `speedBurst`. `speed_aura` shares `speedFactor`/`speedFactorPerLevel` but takes NO duration keys (its lifetime is the cadence, interval + 1) and its factor must be > 1 (slow_aura owns the other direction). ⚑ A speed_burst must author `targetsSelf: true` and/or `targetsAllies: true` (neither = a cast that reaches nobody, hard-fail), and radius is required exactly when `targetsAllies` is (effect-types C4) |
| `lifestealFraction` / `lifestealDurationTicks` (+`PerLevel`) | `lifesteal.fraction` / `lifesteal.durationTicks` | ⚑ lifesteal_burst — `lifestealFraction` is **shared with the damage payload**; on `damage_aura` / `instant_damage` it is a permanent rider on that effect and lands at `damage.lifestealFraction` instead |
| `reflectFraction` / `reflectDurationTicks` (+`PerLevel`) | `retaliateBurst.fraction` / `retaliateBurst.durationTicks` | ⚑ retaliate_burst. Since effect-types-round-2 C2 it takes the speed_burst rule: author `targetsSelf: true` and/or `targetsAllies: true` (neither is a hard-fail), and radius is required exactly when `targetsAllies` is; `selector` / `maxTargets` pick the allies. Never `targetsEnemies`. A mob can wear it too, and a reflected hit never sets off another reflect |
| `calmTicks` / `calmTicksPerLevel` | `calm.durationTicks` / `calm.durationTicksPerLevel` | calm |
| `charmTicks` / `charmTicksPerLevel` | `charm.durationTicks` / `charm.durationTicksPerLevel` | charm |

**Skill level, not effect level:** `targetFactions` keeps its key but **changes
its values** — you author faction *identifiers* (`["wildlife_prey"]`), the
catalog serves resolved *display names* (`["Prey"]`). The bitmask those names resolve to is
server-only and is **not** served at all (`json:"-"`, backlog §27.3.6).

The authoritative lists are `effectKeys` (what each type accepts) and the
payload structs' json tags, both in `backend/pkg/aura/skills/definition.go`. If
this table and that file ever disagree, the file wins.

---

## 3. Replacing ability VFX

Three distinct VFX surfaces — **all pure frontend, no backend, no wire.**

- **Aura ring** (the visible circular field): SVG assets
  `frontend/src/features/game-objects/assets/effects/damageAura.svg` and
  `healAura.svg`, referenced in `Graphics.ts` as `character.damageAuraFile` /
  `healAuraFile`. Replace the SVG (keep the filename, or repoint the `require`).
- **Per-hit VFX** (what a landing looks like): ⭐ **the lever is the skill's
  `visual` key** (§2 "Visuals", `plan-skill-vfx.md`), not drawing code. Author
  the layers on the skill file; every skill gets its own look, for mobs too,
  and the renderer is `SkillFx` on its own layer below darkness (C2a).
  ⚑ **There is no authorable default.** The old `hitStyle` lever - one
  server-chosen byte of slash-or-fire, derived from the tick cadence - is
  **deleted end to end** by C2a (D7), and nothing replaced it: a skill with no
  `visual` draws no layer. ⭐ The one thing the engine does draw by itself is
  the **hit mark** on every landed damage hit, coloured by the damage type
  (PO 2026-09-21); it is not authorable and never was a layer.
- **Cooldown burst** (gold ring on cooldown activation): also programmatic in
  `_GameObject.ts`.

---

## 4. Replacing mob / player icons

### From the PONETI icon pack (2026-09-23)

A portrait can come from the licensed **"6000 Fantasy Icons" pack** instead of
a file in the tree (README "Icons (PONETI pack)", `THIRD_PARTY.md`): add the
PNG to `frontend/src/client-data/icons/pack-manifest.json` under a name that
describes the picture (`portrait-troll`, not `troll`), repack
(`node tools/pack-icons.mjs`, seat holder only; the atlases stay out of git
while the repo is public), then set `packIcon: '<name>'` on the entry in
`Graphics.ts` (`character` or any `mobs.<mob>`). Keep the entry's `file`: it
is the fallback on every build without the atlases, and the pack PNG never
enters the repo. The square icon is clipped to a circle at load so it sits
under the round medallion frame. A skill takes the same manifest name as
`"packIcon": "<name>"` beside its `"icon"` glyph: the HUD token draws the pack
icon where the atlases are loaded and the glyph everywhere else, so `icon`
stays required and `packIcon` is optional. `PackIcons.test.ts` pins every
`packIcon` against the manifest and every manifest entry against a user.
Only the seat holder can pick a pack icon; a new skill authored elsewhere
ships with its glyph until then.

**Mob skills and icons (plan-buff-tray.md C0, 2026-10-03).** A mob-embedded
skill (`api/skills/mobs/`) never renders a spellbook row, but since the buff
tray its timed effects draw as icon circles on the PLAYER, so the UI pass C4
rule "mob skills author no icon" is amended: a mob skill MAY author `icon`
(+ `packIcon`), and one that carries an effect type landing a timed effect on
another entity MUST (`dot_aura`, `instant_dot`, `slow_aura`, `instant_slow`,
`shield_aura`, `instant_shield`, `hot_aura`, `instant_hot`, `resist_aura`,
`instant_resist`, `speed_aura`, `calm`, `charm`, `stun`, `retaliate_slow`,
`stat_aura`, `instant_stat`; pinned by `cmd/aurad/skill_icon_content_test.go`). A self-only effect such as
the warlord's `tick_rate` frenzy stays bare. The same three steps as a player
skill: the `icon` glyph is bundled by `scripts/fetch-skill-icons.mjs` (it
walks `mobs/` too, icon optional there), the `packIcon` names a manifest entry
and the seat holder repacks, and both vitest pins read `mobs/` as well.

### Portrait style checklist (applies to every creature/humanoid icon)

The world is top-down, but creatures and humanoids are **portrait icons**, not
top-down models (GDD §10). Every new or replacement mob/NPC/player SVG must
tick all of these:

- **Circle silhouette** — the art reads as a round icon (face-in-circle or a
  bust that fills a circular footprint).
- **Front-facing portrait/bust** — the creature looks *at* the viewer, not
  down from above.
- **No directionality baked in** — nothing in the art implies a heading
  (no "pointing" pose, no top-down body axis); the sprite must read correctly
  at any movement direction.
- **Sprites are NEVER rotated at runtime** — portraits stay upright
  regardless of the entity's wire heading. Don't design art that relies on
  rotation.
- **Reference files:** `frontend/src/features/game-objects/assets/mobs/`
  `wolf.svg`, `wildboar.svg`, `bear.svg`.

Inanimate props/hazards (pools, campfires, barricades) are exempt — no
portrait applies there.

Simplest case — **drop-in file replacement, frontend only.**

- **A mob's art:** replace the SVG at the path in `Graphics.ts` `mobs.<mob>.file`
  (e.g. `assets/mobs/wolf.svg`). Keep the filename to change nothing else, or
  repoint the `require`. If proportions differ, adjust `minSize` / `maxSize` /
  `anchor` in the same entry. ⚑ **Check the entry, never the filename** — the
  name and the mob don't always match (the live Boar draws `wildboar.svg`), and
  several files are shared by more than one entity, so one swap can change four
  NPCs at once. The full map of which file serves what is `art/README.md`; the
  pipeline mechanics (bake resolution, the square-sprite rule, PNG support, the
  four-layer medallion) are `art/pipeline.md`.
- **The player avatar:** replace
  `frontend/src/features/game-objects/assets/characters/player.svg` (referenced by
  `Graphics.ts` `character.file`). There is exactly one avatar file today (the old
  variant system was removed) — a clean single point.

Webpack picks up SVG changes on rebuild / HMR.

---

## 5. Scripted encounter / boss fight (encounter controller)

An encounter is **one Go struct behind the `Encounter` interface**
(`backend/pkg/aura/encounter/`) — deliberately code-defined, not a
data/DSL format (roadmap decision F3; revisit only with many encounters + a
non-engineer author). The `encounter.System` runs every registered encounter's
lifecycle hooks each tick; everything the script *does* goes through exported
seams. **Reference implementation: `encounter/warlord.go`** (the Orc Warlord
in the live world) — copy it, don't start blank. Zero wire changes are needed unless your
encounter wants client-visible world state (bridges opening etc. — that wire
work is deliberately deferred to the first real boss).

### The moving parts

| Piece | Where | What it gives you |
|---|---|---|
| `Encounter` interface | `encounter/system.go` | `Name()`, `OnTick(s *System)`, `OnMobDeath(s *System, mobID uint64)` — the only hooks in v1; proximity/phase triggers are conditions you check inside `OnTick` |
| `System.SpawnMob(defName, pos)` | `encounter/system.go` | Scripted spawn; returns the concrete `*mob.Mob` handle; **no spawn point ⇒ never respawns** — the encounter owns any respawn via its own timers |
| `System.Ticks()` | `encounter/system.go` | The game clock, for encounter-owned timers (`respawnAt = s.Ticks() + delay`) |
| `Mob.SetInvulnerable(on)` | `model/mob/mob.go` | Conditional immunity: an immune hit is a **non-event** (no damage, no number, no threat). Hit VFX still stamps — that ring-without-numbers IS the "immune" feedback |
| `Mob.SetFleeOverride(on)` | `model/mob/mob.go` | Scripted flee at any HP. Also counts as in-combat for the leash, so the **threat table survives the whole phase**; drop the override and retention re-targets the top threat automatically — no re-engage code |
| Threat seams | `model/mob/mob.go` | `NoteThreat`, `ForceThreatToTop`, `DropThreat`, `TargetsEntity`, `ThreatSnapshot` — script-side threat manipulation (same seams Taunt/Fade use) |
| Summon-era seams | `model/mob/mob.go` | `SetFaction`, `SetTTLTicks`, `SetOwner`, `RestoreToFullHealth`, `SetSummonPower` — usable on encounter spawns too if a phase wants them. ⚑ `SetOwner` is also the **body scaling**: an owned mob stands at its owner's level, so its pool becomes `baseMaxHealth × f(ownerLevel)` — follow it with `RestoreToFullHealth()` unless the spawn is meant to start hurt (`RaiseMaxHealth` was retired with that rule, plan-entity-model.md chunk 1b) |
| `game.RegisterEncounter(e)` | `core/game.go` | Registration, called from `aurad.go` post-construction |

### Step by step

1. **Author the mobs** (`api/mobs/*.json`) — either full defs with their own
   `EntityType` (the warlord roster) or variant defs with the `entityType`
   override (§1) — own `id` (keep ids unique by hand, the registry silently
   overwrites duplicates), own stats/skills/faction. Two deliberate choices
   worth copying:
   - **No `faction` key** = built-in hostile default → the roaming wildlife
     factions ignore your arena and your arena mobs never fight each other.
   - **No `fleeBelowHealthRatio`** on the boss — flee should be *scripted*
     (the override), not autonomous, or the two will fight.
2. **Write the encounter struct** in `backend/pkg/aura/encounter/`
   (or a subpackage later, when there are many). Patterns from `warlord.go`:
   - **State is plain fields**: mob handles (`*mob.Mob`, nil = dead), per-slot
     respawn ticks, one-shot phase latches (`fled bool`), a reset tick.
     There is no timer/objective framework — deliberately (YAGNI; extract
     helpers when the second real boss repeats a pattern).
   - **First-tick spawn**: guard with a `spawned bool` in `OnTick`. The
     system runs after the MobSystem, so zone mobs already exist on tick 1.
   - **Re-derive conditions every tick, idempotently**:
     `boss.SetInvulnerable(anyGuardAlive())` needs no transition tracking —
     it's a flag write. Prefer this over "on guard death, check if last".
   - **Track deaths by ID** in `OnMobDeath`: compare against your stored
     handles' `Basic().ID()`; the hook fires for EVERY mob death in the
     world, filter for yours. Deaths are dispatched before the same tick's
     `OnTick`, so `OnTick` always sees post-death state.
   - **Windows emerge from respawn timers**: "kill all 3 within 60 s" is
     just per-slot `respawnAt` timestamps — no window bookkeeping.
   - **Own your resets**: since encounter spawns never respawn themselves,
     schedule an arena reset (`resetAt`) on boss death and clear pending
     per-slot timers when you respawn a slot, or a stale timer double-spawns.
3. **Register it** in `cmd/aurad/aurad.go` after prop
   placement, gated on the zone:
   ```go
   if zone.ID == "my-zone" {
       g.(encounter.Registrar).RegisterEncounter(encounter.NewMyBoss())
   }
   ```
   (Registration is Go-side by decision — no zone-JSON field yet.)
4. **Test it** with the `encounter/warlord_test.go` pattern: the package
   `fakeGame` + `encounterMobDef` helpers (`system_test.go`) and a `step`
   helper that replicates the MobSystem death loop
   (`m.Update(0)` false → `g.RemoveEntity` → `System.Update(0)` → `tick++`),
   hand-built `mobs.MobDefinition`s in the `fakeRegistry` (tests never
   depend on the JSON), damage via `PlayerTouches`/`MobTouches`. Same-package
   tests may read your encounter struct's fields directly.
5. **Verify in-game**: `make -C backend build`, restart, check the boot log
   (`Loaded mob definitions count=…`, your registration line), warp over
   (`WARP <x·120> <y·120>` — the cheat takes px; `SPEED [factor|off]`
   multiplies your movement for long traversals), and use the **`THREAT`
   cheat** (nearby mobs' threat tables, or `THREAT <entityID>`) to watch
   targeting/immunity through the phases in the server log.

### Gotchas

- **`SpawnMob` positions once** — `SetPosition` latches the spawn anchor +
  aggro sensor on the first call; never "correct" a position afterwards.
- **Immunity leaks, accepted v1**: attackers of an immune boss still become
  XP participants, and no threat accrues while immune (post-lift targeting
  starts from sensor acquisition). Fine for now; revisit at the real boss.
- **Clearance-check your arena** against props/spawn traffic (zone editor
  markers): pick a low-traffic pocket so wandering factions don't wander in.
- **9f is not built**: timed world-state (a bridge open for 20 min) and
  dwell-capture triggers have no machinery yet — they land with the first
  real boss (content pass), because both need wire fields.

---

### Anchors: zone-owned positions (content pass C6)

Since C6, encounter positions come from the zone's `anchors` section
(`{"name", "x", "y"}`, editor-movable — manual-zone-editor.md §5b) instead
of Go constants: resolve them at the registration site in `aurad.go`
and **panic on a missing anchor** (content bug = loud boot failure). The
`OrcWarlordEncounter` is the reference: 4 anchors in, structure tunables as
named constants at the top of `encounter/warlord.go`, all WHAT-happens logic
in Go. `System.Despawn` removes a live encounter mob (empty-arena beats);
`Mob.KillCreditNames` feeds the server-wide kill broadcast
(`System.Announce`).

## 6. New quest

Two files minimum: the quest (`api/quests/<id>.json` — the stage graph and the
diary prose) and at least one conversant's `interaction` block (the rows that
offer, advance and turn it in). A quest file deliberately does **not** know who
talks about it (`plan-quests.md` D11), so the wiring lives on the NPCs.

**Content-only.** No Go, no `.fbs`, no frontend — the vocabulary shipped with
chunks C1–C3. `make -C backend build` (or `-content ../api`) picks it up.

⭐ **Every quest authors `"level"`** (`plan-quest-giver-markers.md` C1), the
target player level, 1 or more; the loader hard-fails without it. It is what the
giver's `!` and the quest's title are tinted by, with the mob nameplate's rule
(grey / green / yellow / orange / red by its distance from the player's level).
Aim it at the level the turn-in XP is priced for (`TestContent_QuestXPBudget`): a
quest priced for L6 dire wolves is level 6. ⚑ The price is 0.3 of a level at the
quest's level, `0.3 × 300 × 1.2^(L−1)` (the L9 half-level rule cut by 0.6,
`plan-playtest-round-2.md` R19), and `TestContent_QuestXPAloneStaysBelowTheStone`
fails if the quests below 16 add up to the stone on their own.

⭐ **Quest and stage ids are slugs**: lowercase letters, digits and `-`
(`wolves-on-the-road`, `bring-it-back`), the rule region and area ids follow; the
loader and the editor refuse anything else. Both go verbatim into the dotted
text keys (`quest.<id>.<stage>.journal`), and a stage id is stored in every
character's quest progress, so renaming one after release strands a quest
mid-way for anyone standing on it.

### The stage graph

A stage is one of exactly two shapes, and the loader enforces it:

- **objective stage** — `objectives[]` (`kill` / `harvest` / `talk_to` / `reach` /
  `herd`) plus a single `next`. `herd` counts a herd animal penned while the
  stage is current (`plan-herding.md`): its species must carry `"herd": {"pen": …}`
  (below, §1), and it shares the kill/harvest counters, keyed by DEFINITION, so
  three named animals with `count` 1 each tick separately (`back-to-the-pen`). It advances by itself the moment the character's **lifetime**
  counters satisfy it.
- **dialogue stage** — neither. It waits for an authored row somewhere in the
  world.

A stage nothing advances out of is **terminal**: entering it completes the quest.
That is *derived*, never authored — `quests.CrossValidate` learns it from the
rows at boot.

⚑ **Thresholds count since stage entry** (N4/D4, `plan-feel-pass-2.md`,
reversing D3's original lifetime reading — this paragraph described the old
behavior until 2026-08-07). `"count": 8` means *kill eight more after this
stage starts*: the counters underneath stay lifetime, but entering an objective
stage snapshots them as a baseline (`quests/ledger.go`), so a veteran gets no
retroactive credit and abandoning + re-accepting starts the objectives over.
A `talk_to` target already spoken to needs a fresh talk.

⚑ **Rewards can only ride a turn-in row**, so a quest that ends on an objective
stage pays nothing. The shape every authored quest uses is
`objective stage → dialogue stage → terminal stage entered by a rewarding row`.

**The journal's objective line** (conversation-journal Q2) is composed
server-side from the current stage. An optional `tracker` string on the stage
wins over the derived line, with `{n}/{m}` substituted live from the stage's
first countable objective — it is the plural fix (`"3/8 wolves slain"` instead
of the derived `"3/8 Wolf slain"`) and the ONLY way a dialogue stage gets a
line at all (`"Return to the farmer"`), so author one on every non-terminal
dialogue stage. The loader rejects `{n}/{m}` on a stage with nothing to count.

### The rows — and the show-rule that replaced the old gating

⚑ **A quest row is shown iff its ledger op would succeed** (Q1's show-rule):
an `offer_quest` row vanishes the moment the quest is accepted, and a turn-in
row appears exactly when its edge is walkable. So **quest rows need no
`quest_at_stage` gates at all**, and since Q4 the content pattern is:

- the NPC's **root** is an ordinary unconditional greeting with rows;
- each quest sits behind **two rows** on root, an offer row and a progress
  row: the two-row shape below, THE quest shape since plan-quest-dialogue.md
  C2 (2026-10-06), and every shipped quest's shape since C3 (2026-10-07)
  except the named ones below. Grant rows author no `next`; the player stays
  on the node and the grant's `line` is spoken;
- an NPC turning in a quest that is not otherwise his (the wolves branch legs)
  puts the turn-in row directly on root.

```json
{ "text": "I've spoken to them both.",
  "grants": [
    { "kind": "advance_quest", "quest": "village-welcome",
      "fromStage": "back", "toStage": "known", "line": "..." },
    { "kind": "grant_xp", "xp": 150, "line": "..." } ] }
```

- A quest grant makes the whole option **one atomic row**, applied together —
  which is why it must sit at index 0 (the ledger op runs first and a refusal
  abandons the row; that is what stops a re-clicked turn-in paying twice) and why
  an authored `text` is required (there is no skill name to fall back on).
- `grant_xp` is legal **only** on an edge that ENDS the quest (L10): abandon
  leaves the counters standing, so anything else is a loopable faucet.
- A quest grant takes no `requiredLevel` — the stage graph is its gate.

### The two-row shape: a row that offers, a row that asks how it goes

THE quest shape (PO 2026-10-04, ruled the norm 2026-10-06, plan-quest-dialogue.md
D4/D11). `api/mobs/reinhard.json` (`giant-rats-in-the-barn`) is the worked
example. The root carries TWO rows for one quest:

- the **offer row** (`"Anything in the barn?"`) leads to the **offer node**
  (`rats`): the brief as its lines, and only the Accept row;
- the **progress row** (`"About the rats in the barn..."`) leads to the
  **progress node** (`rats_running`): the turn-in row, the per-stage answers
  and the questions.

⭐ **Neither quest node is gated.** The show-rule hides the Accept row once the
quest runs and the turn-in row until its edge is walkable, and
`pruneEmptyDestinations` then takes away the root row of whichever node presents
nothing. So: before the accept only the offer row shows; while the quest runs
only the progress row; an abandon brings the offer row back.

The rats' progress node, row by row:

```json
{ "id": "rats_running", "lines": ["The rats?"],
  "options": [
    { "text": "I killed the 8 rats.", "grants": [ "...the turn-in, unchanged..." ] },
    { "text": "I am on it.", "next": "rats_on_it" },
    { "text": "Tell me more about rats.", "next": "rats_more" } ] },
{ "id": "rats_on_it",
  "conditions": [ { "kind": "quest_at_stage", "quest": "giant-rats-in-the-barn", "stage": "clear" } ],
  "lines": ["Kill 8 of them in there, then come back to me."] },
{ "id": "rats_more",
  "conditions": [ { "kind": "quest_at_stage", "quest": "giant-rats-in-the-barn", "stage": "running" } ],
  "lines": ["They came in with the grain sacks. Big as a cat, and they bite."] }
```

- **A row for ONE stage** (`"I am on it."` during the kill stage) navigates to
  a lines-only node gated `quest_at_stage` on that stage id. ⭐ It is not
  optional: between the accept and the report stage the turn-in is hidden, so
  without a stage answer the progress node presents nothing, the prune takes
  its root row, and the giver shows NO row for the quest while the player
  works. Every converted quest carries one (`<offer node>_on_it`). Options carry no
  conditions, so the gate sits on the destination.
- **A question about the quest** is the same thing, gated `running` (the
  rats' "Tell me more about rats.").
- ⭐ **At the turn-in the progress row leaves** (D15, PO 2026-10-07): every row
  on the progress node hides itself, the node empties, and its root row goes
  with it. That is the norm, and the rats do exactly this. ⚑ It is NOT an
  engine rule: a quest with something worth asking afterwards gates that one
  question `any` of `running` / `completed` (`conditionsMode`, below), and its
  progress row then stays on root after the turn-in. Write such a question only
  where there is something to say, never to keep a row alive.
- ⚑ **Every row on the progress node must hide itself outside its band** (a
  quest row, or a `next` to a gated node). One ungated lore row there keeps the
  node alive, and its root row then shows before the accept and forever after.
- ⚑ **Do not gate the two quest nodes themselves** with `not_started` /
  `running` (D12). It reads the same on root, but the node the player stands on
  vanishes with the click, and the panel drops back to the greeting instead of
  staying on the reply.
- ⚑ **The brief lives on the offer node**, so after the accept the task is
  readable in the journal only. A one-line restatement belongs in a stage
  answer (`rats_on_it` repeats the count).
- **The named exceptions** (each a PO ruling, each exempted by name in the
  walk test): the Grandfather Knot's two quests keep their PO-passed
  gated-offer flow (D13, 2026-10-03) until he is touched again;
  `eliza-sends-me` has no brief and turns in on Reinhard's root (D17); the
  City Guard's and the Shaman's `wolves-on-the-road` turn-ins sit on root,
  since neither gave the quest (D18, the foreign turn-in rule above).

Pinned in `sys/quest_content_test.go`: the rats walk
(`TestContent_ReinhardsRatsQuestSwapsItsRootRow`,
`...AbandonBringsTheOfferBack`), and for EVERY quest
`TestContent_EveryQuestTurnsInBehindAProgressRow` (the progress row absent
before the accept, present while it runs, gone after the turn-in; no turn-in on
an entry node outside the exempt list) and
`TestContent_EveryQuestOfferRowLeavesWithTheAccept`, plus
`TestContent_TheCriersWolvesRowLastsTheHunt`. A new quest in the old one-node
shape goes red there.

### Node conditions — greetings, and hiding a spent info row

Gate nodes with `quest_at_stage` (`{"quest", "stage"}`, where `stage` is a stage
id or `not_started` / `completed` / `running` / `not_completed`; the last is
`completed`'s complement: never accepted, abandoned, or running). Options have no conditions of
their own; an option pointing at a hidden node is hidden with it. Two uses:
**state-dependent greetings** (the traveller greets differently once his quest is
done), and **hiding a row by gating its destination**.

⭐ **`running` is the whole in-progress band** — accepted, not yet finished,
across every stage, so "while this quest is running" needs no node per stage.
Its use is the rule *a row that answers a question only a RUNNING quest asks*:
the traveller's *"Where do they nest?"* leaves when the lamp quest ends
(intake round 8 item 2). ⚑ **Do NOT gate pure lore that merely sits near a
quest** — directions, road advice and backstory are content a player may want to
re-read forever, and every other info row in the cast is exactly that. ⚑ Note
`running` also hides the row *before* the quest is accepted; if you need it
readable then, the row is lore and should not be gated at all.

1. ⚑ **Conditional nodes must sit ABOVE the unconditional root** — the loader
   hard-fails otherwise (L3), because the greeting is the first node whose
   conditions pass. **Exception: a node an option navigates to**, which was never
   competing to be the greeting and is exempt. That exception is what makes the
   gated info row authorable at all: hoisting its node above the fallback would
   make it the *greeting* the moment its condition passed. *(The C4-era corollary
   — quest-state nodes hijacking the greeting, each needing a row back to `root`
   — is retired: quest nodes are unconditional now and reached by a row, so Back
   covers the way out.)*
2. ⚑ **If a row authors a `next`, it must name a node that is visible BEFORE
   the row is taken.** The destination is checked against the pre-op state, so
   pointing a row at a node gated on the state the row is about to create hides
   the row from itself. Grant rows authoring no `next` (the Q4 convention)
   sidestep this entirely.

`api/mobs/hermit.json` (offer + turn-in + follow-up question on one quest node)
and `api/mobs/lampless-traveller.json` (the same plus a conditional completed
greeting **and** the `running`-gated info row) are the worked examples; `api/quests/README.md` documents the file
format itself.

### Recording a choice, and gating one quest on another

Two engine facts you cannot see from the authoring surface. Both were confirmed
by reading the ledger (2026-08-22) and both change what is authorable.

⚑ **A terminal stage id is unreadable once the quest completes.**
`Ledger.MatchesStage` (`quests/ledger.go`) answers a bare stage id through
`ok && p.Running && lastPath == want`, and entering a terminal stage sets
`Completed` while clearing `Running`. So a `quest_at_stage` naming a terminal
stage matches **never**. The consequence is a rule: **a choice that has to stay
readable must be its own quest id.** One quest with three terminal endings
records nothing; three quests record three facts. Branch stages inside a quest
are still fine for branching that is read *while the quest runs* (the
`wolves-on-the-road` two-NPC shape), just not after it ends.

⚑ **`not_started` matches again after an abandon.** It is
`!Running && !Completed`, and abandoning clears `Running` without setting
`Completed`. So an exclusion gated on `not_started` is only sealed when the
other quest **completes**, not when it is accepted. If the exclusion has to be
permanent, make the gating quest short enough that the reversible window is one
conversation: no objective stage, accepted and turned in on the same node (the
panel re-presents every tick, so the turn-in row appears as soon as the accept
row is taken).

**A second giver, one step in.** An `offer_quest` may carry `toStage` (no
`fromStage`): the accept lands on that stage instead of the quest's first, for a
giver who hands the quest over with its first step already done (Gnome 1's
`oil-for-the-lamps`, `content-zone-2-woodland.md` §3.8). The landing stage must
exist and must not be terminal (CrossValidate). Such a quest has a mid-quest
step at another NPC, so it is exempt from the two-row turn-in walk by name.

**Gating one quest behind another** is then a node condition, not a field on the
quest file - a quest never knows who offers it (D11), and there is no
"complete quest X" objective kind:

```json
{ "id": "second_chain",
  "conditions": [
    { "kind": "quest_at_stage", "quest": "first-chain", "stage": "completed" }
  ],
  "options": [ { "text": "...", "grants": [ { "kind": "offer_quest", "quest": "second-chain" } ] } ] }
```

Several prerequisites are just several entries. The root row that navigates to
the node is hidden with it.

**AND or OR: `conditionsMode`** (plan-quest-dialogue.md C1). A condition list is
AND by default: every entry must pass. Author `"conditionsMode": "any"` beside
`conditions` and one passing entry is enough. The editor shows it as the AND/OR
select in the Conditions header and writes the key only for OR. There is no
negation and no nesting; "running or completed" is the shape it exists for (a two-row quest's question that should outlive the
turn-in, see above). Illustrative: no shipped content uses OR yet.

```json
{ "id": "lamp_more",
  "conditionsMode": "any",
  "conditions": [
    { "kind": "quest_at_stage", "quest": "the-lost-lamp", "stage": "running" },
    { "kind": "quest_at_stage", "quest": "the-lost-lamp", "stage": "completed" }
  ],
  "lines": ["..."] }
```

Only `all` and `any` are valid, and a mode with no conditions is refused at boot
(an empty list always passes, so the mode would do nothing). A locked row joins
an OR gate with "or" (`level 30 (12/30) or complete "The Lost Lamp"`). The same
key works on an ascension entry (`api/ascension/README.md`).

**Gated lines: a greeting that knows the player.** A single line can carry
its own `conditions` (and `conditionsMode`), in the same vocabulary as a node.
The line is spoken only when its gate passes; the node, its options and its
other lines stay. This is how a quest giver greets a stranger and a returning
player differently without writing its option list twice:

```json
"lines": [
  {"id": "what-do-you-want-stranger", "conditions": [
    {"kind": "quest_at_stage", "quest": "ready-for-harvest", "stage": "not_completed"},
    {"kind": "quest_at_stage", "quest": "meat-for-dinner", "stage": "not_completed"}]},
  {"id": "ah-youre-back-already-what", "conditionsMode": "any", "conditions": [
    {"kind": "quest_at_stage", "quest": "ready-for-harvest", "stage": "completed"},
    {"kind": "quest_at_stage", "quest": "meat-for-dinner", "stage": "completed"}]}
]
```

The convention (PO 2026-10-25): every quest giver's first line greets a stranger
until one of THEIR quests is completed, then a returning line takes over. List
all of the NPC's quests in both gates (`not_completed` under `all`, `completed`
under `any`). An ambient line cannot be gated (it is said to whoever stands
near). `node tools/lang/extract-english.mjs` keeps a line's gate when it moves
its text.

⚑ **Gate on `completed`, not on `not_started`, whenever the row should read as
a locked door.** `describeConditions` renders `completed` as
`complete "The Title"` and `not_started` as the unusable
`"The Title" at "not_started"`. So: a prerequisite that should be *visible and
named* gets `completed` plus `lockedWhenGated: true` on its navigation row (the
`front-ascension-stone.json` shape); an exclusion that should simply vanish gets
`not_started` and no locked row.

⚑ **Server-enforced per click, but the invariant is yours.** `applyGrant`
re-checks the destination node's conditions on every click, so a crafted message
cannot walk a gate. What no code checks is whether you authored the *full* set
of conditions on every node that needs them - a mutually exclusive set of
offers is a content pattern, and one missing condition reopens a door silently.
Pin it in `quests/content_test.go` if the exclusivity matters.

The worked design that uses all of this is `docs/plan-release-map.md` §3
(camps expressed entirely as quest content).

### Verify

`go test ./pkg/aura/quests/` (the content pins: census, cross-validation,
reachability, the XP budget), boot with the quest count in the log, and
`node .claude/skills/verify/chunkC4-quests.mjs` for the rows at the game surface.

## Known hand-sync points

These duplicate a single source of truth and must be updated together — easy to
forget:

- ~~**`EntityType` enum ↔ `gameObjectClasses` array** (positional index)~~
  **defused 2026-07-22 (`research-code-quality.md` §7.3/§7.4):** the map is now
  a `Record` keyed by the generated `entity-type.ts` enum members, so position
  no longer matters and a missing/extra entry is a **compile error** (`npm run
  typecheck`, also run in CI). What remains is the benign pair: enum member ↔
  mob JSON `name` (resolved at boot, a typo fails loudly), plus remembering to
  add the record entry — which the compiler now reminds you of.
- ~~**`Skills.ts`** `SkillNames` / `SkillMaxLevels` / `SkillCategories`~~
  **retired 2026-07-21 (UI-polish chunk 1, `ae51d8b5`):** the client fetches the
  server's parsed registry over `GET /skills`; the three maps are deleted. Mob
  nameplates got the same treatment via `GET /mobs` (`5308c312`). **Serving a
  catalog is the house answer for new frontend/backend content duplication —
  don't mirror a table.**
- ~~`Graphics.ts` `damageAuraRadiusMeters`~~ **retired 2026-07-10 (mob-depth
  chunk 3c):** mob ring size is wire-driven (`Mob.aura_radius`, 0 = aura
  gated/off) — no hand-sync remains.
- ⚑ **`tools/content-editor/` mirrors this manual's vocabulary and does NOT
  auto-discover it.** A new mob/quest/faction field, a new closed vocabulary
  (roles, tiers, damage types, gate keys, collision-layer bits, reserved
  faction names), or a new Go-side validation rule in
  `backend/pkg/aura/items/mobs/{definitions,interaction}.go`,
  `backend/pkg/aura/quests/quests.go`, or `backend/pkg/aura/factions/factions.go`
  has no effect on the editor until three things are hand-updated to match:
  `tools/content-editor/validate.mjs` (the JS port of the Go rule — a
  desync here either false-blocks valid content or, worse, silently lets
  invalid content save), the form fields in `tools/content-editor/public/app.js`
  (a field the editor doesn't render can't be authored or edited there, and a
  round-tripped save otherwise preserves it untouched, which is safe but
  invisible), and `tools/content-editor/README.md`'s scope section. The
  editor's own smoke-test discipline (a standalone script importing
  `validate.mjs` and asserting zero false positives against every real
  `api/*/*.json` file) is the way to confirm a rule port is still accurate —
  see its README.
- ⭐ **NO LONGER TRUE FOR SKILLS** (spell builder C0, 2026-09-10). The bullet
  above still holds for mobs, NPCs, quests, factions, recipes and milestones,
  but the Skills tab does not mirror anything: it renders from
  `api/skill-vocabulary.json`, a GENERATED file carrying Go's own tables (the
  per-effect-type key allowlist, the 16 top-level keys, the categories, the
  cost keys, the per-type category table, the retired-key hints), whose only
  writer is the golden test
  `UPDATE_SKILL_VOCABULARY=1 go test -count=1 ./pkg/aura/skills/` (from
  `backend/`). So a new effect key or type reaches the form with no editor
  work, but the fixture must be regenerated and committed, or the Go suite is
  red and `npm run smoke` in `tools/content-editor/` reddens on the drift too.
  A skill save then runs no JS rule port at all: it is validated by the real
  loader through `aurad -validate` (the editor's save seam).
- **Condition kinds are generated too** (plan-character-entries CE5): the
  editor's condition form and `validate.mjs` read `conditionKinds` from
  `api/interaction-vocabulary.json`, whose only writer is
  `UPDATE_INTERACTION_VOCABULARY=1 go test -count=1 ./pkg/aura/items/mobs/`
  (from `backend/`). A new kind reddens that pin until the fixture is
  regenerated; its form row and its JS validator case are still hand work.

## Quick reference: what touches the wire?

| Task | JSON | Go | `.fbs` + regen | Frontend |
|------|------|-----|----------------|----------|
| New mob (new art) | ✅ | — | ✅ | ✅ |
| Mob variant (reused art via `entityType`) | ✅ | — | — | — |
| New skill (existing effect types) | ✅ | — | — | — (served via `GET /skills`) |
| Re-flavour an ability's on-screen name | ✅ (one `displayName` line) | — | — | — |
| Rename a skill's registry `name` | ✅ (skill + every join site) | ⚠️ tests only | — | — |
| New effect *type* | ✅ | ✅ | — | ✅ |
| Scripted encounter (existing seams) | ✅ (mob defs) | ✅ (one struct + registration) | — | — |
| New quest (existing verbs) | ✅ (quest + the conversants' rows) | — | — | — (prose served via `GET /quests`) |
| Replace ability VFX | — | — | — | ✅ |
| Replace mob / player icon | — | — | — | ✅ |
