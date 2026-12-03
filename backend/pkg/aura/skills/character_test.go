package skills

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Character entries CE1 (docs/plan-character-entries.md D1, D2): a permanent,
// slotless spellbook entry of the `character` category, level 1 only, that may
// carry one capability.

func characterJSON(extra string) []byte {
	return []byte(`{"id": 910, "name": "CharTest", "category": "character", "maxLevel": 1` + extra + `, "effects": []}`)
}

func TestCharacterEntry_ParsesWithAndWithoutACapability(t *testing.T) {
	def, err := mapCampJSON(t, characterJSON(`, "capability": "fly"`))
	require.NoError(t, err)
	assert.Equal(t, SkillCategoryCharacter, def.Category)
	assert.Equal(t, CapabilityFly, def.Capability)
	assert.True(t, def.IsCharacterEntry())
	assert.False(t, def.IsCampTrait())

	def, err = mapCampJSON(t, characterJSON(``))
	require.NoError(t, err, "a capability is optional (D2)")
	assert.Equal(t, CapabilityNone, def.Capability)
}

func TestCharacterEntry_LoaderRefuses(t *testing.T) {
	cases := map[string][]byte{
		"maxLevel above 1 (D1)": []byte(`{"id": 910, "name": "CharTest", "category": "character", "maxLevel": 2, "effects": []}`),
		"unknown capability":    characterJSON(`, "capability": "teleport"`),
		"capability on a passive": []byte(`{"id": 910, "name": "CharTest", "category": "passive", "maxLevel": 5,
			"capability": "fly", "effects": []}`),
		"capability on a camp trait": []byte(`{"id": 910, "name": "CharTest", "category": "camp", "maxLevel": 5,
			"campTrait": {"kind": "heal", "perLevel": 1}, "capability": "fly", "effects": []}`),
		"an effect on an entry (layer 2 is not built, D9)": []byte(`{"id": 910, "name": "CharTest", "category": "character", "maxLevel": 1,
			"effects": [{"type": "stat_multiplier", "stat": "maxHealth", "statBonus": 0.1}]}`),
		"a campTrait block on an entry": []byte(`{"id": 910, "name": "CharTest", "category": "character", "maxLevel": 1,
			"campTrait": {"kind": "heal", "perLevel": 1}, "effects": []}`),
	}
	for name, data := range cases {
		_, err := mapCampJSON(t, data)
		assert.Error(t, err, name)
	}
}

// The catalog serves both by name, so the client can tell an entry apart.
func TestCharacterEntry_CategoryAndCapabilityMarshalByName(t *testing.T) {
	b, err := SkillCategoryCharacter.MarshalJSON()
	require.NoError(t, err)
	assert.Equal(t, `"character"`, string(b))
	b, err = CapabilityFly.MarshalJSON()
	require.NoError(t, err)
	assert.Equal(t, `"fly"`, string(b))
}

var (
	wispPowder = &SkillDefinition{ID: 911, Name: "WispPowder", Category: SkillCategoryCharacter, MaxLevel: 1,
		Capability: CapabilityFly}
	secondFlier = &SkillDefinition{ID: 912, Name: "SecondFlier", Category: SkillCategoryCharacter, MaxLevel: 1,
		Capability: CapabilityFly}
	plainEntry = &SkillDefinition{ID: 913, Name: "PlainEntry", Category: SkillCategoryCharacter, MaxLevel: 1}
)

func characterDefs() defRegistry {
	return defRegistry{testDef.ID: testDef, wispPowder.ID: wispPowder, secondFlier.ID: secondFlier,
		plainEntry.ID: plainEntry}
}

// D2: true when ANY discovered entry carries the capability; a second carrier
// is legal and adds nothing.
func TestHasCapability_ZeroOneAndTwoCarriers(t *testing.T) {
	sc := NewSkillComponent(true)
	sc.Discover(testDef.ID)
	sc.Discover(plainEntry.ID)
	assert.False(t, sc.HasCapability(characterDefs(), CapabilityFly), "no carrier, no capability")

	sc.Discover(wispPowder.ID)
	assert.True(t, sc.HasCapability(characterDefs(), CapabilityFly))

	sc.Discover(secondFlier.ID)
	assert.True(t, sc.HasCapability(characterDefs(), CapabilityFly), "two carriers are still one capability")

	assert.False(t, sc.HasCapability(characterDefs(), CapabilityNone), "None is never held")
}

// L2: respec never unlearns an entry, and an entry binds no skill point.
func TestCharacterEntry_RespecKeepsItAndItCostsNoPoint(t *testing.T) {
	sc := NewSkillComponent(true)
	sc.Discover(testDef.ID)
	require.True(t, sc.RaiseSkillLevel(testDef))
	sc.Discover(wispPowder.ID)

	assert.Equal(t, 1, sc.SpentPoints(characterDefs()), "the entry binds no point")
	assert.False(t, sc.RaiseSkillLevel(wispPowder), "level 1 is its cap: no point can be spent on it")
	assert.False(t, sc.LowerSkillLevel(wispPowder), "discovery level is never refundable")

	sc.ResetSkillLevels(characterDefs())
	assert.Equal(t, 1, sc.SkillLevel(wispPowder.ID), "reset all keeps the entry")
	assert.True(t, sc.HasCapability(characterDefs(), CapabilityFly))
}

// The loader resolves who carries a capability, lowest id first, so a row can
// name the entry it is about.
func TestCapabilityCarriers_SortedByID(t *testing.T) {
	reg := allRegistry{secondFlier, testDef, wispPowder, plainEntry}
	got := CapabilityCarriers(reg, CapabilityFly)
	require.Len(t, got, 2)
	assert.Equal(t, wispPowder.ID, got[0].ID)
	assert.Equal(t, secondFlier.ID, got[1].ID)
	assert.Empty(t, CapabilityCarriers(reg, CapabilityNone))
}

type allRegistry []*SkillDefinition

func (r allRegistry) Get(id SkillID) (*SkillDefinition, error) {
	for _, d := range r {
		if d.ID == id {
			return d, nil
		}
	}
	return nil, assert.AnError
}
func (r allRegistry) GetByName(string) (*SkillDefinition, error) { return nil, assert.AnError }
func (r allRegistry) All() []*SkillDefinition                    { return r }
