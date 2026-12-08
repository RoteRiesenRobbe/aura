import {describe, expect, it} from 'vitest';
import {readdirSync, readFileSync, statSync} from 'fs';
import {join, relative} from 'path';

// plan-playtest-round-2.md R5 (F61): the game asks nothing when the page is
// left. The old leave-page confirm also fired on the game's OWN reloads (after
// an ascension, a language switch, account settings); answering "Stay" left the
// player on character select behind a closed socket, locked out until a manual
// reload. Characters are saved server-side, so a closed tab loses nothing.
//
// A source scan rather than a Game boot: the handler was installed deep in
// Game.setup, which jsdom cannot run, and any file could bring it back.

const SRC = join(__dirname, '../../..');

function sources(dir: string): string[] {
    return readdirSync(dir).flatMap((name) => {
        const path = join(dir, name);
        if (statSync(path).isDirectory()) {
            return sources(path);
        }
        return /\.ts$/.test(name) && !/\.test\.ts$/.test(name) ? [path] : [];
    });
}

describe('leaving the page (R5)', () => {
    it('installs no beforeunload handler anywhere in the client', () => {
        const offenders = sources(SRC)
            .filter((path) => /beforeunload/i.test(readFileSync(path, 'utf-8')))
            .map((path) => relative(SRC, path));
        expect(offenders).toEqual([]);
    });
});
