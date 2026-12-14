package equip

import (
	"log/slog"

	"github.com/EngoEngine/ecs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// equipEntity is the minimal surface EquipSystem requires from a player.
// model.PlayerEntity satisfies this interface at the call site in game.go.
type equipEntity interface {
	Basic() ecs.BasicEntity
	Name() string
	Client() model.Client
	InCombat() bool
	SkillComponent() *skills.SkillComponent
	AvailableSkillPoints() int
	// Campfire traits (plan-campfire-traits D5, R22): their own pool, and the
	// free floor a granted trait never drops below.
	AvailableCampPoints() int
	CampTraitFloor(id skills.SkillID) int
	// ApplyRecipeCascade discovers any combination recipes newly satisfied by a
	// skill-level raise (Phase 9).
	ApplyRecipeCascade()
}

// equipGame is the minimal surface EquipSystem requires from the game.
// model.Game satisfies this interface at the call site in game.go.
type equipGame interface {
	Skills() skills.Registry
}

type EquipSystem struct {
	players []equipEntity
	g       equipGame
}

func NewEquipSystem(g equipGame) *EquipSystem {
	return &EquipSystem{g: g}
}

func (*EquipSystem) New(w *ecs.World) {}

func (*EquipSystem) Priority() int { return 0 }

func (es *EquipSystem) Remove(e ecs.BasicEntity) {
	id := e.ID()
	for i, p := range es.players {
		if p.Basic().ID() == id {
			es.players = append(es.players[:i], es.players[i+1:]...)
			return
		}
	}
}

func (es *EquipSystem) AddPlayer(p equipEntity) {
	es.players = append(es.players, p)
}

func (es *EquipSystem) Update(dt float32) {
	for _, player := range es.players {
		es.handleEquip(player)
		es.handleSpendSkillPoint(player)
		es.handleRespec(player)
	}
}

// handleRespec resets the whole spellbook to level 1 (round-7 item 8): free —
// the per-level unspend below always was — but atomic, so a full rebuild is
// one click rather than a walk of every skill. Blocked in combat like equip:
// it is loadout surgery, and every equipped instance's level drops with it.
func (es *EquipSystem) handleRespec(player equipEntity) {
	msg := player.Client().NextRespec()
	if msg == nil {
		return
	}
	if msg.Camp {
		// The campfire section's own reset (R21). No combat lock: a trait only
		// changes the next camp placed (D6).
		player.SkillComponent().ResetCampTraits(es.g.Skills(), player.CampTraitFloor)
		slog.Info("respec: camp traits",
			slog.String("player", player.Name()),
			slog.Int("availableCampPoints", player.AvailableCampPoints()))
		return
	}
	if player.InCombat() {
		slog.Info("respec: rejected in combat",
			slog.String("player", player.Name()))
		return
	}
	player.SkillComponent().ResetSkillLevels(es.g.Skills())
	slog.Info("respec",
		slog.String("player", player.Name()),
		slog.Int("availablePoints", player.AvailableSkillPoints()))
}

func (es *EquipSystem) handleEquip(player equipEntity) {
	msg := player.Client().NextEquip()
	if msg == nil {
		return
	}

	// Loadout editing is an out-of-combat build activity: reject any equip
	// while the player is in combat. This closes the cooldown-refresh exploit
	// (re-slotting mints a fresh, ready EquippedSkill) without touching the
	// mid-fight lever — switching the active aura is a separate input path.
	if player.InCombat() {
		slog.Info("equip: rejected in combat",
			slog.String("player", player.Name()),
			slog.Any("skillID", msg.SkillID))
		return
	}

	// Registry lookup — verify the skill ID is known.
	def, err := es.g.Skills().Get(msg.SkillID)
	if err != nil {
		slog.Warn("equip: unknown skill",
			slog.String("player", player.Name()),
			slog.Any("skillID", msg.SkillID))
		return
	}

	// The skill's own category picks the slot array (decided: no category on
	// the wire). Bounds check per category — slot comes from the client; an
	// out-of-range value would panic the server via array access.
	var maxSlots int
	switch def.Category {
	case skills.SkillCategoryActiveAura:
		maxSlots = skills.MaxAuraSlots
	case skills.SkillCategoryPassive:
		maxSlots = skills.MaxPassiveSlots
	case skills.SkillCategoryCooldown:
		maxSlots = skills.MaxCooldownSlots
	default:
		slog.Warn("equip: category not equippable",
			slog.String("player", player.Name()),
			slog.String("skill", def.Name))
		return
	}
	if msg.Slot < 0 || msg.Slot >= maxSlots {
		slog.Warn("equip: slot out of range",
			slog.String("player", player.Name()),
			slog.Int("slot", msg.Slot),
			slog.Int("maxSlots", maxSlots))
		return
	}

	// Discovery validation — prevent equipping skills not yet earned.
	sc := player.SkillComponent()
	if !sc.HasDiscovered(msg.SkillID) {
		slog.Warn("equip: skill not discovered",
			slog.String("player", player.Name()),
			slog.String("skill", def.Name))
		return
	}

	// The unslot (plan-playtest-round-2 R28/R36): passives only, and only the
	// skill the client named, so a click on a slot that changed meanwhile
	// empties nothing. It never falls through into an equip.
	if msg.Unequip {
		if def.Category == skills.SkillCategoryPassive {
			if held := sc.PassiveSlots[msg.Slot]; held != nil && held.Def.ID == msg.SkillID {
				sc.UnequipPassive(msg.Slot)
				slog.Info("unequip",
					slog.String("player", player.Name()),
					slog.String("skill", def.Name),
					slog.Int("slot", msg.Slot))
			}
		}
		return
	}

	// Equip at the spellbook level — overwrite slot if occupied.
	level := sc.SkillLevel(msg.SkillID)
	switch def.Category {
	case skills.SkillCategoryActiveAura:
		// Swapping the active slot's aura keeps the slot active: UnequipAura
		// resets ActiveAuraSlot, so re-activate the slot for the new aura —
		// otherwise the player is left with no aura at all (ring/effect/light
		// silently off; invisible under a dark-area overlay).
		wasActive := sc.ActiveAuraSlot == msg.Slot
		sc.UnequipAura(msg.Slot)
		sc.EquipAura(msg.Slot, def, level)
		if wasActive {
			sc.SetActiveAura(msg.Slot)
		}
	case skills.SkillCategoryPassive:
		sc.EquipPassive(msg.Slot, def, level)
	case skills.SkillCategoryCooldown:
		sc.EquipCooldown(msg.Slot, def, level)
	}

	slog.Info("equip",
		slog.String("player", player.Name()),
		slog.String("skill", def.Name),
		slog.Int("slot", msg.Slot))
}

func (es *EquipSystem) handleSpendSkillPoint(player equipEntity) {
	msg := player.Client().NextSpendSkillPoint()
	if msg == nil {
		return
	}

	def, err := es.g.Skills().Get(msg.SkillID)
	if err != nil {
		slog.Warn("spend: unknown skill",
			slog.String("player", player.Name()),
			slog.Any("skillID", msg.SkillID))
		return
	}

	sc := player.SkillComponent()
	if def.IsCampTrait() {
		es.spendCampTrait(player, def, msg.Unspend)
		return
	}
	if msg.Unspend {
		// Free respec: refunding frees a point, so no availability check.
		if !sc.LowerSkillLevel(def) {
			slog.Warn("spend: cannot unspend",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("level", sc.SkillLevel(def.ID)))
			return
		}
	} else {
		// "Can you afford the NEXT level", not "do you have a point":
		// a level's cost is cap-relative now (D10), so the last level of a
		// 5-cap skill costs 3 and a player holding 2 points cannot buy it.
		cost := skills.PointCost(def.MaxLevel, sc.SkillLevel(def.ID)+1)
		if player.AvailableSkillPoints() < cost {
			slog.Warn("spend: not enough skill points",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("cost", cost),
				slog.Int("available", player.AvailableSkillPoints()))
			return
		}
		if !sc.RaiseSkillLevel(def) {
			slog.Warn("spend: cannot raise",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("level", sc.SkillLevel(def.ID)))
			return
		}
		// Only a level *raise* can newly satisfy a recipe; unspend never can.
		player.ApplyRecipeCascade()
	}

	slog.Info("spend",
		slog.String("player", player.Name()),
		slog.String("skill", def.Name),
		slog.Bool("unspend", msg.Unspend),
		slog.Int("newLevel", sc.SkillLevel(def.ID)))
}

// spendCampTrait buys or refunds one level of a campfire trait (plan-campfire-
// traits D5): a flat 1 point from the camp pool (R5), level 1 included, and a
// refund never below the trait's free floor (R22). No recipe cascade: a trait
// is never a recipe ingredient's reason to change (R23 keeps it off recipe
// results, and a raise is not a discovery).
func (es *EquipSystem) spendCampTrait(player equipEntity, def *skills.SkillDefinition, unspend bool) {
	sc := player.SkillComponent()
	if unspend {
		if !sc.LowerCampTrait(def, player.CampTraitFloor(def.ID)) {
			slog.Warn("spend: cannot unspend camp trait",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("level", sc.SkillLevel(def.ID)))
			return
		}
	} else {
		if player.AvailableCampPoints() < 1 {
			slog.Warn("spend: not enough campfire points",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("available", player.AvailableCampPoints()))
			return
		}
		if !sc.RaiseCampTrait(def) {
			slog.Warn("spend: cannot raise camp trait",
				slog.String("player", player.Name()),
				slog.String("skill", def.Name),
				slog.Int("level", sc.SkillLevel(def.ID)))
			return
		}
	}
	slog.Info("spend: camp trait",
		slog.String("player", player.Name()),
		slog.String("skill", def.Name),
		slog.Bool("unspend", unspend),
		slog.Int("newLevel", sc.SkillLevel(def.ID)))
}
