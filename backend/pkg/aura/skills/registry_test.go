package skills

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// damageAuraJSON and healAuraJSON are defined in definition_test.go.

var duplicateIDJSON = []byte(`{
  "id": 1,
  "name": "AlsoID1",
  "category": "active_aura",
  "maxLevel": 1,
  "effects": [{"type": "damage_aura", "targetsMobs": true}]
}`)

var duplicateNameJSON = []byte(`{
  "id": 99,
  "name": "Damage",
  "category": "active_aura",
  "maxLevel": 1,
  "effects": [{"type": "damage_aura", "targetsMobs": true}]
}`)

func TestRegistry_LoadsMultipleSkills(t *testing.T) {
	fsys := fstest.MapFS{
		"damage.json": {Data: damageAuraJSON},
		"heal.json":   {Data: healAuraJSON},
	}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)
	assert.Len(t, r.All(), 2)
}

func TestRegistry_GetByID_Found(t *testing.T) {
	fsys := fstest.MapFS{"damage.json": {Data: damageAuraJSON}}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)

	def, err := r.Get(SkillID(1))
	require.NoError(t, err)
	assert.Equal(t, "Damage", def.Name)
}

func TestRegistry_GetByID_NotFound(t *testing.T) {
	fsys := fstest.MapFS{"damage.json": {Data: damageAuraJSON}}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)

	_, err = r.Get(SkillID(999))
	assert.Error(t, err)
}

func TestRegistry_GetByName_Found(t *testing.T) {
	fsys := fstest.MapFS{"damage.json": {Data: damageAuraJSON}}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)

	def, err := r.GetByName("Damage")
	require.NoError(t, err)
	assert.Equal(t, SkillID(1), def.ID)
}

func TestRegistry_GetByName_NotFound(t *testing.T) {
	fsys := fstest.MapFS{"damage.json": {Data: damageAuraJSON}}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)

	_, err = r.GetByName("NoSuchSkill")
	assert.Error(t, err)
}

func TestRegistry_MalformedJSON(t *testing.T) {
	fsys := fstest.MapFS{"bad.json": {Data: []byte(`{invalid`)}}
	_, err := RegistryFromFS(fsys, nil)
	assert.Error(t, err)
}

func TestRegistry_DuplicateID(t *testing.T) {
	fsys := fstest.MapFS{
		"damage.json":    {Data: damageAuraJSON},
		"also-id-1.json": {Data: duplicateIDJSON},
	}
	_, err := RegistryFromFS(fsys, nil)
	assert.Error(t, err)
}

func TestRegistry_DuplicateName(t *testing.T) {
	fsys := fstest.MapFS{
		"damage.json":         {Data: damageAuraJSON},
		"duplicate-name.json": {Data: duplicateNameJSON},
	}
	_, err := RegistryFromFS(fsys, nil)
	assert.Error(t, err)
}

// plan-character-entries §6: every capability the game can ask for is carried
// by at least one real entry, so no gate built on one is locked forever. A
// second carrier is legal (D2), so the count is not pinned.
func TestContent_EveryCapabilityHasACarrier(t *testing.T) {
	r, err := RegistryFromFS(os.DirFS("../../../../api/skills"), realFactions(t))
	require.NoError(t, err)
	for name, c := range capabilityMap {
		assert.NotEmpty(t, CapabilityCarriers(r, c), "capability %q has no character entry carrying it", name)
	}
}

func TestRegistry_EmptyDirectory(t *testing.T) {
	fsys := fstest.MapFS{}
	r, err := RegistryFromFS(fsys, nil)
	require.NoError(t, err)
	assert.Empty(t, r.All())
}

func TestRegistry_LoadsFromDisk(t *testing.T) {
	fsys := os.DirFS("../../../../api/skills")
	r, err := RegistryFromFS(fsys, realFactions(t))
	require.NoError(t, err)
	// 24 player skills (incl. Swift/Tough, NovaBurst/FirstAid,
	// Slow, the Paladin combination result, the FireWard resist
	// aura, the Immolate/Ignite dot pair, SummonTotem,
	// SummonCompanion, the Taunt/Fade threat-op pair, Lantern (né Light), the
	// Reaper vocabulary smoke, the Barrier shield smoke, the chunk-3 HoT+revive smoke trio
	// Rejuvenation/Recover/Revive, the chunk-5 Dash cooldown, the chunk-6
	// Haste tick_rate cooldown, and the C1 Harvest peasant-start aura — né
	// TurnipPull, renamed C2 Part 2)
	// + the 5 C2 wildlife/forest drops/teachings (Hardy, ThickHide,
	// Berserker, LongRangeStrike, Torch)
	// + the 2 C3 tunnel skills (Antivenom resist_passive, Pickaxe
	// smash-gated aura) + the C4 DamageBurst elite-drop cooldown
	// + the C5 Vanguard (the Front-Aura power outlier, §A)
	// + the C6 CallForAid boss drop (three-spawn cooldown)
	// + the KeenEye crit-chance stat passive (backlog §23)
	// + the 8 C7 recipe-net results (the §A ceiling trio Spearhead/
	// Lifewarden/Shockwave, the Warbanner capstone, the CallForAid squads
	// HoldTheLine/FieldMedics, and the gap fills Wildfire/Suppression —
	// Barrier's recipe home reuses the existing skill)
	// + 31 mob skills (mobs/ subdirectory: TotemAura +
	// CompanionAura + HealerAura + CampfireAura + the AngryMammothStomp
	// cooldown + the C2 wildlife auras WolfBite/BearSwipe/BoarGore/
	// StagNibble/EliteWolfBite + the C3 kobold/spider/hazard set
	// KoboldStab/KoboldVolley/SpiderBite/VenomSpit/PoisonPoolAura + the C4
	// bandit set BanditBlades/BanditVolley/BanditHeal/EliteBanditSlash/
	// RallyDrum + the C5 front set SoldierBlades/OrcCleave/
	// SpikeBarricadeAura + the C6 warlord set WarlordCleave/WarlordFrenzy/
	// WarbannerShield/GruntSlash, among the earlier proving/critter auras;
	// + the intermission Session ② mob auras TrollSmash/EmberAura
	// + the fire-elemental set FireTotem (player cooldown) /
	// FireElementalAura / FireTotemAura, 2026-07-21)
	// + GiantVenomSpit, the farm-band GiantSpider's own poison (it wore the
	// cL4 VenomSpider's baseline and landed under a cL2 Wolf, 2026-07-22)
	// + Calm, the plan-faction-flips chunk-2 disengage cooldown (2026-07-28)
	// + CharmBeast and BindElemental, the chunk-3 charm pair — TWO skills on
	// purpose (L-L): a second faction scope has to be a JSON file, or the
	// mechanism was hardcoded (2026-07-29)
	// + Bloodthirst, the R3 lifesteal_burst cooldown — the rider Reaper dropped
	// in §5.6, re-shaped as a six-second window you spend a cooldown on
	// (2026-08-01)
	// − Recall, 2026-08-03 (R4 C1, plan-downtime.md D7): it became a baseline
	// utility outside the skill catalog and its file left the tree, id 28 kept
	// free. RESTORED 2026-09-18 (the last entry below).
	// + CampAura, the R4 C2 mini-campfire's heal + dim light (2026-08-03) —
	// mob content, referenced only by camp.json, which applyCamp builds from
	// Go rather than from a spawn effect.
	// + FrostShield, the retaliate_slow passive (plan-cc-and-retaliation.md C2,
	// 2026-08-07) — the first passive with a runtime trigger; Troll drop.
	// + Paralyze, the C3 stun cooldown (2026-08-08) — the game's first hard
	// stun; GiantSpider drop.
	// + SIX ascension-catalog skills (plan-ascension.md C3 step 3, 2026-08-10),
	// ids 141-146: Frostbite, Blight, RimeBurst, Envenom, Venomward and the
	// Hoarfrost combination. ⚑ They are the first player skills whose ONLY
	// source is the ascension catalog rather than a drop, a milestone, an NPC or
	// a quest, so content-skill-inventory.md's reachability sweep gained a fifth
	// source kind rather than six exceptions.
	// − the FIVE legacy mob skills (zone-editor C3, 2026-08-16): the legacy
	// roster retired and its auras with it (Dodo/SaberToothCat/Mammoth/
	// AngryMammoth auras + AngryMammothStomp), 95 → 90. RESTORED 2026-09-18
	// (the last entry below).
	// + FireVulnerability, the first vulnerability aura (plan-effect-types.md
	// C1, 2026-08-16), id 66: resist_aura with a factor above 1 aimed at
	// enemies. Pure content on an existing effect type; SKILL cheat only, no
	// unlock source yet (the FireWard precedent), 90 → 91.
	// + FireShield, the first retaliate_damage passive (plan-effect-types.md
	// C2, 2026-08-17), id 67: FrostShield's twin, reflecting attributed fire
	// damage at whatever hits you. SKILL cheat only, no unlock source yet
	// (the FireVulnerability precedent), 91 → 92.
	// + Retribution, the first retaliate_burst cooldown (PO 2026-08-17), id 68:
	// the PERCENTAGE reflect, a timed self-buff that bounces a share of every
	// hit taken back at the attacker. SKILL cheat only, no unlock source yet
	// (the FireShield precedent), 92 → 93.
	// + Sanctuary, the first instant_resist cooldown (plan-effect-types.md C3,
	// 2026-08-17), id 69: the invulnerability grant, a wildcard resist buff at
	// factor 0 on the nearest ally. SKILL cheat only, no unlock source yet
	// (the Retribution precedent), 93 → 94.
	// + Aegis, its aura half (same chunk, D6+D7), id 70: the same wildcard
	// immunity held on a cadence, paid for every cycle through the new
	// buffLifetimeMatchesInterval lever. SKILL cheat only, 94 → 95.
	// + FlyYouFools, the first speed_aura (plan-effect-types.md C4, 2026-08-17),
	// id 71: an uncapped ally haste field that never carries its own caster
	// (D9). SKILL cheat only, no unlock source yet (the Aegis precedent),
	// 95 → 96.
	// + Onward, its cooldown half (same chunk, D8), id 72: the same haste as a
	// one-shot shout, on speed_burst's newly ally-capable delivery. SKILL cheat
	// only, 96 → 97.
	// + the three kitchen-sink limit-test skills (2026-08-18), SKILL cheat
	// only, no unlock source EVER - test rigs, not content: OmniAura id 73
	// (every aura-path type at once), OmniPassive id 74 (the full passive
	// fold), OmniStrike id 75 (every precondition-free cooldown type),
	// 97 → 100.
	// + the portal pair, SKILL cheat only, no unlock source yet (D10, the
	// FireVulnerability convention): OpenPortal id 147 (plan-portal-spells.md
	// C1, 2026-08-18) spawns a doorway beside its caster leading to the
	// caster's bound fire, 100 → 101; PullThrough id 148 (C2) places the same
	// doorway AT that fire, leading back to wherever the caster now stands,
	// 101 → 102. Both maxLevel 1 - a binary utility has nothing to scale.
	// + the projectile prototype's three (docs/plan-prototype-projectile.md P1,
	// 2026-08-19), 102 → 105: BombBurst id 149, which is the thrown bomb's OWN
	// detonation and therefore a mob-loadout skill (api/skills/mobs/), plus the
	// two player throws ThrowMine id 150 and ThrowBomb id 151 - the same
	// `projectile` effect authored twice, differing only in the TTL that makes
	// one a waiting mine and the other a timed bang (D5). All three are SKILL
	// cheat only and stay that way for as long as the prototype is unmerged.
	// + SummonSpider (2026-09-12), id 152: a `spawn` cooldown of the wild
	// `Spider`, and the PO's first spell authored end to end in the content
	// editor's Skills tab, at the C4 look. SKILL cheat only, no unlock source.
	// It stood where it spawned, because the permission to follow a caster
	// lived on the MOB's role and a wild species had none. Retired
	// 2026-09-13 by docs/archive/plan-summon-follows.md: the SPELL's
	// `follows` key carries it now, and the PO ticked it on this very
	// skill during the walk. 105 → 106.
	// + the SEVEN restored files (plan-content-editor.md §B12 C5, 2026-09-18):
	// the registry lock was cut for the rule "ids are forever, so nothing is
	// ever deleted", and every skill file ever deleted comes back under it -
	// Wild id 3, Recall id 28 and the five mob-only skills ids 101-105.
	// 106 → 113.
	// + LightningStrike (plan-skill-vfx.md C2a, 2026-09-19), id 76: an active
	// aura that hits the nearest three inside a Long-Range Strike ring for
	// well under half its damage per hit, and the first content the `beam`
	// kind's chain + flash visuals are authored against. SKILL cheat only, no
	// unlock source, until the PO places it. 113 → 114 (76 player + 38 mob).
	// + TWO more of the same shape (plan-skill-vfx.md C2b, §12d.1, 2026-09-20),
	// the content C2b's three new kinds are authored against: WhirlingAxes id
	// 77, a cooldown on Shockwave's numbers whose two axes orbit the caster for
	// the length of the flourish, and Firebolt id 78, an active aura on
	// Long-Range Strike's numbers retagged to fire so a projectile has an
	// element to take its colour from. Both SKILL cheat only, no unlock source,
	// until the PO places them. 114 → 116 (78 player + 38 mob).
	// 116 → 117 with AlphaBoarGore (the alpha boar's gore, 2026-09-22).
	// 117 → 118 with RatBite (the GiantRat's bite, 2026-09-23), 78 player + 40 mob.
	// + OverchargeAura (plan-aura-drawbacks.md C1, 2026-09-27), id 79: a paid
	// damage aura carrying one while-active drawback of each bounded stat, the
	// rig the fold's in-game check switches on and off. SKILL cheat only, no
	// unlock source. 118 → 119 (79 player + 40 mob).
	// + SpinWeb id 155 and SpiderWebAura id 156 (plan-aura-drawbacks.md C2),
	// two mob skills: the giant spider's web-spinning cooldown and the slow
	// aura the spawned web carries. 119 → 121 (79 player + 42 mob).
	// + EntanglingRoots id 157 (docs/plan-grandfather-knot.md), a player
	// cooldown taught only on Grandfather Knot's turn-in row. 121 → 122
	// (80 player + 42 mob).
	// + Bulwark id 158 and Demoralize id 159 (plan-effect-types-round-2.md
	// C1), the stat_aura and instant_stat examples; SKILL cheat only, no
	// unlock source. 122 → 124 (82 player + 42 mob).
	// + Charge id 160 (plan-effect-types-round-2.md C3), the charge example;
	// SKILL cheat only. 124 → 125 (83 player + 42 mob).
	// + Thorns id 161 (plan-effect-types-round-2.md C2), the thorns-on-an-ally
	// example; SKILL cheat only. 125 → 126 (84 player + 42 mob).
	// + NaturesSwiftness id 162 (plan-effect-types-round-2.md C4), the empower
	// example; SKILL cheat only. 126 → 127 (85 player + 42 mob).
	// + BurstingTotem id 165 (player, SKILL cheat only) and the mob skills
	// TotemBurst 163 + BroodSplit 164 (plan-effect-types-round-2.md C7, the
	// death-trigger examples). 127 → 130 (86 player + 44 mob).
	// + Terrify id 166 (player, SKILL cheat only) and the mob skill
	// BroodScreech 167 (plan-effect-types-round-2.md C5, the fear examples).
	// 130 → 132 (87 player + 45 mob).
	// + Vanish id 168 (plan-effect-types-round-2.md C6, the stealth example;
	// SKILL cheat only). 132 → 133 (88 player + 45 mob).
	// + the Ashen Fields fire pair's mob skills FirelordAura 169,
	// FireStirerAura 170 and FireStirerKindle 171. 133 -> 136 (88 player + 48 mob).
	// + ShortSpear 172 and SpearThrow 173, Henrik's two taught spear skills.
	// 136 -> 138 (90 player + 48 mob).
	// 139 -> 142: + FenTonic, BogSickness, WispGlow (content-zone-7-swamp.md 6b).
	// 143 -> 149: + the six campfire traits 179-184 (plan-campfire-traits CT1).
	// 149 -> 150: + WispPowder 185, the first character entry (plan-character-entries CE1).
	// 150 -> 152: + CallTheFlock 186 (Hans's back-to-the-pen reward) and its
	// summons' mob kit SheepHeadbutt 187.
	assert.Len(t, r.All(), 152)

	for _, name := range []string{"WolfBite", "CompanionAura", "SummonCompanion"} {
		_, err := r.GetByName(name)
		assert.NoError(t, err, name)
	}

	damage, err := r.GetByName("Damage")
	require.NoError(t, err)
	assert.Equal(t, SkillID(1), damage.ID)

	heal, err := r.GetByName("Heal")
	require.NoError(t, err)
	assert.Equal(t, SkillID(2), heal.ID)
}

// TestRegistry_CollectsEveryBrokenFile pins the per-file collection the spell
// builder's -validate seam needs (plan-content-editor.md §B5 C2, PO ruling
// 2026-09-11): the walk used to return on the first bad file, so an author
// fixing one typo learned about the next one only on the next run. Every
// broken file is now reported in one pass.
func TestRegistry_CollectsEveryBrokenFile(t *testing.T) {
	fsys := fstest.MapFS{
		"damage.json":     {Data: damageAuraJSON},
		"broken-one.json": {Data: []byte(`{invalid`)},
		"broken-two.json": {Data: []byte(`{"id": 77, "name": "Nope", "category": "active_aura", "maxLevel": 1, "effects": [{"type": "damage_aura", "noSuchKey": true}]}`)},
	}
	_, err := RegistryFromFS(fsys, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "broken-one.json")
	assert.Contains(t, err.Error(), "broken-two.json")
}

// A file that failed to load must not be INSERTED, or continuing the walk would
// invent findings out of the first one. broken.json is walked first (MapFS
// sorts), claims damage.json's id AND name, and fails on an unknown effect key:
// if it were inserted anyway, damage.json would report a duplicate id that no
// author can act on. The only finding must be the broken file's own.
func TestRegistry_BrokenFileDoesNotPoisonDuplicateChecks(t *testing.T) {
	fsys := fstest.MapFS{
		"damage.json": {Data: damageAuraJSON},
		"broken.json": {Data: []byte(`{
  "id": 1,
  "name": "Damage",
  "category": "active_aura",
  "maxLevel": 1,
  "effects": [{"type": "damage_aura", "targetsMobs": true, "noSuchKeyAtAll": true}]
}`)},
	}
	_, err := RegistryFromFS(fsys, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "broken.json")
	assert.NotContains(t, err.Error(), "duplicate")
}
