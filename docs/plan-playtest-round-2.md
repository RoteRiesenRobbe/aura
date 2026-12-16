# Plan: Playtest round 2: fixing what the PT-1206 playtest found

**Status: APPROVED 2026-12-07 (designed 2026-12-06, planning session, PO in chat). R1-R4
RULED (plus the slice plan's R75-R79, cited), D1-D9 approved. RT1 walked
through with the PO 2026-12-08: R5-R10 (D1 superseded, D2 struck, D3 sharpened). RT1 DONE
2026-12-08 (§11). RT2 walked through with the PO 2026-12-09: R11-R16 (S7 leaves the plan);
RT2 DONE 2026-12-10 (§11). RT3 built 2026-12-11 with R19-R21 (§11), PO look owed. RT4
walked through with the PO 2026-12-13: R22-R30 (D5's auto-equip withdrawn, F20 reversed);
RT4 split in two: RT4a (server + content: R22, R23, R25) DONE 2026-12-13 with R31-R32 (§11),
RT4b (the client half: R26-R30) planned 2026-12-13 with R36-R39, DONE 2026-12-14 with
R40-R41 (§11).** §7 answered 2026-12-13 (R33-R35). Nine chunks (§5), ordered by
severity (no playtest date, PO 2026-12-06); RT1-RT5 done (RT5 walked through
2026-12-14: R42-R53; built R54-R59; DONE 2026-12-16, §11); RT8 next.

**Owns:** every `docs/feedback.md` PT-1206 row whose door is "plan", except the rows another
plan owns (§1.2). **Builds on:** `plan-vertical-slice.md` R75-R79 (the debrief rulings),
§5.3 (round 1, the same pattern). **Amends:** VS R66 (narrowed by VS R77), the campfire
traits respawn rule (VS R76), the passages plan's touch areas (VS R78).
**Schema (as designed):** DB none · wire +cast fields on other actors (RT9 only) · conf
+1-2 optional keys [PLACEHOLDER] · content edits (skills, mobs, quests, one new NPC) · zone
edits (RT2, RT5, RT8) · lang en+de.

⚑ Line references pinned 2026-12-06 at `fe6380e5` (main); re-verify before relying on them.

---

## 1. What this is

The 2026-12-06 playtest (PT-1206: 9 outside testers, live `20aac683`, version A) produced 66
notes, 2 ideas and 8 server findings (`feedback.md` PT-1206 F1-F68, S1-S8). Round 1
(2026-11-22) became the slice plan's PF1-PF7; round 2 gets its own doc because the slice plan
is released and long. This plan turns the "plan" rows into chunks a session each, worst
first.

### 1.1 What already exists and is reused

- **Ascension handover:** `AccountFlow.ts:344` reloads the page after an ascension; the
  leave-page confirm lives in `Game.ts:567` (`window.onbeforeunload`, skipped under
  `&develop`).
- **The own cast bar:** `Backend.ts:543` + `HUD.updateCastBar`; cast scalars are carried for
  the own player only (`SnapshotFactory.ts:114`).
- **Discovered campfires** are persisted (`game.character_campfires`, migration 000002);
  `player.HomeCampfire()` (`player.go:575`) is today's respawn point.
- **Aggro range** is authored per species (`body.aggroRadius`, e.g. wolf 3, boar 1.5).
- **Loadout** slots persist (`game.character_loadout_slots`); equip is client-sent
  (`HUD.ts:603` `tryEquipPending`, server `equip.go`).
- **Call the Flock** (`25ed7eac`), the new sheep reward, is pushed but not deployed.

### 1.2 Rows owned elsewhere (cited, not rebuilt)

| Row | Owner |
|---|---|
| S8 logging gaps | `plan-event-log.md` E1 (proposed before the next playtest) |
| F2 title theme late | `plan-audio.md` C1 (the §19 loading fix) |
| F45 Warlord kited into the city | `plan-mob-tether.md` (designed, unbuilt); the Warlord's placement is temporary |
| F18 controller | `plan-gamepad-support.md` (designed, unbuilt); the row stays a watch item |
| F9 hooded portraits, F31 corpse art | `plan-appearance.md` C0b / D46 (art-blocked) |
| F15 Damage 1→2 shows no change | not a chunk: Q1, a separate discussion (R2) |
| F10-F13, F17, F18, F67, F68 | watch items (feedback rows; backlog entries at this plan's wrap) |

## 2. PO rulings (2026-12-06)

Cited from the slice plan's debrief: **VS R75** quest progress stays shared, a helper who
misses credit is a bug · **VS R76** respawn at the nearest discovered campfire; rest buffs
stay on the placed fire · **VS R77** the underworld exit into the city goes · **VS R78**
every entrance uses E · **VS R79** levelling slows, the stone stays at 16 in about 2 h.

- **R1 - Round 2 is its own plan doc** (this one), not a slice-plan section.
- **R2 - F15 is tabled.** The PO liked none of the offered fixes (a rule over every skill,
  Damage only, show decimals); it needs a bigger discussion (Q1). No chunk touches skill
  growth until then.
- **R3 - A newly learned passive equips itself into a free passive slot, and a slotted
  passive can be removed** (F35, F53). No tutorial text.
- **R4 - Castbars are in round 2, last** (F64, F66): others' castbars with the spell's
  name, and a visible wind-up on the Big Spider's stun.

**RT1 walkthrough (PO, 2026-12-08, choice prompts before the build):**

- **R5 - F61: the leave-page confirm goes entirely** (amends D1). No `onbeforeunload` at
  all; a closed tab leaves, and the saved character is there on the next join.
- **R6 - F41 is not fixed in round 2** (strikes D2). The fade is presentation only (the
  server moves the player at once; the client is blind about 0.4-3.4 s); no protection is
  tied to a visual. Watch item until the event log shows where arrival hits happen.
- **R7 - F24: names and markers are as visible as the token** (sharpens D3). In partial
  darkness, where the token can be made out, its name, E and quest marks show in full;
  only where the token cannot be seen at all are they hidden.
- **R8 - F30: Remains draw no Focus bar**, the Signpost precedent (`Mobs.ts`
  `hasHealthBar`, passages Q9: "nothing can hurt it, so a health bar only lies").
- **R9 - F29/F59: repro first, then the root fix; keep digging inside RT1.** The PO's
  screenshot (2026-12-06, outdoors by the Bears-at-the-Walls area) shows a "+88 XP"
  floating text burned black and blurred into the world under the walls AND into the
  minimap's fog of war. Other instances may not have been XP numbers (PO). ⚑ Corrected at
  RT1 (2026-12-08): the carrier is the Pit's terrain BLEND MASK (black, no texture), not a
  fog or darkness texture; the cause is Pixi 8.4's texture GC on pooled textures (§11 RT1).
- **R10 - F29's fix exempts pooled textures from the GC only** (PO 2026-12-08, after an
  adversarial look): not the whole GC off (up to ~170 MB of ground + icon textures would
  stay resident, a phone risk), not a Pixi upgrade inside RT1 (its own chunk if wanted).
  F29/F59 stay a watch item until the next playtest shows clean ground.

**RT2 walkthrough (PO, 2026-12-09, choice prompts before the build; code facts pinned at
`6186337a`):**

- **R11 - F22: repro first, then fix.** Nothing in the client paints a white icon
  background; the suspect is a `:focus`/`:active` state a right click leaves behind
  (`resetFocus()` runs on a left `click` only, `Game.ts:547`). Right-click every icon
  surface in a real browser (action bar, spellbook, loadout, buff tray, HUD tiles), fix the
  state that sticks, pin it in vitest.
- **R12 - F26 is about walk-over props drawn over the character, not trees.** Trees stay
  above players by design (`Game.ts:464`). A prop's draw layer is per placement; only
  `props.underfoot` draws below characters. Every walk-over placement moves into
  `props.underfoot` in the zone files (data only, no code): BerryBush 5, Bush 65, Bedroll 9,
  BrokenCrate 13, BrokenFence 4, Stretcher 4, RubbishHeap 4, Chains 5, Fish 3,
  WreckDebris 2, GraveMound 1, Remains 1 (counts across all zones, 2026-12-09). What you
  walk UNDER stays above: LazaretTent, LeanTo, SlumTent, roofs, CaveMouth, CemeteryGate. The
  same edit moves the blocking props stray on the canopy layer back to `default`: Barrel 2,
  Boulder 2, SackPile 1, Rowboat 1. New placements are the author's call (a line in the
  content manual), no enforcement.
- **R13 - F40 is the Mausoleum's stairs.** The hidden `stairs-down` exit in `city-hub`
  (-7.6, -7, to `tunnel-east`) sits about 0.7 m in front of the Mausoleum's edge (body 4x3
  at -7.6, -9.2); it moves flush against the door. Not the CryptEntrance placeholder.
- **R14 - F49 (VS R75): cause first, then a narrow fix.** Quest credit and kill XP are one
  rule (`mob.go` `forEachCredited`: hitters, healers of a hitter within 10 s, active-aura
  presence within 8 m). A red Go test per suspected gap (a buff-only helper, a heal older
  than 10 s, a mob that regenerates before it dies and wipes `participants`); fix only what
  is a bug, keep the rule's shape, XP and quest credit stay one rule.
- **R15 - F52/F55: an aspect audit.** Nothing scales x and y differently by screen size
  (uniform zoom, 18 m width cap); squish can only come from a prop sprite whose baked aspect
  differs from its body (`Props.ts:207`). A content test compares every prop's sprite aspect
  with its body, the mismatches are fixed, the flagged ones are looked at in the walk.
  Ultrawide (wider than the 18 m cap) stays out. Answers Q6.
- **R16 - S7 (chat spam) leaves round 2**, sender logging included: parked until a full
  list of "chat protection" features is drawn up. The event log (E1) records chat with its
  sender anyway. Answers Q9.

**RT2 build (PO, 2026-12-09, choice prompts):**

- **R17 - R14's first-tick gap is measured before it is fixed.** A kill on the tick its
  fight opens credits no presence bystander (§11 RT2); no code change until the event log
  (E1) shows how often kills land on their first tick.
- **R18 - R11 (F22) closes as not reproduced**: a watch item for the next playtest (ask
  which icon and browser). The harness's side finding, a right click acting as a left
  click on the HUD, is filed in `feedback.md`, not built in RT2.

**RT3 build (PO, 2026-12-11, choice prompts):**

- **R19 - D6 cuts quest XP AND kill XP by about 40 %** (answers Q2, after "measure
  first"). The measurement: every quest paid exactly half a level at its quest level
  (`TestContent_QuestXPBudget`); the quests up to level 15 paid 25,080 XP against level
  16's 21,611, so quest XP alone passed the stone. Testers at 17-20 had about 38-46k,
  estimated 60 % quest and 40 % kill XP; landing near 16 where they reached 19 needs about
  40 % less in total, and a kill-only cut cannot get there. Built: every quest row pays 0.6
  of its half-level price (0.3 of a level), `killXP.base` 20 → 12 (~25 at-level kills per
  level, was ~15). The level curve is unchanged (L7). [PLACEHOLDER, re-measured by the next
  playtest's event log]
- **R20 - D7's grace as proposed** (answers Q4): 5 s [PLACEHOLDER]. The aggro half
  (level ≤ 5, cap 1.5) was built as a per-species content cap, then replaced by R21.
- **R21 - Aggro range shrinks with the player's level over the mob's, like WoW** (amends
  D7's content half; PO 2026-12-11, after the per-species cap left an L5 Bear and DireWolf
  out): every level the player is above the mob takes 10 % off the authored
  `aggroRadius`, floor 50 % [PLACEHOLDER both]. Shrink only (a lower player meets the
  authored radius), proactive acquisition only, the sensor keeps its size. The content
  caps are reverted (PO): GiantRat 2.2, YoungWolf 3, SandClamper 2 stand.

**RT4 walkthrough (PO, 2026-12-13, choice prompts before the build; code facts pinned at
`f2bd5868`):**

- **R22 - D4: nearest discovered fire, and interiors measure from their exit.** A death
  respawns at the discovered permanent fire nearest the death spot, straight line, in the
  death's own zone. ⚑ The interiors (Kobold Cave, Underworld, Spider Den, Wolf Den, Barn)
  sit at zone origins thousands of units off the surface and hold no fire (only the tunnel
  has one, `underworld-1`), so a plain straight line sent every cave death to the tunnel. A
  zone with no discovered fire measures from the far end of its exit nearest the death.
  Nothing discovered anywhere: the start. No guard against a fire beside the fight: the
  shorter corpse run is the point of F50. The bind no longer picks the respawn.
- **R23 - Q3: the bind stays, and a quest teaches it** (answers Q3, builds F44). The bind
  keeps login, Recall, HOME and the map's home marker. Flora (2 m from `spawnpoint-1`)
  offers **"Warm by the Fire"** from arrival (level 1, beside her other root rows).
  Stage 1: bind at the fire. Stage 2: back to Flora, who says in one line that a fallen
  player wakes at the nearest fire found and that Recall leads home to this one. Reward 0.3
  of a level at L1 [PLACEHOLDER]. Binding counts through a **quest row that binds**: a
  quest-led option may also carry `bind_restock` (today's loader refuses it, campfire rows
  stand alone), and while the stage is current that row replaces the fire's plain Bind &
  Restock row, wearing the `?` glyph through QI1. The text is drafted at the build for the
  PO to read (player text tone).
- **R24 - No hovers on the fire's rows for now** (Bind & Restock, Restock, Fly): see
  whether the quest and the help panel are enough.
- **R25 - Rest buffs at permanent fires too** (reverses the F20 ruling of 2026-12-06,
  amends VS R76 and campfire-traits R20). Resting in a permanent fire's heal ring gives the
  player **their own** chosen rest traits, 5 min, refreshed while they stay, strongest
  wins. A placed Camp is unchanged: its owner's buffs, for everyone resting there. The
  rest time drops from 5 s to **2 s** at every fire, Camp included [PLACEHOLDER].
- **R26 - F19: a "Campfires" section in the help panel** (permanent fires vs your Camp,
  respawn at the nearest found fire, rest buffs at both). No other explanation surface.
- **R27 - D5's auto-equip is withdrawn** (amends R3's first half). Instead, a small
  first-passive tutorial: while the player owns a passive and has none slotted, the first
  passive slot glows and a bubble "New passive available" points at it (reuse a tooltip or
  HUD notice element if one fits). Clicking an empty slot with nothing picked opens the
  spellbook on that kind's tab; clicking a skill there equips it into that slot. The
  condition is derived, nothing is persisted.
- **R28 - F53: a click on a filled passive slot empties it** (nothing picked in the
  spellbook; not in combat, like every loadout change). Same on phone.
- **R29 - F51: a slotted passive with a drawback draws one red always-on circle in the
  buff tray**, as an active aura's drawback does (amends the PO's 2026-10-22 "passives draw
  nothing" for drawbacks only).
- **R30 - F27: the red sword goes; red text "In combat" sits bottom right instead** (en+de).
  The native `title` goes with the icon.

**RT4a build (PO, 2026-12-13, choice prompts after the harness):**

- **R31 - Any fire completes "Warm by the Fire"'s first step.** Every fire shares the
  Campfire definition, so while the stage runs every fire offers the binding row and wears
  the yellow `?` overhead (not on the map: the map's markers read zone spawns, and no fire
  is one). Accepted; the journal says "a campfire" (en+de).
- **R32 - Death no longer costs the rest buffs** (amends campfire-traits D11). With R22 and
  R25 a respawn lands in a permanent fire's ring, which gives the player's own buffs back
  after 2 s; a login at the bound fire does the same. Accepted as is.

**Open calls answered (PO, 2026-12-13, choice prompts):**

- **R33 - Q7 (F48): two stuck mobs, found from the PO's memory:** a wisp in the bog inside
  a wall or untraversable ground, and a goblin (kobold) in a cave. Zone loading refuses a
  spawn inside a blocking structure, but not one on a prop or a wander radius reaching into
  either. Parked: the PO checks both on live once round 2 is done; no sweep before that.
- **R34 - Q8 (VS R78): convert, retire nothing** (amends D8). Every existing touch-area exit
  becomes a talk exit (E). The touch-area kind and its code stay as they are; nothing is
  removed. A zone edit only, so the passages plan is unchanged.
- **R35 - Q1 (F15) gets its own session** after this one; it stays out of round 2.

**RT4b planning (PO, 2026-12-13, choice prompts):**

- **R36 - R28's unslot is an explicit wire field** (amends RT4's "wire none"). The server
  picks the slot array from the skill, so "skill 0" cannot name one. `Equip` gains a
  trailing `unequip: bool` (default false, so old clients stay valid); with it set, the
  server empties the slot when it holds that skill, combat lock unchanged. The client sends
  it on a click on a filled passive slot with nothing picked.
- **R37 - R27's empty-slot click covers all three kinds**: an empty aura, passive or
  cooldown slot clicked with nothing picked opens the spellbook on that kind's tab and
  remembers the slot; a row click there equips into it. Hotkeys on an empty slot stay inert.
- **R38 - R27 on phone: the ☰ button glows** (the existing breadcrumb), then inside the
  sheet the first passive slot glows and carries the bubble.
- **R39 - R30 on phone: "In combat" stays top right** under the buff tray; "bottom right"
  is the desktop placement.

**RT4b build (PO, 2026-12-14, after a look at the running build):**

- **R40 - the hint reads "Passive available"** (no "new"), German "Passive Fähigkeit
  verfügbar".
- **R41 - the hint wears the hover tooltip's look:** its panel and its title type, no
  speech-bubble tail.

**RT5 walked through with the PO, point by point (2026-12-14):**

- **R42 - F8: "Fokus" wherever German means the bar**: the HUD bar, help, tooltips, the
  refusal, `Kraftbonus` → `Fokusbonus`; the glossary row in `manual-localization-de.md`
  changes with it. The two everyday "neue Kraft" dialogue lines (Lionett, the Village
  Healer) stay.
- **R43 - F34: `tooltip.stat.costs` reads "All Focus costs"**, no colon, like its
  neighbours ("All damage", "Max Focus"); German "Alle Fokuskosten".
- **R44 - F57: both "Rest at a real campfire" lines become "Restock at a campfire"**: the
  Camp button's tooltip and the help panel's skill-kinds text; German follows the
  campfire panel's existing Restock word.
- **R45 - F62: a proposed list, approved name by name.** The build drafts flavour names for
  the slice's quest and NPC unlocks whose name does not fit their source (First Aid →
  Healing Tea is the model); the PO rules each before it is built. Ids never change (L2).
- **R46 - F16: two quests.** Flora offers a new talk quest ("Find Henrik"), handed in at
  Henrik, so he wears the yellow `?` on the map and overhead (a talk_to objective draws no
  marker today). Henrik then offers `meat-for-dinner` (`!`): kill 5 stags, hand in at
  Flora. `meat-for-dinner` keeps its id (L3); a character already running it keeps hunting.
- **R47 - F16's XP: the two quests split `meat-for-dinner`'s current reward**, so RT3's
  levelling pace stays unchanged.
- **R48 - F5: Henrik offers a quest row and teach.** While a quest runs at him, one row
  ("Flora sends me") carries the knife joke and the stag tip; otherwise "teach me" only.
  "How do I hunt a stag?" goes.
- **R49 - F36: every city-bound line names Dionsburg and the way** (direction plus road or
  landmark); the build drafts all of them, the PO reads en + de before the commit.
- **R50 - F37: the Sorrowfen lines say where it lies from Dionsburg, plus one new short
  breadcrumb quest** from a Dionsburg giver into the fen, its quest level checked against
  the fen's (14-15). Map hover names stay RT6's half.
- **R51 - F32: the soldiers and the sheep get lines.** `ArmySoldier` (19 placed) gets a
  small pool of one-liners; `Sheep` (11) one line. A content test pins that every friendly
  placed mob is talkable.
- **R52 - F65: a teacher in St. Dion's Cathedral, no quest.** A new NPC teaches Heal plus
  one or two heals at fitting levels; the Hermit keeps teaching Heal.
- **R53 - F14: Call the Flock goes live with RT5**: one deploy for RT1-RT5 after the PO's
  look at RT5.

**Settled during the RT5 build (2026-12-14).** The PO ruled the names (R54), one shared
soldier line and city soldiers only (R55), Caspian's name and bust (R56), the City Guard as
the fen giver (R57) and "small XP, taken from the hunt" (R58). The rest are the build's
choices, placeholders for the PO's read: Caspian's spot and levels, the fen quest's level 12
and 668 XP, the 30/60 split, the CitySoldier's class and footman bust, and R59.

- **R54 - R45's list as ruled**: First Aid → "Healing Ointment" / "Heilsalbe", Summon
  Companion → "Shepherd's Dog" / "Hirtenhund"; Recover and Strong keep their names. Owed to
  the PO's read: Lionett still brews "a special tea" and teaches the Ointment.
- **R55 - R51 as built: one shared line, city soldiers only.** "Hail, adventurer." / "Sei
  gegrüßt!" A conversant must be unattackable (entity-model D5), and the front's
  `ArmySoldier`s fight orcs, so a new `CitySoldier` (townsfolk, speed 0) takes the 9
  Dionsburg posts and the 10 at Umberwood and Southgate stay mute. It draws with the
  `CityGuard` class (the npcs layer, under walkers) and the ArmySoldier's footman bust, so
  both soldiers share one face. The friendly-actor
  test skips actors on the Action layer (attackable ones). The sheep's "Baa." / "Mäh." talks
  at 2.0, inside its 2.5 run radius, so herding is unchanged (`herd-h1` 4/4); it supersedes
  the 2026-09-20 "the sheep authors no interaction" note.
- **R56 - R52 as built: High Priest Caspian**, standing in the cathedral's south transept,
  bust PONETI Human_58 (`portrait-mitred-bishop`), teaches Heal at 3, Revive at 8, Sanctuary
  at 12.
- **R57 - R50's quest: `word-from-the-fen`**, offered by the City Guard from level 12
  (a `minLevel` gate; the mobs at Hedda's edge of the fen are 11-12), handed in at Hedda,
  668 XP.
- **R58 - R47's split**: Henrik pays 30 for `find-henrik`, Flora's `meat-for-dinner`
  turn-in drops 90 → 60. Flora's offer node also gates on `find-henrik not_started`, so
  she stops offering the errand once it is taken (pinned in the walk test).
- **R59 - the Governor stands in the Town Hall**, not the cathedral: the Town Crier's line
  and the `he-who-cried-wolf` journal said "cathedral" and are fixed with R49's pass.

## 3. Design

### D1 - The leave-page confirm never fires on a reload the game starts
⚑ **Superseded by R5 (2026-12-08): the confirm is removed outright**, which covers every
reload at once; the text below is the original design.
The game's own reloads (ascension, language switch, account settings, the account flow)
first drop the confirm, e.g. one `allowLeave()` that clears `onbeforeunload` and is called
before every `location.reload()`. Fixes F61 at the root rather than for ascension alone.

### D2 - No damage during a passage transition
⛔ **Struck by R6 (2026-12-08): not built.** Kept for the record.
While a player's travel fade runs, the server treats them as not targetable (the same gate
flight or GOD use, for the transition's ticks only). F41.

### D3 - Overhead badges draw above darkness
⚑ **R7 (2026-12-08):** "above darkness" means fully readable wherever the token can be
made out; where the token is unseen (full darkness), name and badges hide with it.
The E badge and the quest marks render on a layer above the darkness overlay: if the NPC's
token is visible at all, its badges are too (F24). Prerequisite for R78.

### D4 - Respawn at the nearest discovered campfire [from VS R76]
On death, the respawn point is the discovered permanent campfire nearest the death position
(placed camps excluded); `HomeCampfire` keeps meaning "where Fly/HOME go" until Q3 says
otherwise. Placed fires and the darkness of the debug world are tested explicitly.

### D5 - Passive auto-equip and unslot [from R3]
⚑ **Auto-equip withdrawn by R27 (2026-12-13)**; the unslot is R28 (a click, not a context
action). The text below is the original design.
At learn time (milestone, teacher, quest), a passive goes into the first free passive slot
and a notice names it; a full loadout leaves it in the spellbook as today. Unslot: the
slot's context action sends an equip with "empty". Server-side at learn time, so the loadout
persists through the existing table.

### D6 - Levelling target [from VS R79]
Cut XP until a fresh player reaches about 16 at about 2 h on the slice route [PLACEHOLDER].
Measured with simharness first, then the next playtest's event log. Gains are cut (quest
and/or kill XP); the level curve never changes (saved characters keep their levels).

### D7 - Respawned mobs wait before aggroing
A freshly respawned mob ignores players for N seconds unless hit [PLACEHOLDER 5 s] (F28).
Low-level mobs (level ≤ 5 [PLACEHOLDER]) get a smaller aggro radius via content, not a new
rule (F42). ⚑ Superseded by R21 (2026-12-11): a level-relative rule, no content caps.

### D8 - E everywhere [from VS R78]
Every touch-area exit becomes a talk exit. **R34:** the touch-area kind and its code stay;
only the placed exits change, so the passages plan is untouched.

### D9 - Others' castbars [from R4]
Other actors' cast progress and skill id go on the wire; a small bar with the skill's name
under their token. The Big Spider's stun gets a cast time [PLACEHOLDER 1.0 s] so the bar
telegraphs it.

## 5. Chunks

Order: RT1 → RT2 → RT3 → RT4 → RT5 → RT8 → RT6 → RT7 → RT9. One session each. RT5's F14
part (deploy Call the Flock) can go any time with a content deploy.

| # | Chunk | Rows | Contents | Size | Schema |
|---|---|---|---|---|---|
| **RT1** | Critical bugs | F61, F24, F29/F59, F30 | R5 remove the leave-page confirm; D3/R7 names and badges as visible as the token; R9 text burned into fog/darkness textures (repro first, root fix); R8 no Focus bar on Remains. (F41 out, R6) | M | DB none · wire none · conf none · content none |
| **RT2** | Small bugs + credit | F22, F26, F40, F52/F55, F49 | R11 white icon background after right click (repro first); R12 walk-over props below characters (~116 placements to underfoot, 6 canopy strays to default); R13 the Mausoleum stairs flush; R15 prop aspect audit; R14 helper quest credit (VS R75, cause first). S7 out (R16) | M | DB none · wire none · conf none · zone layer moves + 1 exit move |
| **RT3** | Balance | F46/S2, F28, F42, F58 | D6 XP cut (simharness, guardrails updated); D7 respawn grace + low-level aggro radius; the Warlord's dot removed | M | DB none · wire none · conf +1 optional (grace) · content XP + aggro + 1 skill |
| **RT4** | Onboarding + campfires | F50, F35, F53, F27, F51, F19/F44, F20 | R22 nearest-fire respawn (interiors via their exit); R23 bind quest "Warm by the Fire"; R25 rest buffs at permanent fires, rest 2 s; R26 help section; R27 first-passive tutorial + empty-slot click; R28 unslot by click; R29 drawback circle; R30 "In combat" text | M-L | DB none · wire +1 field (RT4b, R36) · conf none · content +1 quest, Flora + campfire rows · lang en+de |
| **RT5** | Words + quests | F8, F34, F57, F62, F5, F16, F36, F37, F32, F65, F14 | Fokus; "All Focus cost:"; "Restock at a campfire"; flavour names (First Aid → Healing Ointment, ids unchanged); Henrik split + fewer options; breadcrumbs to the city and the Sorrowfen; one-liners for every friendly NPC; a heal teacher in the church; deploy Call the Flock | M-L | DB none · wire none · conf none · content +2 mobs (CitySoldier 144, Caspian 145) +2 quests + sheep line +1 pack icon · zone 9 soldier swaps +1 spawn · lang en+de (rulings R42-R59) |
| **RT6** | UI | F23, F43, F7, F25, F38, F6, F56, F37 (map half) | Spellbook: close button, equipped marks, skills with points to spend findable, drag and drop; quest rewards in the journal; summon time left; map: outline, zoom, place names on hover, player hover | L | DB none · wire maybe (summon expiry) · conf none · lang |
| **RT7** | Looks | F3, F4, F39, F47 | Human NPC tokens at player size; Harvest, Summon Companion (the dog) and Sunk Chest icons (PONETI) | S-M | DB none · wire none · conf none · content sizes + icon keys |
| **RT8** | World | VS R77, VS R78, F63, F48 | Remove the underworld exit into the city; D8 E everywhere; the Spider Queen lair smaller or filled; stuck mobs parked (R33) | M | DB none · wire none · conf none · zone edits |
| **RT9** | Castbars | F66, F64 | D9: others' castbars with names; the spider stun's wind-up | M-L | DB none · wire +cast fields on actors · conf none · content 1 cast time |

**In-game (PO), per chunk:**
- RT1: ascend on a live-like build without `&develop`, no browser prompt, the heir plays
  straight on; in a half-dark cave an NPC's name and E show in full, in a fully dark spot
  neither does; Illias has no bar; the R9 repro no longer burns text into fog or darkness.
- RT2: right-click icons stay clean; walk over bushes and floor clutter, still behind trees
  and under tents; the Mausoleum stairs line up; a helper gets credit; the flagged props
  look unsquished.
- RT3: a fresh character's pace to 10 feels slower; a respawn next to you does not attack;
  the Warlord fight without the dot.
- RT4: die far from your bind, wake at the nearest fire; die in a cave, wake by its mouth;
  do "Warm by the Fire" (the glowing row binds); rest 2 s at a permanent fire and get your
  own buffs; reach 5, the passive slot glows with its bubble, click it, pick Discipline;
  click it out again; slot the Lamp, see its red circle; fight, see "In combat"; read the
  help section.
- RT5: read every changed line in English and German; find Henrik by his `?`.
- RT6 to RT9: the listed looks, one browser pass each.

## 6. Test strategy

- **Go red first:** D4
  (nearest of three discovered fires, placed camp ignored, none discovered falls back to the
  start), D5 (learn with a free slot equips, full slots do not, unslot empties), D7 (grace
  boundary ticks; a hit ends it), R75's credit case once its cause is known.
- **vitest:** R5 (no `onbeforeunload` handler is installed), D3/R7 (badge and name follow
  the token's visibility: shown in partial darkness, hidden in full), R10 (a pooled texture
  is never collectable). ⚑ R8 has no vitest pin: a `Mob` needs a live `Game`, which jsdom
  cannot build (the Signpost precedent has none either); `rt1-checks.mjs` shoots it.
- **Content tests** derive, never hardcode: the Warlord's skills carry no `dot_aura`; every
  friendly NPC has a one-liner; low-level species' aggro radius ≤ the D7 cap.
- **simharness** for D6 (time to 16 on the slice route) with `guardrail_test.go` updated
  in the same change.
- **Harness:** a `verify` leg for the ascension → heir join without `&develop` (L1), and the
  E-badge-in-darkness venue (in daylight-free caves, L5).
- **Measure** in the ledger: D6's simulated time to 16; RT9's wire bytes per actor.

## 7. Open PO calls

- ~~**Q1 - F15: how a level-up shows** (R2): a separate discussion; nothing offered yet fits.~~
  Answered 2026-12-13 (R35: a dedicated session after this one).
- ~~**Q2 - D6: how much XP, and where:** quest XP, kill XP or both; proposed start: cut quest
  XP 30 % [PLACEHOLDER], re-measure.~~ Answered 2026-12-11 (R19: both, about 40 %).
- ~~**Q3 - With VS R76, is a bind still needed?** Proposed: binding keeps Fly/HOME only, and
  no bind quest (F44) is built; the onboarding explains placed vs permanent fires (F19).~~
  Answered 2026-12-13 (R23: the bind stays, a quest teaches it).
- ~~**Q4 - D7's numbers:** grace 5 s, low-level = level ≤ 5, radius cap 1.5 [PLACEHOLDER].~~
  Answered 2026-12-11 (R20: grace as proposed; R21 replaced the aggro cap).
- ~~**Q5 - F29/F59:** where exactly, and a screenshot?~~ Answered 2026-12-08 (R9).
- ~~**Q6 - F52/F55:** which screen size and browser showed the squish?~~ Answered
  2026-12-09 (R15: an aspect audit, no screen repro).
- ~~**Q7 - F48:** where were mobs stuck? (Or wait for the event log.)~~ Answered 2026-12-13
  (R33: a bog wisp and a cave goblin, the PO checks on live after round 2).
- ~~**Q8 - VS R78:** who tells the passages owner, and does their plan change or this one?~~
  Answered 2026-12-13 (R34: convert the exits, retire no code).
- ~~**Q9 - S7:** the chat limit's numbers, and a mute for the PO?~~ Answered 2026-12-09
  (R16: S7 leaves round 2 for a chat protection list).

## 8. Landmines

- **L1** The leave-page confirm is skipped under `&develop` (`Game.ts:567`): every local
  harness with `&develop` passes F61 while it is broken. Test without it.
- **L2** A skill's `id` never changes and `maxLevel` never drops (CLAUDE.md content rules);
  F62's renames are lang-only, en + de in the same change.
- **L3** Never rename a live quest or stage id: the Henrik split (F16) keeps
  `meat-for-dinner` and adds the new step around it; saved characters hold its ledger row.
- **L4** `api/zones/world.json` has one writer at a time (RT2, RT5, RT8 all touch it):
  never two of those chunks in parallel. A zone edit is half-live (restart after a save).
- **L5** Skill FX and badges draw below darkness today: look in daylight for FX, and in a
  real dark cave for D3.
- **L6** GOD refuses stun: test the spider wind-up (RT9) and the grace (RT3) with GOD off.
- **L7** D6 cuts gains, never the level curve: a curve change drops saved characters'
  levels (slice plan §5, line ~1049).
- **L8** A content edit does not invalidate the Go test cache (`-count=1`); without
  `-content ../api` the embedded copy is read (rebuild after any `api/` edit).
- **L9** The cheat token is server-side, yet SPEED/GOD/REVEALMAP ran during PT-1206 (S7):
  harness and PO characters must be excluded from any measured cohort.

## 9. Schema impact

- **DB:** none in any chunk (loadout, campfires and quest ledger tables already exist).
- **Wire:** none in RT1-RT8 except RT4b's `Equip.unequip` (R36); RT6 may add a summon
  expiry, decided at build; RT9 adds cast progress + skill id on other actors.
- **Conf:** up to 2 optional keys (respawn grace, maybe the cast-time default; the chat limit left with R16),
  all [PLACEHOLDER].
- **Content:** skills (Warlord, spider cast time), mobs (aggro radii, token sizes, a heal
  teacher), quests (Henrik's step, breadcrumbs), icon keys.
- **Zone:** the church entrance, the underworld city exit, the entrances' kind, the Spider
  Queen's lair, one NPC spawn.
- **Lang:** en + de for every new or changed line.

## 10. Cross-references

`feedback.md` PT-1206 rows · `plan-vertical-slice.md` §2 R75-R79, §5.3 (round 1) ·
`plan-event-log.md` · `plan-passages.md` · `plan-mob-tether.md` · `plan-gamepad-support.md` ·
`plan-audio.md` · `plan-appearance.md`.

## 11. Chunk ledgers

### RT1 - Critical bugs ✅ DONE 2026-12-08 `23db335f`, not deployed

**Rulings:** R5-R10 (PO walkthrough by choice prompts before the build, then R10 after an
adversarial look at the first F29 fix). D1 superseded (R5), D2 struck (R6, F41 is a watch
item), D3 sharpened (R7).

**Built (frontend only):**
- **R5 (F61):** the leave-page confirm is gone (`Game.ts`, with the dead `developEnabled`
  flag and its import). `LeavePage.test.ts` scans every client source for `beforeunload`.
- **R7 (F24):** `LabelDarkness.swallowsLabels` (full darkness only, `>= 1`) replaces
  `inDarkness`'s `> 0`; it is the one test behind `isHidden`, so names, E badges, quest
  marks AND floating numbers now show in partial darkness (Gloom 0.55, Canopy 0.35, Storm
  Sky 0.28). The authored dark circles already counted only their black core. Every cave
  exit door in the kobold cave, wolf den, spider den and barn stands in Gloom: those were
  F24's venues (no conversant stands in a dark atmosphere).
- **R8 (F30):** `Remains.hasHealthBar()` returns false, the Signpost precedent: Illias and
  the dead carter (the only two Remains) keep name and E, lose the bar.
- **R10 (F29/F59):** `PooledTextureGc.exemptPooledTexturesFromGc()`, installed first thing in
  `Game`'s constructor, wraps `TexturePool.createTexture` so every pooled texture is
  `autoGarbageCollect: false` (Pixi 8.7 did the same upstream, PR #11222, "horrible weird
  bugs"). Delete it with the Pixi upgrade.

**F29's cause (reproduced):** in 8.4.1 only pooled textures and loaded images
(`ImageSource`) are collectable, and the GC is the only caller of `unload()`. A pooled
texture is a filter's render target (the render-target cache keeps a framebuffer on its GPU
texture G1), then a Text's canvas texture; idle a minute, the GC unloads it; the Text
re-uploads into a NEW GPU texture G2; returned to the pool, a terrain bake's blur takes it:
it draws the silhouette into G1 through the cached framebuffer (`RenderTargetSystem` drops
it on `destroy` only, never `unload`) and samples G2, the stale text. The mask becomes
blurred text with no shape: the PO's "+88 XP" where the Pit's black should be, in the world
and the minimap (both bake at once). Ruled out: a WebGL context loss (the PO's shot has no
"context lost" banner, which persists; a forced loss re-bakes the world masks correctly),
the GC on render textures (no `resource`, never collected), stale filter input (bound with
clear), the 8.13.1 double-return bug (8.4.1 returns text textures on one path only).

**Verified:**
- vitest 2080/2080 (+6: LeavePage 1, LabelDarkness 3, PooledTextureGc 2), typecheck clean. Red-first: LabelDarkness fails 1/3 on the old `> 0`;
  PooledTextureGc fails 2/2 with the guard a no-op; LeavePage failed on the old handler.
- `f29-pit-mask.mjs MODE=gc` (new; GC compressed to frames, every one of 186 blend masks read
  back against a clean bake; needs a temporary `window.__f29` hook, see its header): GC on
  21 masks changed ×2, GC off 0 ×2; whole GC off 0, `GC=force` on it 21; the shipped guard
  with `GC=force` 0 ×4 (9-27 other textures still unloaded, 0 stale targets). One guard run
  logged a page error the output filter cut; the next three logged none.
- `rt1-checks.mjs` (new): R5 2/2 on a live-like page (no `&develop`, no token: no handler,
  closing asks nothing); shots: Illias with name + E, no bar; the wolf den door's E in Gloom
  at 1.2 u (outside the 0.33 u own light), and with the old rule rebuilt the same shot shows
  the door with NO E.
- Harness gate: `chunk3b-interact` 9/14 at RT1, 8/14 at HEAD (stash + rebuild, the same five
  badge/verb legs red plus a flaky R leg): pre-existing. `filler-batch` 1 red = known leg 1
  (its own parse: "did NOT empty the pool, got Focus 0/100"). `l6-light-ease` throws before
  joining (`zone.darkAreas` no longer exists): venue rot, independent of RT1.

**Findings for later (not built):** after a WebGL context loss the minimap stays black
(only the world's masks are re-baked); Pixi 8.4.1 → 8.23 would carry this fix and
Text-after-context-loss regeneration (8.21), but changes BlurFilter's look (8.17, `legacy`).
F29/F59 is closed for the reproduced mechanism, not proven for the field: watch the next
playtest (a context loss there is the other path to look at).

**Schema:** DB none · wire none · conf none · content none.

### RT2 - Small bugs + credit ✅ DONE 2026-12-10 `95e16eed`, not deployed

**Rulings:** R11-R16 (PO walkthrough 2026-12-09), plus R17 (R14's first-tick gap is
measured before it is fixed) and R18 (R11 closes as not reproduced) during the build.

**Built (zone data, one test, one harness; no game code):**
- **R12 (F26):** in `api/zones/world.json`, 113 walk-over placements moved from `default`
  (and two from `canopy`) to the end of each area's `props.underfoot`, file order kept:
  BerryBush 5, Bush 65, Bedroll 9, BrokenCrate 11, BrokenFence 4, Stretcher 4, RubbishHeap
  4, Chains 5, Fish 3, WreckDebris 1, GraveMound 1, Remains 1. The canopy strays went to the
  end of `default`: Barrel 2, Boulder 2, SackPile 1, Rowboat 1. Three departures from the
  ruled 116, found by checking each moved centre against every solid body: 4 placements
  author `blocksMovement: true` (2 WreckDebris, 2 BrokenCrate, Farmlands, Deep Woods,
  Wrecker's Bluff), so they are not walk-over and stay; Sorrowfen's Fish lies ON a Barrel
  (both were canopy), so it follows the Barrel to `default`, after it; the canopy
  WreckDebris beside them (unruled, walk-over) went underfoot. Two Bedrolls sit under a
  SlumTent and a LeanTo; `buildings` drew over them before too. Areas keep their sparse
  layer keys (southgate and sorrowfen gained `underfoot`, sorrowfen `default`).
- **R13 (F40):** the hidden `stairs-down` exit in `city-hub` (to `tunnel-east`) moved from
  (-7.6, -7) to (-7.65, -7.70): the Mausoleum's front-centre, its 4x3 body at
  (-7.6, -9.2) rotated 0.033 rad, where the sprite's steps are. Arrivals still land on
  `surface-east2` (-7.6, -5.2), 2.5 m south, clear of the collider.
- **R15 (F52/F55):** the audit found NO mismatch. A prop's sprite is baked square and then
  squashed to its body's aspect (`Preloading.ts:90`, `Props.ts` `SimpleProp.initShape`),
  so art only distorts when its viewBox (or PNG) aspect differs from the body, or a
  non-square SVG lacks `preserveAspectRatio="none"` (Firefox letterboxes it). All 101
  sprite-drawn props match within 3 %; the 25 `PropPlaceholder`s are drawn as vector
  rectangles at body extents with uniform text; shared entity types (Stone, the roof kits)
  agree; placement `scale` is uniform. The only non-square SVGs without the attribute are
  four HTML UI images, never baked. `PropSpriteAspect.test.ts` pins both rules (red-first
  by a falsified Mausoleum body). F52/F55's squish stays unexplained; no props to flag.
- **R14 (F49, VS R75):** none of the three ruled suspects is a bug; each is pinned design:
  the 10 s heal window, the full-regen participant reset (`TestMob_FullOutOfCombatRegen…`)
  and presence needing an aura on (`TestPresenceScan_AuraOff_NoCredit`). Every player heal
  (heal aura, hot, self heal) registers the healer. **The real gap, measured first (PO):**
  a mob that dies on the tick its fight opens pays out before the presence scan can admit
  a bystander (P2 needs a participant already), so a helper beside an overlevelled fighter
  who one-shots gets no XP and no quest credit. A red test proved it
  (`presenceFixture`, one `s.Update` before a 1000-HP `PlayerTouches`: fighter 20 XP,
  bystander nil) and was deleted; rewrite it when E1 shows how often kills land on their
  first tick. The proposed fix, if ruled: at payout, also credit players with an aura on
  inside the presence radius.
- **R11 (F22):** not reproduced; closed, watch item (`feedback.md` F22 row: ask which icon
  and browser if seen again). `verify/rt2-rightclick.mjs` (new) right-clicks the aura,
  cooldown, utility and passive slots, five HUD tiles, zoom-in and a spellbook icon, then
  left-clicks the world: no selection, focus, class or background change in headless
  Chromium or Firefox (`BROWSER=firefox`). **Its finding, filed in `feedback.md`, not
  built:** a right click acts as a left click on the HUD (it switched an aura on and
  zoomed); the `pointerdown` handlers never check the button.

**Findings for later:** a participant who dies mid-fight and respawns loses that kill's XP
(the participant map keeps the old struct; `progression` is copied by value at respawn)
but keeps the quest credit (the ledger is shared by pointer). `the-millers-ring`'s 6 %
Seaweed find rolls per player, so two players on one harvest can diverge (live since
before PT-1206). Herding credit is its own rule (`herders`, the run radius, 10 s memory,
herding R2), untouched. The embedded `backend/pkg/api/lang/de/{mobs,skills}.translated-from.json`
were stale against `api/lang` (from `25ed7eac`); the build refreshed them.

**Verified:**
- `aurad -validate` 0 findings, `-validate -debug-zones` 0 findings (two known herd-pen
  warnings).
- `go test -count=1 ./...` 40 packages ok, no FAIL; vitest 2083/2083 (+3:
  PropSpriteAspect), typecheck clean.
- Harness gate: `bridge-underfoot` PASS, `p1-prop-order` 10/10 (spawn order shifted by the
  layer moves; both need `LD_LIBRARY_PATH` set by the caller and the token URL).
  `passages.mjs` not run: known red, venue drift, throws before joining.
- `rt2-rightclick.mjs` (report-style) in both browsers as above.

**Schema:** DB none · wire none · conf none · content none · zone 113 + 7 layer moves, 1
exit move.

### RT3 - Balance ✅ DONE 2026-12-11 `7f37d957`, not deployed, PO look owed

**Rulings:** R19 (D6: quest XP and kill XP both cut about 40 %, after "measure first"),
R20 (D7's grace 5 s), R21 (aggro shrinks with the player's level over the mob's, WoW's
shrink half; replaced the per-species content cap built first, which the PO reverted).
The Dragon borrows `WarlordCleave` and loses the bleed with it (PO: fine, a placeholder).

**Built:**
- **D6 / R19 (F46, S2):** every quest turn-in row pays 0.6 of its half-level price
  (0.3 of a level at the quest level; 36 rows in `api/mobs/*`, their `_comment` prices
  set from the rows, four that were already wrong included). `curve.DefaultKillXP` Base
  20 → 12 (~25 at-level kills per level, was ~15), restated in both `conf.default.json`.
  `TestContent_QuestXPBudget` keeps the half-level map and asserts the 0.6 factor;
  new `TestContent_QuestXPAloneStaysBelowTheStone` (red first: 25,080 vs 21,611). The
  manual's quest-pricing line names the new price. Level curve untouched (L7).
- **D7 / R20 (F28):** a respawn arms `Mob.SetRespawnGrace(MobRespawnGraceTicks)` (conf
  `game.mob.respawnGraceSeconds`, optional, default 5 s = 150 ticks); the boot spawn does
  not. While in grace the mob acquires nobody from its sensor; a hit ends it and
  retaliation is never gated. The countdown runs at the top of `updateAggro` so the
  calmed, pacifist and follower branches burn it too, and `Pristine()` refuses a mob in
  grace, so it counts real ticks instead of sleeping on them (a first version counted
  only on the targeting path: a pacifist would never have slept again; caught by review,
  pinned red first).
- **R21 (F42):** `findAggroTarget` skips a player beyond `aggroRadius × factor + body`,
  factor = 1 − 0.1 per level the player is above the mob, floor 0.5 [PLACEHOLDER]. The
  sensor keeps its authored size (no broadphase cost); retaliation and the leash read the
  authored radius. The manual's `aggroRadius` entry says to author for an at-level player.
- **F58:** `WarlordCleave` lost its `dot_aura`; `TestContent_TheOrcWarlordHasNoDot`
  derives from his kit. Three code comments that cited the cleave's bleed as an example
  now cite the GiantSpider or none.

**Measured (D6):** `tools/progression/census.mjs`, the slice's route model (VS D2): a
completer of every slice quest plus their required kills ends at level 17.5 before, 14.9
after (quests alone 15.7 → 13.1). Testers reached 17-20, 0-2.5 levels of extra kills on
top; cut 40 %, that extra is about 1-1.5 levels, so about 16 is expected. simharness
cannot time the route; the event log measures it at the next playtest. The slice route
was laid out for the old pace: players now reach its later stops one or two levels under
the quest level (the Sorrowfen quests are 14-15).

**Findings for later:** `TestNewMob_VarianceRollUsesSaltedSeedNotEntityIDAlone` compared one
salted roll to the id-only roll, which coincide about 1 time in 200; RT3's extra mobs
shifted the ids onto one. It now asks any of 8 mobs to diverge. `content-npcs.md`,
`content-zone-7-swamp.md` and `plan-grandfather-knot.md` still quote the old quest XP
(design records, not updated).

**Verified:**
- `go test -count=1 ./...` 40 packages ok, no FAIL (`AURA_TEST_DB_URL` unset: store and
  accounts DB legs skipped; no persisted state changed); vitest 2083/2083, typecheck clean.
- `aurad -validate` 0 findings, `-validate -debug-zones` 0 findings (two known herd-pen
  warnings).
- Harness gate: `pf2-slice-world` 13/13 (its crab turn-in now asserts 1059 XP).
  `c1-kill-quests` rewritten to 171 XP (it asserted 180 while the row paid 285) but red
  2 PASS / 10 FAIL / 2 SKIP at the giver root-row legs before any XP, identical on a HEAD
  worktree (port 2100): pre-existing drift, recorded in the verify skill.
- In-game (PO, GOD off): the pace to 10, a respawn beside you waits, an outlevelled mob
  lets you closer, the Warlord without the bleed. Not done.

**Schema:** DB none · wire none · conf +1 optional key (`game.mob.respawnGraceSeconds`) ·
content 36 quest-XP rows + 1 skill · zone none · lang none.

### RT4a - Onboarding + campfires, the server half ✅ DONE 2026-12-13 `011546b2`, not deployed

**Rulings:** R22, R23, R25 from the walkthrough; R31 (any fire completes the bind quest's
first step) and R32 (death keeps the rest buffs) at the build. RT4b carries R26-R30.

**Built:**
- **R22 (F50):** `ConnectionStateSystem.respawnFire` picks via the pure
  `sys.NearestRespawnFire(fires, known, zones, exits, at)`: the nearest discovered fire in
  the zone holding the death spot; a zone without one hops through its nearest exit's far
  end (`core.RespawnExits`: talk exits with a resolved anchor, touch areas at their
  centroid), up to 4 hops. Nothing discovered: the start. `core/game.go` wires the placed
  zones and exits in. The respawn log line names the fire it chose. Pinned against the
  shipped zones (`TestShippedZones_EveryInteriorDeathWakesAtAFire`: barn → 3, koboldCave →
  4, spiderDen → 27, underworld → 13, wolfDen → 52).
- **R23 (F44):** quest `warm-by-the-fire` (L1, warm → home → done, 90 XP after RT3's
  cut); Flora's root rows "Can I sit by your fire?" / "About the fire."; the fire's quest
  row "Warm up and make this my home" advances warm → home AND binds. The loader allows
  exactly one trailing `bind_restock` after a quest op (`checkStandaloneRowShape`);
  `applyQuestRow` binds after the quest op succeeds; `presentOptions` drops the plain
  campfire row whose kind a shown, unlocked quest row carries. The two-row content rule
  exempts the campfire site (`twoRowExemptSite`), census + XP budget pins updated.
- **R25 (F20 reversed):** `SkillSystem.AddRestFire` gives every placed permanent fire a
  rest clock (`restCamp.own`: each rester's `CampRestBuffs()`, not a snapshot), ring and
  cycle from its heal aura; `aurad.go` registers each fire through `sys.RestFireSink`.
  `campRestTicks` 150 → 60 (2 s) everywhere. Tooltip and the three trait descriptions say
  "a campfire" (en+de).
- **Tray fix (found by the harness):** `BuffTray.applyOwnEffects` never copied `level` onto
  an existing circle, so a trait raised while resting at a fire kept reading "Lv 1/15".
  Since CT3; R25 makes it common. One line + a vitest.

**Findings for later:** `window.game.character` is set once (the console's subscriber
unsubscribes), so after a respawn a harness reads the dead body; read the own nameplate
from a cached root. `ct3-rest-buffs` is red at HEAD (the stranger's socket closes during
setup): its stranger half proves nothing until that is fixed; "a Camp shares its owner's
buffs" rests on the Go tests. A rejoin while dead still lands at the bind (only Respawn
uses R22, consistent with the bind keeping login). `utility.recall.bind` ("Rest at any
campfire to bind it.") is inaccurate: RT4b's help pass.

**Verified:**
- `go test -count=1 ./...` 40 packages ok, no FAIL (`AURA_TEST_DB_URL` unset: DB legs
  skipped; no persisted state changed); `TestLang` refreshed; vitest 2084/2084, typecheck
  clean, prod build ok.
- Harness gate: new `rt4a-checks` 19/19 (the quest end to end with the binding row and its
  glyph, the wire home campfire, nearest-fire respawn with the bind unchanged, the wolfDen
  death waking at 52 where a straight line picks 13, the own buff at a permanent fire and
  its raised level). `ct3-rest-buffs` updated for 2 s and a setup that buys on open ground
  after the Restock: 5/12, the owner legs as at HEAD, the stranger reds identical to HEAD
  `f0a32c10` (6/13, worktree on port 2100).
- In-game (PO): Flora's quest, a death far from the bind, a cave death, rest at a world fire.
  Not done.

**Schema:** DB none · wire none · conf none · content +1 quest, Flora + campfire rows ·
zone none · lang en+de.

### RT4b - Onboarding + campfires, the client half ✅ DONE 2026-12-14 `53a3d8d3`, not deployed

**Rulings:** R26-R30 from the walkthrough; R36-R39 at planning (the unslot is a wire field,
the empty-slot click covers all three kinds, phone glow on ☰ then the slot, "In combat" top
right on the phone); R40-R41 after the PO's look ("Passive available", the tooltip's look).

**Built:**
- **R28/R36 (F53), unslot:** `Equip` gains a trailing `unequip: bool` (old clients send
  false). `EquipSystem.handleEquip` with it set empties the passive slot only when it holds
  the named skill (a stale click empties nothing), passives only, never falling through into
  an equip; the combat lock above it is unchanged. Client: a primary click on a filled
  passive slot with nothing picked sends it (`EquipMessage(id, slot, true)`), behind the
  combat banner and the flight lock.
- **R27/R37/R38, slot-first equip + hint:** the pure `PassiveHint.ts` (`showsPassiveHint`,
  `slotClickAction`). An empty aura, passive or cooldown slot clicked with nothing picked
  calls `Spellbook.openOn(tab, slot)`; the target lives with that opening (every close drops
  it), and a row of that kind equips straight into the slot through `tryEquipPending`
  (`equipIntoTarget`; on the phone the book hands the screen back, the sheet for a passive).
  `HUD.updatePassiveHint` runs on every snapshot from `updateBuffTray`: slot 0 wears
  `.hintPulse`, `#passiveHint` shows, the ☰ takes a `passive-hint` menu breadcrumb while the
  sheet is shut. The HUD now keeps `currentPassiveSlots` (the vector is change-only).
  Non-primary buttons do neither new action.
- **R29 (F51):** `alwaysOnTenants(activeAura, passiveSlots, …)` draws one red always-on
  circle per slotted passive with a drawback (only the Torch, shown as "Lamp": movement
  −20 %); the PO 2026-10-22 rule stands for plain passives.
- **R30/R39 (F27):** `#combatIndicator` is red text `hud.combat-indicator.label`, the svg,
  `title` and its key gone; desktop bottom right left of the zoom row, phone top right.
- **R26 (F19):** help section "Campfires"; `help.dying.body`, `help.fighting.body`,
  `help.equipping.body` and `utility.recall.bind` ("Press E at a campfire to make it your
  home.") rewritten (en+de).
- **R40/R41:** the hint reads "Passive available"; `.tooltip-panel-chrome()` now carries
  the tooltip's panel for both `#skillTooltip` and `#passiveHint`, the note in the
  tooltip title's gold type. German "passive Fähigkeit" follows the glossary.

**Findings for later:** `.breadcrumb` means the unseen-spell trail and `c4b-breadcrumb`
counts it page-wide, so a new pulse takes its own class sharing the rule (`.hintPulse`).
On the phone a sheet row "in view" can sit under the fixed footer: harnesses centre it
(`scrollIntoView({block: 'center'})`); the sheet itself scrolls far enough.
`elementFromPoint` looks through `pointer-events: none`. The combat window (100 ticks) can
close between a sample and a click: read the client's state in a capture `pointerdown`
listener. `c1-aura-drawback` reds 4 legs on its Focus regex (no thousands separator), the
behaviour itself correct: unowned, in the verify skill's list. ⚑ An `AURAD_CONF` naming a MISSING file makes aurad write its
embedded default over `backend/conf.json` (`setupDefaultConfig` always writes `./conf.json`)
and then panic on the missing `bugReportsPath`: a cleared scratchpad did it 2026-12-14,
restored from `conf.default.json` + `frontendDir`. Check the scratch conf exists first.

**Verified:**
- `go test -count=1 ./...` 40 packages ok, no FAIL (`AURA_TEST_DB_URL` unset: DB legs
  skipped; no persisted state changed), new equip + codec tests red first; vitest 2093/2093,
  typecheck clean, prod build ok.
- Harness gate (own server on port 2100): new `rt4b-checks` 21/21 (the hint, all three
  empty-slot opens, the row equip, the Lamp circle and its tooltip, the unslot and its
  combat refusal, "In combat", the help section; the phone: ☰ glow, the note and slot on
  screen, tap-open, tap-equip, tap-unslot, "In combat" top right). `buff-tray` 24/24 (leg 7
  rewritten: the Lamp's harmful circle, Tough draws none, the R28 click empties both).
  `c4b-breadcrumb` 24/24, `pf3-hud` desktop + phone pass (0 phone differences),
  `r7-strong` pass, `c3-spellbook` 24 + 2 INCONCLUSIVE (its conversation venue),
  `ct2-camp-tab` 18/19 (the known join hang), `mobile-layout` the 3 journal reds documented
  at HEAD, `rt2-rightclick` and `hygiene-wire-prune` clean.
- In-game (PO 2026-12-14): "works", then R40-R41; the new look checked by screenshot.

**Schema:** DB none · wire +1 field (`Equip.unequip`) · conf none · content none · zone
none · lang en+de (`help.campfires.*`, `hud.passive-hint.label` new;
`hud.combat-indicator.title` → `.label`; four lines rewritten).

### RT5 - Words + quests ✅ DONE 2026-12-16 `[uncommitted]`, not deployed

**Rulings:** R42-R53 from the walkthrough (2026-12-14); R54-R59 during the build (§2). The
PO read every changed en/de line side by side on 2026-12-16 (69 strings: frontend 21,
conversations 22, quests 20, mobs 2, skills 4) and passed it: "works for now". The build's
placeholders stand as built: Caspian's spot and levels (Heal 3, Revive 8, Sanctuary 12),
`word-from-the-fen` at level 12 for 668 XP, the 30/60 split, the CitySoldier's class and
footman bust, Lionett's "special tea" line.

**Built:**
- **R42-R44 (F8, F34, F57):** German says "Fokus" for the bar everywhere (HUD, help,
  tooltips, the refusal, `Fokusbonus`; the glossary row in `manual-localization-de.md`);
  `tooltip.stat.costs` reads "All Focus costs" / "Alle Fokuskosten"; both "Rest at a real
  campfire" lines read "Restock at a campfire" (`HUD.html` + its key).
- **R45/R54 (F62):** First Aid → "Healing Ointment" / "Heilsalbe", Summon Companion →
  "Shepherd's Dog" / "Hirtenhund"; ids unchanged.
- **R46-R48/R58 (F16, F5):** new talk quest `find-henrik` (Flora → Henrik, 30 XP), so
  Henrik wears the `?`; he then offers `meat-for-dinner` (`!`, id kept, Flora's turn-in
  90 → 60). Henrik's tree: a "Flora sends me" quest row with the knife joke, the stag tip in
  the hunt offer, otherwise "Teach me something."; "How do I hunt a stag?" is gone. Flora's
  offer gates on `find-henrik not_started`.
- **R49/R50/R57/R59 (F36, F37):** every city-bound line names Dionsburg and the way; the
  Sorrowfen lines say where it lies; the City Guard offers `word-from-the-fen` from level 12
  (`minLevel`), handed in at Hedda; the Governor is in the Town Hall (Town Crier line and
  `he-who-cried-wolf` journal fixed).
- **R51/R55 (F32):** new `CitySoldier` (144, townsfolk, speed 0, "Hail, adventurer.") takes
  the 9 Dionsburg `ArmySoldier` posts in `world.json`; the 10 at the front stay mute and
  attackable. The Sheep says "Baa." / "Mäh." at 2.0 (inside its run radius). New
  `cmd/aurad/friendly_npc_content_test.go` pins every friendly placed actor as talkable
  (skipping the Action layer).
- **R52/R56 (F65):** new `Caspian` (145), High Priest in St. Dion's south transept, bust
  `portrait-mitred-bishop` (PONETI, `pack-manifest.json` +1), teaches Heal, Revive and
  Sanctuary.
- Tiled palette and project list the two new mobs; the Sheep becomes a talker. The `items/mobs`
  census pins and the quest content tests (the Henrik chain walked end to end) follow.
  Harness edits: `c1-aura-drawback` reads "All Focus costs", `pack-icons` waits for
  "Shepherd's Dog".

**Findings for later:** a conversant must be unattackable (entity-model D5), so giving a
combat mob a line means a new townsfolk species, not a tree on the old one. `pf5-looks` needs
`LD_LIBRARY_PATH` exported and its default `&start-cmds=` suffix kept on a URL override
(recorded in the verify skill). R53's deploy (RT1-RT5 with Call the Flock) is still owed.

**Verified:**
- `go test -count=1 ./...` 40 packages ok, no FAIL (`AURA_TEST_DB_URL` unset: DB legs
  skipped; no persisted state changed); vitest 2093/2093, typecheck clean, prod build ok.
- Harness gate (own server, port 2000, 2026-12-16): new `rt5-checks` 18/18 (18/18 ×2 on
  2026-12-14, port 2100); `herd-h1` 4/4.
- PO read of all en/de lines 2026-12-16: passed.

**Schema:** DB none · wire none · conf none · content +2 mobs (CitySoldier 144, Caspian
145) +2 quests (`find-henrik`, `word-from-the-fen`) + Henrik/Flora/City Guard/Hedda/Sheep
trees + `meat-for-dinner` XP · zone 9 soldier swaps +1 spawn · +1 pack icon · lang en+de.
