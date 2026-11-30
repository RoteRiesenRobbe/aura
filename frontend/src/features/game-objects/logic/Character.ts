import {GameObject, readTokenOffset, writeTokenOffset} from './_GameObject';
import {createTokenSlots} from './TokenSlots';
import {Medallion} from './Medallion';
import {BasicConfig as Constants} from '../../../client-data/BasicConfig';
import {isDefined} from '../../common/logic/Utils';
import * as Preloading from '../../core/logic/Preloading';
import {GraphicsConfig} from '../../../client-data/Graphics';
import {meter2px} from "../../../client-data/BasicConfig";
import * as SkillFx from '../../skill-fx/logic/SkillFx';
import {AscensionChannelFx} from './AscensionChannelFx';
import {LevelUpBurstFx} from './LevelUpBurstFx';
import {levelRose} from './LevelUpBurstMath';
import {StatusEffect} from './StatusEffect';
import {IGame} from '../../core/logic/IGame';
import {
    CharacterMoved,
    GameSetupEvent,
    ISubscriptionToken,
    PlayerMoved,
    PrerenderEvent,
} from '../../core/logic/Events';
import {ICharacterLike} from './ICharacter';
import {createNamedContainer} from '../../pixi-js/logic/CustomData';
import {Container, Graphics, Sprite, Text, Texture} from 'pixi.js';
import * as TextDisplay from '../../../client-data/TextDisplay';
import {ISvgContainer} from '../../core/logic/ISvgContainer';
import {IMiniMapRendered, Layer} from '../../map/logic/MiniMapInterfaces';
import {AuraRingStack} from './AuraRings';
import {OverheadHealthBar} from './OverheadHealthBar';
import {indicatorBand, tokenState} from './TokenState';
import {characterBarAnchorY, characterNameY, levelNumberOffset} from './PlateAnchors';
import type {AuraDisplay, CharacterLook, LevelDisplay, OverheadVitals, TokenStateDisplay} from './WireSetters';
import {BeatDetector} from './AuraBeat';

let Game: IGame = null;
GameSetupEvent.subscribe((game: IGame) => {
    Game = game;
});

export class Character extends GameObject
    implements ICharacterLike, IMiniMapRendered, OverheadVitals, TokenStateDisplay, AuraDisplay, LevelDisplay, CharacterLook {
    static avatar: ISvgContainer = {svg: undefined};
    /**
     * Portrait rule (triage item 16): avatars never rotate, so the held facing
     * is zero.
     *
     * ⚑ It was `Math.PI / 2`, and that value was applied TWICE — once as the
     * constructor's `rotation` (rotating the sprite inside `actualShape`) and
     * again by setRotation (rotating `actualShape` itself). The two summed to
     * 180°, and the old placeholder `player.svg` was drawn upside-down to
     * cancel it out, which hid the bug until the first correctly-drawn
     * portrait landed. Keep this at 0; art is authored upright.
     */
    static readonly PORTRAIT_ROTATION = 0;


    name: string;
    nameElement: Text;
    levelElement: Text;
    isPlayerCharacter: boolean;
    movementSpeed: number;

    actualShape: Container;
    // The portrait and the medallion frame as ONE node, the only thing a
    // lunge moves (plan-natural-weapons.md §3.2, D9). Assigned in initShape,
    // so declared WITHOUT an initializer (an `= null` would overwrite it).
    // aboveArt likewise (createTokenSlots, plan-appearance.md C0a).
    private token: Container;
    private aboveArt: Container;
    // The medallion (plan-appearance.md C2b, D37), the one every token wears;
    // it draws the worn look too (C6). Set in initShape, so declared WITHOUT
    // an initializer, like token.
    private medallion: Medallion;
    // The last applied_effects mask shown (setAppliedEffects). Never touched
    // by initShape, so the initializer is safe.
    private appliedMask = 0;
    private auraRings: AuraRingStack;
    // The overhead health/shield bar (shared component since
    // plan-code-health.md C5). Created in initHealthBar (constructor body),
    // so an initializer here is safe — unlike fields assigned in initShape.
    private overheadBar: OverheadHealthBar = null;
    // The ascension ceremony's channel effect — see setChannellingAscension.
    // Built on demand and dropped again, unlike the two above: it exists for
    // ten seconds once in a character's life.
    private ascensionFx: AscensionChannelFx = null;
    // The level-up burst (plan-vertical-slice.md PF6), built on the first rise.
    private levelUpFx: LevelUpBurstFx = null;
    // The last level the WIRE gave, null until the first one: that one only
    // seeds, so a player walking into view does not burst (levelRose).
    private wireLevel: number | null = null;
    // Beat inference for the N5 ring pulse — see setAuraTick.
    private readonly auraBeat = new BeatDetector();
    // Name + level + HP/shield bar live on this world-space plate in the
    // unfiltered namePlates overlay (not on `shape`), so they stay readable
    // under the night tint — the chat-bubble follow pattern (GameObject.say).
    private plate: Container = null;
    private plateSubToken: ISubscriptionToken = null;

    constructor(id: number, x: number, y: number, name: string, isPlayerCharacter: boolean) {
        super(id, Game.layers.characters, x, y, GraphicsConfig.character.size, Character.PORTRAIT_ROTATION, Character.avatar.svg);
        this.name = name;
        this.isPlayerCharacter = isPlayerCharacter;
        this.movementSpeed = Constants.BASE_MOVEMENT_SPEED;
        this.isMovable = true;
        this.turnRate = 0;

        // Keep the fixed portrait facing; the wire heading is discarded.
        this.setRotation(Character.PORTRAIT_ROTATION);
        // No rings until the first server state arrives (aura_category drives them).
        this.setAuraCategories(0);

        this.plate = createNamedContainer('characterPlate');
        this.plate.position.copyFrom(this.shape.position);
        Game.layers.characterAdditions.namePlates.addChild(this.plate);
        this.plateSubToken = PrerenderEvent.subscribe(this.updatePlate, this);

        this.initHealthBar();
        this.createName();
        // ⚑ drawLevel, not setLevel: this placeholder must not seed wireLevel,
        // or the first real snapshot (level 12) would read as a level-up.
        this.drawLevel(1);
    }

    // Per-frame: glue the plate to the (interpolated) character position.
    // Runs after the movement interpolation — GameObject.setup subscribed
    // that before any Character exists. The plate mirrors the shape's alpha,
    // so a stealthed player's bar, name and level fade with it, as a Mob's
    // plate does (plan-entity-presentation.md R13).
    private updatePlate() {
        this.plate.position.copyFrom(this.shape.position);
        this.plate.alpha = this.shape.alpha;
        this.medallion.refresh();
    }

    setLook(portrait: number, ring: number) {
        this.medallion.setLook(portrait, ring);
    }

    initShape(svg: Texture, x: number, y: number, size: number, rotation: number) {
        const group = new Container();
        group.position.set(x, y);

        // The named slots (createTokenSlots, plan-appearance.md C0a): the token
        // (plan-natural-weapons.md §3.2, D9) holds the medallion, above the
        // aura rings in belowArt, which stay on the logical position.
        const portrait = super.initShape(svg, 0, 0, size, rotation) as Sprite;
        const slots = createTokenSlots(group, portrait);
        this.token = slots.token;
        this.actualShape = slots.actualShape;
        this.aboveArt = slots.aboveArt;

        this.auraRings = new AuraRingStack();
        slots.belowArt.addChild(this.auraRings.container);

        // The worn ring and portrait follow on the first frame (Medallion.refresh).
        this.medallion = Medallion.forPlayer(slots, portrait, size);

        return group;
    }

    override setBodyOffset(x: number, y: number): void {
        writeTokenOffset(this.token, x, y);
    }

    override bodyOffset(): { x: number, y: number } {
        return readTokenOffset(this.token);
    }

    createStatusEffects() {
        if (this.isPlayerCharacter) {
            super.createStatusEffects();
        }

        return {
            Damaged: StatusEffect.forDamaged(this.actualShape),
        };
    }

    getRotationShape() {
        return this.actualShape;
    }

    setRotation(rotation: number) {
        // Portrait rule (triage item 16): avatars are portraits and never
        // rotate — the local player included, per PO ruling.
        super.setRotation(Character.PORTRAIT_ROTATION);
    }

    createName() {
        if (!this.name) {
            return;
        }

        if (isDefined(this.nameElement)) {
            this.nameElement.text = this.name;
            return;
        }

        // The NPC plate's size and stroke (Mobs.ts), not TextDisplay's 30 px
        // default: a player is a similar-sized token (VS-P F9, PF3).
        const text = new Text({
            text: this.name,
            style: TextDisplay.style({
                fill: 'white',
                stroke: {color: '#000000', width: 3},
                fontSize: 16,
                fontWeight: '700',
            }),
        });
        text.anchor.set(0.5, 0.5);
        this.plate.addChild(text);
        // Clear of the state indicators' band, 12 o'clock (plan-entity-presentation.md D8).
        text.position.set(0, characterNameY(this.size, indicatorBand(this.size), text.height / 2));
        this.nameElement = text;
    }

    /**
     * The wire's level, every snapshot, from EntityManager (others) and
     * Player (own). Answers whether this value raised the level, and if so
     * plays the burst (plan-vertical-slice.md PF6): calling it twice with the
     * same value cannot burst twice.
     */
    setLevel(level: number): boolean {
        if (!isDefined(level) || level < 1) {
            level = 1;
        }
        const rose = levelRose(this.wireLevel, level);
        this.wireLevel = level;
        if (rose) {
            if (this.levelUpFx === null) {
                this.levelUpFx = new LevelUpBurstFx(this.aboveArt);
            }
            this.levelUpFx.play(this.size);
        }
        this.drawLevel(level);
        return rose;
    }

    private drawLevel(level: number) {
        if (!isDefined(this.levelElement)) {
            const text = new Text({
                text: String(level),
                style: TextDisplay.style({
                    fill: '#E9D5FF',
                    stroke: {color: '#2E1065', width: 3},
                    fontSize: 20,
                    fontWeight: '700',
                }),
            });
            text.anchor.set(0.5, 0.5);
            this.plate.addChild(text);
            this.levelElement = text;
            this.placeLevel();
            return;
        }

        const text = String(level);
        if (this.levelElement.text !== text) {
            this.levelElement.text = text;
            this.placeLevel();
        }
    }

    // Lower right of the token, clear of the state indicators' band: it used
    // to sit on the ring at 135°, the charm slot (plan-entity-presentation.md
    // D8). Re-placed when the text changes, since a second digit widens it.
    private placeLevel() {
        const text = this.levelElement;
        const {x, y} = levelNumberOffset(this.size, indicatorBand(this.size), text.width / 2, text.height / 2);
        text.position.set(x, y);
    }

    setHealth(health: number, maxHealth: number) {
        this.overheadBar.setHealth(health, maxHealth);
    }

    setShield(shieldHp: number, maxHealth: number) {
        this.overheadBar.setShield(shieldHp, maxHealth);
    }

    // setAppliedEffects shows the wire applied_effects bitmask, the kinds
    // currently applied TO this character, through the state table
    // (plan-entity-presentation.md D1): their indicators on the medallion,
    // and stealth as the whole entity's alpha (R3), which the plate mirrors
    // (R13). The own player feeds this too (Player.ts, R8, D7): its token
    // shows the types, the buff tray the spells.
    setAppliedEffects(mask: number) {
        if (mask === this.appliedMask) {
            return;
        }
        this.appliedMask = mask;
        const state = tokenState(mask, false);
        this.shape.alpha = state.alpha;
        this.medallion.setState(state);
    }

    /**
     * Lifts this character onto the flyers layer for the duration of a flight,
     * and puts it back on landing (plan-flight-paths.md C3, PO pass
     * 2026-08-05: *"the player renders under props while flying"*).
     *
     * ⚑ It moves `this.layer` too, not just the child. `show()`/`hide()` add
     * and remove `shape` from whatever `layer` names, so reparenting the sprite
     * alone would leave `hide()` calling removeChild on a container that no
     * longer holds it — a silent no-op that strands a visible sprite in the
     * world after the entity is gone.
     *
     * Idempotent, and called every tick from the flight fan-out rather than on
     * an edge: a character that left and re-entered the viewport mid-flight is
     * a fresh object on the default layer, exactly like the interact badge's
     * re-apply.
     */
    setFlying(flying: boolean) {
        const target = flying ? Game.layers.flyers : Game.layers.characters;
        if (this.layer === target) {
            return;
        }
        this.layer = target;
        // Only re-add what was already on screen — an object mid-`hide()`
        // must not be resurrected by a flight state change.
        if (this.shape.parent !== null) {
            target.addChild(this.shape);
        }
    }

    // setAuraCategories drives the ring colours from the server-authoritative
    // Character.aura_category bitmask (triage item 7). 0 = no aura → no rings.
    // This replaced a hardcoded skill-ID switch: the categories are resolved
    // from the skill's effects backend-side, so new auras need no client change.
    setAuraCategories(mask: number) {
        this.auraRings.setCategories(mask);
    }

    setAuraRadius(radiusPx: number) {
        // `auraRadius` from the backend is already serialized in pixel units.
        this.auraRings.setRadius(radiusPx);
        SkillFx.setGlowRadius(this, radiusPx);
    }

    // setAuraTick drives the wind-up glow from the wire aura_tick_interval /
    // aura_tick_phase fields (skill-vocab chunk 6; since plan-skill-vfx.md C2a
    // the glow is drawn by SkillFx on its own layer rather than by an indicator
    // hanging off this shape), and since N5 the ring pulse: the beat is
    // inferred from the phase wrap,
    // guarded against the switch-reset stutter by keying the stream on the
    // active skill id (BeatDetector). Returns whether a beat landed so the
    // own player can drive the HUD metronome without game-objects importing
    // the HUD.
    setAuraTick(interval: number, phase: number, activeSkillId: number = 0): boolean {
        SkillFx.setGlowTick(this, interval, phase);
        // The ambient half of the same fan-out (plan-skill-vfx.md C2b): the
        // active aura's `on: ambient` layers. Fed off the skill id rather than
        // the interval, because the wire already sends 0 for "no aura is
        // running" (codec ActiveSkillID) and a light aura ticks at no cadence.
        SkillFx.setAmbient(this, activeSkillId, this.isPlayerCharacter);
        const landed = this.auraBeat.observe(activeSkillId, interval, phase);
        this.auraRings.beat(landed);
        return landed;
    }

    /**
     * The ascension ceremony's channel effect (plan-ascension.md follow-up ②),
     * driven from the same snapshot fan-out that feeds the cast bar.
     *
     * ⚑ Built only once a ceremony actually starts, and torn down at both of
     * its endings (completed, or walked away from). The early return is what
     * keeps this free on the ~every tick of ~every session where nobody is
     * ascending: no object, no ticker callback, nothing added to the scene.
     */
    setChannellingAscension(active: boolean, progress: number) {
        if (!active && this.ascensionFx === null) {
            return;
        }
        this.ensureAscensionFx().update(active, progress, this.size);
    }

    private ensureAscensionFx(): AscensionChannelFx {
        if (this.ascensionFx === null) {
            this.ascensionFx = new AscensionChannelFx(this.aboveArt);
        }
        return this.ascensionFx;
    }

    createMinimapIcon() {
        const miniMapCfg = GraphicsConfig.miniMap.icons.character;
        return new Graphics()
            .circle(0, 0, this.size * miniMapCfg.sizeFactor)
            .fill({color: miniMapCfg.color, alpha: miniMapCfg.alpha});
    }

    get miniMapLayer(): Layer {
        return Layer.CHARACTER;
    }

    private initHealthBar() {
        // Below the avatar (positive y is down); item-11 VFX pass moved the
        // overhead bar under. The HUD health bar (bottom-right) is separate.
        // On the plate, the bar stays readable under the night tint (unlike
        // the mob bar, which deliberately rides `shape`). Clear of the state
        // indicators' band (plan-entity-presentation.md D8).
        this.overheadBar = new OverheadHealthBar(this.size, characterBarAnchorY(this.size, indicatorBand(this.size)));
        this.plate.addChild(this.overheadBar.container);
    }

    // hide() is terminal for a Character (viewport removal / death both build
    // a fresh instance on return) — release the overlay plate with it.
    override hide() {
        // A body parked mid-jab must not outlive the entity (§3.2 reset paths).
        this.setBodyOffset(0, 0);
        super.hide();
        if (this.plateSubToken !== null) {
            this.plateSubToken.unsubscribe();
            this.plateSubToken = null;
        }
        if (this.plate !== null) {
            this.plate.parent?.removeChild(this.plate);
            this.plate.destroy({children: true});
            this.plate = null;
        }
    }

    override onMove(): void {
        if (this.isPlayerCharacter) {
            PlayerMoved.trigger(this.getPosition());
        } else {
            CharacterMoved.trigger(this.getPosition());
        }
    }
}

// noinspection JSIgnoredPromiseFromCall
Preloading.registerGameObjectSVG(Character.avatar,
    {file: GraphicsConfig.character.file, packIcon: GraphicsConfig.character.packIcon}, GraphicsConfig.character.size);

