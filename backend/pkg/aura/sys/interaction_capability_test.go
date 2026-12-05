package sys

// plan-character-entries CE5 (D13, D14): the `capability` condition at
// evaluation, and a capability-gated ascension entry (L16). The Fly row's own
// pins live in interaction_campfire_test.go and are this chunk's refactor net.

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/ascension"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// capabilityGate is a resolved `capability: fly` gate, carrier WispPowder.
func capabilityGate() mobs.Gate {
	return mobs.Gate{Conditions: []mobs.InteractionCondition{
		{Kind: mobs.ConditionCapability, Capability: skills.CapabilityFly, Skill: wispPowder.Name, SkillID: wispPowder.ID},
	}}
}

func TestConditionsPass_CapabilityHoldsOnlyForAHolder(t *testing.T) {
	assert.False(t, conditionsPass(capabilityGate(), newLearner(30)), "no entry, no pass")
	assert.True(t, conditionsPass(capabilityGate(), newFlier(1)), "the entry is the whole question, level aside")
}

// An unresolved carrier fails closed, the kills_this_life rule.
func TestConditionsPass_CapabilityFailsClosedWhenUnresolved(t *testing.T) {
	gate := capabilityGate()
	gate.Conditions[0].SkillID = 0
	assert.False(t, conditionsPass(gate, newFlier(1)))
}

// Under `any` it is one condition among others, like every kind.
func TestConditionsPass_CapabilityUnderAny(t *testing.T) {
	gate := mobs.Gate{Mode: mobs.ConditionModeAny, Conditions: []mobs.InteractionCondition{
		{Kind: mobs.ConditionMinLevel, Value: 20},
		capabilityGate().Conditions[0],
	}}
	assert.False(t, conditionsPass(gate, newLearner(5)), "neither holds")
	assert.True(t, conditionsPass(gate, newFlier(5)), "the capability alone opens it")
	assert.True(t, conditionsPass(gate, newLearner(20)), "the level alone opens it")
}

// R22: the carrier's skill_level reason, value 1, and Have answers the
// capability (not the carrier's own level, which is 0 for someone holding a
// second carrier).
func TestLockReasons_CapabilityIsTheCarriersSkillLevel(t *testing.T) {
	got := lockReasons(capabilityGate(), newLearner(30))
	require.Len(t, got, 1)
	assert.Equal(t, model.LockReason{Kind: model.LockSkillLevel, Skill: uint16(wispPowder.ID), Value: 1, Have: 0}, got[0])

	got = lockReasons(capabilityGate(), newFlier(1))
	require.Len(t, got, 1)
	assert.Equal(t, uint32(1), got[0].Have)
}

// The English fallback (the client words the lock from the wire), naming the
// carrier.
func TestDescribeCondition_CapabilityNamesTheCarrier(t *testing.T) {
	assert.Equal(t, "learn Wisp Powder (0/1)", describeConditions(capabilityGate(), newLearner(30)))
	assert.Equal(t, "learn Wisp Powder (1/1)", describeConditions(capabilityGate(), newFlier(1)))
}

// L16: the ascension catalog shares the vocabulary, so a capability-gated
// reward is authorable. Driven through the catalog loader with a real skill
// registry: it resolves to the carrier, the row locks for a non-holder with
// the carrier's wall, opens for a holder, and a world with no carrier refuses
// the load. No shipped entry uses it (L16: not without a PO ruling).
func TestAscensionRows_ACapabilityGatedRewardParsesAndLocks(t *testing.T) {
	entry := `{"unlockKey": "RewardAura", "conditions": [{"kind": "capability", "capability": "fly"}]}`
	reward := `{"id": 120, "name": "RewardAura", "icon": "x", "category": "passive", "maxLevel": 1, "effects": [{"type": "stat_multiplier", "stat": "threat", "statBonus": 0.5}]}`
	carrier := `{"id": 185, "name": "WispPowder", "icon": "x", "category": "character", "maxLevel": 1, "capability": "fly", "effects": []}`

	reg, err := skills.RegistryFromFS(fstest.MapFS{"reward.json": {Data: []byte(reward)}, "carrier.json": {Data: []byte(carrier)}}, nil)
	require.NoError(t, err)
	catalog, err := ascension.CatalogFromFS(fstest.MapFS{"reward.json": {Data: []byte(entry)}}, reg, noGates{})
	require.NoError(t, err)
	require.Len(t, catalog.All(), 1)
	cond := catalog.All()[0].Gate.Conditions[0]
	require.Equal(t, mobs.ConditionCapability, cond.Kind)
	require.Equal(t, skills.SkillID(185), cond.SkillID, "resolved to the carrier at load")

	source := newAscensionRows(catalog)
	// Row 0 is the reward; the catalog appends its "no reward" row after it.
	locked := source.PresentRows(catalogNodeOffering("RewardAura"), newAscensionLearner(30))
	require.NotEmpty(t, locked)
	assert.True(t, locked[0].Locked)
	assert.Equal(t, []model.LockReason{{Kind: model.LockSkillLevel, Skill: 185, Value: 1}}, locked[0].Locks)

	flier := newAscensionLearner(30)
	flier.caps = []skills.Capability{skills.CapabilityFly}
	open := source.PresentRows(catalogNodeOffering("RewardAura"), flier)
	require.NotEmpty(t, open)
	assert.False(t, open[0].Locked)

	bare, err := skills.RegistryFromFS(fstest.MapFS{"reward.json": {Data: []byte(reward)}}, nil)
	require.NoError(t, err)
	_, err = ascension.CatalogFromFS(fstest.MapFS{"reward.json": {Data: []byte(entry)}}, bare, noGates{})
	require.Error(t, err, "a capability nobody can earn is a gate that never opens")
}

// noGates is a gate resolver with no species or quests; the capability gate
// needs neither.
type noGates struct{}

func (noGates) ResolveSpecies(string) (mobs.MobID, error) { return 0, assert.AnError }
func (noGates) CheckQuestStage(string, string) error      { return assert.AnError }
