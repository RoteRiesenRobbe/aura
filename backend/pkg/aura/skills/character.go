package skills

import (
	"cmp"
	"fmt"
	"slices"
)

// Character entries (docs/plan-character-entries.md D1, D2): a skill of the
// `character` category is a permanent, slotless spellbook entry. Discovery IS
// its one level (maxLevel 1), so it costs no skill point and no respec can
// touch it; it is never equipped (equip refuses every category without slots)
// and in layer 1 carries no effects. It may carry one Capability: something the
// character can now do, asked by the game through HasCapability and never by
// the entry's name, so no Go code names a content skill.

// Capability is a closed set of things an entry can let a character do.
type Capability int

const (
	CapabilityNone Capability = iota
	// CapabilityFly opens campfire flight (D3): the Fly row and tryStartFlight.
	CapabilityFly
)

var capabilityMap = map[string]Capability{
	"fly": CapabilityFly,
}

var capabilityNames = reverseNames(capabilityMap)

func (c Capability) MarshalJSON() ([]byte, error) { return marshalEnum(capabilityNames, c) }

// ParseCapability resolves a capability name against the closed set, for a
// `capability` condition (D14). CapabilityNone is never a name.
func ParseCapability(name string) (Capability, bool) {
	c, ok := capabilityMap[name]
	return c, ok
}

// CapabilityNames lists the closed set, sorted, for an error message.
func CapabilityNames() []string {
	names := make([]string, 0, len(capabilityMap))
	for name := range capabilityMap {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// String is the authored name, for messages ("" for CapabilityNone).
func (c Capability) String() string { return capabilityNames[c] }

// IsCharacterEntry reports whether the skill is a character entry.
func (d *SkillDefinition) IsCharacterEntry() bool {
	return d != nil && d.Category == SkillCategoryCharacter
}

// parseCharacterEntry validates the category's rules and resolves the
// capability: only an entry may carry one, an unknown name is refused, and an
// entry is exactly level 1.
func parseCharacterEntry(capability string, category SkillCategory, maxLevel int) (Capability, error) {
	if category == SkillCategoryCharacter && maxLevel != 1 {
		return CapabilityNone, fmt.Errorf("a character entry has maxLevel 1, got %d", maxLevel)
	}
	if capability == "" {
		return CapabilityNone, nil
	}
	if category != SkillCategoryCharacter {
		return CapabilityNone, fmt.Errorf("capability is only legal on a character entry")
	}
	c, ok := capabilityMap[capability]
	if !ok {
		return CapabilityNone, fmt.Errorf("unknown capability %q", capability)
	}
	return c, nil
}

// HasCapability is true when any discovered entry carries c (D2). Several
// carriers are legal and add nothing. Walks the spellbook (a few dozen
// entries), so it is cheap enough for the per-tick conversation path.
func (sc *SkillComponent) HasCapability(defs Registry, c Capability) bool {
	if c == CapabilityNone {
		return false
	}
	for id, level := range sc.Spellbook {
		if level <= 0 {
			continue
		}
		if def, err := defs.Get(id); err == nil && def.Capability == c {
			return true
		}
	}
	return false
}

// CapabilityCarriers lists every skill carrying c, lowest id first: what a
// locked row names as the entry it is about, and what a content test reads to
// prove no capability is left without a way to earn it.
func CapabilityCarriers(defs interface{ All() []*SkillDefinition }, c Capability) []*SkillDefinition {
	if c == CapabilityNone {
		return nil
	}
	var out []*SkillDefinition
	for _, def := range defs.All() {
		if def.Capability == c {
			out = append(out, def)
		}
	}
	slices.SortFunc(out, func(a, b *SkillDefinition) int { return cmp.Compare(a.ID, b.ID) })
	return out
}
