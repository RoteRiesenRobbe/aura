# Plan: Vertical slice: a short, completable playtest build (Farmlands → Woods → City → Swamp → the stone at 16 → an heir)

**Status: DESIGNED 2026-11-22 (planning session, PO in chat). R1-R79 RULED (R75-R79 from the PT-1206 debrief) (R27 supersedes half of R21; R29 takes CW over from the coworker) (R12 supersedes R1's cap, R20 supersedes R2's 12), D1-D9 settled by use or ruling 2026-12-06 (D9 is VS5's runbook), still open: §7. VS1 built and live 2026-11-22. VS-P played 2026-11-22 (no ascension yet).** **PF1 done 2026-11-22 `6ed28a92`, PF2 done 2026-11-24 `4dc4de15`, PF3 done 2026-11-25 `690591eb`, PF4 done 2026-11-25 `b18a39cb`, PF5 done 2026-11-26 `f181a85b`, PF6 done 2026-11-30 `23966c1a`, every PO look passed (§11). PF1-PF3 live 2026-11-25 as `90fcab23`. PV1-PV3 of `plan-playtest-versions.md` done 2026-11-28. CW done 2026-12-05 `63ab1161`, the Bluff doubled and PO-tested 2026-12-06 (§11). SH done 2026-12-06 `fc4167b2`, PO-tested locally 2026-12-06 (§11). VS3 done 2026-12-06 `09ac1d0d` (stone 16, no XP lever moved, R47); the PO's timed fresh run to the stone is owed. VS2 done 2026-12-06 `32704d6a` (six border signs, R51-R53), PO-tested locally. VS4 done 2026-12-06 `d48799bd` + `46c96318` (R54-R61: Lantern off the city stone, the heir's start measured, §5.7; feel left for the playtest). VS-F1 done 2026-12-06 `0ebda69b` + `3e4e04b5` (the Warlord and the front stone at the south gate, §5.8; the two-player fight moves to the playtest, R62). Q2 ruled: no wipe (R63). R64-R70 (2026-12-06): the timed run is the playtest's, no audio in the playtest, tunnels kept, heirs wake at Reinhard's farmstead, the ready line rewritten, German in the same change, testers start fresh. VS5 DEPLOYED LIVE 2026-12-06 as `ee6ec611` on version A (R71-R74; runbook in `plan-playtest-deploy.md` "Vertical slice release (VS5)"); the PO's live smoke owed, then the playtest.** Open PO calls in §7. The plan is deliberately AGILE (R4): VS0,
the feature audit, decides which fill chunks exist; §5 lists the fixed chunks and
the candidate fills. VS-P needs no approval; VS0 starts once the plan is approved.

**Owns:** the playtest slice's definition of done, its level cap, its borders, its pacing
and the order of everything that feeds it. **Builds on:** `plan-xp-progression.md` (bands,
budgets, the L9 quest price D2, D4, D5; its held D3 is settled here, R9),
`plan-character-entries.md` (CE1, Wisp Powder, the city → swamp → city chain),
`plan-audio.md` (C1+), `plan-ui-pass.md` (C9), `archive/plan-ascension-ceremony.md`
(the stone as built). **Amends:** the near-term build order (CLAUDE.md Status, `roadmap.md`
"The near-term build order"): the slice is next and the umbrella over audio C1+ (R6, R17);
UI C9 follows it (R15).
**Schema (as designed):** DB none expected (Q2 may add a one-off live cleanup, not a
migration) · wire none expected · conf: none for the ascension (R12), only the
tuned `killXP.base` · content: the city stone's four `minLevel` gates 30 → 12, then per fill chunk · zone: the borders (VS2) · lang: per fill chunk.

⚑ Line references pinned 2026-11-22 at `d31464c9` (main); re-verify before relying on them.

---

## 1. What this is

The PO, 2026-11-21: polish the current version and its content into a **playable and
completable, quite short, vertical slice for playtests**. Start in the Farmlands, quest
through the Deep Woods, the City and the Swamp and back; at that point an ascension is
available; then play through again with more power. The slice should **show every
feature the game has**, using the regions that have content and adjusted values.

### 1.1 What the content supports today (census redone 2026-11-22, `d31464c9`)

Derived from `api/` and `conf.default.json` by a script (session scratchpad; D2 makes it a
tool): quests, gates, turn-ins, spawns with levels, drops and teachers, priced with the
game's own kill-XP and level formulas. It replaces the 2026-11-21 census. It is a
prediction: walking, deaths (which drop the progress inside the current level) and combat
difficulty are not modelled. The playthrough (§5.2) tests it.

*(Census taken before VS1, which set the stone's price to 12 the same day, §11.)*

**Headline: level 30, the city stone's price, cannot be reached in the slice.** One pass
ends at 14. Every kill is gray at 21; with every quest saved for last the ceiling is 22,
227,701 XP short of 30. Nobody can ascend today without the XP cheat.

**Levels:** 5 = 1,610 XP · 7 = 2,978 · 9 = 4,949 · 12 = 9,645 · 14 = 14,549 · 16 = 21,611 ·
21 = 56,007 · 30 = 295,221.

**One pass, each quest once plus the kills it asks for (kill base 20):**

| Region (with sub-zones) | Quests | Quest XP | Their kills' XP | Total | Level in → out | Mob levels |
|---|---|---|---|---|---|---|
| Farmlands (barn; this census also counted Brackenfold, which is outside the slice, PO 2026-12-05) | 13 | 2,522 | 981 | 3,503 | 1 → 7 | 1–5 |
| Deep Woods (wolf den, kobold cave) | 10 | 6,457 | 1,623 | 8,080 | 7 → 12 | 3–9, spiders 12–14 |
| City | 0 of its own (two turn-ins, counted where the work is) | 0 | 0 | 0 | 12 → 12 | none |
| Sorrowfen (spider den) | 3 | 2,534 | 762 | 3,296 | 12 → 14 | 8–12, boss 12 |
| **Total** | **26 (25 pay XP)** | **11,513** | **3,366 (23 %)** | **14,879** | **1 → 14** | |

The two wolf quests can share kills; if they do, the total is 14,699 (still 14).

**Scenarios, end level by kill base** (the two level-14 tunnels are excluded):

| Scenario | Base 20 (today) | Base 15 | Base 12 |
|---|---|---|---|
| Quests only | 11,513 XP, **12** | 12 | 12 |
| Quests + their kills | 14,879 XP, **14** | 13 | 13 |
| The same without `bears-at-the-walls` | 12,300 XP, **13** | 12 | 12 |
| Quests + every placed mob once | 19,768 XP, **15** | 15 | 15 |
| Every placed mob once, no quests | 16,176 XP, **14** | 13 | 12 |

**Mob XP by region, every placed mob killed once in route order, no quests:** Farmlands
2,221 (to 5) · Deep Woods 9,978 (to 13) · City 0 · Sorrowfen 3,977 (to 14).

**What it shows:**

- **Level 12 arrives in the Deep Woods, before the swamp.** `bears-at-the-walls` (level 16,
  2,300 XP, no gate, five bears of 6–7) is the jump. Without it the swamp is entered at 11.
- **The Farmlands overshoot:** left at 7, against a band of 1 → 6.
- **The City has no combat and no quest of its own.** DQ1–DQ3 are designed, not built.
- **Two hidden exits lead out of the pacing, both to be confirmed on foot:** one in the
  Farmlands (~40 units from the starting fire, under 30 s on foot) enters `tunnel`, ten
  level-14 Dire Wolves; one in the City enters `underworld`, eight more, and comes out in
  Grimwatch (18–19).
- **The Dire Wolf quest (4 kills) has one Dire Wolf in the Deep Woods** and one in
  Brackenfold; the other 18 are the level-14 ones in those tunnels.
- **Combinations: 2 of 11 reachable.** Paladin (8 points). Suppression (11 points, every
  point a level-12 character has, and both ingredients are 20 % drops).
- **Unplaced givers:** Shaman, Miner, Emberkeeper, Village Healer (4 quests, 5,010 XP; the
  Healer's Alpha Wolves are outside the slice too). With them are missing Revive, Recover,
  the totem, Pickaxe and the fire line. Slow is still reachable as a drop.
- **`the-lost-lamp` is offered by nobody**, so the active Lantern and its ascension entry
  are unreachable (`api/quests/README.md` is stale on this). Two passive lights are
  reachable: Torch (shown as Lamp) and Belt Lantern.
- **Ascension gifts:** five are open, three are gated (Lantern: unreachable; Frost Shield:
  3 ascensions; Blight: 20 Dire Wolves in one life, possible in the tunnels). Keen Eye, one
  of the open five, already drops inside the slice, so it is little reward for a life.
- **On the route:** quests, teachers, drops, milestones (1, 5, 7), elites, one boss, dark
  caves (`Gloom`), 13 bind points. Exploration clues and the other features: VS0.
- **Two players:** every participant gets full kill XP at their own level and quest
  credit, so a duo levels as predicted but finishes faster than a solo player.

## 2. PO rulings (2026-11-21)

- **R1 - Ascension becomes reachable by lowering `maxLevel`.** The cap is the slice's end
  level, so the XP bar fills when the content runs out, which says "done" honestly.
  ⚑ Correction 2026-11-22: the stone's gate does NOT follow the cap by itself. The pin the
  session first cited was retired with `archive/plan-ascension-sites.md` D1 (a stone names
  its own price), so the city stone's gate is set to 12 in the same chunk (D5).
- **R2 - The slice ends at level 12** (⚑ superseded 2026-11-22 by R20: 16) [PLACEHOLDER]: the top of the swamp's band; today's
  content reaches it with slack, and the Spider Queen (12) is the final boss.
- **R3 - Character entries are in:** Wisp Powder and its city → swamp → city chain
  (`plan-character-entries.md`), which is the "swamp and back" leg.
- **R4 - The rest of the content list is not fixed.** An agile plan: go through what is
  there, check the progression, and fill holes by **missing features, not missing
  content**.
- **R5 - The second run is the ascension as built** (one catalog skill, the gift, the
  look), after one check that nothing is wildly too powerful.
- **R6 - The slice is the umbrella.** Audio C1+ and UI C9 become chunks inside it,
  scheduled where the playtest needs them.
- **R7 - One pass takes about 2 hours** [PLACEHOLDER] for a first-time player, ~10–11
  minutes per level.
- **R8 - Regions outside the slice are closed off.**
- **R9 - The kill base (`plan-xp-progression.md` D3) is settled in tuning**, by measuring
  the critical path against R7, not ruled up front.
- **R10 (2026-11-22) - The playtest state presents content and breaks nothing:** "without
  breaking anything, so presenting content, not hard coding for the playtest" (PO). It is
  the next big step.
- **R11 (2026-11-22) - Two POs play through the current game first (2026-11-22)** and
  refine the plan and its open points from that (VS-P, §5.2).

- **R12 (2026-11-22, Q12) - Only the stone changes; `maxLevel` stays 30.** Supersedes
  R1's mechanism after L1 and L4 were measured: the city stone asks for the slice's level
  (12, R2) and its "You are max level" line is reworded.
- **R13 (2026-11-22, Q10) - The POs play on the live server.**
- **R14 (2026-11-22, Q3) - The city stone ends the slice.** The front stone stays as it
  is, behind the borders.
- **R15 (2026-11-22, Q5) - The playtest is desktop only.** Amends R6: UI C9 waits until
  after the slice, and the tester handout says desktop browser.
- **R16 (2026-11-22, Q7) - The audit decides the unreachable features** (the four
  debug-only givers, the Lantern quest): VS0 lists what the route misses, with VS-P's
  notes, and the POs pick by feature.
- **R17 (2026-11-22) - The slice is the next item of the build order** (`roadmap.md`),
  audio C1+ inside it.

- **R18 (2026-11-22, VS-P) - The playthrough's notes are the fix list** (§5.3), and
  **mob levels, density and placement are the coworker's**, done manually and in their own
  sessions: "no immediate content changes on that front" (PO). The notes that only asked
  (F37) or were marked as ideas (F53-F56) stay proposals.

- **R19 (2026-11-22, Q25; ⚑ amended by R28) - The fix order is §5.3's:** rules and bugs, quests and map batch
  (the coworker starts after it), words, HUD, looks, sound, XP tuning after the level pass.
- **R20 (2026-11-22, Q18) - "Stone 16, bluff open" (PO).** Supersedes R2's 12 and amends R8:
  Wreckers' Bluff is inside the slice. The gate moves in VS3, once the Bluff has its mobs;
  until then 12 stays so the ascension can be tested.
- **R21 (2026-11-22, Q19; ⚑ Hans's half superseded by R27) - Both wolf quests stay.** Hans counts Young Wolves, the Crier
  forest wolves. Withdraws `plan-dionsburg-quests.md` R8/D8.
- **R22 (2026-11-22, Q24) - XP is tuned after the level pass, and the kill share is fine:**
  "We tune after level pass but 60% does sound fine for now" (PO). So VS3 does not aim at
  cutting kill XP; kill base 20 is the starting point.
- **R23 (2026-11-22, Q20) - An effect never targets what it can never hurt.** Amends
  `archive/plan-immune-targets.md` D1/D4; D2 (temporary immunities stay targeted) holds.
- **R24 (2026-11-22, Q21) - Pickaxe comes from a new NPC, the "Miner Guild Associate", in
  the City's northern (dwarven) district** (PO).
- **R25 (2026-11-22, Q22) - Taunt and Strong leave the City Guard and are re-homed later**
  (VS0 proposes the sources); Taunt's drop stays.
- **R26 (2026-11-22, Q23) - The zoom row is only laid out horizontally:** the same
  elements as today (?, magnifier, +, level, −).

- **R27 (2026-11-22) - "The push stands":** `77028018` retired Hans's `he-who-cried-wolf`
  (the turn-in stays for characters on it). The Crier's Wolves on the Road is the one wolf
  quest, DQ R8/D8 stays withdrawn, and Young Wolves count for no quest.

- **R28 (2026-11-22) - HUD is pulled forward to third, before the coworker** (PO: "I want
  to pull hud forward to before the coworker. so it would be number 3"). HUD and Words swap
  numbers (HUD = PF3, Words = PF4) and the coworker's pass starts after PF3.

- **R29 (2026-12-05) - We take CW over.** The coworker makes no more changes; their one pass
  (`9249a8bf`, 2026-11-27) closed F23, F24, F35, F50, F51 and part of F48. The rest of §5.5
  is built on this side (amends R18's "the coworker's"). The bog patch on the road is
  adjusted (PO).
- **R30 (2026-12-05) - F46: the bandit files are retuned**, not the placed levels: Bandit HP
  and Blades damage come down to about 1.3× a same-level wolf, Blades keeps its two targets.
  It moves every bandit in the world (Deep Woods, Netmenders, Greyspine), deliberately.
- **R31 (2026-12-05) - F45: the Bluff is grind-dense**, about 60 spawns, denser than the
  rest of the slice: camps of every bandit type, elites in the northern half.
- ~~**R32 (2026-12-05) - F48: Brackenfold is filled like the Farmlands** (about 30 spawns at
  4-6 in groups of 2-3).~~ WITHDRAWN 2026-12-05 (PO, in the CW session): Brackenfold is not
  part of the playtest area, so CW leaves it as it is. It is also about 80 % lake
  (`feedback.md`, 2026-12-05 row).
- **R33 (2026-12-05) - The Dire Wolf quest gets a pack of 4 around the existing Dire Wolf**
  in the Deep Woods (it counts as one of the four).
- **R34 (2026-12-05) - F49 is done** at today's count (§5.5), unless feedback says
  otherwise (PO: "if none comes, it's okay").
- **R35 (2026-12-05) - F47 lives in VS3**; CW is one session, one map commit.
- **R36 (2026-12-05) - Two trainers in the City, gated 8 to 13** [PLACEHOLDER]: the last run
  reached the city at about 12 and ended at 13; Pim draws players there from 9. Details §5.6.
- **R37 (2026-12-05) - The fire trainer is the Emberkeeper**, placed in the City: Firebolt 8,
  Ignite 9, Fire Ward 11, Immolate 12, Fire Shield 13; Bind Elemental leaves his list (no
  elementals in the slice); his `bandits-at-the-shrine` counts the Bluff's Bandits.
- **R38 (2026-12-05) - The second trainer teaches nature, not lightning** (PO: "make it a
  nature trainer, focused on nature damage"; the game has no lightning damage type). A new
  NPC: Lightning Strike 8, Thorns 10, Entangling Roots 11, Blight 12, Nature's Swiftness 13.
  No retag (Wild stays physical), no Rejuvenation. Blight is taught although it is also a
  stone gift; D8 reviews that entry.
- **R39 (2026-12-05) - Skill homes through existing NPCs and quests:** Revive at Lionett (6),
  Sanctuary at the Hermit (12), Onward on `crabs-in-the-hammocks`, Strong on `the-alpha-bear`,
  Taunt at Henrik (8); these close R25's two re-homes. Tough drops from the Bear (about 20 %),
  which opens Barrier with Hardy. **Amended 2026-12-06 (SH):** Taunt stays a Rally Drummer
  drop only (PO: "Drummers only"); Henrik teaches Vanish (8) instead.
- **R40 (2026-12-05) - The Shaman is placed** beside R33's Dire Wolf pack in the Deep Woods:
  Recover 4, Summon Totem 5 and `dire-wolves-at-the-camp` come with him.
- **R41 (2026-12-05) - No Lantern quest:** `the-lost-lamp` stays without a giver for now.
- **R42 (2026-12-06) - The Bluff doubles:** after testing CW the PO asked for "an even
  denser area of bandits, roughly double, ideally in clumps, different types together":
  camps of 6 instead of 3, same centres (§5.5).
- **R43 (2026-12-06) - The Emberkeeper loses Torch and his debug-world text:** the Torch row,
  the news and directions branches go; every line is rewritten for the slice. His bandits
  quest is "Bandits on the Bluff", level 13 [PLACEHOLDER].
- **R44 (2026-12-06) - Eight Dire Wolves, the quest stays at 6:** a second pack of 4 north of
  the main road, far from the road; the quest text points into the Deep Woods.
- **R45 (2026-12-06) - Entangling Roots has two sources:** the nature trainer teaches it (11)
  beside Grandfather Knot's turn-in; this supersedes that plan's sole-source rule (P4).
- **R46 (2026-12-06) - Trainer placement and looks:** the Emberkeeper in the mage tower, the
  nature trainer ("Druid of the Circle") by the library; PONETI busts for both and for the
  Shaman.

- **R47 (2026-12-06) - The XP overshoot is accepted and measured, not tuned in advance.**
  A census at `94c8c7d5` (VS3 layout session) found the slice's offered quests pay about
  19,660 XP against 21,611 to reach 16, and the kills those quests require add about 8,000
  more (at-level estimate, high). A completer lands around 17 and the Bluff becomes optional,
  so R22's 60 % kill share and §5.4's "needs the Bluff" no longer hold. PO: accept; VS3
  changes no XP lever, and the timed fresh run decides whether one is needed.
- **R48 (2026-12-06) - Order: VS3 now, VS2 before release.** VS0 and VS2 were never built;
  VS3 goes first (small after R47), VS2's borders must land before VS5, and VS0's feature
  audit folds into VS4's power check.
- **R49 (2026-12-06, Q13) - The stone opens on level alone** (16, R20); no quest condition.
- **R50 (2026-12-06) - The census becomes the D2 tool in VS3** (`tools/progression/`):
  fighting spawns per region, quest XP read from the actual turn-in grants, a completer's
  end level.
- **R51 (2026-12-06) - VS2, simplified: a sign, not a wall.** Every designed crossing out of
  the slice gets a large talking Shield on the new zone's side: on approach it calls out "END
  OF PLAYTEST AREA", on E it says "You have reached the end of the playtest area. Come back
  here later." Nothing blocks movement. Supersedes D6's blocking border.
- **R52 (2026-12-06) - The sign reuses the Signpost art** (no new EntityType, no wire change),
  drawn larger through `body.radius`.
- **R53 (2026-12-06) - Brackenfold stays open** (no designed crossing, and the Alpha Boar of
  `the-sounder-at-the-mill` stays reachable); the Grimwatch sign stands at the tunnel's
  arrival point, and the tunnels themselves stay open (Q14 still open).
- **R54 (2026-12-06, VS4) - Blight stays on the city stone as it is** (gated on 20 Dire
  Wolves in one life), although the Druid also teaches it at 12: the stone sells permanence.
- **R55 (2026-12-06, VS4) - Lantern leaves the city stone** until `the-lost-lamp` has a
  giver; `api/ascension/lantern.json` stays.
- **R56 (2026-12-06, VS4) - Frost Shield stays on the city stone, visibly locked** (3
  ascensions).
- **R57 (2026-12-06, VS4) - One fill before release: a second boss** (checklist row 17).
  Which boss and where is open (Q28). The other candidates (an active light, more
  combinations) are not fills for this playtest.
- **R58 (2026-12-06, Q28) - The second boss is the Orc Warlord, moved south of the city**
  (PO: "the orc boss with its mouth and protection totems south of the city, relatively
  close to the gate"): the four encounter anchors move from Umberwood into Southgate.
  Levels: Warlord 17, Warbanner totems and Orc Grunts 16 [PLACEHOLDER] (encounter spawns
  read `curveLevel`; the grunts placed at the front keep their spawn levels).
- **R59 (2026-12-06) - Only the arena opens:** the City → Southgate sign moves to the road
  just south of the arena; the Sorrowfen → Southgate sign stays.
- **R60 (2026-12-06) - The front stone moves beside the south gate**, nothing stays in
  Umberwood; its list is unchanged (Keen Eye, Frost Shield, Rime Burst, Wisp Powder).
- **R61 (2026-12-06) - The front stone's price: level 16 and the Warlord killed this life**
  (`kills_this_life` OrcWarlord 1, which counts every credited participant), replacing
  level 25 + `thin-the-orc-line`.
- **R62 (2026-12-06) - The Warlord's two-player fight happens in the playtest itself:** it
  works functionally (PO local test); no separate PO fight before VS5.
- **R63 (2026-12-06) - No wipe of the live DB before external testers** (settles Q2).
- **R64 (2026-12-06) - The timed fresh run to the stone is the playtest's** (R7, R47): no
  separate PO run before VS5; Q26 is judged from the testers' times.
- **R65 (2026-12-06) - No audio in this playtest** (settles Q4): audio C1+ leaves the slice
  (amends R6) and is built after it; VS5 does not wait on sound files.
- **R66 (2026-12-06) - The two level-14 tunnels stay as they are** (settles Q14).
- **R67 (2026-12-06) - The front stone's heirs wake at Reinhard's farmstead** (`spawnpoint-3`),
  replacing `spawnpoint-9`, which lay past the City → Southgate sign.
- **R68 (2026-12-06) - The front stone's ready line:** "You took down the Orc Warlord."
  replaces "You held the line." (line id `you-took-down-the-orc-warlord`).
- **R69 (2026-12-06) - German stays in the same change** (D23; settles Q8): no slice-wide
  pass at VS5.
- **R70 (2026-12-06) - External testers start fresh characters; existing ones stay.** VS5
  clears only leftover `hrnss_*` harness characters (aurad stopped first).
- **R71 (2026-12-06) - The playtest starts on version A and swaps to B halfway**
  (`plan-playtest-versions.md` as designed); the release puts live back on A.
- **R72 (2026-12-06) - The slice is released now, ahead of the playtest:** one full deploy
  of VS2-VS-F1 + R67/R68, so the PO can check live before testers come.
- **R73 (2026-12-06) - The PO tells the testers about B in person** (the versions plan's
  Q7); the in-game announcement names only a restart.
- **R74 (2026-12-06) - The tester handout is English text,** handed to the PO, kept in
  the runbook.
- **R75 (2026-12-06, PT-1206 debrief) - Quest progress stays shared; a helper who misses
  credit is a bug to fix** (`feedback.md` PT-1206 F21 + F49). No tightening of sharing.
- **R76 (2026-12-06, PT-1206 debrief) - A dead player respawns at the nearest discovered
  campfire, not the bound one** (F50). Rest buffs stay tied to the owner's placed fire,
  the campfire traits design unchanged (F20 declined); onboarding explains them (F19, F44).
- **R77 (2026-12-06, PT-1206 debrief) - The underworld exit into the city is removed**
  (F54); the other tunnels stay. Narrows R66.
- **R78 (2026-12-06, PT-1206 debrief) - Every cave and inner-area entrance uses E** (F33):
  walk-in touch areas become talk exits. Needs the E badge visible in darkness (F24); the
  passages plan's owner (a coworker) is told.
- **R79 (2026-12-06, PT-1206 debrief) - Levelling slows; the stone stays at 16 in about
  2 h** (F46, S2): testers ascended at 17-20 after about 2 h, so XP is cut until players
  arrive near 16. Supersedes nothing; Q26 stays open until the next measured run.

## 3. Design

### D1 - The slice's definition of done [adopted by use; item 5 amended by R65]

The slice is done when a fresh player can, on the live server, without cheats:

1. start at level 1 in the Farmlands and reach the city stone at 16 (R20) by questing and,
   where short, the Bluff, in about 2 hours (R7, see Q26), never stuck below a quest's level for want of content;
2. meet every feature on the VS0 checklist (D3) on the way, each at least once;
3. ascend at the stone (ceremony, gift, look, heir home) and start the heir at level 1
   with the picked skill;
4. never leave the slice by walking (R8);
5. ~~play with sound (audio lanes chosen by Q4) and~~ file a bug report from inside the game
   (R65: no audio in this playtest).

### D2 - The progression ledger is a tool, not a table [built in VS0]

The census in §1.1 was a one-off script. VS0 commits it as `tools/progression/` (or a
simharness battery, whichever is smaller): it reads quests, conversants, spawns and the
kill-XP conf, walks the critical path by region and prerequisite (then quest level) and prints the level at each
region's entry, the quest/kill split and the end level. Every fill and tuning chunk
reports its before/after from it. ⚑ It derives, never hardcodes, which quest belongs to
which region (D5's rule: where the work happens).

### D3 - The feature checklist comes from `docs/feature-inventory.html` [built in VS0, §5.1]

VS0 walks the inventory's ~37 features plus everything shipped since (campfire traits,
character entries, ceremony, buff tray, bug report, passages, quest icons) and gives each a
row: **shown where on the route** / **missing (needs a fill)** / **out of the slice (by
design)**. Only "missing" rows become fill chunks (R4). Known candidates, to be confirmed:
more reachable combinations (2 of 11 today), a light-support moment in a dark venue (Lantern), the
heal/revive support role, more than one boss.

### D4 - Bands up to the stone's 12 [STALE since R20, re-proposed in VS3]

| Region | Band | Budget (XP) |
|---|---|---|
| Farmlands | 1 → 5 | 1,610 |
| Deep Woods | 5 → 9 | 3,340 |
| City (hub) + Sorrowfen | 9 → 12 | 4,695 |
| **Slice** | **1 → 12** | **9,645** |

⚑ **This replaces the PO's bands of 2026-10-25** (Woods 4 → 7, Swamp 8 → 12,
`content-zone-7-swamp.md` §0.4) and the Farmlands' 1 → 6: the Farmlands shrink to 1 → 5,
and the Woods widen to 5 → 9 so their mobs (3–9) sit inside it. Today's pass pays ~14,800
against 9,645: the slice is **over budget before any fill**, and every feature fill adds
XP, so tuning must take XP out (D7).

### D5 - The stone's gate, not a cap [RULED R12, built in VS1]

⚑ **Superseded by R12 (2026-11-22; L1, L4).** The design is content only: the city stone's
gate and its "You are max level" line change (English + German, lang record), `maxLevel`
stays 30; `c2a-ascension-site.mjs:394` expects "level 30" and moves with it. Trialled on a scratch copy at a gate of 12: the Go
suite is green (run without the DB) and `-validate` reports 0 findings; harnesses not run.
A stone can also require a finished quest, as the front stone does (Q13). Leaving the
slice later is a content change back.

### D6 - The borders are passages that say "not yet" [SUPERSEDED by R51: built as signs in VS2]

Each walkable route out of the slice (Umberwood, Southgate, Northgate, Glimmerwood,
Greyspine and the coast, the list re-derived from the map by VS2) gets a blocking border
with a passage-style talk exit whose line says the way is closed for now. It reuses the
`Passage` entity (`plan-passages.md`) rather than a new mechanism. ⚑ As read 2026-11-22, a passage cannot refuse travel (`world.Exit.Anchor` is required),
so VS2 most likely uses a blocking border plus a sign NPC with the same line.
The list also covers the City's hidden exit through `underworld` to Grimwatch, and decides
on the Farmlands' level-14 tunnel (Q14). The sketch regions keep
their content untouched, so reopening one is a map edit.

### D7 - Tuning is measured, then walked [built in VS3, scoped by R47; the walk is the playtest's, R64]

The tuning chunk fits the slice to the D4 bands with D2's tool. ⚑ **The quest price is not
a lever:** the half-level price is ruled (`plan-xp-progression.md` D2) and pinned by
`TestContent_QuestXPBudget`. The levers are each quest's `level` (which sets its price),
which quests the slice keeps (e.g. `bears-at-the-walls`, Q9), spawn levels, and
`killXP.base` (R9). The 2-hour target (R7) is checked by a timed PO run on a fresh
character, not by the tool. Balance guardrails (`cmd/simharness/guardrail_test.go`) that
assume level 30 are re-run and re-pinned with a note (`feedback_final_means_first_pass`).

### D8 - The power check is one pass over the catalog and the gifts [built in VS4, §5.7]

Before the first external test: each city-stone catalog entry and each gift is held
against D1 of `archive/plan-ascension.md` (world parity: nothing the world at level ≤ 12
cannot also hand out) and against the heir's first 30 minutes. Out: a ruling per entry
(keep, re-gate, remove from this stone). Entries locked inside the slice (Lantern, Frost
Shield, Blight) are either made reachable by a fill or stay visibly locked.

### D9 - A playtest release checklist [VS5 builds it; Q2 settled by R63 + R70]

The last chunk is a written runbook: no wipe, only the `hrnss_*` cleanup (R63, R70), deploy, the cheat
token kept server-only, a tester handout (controls, the goal, how to report a bug),
what to watch, and where feedback lands (`docs/feedback.md`). It includes the version
swap A ↔ B (`plan-playtest-versions.md` D6; the steps: `plan-playtest-deploy.md` "Version
swap (A ↔ B)").

## 4. What changes for the author

Spawn levels and quest XP change through the content editor or the JSON (the editor's
changes are rulings, `feedback_editor_changes_are_intentional`). Borders are a Tiled edit
on the passages layer (half-live, restart after saving). New quests or NPCs follow the
`add-content` skill and the localization rule (English in `api/lang/en`, German in the same
change).

## 5. Chunks

Fixed chunks, in order. Fill chunks (VS-F#) are added by VS0's ruled checklist.

| # | Chunk | Contents | Size | Needs |
|---|---|---|---|---|
| **VS-P** | The PO playthrough | §5.2: two POs play live and report by prompts; the agent records. Findings rule or re-open §7. Small fixes and redeploys on their word. | S | nothing |
| **VS0** | Feature audit + progression tool | D2 tool committed; D3 checklist written into this doc (§5.1); proposed fill list for the PO. Docs + a tool, no game code. | M | approval |
| **VS1** | The ascension at 12 | R12: the city stone's four gates, its line (EN + DE + lang record), the `c2a` harness's expected level. Q13 may add a quest later. Can jump ahead of VS-P if Q11's go comes. | S | R12 |
| **VS2** | The borders | D6: list of exits out of the slice, a border + passage line each; `-validate` and a walk. | M | VS0 |
| **CE1** (+ chain) | Character entries | As `plan-character-entries.md` designs it (its D1–D11 approval is owed, Q6). | M–L | approval there |
| **VS-F1…n** | Fills | One per "missing" checklist row, as ruled at VS0 (candidates in D3 and §1.1). | S–M each | VS0 ruling |
| ~~**A-C1+**~~ | ~~Audio~~ | Out of the slice (R65): built after it. | | |
| **VS3** | Tuning | D7: bands, kill base, quest prices, spawn levels; the D2 tool's before/after; a timed PO run. | M | fills done |
| **VS4** | Power check | D8: a ruling per catalog entry and gift; the heir's first 30 minutes walked. | S | VS3 |
| **VS5** | Release | D9: runbook, fresh DB or cleanup, deploy, tester handout. | S | everything |

**Per-chunk In-game (PO)** checklists are written when each chunk is planned in detail
(VS0 for VS1/VS2). For VS0 itself: none; the PO reads the checklist and rules the fills.

**Schema per fixed chunk:** VS0 none · VS-P none · VS1 content (stone gate + line), conf none · VS2 zone (passages layer) + lang
(border lines) · VS3 conf + content · VS4 content (catalog) · VS5 none (ops).

**In-game (PO) checklists** for VS1-VS5 are written once VS0 rules the fills: deferred on
purpose, not forgotten.

### 5.1 Feature checklist (filled in VS4, R48; 2026-12-06, HEAD `6c965ac8`)

Source: `docs/feature-inventory.html` (37 features, 2026-07-22) plus what shipped since.
"Shown" means a fresh player meets it on the route without cheats; the evidence is the
slice's spawns (the census's nine regions) and their teach rows, drops and quests.
**Status:** shown · **partly** (present, but thinner than the feature) · **missing**
(candidate fill, PO rules) · **out** (out of the slice by design or ruling) · **not built**.

| # | Feature | Status | Where on the route / why not |
|---|---|---|---|
| 1-6 | Skill engine, effect vocabulary, targeting, buffs, resistances, damage tags | shown | everywhere; resistances: spiders and snakes (poison 0.25), Bears (frost 0.5), harvest structures (`*` 0) |
| 7 | Crit as a stat | shown | base crit; Keen Eye drops from Dire Wolf (10 %) and Elite Wolf (20 %) |
| 8 | Spellbook, points, free respec | shown | from level 1 |
| 9a | Unlock: milestones | shown | 1, 5, 7 (Haste among them) |
| 9b | Unlock: kill drops | shown | Wolf, Dire Wolf, Elite Wolf, Bear, Alpha Bear, Spider, Venom Spider, bandits (Slow, Nova Burst, Damage Burst, Fade, Taunt) |
| 9c | Unlock: NPC teaching | shown | Hendrik, Hermit, Lionett, Dog, Woodcutters, Miner's associate, Lamplighter, Fennick, Shaman, Emberkeeper, Druid, Gnome |
| 9d | Unlock: world exploration (clues) | not built | no clue anchors exist anywhere; GDD source 3 |
| 9e | Unlock: ascension | shown | the city stone at 16 (§5.7) |
| 10 | Combinations | partly | 4 of 11: Paladin, Suppression, Barrier, Wildfire (VS3); Hoarfrost needs two stone rewards, one of them behind 3 ascensions |
| 11 | XP for all participants | shown | any kill with two players |
| 12 | Mob AI: threat, leash, flee, patrol | shown | wolves, bandits, kobolds |
| 13 | Factions | shown | townsfolk NPCs, bandits vs players |
| 14 | Summons and companions | shown | Dog (Summon Companion), Shaman (Summon Totem) |
| 15 | Support mob (seek-healer) | shown | Bandit Healer (Deep Woods, Bluff) |
| 16 | Encounter controller (Orc Warlord) | out | the Warlord stands at the front, outside the slice |
| 17 | Tiers: elite and boss | partly | elites: Kobold Chief, Elite Wolf, Alpha Bear, Elite Bandit ×8; one boss (Spider Queen); D3 candidate "more than one boss" |
| 18 | Authored zones, sub-zones | shown | barn, kobold cave, wolf den, spider den |
| 19 | NPC teaching, lore, quests by dialogue | shown | 30 quests offered (census) |
| 20 | Campfires, respawn, revive, Recall | shown | 13 bind points; Revive at Lionett (6); Recall on the utility bar |
| 21 | Darkness and light | partly | dark caves (`Gloom`); Torch (Lamplighter) and Belt Lantern (Fennick) are passive lights; the active Lantern has no source (R41); the tunnels are Q14's |
| 22 | Chat, server banners | shown | chat panel; banners on unlocks |
| 23-28 | Spellbook UI, ability bar, aura rings, pips, tooltips, banners | shown | HUD |
| 29 | Reconnect token | shown | F5 |
| 30 | Portrait medallions (now C0a-C6) | shown | every actor; looks chosen at the stone |
| 31, 33-37 | Zone editor, cheats, pipeline, harnesses, deploy | out | tooling, not player-facing |
| 32 | Mob roster art | shown | |
| - | Accounts and persistence | shown | login, characters survive |
| - | Quests: kill, harvest, dialogue, markers, journal, tracker, quest icons | shown | Farmlands onward |
| - | Herding | shown | `back-to-the-pen` |
| - | Character entries (Wisp Powder chain) | shown | `light-feet`, `wisp-dust`, `powder-for-pim` |
| - | World map, minimap, fog, fast travel | shown | Fly from discovered fires needs Wisp Powder |
| - | Campfire menu and campfire traits | shown | 1 point per discovered fire, rest buffs |
| - | Buff tray | shown | rest buffs, slows, shields |
| - | Passages | shown | barn, caves, dens |
| - | Regions, roads, atmosphere, region names | shown | Sorrowfen, the roads |
| - | Ascension: ceremony, looks, heir home, memorial stone | shown | city; the heir walk is VS4 step 5 |
| - | CC: slow, paralyze, roots, taunt, retaliation | shown | Slow (Bandit Ranged), Paralyze (Giant Spider), Entangling Roots (Druid), Taunt (Rally Drummer) |
| - | Natural weapons (lunge, maul) | shown | wolf bite, bear swipe, boar gore, stag kick |
| - | Aura drawbacks | shown | Berserker (Alpha Bear, 15 %) |
| - | Professions (harvest auras) | shown | Harvest, Hatchet, Pickaxe and their structures |
| - | Immune label, immune-aware targeting | shown | harvest structures |
| - | Skill VFX | shown | |
| - | Localization (German) | shown | detection on |
| - | Bug report | shown | settings panel (D1 item 5) |
| - | Audio | partly | PF6: one-shots, level-up, region music in sub-zones; the lanes for the playtest are Q4's |
| - | Portal spells (Open Portal, Pull Through) | out | no source anywhere in the world |
| - | Projectiles (Throw Bomb, Throw Mine) | out | no source anywhere in the world |
| - | Grandfather Knot | out | Glimmerwood, outside the slice; Entangling Roots comes from the Druid (R45) |
| - | Underworld tunnels | out | Q14 open; Grimwatch's arrival carries a border sign (R53) |
| - | Day/night, phones, gamepad, feedback survey | out | standing lock, R15, not built, not for the playtest |

**Missing or partly, the candidate fills** (D3's list, confirmed): more than one boss (17);
a light-support moment with an active light (21); the remaining combinations (10). Heal and
revive support are shown (Hermit's Heal, Lionett's Revive, Sanctuary). **Ruled R57:** only
the second boss becomes a fill (VS-F1, Q28); 21 and 10 stay as they are for this playtest.

### 5.2 VS-P: the playthrough session protocol (2026-11-22)

Play the game as it is, on fresh characters, without cheats.
Ruled for today (2026-11-22): the bears quest (Q9) and the two tunnels (Q14) are judged by
playing; solo or together (Q15) is the players' call.
**The POs work only by prompts (PO 2026-11-22: "we will only work via prompts, not by
filling a sheet"): they paste, the agent keeps every record.**

**Input.** Suggested line: `<who> <level> <place>: <what happened>` (`M 7 woods: wolves
chain-pull on the road`). Several lines per message, German or English, a pasted bug
report, a screenshot or plain talk are all fine: never ask for the format.

| They write | The agent does |
|---|---|
| `start` + who is who | stamps the clock (`date`), answers Q15 from it |
| anything | logs each item in `docs/feedback.md` as `VS-P F<n>` with who, level, place, time and live build; fills the table below; replies short. A question gets an answer, not a change |
| `fix F3` / `fix: ...` | changes and verifies, never deploys; replies "ready" with the change, deploy type and what it does to the players |
| `ship` | the go for commit, push and deploy of what is "ready", and the statement that both players are safe. Then verifies and says "reload" |
| `break` / `back` | pauses / resumes the clock; at a break, asks the waiting questions as choice prompts |
| `end` | debrief by choice prompts (watch list, open §7 calls), each with "Decide later"; triage through the four doors; rulings into §2 |

While they play: no choice prompts unless a requested fix is blocked on one.

**A restart under a player (tested 2026-11-22, main world, local):** level, in-level XP and
quests are kept. The POSITION is not saved: after a reload the player stands at the bound
fire, or at the far western start if none was bound. The screen freezes with no banner
(F1), so always tell them to reload. Fights and a running ceremony are lost.

**Fix loop.** Content only (`--content-only`): quests, mobs, skills, recipes, ascension,
milestones, dialogue. Full deploy (~1 min): code, conf, and the content compiled into the
client (`zones`, `props`, `regions`, `atmospheres`, `lang/*/regions.arb`,
`skills/mobs/campfire-aura.json`). Before either: the Go suite (~20 s), `-validate`, and
for content only also `-validate` with a binary built at the live hash (L9). Not during
the session: renamed quest or stage ids, removed skills, `maxLevel`, migrations. After an
XP change, later levels no longer test §1.1: note the build beside them.

| Checkpoint (filled by the agent) | Predicted level | Actual level | Clock | Build | Notes |
|---|---|---|---|---|---|
| Leaving the Farmlands | 7 | 7 | 48 min | `e9c30279` | milestone + first Woods fire (§5.4) |
| Kobold Chief killed | 10 | not logged | | `e9c30279` | killed |
| Leaving the Deep Woods | 12 (11 without the bears quest) | not logged (replay: 12) | | `e9c30279` | bears quest left running |
| Entering Sorrowfen | 12 | not logged | ~87 min | `e9c30279` | |
| Spider Queen killed, quest handed in | 14 (15 killing everything) | **not reached**, ended at 13 | 121 min | `e9c30279` | quest never taken |
| Back at the city stone | 14, opens (needs 12 since VS1) | **not done** | | | VS1's look still owed |
| Ceremony + the heir's first minutes | heir at 1 | **not done** | | | |

**Watch for (the agent tracks these and asks at breaks about the unanswered ones):**

1. Is the Farmlands' hidden tunnel found by accident, and does it kill you?
2. Can you walk or tunnel out of the slice, and where?
3. Is the Dire Wolf quest doable with one wolf in the woods?
4. Does the bears quest feel like a level jump?
5. Does either combination appear (Paladin, Suppression)?
6. Do the caves need a light, and did you have one by then?
7. Does the City give you any reason to stay?
8. Is the Spider Queen a fitting last fight, solo and as two?
9. Which features did you never meet?

### 5.3 Feedback round 1 (VS-P, 2026-11-22): what is fixed when

55 notes, `feedback.md` VS-P F2-F56, plus F1. An imperative note is the POs' ruling (R18);
where one collides with an older ruling or leaves a gap it is a question (§7 Q18-Q25, all ruled the same day: R19-R26).
Evidence checked at `34da212b`, the pushes re-checked at `bc58a9cb`; the POs played
`e9c30279`. **Of the five commits pushed since, none closes a note:** `bc58a9cb` starts F48
in the Farmlands (+12 stags, +2 boars, two stags 1 → 2), and none makes a requested level
change. `77028018` retired Hans's wolf quest (R27).

**Order (R19, amended by R28; CW is ours since R29).** PF1 → PF2 → PF3 (HUD) → then CW starts, beside
PF4 (Words) → PF5 → PF6 → VS3
(only after CW: levels and density both move XP) → VS4 → VS5. PF7 is optional. VS0's audit
and VS2's borders keep their place before VS3. One session per chunk.

⚑ **`api/zones/world.json` has one writer at a time.** PF2 makes all of this side's map
edits in one commit; the file goes to CW once PF3 is pushed (R28). Commit the generated copy
(`backend/pkg/api/zones/`) with every map edit; `23060f46` left it out (`bc58a9cb` caught it up).

| Chunk | Notes | Why together | Size | Deploy | Schema |
|---|---|---|---|---|---|
| **PF1 Rules and bugs** | F1, F40, F55 | Engine behaviour; F1 makes every later redeploy safer | S-M | full | DB none · wire none · conf none · content collision masks |
| **PF2 Quests, teachers, map batch** | F10, F22, F23 (species), F25, F26, F27, F29, F42, F43, F52 | Who gives what; every map edit this side owns | M | full | DB none · wire none (both new mobs reuse an entityType) · conf none · content +2 mobs +1 quest |
| **PF3 HUD** | F4, F9, F11, F12, F15 | Layout, one browser look | M | full | none |
| **PF4 Words** | F2, F13, F14, F17, F19, F20, F21, F28, F32, F33, F34, F38, F39, F41, F56 | All text, English + German in one pass | M | full (client strings) | DB none · wire none · conf none · lang |
| **PF5 Looks** | F5, F6, F7, F8, F16, F18, F30, F31 | One pick sheet for the POs, one atlas repack | M | full | DB none · wire none · conf none · icon keys |
| **PF6 Sound and level-up** ✅ 2026-11-30 | F3, F54 | The audio table | S-M | full | none, client data |
| **CW Levels, density, placement** (coworker's pass `9249a8bf`, the rest ours since R29) | F23 (placement), F24, F35, F45, F46, F47, F48, F49, F50, F51 | §5.5; the coworker's half done, ours is one session | L | full (map) | content + zone |
| **VS3 Tuning** | F36, F37, F44, the stone to 16 (R20) | Needs CW's final levels | M | full (conf) | conf `killXP.base` · content quest levels |
| **PF7 Teachers on the map** | F53 | Optional; needs a small design first | M | full | DB none (`quests.talkedTo` exists) · wire + |
| **SH Skill homes and city trainers** | R36-R41 (feedback 2026-12-05) | §5.6; after CW (one `world.json` writer), before VS3 (it adds quest XP and power) | M | full (map) | DB none · wire none (the new NPC reuses an entityType) · conf none · content +1 mob, ~9 mob files · zone +3 spawns · lang en + de |

**PF1**
- **Step 0, main is red:** `TestContent_CrossValidatesWithNothingUnreachable` fails since
  `77028018`. Add `he-who-cried-wolf` to `parkedQuests` (R27).
- **F1:** the banner branch in `Backend.ts` `onclose` is never reached (likely cause, prove first).
- **F40 is not a regression.** `plan-immune-targets.md` C1 (`863f3884`) only puts immune
  targets last. Its D4, pinned by `TestDamageAura_AloneWithAnImmuneStructureStillStrikesIt`,
  keeps shooting one that is alone in range: zero damage, the cost and combat. **R23:** skip it. That pin and
  `immune-feedback.mjs` (venued on the Bramble wall) change with it; check the paths that
  select on their own (`chargeTarget`). ⚑ The skip belongs in eligibility: with one
  candidate `pickTargets` returns before `hurtableFirst` runs.
- **F55:** 48 mob files carry layer 97 (blocks players). Clear it on talking people and
  animals; stones, objects and bosses keep it. `layers.mobs.npcs` draws under
  `layers.characters` today and moves above. Check that E still offers.
  Herding steers by the sensor, not by bodies, but run one herd to the pen.

**PF2**
- **F22:** the Guard's grant and the journal's "Learned Taunt." go. The other source is the
  Rally Drummer's drop, outside the slice; Hold the Line needs Taunt. R25.
- **F27:** the Guard is Strong's only source, so it is unobtainable until re-homed (R25).
- **F23:** Young Wolves count for no quest (R27). A character still on the retired
  `he-who-cried-wolf` finishes it on forest wolves. The species lands here, CW swaps the
  spawns (Farmlands and Brackenfold).
- **F23/F25 against `plan-dionsburg-quests.md` R8/D8**, which retired this very quest: withdrawn (R21).
- **F25:** remove the Shaman's row and text; keep the stage id for saved characters.
- **F26 (park it in `parkedQuests` too):** remove the offer, keep the turn-in: Bob McMarble holds it running on live. Rules Q9.
- **F29 (R24):** a new species `MinerGuildAssociate` on the Miner's entityType, teaching
  Pickaxe only, styled on the Lumberjack Guild Associate. Spot: outside the Anvilguard
  Forge (about -43.5, -23.5) [PLACEHOLDER]. The debug Miner and his quest stay as they are.
  ⚑ The slice's three rockfalls are in the Farmlands, so they open on the way back.
- **F42:** cost 0.0116 + 0.001867 per level → 0.020 + 0.0032 [PLACEHOLDER], about 1.7×.
- **F43:** `respawnTicks` 9000 (5 min) per spawn in `world.json` → 3600 (2 min) [PLACEHOLDER].
- **F10:** beside the ascension stone in the nave, off the path to it [PLACEHOLDER];
  `c3-memorial` follows.
- **F52:** kill 8 Lake Crabs [PLACEHOLDER], priced at the crabs' placed level. Draft: row
  "Any other trouble in the camp?" · "These damn crabs keep crawling into our hammocks and
  pinching our toes. Get rid of them for me, would you, lad?" · accept "Good. Watch your
  toes out there." · running "Still hearing claws at night." · done "First good night's
  sleep in weeks. The crew owes you one." ("lad" is the POs' word, for every player.)

⚑ **PF2 reds to expect:** the roster pins in `items/mobs` and `cmd/simharness` (two new
mobs), `TestContent_QuestXPBudget` (the crab quest's entry), `c2-kill-quests` (runs the
bears quest end to end). Young Wolf needs its plural in both languages (D24).

**PF3** (desktop; the phone layout must not move)
- **F4:** one strip in the body for both: points + Reset (the Campfire tab already has it).
- **F9:** players draw at the 30 px default, NPC plates at 16: players → 16.
- **F11:** one row (?, magnifier, zoom in, level, zoom out) above the Focus bar, nothing removed (R26).
- **F12:** 2×2 under the minimap; badges move along; game tooltips, never `title`; the
  quest tracker takes the freed height.
- **F15:** a scrim on `#alertBanner`.
- **F12 needs four PONETI picks here,** ahead of PF5's sheet: show crops first, then
  a small atlas repack (PF5 repacks again).

**PF4** (display text only: ids and keys stay)
- **F2:** `NameGenerator.ts` is three arrays in code; the female list is never used. ⚑ Most
  names are The Flintstones' characters: replace before external testers. Move them to a
  data file, use both lists, stop `substr(0, 20)` cutting a name into an invalid one. A
  list needs about 40 first and 40 last names [PLACEHOLDER], letters or digits with single
  space ' - _ between them, first + space + last at most 20 characters.
- **F13:** the ambient bubble only; the greeting inside the dialogue stays. This also ends
  the Crier's case of the 2026-10-11 "hail overlaps !" row.
- **F14:** the second banner line (`Backend.ts`, key `unlock.appearance`).
- **F17:** a conditional line on `the-millers-ring` completed; "husband's" gets its apostrophe.
- **F19:** drop the root `ask-teach`; lost → herd → teachings already leads there.
- **F20:** tracker, journals and Reinhard's lines say Alpha Boar and lose the den; the
  title "The Beast of the Farmlands" stays (minimal change).
- **F21:** today's title is "The Pest in the Granary"; 3 quest lines + about 7 of Reinhard's.
- **F32:** content only: the five offer rows move inside the "What happened here?" node.
  Running and turn-in rows stay on the root.
- **F23's words:** the Crier's and the journal's "wolves on the west road" now mean the
  forest's wolves and say so.
- **F33:** also Fritz's two "near the road" lines.
- **F34:** nameplate + welcome. **F38:** the id `LongRangeStrike` stays.
- **F56:** three "nothing else" gate tooltips, 21 em dashes in the English UI file, the
  German equivalents, and up to 18 hardcoded candidates in TS/HTML to check.

**PF5**
- **F30: 18 placed NPCs share three faces.** Farmer (9): Reinhard, his wife, Benjamin,
  Farmhand, Hans, Hedda, Tobias, Zacharias, Woodcutter 3. Hooded woman (4): Henrik (F8),
  Fritz, Captain Brack, Deckhand. Prophet (5): Hermit, Fennick, Pim, the Governor, Wanderer.
- **F6: 16 skills have no `packIcon`:** the six camp traits, Hatchet (F31), Bulwark,
  Bursting Totem, Charge, Demoralize, Entangling Roots, Nature's Swiftness, Terrify,
  Thorns, Vanish. Check Recall and Camp too.
- **F38's icon:** Short Bow shares `spear-thrust` with both spear skills; pick a bow. Its
  projectile is already an arrow.
- **F5:** read as the `villager` appearance portrait (Human_01).
- **F7:** stop drawing the dwell circle; its range still drives discovery, E and flight.
- **F16:** player rings take the mob tier tint (dark grey) today, so each item needs its
  own tint. Avoid the elite silver and boss gold.

**PF6**
- **F3:** `music: forest` on Fields, FieldsForestBlend and Swamp. Part of both beaches and
  every sub-zone (barn, dens, caves) would fall back to the title; default: they play their
  region's forest track. A Farmlands track of its own waits for the composer.
- **F54:** today a banner + floating text. Add a rough burst on the token and one
  placeholder one-shot (audio C3 slice). Sound is muted by default (audio R1).

**VS3**
- **F37:** green is correct for the data: the quest is level 6 (green from 9, gray at 12),
  its wolves 8. A kill quest's level follows its targets' placed level after CW. Bob also
  confirmed watch item 3: 1 of 4 counted, one Dire Wolf in the woods.
- Kill base and quest levels: §5.4, under R22. ⚑ **Since R47: no XP lever moves in VS3.**
  Today's bands already rise (Farmlands 1-5, Woods 6-11, Sorrowfen 11-15, Bluff 13-16), so
  Q1 needs no new bands.
- **F37 (still open):** `dire-wolves-in-the-forest` is level 9 against Dire Wolves placed at
  9-11; raise it to match its pack (the `TestContent_QuestXPBudget` pin moves with it).
- **The stone (R20, R49):** the four `minLevel` gates in `ascension-stone.json` 12 → 16
  (change all four together), then `c2a` and `c1-front-stone` (which stone is cheaper)
  re-run. Level only.
- **The D2 tool (R50):** commit the census as `tools/progression/`; report its numbers in
  the ledger. The timed fresh PO run to the stone closes the chunk (R47).

**In-game (PO) per chunk:** PF1 redeploy under a player, a lone mushroom, walk through
Reinhard · PF2 both wolf quests, the Guard, Pickaxe, the crabs · PF3 1280×800 and 1920×1080
with six quests tracked · PF4 read each changed line in EN + DE · PF5 the pick sheet, then
a walk past every NPC · PF6 walk Farmlands → City → Swamp unmuted, one level-up · CW walk
each region at its level · VS3 a timed fresh run to the stone.

### 5.4 Example walkthrough: Bob McMarble (live, 2026-11-22; F36)

Read from the character's row (read-only) and the server journal. Times are minutes from
joining. Two players together (Q15). No cheat executed during the run.

| Minute | Recorded | What was happening |
|---|---|---|
| 0 | L1 | joins |
| 7 | | Harvest equipped |
| 22 | | Short Spear + Spear Throw from Henrik |
| 37 | L5 | Discipline milestone |
| 42 | | Summon Companion from the Dog |
| 48 | L7 | Haste milestone; a minute later the first Deep Woods fire |
| 70 | | Long-Range Strike (Dire Wolf drop), at 5 points by minute 75 |
| 87-90 | | swamp fires, Belt Lantern from Fennick |
| 91 | | both players die |
| 102 | | last skill change |
| 121 | **L13, 12,492 XP** | last save |

- **Quests:** 18 done (5,268 XP). Running: bears, Dire Wolves (1 of 4), mushrooms, Alpha
  Bear, the chest. Never taken: Spider Queen, He Who Cried Wolf (never spoke to Hans or
  the Governor), Back to the Pen.
- **Kills: 235, about 58 % of the XP** (7,224 after the death's loss). §1.1 predicted 23 %,
  because it counted only the kills quests ask for. **Kills, not quests, are the
  overleveling.** §1.1's end level was close for the wrong reason.
- **Not reached:** the Spider Queen and the ascension. VS1's PO look is still owed.

**Replay** of that ledger with the game's award formula. The save holds kills per species
only, so mob levels (from the spawns) and the order (by region) are assumed, and the death
is not modelled: it runs 11 % over the record. Compare rows, not absolutes. VS0's tool
(D2) takes over the replay and §5.5's density and road gauges, which were session scripts.

| Scenario | Out of Farmlands | Out of Woods | End | XP |
|---|---|---|---|---|
| As played | 7 | 12 | 13 | 13,832 |
| The requested levels (wolves 6, boars 4/6, swamp +3) | 7 | 13 | 14 | 17,169 |
| As played + open quests + bears | 7 | 12 | 15 | 19,488 |
| As played + open quests, no bears | 7 | 12 | 14 | 17,197 |
| Requested levels + open quests, no bears | 7 | 13 | 15 | 20,669 |
| The same, kill base 15 | 6 | 12 | 15 | 18,052 |
| The same, kill base 12 | 6 | 11 | 14 | 16,292 |
| Requested levels, as played, kill base 12 | 6 | 11 | 13 | 12,710 |

⚑ The level raises alone add about 3,300 XP, one level; more density adds more.
**Against the stone at 16 (21,611 XP), with the kill share accepted (R22):** at
base 20, the requested levels plus every open quest come within about 1,000 XP of 16 in
the replay (about 11 % optimistic), and a run like Bob's needs the Bluff for the last two
levels or so. Outlevelling a zone's mobs (F36) stays VS3's target. Re-replay after CW. The bluff
grind from 13 to 16 is 9,737 XP, about 46 at-level bandit kills.

### 5.5 CW: levels, density, placement (the coworker's list, ours since R29)

Baseline `bc58a9cb` (its moves kept the road counts as they were). `23060f46` moved six Deep Woods spawns at unchanged levels.

| Note | Asked | Today |
|---|---|---|
| F24 | Forest wolves ≥ 6 | 50 of 55 surface wolves are 3-5, the den's three are 5 |
| F23 | Farmlands wolves = Young Wolves | 6 in the Farmlands, 2 in Brackenfold (after PF2) |
| F35 | Boars 4 north, 6 south (north = smaller y, Reinhard at 8.6) | north 3-4, south and west 2-3; the Alpha Boar is 4 and would sit below its boars |
| F50 | Swamp 11-15 | 8-11, Giant Spiders 11-12, Spider Queen 12 (would sit below her swamp) |
| F45 | Bluff 13 south → 16 north, dense, all bandit types, elites in the north | 5 bandits of 5-7 + 1 bear. It borders level 6-7 woods: the entrance is a step of 6 levels |
| F46 | Bandits weaker for their level | against a wolf of the same level 1.96× HP and 1.8× damage, and the blade hits two targets; both scale from level 1, so the gap holds at every level. The harness's plain level-7 player beats the wolf and loses to the bandit in 200 of 200 |
| F48 | Always one on screen, usually 2-3 (screen 20×12) | empty screens: Farmlands 23 % (36 % before `bc58a9cb`), Brackenfold 86 %, Woods 14 %, Swamp 30 %, Bluff 86 %; medians 2, 0, 4, 1, 0 |
| F49 | Safe roads | spawns whose aggro circle touches a road: Woods 29 of 121 (28 before the map fix), Swamp 30 of 37 (unchanged), before wandering |
| F51 | More beach crabs | 6 (the quest asks for 8) |
| found | | the new bog patch at (-100.6, 101.7) lies on about 2 units of road; before the map fix no road centre was in a bog |
| found | | one Dire Wolf in the woods for a quest that asks for 4 |


**Re-check 2026-12-05 (after `9249a8bf`; the coworker stops, R29).** Done by the coworker:
F23 (7 Farmlands + 2 Brackenfold Young Wolves), F24 (woods wolves 6-8, den 7 + Elite 9,
kobolds 9-10), F35 (Farmlands boars 3-5, Brackenfold boars and Alpha Boar 5), F50 (Sorrowfen
11-15, Spider Queen 15), F51 (12 Lake Crabs), F48 in the Farmlands, Woods and Sorrowfen (+75
spawns; their count: empty screens 10/4/1 %). The bog patch: adjusted (R29). Left: F45, F46,
F48 in Brackenfold and the Bluff, the Dire Wolves, F47 (→ VS3, R35).

F49 remeasured, the same gauge as above (it reproduces 29/121 and 30/37 on `bc58a9cb`):
hostile spawns with a level whose aggro circle reaches a Road or Cobblestone path, before
wandering. Deep Woods 29 of 133 (the new spawns are clear, the old were never moved),
Sorrowfen 46 of 83 (new spawns kept 1.5 off, inside a 3+ aggro), Bluff 5 of 6, Farmlands and
Brackenfold 0. **Ruled done at this count (R34).**

**CW (one session, one map commit, R35).** Numbers are [PLACEHOLDER].
1. **F46 (R30), files first.** Bandit `baseMaxHealth` 108 → ~75; `BanditBlades` `damageHP`
   11.25 → ~8.4, `damageHPPerLevel` 1.88 → ~1.41 (−25 %), `maxTargets` stays 2. Measure with
   the duel from §5.5's F46 row (a plain player of level L against one Bandit and one Wolf
   of level L, 200 runs, L = 7 and 13): the player must beat both at L 7, the bandit
   fight lasting about 1.3× the wolf's. Run the same duel for BanditRanged, BanditHealer,
   BanditPyromancer, RallyDrummer and EliteBandit (elite: against the elite wolf), and
   retune only an outlier. Never lower `maxLevel` (manual §2).
2. **F45 (R31), the Bluff.** About 60 spawns, replacing today's 6 (5-7 + a bear). Level by
   y: 13 at the south edge (y ≈ −34, the woods border) → 16 at the north (y ≈ −104).
   Camps of 3-4 mixing Bandit, BanditRanged, BanditHealer, BanditPyromancer and
   RallyDrummer; EliteBandit only north of y ≈ −69, about one per camp there. A bear or
   two may stay as wildlife at the band. Target: at most 10 % empty 20×12 screens. The
   woods side is 9-10, so the entrance is a step of 3-4 levels (was 6).
3. ~~**F48 (R32), Brackenfold.** About 30 spawns at 4-6 in groups of 2-3: boars, stags,
   Young Wolves, a bear or two. Target: the Farmlands' about 10 % empty screens.~~
   Dropped: Brackenfold is outside the slice (R32 withdrawn).
4. **Dire Wolves (R33).** Three more round the one at (−160.9, 23.7), levels 9-10, so the
   quest's 4 stand in one place.
5. **Placement habit:** new spawns keep off the roads by aggro + 1 where there is room
   (the coworker's habit), a habit, not a gate (R34).
6. **Gauges at the end:** empty-screen share for the Bluff, the F49 count
   (record it, no target), the Bluff level spread, `TestContent_QuestXPBudget`; and
   `-validate`, the Go suite, `pf2-slice-world` (its spawn pin moves).

**CW result (2026-12-05, `63ab1161`).** F46: Bandit HP 70 (not ~75: TTK moves on the
player's 1.33 s tick, 75 reads 1.5× the wolf, 70 reads 1.25×), Blades 8.4 + 1.41/level;
EliteBanditSlash 11.7 + 1.67/level (it was 2× the Elite Wolf's damage with its crits; now
kills the duel player in 9.4 s against the Elite Wolf's 13.4 s). Duel at level: Wolf 100 %
5.33 s, Bandit 100 % 6.67 s, Ranged/Healer/Pyromancer/Drummer 100 % (Pyromancer and Drummer
9.3 s, unchanged); under version B (HP ×1.3) the Bandit duel is 88 % wins, the Wolf 100 %.
The sim's plain bot loses any pack of 2, wolves included. F45: 20 camps of three + a bear,
61 spawns, levels 13 ×14, 14 ×22, 15 ×18, 16 ×7, 8 elites all north of y −75; camps ≥ 7
apart, hostile spawns ≥ 12 from a fire, off roads by aggro + 1. R33: Dire Wolves at
(−162.93, 22.7) 9, (−163.43, 27.7) 10, (−161.43, 31.2) 10: the anchor stands in a Wolf
pack, so the pack is strung 2-8 units north-south; each ≥ 1.5 from any spawn and ≥ 7.9
from a Stag. Gauges: Bluff empty screens 85 % → 8 % (median 3); F49 Deep Woods 29/136,
Sorrowfen 47/83, Bluff 0/61, Farmlands 0/17. Verified: `-validate` 0, Go 40 ok / 0 FAIL,
vitest 2072/0, `pf2-slice-world` 13/13, boot 721 world spawns.
⚑ The gauges, as rebuilt this session: a *fighter* is a spawn with a `level` whose faction
is not flora or townsfolk; *hostile* adds "faction-less or hostileTo aligned". Empty
screens: screen centres on a 1-unit grid inside the region (last-wins), a 20×12 box round
each, share with no fighter. F49: hostile spawns of the area's own list whose aggro circle
reaches a Road or Cobblestone path (aggro + half width). On today's map they read the
coworker's Farmlands/Woods/Sorrowfen as 4/5/5 % (their 10/4/1 %).

**Doubled 2026-12-06 (R42, PO after testing CW).** Every Bluff camp grows from 3 to 6: 121
spawns (120 bandits + the bear). The camp centres and gauges above stand; the new members
fill a template (2 melee, an Elite counting as one; 2 Ranged; 2 supports, at most one Healer
and one Drummer per camp) at the camp's level, 1.5-3.5 from its centre, under the same
clearances. Ledger: §11 CW.

**Schema:** DB none · wire none · conf none · content 1 mob (+ maybe other bandit files) +
1 skill · zone spawns (`world.json` + its generated copy in `backend/pkg/api/zones/`).

### 5.6 SH: skill homes and the city trainers (PO 2026-12-05, R36-R41)

**Built 2026-12-06 (§11 SH).** The table is the design; where the build differs, R39's
amendment and R43-R46 rule.

**Census (2026-12-05, session scratchpad script; D2 makes it a tool).** Of 96 player skills
about 30 are reachable in the slice. Not candidates: the test rigs (Omni ×3, Overcharge),
Recall (free on the utility bar), the 11 recipe results, the stone-only gifts. **CW brings
three for free** if its Bluff gets the Bandit Pyromancer (Nova Burst) and the Elite Bandit
(Damage Burst, Fade): check after CW, do not place them twice.

| Skill | Home | Gate / chance [PLACEHOLDER] | Kind of change |
|---|---|---|---|
| Firebolt, Ignite, Fire Ward, Immolate, Fire Shield | Emberkeeper, placed in the City | 8 / 9 / 11 / 12 / 13 | teach rows reworked, Bind Elemental row removed, 1 spawn |
| Lightning Strike, Thorns, Entangling Roots, Blight, Nature's Swiftness | new nature trainer in the City | 8 / 10 / 11 / 12 / 13 | new mob (reuse an entityType, PONETI bust), 1 spawn |
| Revive | Lionett | 6 | teach row |
| Sanctuary | Hermit | 12 | teach row |
| Onward | `crabs-in-the-hammocks` turn-in (Captain Brack) | quest 14 | teach grant on the turn-in |
| Strong | `the-alpha-bear` turn-in (Fritz) | quest 10 | teach grant on the turn-in |
| Taunt | Henrik | 8 | teach row |
| Tough | Bear drop | about 20 % | `unlocks` entry; opens Barrier (Hardy 3 + Tough 3) |
| Recover, Summon Totem | Shaman, placed by the Deep Woods Dire Wolf pack (R33) | 4 / 5 (as authored) | 1 spawn |

**Combinations after SH:** Paladin, Suppression, Barrier, Wildfire (Ignite 3 + Immolate 5):
4 of 11, up from 2.

**Watch:**
- The Shaman's quest asks for 6 Dire Wolves; the slice has 4 after CW (the pack; Brackenfold's
  one is outside the slice since 2026-12-05), so it needs respawns. Lower the count or accept it at the look.
- The Emberkeeper's `_comment` and his quest's `_comment` cite old coordinates and counts:
  rewrite them as authoring notes. His Torch row is not part of R37: keep or drop it with
  the roadmap's open "the new Torch has no role" call.
- `bandits-at-the-shrine` (6 Bandits, level 12) and the two new quest rewards add XP and
  power before VS3; VS3's replay counts them.
- Strong and Taunt remove two "no source" notes (PF2's ledger, R25); Hold the Line still
  needs Call for Aid, which stays out.
- The new NPC's name and lines are drafts for Annie or the PO; English in `api/lang/en/`,
  German in the same change.

### 5.7 VS4: the city stone's catalog against D8 (2026-12-06, HEAD `6c965ac8`)

The city stone (`api/mobs/ascension-stone.json`, level 16) offers nine rewards in this
order: Envenom, Frostbite, Keen Eye, Rime Burst, Venomward, Wisp Powder, then the gated
Blight, Frost Shield, Lantern. Looks: portraits crowned-heir and elder-sage, ring
ring-heirloom, bonus look gold-amulet. Each reward is held against world parity (the
world inside the slice hands out the same power by level 16) and against a level-1 heir.
The level-1 yardstick: Hendrik teaches Spear Throw at level 1 (25 damage, radius 2.6,
10 s), the strongest early nuke.

| Reward | Gate | Its world twin (numbers equal, type swapped) | In the slice? | Heir at level 1 | Proposed |
|---|---|---|---|---|---|
| Envenom (cooldown, poison) | none | Ignite (fire) | Ignite: Emberkeeper at 9; Envenom: stone only | below Spear Throw (6.3 × 3 over 3 s, radius 1.5) | keep |
| Frostbite (aura, frost) | none | Damage (physical) | Damage is free at level 1 | identical to Damage except on Bears (frost 0.5) | keep |
| Keen Eye (passive, crit) | none | itself | Dire Wolf 10 %, Elite Wolf 20 % | +2 % crit | keep (sells permanence) |
| Rime Burst (cooldown, frost) | none | Damage Burst (physical + bleed) | Damage Burst: Elite Bandit 50 % (Bluff, 15-16) | below Spear Throw (22, radius 1.5) | keep |
| Venomward (aura, poison resist for the group) | none | Fire Ward (fire) | Fire Ward: Emberkeeper at 11 | no poison in the Farmlands | keep |
| Wisp Powder (Fly) | none | itself | Gnome's chain at 12 (CE) | flies between fires the heir has discovered | keep (CE ruling) |
| **Blight** (aura, nature dot) | 20 Dire Wolves in one life | Immolate (fire) | **taught by the Druid at 12 (R38)**; the slice has 8 Dire Wolves, respawning | the only reward that is a level-12 skill line in a level-1 hand | **keep (R54)** |
| **Frost Shield** (passive, retaliate slow) | 3 ascensions | itself | Troll drop, Trolls outside the slice (y 175) | not reachable | **keep, visibly locked (R56)** |
| **Lantern** (active light) | `the-lost-lamp` completed | itself | **never**: the quest has no giver (R41) | not reachable | **remove from this stone (R55)** |

**Findings.**
- **Parity holds for all nine.** Six are a world skill's numbers with one tag swapped, two
  are world skills themselves, one is a capability the slice also teaches.
- **Blight lost its reason.** Its gate was "hunting the forest earns the forest's way of
  killing" when nothing else taught it; since SH the Druid teaches it at 12. As a stone
  reward it now sells only permanence and the level-1 start, and it is the one entry whose
  start is not matched by a level-1 world skill.
- **Lantern is a dead row:** locked for good, naming a quest nobody offers.
- **Frost Shield cannot open in a playtest** (3 ascensions); a visibly locked veteran gate
  is what the README intends (gates are shown, recipes are not).
- **The front stone** (Umberwood, level 25: Keen Eye, Frost Shield, Rime Burst, Wisp
  Powder) is outside the slice; no change.
- ⚑ **The list order is tested:** `c2a-ascension-site` and
  `TestAscensionSites_AtLeastOneOrdersItsRewardsItself` read it; any removal re-runs both.

**Measured (2026-12-06, VS4 step 5, the heir walk's simulated half).** The simharness
now takes a cooldown (`-player-cooldown Name[:level]`, pressed whenever ready and a mob is
in reach). A level-1 player, 100 HP, crit 0.05, 200 fights each; time to kill, median:

| Loadout at level 1 | Boar 3 | Boar 5 | Young Wolf 4 |
|---|---|---|---|
| Damage (free at 1) | 8.0 s | 10.7 s | 9.3 s |
| Damage + Spear Throw (Hendrik, level 1) | 6.7 s | 8.0 s | 6.7 s |
| Short Spear + Spear Throw (Hendrik, level 1) | 8.0 s | 9.3 s (115/200 won) | 8.0 s |
| Damage + Envenom (gift) | 6.7 s | 8.0 s | 6.7 s |
| Damage + Rime Burst (gift) | 6.7 s | 8.0 s | 6.7 s |
| Frostbite (gift) | 8.0 s | 10.7 s | 9.3 s |
| Damage + Keen Eye (gift, crit 0.07) | 8.0 s | 10.7 s | 9.3 s |
| Blight (gift) | lost 200/200 | lost 200/200 | lost 200/200 |

- **No gift beats the level-1 kit.** Envenom and Rime Burst match Damage + Spear Throw;
  Frostbite and Keen Eye change nothing measurable here.
- **Blight at level 1 is the weakest pick, not the strongest:** with a 1,000-HP pool it
  needs 14.6 s for the level-3 Boar (Damage 8.0 s), the boar kills a 100-HP heir in about
  14 s; at level 5 it reaches 8.6 s. An heir who picks it still holds Damage and can switch.
  R54 (keep) stands on the numbers.
- **The handover, in the browser** (`c2a-ascension-site`, 51/52, the red is the known WebGL
  console error): after the ceremony the heir is created and joins at level 1
  (`XP 0/300`), holds Rime Burst at 1/5, and wakes 0.2 u from where a fresh character
  wakes (the city stone authors no heirHome).
- **Left for a person:** feel and pacing of the heir's first stretch; folded into the
  playtest unless the PO wants a look first.

### 5.8 VS-F1: the Orc Warlord at the south gate (designed 2026-12-06, R58-R61; built 2026-12-06, §11)

**Today:** the encounter (`backend/pkg/aura/encounter/warlord.go`) reads four anchors of
`world.json` (`warlord-home`, `warbanner-1`, `warbanner-2`, `wave-mouth`), authored on the
Umberwood area at y ≈ 170. The boss is invulnerable while either totem stands; 3 grunts
charge from the mouth at 66 % and 33 %; he returns about 5 min after a kill, announced
server-wide. Southgate (-92..-3, 36..108) holds the army camp at the gate, Mercenaries
11-12, Boars 9-10 and two fires (`spawnpoint-8`, `spawnpoint-9`).

**Steps.**
1. Anchors: move the four from Umberwood's area to Southgate's, about 15-20 u south of
   the gate, clear of the army camp and the Mercenaries [PLACEHOLDER, PO nudges in Tiled].
2. Levels (R58): `curveLevel` OrcWarlord 23 → 17, WarbannerTotem 20 → 16, OrcGrunt 20 → 16.
3. The gate sign (R59): City → Southgate `PlaytestBorder` moves from (-48.5, 38) to the
   road just south of the arena; the Sorrowfen → Southgate sign stays.
4. The front stone (R60, R61): its spawn moves from Umberwood (-46.6, 132) beside the
   south gate (measured clear of the soldiers, the city stone and the gate sign: `E` goes
   to the nearest conversant); gates 25 + quest → 16 + `kills_this_life` OrcWarlord 1 on
   all its gated nodes; `heirHome` `spawnpoint-11` → `spawnpoint-9` [PLACEHOLDER];
   rewrite its `_comment` as an authoring note.
5. Text: the return banner ("has returned to the front!", `lang.KeyWarlordReturned`)
   names the south gate; English and German.
6. The census: Southgate's arena is in the slice; decide in the session whether the tool
   counts the whole Southgate area or only the encounter.

**Effects.** Call for Aid (Warlord, 100 %) opens Hold the Line (with Taunt) and Field
Medics (with Heal): 6 of 11 combinations. Rejuvenation (25 %) gets its only slice source.

**Tests.** `-validate` (world, debug) · Go suite (`encounter`, `ascension_site_content_test`,
heir homes, xpFactor / interaction pins that name the stone) · `c1-front-stone` (new venue,
new price) · `vs2-playtest-border` (the moved sign) · simharness guardrails (the front
band is exempt; check) · a PO fight with two players.

**Schema:** DB none · wire none · conf none · content 3 `curveLevel` + the front stone's
gates and heir home · zone: 4 anchors, 1 stone, 1 sign moved · lang 1 line (en + de).

## 6. Test strategy

- **The D2 tool is the slice's main gauge:** each chunk records the end level, the entry
  level per region and the quest/kill split in its ledger.
- **Go:** VS1 adds no pin of the number 12 (R10: nothing hardcoded for the playtest); the
  suite, `TestLang` and `-validate` are its gate. Content tests
  derive (`TestContent_QuestXPBudget` stays the quest-price pin).
- **Boot:** `aurad -validate` (and `-validate -debug-zones`) after every content or zone
  chunk.
- **Harness:** the `verify` skill's legs for whatever a chunk touches; VS2 adds a walk
  check that each border refuses passage.
- **PO:** a timed fresh-character run at VS3 and VS5 (target ~2 h, R7); one ascension and
  the heir's first stretch at VS4.

## 7. Open PO calls

- **Q1 - (✅ settled 2026-12-06 by R47: the placed levels already band 1-5 · 6-11 · 11-15 · 13-16) (⚑ stale since R20: re-propose up to 16 in VS3) The bands up to 12.** Proposed D4: Farmlands 1 → 5, Woods 5 → 9, City + Swamp
  9 → 12 [PLACEHOLDER], replacing the 2026-10-25 bands (Woods 4 → 7, Swamp 8 → 12).
- ~~**Q2 - (deferred 2026-11-22 to VS5) Wipe the live DB before external testers?**~~ RULED 2026-12-06: R63, no wipe. It is
  losable (no backups, by ruling). With R12 nothing caps existing characters, but one at
  12+ can ascend at once.
- ~~**Q3 - Which stone ends the slice?**~~ RULED 2026-11-22: R14, the city stone.
- ~~**Q4 - (deferred 2026-11-22 to after VS-P) Which audio lanes does the playtest need?**~~ RULED 2026-12-06: R65, none. Proposed: C1 (foundation) + one-shots
  + region music; ascension music if it is cheap.
- ~~**Q5 - Are phones in the playtest?**~~ RULED 2026-11-22: R15, desktop only.
- ~~**Q6 - (deferred 2026-11-22 to after VS-P) Character entries' D1–D11 approval**~~ CLOSED 2026-12-06: CE1-CE5 built and live 2026-12-05., owed
  before CE1 (`plan-character-entries.md`). It locks campfire Fly, which is free today.
- ~~**Q7 - Do the 4 debug-only givers and the Lantern quest come into the slice?**~~ RULED
  2026-11-22: R16, VS0's checklist decides.
- ~~**Q9 - `bears-at-the-walls`**~~ RULED 2026-11-22 by F26 (R18): the City Guard stops
  offering it; the turn-in stays for characters who hold it.
- ~~**Q8 - (deferred 2026-11-22) German for new lines:**~~ RULED 2026-12-06: R69, same change. same change as always (D23), or a
  slice-wide pass at VS5? Proposed: same change. The standing rule (D23) applies meanwhile.
- ~~**Q10 - Where do the POs play today?**~~ RULED 2026-11-22: R13, live.
- ~~**Q11 - How is the ascension tested today?**~~ RULED 2026-11-22: by the fix, not the
  cheat: VS1 built, committed, pushed and fully deployed ahead of VS-P (L9).
- ~~**Q12 - R1 again: gate or cap?**~~ RULED 2026-11-22: R12, gate only.
- **Q13 - (✅ RULED 2026-12-06: R49, level only) (deferred 2026-11-22; ⚑ the 12 below is 16 after R20) What opens the stone besides the level?** Level 12 alone opens it before the
  swamp. Proposed: level + `the-spider-queen` completed.
- ~~**Q14 - The two level-14 tunnels:** keep, retune or close.~~ RULED 2026-12-06: R66, keep. Proposed: after VS-P.
- ~~**Q15 - How do the two POs play?**~~ ANSWERED by VS-P: together (the same level-5
  second, the same death).
- ~~**Q16 - When is the census script saved as a tool?**~~ RULED 2026-11-22: in VS0 (D2).
- ~~**Q17 - (deferred 2026-11-22 to after VS-P) Approval of this plan:**~~ CLOSED 2026-12-06: every chunk since was built on the PO's go. both POs refine it
  with the playthrough's notes, then approve. Nothing further is built until then.
  ⚑ R19 ruled the fix order; PF1 got its own go 2026-11-22 (the PO's prompt); PF2 was built 2026-11-23, PF3 2026-11-24, PF4 2026-11-25 (its go the same day), PF5 2026-11-26 (its go the same day), PF6 2026-11-30 (its go the execution prompt).
- ~~**Q18 - End level and the Bluff**~~ RULED 2026-11-22: R20, stone 16, Bluff open.
- ~~**Q19 - Wolves on the Road against DQ R8/D8**~~ RULED 2026-11-22: R21, keep both.
- ~~**Q20 - Immune targets**~~ RULED 2026-11-22: R23, never targeted.
- ~~**Q21 - The Pickaxe's teacher**~~ RULED 2026-11-22: R24, a new guild associate.
- ~~**Q22 - Taunt and Strong**~~ RULED 2026-11-22: R25, re-home later.
- ~~**Q23 - The cut-off zoom note**~~ RULED 2026-11-22: R26, only horizontal.
- ~~**Q24 - XP**~~ RULED 2026-11-22: R22, after the level pass; 60 % from kills is fine.
- ~~**Q25 - The order**~~ RULED 2026-11-22: R19.
- ~~**Q27 - What starts the Dionsburg news chain (DQ2) and leads to the Governor**~~ MOVED 2026-12-06 to `plan-dionsburg-quests.md` §7 Q6. now that
  Hans's quest is retired (R27)? Today nothing does. Proposed: decide with Annie before DQ2.
- ~~**Q26 - Does R7's ~2 h still hold with the stone at 16?**~~ RULED 2026-12-06: R64, judged from the playtest. Bob reached 13 in about 2 h.
  Proposed: keep 2 h to the Bluff and judge the last stretch at VS3's timed run.
- ~~**Q28 - (R57, 2026-12-06) The second boss: which and where?**~~ RULED 2026-12-06: R58-R61 (VS-F1, §5.8). A fill (VS-F1) before
  VS5. Open: an existing mob raised to boss tier or a new one, its venue in the slice, its
  level band and drops.

## 8. Landmines

- **L1 - A conf cannot carry a slice-only cap.** `TestTrackedConfs_ResolveToIdenticalGameTuning`
  requires every tracked conf (the live one included) to resolve to the Go defaults. A cap
  of 12 means changing the Go default everywhere or exempting that pin. `backend/conf.json`
  is untracked, so no test may read it. (Trial 2026-11-22: 12 in `conf.default.json` alone
  turned that pin and the embedded-copy pin red.)
- **L2 - (only if a cap ever returns) The regen taper is relative to the cap.** `regenTaper`
  (`backend/pkg/aura/model/player/update.go:33`) reaches its floor (×0.4) at `maxLevel`:
  under a cap of 12, a level-12 player regenerates like a level-30 one did. Check with the
  guardrails; decide whether the taper should keep its 30-level span.
- **L3 - (only if a cap ever returns) Other `maxLevel` readers:** the XP table (`player.go:1564`, `:1601`),
  `Curve.TotalInflation` (`curve.go:40`, the sim harness's linked triple) and simharness
  `serve.go`/`main.go`/`content.go`. Grep every reader before VS1 lands.
- **L4 - A lowered cap destroys saved progress** (probed 2026-11-22 in a scratch copy, on
  the player model): a level-30 character with 295,221 XP loads at 30, drops to 12 on its
  next XP gain, and its next death (`LoseCurrentLevelExperience`) sets its XP to 9,645.
  Restoring the cap to 30 does not bring it back. Its spent skill points also exceed the
  new budget.
- **L5 - A content edit does not invalidate the Go test cache** (`-count=1`), and without
  `-content ../api` the embedded copy is read (rebuild after any `api/` edit).
- **L6 - Zone edits are half-live:** restart after a Tiled save; the passages layer has a
  second writer (the coworker who owns `plan-passages.md`).
- **L7 - Mob levels above 12** (⚑ above 16 since R20, and the Bluff is inside) stay in the sketch regions behind the borders; any that
  remain inside the slice (the Deep Woods spiders at 12–14, the City Guard at 30) must be
  re-levelled or deliberate.
- **L9 - Before `--content-only`, validate `api/` with a binary built at the LIVE hash.**
  On 2026-11-22 live `200a5046` would have refused HEAD's `heirHome` (reproduced: 7
  findings, the mobs do not load) and the deploy restarts into it. Live runs `e9c30279`
  since, so content only is open again until a content key needs newer code.
- **L8 - Unrun harnesses rot:** the quest harness venues are debug-world only
  (`project_quests`); slice checks need live-world venues.

## 9. Schema impact

- **DB:** none expected. A live data cleanup (Q2) is an ops step, not a migration.
- **Wire:** none expected; a fill chunk that adds a mob or entity type states its own.
- **Conf:** none for the ascension (R12). `killXP.base`
  per VS3 moves the Go default and its restatements together (same parity pin).
- **Content:** per fill chunk; VS3 re-prices quests and spawn levels; VS4 may re-gate
  catalog entries.
- **Zone format:** none (borders reuse the passages layer).
- **Lang:** border lines (VS2) and every fill's lines, English + German.

## 10. Cross-references

`plan-xp-progression.md` (bands, D2–D5), `content-zone-1-farmland.md` §2.7–§2.8,
`content-zone-2-woodland.md`, `content-zone-7-swamp.md` §0.4, `content-city-dionsburg.md`,
`plan-dionsburg-quests.md`, `plan-character-entries.md`, `plan-passages.md`,
`plan-audio.md`, `plan-ui-pass.md`, `archive/plan-ascension-ceremony.md`,
`archive/plan-ascension-sites.md`, `docs/feature-inventory.html`.

## 11. Chunk ledgers

### VS1 - the ascension at 12 ✅ DONE 2026-11-22 `babc3674`, DEPLOYED LIVE 2026-11-22 as `e9c30279`, PO look = VS-P

Pulled ahead of VS-P and VS0 on the PO's go (Q11): "Fix, commit, push, deploy", so that
the playthrough can end in a real ascension on live.

- **Content:** `api/mobs/ascension-stone.json`: the four `minLevel` gates 30 → 12
  [PLACEHOLDER]; the stale comment claiming a pin to `maxLevel` corrected.
- **Lang:** `you-are-max-level-so` now reads "You have come far enough, so you can spend
  this character here." / „Du bist weit genug gekommen, also kannst du diese Figur hier
  geben." (the key stays).
- **Harnesses:** `c2a-ascension-site` reads the price from content and tests both sides
  (11 refused, exactly 12 opens). `c1-front-stone` leg 2b reversed (the city stone is now
  the cheaper one), leg 4 deleted.
- **Effects:** a live character already at 12+ can ascend at once. Until Q13 is ruled the
  stone opens before the swamp.
- **Schema:** DB none · wire none · conf none · content 4 values · lang 1 line EN + DE.
- **Verified:** Go 0 FAIL (40 packages) · db-test ok · vitest 2013/0 · typecheck ·
  `-validate` 0 (both zone sets) · `c2a` 49/49 (one earlier run 48/49 on the headless WebGL
  context loss, backlog §29) · `c2b` 12/12 · `c3-memorial` 14/14 · `c1-front-stone` 13/15
  (2 expected). Harnesses ran on the debug venue against `aura_test`.

### PF1 - rules and bugs ✅ DONE 2026-11-22 `6ed28a92`, PO walk passed, DEPLOYED LIVE 2026-11-25 as `90fcab23`

- **Step 0:** `he-who-cried-wolf` is in `parkedQuests` (R27), `cleanup.md` #9.
- **F1, reproduced first:** the cause was as read. `isJoinInFlight()` was `playing !== null`,
  true for the whole session, so every close ran the refused-join retry. Two faces: a frozen
  world, or (server back at once) character select over a dead socket. An F5'd tab never had
  it (`reconnect()` does not set `playing`). It is now true only from a sent join to its
  Accept; `playing` stays for the retry. A logout in another tab now gets the banner too
  (by reading).
- **F40 / R23:** `selectDamageTargets` drops what the hit can never hurt in eligibility, so
  alone it is empty ground. `hurtableFirst` and `pickTargets` are gone. D2 holds.
  **`chargeTarget`** carries no tags, so it skips only what no ungated hit can hurt
  (`NeverHurtBy(["*"])`: the seven harvest species). This is the session's reading of R23,
  for the PO to confirm: Charge at a lone mushroom is now refused like empty ground.
- **F55:** 34 of the 48 layer-97 files → 96 (people, the dog, the four sheep). 14 keep 97:
  the two ascension stones, the memorial, the forest sign, the three roots, Grandfather
  Knot, the two remains, the sunk chest, the cave mouth, the two portals. No boss carried
  97, so "bosses keep it" needed no edit. `layers.mobs.npcs` moved above the characters
  (supersedes `plan-prop-draw-order.md` D9 for talkers; Sheep joined it); what blocks, and
  `NpcPlaceholder` (shared with hostile species), moved to a new `layers.mobs.fixtures`
  below. The content editor's new-NPC template is 96 too; on placeholder art it still
  draws under the player. Pins: `talker_collision_content_test.go`, `Mobs.layers.test.ts`,
  `TestNpcBody_PlayersPassThroughPeopleAndNotObjects`.
- **Schema:** DB none · wire none · conf none · content 34 collision layers (+ their
  comments) · zone none · lang none.

**Verified**
- Go build + full suite 0 FAIL (40 packages) · `store` + `accounts` on `aura_test`,
  uncached: ok · vitest 2017/0 · typecheck · `-validate` 0 in both zone sets.
- Server restart under a client: joined (SIGTERM, instant restart, SIGKILL), reloaded and
  respawned show the banner; a reload gets back in (checked on two of them). Dead: shown,
  but dimmed (below). At character select: invisible, the same at HEAD.
- `immune-feedback` rewritten, 4/4 (1 earlier run: 3 legs + the §29 context loss) ·
  `chunk3b-interact` 14/14 · `c3-charge` 6/6 (2 earlier runs inconclusive on the venue) ·
  `p1-prop-order` 10/10 · `herd-h1` 4/4 · `herd-h2` 3/4, six sheep penned. Both herd
  scripts were blind at HEAD (icon pack) and are repaired.
- Red at HEAD `39c3356e` too, run on an export: `herd-h2`'s Woolliam leg (its oracle),
  `r4-badge` 3/5, `passages` (venue drift before joining). The layer-name edits in the
  last two are therefore unexercised.
- **Not run:** `chunk2-accounts` (owns `AccountFlow`): its leg 8 writes the dev database
  `aura` by name (`psql -d aura`), whatever database the server uses. Not affected, not
  run: `c3-player-roster` (orders campfire and wildlife only), `bridge-underfoot` (prop
  containers untouched).
- **Not seen in game:** walking through a person (physics test only), a blue mushroom (the
  harness used a Bramble), herding on foot (the harness warps). All three were put in the walk (result below).

**Found, not built (each one proposed rule, for the PO)**
- The banner fades after 4.5 s: keep "Connection lost" up until the reload.
- It sits under "You Died" (whose Respawn is then dead), under the guest registration nag,
  and inside the hidden HUD at character select: draw it above all screens.
- `slow_aura`, stun, fear and the other non-damage effects still pick a mushroom (by
  reading): Slow pays there, and Hoarfrost, Suppression and Warbanner enter combat through
  their slow. Extend R23 to every enemy-targeted effect.
- A player's instant cooldown still pays on cast beside a mushroom, as into empty ground
  (D8): leave it.
- `chunk2-accounts` should take its database from the environment.

**In-game (PO)**
1. Join through Play, restart the server: "Connection lost"; reload gets you back in.
2. A lone blue mushroom with Damage on: no shot, no "Immune", no combat. With Harvest: it
   pops. Charge at it: "No valid target".
3. Walk through Reinhard: not blocked, he draws over you, E still offers. The city's
   ascension stone still blocks and draws under you (the forest sign is placed only in the
   debug world).
4. Herd one sheep into Hans's pen on foot.

**Walk result, 2026-11-22:** PO "all works" for steps 2-4. Step 1 was not walked and the
PO waived it: "I dont need to manually test the restart, rest is fine". F1 rests on the
restart probe (stop, instant restart and kill all show the banner).

### PF2 - quests, teachers, map batch ✅ DONE 2026-11-24 `4dc4de15`, PO walk passed, DEPLOYED LIVE 2026-11-25 as `90fcab23`

Built 2026-11-23, wrapped 2026-11-24 after the PO's walk.

- **F22 + F27 (R25):** the City Guard teaches nothing. His Taunt grant on the wolf turn-in
  and his Strong row are gone, and the journal's "Learned Taunt." with them. ⚑ Strong has no
  source now until it is re-homed; Taunt's other source is the Rally Drummer's drop.
- **F25:** the Shaman's wolf turn-in row and its text are gone. `wolves-on-the-road` turns in
  at the Guard alone; the crier's brief and the journal name only him. `told-shaman` stays
  for saved characters: a new `retiredStages` map in `quests/content_test.go` exempts it from
  "every stage reachable" and goes red if anything enters it again. The D9 content pin
  became `TestContent_TheWolfQuestTurnsInAtTheCityGuardOnly`; `TestLedger_BranchEdgesExclusive`
  still covers the branch mechanism on fixtures.
- **F26:** the Guard's bears offer is gone, the turn-in stays; `bears-at-the-walls` is in
  `parkedQuests`.
- **F23:** new species `YoungWolf` (id 139, the Wolf's stats, bite and Swift drop on the
  Wolf's entityType), plural in EN + DE. No quest counts it. Not placed: CW swaps the
  Farmlands and Brackenfold spawns.
- **F29 (R24):** new `MinerGuildAssociate` (id 140, the Miner's entityType, standing
  talkable shape, layer 96) at (-44.6, -23.4) outside the Anvilguard Forge, teaching
  Pickaxe only.
- **F42:** Long Range Strike costs 0.020 + 0.0032 per level [PLACEHOLDER].
- **F43:** all six `respawnTicks` 9000 → 3600 [PLACEHOLDER].
- **F10:** the memorial moved from (-211.62, 5.72) into the nave at (-24.6, 2.6), 3.4 units
  from the stone. The debug world's pair is unchanged, so `c3-memorial-catalog` (a DEBUG-venue
  harness) needed no edit.
- **F52:** `crabs-in-the-hammocks` at Captain Brack: kill 8 Lake Crabs, 710 XP (the L9
  half-level rule, crabs placed at L9-L10), two-row shape, the POs' draft text, German
  beside it. `LakeCrab`'s name became a plural.
- **Tiled palette** carries both new mobs.
- **Schema:** DB none · wire none (both new mobs reuse an entityType) · conf none ·
  content +2 mobs +1 quest, 4 conversants, 1 skill cost, 2 quest comments · zone memorial +
  associate placed, 6 respawn values · lang EN + DE.

**Verified**
- Go build + full suite 0 FAIL (40 packages), `-count=1`, `store` + `accounts` on
  `aura_test` · `-validate` 0 findings. vitest and typecheck not run: no frontend change.
- `pf2-slice-world` (new, LIVE world) 13/13: the memorial and the stone each answer for
  themselves, the associate teaches Pickaxe, the crab quest runs offer → 8 real kills →
  turn-in paying exactly 710 XP. Its run logged the headless WebGL context loss (backlog
  §29) and a follow-on `terrain` pageerror.
- `c2-kill-quests` 23/23 ×3 (debug) · `c3-memorial-catalog` 14/14 (debug). `chunkC4-quests`
  not run (27/39 at HEAD before PF2).

**Walk result, 2026-11-24:** PO "all works as expected": crier, Guard, memorial and stone,
the associate, the crab quest, Long Range Strike's cost, the 2-minute respawn.

### PF3 - HUD ✅ DONE 2026-11-25 `690591eb`, PO look passed, DEPLOYED LIVE 2026-11-25 as `90fcab23`

Built 2026-11-24, one PO feedback round, wrapped 2026-11-25 after the look. Desktop only;
the phone is pinned to a HEAD baseline.

- **F12:** map, spellbook, journal and appearance are a 2×2 tile grid under the minimap's
  outer ring, M B / J C (PO), each a PONETI icon with its hotkey chip on the corner; the
  name is the game tooltip (`HudTiles.ts`), the four native `title`s are gone (EN + DE
  notes updated). Icons after the PO's feedback round: map `winding-road` (Aura_FastTravel;
  the pack has no intact map: the torn one read as broken, the compass as a clock), spellbook
  `glowing-tome`, journal `rolled-scroll`, appearance `theatre-mask`; atlas repacked (174
  icons). The spellbook tile's badge is a number pill (`#skillPointsBadge`, now
  `.skillPointsPill`), its gold glow restated inside the tile rule. `#questTrackerJournal`
  left the tracker for the grid; the tracker starts under the grid and reaches down to the
  zoom row (303 px at 1280×800, scrolls with six quests; all six fit at 1920×1080). Every
  tile rule sits under `html:not(.mobile)`; the phone's map button keeps its label. A clone
  without the gitignored atlases draws the label's initial (Spellbook "S", Appearance "A").
- **F11 (R26):** `#zoomControl` is one row (?, magnifier, +, level, −) right-aligned above the
  Focus bar; `#combatIndicator` moved left of it (coupled by hand, 3.0 × @uiElementHeight);
  the ? has the game tooltip.
- **F4:** one `#spellbookStrip` between the tabs and the page: "Skill points: N" + Reset on
  the ability tabs, "Campfire points: N" + its Reset on the Campfire tab (both Resets keep
  their ids, one delegated game tooltip). The title holds only its text. The phone's book
  takes the strip too (PO). Feedback round: the active tab no longer turns bold, which had
  wrapped German "Abklingfähigkeiten" onto a second row only while selected; colour, tint
  and underline carry the state.
- **F9:** player names draw at 16 px with a 3 px stroke, the NPC plate's size.
- **F15:** `#alertBanner` has a scrim (black 45 %, padding, radius [PLACEHOLDER]) on the
  desktop; `HUD.mobile.less` resets it (PO: desktop only). Feedback round: the banner's
  first line stays big in the kind's colour, the lines after it (the unlock's source) are a
  smaller soft-white `.alertDetail` (0.6 em [PLACEHOLDER]), on the phone too;
  `AlertBanner.renderLines` keeps `textContent` exactly the message, which eight harnesses match.
- **Schema:** DB none · wire none · conf none · content none · lang +2 keys EN + DE
  (`spellbook.skill-points.text`, `spellbook.skill-points-pill`), 7 translator notes · icon
  manifest +4 entries.

**Verified**
- vitest 2020/0 (3 new `AlertBanner` tests; the manifest pin counts `HUD_TILES`) ·
  typecheck clean · Go full suite 0 FAIL (40 packages, `-count=1`, before the feedback
  round: no Go change since).
- `pf3-hud.mjs` (new): desktop 1280×800 and 1920×1080 all legs green, one size per run;
  `german` 3/3 (tab row 68 px on all four tabs, banner source line 0.6 × the headline and
  white); `phone` 0 differences outside the open book against the HEAD baseline (inside it,
  the ruled strip: 8); `PF3_NO_ATLAS=1` draws the four letters.
- On the first PF3 build, against HEAD counts taken the same day: `c3-spellbook` 24/0 + 2
  inconclusive (its badge check now expects the number) · `c4b-breadcrumb` 24/0 ·
  `r7-respec-cost` all · `c7-tracker` 9/10 and `mobile-layout`'s 3 journal legs, both the
  same at HEAD · `ct2-camp-tab` 17/18 (HEAD 13/19) · `c6-theme` green on a rerun · `i18n-de`
  died at the join (HEAD 5/7).
- ⚑ **Joins hang intermittently at world entry** (120 s on `#accountScreens.hidden`, any
  script, first join or later; a rerun passes); cause open. The start-screen world bake
  alone takes ~30 s on this box, HEAD measured the same on a second server.

**Look result, 2026-11-25:** PO "all others pass" after one round (icons, banner type,
the tab row); the map and journal icons picked from a numbered sheet.

### PF4 - Words ✅ DONE 2026-11-25 `b18a39cb`, PO look passed 2026-11-25

Built and looked at 2026-11-25 (PO: "works"), in English and German in one pass. Display
text only: every id and key that already existed stays, and the map was not touched (CW owns
`world.json`).

- **F2:** the name suggestions live in `frontend/src/client-data/character-names.json`
  (20 male + 20 female first names, 40 last names, generic fantasy [PLACEHOLDER] until the
  POs send a list; no Flintstones names, no placed NPC's name). Both first-name lists are
  drawn. `NameGenerator.test.ts` checks all 1,600 combinations against the server's name
  rule (at most 20 characters, ASCII subset of the charset), so the reroll no longer cuts.
- **F13:** the Town Crier's walk-by line is gone (content + its key EN + DE); his dialogue
  greeting stays. No conversant carries `ambient` lines now; the field and its presenter
  stay, covered by unit tests. `TestContent_AuthoredTrees` pins "no ambient anywhere"
  (red first), `chunk3b-ii-conversation` leg 8 now expects silence.
- **F14:** the look-unlock banner is one line; the key `unlock.appearance` stays as the
  marker that the unlock is a look (its English is only the server's fallback now).
- **F17:** Reinhard's wife: "He thinks I haven't noticed" while `the-millers-ring` is not
  completed, the POs' thank-you line (with "husband's") once it is.
- **F19:** the dog's root "Teach me something" row is gone; lost, herd and teachings still
  lead to Summon Companion.
- **F20:** journal, tracker and Reinhard's lines say Alpha Boar and lose the den ("their
  leader roams south of this farm"); the title "The Beast of the Farmlands" and its offer
  row stay.
- **F21:** "Rats in the Barn": title, 3 journal lines, 6 of Reinhard's lines (granary →
  barn; "grain sacks" stays). Pins: `quests/content_test.go`, `sys/quest_content_test.go`,
  `qi1-quest-icons`.
- **F23 (words):** the Crier's two lines and the journal: "Kill 8 wolves in the forest,
  along the road east"; the City Guard's turn-in row "The 8 wolves in the forest are dead"
  (`chunkC4-quests` follows). The title "Wolves on the Road" stays (R21).
- **F28:** the City Guard answers "Where can I make myself useful?" with the POs' line
  (a new key; "The front is in the south" retired).
- **F32:** Fritz's five offer rows moved into the "What happened here?" node; the five
  running rows stay on the root.
- **F33:** "Kobolds in the Forest"; the journal and Fritz's two lines say "the northwest of
  the forest".
- **F34, F38, F39, F41:** Lumberjack Guild Associate (26 characters, the nameplate limit;
  German *Holzfällergildner*, after *Bergmannsgildner*) and his welcome; Short Bow
  (*Kurzbogen*, the id `LongRangeStrike` stays); the Deckhand's "Ahoy matey" welcome;
  Kobold Archer (*Koboldbogenschütze*). The two welcomes are new keys; the old lines retired.
- **F56:** the three gate tooltips read "... only" ("Cuts down brambles only"); all 21 em
  dashes in `en/frontend.arb` rewritten and the German reworded to match (the HUD.html
  fallbacks follow). The hardcoded-text scan only catches assignments, so 18 literals passed
  into calls had slipped through: 13 now come from the catalog with German (seven refusal
  floating texts as `hud.refusal.*` keyed by the wire enum, five account-screen errors, the
  Log in button). Left: the five changelog headings (the changelog entries are English-only
  files) and the server's English for some login errors (server text, outside PF4).
- **Noticed, not changed:** the nameplate "Reinhards Wife" has no apostrophe (no note asks).
- **Schema:** DB none · wire none · conf none · content: 1 ambient line removed, Fritz's rows
  moved, 2 lines added, 2 lines replaced · lang EN + DE (content: 30 lines changed,
  5 new keys, 3 retired; UI: 21 rewritten, 9 new keys).

**Verified**
- vitest 2025/0 (new `NameGenerator.test.ts`; refusal keys pinned per enum member) ·
  typecheck clean · Go full suite 0 FAIL (`-count=1`; DB tests skipped, `AURA_TEST_DB_URL`
  unset, no DB change) · `-validate` 0 findings · `-lang-status` 0 missing, 0 outdated,
  0 too long · `extract-english --check` clean.
- `qi1-quest-icons` 13/13 (one earlier run 12/13, a flake) · `woods-w123` 15/15 · a scratch
  probe walked Fritz, the dog, Reinhard, the City Guard, the Deckhand and the Lumberjack in
  en-US and de-DE: every changed line as written, 0 page errors.
- `c3-flight-client` 1/7, the same 1/7 at HEAD `ea14da7d` (worktree on port 2100): the spawn
  fire is never discovered, before any PF4 surface; cause open. Not run: `chunk3b-ii-
  conversation` and `chunkC4-quests` (debug world, red at HEAD since 2026-11-17; their PF4
  text checks were updated), `content-editor-lang` (stale since 2026-10-20; updated).

**Look result, 2026-11-25:** PO "works" on the 20-item checklist, English and German.

### PF5 - Looks ✅ DONE 2026-11-26 `f181a85b`, PO look passed 2026-11-26

Built and looked at 2026-11-26 (PO: "works"). One pick sheet (four pages, A/B/C per subject,
the PO's letters in chat), one atlas repack: 207 icons in 5 atlases. Every new picture comes
from the PONETI pack; the sheets and atlases stay out of the repo.

- **F30, F8, F18:** the 16 NPCs that shared the farmer, hooded-woman and prophet busts each
  wear their own, through `GraphicsConfig.speciesPortraits` (client only, keyed by mob name,
  no wire change). Reinhard and the Hermit keep the class face. The PO's picks: A for all
  except Hans B (red scarf), the Lumberjack Guild Associate C (Viking), Henrik B (hooded
  archer), Fritz C (topknot), the Deckhand C (masked bald), the Wanderer B (homeless).
  Benjamin moved off Human_63 to Human_32 so the villager could have it.
- **F5:** the `villager` look is Human_63 (`portrait-curly-smile`).
- **F6, F31, F38:** the 16 skills without a `packIcon` have one (camp traits: cooking fire,
  hourglass, healing lamp, flaming sword, third eye, horseshoe; Hatchet double axe, Bulwark
  stone shield, Bursting Totem wind totem, Charge sprinter, Demoralize battle cry, Entangling
  Roots great roots, Nature's Swiftness tree face, Terrify fear, Thorns wooden spikes, Vanish
  invisible rogue; PO: A except Charge C and Entangling Roots C). Short Bow has `longbow-shot`
  instead of `spear-thrust`. Recall and Camp already had icons. The buff tray draws the rest
  buffs through the trait's skill id, so it follows.
- **F16:** `ringItemTint` in `Medallions.ts` gives each ring item its tint (leather 0xb07840,
  forest 0x5fae4a, heirloom 0x4a8fc0, claws 0xc04a38; the plain ring stays the normal tier
  grey; never the elite silver or boss gold). `lookArt` carries it, so both doors follow: the
  world token's `Medallion` and the DOM medallion (`MedallionElement`), where a layer masked
  to the ring image multiplies the colour over the greyscale art (replacing the old
  brightness filter). Corpses stay `GREY_RING`.
- **F7:** the campfire's bind circle is not drawn (the `DwellRing` path removed from
  `Mobs.ts`, `WireSetters.ts`, `EntityManager.ts`). The server's radius still drives
  discovery, E and flight; on the client `dwell_radius` only feeds the fire's light
  (`server.fbs`: comment only, no regen).
- **Noticed, not changed:** the placed sheep Baabara, Lambert and Woolliam share one sheep
  face (outside F30's 18; a question for the POs). The Kobold and the Kobold Chief share a
  face (combat mobs, outside F30).
- **Schema:** DB none · wire none · conf none · content 17 skill `packIcon`s · icons +34 −1
  (`pack-manifest.json`).

**Verified**
- vitest 2037/0 (`ringItemTint` red first; `PackIcons.test.ts` now walks every folder under
  `api/skills`, it missed `camp/`) · typecheck clean · Go full suite 0 FAIL · `-validate`
  0 findings · `-lang-status` 0 missing · packer `--self-test` 12/0 · `check-icon-leak --tree`
  clean (3010 files).
- New `pf5-looks.mjs` 5/5: 20 conversants seen across the 18 stops, 20 faces; the forest
  ring 0x5fae4a on the token and rgb(95, 174, 74) on 18 masked multiply layers in the
  appearance panel; shots of every NPC, the campfire and the Campfire tab. One of four runs
  logged a page error "reading 'terrain'": a WebGL context restored during boot ran
  `Game.paintTerrainSurfaces` before `setup()` built the layers. Fixed 2026-11-26 (a guard;
  a scratch probe firing the restore handler on registration was red before, green after).
  `ct2-camp-tab` 19/19 · `pack-icons` pass.

**Look result, 2026-11-26:** PO "works" after the pick sheet and a walk in game.

### PF6 - Sound and level-up ✅ DONE 2026-11-30 `23966c1a`, PO look passed 2026-11-30

Built and walked 2026-11-30 (PO: "works"). The PO's go was the execution prompt; three
rulings by choice prompt the same day. Not deployed (a full deploy, not `--content-only`).

- **F3, census first** (every place the walk touches, sampled on a 0.5 u grid against the
  client's last-region-wins rule): `"music": "forest"` on Fields, FieldsForestBlend and Swamp
  makes the Farmlands, Brackenfold and the Sorrowfen play the forest track, and brings two
  places along: the Sorrowfen beach (its Coast region lies inside the Swamp polygon) and the
  underworld (a Swamp sub-zone). ⚑ **The sub-zones borrow overworld profiles** (barn, wolf
  den, spider den = Derelict Fortress, shared with Grimwatch; kobold cave = City; tunnel =
  Mountains, shared with Greyspine), so a key on those profiles reaches places it should not.
  **PO ruling 2026-11-30: own profiles for the sub-zones.** Two copies that paint exactly
  like their source plus `music`: `Fortress Interior` (barn, wolf den, spider den) and
  `Cave Interior` (kobold cave); the four zone files' `regions` renamed, the Tiled palette
  regenerated. The barn's door sits in the Farmlands' Fields (Reinhard's farm), though the
  file groups it under fallow-reach. **Left on the title:** the tunnel (both its ends, the
  city and Grimwatch, play the title; decided in the session, open to a PO call), the
  Farmlands saltgrass beach (outside Fields; Coast is shared with the Bluff and
  Netmenders), Southgate and Northgate (Suburbs). City → kobold cave now crossfades to forest
  (the cave also opens into the Deep Woods).
  **Follow-up, PO 2026-11-30 (after the walk): the tunnel and the saltgrass beach play forest
  too.** Two more copies by the same rule: `Tunnel Interior` (Mountains, so Greyspine stays
  silent) for `tunnel.json`'s one region, and `Farmland Coast` (Coast) for the `saltgrass`
  region only; Wrecker's Bluff's strip, Netmenders' Coast and the Sorrowfen strip keep `Coast`
  (a vitest pins that three `Coast` regions remain). Southgate and Northgate stay on the title.
- **F54:** the rise comes from the per-snapshot `level` every character already carries
  (wire NONE). `levelRose(prev, next)` (`LevelUpBurstMath.ts`): the first wire value per
  game object only SEEDS, so a player walking into view or joining never bursts;
  `Character.setLevel` is the wire door and answers whether it rose (the constructor draws
  its placeholder through `drawLevel`, which seeds nothing). `Player.ts` takes that answer
  instead of its own compare. **PO ruling: the burst on everyone's token.**
  `LevelUpBurstFx` (flash, gold ring, ten motes outward, 0.9 s [PLACEHOLDER]) on the token's
  `aboveArt`, AscensionChannelFx's idiom, NOT the skill-FX layer: that one draws below the
  darkness and obeys the density slider and the budget, so a cave level-up could draw
  nothing. **The one-shot, PO ruling:** a `levelUp` row in the UiSounds table pointing at
  the existing `sfx_interface_spellbook_open.wav` (no new file; the composer's file
  replaces one line, audio R9), own player only and flat (R8). ⚑ `playUi` now asks the
  mixer for NOTHING while muted (it used to play into a muted mixer); the panel sounds ride
  the same gate. Others' positioned level-up sound stays audio C3's.
- **Dev console:** `music()` (resolved id + each track's mix volume) and `levelUps()`
  (bursts started, `levelUp` requests), so a harness reads what the client decided.
- **Schema:** DB none · wire none · conf none · client data: 3 `music` keys + 2 profiles ·
  content: 4 sub-zone files (regions renamed) · Tiled palette regenerated (3 files) · no new
  asset.

**Verified**
- vitest 2062/0 (the music pins, the sub-zone files and the copy-paints-like-source pin red
  first; `UiSounds.test.ts` red first; `LevelUpBurstMath.test.ts` was written with its
  module, never red) · typecheck clean · prod build · Go full suite 40 ok / 0 FAIL ·
  `-validate` 0 findings.
- Follow-up: vitest 2066/0 (four new pins red first) · typecheck clean · prod build ·
  `pf6-sound-levelup.mjs` 18/0/0 with three new venues: tunnel and saltgrass beach (forest),
  Netmenders' Coast (title, the control).
- New `pf6-sound-levelup.mjs` 15/0/0 (first run 9/2: the crossfade sampled mid-fade on the
  slow headless frame clock, the harness now polls): muted default; a muted level-up bursts
  and requests no sound, an unmuted one requests `levelUp`; two clients, B sees A at level 4
  with no burst, then A levels and B bursts +1 with 0 requests; the resolved track and its
  volume at Fields, Brackenfold, the Deep Woods, the city (title), the Swamp, the wolf den,
  barn, spider den and kobold cave. The 58e8133e smoke was never committed; this one replaces it.
- `woods-w123` 14/15 (the Wanderer, who moves; the recorded tally) on the second fresh-server
  run; the first run read 8/15 (doors and one talk) and cleared with no change. ·
  `c4-region-texture` 4 PASS + 3 INCONCLUSIVE, the same at HEAD (stash + rebuild), so not
  PF6's.

**Look result, 2026-11-30:** PO "works" after the walk Farmlands → City → Swamp unmuted and
one level-up.

### CW - levels, density, placement ✅ DONE 2026-12-05 `63ab1161`, the Bluff doubled 2026-12-06 (the CW wrap commit), PO-tested locally 2026-12-06

Taken over from the coworker on 2026-12-05 (R29); their pass `9249a8bf` closed F23, F24,
F35, F50, F51 and most of F48. Ours was one session plus a follow-up. The full build record
(numbers, duels, gauges) is §5.5 "CW result"; this banner is the chunk's summary.

- **F46 (R30):** the bandit files were retuned, not the placed levels, so every bandit in
  the world moves: Bandit HP 108 → 70, Blades 11.25 → 8.4 (+1.41/level), EliteBanditSlash
  17.5 → 11.7 (+1.67/level). At level the duel player beats a Bandit in 6.67 s against the
  wolf's 5.33 s.
- **F45 (R31) and its doubling (R42):** the Bluff went from 6 spawns to 61 in 20 camps of
  three on 2026-12-05. After testing it the PO asked for roughly double, in mixed clumps, so
  each camp grew to 6 on the same centres: 121 spawns (32 Bandit, 40 Ranged, 8 Elite,
  11 Pyromancer, 14 Healer, 15 Drummer, the bear). New members fill a template: 2 melee (an
  Elite counts as one), 2 Ranged, 2 supports, at most one Healer and one Drummer per camp.
  They take the camp's level, stand 1.5-3.5 from its centre, and keep CW's clearances:
  ≥ 12 from a fire, off roads by aggro + 1, out of blocking structures and paths
  (top-level and the area's) and props, ≥ 1.5 from any spawn. Levels 13 ×26, 14 ×46,
  15 ×36, 16 ×13. Empty 20×12 screens stay at 8 % (same camps), median fighters per
  screen 3 → 6.
- **R33:** three Dire Wolves (9, 10, 10) round the Deep Woods one, so
  `dire-wolves-in-the-forest`'s 4 stand together.
- **Dropped:** F48 in Brackenfold (R32 withdrawn: outside the slice, about 80 % lake,
  `feedback.md` 2026-12-05). F49 ruled done at its count (R34). F47 moves to VS3 (R35).
- ⚑ **Watch at VS3:** a camp of 6 pulls a healer or drummer plus two ranged at once, and
  denser bandits speed both leveling on the Bluff and `bandits-at-the-shrine`; VS3's replay
  counts them.
- **Finding:** blocking is per placement (`blocksMovement` on a structure or path), not per
  terrain profile, and top-level `structures`/`paths` count as well as the area's. The
  world file round-trips byte-identical through Python's json (indent 2, no ASCII escaping,
  integral floats written as integers), so spawns can be placed by script and copied to `backend/pkg/api/zones/`.
- **Schema:** DB none · wire none · conf none · content 1 mob + 2 skills · zone spawns
  (`world.json` + its generated copy).

**Verified** (the doubling, 2026-12-06): `-validate` 0 · Go 40 ok / 0 FAIL · vitest 2072/0 (AuraTiledConvert byte-stable after integral floats were written as integers) · `pf2-slice-world` 13/13 · boot 781 world spawns. The first vitest run was red 2/2072: three new spawns had integral coordinates, which Python writes as `-86.0` and the canonical serializer as `-86`. `pf2-slice-world`'s first run timed out at the join (it ran beside both suites); alone it passed. The 2026-12-05 build's tally is in §5.5.

### SH - skill homes and the city trainers ✅ DONE 2026-12-06 `fc4167b2`, PO-tested locally 2026-12-06

One session. Design §5.6, rulings R36-R41, R39 amended and R43-R46 added at the build.

- **Trainers (R36-R38, R43, R46):** the Emberkeeper stands in the mage tower and teaches
  Firebolt 8, Ignite 9, Fire Ward 11, Immolate 12, Fire Shield 13; Torch, Bind Elemental and
  the debug-world branches are gone and his text is rewritten. The new Druid of the Circle
  (id 141, Hermit art) stands by the Moon Pool beside the library: Lightning Strike 8,
  Thorns 10, Entangling Roots 11, Blight 12, Nature's Swiftness 13. Busts E1 (Human_65),
  D2 (Elf_06), S1 (Shaman_nb) for the Emberkeeper, the Druid and the Shaman.
- **Quests:** `bandits-at-the-shrine` is "Bandits on the Bluff", level 12 → 13, 1337 XP
  (half-level rule); `dire-wolves-at-the-camp` is "Two Dire Wolf Packs", still 6 kills.
- **Wolves and the Shaman (R40, R44):** 4 Dire Wolves (10/11) north of the main road, 15-18
  from any road, 8 in all; the Shaman at the end of the side road east of the first pack.
  +7 world spawns (781 → 788), not the 3 the table planned.
- **Skill homes (R39 amended):** Lionett Revive 6, Hermit Sanctuary 12, Henrik Vanish 8,
  crabs turn-in Onward, alpha-bear turn-in Strong, Bear drops Tough 20 %. Taunt stays a
  drummer drop. Nova Burst, Damage Burst and Fade already drop on the Bluff: not placed twice.
- **Unplaced skills 25 → 17** (`docs/content-skill-inventory.md`); Bind Elemental joins them.
- ⚑ **Combinations reachable: 3 of 11, not 4.** Barrier needs Hardy, whose only sources
  (Alpha Boar, Elite Wolf) are outside the slice. VS3's power check should count 3.
- ⚑ **Watch:** level 6-7 Wolves stand 6-9 from the Shaman, who teaches at 4-5.
- **Finding:** a follower grant in a quest turn-in bundle is never spoken, so it may not
  carry `stock` or `line`; the loader refuses it as an unknown field and the boot dies.
- **Schema:** DB none · wire none · conf none · content +1 mob, 9 mobs + 2 quests edited ·
  zone +7 spawns · lang en + de (German a draft).

**Verified:** `-validate` 0 (world and debug) · Go 40 ok / 0 FAIL · vitest 2072/0 ·
typecheck clean · TestLang ok · lang-status 0 missing · editor smoke 0 · boot 130 mobs,
788 world spawns · `c2-kill-quests` 23/23 · `chunk3b-ii-conversation` 30/34, rewritten for
the new teach list (the 4 reds are the Wanderer and TownCrier legs, unchanged by SH and
flaky before it). Not run: `tools/tiled/verify.sh` (no Tiled here).

### VS3 - tuning, scoped down by R47 ✅ DONE 2026-12-06 `09ac1d0d`, timed PO run owed (on live, after SH + VS3 deploy)

One session (layout, rulings R47-R50, execution). No XP lever moved (R47).

- **The stone (R20, R49):** the four `minLevel` gates in `ascension-stone.json` 12 → 16;
  level only. No player text names the number.
- **F37:** `dire-wolves-in-the-forest` 9 → 10 (its pack by the Shaman is placed 9-10, priced
  at the top like the camp quest), the Wanderer's turn-in 645 → 774 XP, the quest's stale
  `_comment` rewritten. `TestContent_QuestXPBudget` moved first (red), then the content.
- **The D2 tool (R50):** `node tools/progression/census.mjs [--conf <file>] [area-or-zone ...]`.
  Today: 30 quests offered in the slice pay 20,434 XP (level 15.7); with the kills they
  require, about 28,967 (level 17.5, an at-level estimate that reads high); the stone needs
  21,611. Fighting spawns: Farmlands 98 (1-5), Deep Woods 158 (6-11), kobold cave 36 (9-10),
  wolf den 4 (7-9), Sorrowfen 83 (11-15), Bluff 121 (13-16).
- ⚑ **Correction to SH's ledger: Hardy HAS slice sources, so 4 of 11 combinations are
  reachable, not 3.** The wolf den is entered from the Deep Woods (-167, 32), beside the
  Dire Wolf pack, and its Elite Wolf (L9) drops Hardy at 20 %; the Alpha Boar that
  `the-sounder-at-the-mill` sends players to (Brackenfold, -215, 34) drops it too. Barrier
  (Hardy 3 + Tough 3) is reachable. VS4 counts 4.
- ⚑ **For VS2:** the Alpha Boar stands in Brackenfold, ruled outside the playtest area
  (R32 withdrawn); the border must leave its spot reachable or the boar moves. The
  Farmlands' west exit (`under-west`) leads into the underworld (Dire Wolves 14), Q14's.
- **Schema:** DB none · wire none · conf none · content stone gates + 1 quest level + 1 XP
  grant · zone none · lang none.

**Verified:** `-validate` 0 (world and debug) · Go 40 ok / 0 FAIL (DB tests included) ·
`c2a-ascension-site` 48/49 on a second aurad (port 2100, debug zones; the PO's server
untouched): 15/16 refused, 16 opens; the red is a headless WebGL context-lost console error ·
`c1-front-stone` 13/15, 0 red: a level-25 character is refused by the front stone (25 +
the orc quest) and welcomed by the city stone (16); the 2 inconclusive are the expected
orc-kill legs. Left: the PO's timed fresh run to the stone (R47). Harness characters
(`hrnss_*`) are in the dev DB; clean up with `harnessdb -cleanup` once `aurad` is stopped.

### VS2 - the borders, simplified by R51 ✅ DONE 2026-12-06 `32704d6a`, PO-tested locally 2026-12-06 ("works")

One session (scoping, rulings R51-R53, execution, a PO walk that found a sixth crossing).

- **The sign:** `api/mobs/playtest-border.json` (`PlaytestBorder`, id 142), the ForestSign
  shape (townsfolk, speed 0, `collisionLayer` 97, `xpFactor` 0) on the Signpost art at
  `body.radius` 1.0; `interaction.range` 4.0 so the ambient line fires before the body
  meets you. Name "Playtest Border" / "Grenze des Testgebiets"; lines in EN + DE.
- **Six placements** (`world.json`, each about 2 u off the road so nothing is blocked):
  City → Northgate (-49.4, -38.5) · City → Southgate (-48.5, 38) · Sorrowfen → Southgate
  (-89.5, 92.9) · Sorrowfen → Fallow Reach, road (-136.8, 110.5) · Sorrowfen → Fallow Reach,
  a roadless gap in the treeline at x -104.5..-102 (-103.2, 110.5; found by the PO) ·
  Grimwatch, the underworld tunnel's arrival point (27.6, -16.9).
- ⚑ **A road scan misses crossings.** The first five came from road and tunnel crossings
  of the area polygons; the PO walked into the sixth, a gap in the blocking Forest
  structures with no road. A scan of blocking structures along Sorrowfen's south edge found
  exactly two openings (the road and the gap). The other borders (Farmlands, Deep Woods,
  Bluff, City) have NOT been scanned that way.
- ⚑ **Grimwatch:** at the arrival point the tunnel exit (1.8 u) is nearer than the sign
  (2.4 u), so E there opens the exit; the ambient line still fires on arrival.
- ⚑ **F13's pin moved:** `TestContent_AuthoredTrees` refused any ambient line (F13 removed
  the TownCrier's hail); it now requires the border's and refuses every other.
- **Schema:** DB none · wire none · conf none · content +1 mob (talker) · zone +6 spawns ·
  lang en + de (+3 keys) · Tiled palette regenerated.

**Verified:** `-validate` 0 · Go 40 ok / 0 FAIL (census pins: conversants +1, creatures
112 → 113, xpFactor-0 67 → 68) · vitest 2072/0 (`AuraTiledConvert` byte-stability caught a
`38.0`) · boot 131 mobs, world spawns 794 · new `vs2-playtest-border.mjs` (6 signs × ambient
+ E) on a second aurad (port 2100): 10/10 at five signs; 11/12 twice at six, one leg missed
each run and a different one (the new sign's bubble, then Sorrowfen → Southgate's E), each
green in the other run: harness timing · PO walk on the dev server: works.

### VS4 - the power check ✅ DONE 2026-12-06 `d48799bd` + `46c96318`

One session (layout, rulings R54-R61, the stone edit, the measurement). VS0's audit folded
in (R48). The PO's heir walk was replaced by a simulation plus a harness leg; feel is left
for the playtest.

- **Catalog (§5.7):** all nine city-stone rewards hold world parity (six are a world skill
  with one tag swapped). Rulings: Blight stays, gated (R54); **Lantern leaves the city
  stone** (R55, `api/ascension/lantern.json` stays, the boot now warns it is offered by no
  site); Frost Shield stays, visibly locked (R56).
- **Feature checklist (§5.1):** about 50 rows. Missing or thin: one boss, the active light,
  4 of 11 combinations; out: Warlord, Knot, tunnels, portals, bombs; not built: clues.
  One fill ruled (R57): a second boss, designed as VS-F1 (R58-R61, §5.8: the Orc Warlord
  and the front stone at the south gate, boss 17, price 16 + the Warlord killed).
- **The heir's start, measured:** the sim takes one authored cooldown (`CooldownSpec`,
  pressed when ready and a mob is in reach; `-player-cooldown Name[:level]`). No gift
  beats Damage + Spear Throw (Hendrik, level 1); Blight at level 1 is the weakest pick
  (loses to a level-3 Boar 200/200), so R54 stands on numbers.
- **The handover, harnessed:** `c2a-ascension-site` creates and joins the heir after the
  ceremony: level 1, the gift at 1/5, the fresh-character spawn (the city stone has no
  heirHome).
- ⚑ **R55 moved three content pins:** the empty-warnings pin now allows exactly Lantern;
  the first-life test is `...SixPickableAndTwoLocked`; the city stone lists 8.
- ⚑ **Harness gotcha:** after an ascension `window.game.character` still holds the
  ancestor until the heir's player arrives; wait for a different object, not "a character".
- **Schema:** DB none · wire none · conf none · content 1 reward list · tools: sim
  cooldown, simharness flag, c2a heir leg.

**Verified:** `-validate` 0 (world, debug) · Go 40 ok / 0 FAIL (DB tests included), vet
clean · `c2a-ascension-site` 48/49 after the edit and 51/52 with the heir leg, on a second
aurad (port 2100, debug zones); the red both times is the headless WebGL context-lost
console error.

### VS-F1 - the Orc Warlord at the south gate ✅ DONE 2026-12-06 `0ebda69b` + `3e4e04b5`, PO-tested locally (works functionally)

One session (§5.8, R58-R61), plus one PO nudge during the local test (the wave mouth 30 %
closer).

- **Arena** (`world.json`, the four anchors moved from Umberwood into Southgate, same
  shape): `warlord-home` (-41, 57), `warbanner-1` (-42, 55.3), `warbanner-2` (-43.2, 58.5),
  `wave-mouth` (-35.75, 57.7) [PLACEHOLDER]. About 22 u south of the gatehouse (34.6), east
  of the road, 9.5 u or more from the army camp's tents (they end at y 48.6), so the
  Warlord's 4.2 aggro does not reach them; the first draft (y 54) stood 4-6 u from them.
  PO: the mouth 30 % closer (7.6 → 5.3 u from home).
- **Levels (R58):** `curveLevel` OrcWarlord 23 → 17, WarbannerTotem and OrcGrunt 20 → 16;
  the grunts placed at the front keep their spawn levels. Their `_comment`s say so.
- **Gate sign (R59):** City → Southgate `PlaytestBorder` (-48.5, 38) → (-59.5, 64), on the
  road south of the arena.
- **Front stone (R60, R61):** Umberwood (-46.6, 132) → (-56, 44.5), west of the road just
  outside the gate, 3.2 u or more from every prop. Gates on `ready` and `catalog`: level
  16 + `kills_this_life` OrcWarlord 1 (was 25 + `thin-the-orc-line`); `heirHome`
  `spawnpoint-11` → `spawnpoint-9`; `_comment` rewritten as an authoring note.
- **Banner:** "The Orc Warlord has returned to the south gate!" / "Der Ork-Kriegsherr ist
  ans Südtor zurückgekehrt!" (Go constant + `frontend.arb` en/de).
- **Census (§5.8 step 6):** unchanged. The arena holds no zone spawns (the encounter spawns
  them), so adding Southgate would only count mobs beyond the sign.
- ⚑ **A heir home must exist in the debug world too:** `spawnpoint-9` was missing there,
  so `-validate -debug-zones` failed the zone load; the debug front-camp fire
  `spawnpoint-11` (62, 26) was renamed `spawnpoint-9`.
- ~~⚑ **Open for the PO:** `spawnpoint-9` (-31.6, 72.4) lies south of the moved gate sign, so
  heirs wake just past the slice's marker; the ready line "You held the line" was written
  for the orc quest and was kept.~~ Ruled 2026-12-06: R67 (heirs at `spawnpoint-3`) and R68
  (the line), see the follow-up below.
- **Harnesses:** `c1-front-stone` rewritten for the new price (level 16, a Warlord stand
  instead of the orc grind); `vs2-playtest-border`'s sign entry moved.
- **Schema:** DB none · wire none · conf none · content 3 `curveLevel` + the front stone's
  gates and heir home · zone 4 anchors, 1 stone, 1 sign moved; debug world 1 fire renamed ·
  lang 1 line (en + de).

**Verified:** `-validate` 0 (world, debug) · Go 40 ok / 0 FAIL (DB tests included) ·
vitest 2072/0 · `c1-front-stone` 12/15 (debug world): every price leg green ("level 16
(1/16) and slay 1 × Orc Warlord this life (0/1)", level 16 alone refused, the city stone
opens), 2 expected inconclusive (no cheat kills a mob), 1 red = headless WebGL context lost
· `vs2-playtest-border` 10/12 then 12/12 (run 1's reds on signs this chunk did not touch,
the VS2 timing miss) · boot registers the encounter on `world` · PO fight with two players moved to the playtest (R62).

**Follow-up `3e4e04b5`:** the Warlord got stuck on its own warbanner totems; the totem's
collision layer 99 → 34 (Action + Viewport), so auras still hit them and nothing collides
with them. Schema: content 1 mob body.

**Follow-up R67 + R68 (2026-12-06, uncommitted):** the front stone's `heirHome`
`spawnpoint-9` → `spawnpoint-3` (Reinhard's farmstead fire, 2.6 u from Reinhard; the id
also exists in the debug world); its ready line renamed `you-took-down-the-orc-warlord`,
"You took down the Orc Warlord. You're strong enough to ascend here." / "Du hast den
Ork-Kriegsherrn zu Fall gebracht. Du bist stark genug, um hier aufzusteigen." Schema: DB
none · wire none · conf none · content 1 heir home + 1 line id · lang 1 line (en + de).
Verified: `-validate` 0 (world, debug) · Go 40 ok / 0 FAIL (DB tests skipped, no
`AURA_TEST_DB_URL` in the shell) · `TestLang` records refreshed.

### VS5 - release 🟡 DEPLOYED LIVE 2026-12-06 as `ee6ec611` (version A), PO smoke owed

One session: the open calls ruled first (R62-R74), then the runbook (`plan-playtest-deploy.md`
"Vertical slice release (VS5)"), with the tester handout inside it (R74).

- **Rulings before release:** R62-R70 (`d8019e98`, with R67's heir home and R68's line);
  R71-R74 (`ee6ec611`).
- **Version A:** B's block removed from `devops/conf.json` alone (`23dfc18b`).
- **Deploy:** full, baseline `a62e1438`; carried VS2, VS3, SH, VS4, VS-F1 and the totem fix,
  R67/R68, and the conversation paragraphs (`88f1c2f8`). No wire change, no migration, no
  dump; no announce (the shutdown flushed 0 live characters). Boot 18:52 UTC: TLS, content
  `./api`, token count 1, tuning knobs `1 1 0 0` (A), the Warlord encounter registered on
  `world`, 48 campfires, 0 ERROR; WARNs: the same 4 unreachable quests plus "Lantern is
  offered by no site" (expected since R55); one `Overload! 103%` line at boot; `/` and
  `/skills` 200, served bundle `main.ad703074…js` = the deploy build.
- **Harness characters (R70):** none on live (`hrnss_%` 0). ⚑ 140 `loadbot_` characters of
  775 remain from past load tests: outside R70, the PO's call.
- **Schema:** DB none · wire none · conf -1 block (devops) · content as the chunks it carried.

**Verified before deploy:** Go 40 ok / 0 FAIL (DB tests skipped, no `AURA_TEST_DB_URL` in
the shell) · `-validate` 0 (world, debug) · vitest 2073/0 · typecheck clean ·
`TestTrackedConfs` ok after the conf edit. **Owed:** the PO's smoke on live (runbook step 6),
then the playtest itself (A, swap to B halfway).
