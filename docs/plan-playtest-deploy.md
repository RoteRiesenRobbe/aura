# Plan: Friends & Family Playtest Deployment

**Goal:** get the current game publicly reachable — easy, fast, safe — for an
invited friends-and-family playtest. Not a productionization step; accounts &
persistence (roadmap item 3) stays the next real feature and is explicitly NOT
part of this.

**Session:** 2026-07-21 (combined plan + setup session, PO-directed pivot).

## Decisions

| Decision | Choice | Why |
|---|---|---|
| Hosting | Small VPS (Hetzner-class, EU, amd64) | Matches the repo's inherited devops path exactly: single binary, systemd, built-in TLS. Always on, ~€4–6/mo. |
| Domain | Free DuckDNS subdomain (`<name>.duckdns.org`) | Zero purchase, works with Let's Encrypt (duckdns.org is on the Public Suffix List → per-subdomain rate limits). Real domain remains an open PO call from the rebrand. |
| TLS | Built-in `autocert` (Let's Encrypt) | Already in `aurad` (`server.tlsHost`); no reverse proxy to operate. Port-80 companion listener added this session (http-01 fallback + https redirect). |
| Frontend serving | `aurad -dev` serving `frontend/dist` | The `-dev` flag just means "serve the frontend dir" — it enables nothing unsafe. One process, same origin, client auto-derives `wss://host/game`. |
| Content on server | `-content ./api` | PO map/content edits deploy as JSON upload + restart — no rebuild. Closes the loop with the PO's ongoing zone-editor passes. |
| Cheat safety | `tokens.list` with one private token | Cheats (GOD/WARP/XP/…) are token-gated server-side. Token stays with the PO; players can't cheat. Joining stays open — acceptable for an unlisted URL. |
| Persistence | ~~None (unchanged)~~ → **SUPERSEDED by step 8a** | *As decided 2026-07-21:* server restart wipes all characters (reconnect stash in-memory, TTL ~10 min). **No longer true since 8a chunk 4** — accounts + characters persist to PostgreSQL on the box, and shutdown flushes live characters. ⚑ And the box holds real data that **is not backed up**, by ruling — see §Status. |

## Known-accepted risks (fine for F&F, revisit before any public launch)

- WebSocket `CheckOrigin` returns true (any origin may connect).
- No rate limiting / join flood protection — the URL is the only gate.
- No persistence: restarts and crashes lose characters (systemd auto-restarts
  within seconds; reconnect stash survives ~10 min of client disconnect but
  not a server restart).
- `autocert` account email is still `dev@berryhunter.io` (harmless; cert
  expiry mail only).

## Checklist

### A. Repo-side prep (this session)

- [x] `devops/conf.json` refreshed to the current config shape (full file —
  `loadConf` does a plain parse, no default-merging) with `tlsHost` +
  `frontendDir` + `zone: world`.
- [x] `devops/aurad.service` gains `-content ./api`.
- [x] `devops/README.md` rewritten as the actual runbook (GCP ops-agent cruft
  dropped).
- [x] `devops/deploy.sh` — build backend + frontend, assemble
  `devops/bundle/`, optional rsync + restart; `--content-only` fast path for
  map edits.
- [x] Port-80 listener in `bootTlsServer` (`m.HTTPHandler(nil)`: ACME http-01
  + redirect to https).
- [x] Local verification: `go build ./...` + frontend `npm run build` green.

### B. PO-only steps (nobody else can do these)

- [x] Create the VPS: **Hetzner CX23, Ubuntu 26.04, Nuremberg,
  `159.69.148.73`** (2026-07-21). No cloud firewall configured (nothing else
  runs on the box; revisit if it ever hosts more).
- [x] DuckDNS: **`aura-game.duckdns.org`** → VPS IP.
- [x] `devops/conf.json` → `server.tlsHost: aura-game.duckdns.org`.
- [x] Cheat token: generated (`robbe-…`), lives only in
  `/opt/aurad/tokens.list` on the server + PO chat log. PO may replace anytime.

### C. Server setup (done 2026-07-21, driven over SSH from the session)

- [x] `ssh root@159.69.148.73` reachable (key `~/.ssh/id_ed25519`,
  comment `aura-playtest`).
- [x] `/opt/aurad/tokens.list` written (1 token).
- [x] `devops/deploy.sh root@159.69.148.73` — build + bundle + rsync green.
- [x] Unit installed, `systemctl enable --now aurad` — boot log clean: content
  source `./api`, zone `world`, 5 campfires / 14 npcs, warlord encounter,
  TLS boot + ACME cert for `aura-game.duckdns.org`.

### D. Verification

- [x] `https://aura-game.duckdns.org/` → HTTP 200, title "Aura", valid LE cert.
- [x] `http://` → 302 → https (new port-80 companion listener working live).
- [x] `/skills` serves the catalog JSON.
- [x] Live Playwright join smoke: WebSocket connected, joined as SmokeBot,
  spawned at the starting campfire, HUD rendered, zero page errors
  (scratchpad `live-smoke.mjs`).
- [x] PO played live from a normal network, 2026-07-21 — blanket-verified
  ("everything worked, we can play", translated): join, play, cheats via token
  link. Live boot counts: 82 skills/14 factions/50 mobs/10 recipes/815 props/
  399 spawns/5 campfires/14 npcs, 0 panics (PO map edits since the triage-pass
  banner account for the prop/spawn delta).

### E. Ops notes / invite text

- **Update, full:** `devops/deploy.sh root@<host>` (rebuilds everything,
  ~seconds of downtime — announce first, e.g. via `ANNOUNCE`). ⚑ Since step 8a a
  restart **keeps** characters; the flush happens on shutdown, so give it its
  moment rather than killing the process.
- **Update, map/content only:** `devops/deploy.sh root@<host> --content-only`
  (no rebuild; still a restart, so still announce).
- **Logs:** `journalctl -u aurad -f`. **Liveness:** in TLS mode `/` serves the
  frontend, `/skills` is a cheap probe.
- **Cert cache** lives in the systemd `CacheDirectory` (`/var/cache/aurad`-
  equivalent, survives restarts — don't wipe it, LE rate limits apply).
- Invite line for testers: *progress is not saved yet — server restarts reset
  characters; a browser reload within ~10 min keeps yours.*

## Ops & security posture

Audited 2026-07-22 (PO question: "is the server secure?", translated). Framing: security
scales with what there is to lose, and today that is one restartable game
process with no data behind it. Recorded here so the *next* posture step isn't
rediscovered from scratch.

### Current state (audited 2026-07-22)

| Surface | State |
|---|---|
| Open ports | **22, 80, 443** only — everything else binds loopback (systemd-resolve) |
| `aurad` | non-root user `aurad`, `ProtectSystem=strict`, `NoNewPrivileges`, `PrivateTmp` |
| SSH | root `prohibit-password`; **`PasswordAuthentication no`** (2026-07-22, see below) |
| Patching | `unattended-upgrades` active, 0 pending |
| Shell users | `root` only |
| ufw / iptables / Hetzner cloud firewall | all inactive — nothing to block, see ruling below |
| Agent (Claude Code) access | passphrase-less root key on the dev box; permission rules narrowed 2026-07-22, see below |

~110 failed SSH logins/24 h = internet background noise, dead-ends against
key-only root. Not a compromise indicator.

### Done 2026-07-22 — SSH key-only

`/etc/ssh/sshd_config.d/00-hardening.conf` with `PasswordAuthentication no` +
`KbdInteractiveAuthentication no`. Drop-in rather than editing the main config,
so `openssh-server` package updates don't clobber it. Applied with
`systemctl reload ssh` (not restart — no live session or player interrupted).

Verified: `sshd -t` before reload → fresh non-multiplexed connection after →
`sshd -T` shows `passwordauthentication no` → forced-password counter-probe
returns `Permission denied (publickey)` → `aurad` still active.

Motivation was pre-emptive, not acute: with root key-only and no second shell
user, password auth was already unusable. It removes the trap where a future
"let me quickly add a user" silently opens a bruteforceable door.

### Done 2026-07-22 — agent access narrowed (Claude Code permissions)

Same audit, second surface: the deploy path itself. `~/.ssh/id_ed25519` on the
dev box has **no passphrase** and authenticates as **root** — and
`.claude/settings.local.json` allowed `Bash(ssh *)` with **no deny rules at
all**. Net effect: an unattended root shell on the live server, invoked without
a confirmation prompt.

The realistic failure modes are *not* "the agent turns malicious":

- **A mistyped destructive command.** `deploy.sh` already runs
  `rsync --delete` against `/opt/aurad/`; a hand-typed variant with a wrong
  path and no prompt has nothing to catch it.
- **Prompt injection.** Web pages, server logs and files all get read into
  context. An agent holding a *pre-approved* root shell is a far more valuable
  injection target than one that has to ask.

Narrowed to what the runbook actually needs (blanket `Bash(ssh *)` and the
ad-hoc `ssh -o … root@… ' *` rule both removed):

| Allowed unprompted | Now prompts |
|---|---|
| `devops/deploy.sh *` (full + `--content-only`) | any ad-hoc `ssh root@… '<command>'` |
| `ssh root@159.69.148.73 journalctl *` | |
| `ssh root@159.69.148.73 systemctl status *` | |

Plus 8 deny rules over ssh — `rm`, `dd`, `mkfs`, `shutdown`, `reboot`,
`poweroff`, `userdel`, `chown -R`. Deny beats allow, so they hold even if a
broader allow rule gets added later.

**Deploys are unaffected:** permission checks apply to the top-level command,
so the `ssh`/`rsync`/`systemctl restart` calls *inside* `deploy.sh` are not
separately gated.

Two caveats, recorded so they aren't mistaken for solved:

- Prefix rules ending in `*` are a raised bar, **not a sandbox** — a command
  that starts as an allowed `journalctl` call can in principle chain further.
  The deny list is the backstop.
- `.claude/settings.local.json` is gitignored (global
  `~/.config/git/ignore`), so these rules are **per-machine** — a second dev
  box starts from the blanket default and must redo them.

Not done, deliberately: key passphrase and a non-root deploy user with a narrow
`systemctl restart aurad` sudo rule. Both add friction that only pays off once
the box holds data → folded into the step-8 block below.

### Cloud firewall — deliberately NOT applied (2026-07-22)

The Hetzner UI's "no firewalls applied" is a statement, not a warning: with
only 22/80/443 listening and all three wanted, a firewall would block nothing
today. **It becomes real defense-in-depth the moment something can bind
`0.0.0.0` by accident — i.e. the database in step 8.** Deferred to there, not
dismissed.

fail2ban likewise skipped: with key-only root it reduces log noise, not risk.

### Carried into step 8 — outcome recorded inline (step 8a closed 2026-08-04)

Persistence — not public launch — is the posture tipping point: it's the first
time the box holds something whose loss hurts. Attach a small ops block to that
plan:

> **Where this list stands now that 8a has shipped:** the durability item was
> **ruled deferred** (see its entry) and the rest of this block is **still owed** —
> closing step 8a did not tick the firewall, the localhost bind, the credential
> item, or the non-root deploy user. The GDPR line stays live too. This is the
> home of that debt; nothing else tracks it.

- [ ] Hetzner cloud firewall, allow 22/80/443 only (now that a DB exists)
- [ ] DB bound to localhost, never `0.0.0.0`
- ⏸ ~~Daily backup + a **restore** actually exercised once.~~ **DEFERRED by PO
  ruling 2026-08-04** — the live server is a testing ground even while externally
  reachable, and infinite persistence is not the goal yet, so a lost database
  costs a playtest, not a player's history. Step 8a closed without it; we come
  back when history is meant to be permanent (natural trigger: the
  character-sacrifice loop). **The learnings below survive the deferral** — read
  them before improvising a dump. ⚑ Two things learned
  while taking the one-off dump before migration `000002` (2026-08-04): a dump
  is only a backup once it has been **restored** somewhere (that one was, into a
  throwaway DB — 18 character rows, 12 accounts, 65 spellbook rows), and **live
  is PostgreSQL 18.4 while the dev container is 16.14**, so a live dump does
  *not* restore onto the dev box — it dies on `unrecognized configuration
  parameter "transaction_timeout"` (PG 17+). Deleting that `SET` line works, but
  the restore target's major version belongs in this checklist item, not in
  someone's head at 3am.
- [ ] Credential handling (DB password not in the repo, same pattern as `tokens.list`)
- [ ] Deploy as a non-root user (narrow `systemctl restart aurad` sudo rule) +
  passphrase or a separate unattended deploy key — see agent-access section
- [ ] GDPR applies as soon as accounts carry e-mail addresses of non-friends

Roughly an hour if done *while* building persistence; an unpleasant afternoon
retrofitted.

### Carry into any public launch

App-layer, not host-layer — these already sit in "known-accepted risks" above
and stay acceptable only while the URL is unlisted:

- [ ] Rate limiting / join-flood protection — **the likely way a playtest
  actually breaks**: once the URL reaches a Discord, one bored person with a
  script can swamp the server
- [ ] WebSocket `CheckOrigin` currently returns `true` for any origin

### Rule of thumb

**Now:** nothing. → **With persistence:** firewall + ~~backups~~ + DB closed
(backups deferred 2026-08-04 — see the checklist above; the *firewall* and
*DB closed* halves are untouched by that ruling and still owed). →
**Before public:** rate limiting + `CheckOrigin`.

## Version swap (A ↔ B)

The runbook for `plan-playtest-versions.md` D6. Version A is the game as it is; version B is
the same build with harder hostile mobs, switched on by one block in `devops/conf.json`. A
swap in either direction is one commit plus one **full** deploy. First used 2026-11-28 17:47
UTC (A → B, `464f23a4`, the PO's live test; record under Status). B was retuned on
2026-11-29 (`62bdf23f`, then `da673e13`): the block below is the live one.

### The two confs

**B** is A plus this block under `game` (values `[PLACEHOLDER]`, Q6 in the versions plan):

```json
"mob": {
  "_comment": "Version B for the playtest (plan-playtest-versions.md D1): hostile mobs deal x1.0 and have x1.3 health, and take 5 % less damage per extra player on their threat table, capped at 25 %. Remove this block for version A. [PLACEHOLDER]",
  "damageFactor": 1.0,
  "healthFactor": 1.3,
  "crowdPerAttacker": 0.05,
  "crowdCap": 0.25
}
```

**A** has no `mob` block at all: `game` holds `startZone` only. Absent keys resolve to A in
code (factors 1, crowd 0/0), so A is never written out as values. `devops/conf.json` at
`2d39f77c` is the A file.

### The swap (A → B, or back)

1. **Tree clean.** `git status` shows nothing but the conf change: `deploy.sh` builds the
   shared working tree, so another session's uncommitted work would ship too. If it is not
   clean, stop and ask the PO.
2. **Edit `devops/conf.json` only.** A → B: add the block above. B → A: remove it. Never put
   B's values in `conf.default.json` or a local conf.
3. **Commit that file alone, and push.** `chore(playtest): version B live` or
   `chore(playtest): version A live`.
4. **Ask the PO for the go**, then `ANNOUNCE` the restart in game (the cheat token stays on the
   server) if anyone is online. Q7 stands: say "a restart", not what B changes.
5. **Full deploy:** `devops/deploy.sh root@159.69.148.73`. **Never `--content-only`**: it does
   not carry conf, so the swap would silently not happen.
6. **Check the boot log** (the deploy's last 25 lines): the `🎚️ tuning knobs` line reads
   `mob.damageFactor=1 mob.healthFactor=1.3 mob.crowdPerAttacker=0.05 mob.crowdCap=0.25` for
   B, `1 1 0 0` for A. Plus the usual: TLS boot, content source `./api`, 0 ERROR, the shutdown
   flush line, `/skills` 200. A failed restart or an ERROR: report it verbatim and stop.
7. **Record it:** the time (UTC), the direction and the commit, under Status here, in the
   versions plan's ledger, and in the playtest's intake in `docs/feedback.md`. Bug reports
   (`/var/lib/state/bug-reports.jsonl`) carry timestamps, so feedback splits by the swap time.

### What a swap does and does not touch

- **No client change:** the wire is the same in A and B (`Mob.crowd_resist` reads 0 in A), so
  testers need no hard refresh, only a reconnect after the restart.
- **Characters persist** (the shutdown flushes them). Mobs respawn at boot with the new pool.
- **Nothing B-only is persisted** (no skill, item or quest exists only in B), which is what
  keeps B → A safe on an unbacked-up DB. Keep it that way (versions plan L6).

## Vertical slice release (VS5)

The runbook for `plan-vertical-slice.md` D9 (rulings R62-R74). It ships the slice to live
ahead of the playtest (R72), on version A (R71), and leaves the playtest day with one swap.

### Release (ahead of the playtest)

1. **Tree clean, HEAD verified.** `git status` clean; the Go suite 0 FAIL, `aurad -validate`
   0 on both worlds (`-debug-zones` too), vitest and typecheck green. Schema: DB none, wire
   none across VS2-VS-F1, so testers need no hard refresh beyond a normal reload.
2. **Version A:** remove the `mob` block from `devops/conf.json` (the swap runbook above,
   steps 1-3), commit that file alone: `chore(playtest): version A live`.
3. **Push**, then the **full deploy** (`devops/deploy.sh root@159.69.148.73`; the frontend
   changed, so never `--content-only`). Presence is not checkable from here: the PO
   announces if they know someone is on.
4. **Boot log:** the `🎚️ tuning knobs` line reads `1 1 0 0` (A); TLS boot, content source
   `./api`, token count 1, 0 ERROR, `/` and `/skills` 200, the served bundle is the
   deploy's build.
5. **No wipe (R63).** Harness characters: the safe dry-run `SELECT` of
   `devops/cleanup-loadbots.sql` (`devops/loadtest.md` "Cleanup") with `prefix=hrnss_` and
   `prefix=loadbot_`. A DELETE only with `aurad` stopped (the file's header), in a later
   restart window, and only if the SELECT finds rows (R70).
6. **PO smoke on live:** a fresh character joins; the border sign at the Farmlands talks;
   the city stone and the front stone show their price.
7. **Record it** under Status here and in the slice plan's §11 VS5.

### Playtest day

- **Start on A** (R71). Testers get the handout below; the PO adds the link to the
  feedback channel.
- **Halfway: swap to B** by "Version swap (A ↔ B)" above. The PO tells the testers about B
  in person (R73, settles the versions plan's Q7): the `ANNOUNCE` names a restart only.
- **Feedback** lands in `docs/feedback.md` (the PO pastes it into chat; the agent files
  it), split at the swap's UTC time. Bug reports: `/var/lib/state/bug-reports.jsonl`.
- **What to watch:** the time to level 16 (R64, Q26's 2 h), the two-player Warlord fight
  (R62), the level-14 tunnels (R66), deaths and gives-up on the route, the border signs.

### Tester handout (R74: English, text)

> **Aura playtest**
>
> Thanks for helping us test Aura, a small online game that runs in your browser. Use a
> computer with a keyboard (phones aren't supported yet): https://aura-game.duckdns.org/
>
> **Start.** Open the link, pick a name and play. If you want to come back to your
> character later, create an account; your progress carries over. There's no password
> recovery yet, so keep your password somewhere.
>
> **Goal.** You start in the Farmlands. Follow the quests, reach level 16 and ascend at an
> ascension stone: the one in the city, or the one outside the city's south gate once you
> have taken down the Orc Warlord. Ascending ends your character; you pick a reward, and
> your next character starts with it. Getting there takes about two hours. Signs mark the
> edge of the playtest area; please don't go past them.
>
> **Controls.**
> - Move: WASD or the arrow keys
> - Fight: your aura is the circle around you and hits enemies inside it. No clicking.
> - Switch auras: 1, 2, 3. Cooldown skills: Q, R, F
> - Talk to people: E, when the badge over them lights up
> - Spellbook: B (spend skill points with +). Journal: J
> - The ? button explains the rest.
>
> **Bugs.** Open the settings (gear), press *Report bug*, write what happened and press
> *Generate bug report*. Copy the text and send it to us on Discord.
>
> **Feedback.** Anything you liked, hated or got stuck on: [feedback channel].
>
> The server may restart during the test. If the game freezes, reload the page; your
> character is kept.

## Status

- ⭐ **The box now persists (step 8a, closed 2026-08-04), and it is NOT backed
  up.** PO ruling the same day: no backups for now — the live server is still a
  testing ground even though it is externally reachable, and infinite persistence
  is not the ultimate goal yet. Treat the live database as **losable**: it holds
  real accounts and characters, and nothing off-box holds a copy. Revisit is
  expected, not forgotten — see §Ops & security posture and
  `archive/plan-accounts-implementation.md` §8.
- **Security posture audited + SSH hardened 2026-07-22** (key-only SSH; cloud
  firewall deliberately deferred to step 8 — ⚑ **still owed**: the 2026-08-04
  ruling deferred *durability*, not the firewall / DB-bound-to-localhost /
  credential-handling items). See §Ops & security posture.
- **Agent access narrowed 2026-07-22** — blanket `Bash(ssh *)` replaced by
  three runbook-shaped allow rules + 8 ssh deny rules; deploys unaffected, ad-hoc
  remote commands now prompt. Rules are per-machine (file is gitignored).
- **DEPLOYED 2026-12-06, `20aac683` (baseline `ee6ec611`, the same day), PANEL-OPEN SOUND FIX:**
  full deploy (frontend only). Shipped: the spellbook and journal open sound plays again
  (PF6's level-up placeholder listed the open file under a second alias, and Pixi registers a
  file under only one alias, so the panel-open alias stayed silent). No wire change, no
  migrations, no pre-deploy dump; no announce (the playtest has not started). Live 19:03 UTC.
  Verified: TLS boot, the Warlord encounter on `world`, 48 campfires, game loop started, `/`
  and `/skills` 200, served bundle `main.7481e81b…js` = the deploy build. The shutdown flush
  line was not in the script's log tail. PO smoke on live passed 2026-12-06.
- **DEPLOYED 2026-12-06, `ee6ec611` (baseline `a62e1438`, 2026-12-06), VERTICAL SLICE VS5 RELEASE, VERSION A:**
  full deploy by the "Vertical slice release (VS5)" runbook. Shipped: VS2, VS3, SH, VS4,
  VS-F1 + the totem fix, the front stone's heir home and line (R67/R68), conversation
  paragraphs, and version A (`23dfc18b` removed B's block; B ran from 2026-11-28 17:47 UTC to
  18:52 UTC today). No wire change, no migrations, no pre-deploy dump; no announce (the
  shutdown flushed 0 live characters). Live 18:52 UTC. Verified: TLS boot, content source
  `./api`, token count 1, tuning knobs `1 1 0 0`, the Warlord encounter on `world`, 48
  campfires, game loop started, 0 ERROR (WARNs: the 4 unreachable quests + Lantern offered
  by no site, expected), one `Overload! 103%` at boot, `/` and `/skills` 200, served bundle
  `main.ad703074…js` = the deploy build. Live DB: 0 `hrnss_` characters, 140 `loadbot_` of
  775 (left, the PO's call). PO smoke owed.
- **DEPLOYED 2026-12-06, `a62e1438` (baseline `8dff3fab`, 2026-12-05), XP FEEDBACK + VERTICAL SLICE CW:**
  full deploy (backend Go changed in `232d1a9a`). Shipped: the XP feedback (purple +XP
  number, slower XP fill, death XP loss off behind the optional `game.player.deathXPLoss`,
  absent on live = off); CW (`plan-vertical-slice.md` §11 CW): bandits retuned in their files
  (every bandit in the world), the Bluff 6 → 121 spawns in camps of six, a Dire Wolf pack of
  4 in the Deep Woods; the SH plan (docs only). No wire change, no migrations, no pre-deploy
  dump; no announce (presence not checkable; the shutdown flushed 1 live character). Live
  12:11 UTC. Verified: TLS boot, content source `./api`, token count 1, skills 150, mobs 129,
  quests 39, world spawns 781 (721 + the doubled Bluff's 60), 48 campfires, game loop started,
  `/` and `/skills` 200, served bundle `main.b4964f07…js` = the deploy build, 0 ERROR, the
  same 4 "unreachable quest content" WARNs as the last boot. PO smoke join on live passed 2026-12-06.
- **DEPLOYED 2026-12-05, `8dff3fab` (baseline `25e668ae`, 2026-12-03), CHARACTER ENTRIES CE4 + CE5:**
  full deploy (backend Go changed), the review follow-ups (`plan-character-entries.md` §11): the
  Fly row's lock now comes from a generic grant-kind capability check, and a `capability`
  condition exists but no shipped content uses it, so players see no change (the Fly row still
  reads "learn Wisp Powder"). Live 11:13 UTC. No wire change, no migrations, no pre-deploy dump;
  no announce (presence not checkable beforehand; the shutdown flushed 0 live characters).
  Verified: TLS boot, content source `./api`, token count 1, skills 150, mobs 129, quests 39,
  48 campfires, game loop started, `/` and `/skills` 200, served bundle `main.1672fbc9…js` = the
  deploy build, 0 ERROR, the same 4 "unreachable quest content" WARNs as the last boot. PO smoke
  join on live passed 2026-12-05.
- **DEPLOYED 2026-12-03, `25e668ae` (baseline `1a7715d2`, 2026-11-30), CHARACTER ENTRIES CE1-CE3:**
  full deploy (backend + frontend + content), the one deploy R15 asked for
  (`plan-character-entries.md` §11): campfire Fly is locked until a character holds Wisp Powder,
  taught by Pim's Light Feet chain (level 9, Dionsburg → Fennick → Pim) or granted by an ascension
  pick at either stone; the spellbook's Character tab, the book at 30rem. ⚑ Changelog (R7): live
  characters lose free Fly until they earn it, no grandfathering. Live 23:12 UTC. No wire change,
  no migrations, no pre-deploy dump; only TLS scanner noise in the 2 h before, so no announce.
  Verified: shutdown flushed 0 live characters, TLS boot, content source `./api`, token count 1,
  the B knobs unchanged, skills 150, quests 39, ascension rewards 9, 48 campfires, game loop
  started, `/skills` 200, served bundle `main.a76ce7a7…js` = the deploy build, 0 ERROR, the same
  4 "unreachable quest content" WARNs. PO smoke join on live passed 2026-12-04.
- **DEPLOYED 2026-11-30, `1a7715d2` (baseline `da673e13`, 2026-11-29), VERTICAL SLICE PF6:**
  full deploy (frontend code + content): region music (forest on the Farmlands, Brackenfold,
  the Sorrowfen, the sub-zones, the tunnel and the saltgrass beach), the level-up burst on
  every player's token and the placeholder `levelUp` one-shot (`plan-vertical-slice.md` §11
  PF6), plus loadbot `-watch` (tool only). Version B conf unchanged. Live 21:54 UTC. No wire
  change, no migrations, no pre-deploy dump; no player activity in the 2 h before, so no
  announce. Verified: shutdown flushed 0 live characters, TLS boot, content source `./api`,
  token count 1, the B knobs unchanged (`damageFactor 1`, `healthFactor 1.3`,
  `crowdPerAttacker 0.05`), game loop started, `/skills` 200, served bundle
  `main.9c07b724…js` = the deploy build, 0 ERROR, the same 4 "unreachable quest content"
  WARNs. PO smoke join on live passed 2026-12-03.
- **DEPLOYED 2026-11-29, `da673e13` (baseline `62bdf23f`, the same day), VERSION B health
  1.3:** full deploy whose only change is `game.mob.healthFactor` 1.2 → 1.3 in
  `devops/conf.json` (PO pick after the simharness check, `plan-playtest-versions.md` §11 "B
  retune"). Live 15:35 UTC. No wire change, no migrations, no pre-deploy dump; 0 players
  online, so no announce. Verified: shutdown flushed 0 live characters, TLS boot, content
  source `./api`, the boot knobs read `damageFactor 1`, `healthFactor 1.3`,
  `crowdPerAttacker 0.05`, `crowdCap 0.25`, game loop started, `/skills` 200, 0 ERROR, the
  same 4 "unreachable quest content" WARNs. PO smoke join on live owed.
- **DEPLOYED 2026-11-29, `62bdf23f` (baseline `464f23a4`, 2026-11-28), VERSION B retuned:**
  full deploy whose only change is the B block in `devops/conf.json`: `damageFactor 1.0`,
  `healthFactor 1.2`, `crowdPerAttacker 0.05`, `crowdCap 0.25` [PLACEHOLDER] (was
  1.1 / 1.1 / 0.1 / 0.5). Live 00:59 UTC. No wire change, no migrations, no pre-deploy
  dump; 0 players online, so no announce. Verified: shutdown flushed 0 live characters,
  TLS boot, content source `./api`, the boot knobs read the new values, `/skills` 200,
  0 ERROR, the same 4 "unreachable quest content" WARNs. Superseded by `da673e13`.
- **DEPLOYED 2026-11-28, `464f23a4` (baseline `2d39f77c`, the same day), VERSION B:** full
  deploy whose only change is the B block in `devops/conf.json` (`plan-playtest-versions.md`
  D1/D6): `game.mob` `damageFactor 1.1`, `healthFactor 1.1`, `crowdPerAttacker 0.1`,
  `crowdCap 0.5` [PLACEHOLDER]. Swap started 2026-11-28 17:47 UTC, for the PO's live test
  (not the playtest). No wire change (the client is unchanged since `99253ef0`); no
  migrations; no pre-deploy dump. PO's go after the announce question. Verified: shutdown
  flushed 1 live character, TLS boot, content source `./api`, the boot knobs read B, game
  loop started, `/skills` 200, 0 ERROR, the same 4 "unreachable quest content" WARNs.
  Back to A: a commit removing the block, then a full deploy.
- **DEPLOYED 2026-11-28, `99253ef0` (baseline `90fcab23`, 2026-11-25):** full
  deploy in version A (`devops/conf.json` unchanged): vertical slice PF4 (words) and PF5
  (looks), playtest versions PV1 (difficulty multipliers), PV2 + PV2b (crowd resistance and
  its badge, all dormant in A), and the coworker's map pass `9249a8bf` (levels, density,
  quests), merged locally (`99253ef0`) and checked on the merged tree (Go 0 FAIL, vitest
  2044/0, typecheck, `-validate` 0, lang-status 0). **Wire change** (`Mob.crowd_resist`):
  testers need a hard refresh. Icon atlas repacked (208 icons, the shield). No migrations;
  no pre-deploy dump. PO's go after the announce question. Verified: TLS boot, content
  source `./api`, token count 1, 149 skills / 129 mobs / 36 quests, 48 campfires in 7
  zones, the boot knobs read A (`damageFactor 1`, `healthFactor 1`, crowd 0/0), shutdown
  flushed 0 live characters, `/skills` 200, client bundle `runtime.d9a2f724…js` /
  `vendors.b5583220…js` served (= the build). 0 ERROR; 4 WARN, all "unreachable quest
  content" (`bears-at-the-walls`, `he-who-cried-wolf`, `the-lost-lamp`, `the-strays`
  offered by no conversant), present before the merge too, not from this deploy. PO smoke
  join on live owed.
- **DEPLOYED 2026-11-25, `90fcab23` (baseline `e9c30279`, 2026-11-22):** full
  deploy: vertical slice PF1 (rules and bugs), PF2 (quests, teachers, map batch) and
  PF3 (the HUD), plus five pushes since the baseline (`037c74c2` flyer immunity,
  `23060f46` map fixes, `34da212b` blend-mask re-bake, `77028018` Hans's wolf quest
  retired, `bc58a9cb` NPC and spawn adjustments). No wire change; a hard refresh
  loads the new client. No migrations; no pre-deploy dump. PO's go after the
  announce question. Verified: TLS boot, 48 campfires in 7 zones, the game loop
  started, no WARN/ERROR in the last 25 log lines (the flush and content-source
  lines were not read), new client bundle `main.40b46266…js` served, `/skills` 200,
  `icons/icons.json` carries the four HUD tile icons. PO smoke join on live passed
  2026-11-25.
- **DEPLOYED 2026-11-22, `e9c30279` (baseline `200a5046`, 2026-11-21):** full
  deploy: ascension ceremony AC3 (the heir home) and vertical slice VS1 (the city
  stone opens at 12, its line reworded EN + DE). Wire changed (AC3's
  `ConversationOption.place`) → hard refresh required. No migrations; no pre-deploy
  dump. PO's go: announced or nobody online. Before it: the bundle validated with
  the live conf (0 findings). Verified: TLS boot, 48 campfires in 7 zones, the game
  loop started (the last 25 log lines only: the WARN count and the flush line were
  not read), new client bundle `main.674e7673…js` served, `/skills` 200, `/lang`
  serves the new stone line in both languages. PO smoke join on live owed (the
  playthrough).
- **DEPLOYED 2026-11-21, `200a5046` (baseline `891dc7aa`, 2026-10-28):** full
  deploy of 35 commits: entity presentation EP2 + EP3, the Torch / Belt Lantern
  change, campfire traits CT1-CT3, bug report BR1 + BR2, the forest region music,
  quest icons QI1, the ascension ceremony AC1 + AC2 (their joint PO look passed
  2026-11-20). Wire changed (EP2/EP3, QI1, AC2) → hard refresh required. No
  migrations; no pre-deploy dump. No announcement (nobody online: `💾 flushed 0
  live character(s)`). Icons from `frontend/icons-prebuilt/` (repacked locally
  2026-11-20, the AC2 busts included). Verified: content source `./api`, token
  count 1, TLS boot, 48 campfires in 7 zones, no ERROR, the same two WARNs
  (`the-lost-lamp`, `the-strays`), new client bundle `main.95e5703a…js` served,
  `/skills` 200. BR2's path check passed: `🐞 bug reports are saved` at
  `/var/lib/state/bug-reports.jsonl`. PO smoke join on live owed.
- **DEPLOYED 2026-10-28, `891dc7aa` (baseline `654fd239`, 2026-10-24):** full
  deploy carrying appearance C6 (player corpses as medallions, placeholder skull,
  PO look owed), the Deep Woods W1-W3 and Sorrowfen (zone 7) content with frog
  camouflage and patrol stops, the widened kobold cave, the city-hub layout and
  roof kit, the one-screen account creation, the early-game dialogue pass and the
  spellbook/journal sounds. Wire changed (`server.fbs`: EntityTypes 154-160,
  `Resource` +`tint` +`portrait` +`ring`, the Camouflage applied-effects bit) →
  hard refresh required. No migrations; no pre-deploy dump. No announcement
  (nobody online: `💾 flushed 0 live character(s)`). Shipped with one new Go red
  besides the known Passages + C1b pins: `TestGuardrails_ArchetypeTrade` on the
  SpiderQueen (12.73× HP, pays on no axis), from `a1c443a2`; PO chose to deploy.
  Verified: content source `./api`, token count 1, TLS boot, 48 campfires in 7
  zones, no ERROR, two WARNs (unreachable quests `the-strays`, cleanup.md #7, and
  `the-lost-lamp`, same locally), new client bundle `main.75fde802…js` served,
  `/skills` 200. PO smoke join on live owed.
- **DEPLOYED 2026-10-24, `654fd239` (baseline `d9be8020`, 2026-10-22):** full
  deploy carrying appearance C5b + C5c, EP1 (the state ring), the city-assets
  prop kits K1-K7 (the city walls included), the trodden-earth town ground, the
  PONETI Camp button and the localized speech-bubble fix. Wire changed
  (`server.fbs`: new EntityTypes, `GameState` fields) → hard refresh required.
  No migrations; no pre-deploy dump. No announcement (nobody online:
  `💾 flushed 0 live character(s)`). Verified: content source `./api`, token
  count 1, TLS boot, 46 campfires placed, no ERROR, one known WARN
  (`the-strays`, cleanup.md #7), new client bundle `main.3eb64446…js` served,
  `/skills` 200. PO smoke join on live passed.
- **DEPLOYED 2026-10-22, `d9be8020` (baseline `59780288`, 2026-10-20):** full
  deploy carrying appearance C4 (the in-game picker) and C5 (ownership and
  unlocks), Short Spear + Spear Throw taught by Henrik, passives leaving the buff
  tray, the fire-less west-road spawn with the Hermit's greeting, and the Hermit
  no longer teaching FirstAid. Wire changed (`SelectAppearance` client message,
  `CharacterState` +2, `GameState` +1, `ConversationLock` +1 field +1 kind) → hard
  refresh required. No migrations; no pre-deploy dump. No announcement (nobody
  online: `💾 flushed 0 live character(s)`). Verified: content source `./api`,
  token count 1, TLS boot, 46 campfires placed, no ERROR, one known WARN (the
  parked `the-strays` quest is offered by no conversant, cleanup.md #7), new
  client bundle `main.ad215af6…js` served, `/skills` 200. PO smoke join on live
  passed.
- **DEPLOYED 2026-10-20, `59780288` (baseline `82044c23`, deployed 2026-10-14
  but never logged here; nothing between 2026-08-18 and 2026-10-14 is
  logged):** full deploy carrying appearance C1-C3, the campfire menu and
  passages P2-P6 (merged that day). Wire changed (`Character` +4 fields across C3
  and the campfire menu, passages' `Passage` EntityType and exit fields) → hard
  refresh required. **One new migration, `000004_appearance`** (`characters.ring`
  + `appearance_unlocks`, additive), auto-applied at boot; no pre-deploy dump
  (additive schema, losable-DB ruling). Verified: TLS boot, 46 campfires placed,
  new client bundle `main.f6b291d5…js` served, `/skills` 200, Campfire in the live
  `/mobs` catalog. PO smoke join on live owed.
- **DEPLOYED 2026-08-18, `f5949100` (baseline was `9c3d1c5b`, 2026-08-07):** the
  ascension + CC/retaliation + effect-types C1–C4 + portal-spells + code-health
  stack, both-sides deploy (FlatBuffers changed: `ConversationOption.skill_id`
  added, legacy `EntityType` values removed → hard refresh required; nobody was
  connected). **No new DB migrations** (000001/000002 already live; `store.Migrate`
  no-op). Pre-deploy `pg_dump` taken with aurad stopped (flush confirmed, 0 live)
  and pulled off-box to `devops/aura-backup-predeploy-20260818.sql` (397 KB;
  restore test skipped — zero schema delta, decision recorded). ⚑ **That dump was
  DELETED 2026-08-19 (PO: "live works fine, I'd prefer to just remove it") and was
  never committed** — it held real accounts and password hashes, so git was the
  wrong home for it. Its only job was rolling this deploy back; the deploy is live
  and PO-verified, and the standing ruling is that the live DB is losable. Nothing
  now exists to restore from, which is the deliberate posture, not an oversight. Verified: boot
  0 WARN/0 ERROR, census 102 skills/60 mobs, new client bundle
  `main.eb1f8f84…js` served. **PO smoke check on live passed 2026-08-18.**
- **DEPLOYED + LIVE + PO-VERIFIED 2026-07-21, `a7a2267d`:** `https://aura-game.duckdns.org/`
  (Hetzner CX23 `159.69.148.73`, systemd `aurad`, LE cert, `-content ./api`).
  §A–§D complete: machine checks green incl. live Playwright join smoke, PO
  played live ("everything worked, we can play", translated).
- **Ops quick-ref:** full update `devops/deploy.sh root@159.69.148.73`;
  map/content only `devops/deploy.sh root@159.69.148.73 --content-only`;
  logs `ssh root@159.69.148.73 journalctl -u aurad -f`. ⚑ **Restarts no longer
  wipe characters** (persistence live since 8a chunk 4) — but `aurad` flushes
  live characters on shutdown, so still `ANNOUNCE` before a restart and give the
  shutdown its moment (`💾 flushed N live character(s) for shutdown`). Cheat
  token: server `/opt/aurad/tokens.list` only, never in the repo.
