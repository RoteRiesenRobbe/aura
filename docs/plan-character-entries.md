# Plan: Character entries: permanent marks in the spellbook, and Fly is the first

**Status: DESIGNED 2026-11-04, REVISED 2026-12-03 (planning sessions, PO in chat). R1-R12
RULED 2026-11-04, R13-R15 RULED 2026-12-03 (R13 supersedes R8's level 5, R14 supersedes R8's
"the PO drafts"), D1-D12 APPROVED 2026-12-03. CE1-CE3 BUILT 2026-12-03, PO-tested locally
2026-12-03 ("the rest works as expected"), DEPLOYED LIVE 2026-12-03 as `25e668ae` (R15);
ledger §11.** Left: the PO's or Annie's rewrite of the chain text (R14). Layer 2 (D9)
stays designed, not built. **REVIEW FOLLOW-UPS (R16-R24, D13-D16) BUILT 2026-12-05 in one
session: CE4 (tool reds, a misplaced comment) and CE5 (generic capability gates), §5.1,
ledgers §11; no player-visible change, DEPLOYED LIVE 2026-12-05 as `8dff3fab`.**

**Owns:** the `character` skill category (permanent, slotless spellbook entries), the
capability key an entry can carry, and the lock on campfire Fly.
**Builds on:** `archive/plan-flight-paths.md` (the flight itself, unchanged) · the campfire menu
(2026-10-20, `api/mobs/campfire.json`) · `plan-campfire-traits.md` (the `camp` category is the
precedent for a non-slot category: R21 respec skip, R23 door rules) · `archive/plan-ascension.md`
+ `archive/plan-ascension-sites.md` (the catalog and the per-site reward lists) · the
conversation locked row (`locked` + `skill_id`, `server.fbs` ConversationOption).
**Amends:** campfire menu: the Fly row is locked for a character without the capability.
**Schema (as designed):** DB none · wire none · conf none · content +1 category +1 skill
+1 ascension entry +site reward lists, +3 quests and NPC rows (CE3) · lang +2 keys per entry
(name, description), the tab heading, the chain's text, German in the same change.

⚑ Line references pinned 2026-11-04 at `db311e30`, re-checked 2026-12-03 at `85db94ba`
(`tryStartFlight` still `core/input.go:370`, `ConversationLockKind SkillLevel = 6` still
`server.fbs:989`); re-verify before relying on them.

---

## 1. What this is

Today every character can fly between any two discovered campfires from the start. The PO
wants that ability earned: a new character sees Fly greyed out at every fire, unlocks it
through a quest chain from level 5, and the ability is branded as something magical the
character now carries. An ascension can hand it to an heir from creation.

While shaping this the PO asked for a home for that kind of thing in general: a new
spellbook category of **permanent entries the character has**, starting with Fly and later
holding other ascension or quest gifts, permanent effects and things like reputation
standings. This plan builds that category's first layer and designs the second.

### 1.1 What already exists and is reused

- **The spellbook persists discovered skills** (`SkillComponent.Discover`,
  `skills/component.go:834`): a quest-taught entry needs no new storage.
- **Quest rows can teach a skill** (`teach_skill` inside a quest turn-in, applied as one
  atomic row, `sys/interaction.go` applyQuestRow).
- **The ascension catalog grants skills by unlock key** (`ascension/catalog.go`), re-derived
  for the heir at every join from `game.bloodline_unlocks`; each site authors its own
  `rewards` list (`api/mobs/ascension-stone.json`, `front-ascension-stone.json`).
- **A locked conversation row** already streams greyed, inert, and hoverable through
  `skill_id` (`server.fbs` ConversationOption `locked`, `skill_id`).
- **The camp category** (CT1) proves a non-slot category: respec skips it, loaders refuse it
  at doors that make no sense.
- **Flight validation is server-side** (`core/input.go:370` `tryStartFlight`): discovery,
  origin, destination, stun. The Fly row only stamps `flight_offered`
  (`sys/state.go:1512`).

## 2. PO rulings (2026-11-04)

- **R1. Fly is locked until earned; every other flight rule stays.** New characters cannot
  fly; at a fire the Fly row is greyed out. Flying stays free, fire to fire, between
  discovered fires; discovery works as today.
- **R2. The ability is a spellbook entry in a new category of permanent character entries.**
  The PO's direction: one home for ascension gifts, quest gifts, permanent effects and later
  reputation standings ("Friendly with Faction X" as an entry).
- **R3. Scope: layer 1 built, layer 2 designed.** Layer 1 = slotless flag entries (Fly).
  Layer 2 = entries carrying always-on effects, designed in §3 and built when the first
  content wants one. Layer 3 (entries derived from a condition such as reputation) and
  layer 4 (a stats overview with tooltip totals, e.g. total crit chance) are their own
  plans.
- **R4. Only the game removes an entry.** Players never delete one. A granted entry is
  stored; a derived entry (layer 3) leaves when its condition stops holding.
- **R5. The entries live in a spellbook section**, beside auras, passives, cooldowns and
  CT2's campfire section. No separate window.
- **R6. Ascension grants it as a catalog pick.** Fly from creation is one reward among the
  others, so an heir starts with it only if the bloodline chose it.
- **R7. No grandfathering.** Live characters lose Fly at the deploy until they finish the
  chain (the live DB is treated as losable).
- **R8. The PO drafts the quest chain:** it starts in the city at level 5, leads to the swamp
  and back; its last turn-in teaches the entry.
- **R9-R12.** The §7 calls, ruled the same day: the entry is **Wisp Powder** /
  *Irrlichtpulver* (R9); both stones offer it (R10); CE1 after CT2, before QI1 (R11); the
  Character section is hidden until the first entry (R12).

### 2.1 Rulings 2026-12-03 (revision for the playtest)

- **R13. The chain starts in the city on arrival, about level 9 [PLACEHOLDER], and runs
  city → swamp → city.** Supersedes R8's level 5: the slice bands moved since 2026-11-04
  (Farmlands 1-5, Woods 5-9, City + Sorrowfen 9-12+, `plan-vertical-slice.md` D4) and the
  swamp's Wisps are level 11-16. Flight opens for the second half of the slice; the gate
  follows the city band if VS3 moves it.
- **R14. The agent drafts the chain** (en + de, plain [PLACEHOLDER] text, existing NPCs and
  mobs, D12); the PO or Annie rewrites it later through the dialogue sheet. Supersedes R8's
  "the PO drafts it". The playtest does not wait on the writing.
- **R15. CE1-CE3 ship together.** All three are built, then deployed in one full deploy, so
  live never carries the lock without an in-play way to open it. Each chunk is still its own
  session and its own commit; none is deployed alone.
- **The PO's goal for this revision:** the lock and both unlock doors (quest, ascension)
  workable for the playtest and built as the durable system (D1-D4), not a one-off
  Fly switch.

### 2.2 Rulings 2026-12-05 (review follow-ups, PO in chat)

A review of `96571f45` found the game logic correct and three defects outside it: the
content-editor tools went red (they keep hand-typed copies of the category list), a doc
comment landed on the wrong function, and the Fly lock is wired Fly-only in four places.

- **R16. Tool lists read from the generated vocabulary**, never a hand-typed copy: the next
  category or condition kind needs no JS edit.
- **R17. `capability` is a dropdown in the content editor**, its options generated from the
  Go enum.
- **R18. Future capabilities may gate all three kinds of thing**: conversation rows, world
  access, NPC reactions ("good examples that could see the light of day; more might be
  possible, it's not fully clear yet", PO). So the gate is generalised now: **a row lock
  for granting rows AND a `capability` condition** (CE5).
- **R19. The two pre-existing tool reds fold into CE4** (`packIcon` in the inventory, the
  stale Taunt/CityGuard editor test), so both tools can come out green.
- **R20. The fix lives in this plan** as CE4 + CE5.
- **R21. The respec text is corrected, no code** (D1, L2 below): maxLevel 1 is what keeps
  respec off an entry.
- **R22. A capability lock names the entry**, as Fly's does today (the lowest-id carrier,
  sent as the existing `SkillLevel` lock, "learn Wisp Powder"). Wire: none.
- **R23. The condition is has-only.** No "lacks" form; an else-branch works by node order.
  A granting row's capability is declared **in Go, per grant kind**; the editor's condition
  kinds are **generated** (R16's rule, which also brings back the missing `skill_level`).
- **R24. CE4 and CE5 are built in one session** (PO 2026-12-05), CE4 first. Each still ends
  verified before the next starts, and each gets its own commit when the PO asks for them.

## 3. Design

### D1 - The `character` category

A new `SkillCategory` value `character` beside `camp` (`skills/definition.go:23-35`). An
entry has `maxLevel` 1 (the loader refuses anything else in layer 1), costs no skill point
(discovery IS level 1, which `Discover` already does), never enters a slot (server equip
refuses it, the client cannot drag it), and no respec can touch it. **Corrected 2026-12-05
(R21):** this holds because an entry is exactly maxLevel 1, not through a category skip:
`ResetSkillLevels` only lowers levels above 1, `LowerSkillLevel` stops at 1, and
`BoundPoints(1, 1)` is 0, all pinned by `character_test.go`. Layer 2 must add a real
category skip (the CT1 R21 pattern) if an entry ever goes above level 1.

### D2 - An entry may carry one capability

`"capability": "fly"` on a character entry, from a closed Go enum with one value today.
`player.HasCapability(fly)` is true when any discovered character entry carries it. ⭐ Both
gates ask this one question, so no Go code names a content skill and no content file names
a Go check. A second entry granting the same capability is legal and adds nothing.

### D3 - Two gates on Fly

1. **The row.** `present()` renders the campfire's Fly row `locked` with `skill_id` set to
   the entry granting `fly` (the first by id if several), so the hover shows the entry's
   tooltip, and with one `ConversationLock{kind: SkillLevel, skill: <entry>, value: 1,
   have: 0}` in `locks`: the wall vocabulary the client already renders for skill gates
   (`server.fbs` ConversationLockKind `SkillLevel = 6`, appearance D15). Verified
   2026-11-04: no new wire field. `CampfireRow(GrantFly)` refuses it silently, the locked
   row's twin (`applyTeach` precedent).
2. **The flight.** `tryStartFlight` refuses a request from a character without the
   capability, before every other check, silently (its established pattern). The row alone
   is cosmetic: a crafted `StartFlight` must fail too (L1).

The read-only map (M) and the "Fly" stamp's client board are unchanged: without the row
nothing ever opens the board.

### D4 - Doors that may grant an entry

Allowed: quest rows (`teach_skill` in a turn-in), NPC `teach_skill`, ascension catalog,
milestones. Refused by the loader (the R23 pattern): kill drops, recipe results AND recipe
ingredients (an entry is no combination material; YAGNI until content wants it).

### D5 - The first entry

One skill file, id 185 (next free after the camp traits 179-184), `category: character`,
`capability: fly`, named **Wisp Powder** (`WispPowder`; German *Irrlichtpulver*, built on
the existing `mob.Wisp.name` = *Irrlicht*), R9. Its fiction comes from the PO's chain. Icon
from the PONETI pack (`packIcon`, memory: icon pack). English in
`api/lang/en/`, German in `api/lang/de/` in the same change.

### D6 - Ascension pick

A catalog entry `api/ascension/<entry>.json`, ungated, added to the `rewards` list of each
site that should offer it (Q2). An heir of a bloodline that picked it starts with it from
creation, through the existing join derivation; no new storage.

### D7 - The spellbook tab

A fifth spellbook tab, "Character" / *Charakter*, after `camp` (`Spellbook.ts:45` `TABS`),
listing discovered character entries with the standard tooltip (`SkillTooltip.showTooltip`,
never a native `title`). CT2 built the spellbook's sections as TABS, so R5's "section" is
this tab: it follows CT2's camp tab shape (its own pane, never paged with the slot
abilities). Hidden until the first entry (R12), so the tab itself does not spoil the gift.
Undiscovered entries are not listed (gifts stay undocumented in-game, the vision rule).

### D8 - Cheats and harness acquisition

`SKILL <entry>` grants it (unlike camp traits it has no point economy to protect);
`SKILL all` and WIZARD include it, so a cheat-driven harness flies as before. Scripts that
fly from a fresh character add `SKILL <entry>` to their start commands (L5).

### D9 - Layer 2: entries with effects (DESIGNED, NOT BUILT)

When the first content wants a permanent effect ("+2% crit"), an entry may author the same
`effects` a passive authors, restricted to the passive effect categories. It applies as if
it sat in an extra, invisible passive slot that is always filled: it goes through
`EffectiveStats()` and stacks with slotted passives by the existing rules, so nothing new
computes a stat. A character entry with effects is still slotless, respec-proof and level 1.
⚑ Balance: simharness must model them before the first one ships, since they raise the
ceiling of every build (`cmd/simharness/guardrail_test.go`).

### D10 - Layer 3 sketch: derived entries (for its own plan)

An entry may later author a `while` gate (the conversation `Gate` vocabulary); it is
present exactly while the gate passes, recomputed at join and when its inputs change, never
stored. That is how R4's removal happens. Reputation itself (standings, gain, loss) is a
new system and its own plan; this plan only leaves the door shape.

### D12 - The chain: "Light Feet" (agent draft, R13/R14)

Three quests, existing NPCs only, all text [PLACEHOLDER] for the PO or Annie to rewrite:

| # | Quest (slug) | Giver → turn-in | Objective | Grants |
|---|---|---|---|---|
| 1 | `light-feet` | Pim Sprocketwhistle (`Gnome1`, city) → Fennick (Sorrowfen south camp) | `talk_to` Fennick | `offer_quest` 2 |
| 2 | `wisp-dust` | Fennick → Fennick | `kill` 6 Wisps [PLACEHOLDER] | `offer_quest` 3 |
| 3 | `powder-for-pim` | Fennick → Pim | `talk_to` Pim | `teach_skill` WispPowder |

Fiction: Pim, the city tinker, has heard the fires are linked and that wisps drift between
them; a powder from their glow would let a body follow. His fellow wasteland gnome Fennick
knows the bog's wisps. The player hunts them, Fennick grinds the dust, Pim finishes the
powder and the player can fly. `minLevel` 9 [PLACEHOLDER] on quest 1's offer only.

Why these two: Pim is the city's tinker and already a quest giver; Fennick is the only NPC
deep in the swamp who already gives and takes quests; both are gnomes (one thread for
Annie). Quest 1 is offered after Pim's own chain (`oil-for-the-lamps`), or beside it if the
stage answer allows; CE3 decides by reading his current nodes (L11). The Wisp `kill`
objective counts any Wisp; their spawns sit at levels 11-16, inside the swamp band.

### D11 - Not in scope

Layer 3 and 4 (R3), a forget button (R4), more capabilities, a cost to fly, changes to
discovery, Recall, HOME or portals, grandfathering (R7), new NPCs, mobs or items for the
chain (D12 uses what exists), a negated gate that hides the chain from an heir who flies
(L10).

### D13 - A grant kind may declare the capability it needs (R18, R23; CE5)

`func (k GrantKind) RequiredCapability() skills.Capability`: `fly` → `CapabilityFly`, every
other kind `CapabilityNone`. That one method replaces the four Fly-only spots CE1 left:

- **Load** (`mapGrant`, `items/mobs/interaction.go:1530`): any kind with a required
  capability resolves its lowest-id carrier, and the load fails when there is none. The
  carrier gets its own field, `InteractionGrant.Carrier`; `Skill` goes back to meaning
  "what `teach_skill` hands over" (L14).
- **Present** (`presentOptions`, `sys/interaction.go:1171`): one check ahead of every
  kind-specific branch; `lockedFlyRow` becomes `lockedCapabilityRow`.
- **Apply** (`applyGrant`, `:1434`): the same check ahead of the kind switch.

A new gated grant kind is one line in that method. Content never names the capability on a
grant (D2), so it cannot be forgotten. `tryStartFlight` stays as it is: world gates (R18's
"world access") call `HasCapability` directly in Go, which needs nothing new.

### D14 - The `capability` condition (R18, R22, R23; CE5)

`{"kind": "capability", "capability": "fly"}` in any condition list. Has-only: it passes
while `HasCapability` is true. It is parsed by `ParseCondition`, so dialogue nodes, quest
offer nodes and ascension catalog and site gates all accept it.

- **Load:** the name resolves against the closed enum (an unknown name is refused), and
  the lowest-id carrier's SkillID is resolved in the same pass as `ResolveSkillCondition`
  (the two-field shape of `Skill`/`SkillID`). A capability with no carrier fails the load.
- **Eval** (`conditionHolds`): `p.HasCapability(c.Capability)`. Fails closed when
  unresolved, the `kills_this_life` rule.
- **Wall** (R22): the existing `LockSkillLevel` reason on the carrier, value 1, so the
  client already words it ("learn Wisp Powder"). Wire: none. `describeCondition` gets the
  matching case.
- A row reaches it through the existing `lockedWhenGated` on a navigation row. A granting
  row cannot (the loader refuses `lockedWhenGated` there), which is why D13 exists.

### D15 - Generated vocabulary, one source per list (R16, R17, R23)

- `api/skill-vocabulary.json` gains `capabilities` (from `capabilityMap`) and
  `undressableCategories` (camp, character). The latter comes from one Go var in the
  skills package that `vocabulary_test.go` and `visual_test.go` both read, instead of
  their two inline `camp || character` exemptions.
- New fixture `api/interaction-vocabulary.json` with `conditionKinds`, generated from the
  `conditionKinds` map by an `items/mobs` test under `UPDATE_INTERACTION_VOCABULARY=1`, the
  skill vocabulary's pattern, with a staleness pin. It is a test fixture; aurad does not
  load it.

### D16 - What the tools read (R16, R17, R19)

- `smoke.mjs:215` skips `undressableCategories` rather than `'camp'`.
- `skill-inventory.mjs` builds one table per entry in `vocabulary.categories` (no
  hand-typed list at `:450`); the character table shows the capability. `capability` and
  `packIcon` render in their rows (the icon cell shows `packIcon` beside `icon`), so the
  "neither renders nor skips" check passes.
- `skill-presentation.mjs`: `capability: {control: 'select', options: 'capabilities',
  section: 'category'}`, and `app.js` offers `capabilities` as a vocabulary list.
- `app.js:33` and `validate.mjs:17` read `conditionKinds` from the new fixture. The
  condition form and validator gain `skill_level` (skill + level) and `capability` (the
  dropdown).
- `save-skill.test.mjs:354-358`: the CityGuard stopped teaching Taunt in PF2 (`4dc4de15`).
  Point the test at a teaching row that exists today, chosen by reading content at
  execution.

## 4. What changes for the author

- A character entry is a skill file with `category: character`, optional `capability`, no
  slot-related keys; the add-content skill and `manual-content-authoring.md` gain a short
  section (CE1).
- The quest chain's final turn-in grants it with an ordinary `teach_skill` row (CE3).
- A site offers it by listing the unlock key in its `rewards`.

## 5. Chunks

| # | Chunk | Contents | Size |
|---|---|---|---|
| CE1 | Server foundation | D1-D4, D5 content file + lang, D6 catalog entry + site lists, D8 cheats, harness start commands, authoring docs | M |
| CE2 | Client | D7 spellbook tab; the locked Fly row's hover and wall text; unlock banner check on learning | S-M |
| CE3 | The quest chain | D12's city → swamp → city chain (R13, R14), minLevel 9 on the first offer, last turn-in teaches the entry, en + de | M (content) |

**Deploy: one full deploy after CE3 (R15)**, with the R7 changelog note (L9). Live keeps
today's free Fly until then.

### 5.1 Review follow-ups (planned and built 2026-12-05)

| # | Chunk | Contents | Size |
|---|---|---|---|
| CE4 | Review fixes | the misplaced comment, D15's skill-vocabulary half, D16's skill-tool half, R19's two old reds | S-M |
| CE5 | Generic capability gates | D13, D14, D15's interaction fixture, D16's condition-kind half | M |

Neither changes live behaviour; deploy with the next full deploy, not alone.

### CE4 - Review fixes
Needs: nothing.
Deliverables:
1. `sys/interaction.go:1300-1316`: move `lockedGateRow`'s doc block (from the ⛑ paragraph
   through "two dialects") back onto `lockedGateRow`; `lockedFlyRow` keeps its own four
   lines. CE5 renames it anyway; done here so CE4 is clean alone.
2. D15 first half: the `undressableCategories` Go var plus `capabilities` and
   `undressableCategories` in the fixture (`UPDATE_SKILL_VOCABULARY=1 go test -count=1
   ./pkg/aura/skills/` from `backend/`).
3. D16: smoke exemption, inventory per-category tables + `capability` + `packIcon`,
   the `capability` dropdown, the Taunt test.
4. The arb reformat in `96571f45` (1033+/199- in `frontend/src/lang/en/frontend.arb` for
   three keys) stays: undoing it is another reformat. Recorded, no action.
**Tests:** red first: the fixture pin fails before regeneration; both tools run red now
(inventory 3 problems, smoke 3 findings) and must end with 0 problems and 0 findings.
**Verify:** `node tools/content-editor/skill-inventory.mjs` writes the doc;
`node tools/content-editor/smoke.mjs` 0 findings; Go `skills` package green.
**In-game (PO):** none. **Editor look (PO):** open WispPowder in the content editor, see
the `capability` dropdown, save, and the file is byte-identical.
**Schema: DB none · wire none · conf none · content none · fixture +2 keys.**

### CE5 - Generic capability gates
Needs: CE4 (the `capabilities` list the condition form reads).
Deliverables: D13 (method, `Carrier` field, one present check, one apply check,
`lockedCapabilityRow`); D14 (condition kind, parse, resolve, eval, wall, describe); D15's
interaction fixture; D16's condition-kind half; the add-content skill and
`manual-content-authoring.md` gain the condition and both regen commands.
**Tests, red first:**
- `RequiredCapability` table: fly → fly, every other kind → none (iterate every kind).
- A gated grant kind with no carrier fails the load (a fixture registry without
  WispPowder).
- The campfire Fly row stays locked/open exactly as CE1's pins say: those pins stay
  unchanged and must pass. They are the refactor's net.
- Condition: parse (unknown name refused, missing name refused); a no-carrier capability
  refused at load; holds with and without the entry; `any` mode with it; the lock reason
  is `SkillLevel` on the carrier, value 1.
- An ascension gate carrying it parses and locks (shared vocabulary, L16).
- The interaction fixture staleness pin.
**Verify:** Go full suite, 0 FAIL counted by grep; `-validate`; `ce3-fly-chain` and
`c3-flight-client` (lock legs) unchanged; editor smoke 0 findings.
**In-game (PO):** the Fly row reads and behaves as before, locked and unlocked. No shipped
content uses the condition yet (R18: none concrete), so its in-game look waits for its
first content; a debug-world node may carry one for the PO to try.
**Schema: DB none · wire none · conf none · content none (vocabulary +1 condition kind) ·
fixture +1 file · lang none, unless `describeCondition` turns out to be player-facing
(check at execution; if it is, the line goes through a lang key, en + de).**

### CE1 - Server foundation
Needs: nothing (approved 2026-12-03; CT2 is done, R11 holds).
Deliverables: the category and its loader rules; the capability enum and `HasCapability`;
both Fly gates; the entry file; the catalog entry and site lists; cheats; updated verify
start commands for every flying script.
**Schema: DB none · wire none · conf none · content +1 category +1 skill +1 ascension entry.**
**In-game (PO):** a fresh character sees Fly greyed at a fire and cannot fly; after
`SKILL <entry>` the row is live and flight works as before; respec keeps the entry; an heir
who picked it at a stone can fly once a second fire is discovered.

### CE2 - Client
Needs: CE1.
**Schema: DB none · wire none · content none · lang +1-2 UI keys.**
**In-game (PO):** the Character tab shows the entry with its tooltip; hovering the
greyed Fly row shows the same tooltip and the wall reads sensibly; the tab is absent before
the first entry (R12); learning it shows the unlock banner; phone layout holds.

### CE3 - The quest chain
Needs: CE1 (CE2 for the banner and tab look). The agent drafts the text (R14); it lands in
the dialogue sheet for the PO or Annie afterwards.
**Schema: DB none · wire none · conf none · content +3 quests +rows on Gnome1 and Fennick ·
lang en + de (titles, journals, lines, rows).**
**In-game (PO):** a fresh level-9 character (`XP` cheat) in the city takes the chain from
Pim, walks to Fennick, kills the Wisps, returns to Pim; the last turn-in shows the unlock
banner, the Character tab appears, and the Fly row opens at the next fire. An heir who
picked Wisp Powder can still finish the chain (L10).

## 6. Test strategy

- **Go, red first (CE1):** category parse (maxLevel ≠ 1 refused, capability on a
  non-character skill refused, unknown capability refused); door refusals (kill drop, recipe
  result, recipe ingredient); slot refusal; respec skip; `HasCapability` with zero, one, two
  entries; `CampfireRow(GrantFly)` refused without and accepted with; `tryStartFlight`
  refused without (a crafted request between two discovered fires) and flying with; the
  Fly row presented `locked` with `skill_id` = the entry; the heir derivation grants it at
  join, and the entry survives reconnect and respawn; a quest turn-in whose teach is
  already known still completes (L10).
- **Content tests derive, never hardcode:** exactly one entry carries `fly` today is NOT
  pinned (D2 allows several); instead "every capability in the enum is carried by at least
  one entry" so the lock can never become permanent.
- **Vitest (CE2):** the client's category table covers `character` (completeness pin beside
  the camp one).
- **Content (CE3):** the chain's teach target carries the `fly` capability (derived from
  the skill, not by name), and its first offer's `minLevel` is pinned against nothing: it
  is [PLACEHOLDER] and VS3 may move it. `TestLang` refreshed with `UPDATE_LANG=1`.
- **Verify harness:** a new `ce3-fly-chain` script walks D12 with cheats (XP to 9, WARP
  between the NPCs, kills by DAMAGE or a cheat) and asserts the row locked before and open
  after. Plus a new leg in `c3-flight-client` (or its successor): fresh character,
  row locked, request refused; with the cheat, flight lands. Re-run every script that flies
  (L5) and report counts.
- **`-validate`** with the embedded copy after `cp-defs` (L6).

## 7. Open PO calls

All four RULED 2026-11-04 by the PO.

- ~~**Q1. Names.**~~ **RULED: R9.** The entry is **Wisp Powder**, German the equivalent of
  the existing wisp translation (*Irrlicht* → *Irrlichtpulver*). The category stays
  *Character* / *Charakter*.
- ~~**Q2. Which stones offer it?**~~ **RULED: R10, as proposed.** Both sites' `rewards`
  lists, placed after the ungated combat rewards.
- ~~**Q3. Build-order slot.**~~ **RULED: R11, as proposed.** CE1 after CT2 (both touch
  spellbook sections), before quest icons QI1; CE3 when the draft lands.
- ~~**Q4. An empty Character section.**~~ **RULED: R12, as proposed.** Hidden until the
  first entry, so the section itself does not spoil the gift.

## 8. Landmines

- **L1. Two gates, one question.** The row is cosmetic; `tryStartFlight`
  (`core/input.go:370`) is the real lock. Both read `HasCapability`, never a skill name.
- **L2. Respec and points.** A reset must not unlearn Fly and an entry must not eat a skill
  point. Today maxLevel 1 guarantees both (D1, corrected 2026-12-05); the moment an entry
  may exceed level 1, `ResetSkillLevels` and `SpentPoints` need the camp-style skip.
- **L3. Slots.** Server equip must refuse a character entry; the client drag guard alone is
  not enough.
- **L4. `Discover` runs the recipe cascade** (`ApplyRecipeCascade`): the ingredient refusal
  (D4) keeps an entry from completing a combination by accident.
- **L5. Harness rot.** Every script that flies from a fresh character breaks at CE1
  (`c3-flight-client`, the recall/home legs; feedback.md already lists stale venues). Sweep
  them in CE1, not later.
- **L6. Embedded content vs `-content ../api`**, and the Go test cache: run content tests
  with `-count=1` after `cp-defs`.
- **L7. The catalog index space.** `Catalog.All()` sorts by unlock key and a site's list
  owns its order; adding an entry shifts sorted positions. Re-run
  `TestAscensionSites_AtLeastOneOrdersItsRewardsItself` and `c2a-ascension-site`.
- **L8. Reconnect and respawn.** A quest-taught entry rides the persisted spellbook; an
  ascension one is re-derived at join. Check the reconnect stash restores it before any
  flight check reads it (CT1 memory: rebuild doors).
- **L10. An heir who already flies meets the chain.** Verified 2026-11-04: `applyQuestRow`
  skips a `teach_skill` the player already knows and still advances the quest
  (`sys/interaction.go:1484`), so the chain stays completable and its last turn-in teaches
  nothing new. No negated `skill_level` condition exists, so hiding the chain from such an
  heir would need new vocabulary; not planned. Pin the no-op turn-in in CE1's tests.
- **L11. Pim already talks.** `Gnome1` turns in `the-stolen-shipment` and offers
  `oil-for-the-lamps`; his greeting is the first node whose conditions pass and his rows
  carry the stage answer (memory: quest system, two-row shape). Read his nodes before adding
  `light-feet`; the woods harness (`woods-w123.mjs`) talks to him and must stay green.
- **L12. Wisp plural.** A kill objective's tracker uses the mob's ICU plural
  (`mob.Wisp.name`, D24 of the localization plan); check the en and de values carry one.
- **L13. Fennick's rows.** He gives `the-spider-queen` and teaches `FenTonic`; the chain's
  rows join his node without stealing the greeting from his existing quest states.
- **L9. Deploy notice.** R7 takes Fly from every live character: say so in the changelog
  on the deploy that ships CE1.
- **L14. `InteractionGrant.Skill` is overloaded since CE1** (the taught skill for
  `teach_skill`, the carrier for `fly`). CE5 splits it into `Carrier`; grep every reader of
  `g.Skill` (present, apply, the editor's reference collector) before the split.
- **L15. Per-tick cost.** `conditionsPass` runs per tick per conversing player; a
  `capability` condition adds one spellbook walk each. Fine at today's sizes; if a node
  stacks several, cache per tick, not per condition.
- **L16. The ascension catalog shares the condition vocabulary**, so a capability-gated
  reward or site becomes authorable at CE5. Pin that it parses and words its lock; do not
  ship one without a PO ruling.
- **L17. Order in `presentOptions`.** The capability check must come before the travel and
  campfire branches, or a gated travel row would render open.
- **L18. Regen commands.** Two generated fixtures now: name both in the add-content skill
  next to `-validate`, or the next new category or condition kind reddens the editor smoke
  again.

## 9. Schema impact

- **DB: NONE.** Quest-taught entries live in the persisted spellbook; ascension picks in the
  existing `game.bloodline_unlocks`.
- **Wire: NONE.** The locked row uses `locked` + `skill_id`; the category is client content.
- **Conf: NONE.**
- **Content:** +1 skill category, +1 skill file, +1 ascension entry, site reward lists;
  CE3 adds 3 quests and rows on Gnome1 and Fennick.
- **Lang:** the entry's name and description, a wall string if the generic one does not
  read well, the section heading; German in the same change.

## 10. Cross-references

`plan-campfire-traits.md` (CT2's section shape, R21/R23) · `plan-ascension-ceremony.md`
(the gift step will list this entry like any reward) · `archive/plan-flight-paths.md`.

## 11. Chunk ledgers

### CE5 - built 2026-12-05 (same session, after CE4's gate)

**Red first.** The `Carrier` field added alone and the campfire fixture moved onto it:
`TestPresent_TheFlyRowIsLockedWithoutTheCapability` went red (the reader still read
`Skill`). New pins red before the code: `RequiredCapability` over every kind, the
condition's parse/resolve/eval/lock/describe, the ascension gate, the fixture pin.

**Built.** D13: `GrantKind.RequiredCapability()` (fly → fly, every other kind none);
`InteractionGrant.Carrier` split from `Skill` (L14: every reader found by renaming the
field and compiling with `-gcflags=-e`, tests included); `mapGrant` resolves a carrier for
any gated kind after the kind switch, and a gated kind with no carrier fails the load. One
check, `missingCapability(opt, p)`, sits ahead of every kind branch in `present` (before the
quest, travel and campfire branches, L17) and ahead of the kind switch in `applyGrant`;
`lockedFlyRow` is `lockedCapabilityRow`, and its wall comes from the same `LockReasonOf`
mapping the condition uses. D14: `ConditionCapability` (`{"kind": "capability",
"capability": "fly"}`), parsed against the closed enum (`skills.ParseCapability`; unknown
or missing name refused, a `skill` or `value` on it refused, a `capability` key on another
kind refused); `ResolveSkillCondition` puts the lowest-id carrier into `Skill`/`SkillID`
and fails without one; `ResolveCondition` dispatches it, so ascension and appearance gates
resolve it too. `SkillNamer` gained `All()` (the ascension `skillResolver` is now that
interface; five test fakes widened). Eval is has-only and fails closed when unresolved;
the lock is `LockSkillLevel` on the carrier, value 1, with `Have` answering the capability
(0/1) rather than the carrier's level. `describeCondition`'s "learn Wisp Powder (0/1)" is
the old-client English fallback, like the five other kinds: the current client words a
locked row from the wire lock data whenever the row has a text id or skill name, so **no
lang key** was added. D15: `api/interaction-vocabulary.json` (`conditionKinds`, sorted)
from `items/mobs/vocabulary_test.go` under `UPDATE_INTERACTION_VOCABULARY=1`, with its
staleness pin. D16: `validate.mjs` and `app.js` read the kinds (and the capability names)
through `buildIndex`'s `extra` (`readValidatorVocabulary` on the server side, `/api/data`
serves `interactionVocabulary` to the browser); the condition form and the validator gain
`skill_level` (skill + level) and `capability` (the dropdown). The add-content skill and
`manual-content-authoring.md` name both regen commands (L18) and the condition.

**Pins.** CE1's four Fly-row test bodies are unchanged and pass. Three CE1 lines moved
from `Skill` to `Carrier` with the field: the campfire fixture
(`interaction_campfire_test.go:36`), the loader pin (`interaction_test.go`
`ParsesTheCampfireRows`) and the content invariant (`interaction_content_test.go`, which
now also asserts a Fly row teaches nothing). No shipped content uses the condition (L16);
the optional debug-world node was not added.

**Verified.** Go full suite 0 `FAIL`/`--- FAIL`/`panic` lines, 40 packages ok, `store` and
`accounts` ran against `aura_test` · vitest 102 files / 2068 tests · typecheck clean ·
`cp-defs` then `aurad -validate` 0 findings (embedded and `-content api`) · editor smoke 0
findings · skill-inventory 0 problems · editor unit tests 0 findings (seam, save path) and
`node --test` 6/5/4 pass · a `skill_level` and a `capability` node gate through the JS
validator and the real seam: both clean; `capability: "swim"` refused by both with the
same words · `ce3-fly-chain` 11/11 · `c3-flight-client` 40/44: the lock legs 00a ("Fly -
locked: learn Wisp Powder") and 00b pass. The four reds: 0, 2a1 and 4e are recorded in its
coverage row as red at HEAD before CE1; 6f is recorded there as venue-sensitive (the flyer
lands on the fire, east is blocked); 5c, also recorded red, passed this run. An appearance
item may parse the condition too (it shares `ResolveCondition`), but no test covers its
unlock, so the manual does not offer it.

**Review pass (before the commit).** An adversarial read of the whole diff found the CE4
defect class once more: inserting `RequiredCapability` above `IsCampfireKind` left
`IsCampfireKind`'s one-line doc on the new method (moved back), and
`ResolveSkillCondition`'s doc still said it handled skill_level only (now names the
capability). The JS validator was stricter than `ParseCondition`: it refused a blank
`skill`, a `value: 0` or a blank `capability` key that Go reads as absent, and compared
names untrimmed; it now trims and reads blank/zero as absent, as Go does. Re-verified
after: Go full suite 0 `FAIL` lines, 40 packages ok, `store` + `accounts` against
`aura_test` · `aurad` rebuilt, `-validate` 0 findings (embedded and `-content api`) ·
smoke 0 · inventory 0 · `node --test` 1/6/1/5/4 pass · the seam probe again clean for both
kinds, "swim" refused by both. Frontend untouched by the pass (vitest not re-run).
**Schema: DB none · wire none · conf none · content none (vocabulary +1 condition kind) ·
fixture +1 file · lang none.**

### CE4 - built 2026-12-05 (R24: same session as CE5, CE4 verified first)

**Red first.** `skill-inventory.mjs` 3 problems (`packIcon` and `capability` neither
rendered nor skipped; WispPowder an unknown category), `smoke.mjs` 3 findings (no
`visualTriggersByCategory` row for `character`; no `SKILL_PRESENTATION` entry for
`capability`; the stale CityGuard/Taunt teaching row). The skills fixture pin failed on the
two new keys before regeneration.

**Built.** `lockedGateRow`'s doc block moved back off `lockedFlyRow`
(`sys/interaction.go`). `undressableCategories` (camp, character) is one var in
`skills/visual.go`, read by `vocabulary_test.go` and `visual_test.go`; the fixture gains
`capabilities` and `undressableCategories`. Smoke skips the fixture's
`undressableCategories`. The inventory builds one table per `vocabulary.categories` entry
(labels from `CATEGORY_LABELS`, which gains `character`; a category without a label fails
the run), with a generated count line and per-category notes; the icon cell shows
`packIcon` beside `icon`; an entry's effects cell shows its capability. `capability` is a
`select` over `capabilities` in the editor's category block for a character entry (blank
deletes the key). The editor test's teaching row is now FrontCaptain → Vanguard (a plain
`teach`, read from content); Taunt keeps its RallyDrummer check.

**Found on the way.** The inventory classified every file below `api/skills/` as mob-only,
so the six campfire traits sat in the mob table and the camp table read 0; the split is now
`api/skills/mobs/` only, and a camp trait's source reads "Campfire points" instead of
"Cheat only". A full save of `damage.json` rewrites its hand-laid `visual` block onto one
line (semantically equal, older than this chunk, not touched). Camp files cannot be saved
from the Skills tab (the path guard allows `api/skills/<slug>.json` only), also older.

**Verified.** inventory 0 problems (writes the doc) · smoke 0 findings · Go `skills` +
`sys` ok (`-count=1`) · `go build ./...` · WispPowder through `saveSkill` with the real
seam: saved, byte-identical. **Review pass (before the commit):** the camp category was
typed twice in the inventory (the "Campfire points" source and the sourceless filter), now
one `isPointBought` helper; `CATEGORY_LABELS`'s comment still claimed the plan's sidebar
order (Auras · Cooldowns · Passives), but the sidebar reads the fixture's order and the key
order is only the inventory's table order, so the comment now says that. Inventory 0
problems, smoke 0 findings after it. **Schema: DB none · wire none · conf none · content
none · fixture +2 keys.**

### CE1 + CE2 + CE3 - built together 2026-12-03 `96571f45`, PO-tested locally 2026-12-03

One session, all three chunks (R15), one commit.

**CE1, server.** `skills/character.go`: the `character` category (`IsCharacterEntry`), the
closed `Capability` enum (`fly` only), `parseCharacterEntry` (maxLevel exactly 1; a capability
only on an entry; unknown names refused; no effects, no `campTrait`), `SkillComponent.HasCapability`
(walks the spellbook) and `CapabilityCarriers` (lowest id first). Loader refusals: an entry as a
kill drop (`mobs/definitions.go`), a recipe result or ingredient (`recipe.go`). Allowed doors:
`teach_skill`, an ascension pick, a milestone, the SKILL/WIZARD cheats. Both Fly gates ask
`HasCapability(fly)`: the campfire Fly row is presented locked with the carrier's `SkillID` and a
`SkillLevel 1` lock reason and its click is refused in `applyGrant` (`sys/interaction.go`), and
`tryStartFlight` returns without it (`core/input.go`). A campfire `fly` grant resolves its `Skill`
to the lowest-id carrier at load and hard-fails when none exists (`mobs/interaction.go`).
Content: `api/skills/wisp-powder.json` (id 185, `packIcon` magic-dust), `api/ascension/wisp-powder.json`
(ungated) in both stones' `rewards`; the heir derives it at join through `seedBloodlineUnlocks`.
Pins: `TestContent_EveryCapabilityHasACarrier`, `TestContent_TheFlyCapabilityIsTaughtInPlay`,
`TestJoinSeedsTheFlyCapability` (first life, heir, persisted rejoin), the ascension census at 9.

**CE2, client.** A Character tab after Campfire (hidden until the first entry, R12), no spend
controls, no equip selection; the tooltip subtitle is "Character entry" with no level; a
`SkillLevel` lock of value 1 reads "learn {skill}" (`lock.skill-known`), so the Fly row says
"Fly - locked: learn Wisp Powder". **PO follow-up 2026-12-03:** the fifth tab overflowed the
26rem book; the book is now **30rem** [PLACEHOLDER], one tab row in both languages (measured:
English 362 px, German 411 px of 426).

**CE3, the chain (D12, agent draft, R14).** `light-feet` (L9, Pim → Fennick), `wisp-dust` (L12,
6 Wisps, back to Fennick), `powder-for-pim` (L12, back to Pim, whose turn-in teaches WispPowder).
Two-row offer nodes everywhere (a trailing offer on a turn-in breaks
`TestContent_EveryQuestOfferRowLeavesWithTheAccept`); Pim's root row is `lockedWhenGated`, so a
low character sees the level-9 signpost. XP by the quest rule: 645 / 1114 / 1114 [PLACEHOLDER].
`mob.Wisp.name` gained its ICU plural (D24). en + de; the text is a draft for the PO or Annie.

**Findings that outlive the chunk.**
- `c3-flight-client` had drifted (the fires moved in `world.json`, fresh characters no longer
  join at `spawnpoint-1`): it now reads fire positions from `world.json` and warps by id. Its
  remaining reds (0/2a1, 4e, 5c; 6f venue-sensitive; 2b2-2b4 flaky) are the same on a HEAD
  worktree without CE1 (verify skill, known-inconclusive list).
- A kill quest's mob needs its plural before the quest is authored (Wisp had none).

**Verified.** Go 40 packages ok, 0 FAIL (DB tests skipped, no schema change) · vitest 2068/0 ·
typecheck 0 · `extract-english --check` clean · `-validate` 0 findings (main + debug) ·
`ce3-fly-chain` 11/11 (new, real Wisp kills) · `c3-flight-client` 39/44 (both lock legs pass,
the rest as HEAD) · `c2a-ascension-site` 49/49 · `ct2-camp-tab` 19/19 (updated to five tabs,
one row in both languages) · `woods-w123` 13/15 (Illias and Zacharias, untouched) · PO played the
lock, the chain and the ascension pick locally.

**Schema: DB none · wire none · conf none · content +1 category +1 skill +1 ascension entry, both
site lists, +3 quests, rows on Gnome1 and Fennick · lang en + de (entry, chain, Wisp plural, 3 UI keys).**
