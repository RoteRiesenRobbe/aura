import {describe, expect, it} from 'vitest';
import {readdirSync, readFileSync} from 'node:fs';

// The prop aspect audit (plan-playtest-round-2.md RT2, R15; PT-1206 F52/F55).
// A prop's sprite is baked SQUARE and then squashed to its body's aspect
// (Preloading.registerGameObjectSVG, Props.ts SimpleProp.initShape). The art
// therefore only looks right when its own aspect equals the body's: a 4x3
// body needs a 4:3 viewBox (or PNG), a round body a square one. And a
// non-square SVG must author preserveAspectRatio="none", or Firefox
// letterboxes it inside the square bake and the squash flattens it twice.
// PropPlaceholder is drawn procedurally from the body, never from its sprite.

const PROPS_DIR = '../api/props';
const SPRITES_DIR = 'src/features/game-objects/assets/resources';
const TOLERANCE = 0.03;

interface PropDef {
    name: string;
    entityType: string;
    sprite: string;
    body: {radius?: number; width?: number; height?: number};
}

function bodyAspect(body: PropDef['body']): number {
    return body.width !== undefined && body.height !== undefined ? body.width / body.height : 1;
}

function spriteFacts(file: string): {aspect: number; stretches: boolean} {
    const path = `${SPRITES_DIR}/${file}`;
    if (file.endsWith('.png')) {
        const png = readFileSync(path);
        return {aspect: png.readUInt32BE(16) / png.readUInt32BE(20), stretches: true};
    }
    const tag = readFileSync(path, 'utf8').match(/<svg\b[^>]*>/)![0];
    const viewBox = tag.match(/viewBox="([^"]+)"/);
    const [w, h] = viewBox
        ? viewBox[1].trim().split(/[\s,]+/).slice(2).map(Number)
        : [Number(tag.match(/\swidth="([\d.]+)/)![1]), Number(tag.match(/\sheight="([\d.]+)/)![1])];
    return {aspect: w / h, stretches: tag.includes('preserveAspectRatio="none"')};
}

const defs: PropDef[] = readdirSync(PROPS_DIR)
    .filter(f => f.endsWith('.json'))
    .map(f => JSON.parse(readFileSync(`${PROPS_DIR}/${f}`, 'utf8')) as PropDef)
    .filter(d => d.entityType !== 'PropPlaceholder');

describe('prop sprite aspect (R15)', () => {
    it('reads some sprite-drawn props', () => {
        expect(defs.length).toBeGreaterThan(50);
    });

    it('draws every sprite at its own aspect', () => {
        const squished = defs
            .map(d => ({name: d.name, sprite: d.sprite, ratio: spriteFacts(d.sprite).aspect / bodyAspect(d.body)}))
            .filter(r => Math.abs(r.ratio - 1) > TOLERANCE)
            .map(r => `${r.name} (${r.sprite}): sprite/body aspect ${r.ratio.toFixed(2)}`);
        expect(squished).toEqual([]);
    });

    it('lets every non-square SVG stretch into the square bake', () => {
        const letterboxed = defs
            .filter(d => {
                const s = spriteFacts(d.sprite);
                return Math.abs(s.aspect - 1) > TOLERANCE && !s.stretches;
            })
            .map(d => `${d.name} (${d.sprite})`);
        expect(letterboxed).toEqual([]);
    });
});
