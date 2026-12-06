# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Status

<!-- HARD CAP: "Last completed" + at most TWO "Prior" entries, each with a ledger
     pointer; the whole section under ~12 KB, measured in BYTES. Rotate the oldest
     verbatim into docs/archive/status-history.md. Full ledgers: the plan-*.md
     banners. Sequence: roadmap.md "Execution order". Collapse rule: `chunk-wrap`. -->

### Recent (cap 3 — older entries: `docs/archive/status-history.md`)

- **⭐ Last completed: VERTICAL SLICE VS-F1, the Orc Warlord at the south gate (R58-R61)** ✅ DONE 2026-12-06 `0ebda69b` + `3e4e04b5` (totems no longer block movement), PO-tested locally (works functionally; the two-player fight happens in the playtest, R62), DEPLOYED LIVE 2026-12-06 as `ee6ec611` with VS5 (ledger: `docs/plan-vertical-slice.md` §11 VS-F1): the Warlord's arena moved from Umberwood to just south of the city gate, clear of the army camp (boss 17, totems and grunts 16; mouth 30 % closer, PO); the City → Southgate sign moved south of the arena; the front stone stands outside the gate, price level 16 + the Warlord killed this life, heirs at Reinhard's farmstead (`spawnpoint-3`, R67; ready line "You took down the Orc Warlord", R68); the return banner names the south gate. Finding: a heir home must exist in the debug world too (`-validate -debug-zones` caught it). **Schema: DB none · wire none · conf none · content 3 levels + stone gates · zone 4 anchors, 1 stone, 1 sign moved · lang 1 line.** Verified: `-validate` 0 (world, debug) · Go 40 ok / 0 FAIL · vitest 2072/0 · `c1-front-stone` 12/15 (2 expected inconclusive, WebGL context lost) · `vs2-playtest-border` 12/12 on the rerun.

- **Prior: VERTICAL SLICE VS4, the power check (R54-R61)** ✅ DONE 2026-12-06 `d48799bd` + `46c96318`, DEPLOYED LIVE 2026-12-06 as `ee6ec611` (ledger: `docs/plan-vertical-slice.md` §11 VS4): the city stone's catalog held against parity (§5.7), Lantern off it (R55); feature checklist (§5.1); one fill ruled, VS-F1 the Warlord at the south gate (R57-R61, §5.8). The heir walk became a sim run (`-player-cooldown`: no gift beats Damage + Spear Throw at level 1, Blight is the weakest) plus a `c2a` heir leg. Finding: after an ascension `window.game.character` is the ancestor until the heir arrives. **Schema: DB none · wire none · conf none · content 1 reward list.** Verified: `-validate` 0 · Go 40 ok / 0 FAIL · `c2a` 51/52 (WebGL context lost).

- **Prior: VERTICAL SLICE VS2, the borders (simplified, R51-R53)** ✅ DONE 2026-12-06 `32704d6a`, PO-tested locally 2026-12-06, DEPLOYED LIVE 2026-12-06 as `ee6ec611` (ledger: `docs/plan-vertical-slice.md` §11 VS2): a talking sign `PlaytestBorder` (Signpost art, radius 1.0) on the far side of the six crossings out of the slice (four roads, a treeline gap the PO found, Grimwatch's tunnel arrival); it calls out on approach, talks on E, blocks nothing; Brackenfold stays open (R53). Finding: a road scan misses gaps in blocking structures; only Sorrowfen's south edge was scanned for them. **Schema: DB none · wire none · conf none · content +1 mob · zone +6 spawns · lang en+de.** Verified: `-validate` 0 · Go 40 ok / 0 FAIL · vitest 2072/0 · `vs2-playtest-border` 11/12 ×2 (a different timing miss each run).

### Next

- **⭐ BUILD ORDER (PO 2026-10-30, amended 2026-11-22, `docs/roadmap.md` "The near-term build order"):** items 1-7 ✅ (revive fix … AC3, 2026-11-21) → **the VERTICAL SLICE (next)** → audio C1+ and UI pass C9 after it (audio left the slice, R65). Appearance C0b + the skull repack jump the queue when the art lands; PO looks run beside.

- **⭐ VERTICAL SLICE: CW LIVE 2026-12-06 (`a62e1438`); SH, VS3 (stone 16), VS2 (signs), VS4, VS-F1 (the Warlord at the south gate) and VS5 (the release) DEPLOYED LIVE 2026-12-06 as `ee6ec611` on version A, PO live smoke owed; R62-R70 (2026-12-06): the Warlord fight and the timed run happen in the playtest, no DB wipe (testers start fresh), no audio, tunnels kept, front-stone heirs at Reinhard's farmstead; next: the playtest (runbook `plan-playtest-deploy.md` "Vertical slice release (VS5)", handout inside); pasted feedback: §5.2; desktop only** (`docs/plan-vertical-slice.md`). **Schema: content fills · conf none.**

- **⭐ PLAYTEST VERSIONS: every chunk built (PV1 `382793a9`, PV2 `efd5d4ee`, PV2b `f35eaa46`, PV3 `210da90d`); LIVE BACK ON VERSION A since 2026-12-06 (`23dfc18b`, live as `ee6ec611`; B ran 2026-11-28 to 2026-12-06); ⭐ NEXT: the playtest itself, starts on A, swaps to B halfway by the runbook (slice R71); a week or more out (Q1, no date); open Q6's crowd half; Q7 ruled (the PO tells testers, R73)** (`docs/plan-playtest-versions.md`): B = `devops/conf.json` `game.mob` damage 1.0 + HP 1.3, crowd resistance 0.05 per extra player, cap 0.25 [PLACEHOLDER] (`da673e13`); back to A = a commit removing the block + a full deploy. **Schema: DB none · wire +1 field · conf +4 optional keys · lang +1.**

- **⭐ FEEDBACK SURVEY: DESIGNED 2026-12-06, approval owed, nothing built; one chunk FS1** (`docs/plan-feedback-survey.md`, R1-R5): a settings-panel survey (scale 1-5 + text, client-side question list, survey id); `POST /api/feedback` appends JSONL beside the bug report file. Not for the playtest. **Schema: DB none · wire none · conf none · lang +~19.**

- **⭐ EVENT LOG: DESIGNED 2026-12-06, approval owed, nothing built; chunks E1-E2** (`docs/plan-event-log.md`, R1): one JSON line per gameplay event (kills with credited XP, level-ups, deaths with killer and place, quests, chat and cheats with sender, sessions, heartbeat) in a daily `events-*.jsonl` beside the bug reports, written off the tick; answers PT-1206 S8. E1 proposed before the next playtest. **Schema: DB none · wire none · conf +1 optional key · content none.**

- **⭐ ENTITY PRESENTATION: EP1-EP3 DONE (EP3 2026-11-01), every PO look passed 2026-11-01; live for Q2 (glyph list) and Q3 (parked)** (`docs/plan-entity-presentation.md` §11). Bit 15 of `applied_effects` is the last free one (PV2 took it, PV2b freed it).

- **⭐ APPEARANCE + MEDALLIONS: C0a-C6 DONE (C6 PO look passed 2026-11-01), C0b when the pilot art lands** (`docs/plan-appearance.md` §7 + §12, D1-D46): every actor wears a medallion; players choose and unlock looks; corpses wear the dead player's look, grey + skull. Left: C0b (the artist's rings and busts), the real skull by a repack (D46). Choosing looks at the stone: built by `archive/plan-ascension-ceremony.md` AC2 (2026-11-20). ⏸ C1's real-phone check deferred (PO 2026-11-01).

- **⭐ CAMPFIRE TRAITS: CT1-CT3 DONE (CT3 2026-11-17), every chunk built** (`docs/plan-campfire-traits.md`, R1-R27): 1 campfire point per discovered fire, spent in the spellbook's Campfire tab on six flat traits (camp duration, heal, owner-only charges; three rest buffs everyone resting 5 s at the camp gets, 5 min, strongest wins). Owed: the points pill (the German is fine for now, PO 2026-11-17; a later pass may revisit it), the reconnect ruling (an F5 drops the buffs); then archive the plan.

- **⭐ CHARACTER ENTRIES: CE1-CE5 LIVE (`8dff3fab`, 2026-12-05); owed: the PO's or Annie's rewrite of the chain text (R14)** (`docs/plan-character-entries.md`): quest XP and levels are [PLACEHOLDER]; layer 2 (entries with effects, D9) designed, not built. **Schema: DB none · wire none · conf none · content +1 category +1 skill +1 ascension entry +3 quests.**

- **⭐ DIONSBURG QUESTS: DESIGNED 2026-11-12 from Annie's feedback, approval owed; text pass (R1) DONE, PO look owed** (`docs/plan-dionsburg-quests.md`, R1-R10, DQ1-DQ3): DQ1 shipment (bandit step, Yolanda) + Pim's barter, DQ2 the news (Lynora, Mulbrey), DQ3 the medicine (Gwendolyn). Q1 build order (proposed after CT2); Q2-Q4 are Annie's. **Schema: DB none · wire none · conf none · content +4 mobs +3 quests.**

- **⭐ BUG REPORT: BR1 + BR2 DONE (BR2 2026-11-14), both PO-tested locally** (`docs/plan-bug-report.md` §11): the doc stays live for the PO's look at the German strings (BR1's + BR2's five); the live path check passed at the 2026-11-21 deploy. Read reports with `jq` on `/var/lib/state/bug-reports.jsonl`.

- **⭐ PASSAGES: P1-P6 BUILT, merged and LIVE 2026-10-20 (`59780288`); a coworker owns it** (`docs/plan-passages.md`): exits on their own Tiled layer (talk exits + glowing touch areas), a `Passage` entity with no health bar, looks, words from the destination or the exit. Left: `passages.mjs` venue drift, an unreproduced covered name (banner). **Schema: DB/conf NONE · wire +1 EntityType +2 fields · zone +2 arrays.**

- **⭐ LOCALIZATION C0a-C9: MERGED to main** (C0a-C6 2026-10-14, C7-C9 `3cee3500` 2026-10-15; `docs/plan-localization.md` §10): German complete (`aurad -lang-status` 0/0), detection ON, no allowlist (D13). ⭐ Owed (PO 2026-10-15): a German string approval and a manual translation pass, nothing else. Dialogue + `stock.*` live in `conversations.arb`; `tools/lang/sheet.mjs` round-trips a CSV (manual-localization.md §6).

- **⭐ AUDIO: C0 (design) DONE 2026-10-15, C1 (foundation) runs inside the vertical slice** (`docs/plan-audio.md` §5a rulings R1-R10, §6 chunks C1-C6): v1 = lanes A-F (table + §19 loading fix, music stack menu < region < event, one-shots, region music + footsteps, ascension music, credits); no ambience, no stems. Muted stays the default (R1). Sounds come from the internal composer and artist (R9): build against placeholders until files land. Takes over `archive/plan-region-audio.md`.

- **⭐ BUFF TRAY: real-phone check, ⏸ deferred by the PO 2026-11-01 (possible since the 2026-10-14 deploy of `82044c23`)** (`docs/plan-buff-tray.md` §11 C3): hold feel, no callout menu, the tooltip's length in landscape. Then archive the plan (world-effect tenants belong to that plan's C2).

- **⭐ SKILL VFX: live for the PHONE CHECK, ⏸ deferred by the PO 2026-11-01** (`docs/plan-skill-vfx.md` §9): cap 96 vs 192, fill rate, the packer trigger (§12f.2). ⚑ Unruled: the gallery's 200 ms strike. ⚑ Unmeasured: the pyromancer's `damage_aura` ~doubled its output.

### Open items

- **Parked threads, watch items and open PO calls** live in `docs/roadmap.md` "Parked threads and watch items"; harness venues and known-inconclusive harnesses in the `verify` skill (moved out of this file 2026-10-18 to keep it small). Check there before starting anything not listed here.
- **Feedback + UI:** feedback lands ONLY in `docs/feedback.md` (four exit doors). `docs/plan-ui-pass.md`: direction C (its §4 CORRECTION block IS the spec), C1-C8 PO-approved, **next C9 (mobile)**; PO play owed. ⏸ `plan-onboarding-cleanup.md` until a coworker joins.
- **Standing locks:** NO CI BY CHOICE (PO 2026-08-12; revisit at step 9); the local verify tail is the gate. Balance FINALs (growth 1.12 × maxLevel 30, regen + taper, campfire, free base aura, downtime 10 s + chain 20) live in `cmd/simharness/guardrail_test.go`; drop + milestone tables TUNING-OPEN. Day/night OFF (re-enabling means collapsing ~25 filter passes).
- **Content rules** (full: the `add-content` skill): new mobs author tier + baseline (raw `maxHealth` hard-fails) and `factors.xpFactor` (absent → 1, `0` = no XP AND no nameplate); tier ≥ elite authors `factors.ccImmune`. Quest and stage ids are slugs (a-z, 0-9, `-`; the loader refuses others). A skill file is never deleted, an `id` never changes, `maxLevel` never drops (retire by removing unlock sources, `manual-content-authoring.md` §2); a `_comment` is never a ledger. ⭐ English lives in `api/lang/en/*.arb`, never inline in a content file (`plan-localization.md` D27): write it in the content editor, or draft it inline and run `node tools/lang/extract-english.mjs`; its German lands in `api/lang/de/` in the same change (D23), then `UPDATE_LANG=1 go test -count=1 -run TestLang ./cmd/aurad/` refreshes the records; a mob a kill/harvest quest counts carries its plural in its name (D24); style: `docs/manual-localization-de.md`.
- **Gotchas:** a shape removed from `phy.Space` leaves every collision set at once (§54); never "optimize" that away. ⚑ A content edit does NOT invalidate the Go test cache (`-count=1`); without `-content ../api` the EMBEDDED copy is read (rebuild after ANY `api/` edit). ⚑ A ZONE edit is HALF-LIVE (restart after a Tiled save); the directory IS the zone list. ⚑ Skill FX draw BELOW darkness: look in daylight (the debug world's caves are dark).
- **Dev tools:** `-debug-zones` loads `api/zones/.debug/` (the old 144×72 world); switch = restart (`dev-restart-windows.sh server debug`); every `.json` there loads (no backups); `-validate -debug-zones` gates it. ⚑ The starting aura is off until `1`. ⚑ GOD skips `takeDamage` AND refuses slow and stun (test CC with GOD off); `DAMAGE <pct>` works under GOD. Cheats: GOD (toggle; `on`/`off`), WARP `<x·120> <y·120>` or `<spawnpoint-id>`, HOME (bound fire), `#JUMPER` (client-side: click the world/minimap/map to warp), SPEED, XP, SKILL (`all` = every skill, mob skills included), WIZARD (toggle: SKILL all + cooldowns reset and never started), ANNOUNCE, THREAT, QUEST, DAMAGE, REVEALMAP (whole map seen, persists), LOOK `<appearance-item-id>` (wears any portrait or ring, owned or not; saved like a pick since C4).

## Development Principles

These principles apply to all code written or modified in this project.

### KISS — Keep It Simple, Stupid

Prefer the simplest solution that works. Avoid clever abstractions, unnecessary
indirection, or premature generalization. If a function does one clear thing in
20 lines, that's better than a "flexible" version in 80. When proposing
architecture, start with the simplest design that satisfies the actual
requirements — not the imagined future ones.

### DRY — Don't Repeat Yourself

Knowledge should have a single source of truth. If the same logic, constant, or
configuration appears in multiple places, extract it. Watch for subtler
duplication: parallel switch statements, repeated validation patterns, copy-paste
between similar systems. But: don't deduplicate things that just *look* similar
— two pieces of code that happen to be identical today but represent different
concepts should stay separate.

Before proposing new code or calling something new work, find the existing feature
that already does it for another entity type and extend that. When a concept gets a
new system, list every builder or door that shares it and move them all, or say which
ones stay (the totem tooltip and the companion medallions, 2026-10).

### YAGNI — You Aren't Gonna Need It

Don't build for hypothetical future requirements. No "we might need this later"
parameters, configuration options, or abstraction layers. Add complexity only
when there is a concrete, present need. This applies especially to the aura
system: build what the current design requires, not what every possible future
combination might require.

### Localization — no literal player-facing text

UI text via `t()` and `frontend/src/lang/<locale>/frontend.arb`, server text as
a key + typed args (`lang/message.go`), content text in `api/lang/`; German in
the same change. Read `docs/manual-localization.md` before adding any.

### TDD — Test-Driven Development

For new features and bug fixes:

1. Write a failing test that captures the desired behavior
2. Write the minimum code to make it pass
3. Refactor if needed, keeping tests green

This applies to backend Go code (`go test ./...`) primarily, and to the
frontend's pure logic modules where a runner now exists (`npm test`, see
Frontend tests). For exploratory prototype work or UI tweaks, strict TDD may be
relaxed — but any non-trivial game logic (aura calculations, combination
resolution, damage application) should have tests before or alongside the
implementation.

When fixing a bug: first write a test that reproduces it, then fix.

## Project Overview

**Aura** (formerly Berryhunter; module path `github.com/RoteRiesenRobbe/aura`, local workspace dir `aurahunter`) is a multiplayer top-down browser MMO built on the Berryhunter survival-game foundation. The repo has three main parts:

- `backend/` — Go game server (`aurad`)
- `frontend/` — TypeScript/webpack browser client using PixiJS
- `api/` — Shared FlatBuffers schemas and the authored content JSON (mobs, skills, recipes, zones, props, factions, milestones)

`docs/README.md` is the docs index — it holds the naming convention, the feedback pipeline (raw feedback → `docs/feedback.md` → plan doc / ruling / backlog watch / dropped; plan docs never double as intake) and the four-layer status model (this file = current state · `roadmap.md` "Execution order" = sequence · `plan-*.md` §13 banners = per-chunk ledgers · `MEMORY.md` = cross-session index).

**`docs/` = live work, `docs/archive/` = finished work.** Plan docs referenced by bare name below (e.g. `plan-mob-depth.md`) are in `docs/archive/` once their work has shipped; anything still in `docs/` proper has something open. When a plan's last chunk lands, `git mv` it into `archive/` and move its index line to the README's Archive section.

## Build & Run

### Backend (Go ≥ 1.22)

```bash
# One-time: copy config
cp backend/conf.local-windows.json backend/conf.json   # Windows
# or use backend/conf.default.json as a template

# Build
make -C backend build          # produces backend/aurad

# Run (dev mode serves static frontend too)
cd backend && ./aurad -dev

# Run without build (go run)
make -C backend dev
```

> **Gotcha:** after backend logic changes, rebuild the binary with `make -C backend build`.
> `go build ./...` compiles/type-checks packages but does **not** refresh `./aurad`,
> so a running `-dev` server keeps executing stale code.

> **Content iteration:** `./aurad -dev -content ../api` loads items/mobs/skills/recipes
> from the repo `api/` directory directly instead of the embedded copies — JSON edits then skip
> both `cp-defs` and the rebuild (a server restart still applies them). The boot log prints the
> content source (`Loading content source=…`). Production/default stays embedded.

`backend/conf.json` controls server port (default `2000`), day/night cycle durations, and all game-balance tuning values. `backend/tokens.list` must exist with at least one token (e.g. `plz`) for in-game commands to work.

### Local database — required for EVERY boot

`aurad` **refuses to boot** without `AURA_DB_URL`, and panics without `AURA_JWT_KEY` (step 8a
chunk 1c). That includes headless harness runs.

> ⭐ **Docker is optional: aurad needs a reachable PostgreSQL, not a
> container** (PO 2026-09-12; "no Docker on this host" was given as a reason
> not to boot three times, wrongly each time). The Windows box runs a native
> Postgres and has no `docker` on PATH: `scripts/dev-restart-windows.sh`
> builds, boots and starts the DB service itself. Its `AURA_*` variables are
> exported at machine scope, so a missing `backend/.env.local` proves nothing:
> check `env | grep AURA_` before concluding anything.

One-time setup, either way:

```bash
# (a) Docker — one command, nothing to install, used by the Linux/WSL setup
make -C backend db-up                                   # container, named volume, both DBs

# (b) Native Postgres — install once, then create the role and the two databases
#     (any Postgres ≥ 14; the Windows box runs 18 as a Windows service)
createuser -s aura && createdb -O aura aura && createdb -O aura aura_test

# …then EITHER export the three variables at machine scope, OR:
cp backend/.env.local.example backend/.env.local        # then put a real random key in it
```

`scripts/dev-restart.sh` and `scripts/dev-restart-windows.sh` both source `backend/.env.local`
automatically **and** let an already-exported value win, so a plain restart works in any shell
under either setup. `backend/.env.local` is **gitignored** — credentials never live in the repo.

**Two databases on one server, and the split is load-bearing:**

| Database | Role |
| --- | --- |
| `aura` | durable dev data — characters survive restarts, and container removal where there is a container |
| `aura_test` | **disposable** — `AURA_TEST_DB_URL` points here |

> ⛔ **Never point `AURA_TEST_DB_URL` at `aura`.** Every DB-touching test calls `store.Rollback`,
> which drops the whole `game` schema, before *and* after itself. Aimed at the dev database it
> deletes every account and character silently — the run still goes green. Use
> `make -C backend db-test`, which aims correctly.

Targets: `db-up` · `db-down` · `db-shell` · `db-test` (store + accounts vs `aura_test`) ·
`db-reset` (recreates `aura_test` empty; never touches `aura`).

⚑ **The dev database now accumulates residue.** Playwright verify runs leave `hrnss_*` characters
behind, which used to die with the throwaway container. `backend/cmd/harnessdb -cleanup` clears
them — but **stop `aurad` first**: it holds live sessions the DELETE never reaches, and cleaning up
under a running server has already corrupted save games once.

⚑ **Dump before any migration test against real data**, and stop `aurad` first so it flushes
(`💾 flushed N live character(s) for shutdown`). Docker:
`docker exec aura-dev-db pg_dump -U aura -d aura --clean --if-exists > /tmp/aura-dev-backup.sql`.
Native: `pg_dump "$AURA_DB_URL" --clean --if-exists > /tmp/aura-dev-backup.sql` — same file, and
it restores into either. Full runbook: `docs/manual-db-migrations.md` §4.

### Frontend (Node 20 / npm 10)

```bash
# Dev server (webpack HMR on port 2001) — no Docker
cd frontend && npm install && npm run start

# Production build
npm run build                  # output goes to frontend/dist/

# Docker-based alternatives (if local Node unavailable)
make -C frontend dev           # dev server via Docker
make -C frontend build         # prod build via Docker
```

### Opening the game

```
http://localhost:2001/?token=plz&wsUrl=ws://localhost:2000/game
```

Optional dev query params:
- `&develop` — opens the draggable dev panel
- `&start-cmds=GOD,GIVE BronzeTool,...` — runs server commands on spawn

### Backend tests

```bash
go -C backend test -timeout 60s ./...
```

⚑ **Never cut the suite's output with `head`/`tail`**: on 2026-10-20 a `tail -40` hid a third
FAIL and the run was reported green. Scan all of it (`2>&1 | grep -E '^(FAIL|--- FAIL|panic)'`)
and report the count.

> ⚑ **`-race` needs `export PATH="/c/msys64/mingw64/bin:$PATH"` first** (Windows +
> MSYS2). `gcc` is found through the MSYS alias `/mingw64/bin`, but the Windows
> loader starting the spawned `cc1.exe` is not, so cc1 exits **127 with empty
> stderr** and you get a bare `cgo.exe: exit status 2` → `[build failed]` naming
> nothing. `ldd` reports every dependency resolved, because it resolves through
> the same alias — so it actively misleads here. Without the prefix it looks
> like a broken toolchain; it is a PATH translation.

The full suite runs and passes. (`backend/pkg/aura/net/net_test.go` is a manual `ListenAndServe` smoke script that used to hang the suite; it is now skipped via `t.Skip` — remove the skip to run it explicitly.)

The test runner requires generated files (`go generate ./...`). The Makefile `gen` target runs this automatically before builds.

### Frontend tests

```bash
npm --prefix frontend test        # vitest run
npm --prefix frontend run typecheck  # tsc --noEmit
```

Vitest covers the pure logic modules. Before adding a test: the
environment is **`jsdom`** (the module graph touches `window` and PixiJS at
import time); **`vitest.setup.ts` stubs `fetch`** (catalog modules fetch on
import; the stub rejects, which they survive); **import `{describe, it,
expect}` explicitly** (globals are off so `tsconfig.json`'s `types` stays
untouched; `skipLibCheck` is on for vitest's own `.d.ts`).

### Code generation

```bash
# Regenerate Go enumer files and FlatBuffers bindings
make -C backend gen            # runs go generate ./...

# Regenerate FlatBuffers bindings (if .fbs schemas change)
cd api/schema && ./make.sh     # or make.bat on Windows
```

## Architecture

### Backend (ECS-based game loop)

The game server uses an **Entity-Component-System** architecture via `github.com/EngoEngine/ecs`.

- `backend/cmd/aurad/` — entrypoint; wires config, game, HTTP server
- `backend/pkg/aura/core/` — `game.go` constructs the ECS world and registers all systems; `Loop()` ticks at ~30 FPS (33 ms/tick)
- `backend/pkg/aura/sys/` — ECS systems: physics, mob AI, NPCs, skills, targeting, state (death/respawn), pre/post-update, plus `chat/`, `cmd/`, `equip/`, `statuseffects/` (deleted systems: scoreboard in the 2026-07-08 dead-feature prune, heater with step 7, decay with the §26 resource prune)
- `backend/pkg/aura/model/` — interfaces and concrete types for entities (`player/`, `mob/`, `npc/`, `prop/`, `corpse/`, `spectator/`, plus `vitals/` and `client/`)
- `backend/pkg/aura/items/mobs/` — the mob registry: definitions, catalog, `EntityType` resolution (the enclosing `items` package was deleted with the §28 item-system removal; only `mobs/` remains)
- `backend/pkg/aura/codec/` — FlatBuffers encode/decode for the WebSocket protocol
- `backend/pkg/aura/phy/` — 2D physics (circle/AABB collision, spatial hashing)

**Adding a new system:** implement `ecs.System`, register it in `core/game.go:NewGameWith()`, and add entity registration cases in the relevant `addXxx()` methods.

**Adding a new entity type:** implement the appropriate `model.*Entity` interface, update `game.AddEntity()`, and register in all relevant systems.

### Communication Protocol (FlatBuffers over WebSocket)

Schemas live in `api/schema/`:
- `client.fbs` — client→server: `Input`, `Join`, `Cheat`, `ChatMessage`
- `server.fbs` — server→client: `GameState`, `Welcome`, `Accept`, `Obituary`, `EntityMessage`, `Pong`
- `common.fbs` — shared types (`Vec2f`, `ActionType`, `AuraType`)

After editing `.fbs` files, regenerate bindings for both backend and frontend.

### Game Configuration (conf.json)

All numerical tuning lives in `backend/conf.json` (or `conf.default.json` for reference). The `game.player` block controls movement speed, aura radii, vital-sign drain/gain rates, and level-up scaling. Changes take effect on restart.

### Content Data (JSON)

All authored content lives under `api/` in eight directories — `mobs/`, `skills/`, `recipes/`, `zones/`, `props/`, `factions/`, `milestones/`, `quests/`. Each is loaded by `cmd/aurad/loaders.go` (`contentSources`); a missing directory hard-fails at boot. The `make -C backend cp-defs` target copies all eight into `backend/pkg/api/` so the Go build embeds them, so run it (or just `make -C backend build`) after editing any JSON definition — or boot with `-content ../api` to skip both (see Content iteration above). Keep `contentSources` covering every `api/` subdirectory, or a content edit silently no-ops.

### Persistence (PostgreSQL)

Since step 8a, `aurad` persists accounts and characters (with their game state) to PostgreSQL. **Every change must state its schema impact** — does it touch persisted state (accounts, characters, session/reconnect data, quest ledger, loadouts)? Even "no DB change" is a finding worth recording in the chunk ledger.

- Schema lives in `backend/pkg/aura/store/migrations/` as sequential `.up.sql`/`.down.sql` pairs, embedded via `go:embed` and auto-applied at boot (`store.Migrate`). **Shipped migration files are frozen** — schema changes are always a *new* pair, never an edit.
- Standing schema rules (`game.` namespace, no `ON DELETE CASCADE`, hash discipline, JSONB canonicalization) and the dirty-state recovery runbook: `docs/manual-db-migrations.md`. Table/column rationale: `docs/archive/plan-accounts-schema.md`.
- DB-touching tests (`store`, `accounts`) need `AURA_TEST_DB_URL` set and skip cleanly without it — "green without Postgres" is not a full pass.

### Frontend

The frontend is structured as feature modules under `frontend/src/features/`:
- `backend/` — WebSocket connection, FlatBuffers deserialization, entity snapshot management
- `core/` — game loop, entity manager
- `player/`, `vital-signs/` — local player state and HUD
- `game-objects/` — rendering entities (props/resources, mobs, characters, corpses) via PixiJS; `AuraRings`/`EffectPips`/`AuraTickIndicator` are the shared combat-readability overlays
- `input-system/`, `controls/` — keyboard/mouse/touch input
- `internal-tools/` — dev panel, console, overlay tester (only active with `?develop`)

**HUD event handling:** Use `pointerdown` (not `click`) for all interactive HUD panels. `MouseManager` (`input-system/logic/mouse/MouseManager.ts`) registers a `mousedown` listener on `document.documentElement` with `event.preventDefault()`, which suppresses the synthetic `click` event. `pointerdown` fires before this and is unaffected. `click` listeners on HUD panels silently never fire — this is not obvious from the source.

Webpack configs: `webpack.common.js` (shared), `webpack.dev.js` (HMR, port 2001), `webpack.prod.js` (minified output).

## Aurahunter Project Context

This fork of Berryhunter has been transformed into **"Aura"** — a top-down MMO.
The Berryhunter survival systems (vitals, crafting, temperature, hunger) have
been removed. The core loop revolves around the aura system described below.

The structural rename (execution-order step 7, `docs/archive/plan-rebrand-cleanup.md`)
is **done**: module path `github.com/RoteRiesenRobbe/aura`, package dir
`pkg/aura/`, binary `aurad`, FlatBuffers namespace `AuraApi`, title "Aura".
Remaining "Berryhunter" references are intentional: historical plan/archive
docs, Kringel Games social/rating links, and berryhunter.io domain URLs (no
replacement domain yet). (The `legacy: true` proving-grounds content was
deleted at zone-editor C3, 2026-08-16.)

### Vision

**Tagline:** MMO lite — resource vs. resource, as simplified as possible.

**Core principle:** Players and NPCs interact exclusively through **auras** —
circular effect fields that automatically apply to anything in range. No
targeting, no direct attacks. Positioning and cooldown timing are the only
skill expressions.

**References:** WoW Classic (progression, environmental storytelling), Gothic
1+2 (organic worldbuilding), Hotline Miami / Monaco / Rimworld (top-down art
direction — not isometric, not pixel art).

**Platform:** Browser-based.

### Core Loop

1. Player moves through a persistent shared open world
2. Encounters mobs / other players — own aura ticks automatically on anything in range
3. Damage, healing, buffs emerge from aura overlap; cooldown abilities modify temporarily
4. Combat ends → XP for all participants → possibly aura unlock
5. Level up → skill points → strengthen existing auras or unlock combinations
6. Explore world → find hints → unlock new auras / passives / cooldowns
7. Rearrange slots, adjust build, tackle harder content

### The Three Skill Categories

Players collect, level, and combine three categories of skills:

- **Active auras** — toggleable, have visible ranges in-world. **Exactly one
  active aura is on at a time**; the aura slots are a loadout (several equipped,
  one active, switchable mid-fight), not multiple simultaneously-active auras.
  Build variety comes from slot loadout, combination unlocks, and switch timing.
- **Passives** — passive bonuses, always on (these DO run in parallel)
- **Cooldowns** — active abilities with cooldown timers (triggered individually)

Mobs use the same aura system as players.

### The Resource

Every player and every NPC has exactly **one resource**. It represents HP, mana,
and everything else at once. Drops to 0 → death.

### Aura Combinations

- Combination unlocks trigger when specific skills reach specific levels
- Recipes are **curated, not algorithmic** and **not documented anywhere in-game**
  — the community discovers and shares them
- Combinations can cross categories (aura + passive + cooldown is valid)
- The result of a combination can itself be an ingredient for higher combinations
- **Variant auras** exist as rare world drops and are also combinable
- **Damage types** exist for mob resistances and build identity (fire, ice, physical, etc. — specifics TBD)

The combination system must technically support arbitrary combinations from day
one. Content (specific recipes) is added manually over time.

### Spellbook & Unlocks

The **spellbook** is the collection of all auras, passives, and cooldowns a
player has discovered. Five ways to obtain new entries:

1. **Milestone unlocks** — guaranteed at certain levels
2. **Monster kill unlocks** — certain mobs drop auras/passives on death
3. **World exploration** — clue anchor points throughout zones
4. **NPC teaching** — peaceful NPCs teach a specific aura on approach, often
   tied to nearby harvest-mobs that only that aura can damage (soft "profession"
   identity without a class system)
5. **Meta-progression** — sacrificing a max-level character unlocks new base auras account-wide

### World Design

Persistent shared open world, multiple connected zones for different level
ranges. Designed and built by hand — no procedural generation. Environmental
storytelling is central.

**Open-world dungeons** — no instances. WoW-Classic-style caves in the open world.

**Darkness & light** — certain areas (caves, tunnels between zones) are dark.
The tunnel between zone 1 and zone 2 serves as a natural tutorial for the role
concept (light aura forces a trade-off between light and damage; players can
support each other).

### Multiplayer

- Persistent shared world — everything visible, everything shared
- No formal groups in v1 — all combat participants receive XP
- No PvP initially (earliest 5 years out)
- **Players filling roles for each other is essential, not optional**, for all
  larger challenges (light support in tunnels, heal support at bosses, etc.)
- No griefing possible by design

### Numbers Are ALWAYS Placeholders

Every concrete number — max level, skill points at max, slot count, aura max
level, respec cost, drop rates, combination requirements, damage values, aura
radii — is a **placeholder** until explicitly marked as final.

Treat such numbers as examples for thinking, never as decisions made. When
numbers are relevant for an answer, ask first or propose concrete values for
discussion — never silently adopt them as set.

### Scope v1.0 (Must Have)

Accounts, aura system (base auras, cooldowns, first combinations), spellbook
with milestone and monster unlocks, progression (level, skill system, slots),
persistent world, 2–3 zones, mob types (normal/elite/boss), UI (resource bar,
XP bar, ability bar, aura panel, minimap, zone chat), campfire system, and
the **character-sacrifice loop** (moved *into* v1 by PO ruling 2026-07-19,
`plan-intermission-triage.md` item 10 / GDD §11 — it lands right after step 8
as persistence's first consumer).

~~Line-of-sight for auras~~: **CUT 2026-07-10** (`gdd.md` §142/§163,
`roadmap.md` item 6). Auras pass through walls and every environment object;
props block movement, never effects. The parked prototype
(`prototype/aura-los`, `c42e1100`) confirmed it, PO 2026-09-21: "we don't
need it yet, or it is just a different game entirely."

### Not in v1.0

PvP, formal group system, economy, mobile, endgame raid events.

---

## Working Style

Work happens in two kinds of sessions:

- **Planning sessions** — a work item (an execution-order step) is designed plan-first and
  written up as a `docs/plan-*.md` doc: what changes and why, chunk breakdown, decisions,
  open questions, test strategy. No production code is written in a planning session.
- **Execution sessions** — a single chunk from an approved plan doc is implemented in its
  own chat, following that plan. Reference the plan doc + the chunk being implemented in
  explanations and commit messages.

Across both:

- **Plan before code, and pause between steps.** State the plan in plain text first for any
  non-trivial change (new file, new system, refactor, multi-file edit); don't silently chain
  multiple chunks in one session.
- **Propose options for design decisions** — don't commit to a direction unilaterally.
- **Never commit (or branch/push) autonomously** — only when explicitly asked. A chunk wrap
  is that ask for its own commit (the `chunk-wrap` skill); a push still needs its own.
- **No `cd` in shell commands.** A `cd … &&` chain triggers a permission prompt even in auto
  mode (PO 2026-10-21): use absolute paths, `git -C`, `make -C`, `go -C`, `npm --prefix`, and
  change files with Edit/Write, not shell heredocs.
- **Several sessions may share this working tree.** When committing, stage only the files this
  session changed, by path (never `git add -A` / `git add .`), and check `git status` and the
  staged diff for changes you did not make; leave those for their own session.
- Treat the inherited physics, collision, and the WebSocket/FlatBuffers protocol as
  stable foundations. Extend, don't rewrite.
- When in doubt about game design intent, ask — don't infer from the codebase.

## Sanity checks after every step

Before declaring a step done:
- Run `go build ./...` from `backend/`
- Run the relevant `go test` for affected packages
- State the change's **database-schema impact** (even if "none"). If it touches persisted state: follow `docs/manual-db-migrations.md` (new migration pair, never edit shipped SQL) and run the `store`/`accounts` tests with `AURA_TEST_DB_URL` set
- For anything with a runtime surface, verify in-game (plan docs record per-chunk in-game checklists)
- Report the output — don't claim "done" without these checks.
