import {TexturePool} from 'pixi.js';

/**
 * Pooled textures are never garbage-collected (plan-playtest-round-2.md R9,
 * F29/F59). Pixi 8.4 creates them collectable; the GC then unloads one a Text
 * held, the render-target cache keeps its framebuffer on the old GPU texture
 * while the source gets a new one, and a later terrain bake draws into one and
 * the blur samples the other: blend masks came out as stale text ("+88 XP"
 * burned into a pit). Pixi 8.7 made the same change upstream ("horrible weird
 * bugs"); drop this when the Pixi upgrade lands. Every other texture (ground
 * tiles, art, icons) stays collectable.
 *
 * Reproduced and checked with .claude/skills/verify/f29-pit-mask.mjs MODE=gc.
 */
let installed = false;

export function exemptPooledTexturesFromGc(): void {
    if (installed) {
        return;
    }
    installed = true;
    const create = TexturePool.createTexture.bind(TexturePool);
    TexturePool.createTexture = (...args: Parameters<typeof create>) => {
        const texture = create(...args);
        texture.source.autoGarbageCollect = false;
        return texture;
    };
}
