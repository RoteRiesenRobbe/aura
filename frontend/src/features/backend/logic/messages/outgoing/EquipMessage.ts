import {AuraApi} from "../../AuraApi";
import {ClientMessage} from "./ClientMessage";

/**
 * Equip a discovered skill into a loadout slot, or with `unequip` empty the
 * slot when it holds that skill (passives only, plan-playtest-round-2 R36).
 */
export class EquipMessage extends ClientMessage {
    private readonly skillId: number;
    private readonly slot: number;
    private readonly unequip: boolean;

    constructor(skillId: number, slot: number, unequip = false) {
        super();
        this.skillId = skillId;
        this.slot = slot;
        this.unequip = unequip;
    }

    public send(): void {
        AuraApi.Equip.startEquip(this.builder);
        AuraApi.Equip.addSkillId(this.builder, this.skillId);
        AuraApi.Equip.addSlot(this.builder, this.slot);
        if (this.unequip) {
            AuraApi.Equip.addUnequip(this.builder, true);
        }
        let body = AuraApi.Equip.endEquip(this.builder);
        super.send(AuraApi.ClientMessageBody.Equip, body);
    }
}
