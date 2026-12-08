import {describe, expect, it} from 'vitest';
import {TexturePool} from 'pixi.js';
import {exemptPooledTexturesFromGc} from './PooledTextureGc';

// plan-playtest-round-2.md R9 (F29/F59): Pixi 8.4's texture GC also unloads
// POOLED textures (shared by Text and filters), which corrupted terrain blend
// masks. Pooled textures must never be collectable; everything else still is.
describe('pooled textures and the texture GC (R9)', () => {
    it('makes every texture the pool creates non-collectable', () => {
        exemptPooledTexturesFromGc();
        const texture = TexturePool.getOptimalTexture(64, 32, 1, false);
        expect(texture.source.autoGarbageCollect).toBe(false);
        TexturePool.returnTexture(texture);
    });

    it('is safe to install twice', () => {
        exemptPooledTexturesFromGc();
        exemptPooledTexturesFromGc();
        const texture = TexturePool.getOptimalTexture(128, 64, 1, true);
        expect(texture.source.autoGarbageCollect).toBe(false);
        TexturePool.returnTexture(texture);
    });
});
