package codec

import (
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/api/AuraApi"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
	flatbuffers "github.com/google/flatbuffers/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildInputBytes(addFields func(b *flatbuffers.Builder)) []byte {
	b := flatbuffers.NewBuilder(64)
	AuraApi.InputStart(b)
	addFields(b)
	offset := AuraApi.InputEnd(b)
	b.Finish(offset)
	return b.FinishedBytes()
}

func TestUnmarshalInput_ActiveAuraSlot_AbsentField(t *testing.T) {
	buf := buildInputBytes(func(b *flatbuffers.Builder) {
		AuraApi.InputAddTick(b, 1)
		// active_aura_slot not added — old client behaviour
	})
	fbInput := AuraApi.GetRootAsInput(buf, 0)
	result := unmarshalInput(fbInput)
	assert.Equal(t, -1, result.ActiveAuraSlot)
}

func TestUnmarshalInput_ActiveAuraSlot_SlotTwo(t *testing.T) {
	buf := buildInputBytes(func(b *flatbuffers.Builder) {
		AuraApi.InputAddTick(b, 1)
		AuraApi.InputAddActiveAuraSlot(b, int8(2))
	})
	fbInput := AuraApi.GetRootAsInput(buf, 0)
	result := unmarshalInput(fbInput)
	assert.Equal(t, 2, result.ActiveAuraSlot)
}

func TestUnmarshalInput_ActiveAuraSlot_DeactivateSentinel(t *testing.T) {
	buf := buildInputBytes(func(b *flatbuffers.Builder) {
		AuraApi.InputAddTick(b, 1)
		AuraApi.InputAddActiveAuraSlot(b, int8(-2))
	})
	fbInput := AuraApi.GetRootAsInput(buf, 0)
	result := unmarshalInput(fbInput)
	// -2 is the explicit "deactivate" wire sentinel. It must survive as a value
	// distinct from the absent-field case (which yields -1 = no change); otherwise
	// the server cannot tell "no command" from "explicitly go to Nothing".
	assert.Equal(t, -2, result.ActiveAuraSlot)
}

func buildEquipClientMessage(skillID uint16, slot int8, unequip ...bool) []byte {
	b := flatbuffers.NewBuilder(64)
	AuraApi.EquipStart(b)
	AuraApi.EquipAddSkillId(b, skillID)
	AuraApi.EquipAddSlot(b, slot)
	if len(unequip) > 0 {
		AuraApi.EquipAddUnequip(b, unequip[0])
	}
	body := AuraApi.EquipEnd(b)

	AuraApi.ClientMessageStart(b)
	AuraApi.ClientMessageAddBodyType(b, AuraApi.ClientMessageBodyEquip)
	AuraApi.ClientMessageAddBody(b, body)
	root := AuraApi.ClientMessageEnd(b)
	b.Finish(root)
	return b.FinishedBytes()
}

func TestEquipMessageFlatbufferUnmarshal_RoundTrip(t *testing.T) {
	buf := buildEquipClientMessage(2, 1)
	msg := ClientMessageFlatbufferUnmarshal(buf)
	result := EquipMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, skills.SkillID(2), result.SkillID)
	assert.Equal(t, 1, result.Slot)
	assert.False(t, result.Unequip, "an old client's equip never unslots")
}

// plan-playtest-round-2 R36: the unslot flag survives the wire.
func TestEquipMessageFlatbufferUnmarshal_Unequip(t *testing.T) {
	buf := buildEquipClientMessage(46, 2, true)
	msg := ClientMessageFlatbufferUnmarshal(buf)
	result := EquipMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, skills.SkillID(46), result.SkillID)
	assert.Equal(t, 2, result.Slot)
	assert.True(t, result.Unequip)
}

func TestEquipMessageFlatbufferUnmarshal_SlotZero(t *testing.T) {
	buf := buildEquipClientMessage(1, 0)
	msg := ClientMessageFlatbufferUnmarshal(buf)
	result := EquipMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, skills.SkillID(1), result.SkillID)
	assert.Equal(t, 0, result.Slot)
}

func buildJoinClientMessage(name, token string) []byte {
	b := flatbuffers.NewBuilder(64)
	nameOffset := b.CreateString(name)
	var tokenOffset flatbuffers.UOffsetT
	if token != "" {
		tokenOffset = b.CreateString(token)
	}
	AuraApi.JoinStart(b)
	AuraApi.JoinAddPlayerName(b, nameOffset)
	if token != "" {
		AuraApi.JoinAddReconnectToken(b, tokenOffset)
	}
	body := AuraApi.JoinEnd(b)

	AuraApi.ClientMessageStart(b)
	AuraApi.ClientMessageAddBodyType(b, AuraApi.ClientMessageBodyJoin)
	AuraApi.ClientMessageAddBody(b, body)
	root := AuraApi.ClientMessageEnd(b)
	b.Finish(root)
	return b.FinishedBytes()
}

func TestJoinMessageFlatbufferUnmarshal_WithReconnectToken(t *testing.T) {
	buf := buildJoinClientMessage("Momo", "tok-123")
	msg := ClientMessageFlatbufferUnmarshal(buf)
	result := JoinMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, "Momo", result.PlayerName)
	assert.Equal(t, "tok-123", result.ReconnectToken)
}

func TestJoinMessageFlatbufferUnmarshal_TokenAbsent_OldClient(t *testing.T) {
	buf := buildJoinClientMessage("Momo", "")
	msg := ClientMessageFlatbufferUnmarshal(buf)
	result := JoinMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, "Momo", result.PlayerName)
	assert.Equal(t, "", result.ReconnectToken)
}

// --- UseUtility (plan-downtime.md C1) -----------------------------------------

// The Go utility constants and the UtilityKind wire enum are two statements of
// one vocabulary; this is the cross-language pin (§3.11 discipline — the
// shared-constants precedent). A Go renumber would otherwise send the wrong
// utility with nothing failing on either side.
func TestUtilityKind_GoConstantsMatchTheWireEnum(t *testing.T) {
	assert.EqualValues(t, AuraApi.UtilityKindNone, skills.UtilityNone)
	assert.EqualValues(t, AuraApi.UtilityKindRecall, skills.UtilityRecall)
	assert.EqualValues(t, AuraApi.UtilityKindCamp, skills.UtilityCamp)
	// ⚑ Ascend is on the enum for the CAST BAR, not for the press path: the
	// client never sends it and the server drops it if it arrives. The pin is
	// here anyway, because the value still travels (GameState.cast_utility) and
	// a renumber would relabel somebody's ceremony.
	assert.EqualValues(t, AuraApi.UtilityKindAscend, skills.UtilityAscend)
}

func buildUseUtilityClientMessage(kind AuraApi.UtilityKind) []byte {
	b := flatbuffers.NewBuilder(64)
	AuraApi.UseUtilityStart(b)
	AuraApi.UseUtilityAddKind(b, kind)
	body := AuraApi.UseUtilityEnd(b)

	AuraApi.ClientMessageStart(b)
	AuraApi.ClientMessageAddBodyType(b, AuraApi.ClientMessageBodyUseUtility)
	AuraApi.ClientMessageAddBody(b, body)
	root := AuraApi.ClientMessageEnd(b)
	b.Finish(root)
	return b.FinishedBytes()
}

func TestUseUtilityMessageFlatbufferUnmarshal_RoundTrip(t *testing.T) {
	msg := ClientMessageFlatbufferUnmarshal(buildUseUtilityClientMessage(AuraApi.UtilityKindRecall))
	result := UseUtilityMessageFlatbufferUnmarshal(msg)
	require.NotNil(t, result)
	assert.Equal(t, skills.UtilityRecall, result.Kind)
}

// --- SelectAppearance (plan-appearance.md C4) ---------------------------------

func TestSelectAppearanceMessageFlatbufferUnmarshal_RoundTrip(t *testing.T) {
	b := flatbuffers.NewBuilder(64)
	AuraApi.SelectAppearanceStart(b)
	AuraApi.SelectAppearanceAddPortrait(b, 7)
	AuraApi.SelectAppearanceAddRing(b, 2)
	body := AuraApi.SelectAppearanceEnd(b)
	AuraApi.ClientMessageStart(b)
	AuraApi.ClientMessageAddBodyType(b, AuraApi.ClientMessageBodySelectAppearance)
	AuraApi.ClientMessageAddBody(b, body)
	b.Finish(AuraApi.ClientMessageEnd(b))

	result := SelectAppearanceMessageFlatbufferUnmarshal(ClientMessageFlatbufferUnmarshal(b.FinishedBytes()))
	require.NotNil(t, result)
	assert.Equal(t, uint16(7), result.Portrait)
	assert.Equal(t, uint16(2), result.Ring)
}

// --- Respec (round-7 item 8; camp flag plan-campfire-traits R21) ---------------

func buildRespecClientMessage(camp bool) []byte {
	b := flatbuffers.NewBuilder(64)
	AuraApi.RespecStart(b)
	if camp {
		AuraApi.RespecAddCamp(b, true)
	}
	body := AuraApi.RespecEnd(b)

	AuraApi.ClientMessageStart(b)
	AuraApi.ClientMessageAddBodyType(b, AuraApi.ClientMessageBodyRespec)
	AuraApi.ClientMessageAddBody(b, body)
	root := AuraApi.ClientMessageEnd(b)
	b.Finish(root)
	return b.FinishedBytes()
}

func TestRespecMessageFlatbufferUnmarshal_CampFlag(t *testing.T) {
	plain := RespecMessageFlatbufferUnmarshal(ClientMessageFlatbufferUnmarshal(buildRespecClientMessage(false)))
	require.NotNil(t, plain)
	assert.False(t, plain.Camp, "an absent flag is the ability reset, as every old client sends")

	camp := RespecMessageFlatbufferUnmarshal(ClientMessageFlatbufferUnmarshal(buildRespecClientMessage(true)))
	require.NotNil(t, camp)
	assert.True(t, camp.Camp)
}
