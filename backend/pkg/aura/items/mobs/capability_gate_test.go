package mobs

// plan-character-entries CE5: the generic capability gates. D13 (a grant kind
// declares the capability it needs) and D14 (the `capability` condition).

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// D13: every kind answers, and only fly needs anything today. Iterates the
// parse table, so a new kind cannot skip the question.
func TestGrantKind_RequiredCapability(t *testing.T) {
	require.NotEmpty(t, grantKinds)
	for name, kind := range grantKinds {
		want := skills.CapabilityNone
		if kind == GrantFly {
			want = skills.CapabilityFly
		}
		assert.Equal(t, want, kind.RequiredCapability(), "grant kind %q", name)
	}
}

// D13: the carrier lives in its own field, so Skill means only "what
// teach_skill hands over" again (L14).
func TestMapMobDefinition_AFlyRowResolvesItsCarrierNotItsSkill(t *testing.T) {
	def, err := mapInteraction(t, `{"nodes": [{"id": "root", "lines": ["The fire crackles."],
	  "options": [{"text": "Fly", "grants": [{"kind": "fly", "line": "c"}]}]}]}`)
	require.NoError(t, err)
	g := def.Interaction.Nodes[0].Options[0].Grants[0]
	require.NotNil(t, g.Carrier)
	assert.Equal(t, "WispPowder", g.Carrier.Name)
	assert.Nil(t, g.Skill, "a fly row hands nothing over")
}

func TestMapMobDefinition_ATeachingRowHasNoCarrier(t *testing.T) {
	def, err := mapInteraction(t, `{"nodes": [{"id": "root", "lines": ["hi"],
	  "options": [{"grants": [{"kind": "teach_skill", "skill": "WispPowder", "line": "Here."}]}]}]}`)
	require.NoError(t, err)
	assert.Nil(t, def.Interaction.Nodes[0].Options[0].Grants[0].Carrier)
}

// --- D14: the `capability` condition ---

func TestParseCondition_CapabilityCarriesTheEnum(t *testing.T) {
	cond, err := ParseCondition(JSONCondition{Kind: "capability", Capability: "fly"})
	require.NoError(t, err)
	assert.Equal(t, ConditionCapability, cond.Kind)
	assert.Equal(t, skills.CapabilityFly, cond.Capability)
	assert.Zero(t, cond.SkillID, "the parse stage cannot resolve a carrier")
}

func TestParseCondition_RefusesABadCapability(t *testing.T) {
	for name, jc := range map[string]JSONCondition{
		"unknown name":      {Kind: "capability", Capability: "swim"},
		"missing name":      {Kind: "capability"},
		"an authored skill": {Kind: "capability", Capability: "fly", Skill: "WispPowder"},
		"an authored value": {Kind: "capability", Capability: "fly", Value: 1},
	} {
		_, err := ParseCondition(jc)
		assert.Error(t, err, name)
	}
	_, err := ParseCondition(JSONCondition{Kind: "capability", Capability: "swim"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "swim")
}

// A capability key on any other kind is authored text nothing reads.
func TestParseCondition_RefusesACapabilityOnAnotherKind(t *testing.T) {
	_, err := ParseCondition(JSONCondition{Kind: "minLevel", Value: 3, Capability: "fly"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "capability")
}

// carrierRegistry is a real registry holding two fly carriers and an aura, so
// "lowest id first" has something to choose between.
func carrierRegistry(t *testing.T, withCarriers bool) skills.Registry {
	t.Helper()
	fs := fstest.MapFS{"dodo-aura.json": {Data: testAuraSkillJSON}}
	if withCarriers {
		fs["late.json"] = &fstest.MapFile{Data: []byte(`{"id": 190, "name": "LateWings", "icon": "x", "category": "character", "maxLevel": 1, "capability": "fly", "effects": []}`)}
		fs["early.json"] = &fstest.MapFile{Data: []byte(`{"id": 185, "name": "WispPowder", "icon": "x", "category": "character", "maxLevel": 1, "capability": "fly", "effects": []}`)}
	}
	reg, err := skills.RegistryFromFS(fs, nil)
	require.NoError(t, err)
	return reg
}

func TestResolveSkillCondition_CapabilityResolvesTheLowestIdCarrier(t *testing.T) {
	cond, err := ParseCondition(JSONCondition{Kind: "capability", Capability: "fly"})
	require.NoError(t, err)
	require.NoError(t, ResolveSkillCondition(&cond, carrierRegistry(t, true)))
	assert.Equal(t, skills.SkillID(185), cond.SkillID)
	assert.Equal(t, "WispPowder", cond.Skill, "the carrier's name rides along for the fallback line")
}

// No carrier = a gate that never opens = a load failure, on every door.
func TestResolveSkillCondition_ACapabilityWithNoCarrierFailsTheLoad(t *testing.T) {
	cond, err := ParseCondition(JSONCondition{Kind: "capability", Capability: "fly"})
	require.NoError(t, err)
	err = ResolveSkillCondition(&cond, carrierRegistry(t, false))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fly")
}

// ResolveCondition is the door the ascension and appearance catalogs use: it
// must dispatch the new kind, or those gates stay unresolved and fail closed
// forever with no load error.
func TestResolveCondition_DispatchesCapability(t *testing.T) {
	cond, err := ParseCondition(JSONCondition{Kind: "capability", Capability: "fly"})
	require.NoError(t, err)
	require.NoError(t, ResolveCondition(&cond, carrierRegistry(t, true), nil))
	assert.Equal(t, skills.SkillID(185), cond.SkillID)

	cond, err = ParseCondition(JSONCondition{Kind: "capability", Capability: "fly"})
	require.NoError(t, err)
	assert.Error(t, ResolveCondition(&cond, carrierRegistry(t, false), nil))
}

// A dialogue node gate takes it too (parseGate), and refuses a world with no
// carrier.
func TestMapMobDefinition_ANodeMayGateOnACapability(t *testing.T) {
	def, err := mapInteraction(t, `{"nodes": [
	  {"id": "root", "lines": ["hi"], "options": [{"text": "Up?", "next": "sky"}]},
	  {"id": "sky", "lines": ["You fly too."], "conditions": [{"kind": "capability", "capability": "fly"}]}
	]}`)
	require.NoError(t, err)
	got := def.Interaction.Nodes[1].Gate.Conditions[0]
	assert.Equal(t, ConditionCapability, got.Kind)
	assert.Equal(t, skills.SkillID(185), got.SkillID)
}

// R22: the wall is the carrier's existing skill_level reason, value 1, so the
// client words it with no new wire field.
func TestLockReasonOf_CapabilityIsTheCarriersSkillLevel(t *testing.T) {
	r := LockReasonOf(InteractionCondition{Kind: ConditionCapability, Capability: skills.CapabilityFly, SkillID: 185})
	assert.Equal(t, LockReason{Kind: LockSkillLevel, Skill: 185, Value: 1}, r)
}
