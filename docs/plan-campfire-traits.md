# Plan: Campfire traits: spend points earned at fires to grow your own camp

**Status: DESIGNED + APPROVED 2026-10-24 (one planning session, PO in chat). R1-R27
RULED (R21-R23 at CT1's start 2026-11-03, R24 a default; R25-R26 at CT2 2026-11-15; R27 at
CT3 2026-11-15), D1-D11 approved. ✅ CT1 DONE 2026-11-03, ✅ CT2 DONE 2026-11-15, ✅ CT3 DONE
2026-11-17 (§11): every chunk built. Stays live for the PO-owed items in CT3's ledger (the
German strings, the reconnect question).** 3 chunks (§5), in `roadmap.md`'s near-term build
order (PO 2026-10-30).

**Owns:** campfire points, the six camp traits, the camp's rest buffs.
**Builds on:** `archive/plan-downtime.md` (the Camp utility, D1-D9: channel, charges,
`CampChargeCap`), `plan-campfire-menu` work (discovery, restock; memory
`project_campfire_menu.md`), `archive/plan-effect-types-round-2.md` (the stat buff store,
D11-D15), `plan-buff-tray.md` (where the buffs show), the spellbook and its free respec
(`archive/plan-numbers-rewrite.md` D10).
**Amends:** plan-downtime D9 (the charge cap gains a trait term, R6). **Respects:**
`archive/plan-playtest-feedback.md` decision 1 (2026-07-24, no skill tree for abilities):
this is a flat list on its own pool, not a tree (R2).
**Schema (as designed):** DB none (traits ride `character_spellbook` rows, D2, R15; buffs not
persisted, R12) · wire +1 field (`camp_points`, D4; as built +3: `Respec.camp` in CT1,
`OwnEffect.level` in CT3 for R27) · conf none · content +6 skill files,
+1 `SkillCategory` value, +1 `campTrait` block, `camp-aura.json` gains levels (D7) ·
shared-constants none (the client adds the trait level from its spellbook, D8) · lang +6 names/descriptions (en + de) + spellbook section UI keys.

⚑ Line references pinned 2026-10-24 at `63d7d53f` (main); re-verify before relying on them.

---

## 1. What this is

Today the temporary campfire (the **Camp** button) has no depth: it is a baseline utility
outside the spellbook, a 2.5 s channel that places a 15 s camp healing everyone in a small
ring, and the only thing that grows with the character is its charge cap
(`1 + level/7`). The PO wants the camp to be something a player builds up: points to spend
on making their camp last longer, heal more, hold more charges, and leave the people who
rest at it with small, long-lasting buffs.

The points come from **exploration**: one per permanent world fire discovered. The
traits are a **flat list**, levelled in the spellbook like skills, with free respec.

### 1.1 What already exists and is reused

| Piece | Where | Reused as |
|---|---|---|
| Camp utility, channel, placement | `skills/utility.go:56`, `sys/skills.go` `applyCamp` ~2042 | placement reads the owner's traits (D6) |
| Camp lifetime | `campTTLTicks = 450`, `sys/skills.go:2016` | base of the duration trait |
| Charge cap | `skills.CampChargeCap`, `utility.go:73`; `api/shared-constants.json:127`; client `client-data/Skills.ts` | gains the charges-trait term (R6, D8) |
| Camp mob + aura | `api/mobs/camp.json` (id 65), `api/skills/mobs/camp-aura.json` (id 138, maxLevel 1, heal 12 % max pool per 60 ticks, radius 0.75) | the heal trait sets the aura's level (D7) |
| Discovered fires | `ConnectionStateSystem.DiscoveredCampfires`, `sys/state.go:506`; table `character_campfires` | the point budget, counted (R3, D3) |
| Spellbook | `SkillComponent.Spellbook` (id → level), `character_spellbook` rows, `SpendSkillPoint` / `LowerSkillLevel` in `sys/equip/equip.go:171` | trait levels and spending (D2, D5) |
| Stat buff store | `skills/buffs.go` `ApplyStat` / `StatBonus` (per source: strongest stream counts, equal strength refreshes) | the rest buffs, keyed by the trait's skill id (D9) |
| Speed buff | `skills/buffs.go` `ApplySpeed` (`speedPayload`) | the speed buff (D9) |
| Buff tray | `plan-buff-tray.md` | shows the rest buffs, no new UI |
| World-fire dwell | `trackCampfireDwell` (`sys/state.go`) | the shape of the rest clock (D10) |

There are **46 permanent fires** today (45 bind points in `world.json`, 1 in `tunnel.json`),
so the full pool is 46 points.

## 2. PO rulings (2026-10-24)

- **R1. Points come from a separate pool, earned at fires.** Not the shared skill points,
  so the ability economy and its cost curve stay untouched.
- **R2. A flat list of traits with levels, not a tree.** No prerequisites, no exclusive
  picks; keeps the 2026-07-24 ruling against trees intact.
- **R3. One campfire point per discovered permanent fire.** Counted from the saved
  discovery list, never stored as a number.
- **R4. Spent in the spellbook,** beside the abilities (not at the fire's menu).
- **R5. 1 point per trait level, free respec.** Flat cost, unlike the spellbook's
  escalating curve.
- **R6. v1 traits: longer camp, stronger heal, extra charges, three rest buffs.** Extra
  charges count **only for the camp's owner**; nobody else can take charges from a camp.
- **R7. Plain, descriptive placeholder names, no fantasy names.**
- **R8. Support only.** No damage to mobs, no XP buff, no radius, light or group traits
  for now.
- **R9. Three separate buff traits: max Focus, damage dealt, movement speed.** Small
  percentages, comparatively long-lasting; all skilled buffs apply at once.
- **R10. Buffs come from resting N seconds in the camp's ring, and go to every player
  who rests there,** not just the owner.
- **R11. Strongest wins.** Per buff, a stronger application replaces a weaker one; an
  equal or stronger one refreshes the timer; a weaker one is ignored.
- **R12. Buffs last 5 minutes [PLACEHOLDER] and end on death and logout.** Not persisted.
- **R13. The full pool buys about half of all trait levels.** As fires are added the
  curve gets revisited; the system stays the same.
- **R14. The ability skill tree ruling stands.** This plan does not reopen it.

Second round, same day (§7 Q1-Q6, each taken as proposed; plan approved):

- **R15. Trait levels live in the spellbook as a `camp` category** (Q1): no migration.
- **R16. D1's starting numbers are accepted** (Q2), all still [PLACEHOLDER].
- **R17. The max-Focus buff raises the maximum only; expiry clamps current Focus to the
  new maximum, never below 1** (Q3).
- **R18. A weaker buff stream is kept** and takes over if a stronger one expires first (Q4).
- **R19. Taking damage does not reset the rest clock**; only leaving the ring does (Q5).
- **R20. Permanent world fires give no rest buffs** (Q6). ⚑ Reversed 2026-12-13 by `plan-playtest-round-2.md` R25: a permanent fire gives each rester their own buffs, and the rest time is 2 s everywhere.

Third round, 2026-11-03 (CT1 session start, PO in chat):

- **R21. "Reset all" leaves camp traits alone; the campfire section gets its own reset.**
  The ability respec (`ResetSkillLevels`) skips the camp category. A camp-only reset
  lowers every trait to its floor (R22). Server path in CT1, button in CT2.
- **R22. A trait can be granted, and a grant is a free level.** The trait starts at
  level 1 at no cost and no respec takes it below 1; levels above cost 1 campfire point
  each (the ability discovery-floor shape). One grant = one free level; a second grant
  of the same trait adds nothing.
- **R23. Only rebuildable doors grant traits: ascension (bloodline unlocks) and
  milestones.** Both are re-derived at every join, so the free floor needs no storage
  (DB stays none). The loader refuses a camp trait as a kill drop, NPC teach, quest
  reward or recipe result until content wants one. Reading a trait's level (stone
  conditions, recipe ingredients) works as for any skill. Example content: an
  ascension granting one permanent level in one specific trait.
- **R24 (default, not ruled).** The discovered-fire list keeps ids the loaded zone no
  longer places, so a removed fire keeps its point. Accepted: fires only get added
  today, and R13 revisits the curve when they change.

Fourth round, 2026-11-15 (CT2 session, PO in chat):

- **R25. The traits are a fourth spellbook tab, "Campfire"**, with its own strip (points +
  a traits-only Reset); unspent campfire points light the spellbook open buttons as well
  as the tab.
- **R26. Four tabs share one row in English** (smaller tab text); a language whose labels
  outgrow the book wraps the tab row and the book grows by it, never a label broken
  mid-word.

Fifth round, 2026-11-15 (CT3 session, PO in chat):

- **R27. A rest buff's tray tooltip shows the strength the player holds** (send it on the
  wire, chosen over dropping the level line or leaving it). Before, it priced the tooltip at
  the viewer's own trait level, so a stranger resting at someone's camp read "Lv 0/15 …
  +0%" on a live +1.65 % buff. Built as the granted LEVEL (strength = level × perLevel),
  so the existing tooltip words it.

## 3. Design

### D1 - The six traits

All numbers [PLACEHOLDER]. Names follow R7.

| Trait (en) | Kind | Per level | Max level | At max |
|---|---|---|---|---|
| Camp duration | `duration` | +1 s camp lifetime | 15 | 15 s → 30 s |
| Camp heal | `heal` | +1 camp-aura level (≈ +5 % heal) | 15 | ≈ +75 % heal |
| Camp charges | `charges` | +1 charge on the owner's cap | 5 | cap + 5 |
| Max Focus buff | `buff` (`maxHealth`) | +0.33 % max Focus | 15 | +5 % |
| Damage buff | `buff` (`damageDealt`) | +0.33 % damage dealt | 15 | +5 % |
| Speed buff | `buff` (`movementSpeed`) | +0.33 % movement speed | 15 | +5 % |

80 trait levels in all; the 46-point pool covers ~57 %, the "about half" of R13.

### D2 - Traits are skills of a new category, `camp` (R15)

Each trait is a skill file (`api/skills/camp/*.json`) with `"category": "camp"` and a
`campTrait` block (`{ "kind": "duration" | "heal" | "charges" | "buff", "stat": ..., "perLevel": ... }`),
validated at load (unknown kind or a stat outside the three hard-fails). A trait's level is
its spellbook entry, so it **persists in `character_spellbook` with no migration**, and its
tooltip, icon and lang keys ride the existing skill machinery. The cost is a branch in
every spellbook reader that must ignore or price the new category (server: 5 files,
22 sites; L1).

The alternative (Q1 option 2) is a separate `CampTraits` map with its own table, wire
vectors and messages: cleaner separation, but a migration pair and a parallel copy of
spending, respec and persistence.

### D3 - The pool is counted, never stored

`campPointsTotal = len(DiscoveredCampfires)`; `campPointsSpent = Σ levels of camp-category
spellbook entries` (flat cost, R5). Both derived, so respec and newly placed fires cannot
drift (the `TotalSkillPoints` / `SpentPoints` precedent, `skills/component.go:972`).
Ability `SpentPoints` skips the camp category.

### D4 - Wire: one owner-only field

`camp_points:ushort` beside `skill_points` (`server.fbs:1172`): **available** camp points,
same convention as `skill_points`. Trait levels ride the existing `spellbook` /
`spellbook_levels` vectors.

### D5 - Spending and respec

`SpendSkillPoint` on a camp-category id draws from the camp pool and may buy **level 1**
(a trait starts at 0 = no spellbook entry; unlike abilities, L1 is not free). Lowering a
trait to 0 removes the entry. All six traits are always visible in the spellbook's
campfire section, at 0 when unbought; the client lists them from the catalog by category,
not from the spellbook. Camp entries are never equippable (the equip path refuses the
category).

### D6 - The camp snapshots its owner's traits at placement

`applyCamp` reads the owner's trait levels once and stores them on the camp: lifetime =
`campTTLTicks + duration × perLevel`, aura level from the heal trait, buff strengths from
the three buff traits. A respec while a camp burns changes the next camp, not this one.

### D7 - The heal trait raises the camp aura's level

`camp-aura.json` gains `maxLevel` 16 and level scaling on its heal; the camp spawns its
aura at `1 + heal trait level`. The aura already heals every player in range (L5 of
plan-downtime), so the stronger heal reaches everyone, as today's heal does. (Today's
comment in `applyCamp` "its aura is level 1" becomes untrue: update it.)

### D8 - The charges trait adds to the owner's cap only

`CampChargeCap(level) + chargesTraitLevel`. Server: `RefillCampCharges` (`player.go:639`)
passes the trait level. Client: the cap is derived client-side (no wire field), so the
client adds the trait level from its own spellbook copy (L4). R6's "only for the player"
is the default: no other player can draw charges from a camp, and that stays so.

### D9 - Rest buffs reuse the stat and speed buff stores

Each buff is applied with **the trait's own skill id as the source**, so the existing
store rules give R11 for free (verified 2026-10-24 for both queries: `StatBonus` `buffs.go` ~370 and `SpeedFactor` `buffs.go:945` each count only the strongest live stream per source): per source the strongest live stream counts, an equal one
refreshes, a weaker one cannot extend a stronger one. `damageDealt` via `ApplyStat`,
`movementSpeed` via `ApplySpeed`, `maxHealth` via `ApplyStat` once the pool reads it (Q3,
L3). Duration 5 min = 9000 ticks [PLACEHOLDER]. They show in the buff tray under the
trait's name and icon.

⚑ One nuance of the store, worth the PO's look (Q4): a weaker application is not thrown
away, it ages as its own stream. While the stronger one lives, only the stronger counts;
if the stronger expires first, the weaker takes over for whatever time it has left.

### D10 - The rest clock

Per camp, per player: ticks spent continuously inside the camp's heal ring. At
`restTicks` (5 s = 150 ticks [PLACEHOLDER]) the camp applies its buffs, and re-applies
each aura cycle while the player stays (each a refresh under D9, topping the timer up to
5 min). Leaving the ring resets that player's clock. Players only (no companions, no
mobs). A camp with no buff traits skips the clock entirely.

### D11 - Death and logout clear the buffs

Per R12, nothing is persisted (`CharacterState` already excludes buffs). Death must clear
them: verify whether respawn rebuilds the buff store or keeps it (L6).
⚑ Amended 2026-12-13 (`plan-playtest-round-2.md` R32): death still clears the store, but the
respawn now lands at a permanent fire (R22) that hands the player's own buffs back after 2 s
(R25), so in practice death no longer costs them. Accepted by the PO.

## 4. What changes for the author

Six new skill files under `api/skills/camp/`, hand-authored JSON. The content editor does
not get a camp-trait builder in v1 (not in scope); its validator must accept the new
category so it does not flag the files (L7). English names and descriptions go through
`api/lang/` (draft inline, then `node tools/lang/extract-english.mjs`), German in the same
change.

## 5. Chunks

| # | Chunk | Contents | Size |
|---|---|---|---|
| CT1 | Server: pool, traits, core three | category + `campTrait` block + 6 files, pool (D3), spend/respec (D5), wire `camp_points` (D4), duration/heal/charges applied at placement (D6-D8) | M |
| CT2 | Client: the spellbook's campfire section | section with the six traits, +/- like skills, available points, tooltips, charge cap with the trait term | M |
| CT3 | Rest buffs | rest clock (D10), three buffs (D9), the max-Focus pool rule (Q3), death clearing (D11), tray look | M |

### CT1 - Server foundation and the core three
Needs: its slot in `roadmap.md`'s near-term build order (PO 2026-10-30; no longer C0b). **Schema:** DB none (Q1 option 1) · wire +1 field · content +6
skill files, +1 category, `camp-aura` levels · shared-constants none · lang +6 entries.
- `SkillCategoryCamp`, the `campTrait` block, its validator; the six files with the
  buff traits authored but inert until CT3.
- Pool + spend + lower + persist round-trip; ability `SpentPoints` and equip ignore camps.
- `applyCamp` snapshot: lifetime, aura level; `RefillCampCharges` with the trait term.
- `camp_points` on the wire (client may ignore it until CT2).

**In-game (PO):** none yet (no spending UI, and the `SKILL` cheat takes no level); the
verify harness sends the spend messages, places a camp and reads TTL, heal and charges. The
PO's first look comes with CT2.

### CT2 - The spellbook's campfire section
Needs: CT1. **Schema:** none beyond CT1 · lang: section UI keys (en + de).
- A campfire section in the spellbook listing all six traits from the catalog, levels,
  +/- buttons (`pointerdown`), available campfire points; tooltips via `SkillTooltip`
  (never `title`); the Camp button's `x/y` charge readout includes the trait term.

**In-game (PO):** discover a fire, see a point arrive; spend it, respec it; the Camp
button's cap follows the charges trait; phone layout reads.

### CT3 - Rest buffs
Needs: CT1 (CT2 for a hand test without cheats). **Schema:** none beyond CT1.
- Rest clock, the three buffs, `poolFactor` reading the max-Focus buff with the Q3 rule,
  death clearing, the tray entries.

**In-game (PO):** rest 5 s at a camp with buff traits, walk away, watch three tray circles
run down from 5 min; a second player resting gets them too; rest at a weaker camp and keep
the stronger buff; die and lose them.

## 6. Test strategy

- **Go, red first (CT1):** pool = discovered count; spending a camp trait draws only the
  camp pool and never ability points (and the reverse); buy L1 at cost 1, lower to 0
  removes the entry; persist round-trip of a camp entry; equip refuses a camp skill;
  `applyCamp` TTL and aura level from traits, snapshot unaffected by a later respec;
  charge cap + trait, owner only. Loader refuses an unknown `campTrait.kind` and a buff
  stat outside the three.
- **Go (CT3):** rest clock boundary ticks (`restTicks - 1` no buff, `restTicks` buff);
  leaving resets; R11 with two camps of different strength (stronger stays, equal
  refreshes, weaker ignored while the stronger lives); max-Focus gain and expiry per Q3;
  death clears.
- **Content tests derive, never hardcode:** the pool-vs-levels ratio (R13) computed from
  the bind-point count and the trait files' max levels, asserting it stays near half
  (a warning band, not an exact number).
- **Vitest:** the client's charge-cap formula with the trait term matches the
  shared-constants fixture; the spellbook section lists exactly the camp-category skills.
- **Verify harness:** a camp-traits script: spend, place, read TTL and charges, rest,
  read the tray.
- Then the PO's in-game look per chunk (§5).

## 7. Open PO calls

- ~~**Q1. Where trait levels live.**~~ RULED 2026-10-24: R15. Proposed: **in the spellbook as a `camp` category**
  (D2): no migration, reuses spending, respec, tooltips and persistence, at the cost of
  teaching ~22 server sites and the client spellbook readers to tell the category apart.
  Alternative: own storage (+1 migration pair, parallel spend/respec/wire).
- ~~**Q2. Starting numbers**~~ RULED 2026-10-24: R16. (all of D1, `restTicks` 5 s, duration 5 min). Proposed as in
  D1/D10.
- ~~**Q3. The max-Focus buff and the current pool.**~~ RULED 2026-10-24: R17. Pool buffs on others are refused
  today because "pool needs a mid-fight clamp rule" (`skills/definition.go` `statsOnOthers`).
  Proposed: **gaining raises the maximum only** (current Focus stays and regenerates up,
  the level-up precedent in `player.go:357`); **expiry clamps** current Focus to the new
  maximum, never killing (a floor of 1).
- ~~**Q4. The weaker-stream nuance of D9.**~~ RULED 2026-10-24: R18. Proposed: **accept it** (a weaker buff takes
  over when a stronger expires first), since it never lowers what the player has.
  Alternative: drop a weaker application outright (a special case in the store).
- ~~**Q5. Does taking damage reset the rest clock?**~~ RULED 2026-10-24: R19. Proposed: **no** (presence only,
  KISS); the camp has no safe zone, so resting mid-fight is already costly.
- ~~**Q6. Do permanent world fires give rest buffs?**~~ RULED 2026-10-24: R20. Proposed: **no**; buffs come from
  player camps and their owners' traits only.

## 8. Landmines

- **L1. Every spellbook reader meets the new category.** `SpentPoints`
  (`skills/component.go` ~960) must skip it, the equip path must refuse it, recipes
  (`skills/recipe_apply.go`) must not treat a trait as an ingredient, the client spellbook
  must not list traits among abilities. Grep `.Spellbook` on both sides before CT1 ends.
- **L2. Level 1 is free for abilities, not for traits.** `PointCost` returns 0 for
  level 1 (`component.go` ~906); traits must not go through it.
- **L3. `poolFactor` reads `Derived` only** (`player.go:354-367`), not timed buffs: a
  `maxHealth` `ApplyStat` is a silent no-op until the pool reads `StatBonus`. Mobs have
  their own inline copy (`Mob.MaxHealth()`); the camp buff targets players only.
- **L4. The charge cap is computed on both sides, with no wire field**
  (shared-constants `campChargeCap`, `client-data/Skills.ts`). The trait term must land
  in both, or the button reads `2/3` while the server holds 4.
- **L5. Discovered fires live on `ConnectionStateSystem`, keyed by client**, not on the
  player; the equip system needs that count to price a purchase (a new seam).
- **L6. Buffs on death.** Verify whether a respawn rebuilds the buff store; if it keeps
  it, the rest buffs survive death against R12.
- **L7. The content editor's JS validator** (`validate.mjs`) is a stale-port class
  (feedback 2026-09-11): it must learn `category: "camp"` or every editor open shows six
  errors.
- **L8. Embedded content.** A content edit needs `-content ../api` or a rebuild, and the
  Go test cache does not see it (`-count=1`).
- **L9. A camp has no safe zone** (only world fires, `model/mob/safezone.go`): resting
  for buffs happens with mobs able to walk in. Intended, but say it in the PO look.

## 9. Schema impact

- **DB:** NONE with Q1 option 1 (trait levels are `character_spellbook` rows; buffs and
  rest clocks are not persisted). Option 2 = +1 migration pair.
- **Wire:** +1 owner-only field `camp_points:ushort` on the player state.
- **Conf:** NONE.
- **Content:** +6 skill files, +1 `SkillCategory` value (`camp`), +1 `campTrait` block,
  `camp-aura.json` maxLevel 1 → 16 with heal scaling.
- **Shared constants:** NONE (the formula stays; both sides add the trait level read from
  the spellbook, L4).
- **Lang:** +6 trait names and descriptions (en + de), spellbook section UI keys (CT2).
- **Zone format:** NONE.

## 10. Cross-references

`archive/plan-downtime.md` (Camp D1-D9) · `plan-buff-tray.md` · 
`archive/plan-effect-types-round-2.md` D11-D15 · `archive/plan-numbers-rewrite.md` D10 ·
`archive/plan-playtest-feedback.md` decision 1 · `backlog.md` ~1122 (the GDD's
"Campfire-Build" aura question, untouched here).

## 11. Chunk ledgers

### CT1 - Server foundation and the core three ✅ DONE 2026-11-03 `4772a418`

Built in one execution session, the PO in chat; R21-R24 ruled at its start (§2, third round).

**What shipped.**
- `skills/camp.go`: `SkillCategoryCamp`, the `campTrait` block (`kind` duration / heal /
  charges / buff; a buff names `stat` maxHealth / damageDealt / movementSpeed; `perLevel` > 0),
  validated at load both ways (camp needs the block, nothing else may carry it).
- Six files in `api/skills/camp/` (ids 179-184, placeholder icons): CampDuration (+30 ticks
  a level, max 15), CampHeal (+1 camp-aura level, max 15), CampCharges (+1, max 5) and the
  three buff traits (0.0033 a level, max 15), inert until CT3. `camp-aura` reaches level 16.
- The pool is counted (D3): discovered fires minus the levels bought above the floor. The
  player keeps the discovered count from `NoteCampfireState` (`campfiresDiscovered`), because
  the GameState vector is a per-tick one-shot. The floor (R22) is derived at every join from
  milestones (level ≤ the character's) and bloodline keys, so nothing new persists.
- Spend and refund route camp traits to `spendCampTrait` (flat cost 1, no recipe cascade,
  never below the floor). `Respec{camp: true}` resets traits only (R21) and is NOT
  combat-locked (a trait only changes the next camp); a plain respec skips traits.
  `SpentPoints` and the ability reset ignore the category.
- `applyCamp` snapshots the owner's traits at placement (D6): TTL + duration, aura level
  1 + heal. `CampChargeCap()` = base + the charges trait; Refill and the reconnect clamp use it.
- Wire: `camp_points:ushort` appended to GameState, sent every tick ungated (no revision to
  key off); `Respec.camp` on the client side. The client knows the category (`Skills.ts`,
  no bind keys) and ignores the field until CT2.
- R23 doors: the mob loader refuses a camp trait as a kill unlock or a `teach_skill` grant,
  the recipe loader as a result (an ingredient is fine). Ascension unlock keys and milestones
  take them. Cheats: `SKILL <trait>` refuses; `SKILL all` and WIZARD skip traits.

**Findings that outlive the chunk.**
- ⚑ The reconnect order is load-bearing: the stash restores the skill component BEFORE
  `SetCampCharges`, or the clamp reads the base cap and drops the trait's charge
  (`TestCampPoints_FollowTheDiscoveredSetAcrossJoinDeathAndReconnect`, falsified against the
  old clamp).
- ⚑ L4 is half-live: the client's charge cap lacks the trait term until CT2, so the Camp
  button can read "2/1" after a Restock (only the harness can buy the trait today).
- ⚑ `r4-camp.mjs` had been stale since `d9ea9cda` (2026-10-22, fresh characters arrive at a
  fire-less spawn) and could not parse a health reading above 1,000. Repaired (WARP
  spawnpoint-1 first; separators accepted), not a CT1 regression.
- The vocabulary fixture gained `camp` + `campTrait`; camp has no visual-moment row (exempt
  in `vocabulary_test.go`, `visual_test.go` and the editor smoke).
- Cosmetic leftovers for CT2: the editor's `skill-inventory.mjs` lists the traits as
  uncategorised and the skill form says "Unknown category"; the icons are borrowed.
- ct1 harness: the Restock leg asserts ≥ 2 charges, not exactly base + 1 (the same at level 1).

**Schema:** DB none · wire +1 field each way (`GameState.camp_points`, `Respec.camp`) ·
conf none · content +6 skill files, +1 category, +1 block, `camp-aura` maxLevel 16 ·
lang +6 names and descriptions (en + de; the German names await the PO's look) · vocabulary
fixture +2 · Tiled palette +6 skill names (generated).

**Verified:** Go 40 packages ok, 0 FAIL · `make db-test` (store, accounts vs `aura_test`) ok ·
`aurad -validate` 0 findings (disk, embedded, debug zones) · vitest 1953/0 · typecheck 0 ·
editor smoke 0 findings, editor tests 12/0 · `ct1-camp-traits` 16/16 (new) · `r4-camp` 31/31
(repaired) · `hygiene-wire-prune` clean · boot 149 skills. **In-game (PO):** a regression
checklist handed over 2026-11-03 (camp, charges, respec, cheats); the first real look is CT2's.

### CT2 - The spellbook's Campfire tab ✅ DONE 2026-11-15 `99115ff7`

Built in one execution session, the PO in chat; R25-R26 ruled at its start and mid-way
(§2, fourth round). PO look: "works visually".

**What shipped.**
- A fourth tab, `Campfire`, whose rows live in their OWN pane (`#campTraitPane` /
  `#campTraitList`) beside `#spellbookScroll`: ~50 verify scripts read `#spellbookList`
  blind, and a fresh character holding a point would meet six live + buttons in it.
  `Spellbook.ts` swaps the panes on the tab and hides the pager there; the tab shows
  whenever the catalog has traits (D5: all six listed, at 0 when unbought).
- Rows come from the catalog (`campTraits()`), levels from the retained spellbook map
  (`skillLevelOf` answers 0 for an unbought trait, 1 still for an ability). + is a flat 1
  (R5), − stops at 0; a row press selects nothing (never equipped). A bought trait is no
  discovery: no glow, pulse, breadcrumb or banner (the unlock diff only walks ability rows).
- `camp_points` decoded and carried every tick (`HUD.updateCampPoints`): the strip text,
  a `.campPointsBadge` pill on both open buttons and the tab, and the open buttons'
  `hasPoints` glow for either pool (R25). `#spellbook.hasPoints` stays ability-only.
- The camp Reset: the same two-press arm as the skill Reset, `Respec{camp: true}`, no
  combat lock (the server agrees); the title's skill Reset and badge hide on the tab.
  Hover text through the game tooltip, never `title`.
- Tooltip: subtitle "Campfire trait", one line generated from `campTrait` through `prog()`
  (duration in seconds, heal in camp-aura LEVELS, charges, buff as stat + percent); the
  next-level preview reads campfire points, not the ability cost curve (L2).
- L4 closed: `campChargeCap(level, chargesTotal)`, where `campTraitTotal('charges')` =
  Σ perLevel × level over the kind, truncated like Go's `int()`; both Camp-button readouts
  use it.
- Tabs: `white-space: nowrap` + `hyphens: manual` + a wrapping row (the global
  `hyphens: auto` broke German labels into "Au-ren / Pas-sive"), tab text 0.8em and
  0.4rem side padding so four English tabs fit 26rem (R26). The short-viewport reserve is
  unchanged: German's three tabs were already 2-3 lines tall before.
- Content editor: `camp` is a category everywhere (`CATEGORY_LABELS`, the form's note,
  the inventory's own section, `campTrait` rendered in its Effects column).

**Findings that outlive the chunk.**
- ⚑ The R22 floor of a GRANTED trait is not on the wire: its − looks live at level 1 and
  the server refuses the refund. No content grants a trait today; add a wire field the
  day one does.
- ⚑ `r7-respec-cost` had been red at HEAD: its screenshot between the two Reset presses
  outlasted the 4 s arm window, so the "confirm" re-armed and no respec reached the
  server. Screenshot removed; 0 respec lines in the server log was the tell.
- The three buff traits are buyable and their tooltips describe the buff, but nothing
  applies it until CT3.

**Schema:** DB none · wire none (CT1 added `camp_points` and `Respec.camp`) · conf none ·
content none · lang +9 UI keys (en + de; the German awaits the PO's look) · shared
constants none.

**Verified:** vitest 2000/0 (9 new: catalog helpers + cap, tooltip line, tab/pane swap) ·
typecheck 0 · `go build` ok · `aurad -lang-status` 0/0/0 · editor smoke 0 findings,
editor tests 12/0 · `ct2-camp-tab` 19/19 (new; German phone + German and English desktop
fit) · `ct1-camp-traits` 16/16 · `r4-camp` 31/31 · `c4b-breadcrumb` 24/24 ·
`round4-tooltip` pass · `chunk4-persistence` 16/16 · `c3-spellbook` 24/0/2 inconclusive
(C1 updated for the camp tab) · `r7-respec-cost` pass (repaired). Red identically at HEAD
`58e8133e`, recorded in the verify skill: `c4-skill-icons`, `c5-ability-bar`, `i18n-de`
2/7, `mobile-layout` journal legs. **In-game (PO):** looked 2026-11-15, "works visually".
**Owed:** the German strings (nine new + CT1's six names), the badge pill's look.

### CT3 - Rest buffs ✅ DONE 2026-11-17 `c8c8996c`

Built in one execution session (2026-11-15), the PO in chat; R27 ruled mid-way (§2, fifth
round). PO look 2026-11-17: "works".

**What shipped.**
- `sys/camp_rest.go`: the rest clock (D10). `applyCamp` snapshots the owner's buff traits
  (`CampRestBuffs()`, sorted by id) plus the camp aura's heal radius and interval into
  `SkillSystem.restCamps`, keyed by the camp's entity id; a camp whose owner holds no buff
  trait gets no entry. `processEntity` ticks it every tick from the camp's own aura sensor:
  a player counts once per tick (a stamp, so two shapes never double-count and the leaver
  sweep allocates nothing) while within the heal reach (`withinReach`, pulled out of
  `effectCollisions`). At `campRestTicks` = 150 the buffs land, then again every heal cycle
  (60 ticks) while the player stays. `Remove` drops the entry. Players only; damage does
  not reset (R19); world fires never register (R20).
- Buffs (D9): source = the trait's id; damage and max Focus through `ApplyStat`, speed
  through `ApplySpeed(1 + bonus)`; `campRestBuffTicks` = 9000. All [PLACEHOLDER].
- Max Focus (R17, L3): `DerivedStats.WithBuffs` carries `MaxHealthBonus`, and `poolFactor`
  reads `EffectiveStats()`. Gaining raises the maximum only; expiry is the existing per-tick
  shrink clamp in `player.Update`, which never kills. `Mob.MaxHealth()` stays on Derived
  (nothing can put a timed maxHealth buff on a mob).
- Death and logout (D11, L6): by construction. The buff store lives on the player entity and
  respawn, revive and reconnect all build a new one; pinned by
  `TestRespawn_ClearsTheRestBuffs`.
- R27: `skills.OwnEffect` gains `Strength` (the strongest live stat or speed stream under a
  circle, the one that counts) and `Level`; `player.OwnEffects()` sets Level for a camp trait
  = round(Strength / perLevel). Wire `OwnEffect.level:ubyte` (the struct pads 24 → 32 bytes);
  the client's tooltip uses it when non-zero (`tooltipLevel`), else the viewer's own level.

**Findings that outlive the chunk.**
- ⚑ A reconnect (F5 inside the reconnect window) drops the rest buffs, while camp charges
  survive the same door. Consistent with R12 by construction, NOT ruled: asked the PO
  2026-11-17, unanswered.
- ⚑ The tray circle's timer is the LONGEST stream, its strength (R27) the STRONGEST: resting
  at a weaker camp refills the timer while the strength stays (R18). Intended, said in the
  PO look.
- ⚑ When the maximum rises, the camp's own heal tops a now-wounded player up in the same
  window: a harness must never assert "current Focus stays" at a camp (Go pins R17's gain).
- `effectCollisions` allocates a map whenever an effect's radius is below the sensor's (the
  camp: heal 0.75 under light 2.0); never call it per tick.
- `buff-tray.mjs` is red at HEAD (16/5/1): its Tough leg expects a circle for an equipped
  passive, which the PO removed 2026-10-22 (`alwaysOnTenants`). Stale premise, recorded in the
  verify skill; the leg needs a rewrite.
- Speed is pinned in Go and on the tray, never measured as a pace (+1.65-5 % is below a
  hand's feel).

**Schema:** DB none · wire +1 field (`OwnEffect.level:ubyte`, struct 24 → 32 bytes, R27) ·
conf none · content none · lang none · shared constants none. Join fills Focus to the fresh
maximum (`persist.go`), so a buffed logout carries nothing over.

**Verified:** Go 40 packages ok, 0 FAIL, vet clean (after the wire change) · `make db-test`
(store, accounts vs `aura_test`) ok · vitest 2002/0 · typecheck 0 · the wiring test
falsified (hook removed → red) · `ct3-rest-buffs` 13/13 (new: two clients, the clock, both
players at the owner's +4.95 %, the granted-level tooltip, the weaker camp, death) ·
`ct2-camp-tab` 19/19 · `ct1-camp-traits` 16/16 (a rerun; run 1 read its duration delta at
1.0 s, the window's edge, untouched by CT3) · `r4-camp` 31/31 · `c1-stat-buffs` 4/4 (DEBUG) ·
`hygiene-wire-prune` 0 console errors · `buff-tray` 16/5/1 (identical at HEAD, above).
**In-game (PO):** 2026-11-17, "works".
**Owed:** the German strings (CT1's six names, CT2's nine keys), the badge pill's look, the
reconnect ruling.
