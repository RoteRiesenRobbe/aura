# Skill inventory

Every skill the game loads, one row each: the fields it authors and how a
player gets hold of it. The rows cover both content folders, `api/skills/`
(the player spellbook) and `api/skills/mobs/` (the abilities mobs carry), and
everything on this page is derived from the content tree, never typed by hand.

**Regenerate it with `npm run inventory` in `tools/content-editor/`.** It
rewrites this whole file from `api/` in a second or so.

**It is fine for this file to lag behind `api/`.** It is a snapshot for
reading, not a pin: nothing breaks when a skill changes and the doc does not,
and nobody owes a regeneration as part of a content edit. Run the command
whenever you want a current picture. The content tree, the loader and its tests
are the truth about what the game does; this page never is.

Generated 2026-12-06 from api/ at d1c6861b.

Every number here is **[PLACEHOLDER]** by project rule. Per-ability design
intent lives in `content-auras.md` / `content-passives.md` /
`content-cooldowns.md`; this page owns the values and the sources.

**Notation.** `14 +0.2222/L` = base 14, plus 0.2222 per skill level (a slope of
0 is not shown). Ticks carry their seconds at 30 ticks/s.
Fractions of a pool read as percentages. Flags are named when set
(`enemies`, `allies`, `follows`). Effect keys appear in the order the
authoring vocabulary defines them, so re-saving a skill never reshuffles a row.

**Source kinds.** `MS L<n>` = milestone unlock · `Drop` = kill unlock with
its chance · `NPC` = taught on approach (`@L<n>` = the character level it
gates on) · `Quest` = a guaranteed reward on a quest turn-in row · `Recipe` =
combination result · `Ascension` = the bloodline catalog (`api/ascension/`),
with its gate conditions where it has any. **Cheat only** = no source in the
world; the `SKILL` cheat is the only way to hold it. Two cheat-only kinds are
marked because the code already knows them: **test rig** (`TEST_RIG_SKILLS`,
kitchen-sink rigs that must never gain a source) and **prototype** (a skill
using an effect type in `HIDDEN_EFFECT_TYPES`, parked pending a verdict).

**150 skills = 100 player (34 auras, 13 passives, 46 cooldowns, 6 campfire traits, 1 character entries) + 50 mob-only.**

## Auras (34)

| ID | Name | MaxLv | Icon | Cost | Timing | Effects | Faction scope | Sources | Description |
|---|---|---|---|---|---|---|---|---|---|
| 1 | Damage | 10 | lorc/broadsword · pack: sword-grip |  |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 14 +0.2222/L, damage tags physical, variance 15% |  | MS L1 |  |
| 2 | Heal | 10 | delapouite/healing · pack: heal-crosses | 10% -0.8889%/L of max |  | heal_aura: radius 1.5 u +0.0444/L, tick interval 80t (2.67 s), selector lowest_health, max targets 1, heal HP 12 +2.6667/L |  | NPC: Hermit @L3 |  |
| 3 | Wild | 5 | lorc/broadsword · pack: claws | 0.82% +0.195%/L of max |  | damage_aura: radius 1.4 u +0.05/L, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 10 +2.4/L, damage tags physical |  | **Cheat only** (`SKILL Wild`) |  |
| 4 | Slow | 5 | lorc/snail · pack: bound-feet | 1.8% +0.225%/L of max |  | slow_aura: radius 1.5 u, tick interval 30t (1 s), enemies, slow fraction 10% +10%/L |  | Drop: BanditRanged 0.2 |  |
| 5 | Immolate | 10 | carl-olsen/flame · pack: fire-ring | 0.78% +0.195%/L of max |  | dot_aura: radius 2 u, tick interval 20t (0.67 s), selector nearest, max targets 2, enemies, damage HP 10.5 +2.6111/L, damage tags fire, dot ticks 3, dot tick interval 60t (2 s) |  | NPC: Emberkeeper @L12 |  |
| 6 | Lantern | 5 | lorc/lantern-flame · pack: torch |  |  | light_aura: radius 4 u +0.5/L, light colour #ffe6c2 |  | Ascension via AscensionStone (quest_at_stage the-lost-lamp completed) |  |
| 7 | Reaper | 10 | lorc/bleeding-wound · pack: scythe | 1.26% +0.1633%/L of max |  | damage_aura: radius 1.5 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 12 +1.5556/L, damage tags bleed, execute below fraction 35%, execute bonus factor ×2, berserker max bonus factor ×1 |  | Drop: AlphaWolf 0.35 |  |
| 29 | Rejuvenation | 5 | delapouite/healing · pack: glowing-leaf | 3.06% +0.765%/L of max |  | hot_aura: radius 2.5 u +0.1/L, tick interval 60t (2 s), heal HP 4 +1/L, hot ticks 6, hot tick interval 60t (2 s) |  | Drop: OrcWarlord 0.25 |  |
| 30 | Paladin | 5 | delapouite/knight-banner · pack: paladin-helm | 0.75% +0.1625%/L of max · 0.2% +0.0992%/L of max |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 10 +2.5/L, damage tags physical · heal_aura: radius 1 u, tick interval 40t (1.33 s), selector lowest_health, max targets 1, heal HP 2.6667 +1.3333/L |  | Recipe: Damage 5 + Heal 5 |  |
| 40 | FireWard | 5 | lorc/bordered-shield · pack: hooded-fire | 1.8% +0.225%/L of max |  | resist_aura: radius 1.5 u, tick interval 30t (1 s), allies, resist tags fire, resist factor ×0.6 -0.05/L, self |  | Drop: FireElemental 0.35 · NPC: Emberkeeper @L11 |  |
| 41 | Harvest | 5 | lorc/scythe · pack: sickle-wheat |  |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 14 +3.2/L, gate key harvest, variance 15% |  | NPC: Benjamin @L1 · NPC: Benjamin @L1 · NPC: Reinhard @L1 |  |
| 44 | Berserker | 5 | lorc/broadsword · pack: frenzy-swirl | 0.82% +0.195%/L of max |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 11 +2.6/L, damage tags physical, variance 15%, berserker max bonus factor ×1 |  | Drop: AlphaBear 0.15 · Drop: DireBear 0.15 |  |
| 45 | LongRangeStrike | 10 | lorc/broadsword · pack: longbow-shot | 2% +0.32%/L of max |  | damage_aura: radius 2.6 u +0.0444/L, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 9 +1.4444/L, damage tags physical, variance 15% |  | Drop: DireWolf 0.2 |  |
| 48 | Pickaxe | 5 | lorc/mining · pack: pickaxe-dig |  |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 14 +3.2/L, gate key smash, variance 15% |  | NPC: Miner @L4 · NPC: MinerGuildAssociate |  |
| 50 | Vanguard | 10 | delapouite/knight-banner · pack: lion-shield | 1.72% +0.1744%/L of max · 0.3267% +0.0726%/L of max · 0.1467% +0.0158%/L of max |  | damage_aura: radius 1.2 u, tick interval 40t (1.33 s), selector nearest, max targets 2, enemies, damage HP 14 +1.4222/L, damage tags physical, variance 15% · heal_aura: radius 1.2 u, tick interval 40t (1.33 s), selector lowest_health, max targets 1, heal HP 4 +0.8889/L · shield_aura: radius 1.2 u, tick interval 40t (1.33 s), allies, shield HP 1.7778 +0.1975/L, self |  | NPC: FrontCaptain @L15 |  |
| 52 | Spearhead | 10 | lorc/broadsword · pack: raised-sword | 2.72% +0.2722%/L of max |  | damage_aura: radius 1.3 u, tick interval 40t (1.33 s), selector nearest, max targets 3, enemies, damage HP 16 +1.6/L, damage tags physical, variance 15% |  | Recipe: Vanguard 5 + Damage 5 |  |
| 53 | Lifewarden | 10 | delapouite/healing · pack: healing-staff | 1.85% +0.4122%/L of max |  | heal_aura: radius 1.4 u, tick interval 120t (4 s), selector lowest_health, max targets 2, heal HP 14 +3.1111/L |  | Recipe: Vanguard 5 + Heal 5 |  |
| 55 | Warbanner | 10 | delapouite/knight-banner · pack: war-banner | 1.84% +0.1856%/L of max · 0.3533% +0.0789%/L of max · 0.6533% +0.1215%/L of max |  | damage_aura: radius 1.2 u, tick interval 40t (1.33 s), selector nearest, max targets 2, enemies, damage HP 15 +1.5111/L, damage tags physical, variance 15% · heal_aura: radius 1.2 u, tick interval 40t (1.33 s), selector lowest_health, max targets 1, heal HP 4.3333 +0.963/L · shield_aura: radius 1.2 u, tick interval 40t (1.33 s), allies, shield HP 8 +1.4815/L, self · slow_aura: radius 1.2 u, tick interval 40t (1.33 s), enemies, slow fraction 10% +1.33%/L |  | Recipe: Vanguard 5 + Spearhead 5 + CallForAid 3 |  |
| 58 | Wildfire | 5 | carl-olsen/flame · pack: fire-wall | 1.38% +0.645%/L of max |  | dot_aura: radius 1.4 u, tick interval 20t (0.67 s), selector nearest, max targets 2, enemies, damage HP 10.5 +6.875/L, damage tags fire, dot ticks 4, dot tick interval 60t (2 s) · resist_aura: radius 1.4 u, tick interval 20t (0.67 s), resist tags fire, resist factor ×0.6 -0.05/L, self · light_aura: radius 4 u +1/L, light colour #ff7a30, flicker |  | Recipe: Ignite 3 + Immolate 5 |  |
| 59 | Suppression | 5 | lorc/snowflake-1 · pack: frost-chain | 0.84% +0.18%/L of max |  | damage_aura: radius 2.6 u +0.1/L, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 6.5 +3.375/L, damage tags frost, variance 15% · slow_aura: radius 2.6 u +0.1/L, tick interval 40t (1.33 s), enemies, slow fraction 7% +7%/L |  | Recipe: Slow 5 + LongRangeStrike 5 |  |
| 66 | FireVulnerability | 5 | carl-olsen/flame · pack: fire-skull | 1.8% +0.225%/L of max |  | resist_aura: radius 1.5 u, tick interval 30t (1 s), enemies, resist tags fire, resist factor ×1.2 +0.05/L |  | **Cheat only** (`SKILL FireVulnerability`) |  |
| 70 | Aegis | 3 | lorc/bordered-shield · pack: magic-shield | 8% +1%/L of max |  | resist_aura: radius 1.5 u, tick interval 90t (3 s), selector nearest, max targets 1 +1/L, allies, resist tags *, resist factor ×0, buffLifetimeMatchesInterval |  | **Cheat only** (`SKILL Aegis`) |  |
| 71 | FlyYouFools | 5 | lorc/wingfoot · pack: fleeing | 3% +0.4%/L of max |  | speed_aura: radius 2.5 u, tick interval 30t (1 s), allies, speed factor ×1.3 +0.05/L |  | **Cheat only** (`SKILL FlyYouFools`) |  |
| 73 | OmniAura | 5 | lorc/star-swirl · pack: magic-burst | 0.2% +0.05%/L of max · 0.2% of max |  | damage_aura: radius 2.5 u, tick interval 40t (1.33 s), selector nearest, max targets 3 +1/L, enemies, damage HP 3 +0.25/L, damage tags fire, variance 15%, structures, structure damage fraction 50%, execute below fraction 20%, execute bonus factor ×1.5, berserker max bonus factor ×0.5, crit chance 10% +2%/L, crit factor ×2, lifesteal fraction 10% · dot_aura: radius 2.5 u, tick interval 40t (1.33 s), selector nearest, max targets 2, enemies, damage HP 1 +0.25/L, damage tags poison, variance 10%, dot ticks 3, dot tick interval 30t (1 s) · slow_aura: radius 2.5 u, tick interval 40t (1.33 s), enemies, slow fraction 30% +2%/L · heal_aura: radius 2.5 u, tick interval 40t (1.33 s), selector lowest_health, max targets 1, heal HP 5 +0.5/L, variance 10% · hot_aura: radius 2.5 u, tick interval 40t (1.33 s), selector nearest, max targets 2, heal HP 3 +0.3/L, hot ticks 3, hot tick interval 30t (1 s) · shield_aura: radius 2.5 u, tick interval 40t (1.33 s), allies, shield HP 10 +1/L, self · resist_aura: radius 2.5 u, tick interval 40t (1.33 s), allies, resist tags *, resist factor ×0.5, self · speed_aura: radius 2.5 u, tick interval 40t (1.33 s), allies, speed factor ×1.3 +0.05/L · light_aura: radius 3 u +0.25/L |  | **Cheat only** (`SKILL OmniAura`) · **test rig** |  |
| 76 | LightningStrike | 10 | lorc/star-swirl · pack: lightning-skull | 1.16% +0.1867%/L of max |  | damage_aura: radius 2.6 u +0.0444/L, tick interval 40t (1.33 s), selector nearest, max targets 3, enemies, damage HP 4 +0.65/L, damage tags nature, variance 15% |  | NPC: CircleDruid @L8 |  |
| 78 | Firebolt | 10 | carl-olsen/flame · pack: fireball | 1.16% +0.1867%/L of max |  | damage_aura: radius 2.6 u +0.0444/L, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 9 +1.4444/L, damage tags fire, variance 15% |  | NPC: Emberkeeper @L8 |  |
| 79 | OverchargeAura | 5 | lorc/life-tap · pack: lightning-skull | 1% +0.1%/L of max |  | damage_aura: radius 2.5 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 8 +1/L, damage tags physical, variance 15% · stat_multiplier: stat movementSpeed, stat bonus -30% · stat_multiplier: stat maxHealth, stat bonus -20% · stat_multiplier: stat damageReduction, stat bonus -25% · stat_multiplier: stat costReduction, stat bonus -50% |  | **Cheat only** (`SKILL OverchargeAura`) · **test rig** |  |
| 141 | Frostbite | 10 | lorc/snowflake-1 · pack: frozen-hand |  |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 14 +0.2222/L, damage tags frost, variance 15% |  | Ascension via AscensionStone |  |
| 142 | Blight | 10 | lorc/vine-leaf · pack: poison-cloud | 0.78% +0.195%/L of max |  | dot_aura: radius 1 u, tick interval 20t (0.67 s), selector nearest, max targets 1, enemies, damage HP 10.5 +2.6111/L, damage tags nature, dot ticks 3, dot tick interval 60t (2 s) |  | NPC: CircleDruid @L12 · Ascension via AscensionStone (kills_this_life DireWolf 20) |  |
| 145 | Venomward | 5 | lorc/bordered-shield · pack: hooded-nature | 1.8% +0.225%/L of max |  | resist_aura: radius 1.5 u, tick interval 30t (1 s), allies, resist tags poison, resist factor ×0.6 -0.05/L, self |  | Ascension via AscensionStone |  |
| 146 | Hoarfrost | 5 | lorc/snowflake-1 · pack: ice-aura | 0.84% +0.18%/L of max |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 6.5 +3.375/L, damage tags frost, variance 15% · slow_aura: radius 1 u, tick interval 40t (1.33 s), enemies, slow fraction 10% +10%/L |  | Recipe: Frostbite 5 + FrostShield 5 |  |
| 158 | Bulwark | 10 | lorc/bordered-shield · pack: stone-shield | 1.2% +0.12%/L of max · 1% +0.1%/L of max |  | damage_aura: radius 1.5 u, tick interval 40t (1.33 s), selector nearest, max targets 2, enemies, damage HP 8 +0.8/L, damage tags physical, variance 15% · stat_aura: radius 1.5 u, tick interval 40t (1.33 s), selector nearest, max targets 4, allies, stat damageReduction, stat bonus 10% +1%/L, self · stat_multiplier: stat threat, stat bonus 50% +5%/L |  | **Cheat only** (`SKILL Bulwark`) |  |
| 172 | ShortSpear | 5 | lorc/broadsword · pack: spear-thrust | 0.82% +0.195%/L of max |  | damage_aura: radius 1.4 u +0.05/L, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 10 +2.4/L, damage tags physical |  | NPC: Henrik @L1 |  |
| 174 | Hatchet | 5 | lorc/scythe · pack: double-axe |  |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 14 +3.2/L, gate key chop, variance 15% |  | NPC: Woodcutter2 · NPC: Woodcutter3 |  |

## Passives (13)

| ID | Name | MaxLv | Icon | Cost | Timing | Effects | Faction scope | Sources | Description |
|---|---|---|---|---|---|---|---|---|---|
| 11 | Tough | 5 | lorc/bordered-shield · pack: plate-armor |  |  | stat_multiplier: stat damageReduction, stat bonus 10% +5%/L |  | Drop: Bear 0.2 · Drop: Orc 0.2 · Drop: Troll 0.4 |  |
| 42 | Hardy | 5 | sbed/health-increase · pack: torso |  |  | stat_multiplier: stat maxHealth, stat bonus 8% +4%/L |  | Drop: AlphaBoar 0.15 · Drop: EliteWolf 0.2 |  |
| 43 | ThickHide | 5 | lorc/bordered-shield · pack: thick-skin |  |  | resist_passive: resist tags physical, resist factor ×0.85 -0.025/L |  | Drop: AlphaBear 0.25 · Drop: AlphaBoar 0.25 · Drop: DireBear 0.2 |  |
| 46 | Torch | 5 | lorc/lantern-flame · pack: lantern |  |  | light_aura: radius 2.5 u +0.25/L, light colour #ffc98a, flicker · stat_multiplier: stat movementSpeed, stat bonus -20% |  | Quest: oil-for-the-lamps via Lamplighter |  |
| 47 | Antivenom | 5 | lorc/bordered-shield · pack: antidote-vial |  |  | resist_passive: resist tags poison, resist factor ×0.7 -0.05/L |  | Drop: VenomSpider 0.25 |  |
| 60 | KeenEye | 5 | lorc/muscle-up · pack: crosshair |  |  | stat_multiplier: stat critChance, stat bonus 2% +2%/L |  | Drop: AlphaWolf 0.12 · Drop: DireWolf 0.1 · Drop: EliteWolf 0.2 · Ascension via AscensionStone · Ascension via FrontAscensionStone |  |
| 65 | Discipline | 5 | lorc/meditation · pack: meditation |  |  | stat_multiplier: stat costReduction, stat bonus 6% +3%/L |  | MS L5 |  |
| 67 | FireShield | 5 | lorc/shield-reflect · pack: hooded-flame |  |  | retaliate_damage: damage HP 3 +1/L, damage tags fire |  | NPC: Emberkeeper @L13 |  |
| 74 | OmniPassive | 5 | lorc/star-swirl · pack: arcane-scroll |  |  | stat_multiplier: stat movementSpeed, stat bonus 15% +2%/L · stat_multiplier: stat maxHealth, stat bonus 20% +2%/L · stat_multiplier: stat damageReduction, stat bonus 15% +2%/L · stat_multiplier: stat critChance, stat bonus 10% +2%/L · stat_multiplier: stat damageDealt, stat bonus 25% +2%/L · stat_multiplier: stat costReduction, stat bonus 25% +2%/L · resist_passive: resist tags fire/poison, resist factor ×0.7 -0.05/L · retaliate_slow: slow fraction 30% +5%/L, slow duration ticks 150t (5 s) · retaliate_damage: damage HP 5 +1/L, damage tags frost · light_aura: radius 2 u +0.25/L |  | **Cheat only** (`SKILL OmniPassive`) · **test rig** |  |
| 136 | Strong | 5 | lorc/muscle-up · pack: flex |  |  | stat_multiplier: stat damageDealt, stat bonus 4% +2%/L |  | Quest: the-alpha-bear via Fritz |  |
| 139 | FrostShield | 5 | lorc/shield-reflect · pack: ice-rune-shield |  |  | retaliate_slow: slow fraction 10% +5%/L, slow duration ticks 150t (5 s) |  | Drop: Troll 0.2 · Ascension via AscensionStone (bloodline_ascensions 3) · Ascension via FrontAscensionStone (bloodline_ascensions 3) |  |
| 176 | FenTonic | 5 | lorc/poison-bottle · pack: antidote-vial |  |  | resist_passive: resist tags miasma, resist factor ×0.6 -0.1/L |  | Quest: the-spider-queen via Fennick |  |
| 178 | BeltLantern | 5 | lorc/lantern-flame · pack: lantern |  |  | light_aura: radius 2.5 u +0.25/L, light colour #ffc98a, flicker |  | NPC: Fennick @L7 |  |

## Cooldowns (46)

| ID | Name | MaxLv | Icon | Cost | Timing | Effects | Faction scope | Sources | Description |
|---|---|---|---|---|---|---|---|---|---|
| 8 | Bloodthirst | 5 | lorc/life-tap · pack: fangs | 2% +0.25%/L of max | CD 900t (30 s) -60/L | lifesteal_burst: lifesteal fraction 30% +5%/L, lifesteal duration ticks 180t (6 s) |  | **Cheat only** (`SKILL Bloodthirst`) |  |
| 10 | Swift | 5 | lorc/wingfoot · pack: running-man | 1.5% +0.375%/L of max | CD 600t (20 s) -30/L | speed_burst: speed factor ×1.5 +0.05/L, speed duration ticks 150t (5 s) +15/L, self |  | Drop: AlphaWolf 0.15 · Drop: DireWolf 0.12 · Drop: EliteWolf 0.25 · Drop: Wolf 0.04 · Drop: YoungWolf 0.04 |  |
| 20 | NovaBurst | 5 | carl-olsen/flame · pack: blast-rings | 1.99% +0.2225%/L of max · 1.66% +0.2%/L of max | CD 300t (10 s) -10/L | instant_damage: radius 2 u +0.05/L, enemies, damage HP 18 +2/L, damage tags fire · instant_dot: radius 2 u +0.05/L, enemies, damage HP 5 +0.6/L, damage tags fire, dot ticks 3, dot tick interval 30t (1 s) |  | Drop: BanditPyromancer 0.3 |  |
| 21 | FirstAid | 5 | delapouite/healing · pack: bandages | 0% of max | CD 900t (30 s) | self_heal: heal fraction of max 20% +2.5%/L |  | NPC: VillageHealer @L2 · Quest: a-healthy-brew via Lionett |  |
| 22 | Ignite | 5 | carl-olsen/flame · pack: burning-knight | 1.84% +0.2325%/L of max | CD 300t (10 s) -10/L | instant_dot: radius 1.5 u +0.05/L, enemies, damage HP 6.3 +0.8/L, damage tags fire, dot ticks 3, dot tick interval 30t (1 s) |  | NPC: Emberkeeper @L9 |  |
| 23 | SummonTotem | 5 | lorc/totem-head · pack: totem-blue | 2% +0.375%/L of max | CD 450t (15 s) | spawn: spawn mob Totem, TTL ticks 300t (10 s) +30/L, power per owner level 5% |  | NPC: Shaman @L5 |  |
| 24 | SummonCompanion | 5 | lorc/totem-head · pack: hound-pair | 5% +0.75%/L of max | CD 2400t (80 s) | spawn: spawn mob Companion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows |  | NPC: Dog |  |
| 25 | Taunt | 5 | lorc/shouting · pack: angry-face | 1% +0.25%/L of max | CD 300t (10 s) -10/L | taunt: radius 2 u, enemies, threat margin 50 |  | Drop: RallyDrummer 1 |  |
| 26 | Fade | 5 | delapouite/invisible · pack: hooded-shadow | 1% +0.25%/L of max | CD 300t (10 s) -10/L | detaunt: radius 2 u, enemies |  | Drop: EliteBandit 0.35 |  |
| 27 | Barrier | 5 | lorc/energy-shield · pack: red-bubble | 1.95% +0.2425%/L of max | CD 300t (10 s) -10/L | instant_shield: radius 1.5 u +0.05/L, allies, shield HP 20 +2.5/L, shield duration ticks 300t (10 s), self |  | Recipe: Hardy 3 + Tough 3 |  |
| 28 | Recall | 1 | lorc/return-arrow · pack: rune-ring | 5% of max | CD 9000t (300 s) · cast 300t (10 s) · interruptible | recall |  | **Cheat only** (`SKILL Recall`) |  |
| 31 | Recover | 5 | delapouite/healing · pack: heartbeat | 2% +0.25%/L of max | CD 1200t (40 s) -50/L | instant_hot: radius 2 u, heal fraction of max 3% +0.5%/L, hot ticks 9, hot tick interval 60t (2 s), self |  | Drop: DireBear 0.25 · NPC: Shaman @L4 |  |
| 32 | Revive | 1 | lorc/ankh · pack: rising-hand | 10% of max | CD 600t (20 s) · cast 150t (5 s) · interruptible | revive: radius 3 u, revive health fraction 30% |  | NPC: Lionett @L6 · NPC: VillageHealer @L8 |  |
| 33 | Dash | 5 | lorc/wingfoot · pack: dash-swirl | 1% +0.25%/L of max | CD 300t (10 s) | dash: dash distance 2.5 u +0.25/L |  | Drop: EliteWolf 0.2 |  |
| 34 | Haste | 1 | lorc/stopwatch · pack: clock | 3% of max | CD 300t (10 s) | tick_rate: tick rate factor ×0.5, tick rate duration ticks 90t (3 s) |  | MS L7 |  |
| 49 | DamageBurst | 5 | lorc/broadsword · pack: crit-blade | 2.14% +0.2425%/L of max | CD 300t (10 s) -10/L | instant_damage: radius 1.5 u +0.05/L, enemies, damage HP 22 +2.5/L, damage tags physical/bleed |  | Drop: EliteBandit 0.5 |  |
| 51 | CallForAid | 5 | lorc/totem-head · pack: three-soldiers | 2% +0.3%/L of max | CD 2400t (80 s) | spawn: spawn mob SoldierCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob SoldierCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob SoldierCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows |  | Drop: OrcWarlord 1 |  |
| 54 | Shockwave | 5 | lorc/broadsword · pack: hammer-ground | 4.87% +0.5525%/L of max | CD 240t (8 s) -10/L | instant_damage: radius 2 u +0.05/L, enemies, damage HP 44 +5/L, damage tags physical/bleed |  | Recipe: Vanguard 5 + DamageBurst 3 |  |
| 56 | HoldTheLine | 5 | lorc/totem-head · pack: shield-wall | 2% +0.3%/L of max | CD 2400t (80 s) | detaunt: radius 2 u, enemies · spawn: spawn mob ShieldbearerCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob ShieldbearerCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob ShieldbearerCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows |  | Recipe: CallForAid 3 + Taunt 3 |  |
| 57 | FieldMedics | 5 | lorc/totem-head · pack: medic-cross | 2% +0.3%/L of max | CD 2400t (80 s) | spawn: spawn mob SoldierCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob SoldierCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows · spawn: spawn mob MedicCompanion, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows |  | Recipe: CallForAid 3 + Heal 5 |  |
| 61 | FireTotem | 5 | lorc/totem-head · pack: totem-fire | 2% +0.375%/L of max | CD 450t (15 s) | spawn: spawn mob FireTotem, TTL ticks 300t (10 s) +30/L, power per owner level 5% |  | Drop: GreaterFireElemental 0.5 |  |
| 62 | Calm | 5 | delapouite/peace-dove · pack: praying | 1.5% +0.375%/L of max | CD 600t (20 s) | calm: radius 4 u, enemies, calm ticks 300t (10 s) +30/L | wildlife_prey/wildlife_predator | NPC: Hermit @L10 |  |
| 63 | CharmBeast | 5 | lorc/charm · pack: mind-control | 5% +0.75%/L of max | CD 3600t (120 s) | charm: radius 4 u, selector nearest, max targets 1, enemies, charm ticks 1800t (60 s) +150/L | wildlife_prey/wildlife_predator | NPC: Hermit @L10 |  |
| 64 | BindElemental | 5 | lorc/charm · pack: mind-eye | 5% +0.75%/L of max | CD 4200t (140 s) | charm: radius 3.5 u, selector nearest, max targets 1, enemies, charm ticks 1200t (40 s) +100/L | elemental | **Cheat only** (`SKILL BindElemental`) |  |
| 68 | Retribution | 5 | lorc/shield-reflect · pack: deflect | 2% +0.25%/L of max | CD 900t (30 s) -60/L | retaliate_burst: reflect fraction 20% +5%/L, reflect duration ticks 300t (10 s), damage tags fire, self |  | **Cheat only** (`SKILL Retribution`) |  |
| 69 | Sanctuary | 3 | lorc/bordered-shield · pack: cross-shield | 4% +0.5%/L of max | CD 900t (30 s) | instant_resist: radius 1.5 u, selector nearest, max targets 1 +1/L, allies, resist tags *, resist factor ×0, resist duration ticks 150t (5 s) |  | NPC: Hermit @L12 |  |
| 72 | Onward | 5 | lorc/wingfoot · pack: charge | 3% +0.4%/L of max | CD 900t (30 s) -60/L | speed_burst: radius 3 u, speed factor ×1.4 +0.05/L, speed duration ticks 150t (5 s) +15/L, allies |  | Quest: crabs-in-the-hammocks via CaptainBrack |  |
| 75 | OmniStrike | 5 | lorc/star-swirl · pack: arcane-orb | 1% +0.1%/L of max · 0.5% of max · 1% of max | CD 300t (10 s) -10/L · cast 30t (1 s) | instant_damage: radius 2.5 u +0.1/L, selector nearest, max targets 3 +1/L, enemies, damage HP 15 +2/L, damage tags fire, variance 15%, structures, structure damage fraction 50%, execute below fraction 25%, execute bonus factor ×1.5, berserker max bonus factor ×0.5, crit chance 15%, crit factor ×2, lifesteal fraction 20% · instant_dot: radius 2.5 u, enemies, damage HP 4 +0.5/L, damage tags poison, dot ticks 4, dot tick interval 30t (1 s) · stun: radius 2.5 u, selector nearest, max targets 1 +1/L, enemies, stun ticks 60t (2 s) +6/L · instant_slow: radius 2.5 u, enemies, slow fraction 30% +5%/L, slow duration ticks 120t (4 s) +12/L · calm: radius 4 u, enemies, calm ticks 300t (10 s) +30/L · charm: radius 4 u, selector nearest, max targets 1, enemies, charm ticks 600t (20 s) +60/L · detaunt: radius 3 u, enemies · taunt: radius 3 u, enemies, threat margin 50 · self_heal: heal fraction of max 8% +1%/L, variance 10% · instant_hot: radius 2.5 u, allies, heal HP 3 +0.3/L, hot ticks 4, hot tick interval 30t (1 s), self · instant_shield: radius 2.5 u, allies, shield HP 15 +2/L, shield duration ticks 300t (10 s), self · instant_resist: radius 2.5 u, allies, resist tags *, resist factor ×0, resist duration ticks 90t (3 s), self · speed_burst: radius 2.5 u, speed factor ×1.5 +0.05/L, speed duration ticks 150t (5 s) +15/L, allies, self · lifesteal_burst: lifesteal fraction 30% +5%/L, lifesteal duration ticks 150t (5 s) · retaliate_burst: reflect fraction 25% +5%/L, reflect duration ticks 300t (10 s), damage tags fire, self · spawn: spawn mob Totem, TTL ticks 300t (10 s) +30/L, power per owner level 5% · dash: dash distance 2 u +0.25/L | aligned/bandit/elemental/human_army/kobold/orc/spider/townsfolk/troll/wildlife_predator/wildlife_prey | **Cheat only** (`SKILL OmniStrike`) · **test rig** |  |
| 77 | WhirlingAxes | 5 | lorc/scythe · pack: spinning-slash | 4.87% +0.5525%/L of max | CD 240t (8 s) -10/L | instant_damage: radius 2 u +0.05/L, enemies, damage HP 44 +5/L, damage tags physical |  | **Cheat only** (`SKILL WhirlingAxes`) |  |
| 140 | Paralyze | 5 | delapouite/knocked-out-stars · pack: stone-hand | 3% +0.5%/L of max | CD 900t (30 s) | stun: radius 2.5 u, selector nearest, max targets 1, enemies, stun ticks 90t (3 s) +6/L |  | Drop: GiantSpider 0.2 |  |
| 143 | RimeBurst | 5 | lorc/snowflake-1 · pack: frost-nova | 2.14% +0.2425%/L of max | CD 300t (10 s) -10/L | instant_damage: radius 1.5 u +0.05/L, enemies, damage HP 22 +2.5/L, damage tags frost |  | Ascension via AscensionStone · Ascension via FrontAscensionStone |  |
| 144 | Envenom | 5 | lorc/poison-bottle · pack: poison-dagger | 1.84% +0.2325%/L of max | CD 300t (10 s) -10/L | instant_dot: radius 1.5 u +0.05/L, enemies, damage HP 6.3 +0.8/L, damage tags poison, dot ticks 3, dot tick interval 30t (1 s) |  | Ascension via AscensionStone |  |
| 147 | OpenPortal | 1 | lorc/magic-portal · pack: portal | 10% of max | CD 1200t (40 s) · cast 75t (2.5 s) · interruptible | spawn: spawn mob PortalHome, TTL ticks 900t (30 s), requiresAnchor |  | **Cheat only** (`SKILL OpenPortal`) |  |
| 148 | PullThrough | 1 | lorc/magic-portal · pack: swap-loop | 10% of max | CD 1200t (40 s) · cast 75t (2.5 s) · interruptible | spawn_at_anchor: spawn mob PortalSummon, TTL ticks 900t (30 s) |  | **Cheat only** (`SKILL PullThrough`) |  |
| 150 | ThrowMine | 1 | lorc/land-mine · pack: fire-trap | 3.65% of max | CD 300t (10 s) | projectile: spawn mob ProjectileBomb, forward units 1 u, TTL ticks 900t (30 s), arm ticks 45t (1.5 s) |  | **Cheat only** (`SKILL ThrowMine`) · **prototype** |  |
| 151 | ThrowBomb | 1 | lorc/land-mine · pack: bomb | 3.65% of max | CD 300t (10 s) | projectile: spawn mob ProjectileBomb, forward units 3 u, TTL ticks 46t (1.53 s), arm ticks 45t (1.5 s) |  | **Cheat only** (`SKILL ThrowBomb`) · **prototype** |  |
| 152 | SummonSpider | 5 | delapouite/knocked-out-stars · pack: spiders | 5% +0.75%/L of max |  | spawn: spawn mob Spider, TTL ticks 1800t (60 s) +150/L, power per owner level 5%, follows |  | **Cheat only** (`SKILL SummonSpider`) |  |
| 157 | EntanglingRoots | 5 | lorc/vine-leaf · pack: root-boot | 3% +0.4%/L of max | CD 600t (20 s) | instant_slow: radius 2.5 u, selector nearest, max targets 3, enemies, slow fraction 100%, slow duration ticks 90t (3 s) +9/L |  | NPC: CircleDruid @L11 · Quest: the-sleeping-roots via GrandfatherKnot |  |
| 159 | Demoralize | 5 | lorc/shouting · pack: battle-cry | 2% +0.2%/L of max | CD 600t (20 s) | instant_stat: radius 3 u, enemies, stat damageDealt, stat bonus -15% -2%/L, stat duration ticks 300t (10 s) |  | **Cheat only** (`SKILL Demoralize`) |  |
| 160 | Charge | 5 | lorc/wingfoot · pack: sprinter | 2% +0.2%/L of max | CD 450t (15 s) | charge: radius 6 u +0.5/L · stun: radius 1 u, selector nearest, max targets 1, enemies, stun ticks 30t (1 s) |  | **Cheat only** (`SKILL Charge`) |  |
| 161 | Thorns | 5 | lorc/vine-leaf · pack: thorn-spiral | 2% +0.25%/L of max | CD 900t (30 s) | retaliate_burst: radius 4 u, reflect fraction 25% +5%/L, reflect duration ticks 300t (10 s), damage tags nature, allies, self |  | NPC: CircleDruid @L10 |  |
| 162 | NaturesSwiftness | 1 | lorc/star-swirl · pack: tree-face |  | CD 1800t (60 s) | empower: empowerInstant, empowerFree, empower duration ticks 450t (15 s) |  | NPC: CircleDruid @L13 |  |
| 165 | BurstingTotem | 1 | lorc/totem-head · pack: wind-totem |  | CD 450t (15 s) | spawn: spawn mob BurstTotem, TTL ticks 90t (3 s) |  | **Cheat only** (`SKILL BurstingTotem`) |  |
| 166 | Terrify | 3 | lorc/shouting · pack: fear-face | 3% of max | CD 600t (20 s) | fear: radius 4 u, selector nearest, max targets 1, enemies, fear ticks 120t (4 s) +15/L |  | **Cheat only** (`SKILL Terrify`) |  |
| 168 | Vanish | 1 | delapouite/invisible · pack: invisible-rogue | 3% of max | CD 1800t (60 s) | stealth: stealth duration ticks 600t (20 s) |  | NPC: Henrik @L8 |  |
| 173 | SpearThrow | 5 | lorc/broadsword · pack: spear-thrust | 2.2% +0.25%/L of max | CD 300t (10 s) -10/L | instant_damage: radius 2.6 u, selector nearest, max targets 1, enemies, damage HP 25 +3/L, damage tags physical, variance 15% |  | NPC: Henrik @L1 |  |

## Campfire traits (6)

Bought with campfire points (one per discovered fire), never equipped; each
file's `campTrait` block is what the camp reads at placement
(`docs/plan-campfire-traits.md`).

| ID | Name | MaxLv | Icon | Cost | Timing | Effects | Faction scope | Sources | Description |
|---|---|---|---|---|---|---|---|---|---|
| 179 | CampDuration | 15 | lorc/stopwatch · pack: hourglass |  |  | campTrait duration: +30 per level |  | Campfire points |  |
| 180 | CampHeal | 15 | delapouite/healing · pack: healing-lamp |  |  | campTrait heal: +1 per level |  | Campfire points |  |
| 181 | CampCharges | 5 | lorc/campfire · pack: campfire-cooking |  |  | campTrait charges: +1 per level |  | Campfire points |  |
| 182 | CampFocusBuff | 15 | sbed/health-increase · pack: third-eye |  |  | campTrait buff maxHealth: +0.0033 per level |  | Campfire points |  |
| 183 | CampDamageBuff | 15 | lorc/broadsword · pack: flaming-sword |  |  | campTrait buff damageDealt: +0.0033 per level |  | Campfire points |  |
| 184 | CampSpeedBuff | 15 | lorc/wingfoot · pack: horseshoe |  |  | campTrait buff movementSpeed: +0.0033 per level |  | Campfire points |  |

## Character entries (1)

Permanent and slotless, maxLevel 1, no effects; an entry may carry one
`capability`, which the game asks for instead of the entry's name
(`docs/plan-character-entries.md`).

| ID | Name | MaxLv | Icon | Cost | Timing | Effects | Faction scope | Sources | Description |
|---|---|---|---|---|---|---|---|---|---|
| 185 | WispPowder | 1 | lorc/star-swirl · pack: magic-dust |  |  | capability fly |  | Quest: powder-for-pim via Gnome1 · Ascension via AscensionStone · Ascension via FrontAscensionStone |  |

## Mob-only skills (50)

Loaded from `api/skills/mobs/`. They share the id and name space with the
player skills but never reach a spellbook: a mob carries one through its
`skills[]` list. A row carried by **none** is either a summon's kit whose mob
is not placed yet, or dead content.

| ID | Name | MaxLv | Timing | Effects | Carried by |
|---|---|---|---|---|---|
| 101 | DodoAura | 5 |  | damage_aura: radius 0.6 u, tick interval 48t (1.6 s), selector nearest, max targets 1, enemies, damage HP 4 | none |
| 102 | SaberToothCatAura | 5 |  | damage_aura: radius 1 u, tick interval 20t (0.67 s), selector nearest, max targets 1, enemies, damage HP 8 | none |
| 103 | MammothAura | 5 |  | damage_aura: radius 1 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 12 | none |
| 104 | AngryMammothAura | 5 |  | damage_aura: radius 3 u +0.25/L, tick interval 20t (0.67 s), selector nearest, max targets 1, enemies, damage HP 8 +2/L, damage tags fire, structures, structure damage fraction 67% | none |
| 105 | AngryMammothStomp | 1 | CD 450t (15 s) | instant_damage: radius 2.5 u, selector all, enemies, damage HP 20 | none |
| 106 | TotemAura | 3 |  | dot_aura: radius 1.5 u, tick interval 60t (2 s), selector nearest, max targets 1, enemies, damage HP 8 +2/L, damage tags fire, dot ticks 3, dot tick interval 60t (2 s) | Totem L1 |
| 107 | CompanionAura | 3 |  | damage_aura: radius 0.8 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 10 +2/L | Companion L1 |
| 108 | HealerAura | 3 |  | heal_aura: radius 2 u, tick interval 60t (2 s), selector lowest_health, max targets 1, heal HP 12 +4/L | MedicCompanion L1 |
| 109 | CampfireAura | 1 |  | heal_aura: radius 1.5 u, tick interval 60t (2 s), max targets 0, heal fraction of max 12% · light_aura: radius 7 u, light colour #ffb060, flicker | Campfire L1 |
| 110 | WolfBite | 5 |  | damage_aura: radius 1 u, tick interval 24t (0.8 s), selector nearest, max targets 1, enemies, damage HP 6 +1/L, variance 15% | AlphaWolf L1 · DireWolf L1 · Ghoul L1 · Wolf L1 · YoungWolf L1 |
| 111 | BearSwipe | 5 |  | damage_aura: radius 1.1 u, tick interval 60t (2 s), selector nearest, max targets 1, enemies, damage HP 16 +2.5/L, variance 10%, berserker max bonus factor ×1 | AlphaBear L1 · Bear L1 · DireBear L1 · Treant L1 |
| 112 | BoarGore | 5 |  | damage_aura: radius 0.9 u, tick interval 30t (1 s), selector nearest, max targets 1, enemies, damage HP 6 +1.5/L, damage tags physical/bleed, variance 15% | Boar L1 |
| 113 | StagKick | 5 |  | damage_aura: radius 0.8 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 3 +0.5/L | Stag L1 |
| 114 | EliteWolfBite | 5 |  | damage_aura: radius 1.2 u, tick interval 50t (1.67 s), selector nearest, max targets 1, enemies, damage HP 14 +2/L, variance 15%, execute below fraction 35%, execute bonus factor ×1.5, lifesteal fraction 50% | EliteWolf L1 |
| 115 | KoboldStab | 5 |  | damage_aura: radius 0.8 u, tick interval 15t (0.5 s), selector nearest, max targets 1, enemies, damage HP 4 +0.8/L, variance 15% | Kobold L1 · KoboldChief L1 |
| 116 | KoboldVolley | 5 |  | damage_aura: radius 2.2 u, tick interval 60t (2 s), selector nearest, max targets 1, enemies, damage HP 7 +1.2/L, variance 15% | KoboldRanged L1 · Wisp L1 |
| 117 | SpiderBite | 5 |  | damage_aura: radius 1 u, tick interval 30t (1 s), selector nearest, max targets 1, enemies, damage HP 7 +1.2/L, variance 15%, lifesteal fraction 40% | Spider L1 |
| 118 | VenomSpit | 5 |  | dot_aura: radius 1 u, tick interval 50t (1.67 s), selector nearest, max targets 1, enemies, damage HP 5 +1/L, damage tags poison, variance 15%, dot ticks 4, dot tick interval 45t (1.5 s) | BogSnake L1 · GiantScorpion L1 · VenomSpider L1 |
| 119 | PoisonPoolAura | 5 |  | damage_aura: radius 1.1 u, tick interval 20t (0.67 s), selector all, enemies, damage HP 5 +1/L, damage tags poison, variance 15% | PoisonPool L1 |
| 120 | BanditBlades | 5 |  | damage_aura: radius 1 u, tick interval 25t (0.83 s), selector nearest, max targets 2, enemies, damage HP 8.4 +1.41/L, damage tags physical/bleed, variance 15% | Bandit L1 · Marauder L3 · Mercenary L1 · Skeleton L1 |
| 121 | BanditVolley | 5 |  | damage_aura: radius 2.5 u, tick interval 60t (2 s), selector nearest, max targets 1, enemies, damage HP 10 +1.62/L, variance 15% | BanditRanged L1 · MercenaryCrossbowman L1 · SkeletonArcher L1 |
| 122 | BanditHeal | 5 |  | heal_aura: radius 1 u, tick interval 60t (2 s), selector lowest_health, max targets 1, heal HP 14 +4/L | BanditHealer L1 · CultAcolyte L1 |
| 123 | EliteBanditSlash | 5 |  | damage_aura: radius 1.2 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 11.7 +1.67/L, variance 15%, crit chance 25%, crit factor ×2 | DeathKnight L1 · EliteBandit L1 · MercenaryCaptain L1 |
| 124 | RallyDrum | 5 |  | shield_aura: radius 4 u, tick interval 30t (1 s), allies, shield HP 15 +4/L | RallyDrummer L1 · ShieldbearerCompanion L1 |
| 125 | SoldierBlades | 5 |  | damage_aura: radius 1 u, tick interval 25t (0.83 s), selector nearest, max targets 2, enemies, damage HP 9 +1.5/L, variance 15% | ArmySoldier L1 · SoldierCompanion L1 |
| 126 | OrcCleave | 5 |  | damage_aura: radius 1.3 u, tick interval 35t (1.17 s), selector nearest, max targets 3, enemies, damage HP 16 +2.5/L, variance 15% | DragonkinWarrior L1 · Orc L1 |
| 127 | SpikeBarricadeAura | 5 |  | damage_aura: radius 1 u, tick interval 20t (0.67 s), selector all, enemies, damage HP 6 +1/L, damage tags physical/bleed, variance 15% | SpikeBarricade L1 |
| 128 | WarlordCleave | 5 |  | damage_aura: radius 1.6 u, tick interval 90t (3 s), selector nearest, max targets 3, enemies, damage HP 50 +7.5/L, variance 15% · dot_aura: radius 1.6 u, tick interval 90t (3 s), selector nearest, max targets 1, enemies, damage HP 11 +2/L, damage tags physical/bleed, variance 15%, dot ticks 4, dot tick interval 45t (1.5 s) | Dragon L1 · OrcWarlord L1 |
| 129 | WarlordFrenzy | 1 | CD 900t (30 s) | tick_rate: tick rate factor ×0.5, tick rate duration ticks 300t (10 s) | Dragon L1 · OrcWarlord L1 |
| 130 | WarbannerShield | 5 |  | shield_aura: radius 4 u, tick interval 30t (1 s), allies, shield HP 20 +5/L | WarbannerTotem L1 |
| 131 | GruntSlash | 5 |  | damage_aura: radius 1 u, tick interval 30t (1 s), selector nearest, max targets 1, enemies, damage HP 10 +1.5/L, variance 15% | OrcGrunt L1 |
| 132 | TrollSmash | 5 |  | damage_aura: radius 1.3 u, tick interval 50t (1.67 s), selector nearest, max targets 1, enemies, damage HP 22 +3/L, variance 15% | BlightedTreant L1 · Troll L1 |
| 133 | EmberAura | 5 |  | damage_aura: radius 3 u, tick interval 50t (1.67 s), selector nearest, max targets 1, enemies, damage HP 6 +1/L, damage tags fire, variance 15% · dot_aura: radius 3 u, tick interval 50t (1.67 s), selector nearest, max targets 1, enemies, damage HP 7.5 +1.88/L, damage tags fire, variance 15%, dot ticks 3, dot tick interval 40t (1.33 s) | BanditPyromancer L1 · CultHighPriest L3 · Cultist L1 |
| 134 | FireElementalAura | 5 |  | dot_aura: radius 2 u, tick interval 60t (2 s), selector all, enemies, damage HP 7 +1.8/L, damage tags fire, variance 15%, dot ticks 3, dot tick interval 60t (2 s) · light_aura: radius 2.5 u, light colour #ff8a3a, flicker | Drakeling L1 · FireElemental L1 · GreaterFireElemental L1 |
| 135 | FireTotemAura | 3 |  | dot_aura: radius 2.5 u, tick interval 60t (2 s), selector all, enemies, damage HP 6 +2/L, damage tags fire, dot ticks 3, dot tick interval 60t (2 s) · light_aura: radius 3 u, light colour #ff9a48, flicker | FireTotem L1 |
| 137 | GiantVenomSpit | 5 |  | damage_aura: radius 1.6 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 3.5 +0.7/L, damage tags poison, variance 15% · dot_aura: radius 1.6 u, tick interval 40t (1.33 s), selector nearest, max targets 1, enemies, damage HP 6 +1.2/L, damage tags poison, variance 15%, dot ticks 5, dot tick interval 45t (1.5 s) | BroodMother L1 · GiantSpider L1 · SandBasilisk L1 · SpiderQueen L1 |
| 138 | CampAura | 16 |  | heal_aura: radius 0.75 u, tick interval 60t (2 s), max targets 0, heal fraction of max 12% +0.6%/L · light_aura: radius 2 u, light colour #ffb870, flicker | Camp L1 |
| 149 | BombBurst | 5 | CD 300t (10 s) -10/L | instant_damage: radius 2 u +0.05/L, selector all, enemies, damage HP 18 +2/L, damage tags fire · instant_dot: radius 2 u +0.05/L, selector all, enemies, damage HP 5 +0.6/L, damage tags fire, dot ticks 3, dot tick interval 30t (1 s) | ProjectileBomb L1 |
| 153 | AlphaBoarGore | 5 |  | damage_aura: radius 1.1 u, tick interval 60t (2 s), selector nearest, max targets 1, enemies, damage HP 16 +2.5/L, damage tags physical/bleed, variance 15% | AlphaBoar L1 |
| 154 | RatBite | 5 |  | damage_aura: radius 0.9 u, tick interval 22t (0.73 s), selector nearest, max targets 1, enemies, damage HP 5 +0.9/L, variance 15% | BogFrog L1 · GiantRat L1 · LakeCrab L1 · SandClamper L1 |
| 155 | SpinWeb | 5 | CD 600t (20 s) | spawn: spawn mob SpiderWeb, TTL ticks 240t (8 s) | GiantSpider L1 · SpiderQueen L1 |
| 156 | SpiderWebAura | 5 |  | slow_aura: radius 1.5 u, tick interval 10t (0.33 s), enemies, slow fraction 40% | SpiderWeb L1 |
| 163 | TotemBurst | 1 | CD 30t (1 s) | instant_damage: radius 3 u, selector all, enemies, damage HP 45, damage tags fire | none |
| 164 | BroodSplit | 1 | CD 30t (1 s) | spawn: spawn mob Spider, TTL ticks 1800t (60 s) · spawn: spawn mob Spider, TTL ticks 1800t (60 s) | none |
| 167 | BroodScreech | 1 | CD 450t (15 s) | fear: radius 3 u, selector all, enemies, fear ticks 90t (3 s) | BroodMother L1 · SpiderQueen L1 |
| 169 | FirelordAura | 1 |  | damage_aura: radius 2 u, tick interval 90t (3 s), selector all, enemies, damage HP 15, damage tags fire, variance 15% | Firelord L1 |
| 170 | FireStirerAura | 1 |  | damage_aura: radius 2 u, tick interval 45t (1.5 s), selector all, enemies, damage HP 3, damage tags fire, variance 15% | FireStirer L1 |
| 171 | FireStirerKindle | 1 | CD 150t (5 s) | instant_resist: radius 2.5 u, selector all, enemies, resist tags fire, resist factor ×2, resist duration ticks 150t (5 s) | FireStirer L1 |
| 175 | BogSickness | 1 |  | dot_aura: radius 1 u, tick interval 20t (0.67 s), selector all, enemies, damage HP 24, damage tags miasma, dot ticks 3, dot tick interval 30t (1 s) | none |
| 177 | WispGlow | 1 |  | light_aura: radius 1.6 u, light colour #9be05a, flicker | Wisp L1 |

## Reachability

Counts are source ROWS across the 100 player skills, so a skill with two
teachers counts twice.

- **Milestone:** 3
- **Kill drop:** 34
- **NPC teaching:** 32
- **Quest reward:** 7
- **Recipe:** 11
- **Ascension:** 13

### Cheat only (23)

- **Unplaced (17)**, finished abilities with no source yet: Aegis, BindElemental, Bloodthirst, Bulwark, BurstingTotem, Charge, Demoralize, FireVulnerability, FlyYouFools, OpenPortal, PullThrough, Recall, Retribution, SummonSpider, Terrify, WhirlingAxes, Wild
- **Test rigs (4)**, tooling that must never gain a source: OmniAura, OmniPassive, OmniStrike, OverchargeAura
- **Prototypes (2)**, parked with delete among the verdicts on offer: ThrowBomb, ThrowMine

### Recipes (11)

- **Paladin** = Damage 5 + Heal 5 (every ingredient has a source: yes)
- **Spearhead** = Vanguard 5 + Damage 5 (every ingredient has a source: yes)
- **Lifewarden** = Vanguard 5 + Heal 5 (every ingredient has a source: yes)
- **Shockwave** = Vanguard 5 + DamageBurst 3 (every ingredient has a source: yes)
- **Warbanner** = Vanguard 5 + Spearhead 5 + CallForAid 3 (every ingredient has a source: yes)
- **HoldTheLine** = CallForAid 3 + Taunt 3 (every ingredient has a source: yes)
- **FieldMedics** = CallForAid 3 + Heal 5 (every ingredient has a source: yes)
- **Wildfire** = Ignite 3 + Immolate 5 (every ingredient has a source: yes)
- **Suppression** = Slow 5 + LongRangeStrike 5 (every ingredient has a source: yes)
- **Barrier** = Hardy 3 + Tough 3 (every ingredient has a source: yes)
- **Hoarfrost** = Frostbite 5 + FrostShield 5 (every ingredient has a source: yes)

### NPC teachings (32 across 16 teachers)

- **Benjamin**: Harvest @L1 · Harvest @L1
- **CircleDruid**: Blight @L12 · EntanglingRoots @L11 · LightningStrike @L8 · NaturesSwiftness @L13 · Thorns @L10
- **Dog**: SummonCompanion
- **Emberkeeper**: FireShield @L13 · FireWard @L11 · Firebolt @L8 · Ignite @L9 · Immolate @L12
- **Fennick**: BeltLantern @L7
- **FrontCaptain**: Vanguard @L15
- **Henrik**: ShortSpear @L1 · SpearThrow @L1 · Vanish @L8
- **Hermit**: Calm @L10 · CharmBeast @L10 · Heal @L3 · Sanctuary @L12
- **Lionett**: Revive @L6
- **Miner**: Pickaxe @L4
- **MinerGuildAssociate**: Pickaxe
- **Reinhard**: Harvest @L1
- **Shaman**: Recover @L4 · SummonTotem @L5
- **VillageHealer**: FirstAid @L2 · Revive @L8
- **Woodcutter2**: Hatchet
- **Woodcutter3**: Hatchet

### Milestone unlocks (3)

| Level | Skill |
|---|---|
| L1 | Damage |
| L5 | Discipline |
| L7 | Haste |

### Quest rewards (7)

- **EntanglingRoots**: `the-sleeping-roots`, on the turn-in row at GrandfatherKnot
- **FenTonic**: `the-spider-queen`, on the turn-in row at Fennick
- **FirstAid**: `a-healthy-brew`, on the turn-in row at Lionett
- **Onward**: `crabs-in-the-hammocks`, on the turn-in row at CaptainBrack
- **Strong**: `the-alpha-bear`, on the turn-in row at Fritz
- **Torch**: `oil-for-the-lamps`, on the turn-in row at Lamplighter
- **WispPowder**: `powder-for-pim`, on the turn-in row at Gnome1

### Ascension catalogs (2)

- **AscensionStone**: Blight (kills_this_life DireWolf 20) · Envenom · FrostShield (bloodline_ascensions 3) · Frostbite · KeenEye · Lantern (quest_at_stage the-lost-lamp completed) · RimeBurst · Venomward · WispPowder
- **FrontAscensionStone**: FrostShield (bloodline_ascensions 3) · KeenEye · RimeBurst · WispPowder

### Quest XP (36 rows)

Not a skill source, but it falls out of the same interaction walk and it is the
other half of a turn-in row's payout.

- `a-healthy-brew`: 180 XP at Lionett
- `a-lost-shipment`: 370 XP at Tobias
- `alpha-wolves-at-the-village`: 1900 XP at VillageHealer
- `back-to-the-pen`: 180 XP at Hans
- `bandits-at-the-shrine`: 1337 XP at Emberkeeper
- `bears-at-the-walls`: 2300 XP at CityGuard
- `boars-in-the-field`: 285 XP at Reinhard
- `clear-the-grove`: 600 XP at GrandfatherKnot
- `crabs-in-the-hammocks`: 1765 XP at CaptainBrack
- `dire-wolves-at-the-camp`: 930 XP at Shaman
- `dire-wolves-in-the-forest`: 645 XP at Lamplighter
- `giant-rats-in-the-barn`: 180 XP at Reinhard
- `he-who-cried-wolf`: 216 XP at Governor
- `kobolds-on-the-road`: 645 XP at Fritz
- `light-feet`: 645 XP at Fennick
- `meat-for-dinner`: 150 XP at Flora
- `mushrooms-for-the-gnome`: 1605 XP at Fennick
- `oil-for-the-lamps`: 645 XP at Lamplighter
- `powder-for-pim`: 1114 XP at Gnome1
- `ready-for-harvest`: 150 XP at Flora
- `spiders-in-the-diggings`: 930 XP at Miner
- `the-alpha-bear`: 774 XP at Fritz
- `the-captive`: 645 XP at Fritz
- `the-lost-friend`: 450 XP at Fritz
- `the-millers-ring`: 216 XP at Reinhard
- `the-sleeping-roots`: 1000 XP at GrandfatherKnot
- `the-sounder-at-the-mill`: 311 XP at Reinhard
- `the-spider-queen`: 1925 XP at Fennick
- `the-stolen-shipment`: 774 XP at Gnome1
- `the-wolf-den`: 645 XP at Fritz
- `thin-the-orc-line`: 4800 XP at FrontCaptain
- `treasure-in-the-bog`: 1925 XP at CaptainBrack
- `turnip-chore`: 150 XP at Reinhard
- `village-welcome`: 150 XP at Flora
- `wisp-dust`: 1114 XP at Fennick
- `wolves-on-the-road`: 400 XP at CityGuard
