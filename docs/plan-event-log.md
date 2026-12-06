# Plan: Event log: one JSON line per gameplay event, so a playtest can be read afterwards

**Status: DESIGNED 2026-12-06 (planning session, PO in chat). R1 RULED, D1-D10 PROPOSED,
nothing built.** Open PO calls in §7. 2 chunks (§5); E1 can start once the plan is
approved, and should land before the next playtest.

**Owns:** the gameplay event file (`events.jsonl`) and its writer. **Builds on:** the bug
report file pattern (`plan-bug-report.md`: a JSONL file in `/var/lib/state`, path from the
conf, read with `jq`). **Answers:** `feedback.md` PT-1206 S8 (logging gaps the playtest pull
ran into) and the sender half of S7 (chat and cheats carry no sender). **Leaves alone:** the
`slog`/journald diagnostic log (it stays as it is; operational lines keep going there).
**Schema (as designed):** DB none · wire none · conf +1 optional key (`server.eventLogPath`)
· content none · lang none.

⚑ Line references pinned 2026-12-06 at `25ed7eac` (main); re-verify before relying on them.

---

## 1. What this is

The 2026-12-06 playtest pull (PT-1206 S1-S8) had to reconstruct the session from journald,
a read-only DB query and the bug report file. Several questions from the runbook's "what to
watch" could not be answered:

- **No level-up line:** the time to level 16 (the stone) is unknown (S2 could only bound it
  through milestone unlock lines).
- **Deaths carry no killer and no place:** 33 deaths, counts only.
- **Chat and cheats carry no sender:** the spam account was inferred (S7), the REVEALMAP
  user is unknown.
- **No data on the tunnels at 14 or the border signs**, and no way to see where players
  gave up.

The fix is a second, separate log: **one JSON object per line for every gameplay event**,
written to its own file, never mixed with diagnostics, kept as long as we keep the file.

### 1.1 What already exists and is reused

- **`log/slog`** is set up in `backend/pkg/logging/logging.go` (tint on a TTY, JSON
  otherwise, to stderr → journald live). About 200 call sites, almost all operational.
- **Gameplay lines today** (plain `log.Printf`, free text, journald only):
  join `sys/state.go:1035`, reconnect `:1179/:1199`, logout `:843`, death `:1227` (name only),
  respawn `:872`, revive `:1430`, chat `sys/chat/system.go:89` (text, no sender), cheats
  `sys/cmd/cmd.go:477-502` (command, no sender), ascension `sys/persist.go:202-208`,
  milestone and combination unlocks `model/player/player.go:1503/:1523` (slog), the Warlord
  kill `encounter/warlord.go:217` (slog). They stay; the event log does not replace them.
- **The bug report writer** (`accounts/bugreports.go:77` `OpenBugReportLog`): path from conf
  (`server.bugReportsPath`), opened at boot so a bad path fails the boot, `O_APPEND`, 0600,
  size cap. The event writer copies this shape.
- **XP seams:** every XP grant goes through `player.AddExperience` (`player.go:1310`), which
  already derives the level change. Kill XP is awarded per participant in
  `mob.rewardPlayer` (`model/mob/mob.go:2643`); quest/interaction XP in
  `sys/interaction.go:1546`; the XP cheat in `sys/cmd/cmd.go:108`.
- **Nothing records a killer today:** no "last damage source" exists on a player (grep
  `killer|lastAttacker` finds nothing). D6 adds it.

---

## 2. PO rulings (2026-12-06)

**R1: a separate gameplay event file in JSONL, beside the bug reports (option 2 of four).**
The PO chose it over slog lines in journald (mixed with diagnostics, rotated away), a
Postgres events table (migration, DB writes from the tick, the live DB is not backed up) and
a log stack (Loki/Grafana or hosted; too much for one box). PO: "yes, write the plan doc".

---

## 3. Design

### D1 - One package, one call [proposed]

A new package `backend/pkg/aura/eventlog` with one entry point:

```go
eventlog.Emit(kind string, fields map[string]any)   // or a small typed struct per event
```

Any system calls it; it never blocks and never fails the caller. When no path is
configured, `Emit` is a no-op (tests, local runs without the key).

### D2 - Never write from the tick [proposed]

`Emit` stamps the time and pushes the event into a buffered channel (capacity 4096
[PLACEHOLDER]). One writer goroutine encodes and appends. **A full channel drops the event
and counts it**; the count goes out on the next `heartbeat` (D8) as `dropped`. The game loop
never waits on disk. Shutdown drains the channel before closing the file (beside the
character flush in `cmd/aurad/shutdown.go`).

### D3 - The file [proposed]

- Path from conf: **`server.eventLogPath`, optional** (absent or empty = event log off).
  `devops/conf.json` sets `/var/lib/state/events.jsonl` (the only directory the live
  `DynamicUser` service can write; see memory "Bug report").
- **One file per UTC day**: `events-2026-12-07.jsonl` beside the configured name. Old days
  are never deleted by the server; the PO or the agent clears them by hand.
- Opened at boot like the bug report file: a configured path aurad cannot write fails the
  boot.
- 0600, `O_APPEND`.

### D4 - The line [proposed]

Every line carries the same head, then the event's own fields:

```json
{"t":"2026-12-07T19:03:12.481Z","boot":1765134190,"ev":"mob_kill","char":4711,"name":"Brakka", ...}
```

- `t`: wall time, UTC, milliseconds.
- `boot`: the server's start time (unix seconds), the same for every line of one run. It
  ties a line to its `server_start` (D5), so version A vs B is a `jq` join, not a guess.
- `ev`: the event kind (D5).
- `char` + `name`: the character id and name, on every player event. **Never an IP, an
  email or an account login name.** The account id is only on `session_start`.

### D5 - The events [proposed]

E1 (the S8 gaps first):

| `ev` | Fields | Seam |
|---|---|---|
| `server_start` | commit (`debug.ReadBuildInfo` `vcs.revision`, empty if absent), content source, debug zones, the tuning knobs already printed at boot (mob damage/health factor, crowd keys) | `cmd/aurad/aurad.go` beside the "tuning knobs" slog line |
| `session_start` | account id, level, xp, `fresh` (new character) or `reconnect`, position | `sys/state.go` join + reconnect |
| `session_end` | level, xp, seconds in session, `reason` (logout / disconnect / stash expired / ascended) | `sys/state.go` logout, stash expiry; `sys/persist.go` ascension |
| `mob_kill` | species, mob level, tier, position, fight seconds (first damage to death), `credited`: list of `{char, xp}` | `mob.go` reward fan-out |
| `xp_gain` | amount, `source` (kill / quest / interaction / cheat), total after | each `AddExperience` caller passes its source |
| `level_up` | from, to, character age in seconds of play (D7) | `player.AddExperience` |
| `player_death` | level, position, killer species + level (D6), xp lost | `sys/state.go` `handleDeath` |
| `respawn` / `revive` | position, campfire id for respawn | `sys/state.go` |
| `quest_stage` / `quest_done` | quest id, stage id | quest ledger accept/advance/complete |
| `chat` | text | `sys/chat/system.go` (adds the sender S7 lacked) |
| `cheat` | command line, `ok` | `sys/cmd/cmd.go` (adds the sender) |
| `heartbeat` | players online, mean and max tick ms over the minute, `dropped` events | game loop, once a minute [PLACEHOLDER] |

E2 (where players go, what they build):

| `ev` | Fields | Seam |
|---|---|---|
| `skill_unlock` | skill id, `how` (milestone / kill drop / teach / combination / ascension) | the unlock paths, incl. `player.go:1503/:1523` |
| `skill_spend` / `equip` | skill id, new level / slot | `sys/equip/equip.go` |
| `campfire_discover` / `campfire_bind` | campfire id | the campfire menu |
| `passage_use` | passage id, from → to | the passage system |
| `border_sign` | sign id (the first time a character comes in range, per session) | the `PlaytestBorder` call-out |
| `ascension` | stone id, level, picks | `sys/skills.go` ceremony + `sys/persist.go` result |
| `encounter_start` / `encounter_end` | encounter id (Warlord), characters present, seconds, `won`/`wiped`/`reset` | `encounter/warlord.go` |

**Not in scope:** position sampling (a breadcrumb trail per player), damage-per-hit lines,
a reader UI or dashboard, shipping the file anywhere. A `jq` cheat sheet (§4) is the reader.

### D6 - Who killed you [proposed]

The player keeps one small field: the entity that last took health from them (species +
level for a mob, `self`/`environment` otherwise), set where damage is applied. `handleDeath`
reads it. Last hit wins; no damage share table (YAGNI).

### D7 - Time played per character [proposed]

`level_up` wants "how long did this take". The DB has no play time column, and adding one
is a schema change. Instead the line carries **session seconds** and the reader sums
`session_end` seconds per character (the log covers the whole playtest). No DB change.

### D8 - Heartbeat, not per-tick stats [proposed]

One line a minute with players online and tick timing is enough to put a lag complaint
next to a player count. The existing `inputstats` slog line stays where it is.

### D9 - Names, not ids, for content [proposed]

Species, quest, stage, skill, campfire and passage fields use the authored content id
(the string in `api/`), never a runtime numeric id, so a line reads the same after a
content reload or a restart.

### D10 - Privacy [proposed]

The file holds character names, character and account ids, chat text and positions. It
lives only on the server, is 0600, and is never sent anywhere by the server. Chat text is
in it because S7 needed it; Q3 asks whether to keep it.

---

## 4. What changes for the reader

A short section in `docs/plan-playtest-deploy.md` (or a new `docs/manual-event-log.md`,
Q4) with the pull and a few `jq` lines, e.g.:

```bash
scp root@<host>:/var/lib/state/events-2026-12-07.jsonl /tmp/
jq -c 'select(.ev=="level_up" and .to==16)' events-*.jsonl              # who reached the stone, when
jq -r 'select(.ev=="player_death") | [.name,.killer,.x,.y] | @tsv' ...  # where people die
jq -s 'map(select(.ev=="session_end")) | group_by(.char) | map({name:.[0].name, s:(map(.seconds)|add)})' ...
```

---

## 5. Chunks

| # | Chunk | Contents | Size |
|---|---|---|---|
| **E1** | Writer + the S8 gaps | `eventlog` package (D1-D4), conf key, boot open + shutdown drain, the E1 events of D5, the killer field (D6), the reader section (§4) | M |
| **E2** | Where players go | the E2 events of D5 | S |

### E1 - Writer + the S8 gaps
- **Needs first:** plan approval.
- **Schema:** DB none · wire none · conf +1 optional key · content none · lang none.
- **In-game (PO):** play ten minutes locally with the key set: kill a few mobs with a second
  character nearby, level up, die to a mob, chat, run one cheat, log out. Then read the
  file: every one of those is a line, with your character's name and the killer's species.

### E2 - Where players go
- **Needs first:** E1.
- **Schema:** DB none · wire none · conf none · content none · lang none.
- **In-game (PO):** discover and bind a fire, take a passage, walk to a border sign, spend a
  skill point, equip; each is a line. The Warlord fight (two players, debug world) writes
  start and end.

---

## 6. Test strategy

- **Go, red first** (`eventlog` package): an event emitted is one valid JSON line with the
  head fields; a full channel drops and counts, never blocks (emit N+1 into capacity N with
  the writer stopped); shutdown drains every queued line; the day rollover opens a new file
  at 00:00 UTC (injected clock); an empty path makes `Emit` a no-op and opens nothing.
- **Go, per seam:** a test sink (swap the writer for a slice) and one test per E1 event at
  its seam: a two-player kill credits both with their XP; an XP grant across a level writes
  `xp_gain` then `level_up`; a death by a mob names that species; chat and cheat lines carry
  the sender.
- **Allocation:** the idle-loop alloc pins (`*_alloc_test.go`) stay green with the log off;
  measure allocations per `Emit` with it on and record them in the ledger.
- **Verify harness:** one leg that boots with the key set, joins, kills, and reads the file.
- **PO:** the in-game checklists in §5.

---

## 7. Open PO calls

- **Q1 - Event list.** Is §D5 the right list, and the right E1/E2 split? *Proposed: as
  written; E1 is exactly the S8 gaps.*
- **Q2 - Retention.** One file per day, never deleted by the server. *Proposed: yes; clear
  by hand after a playtest is triaged.*
- **Q3 - Chat text.** Keep chat text in the event log (moderation, S7), or the sender only?
  *Proposed: keep the text.*
- **Q4 - Where the `jq` lines live.** *Proposed: a section in `plan-playtest-deploy.md`'s
  runbook, where the pull already happens; a manual only if it grows.*
- **Q5 - Timing.** Build E1 before the next playtest (a week or more out), ahead of audio C1?
  *Proposed: yes, E1 only; E2 if there is time.*

---

## 8. Landmines

- **L1 - A required conf key breaks every gitignored `conf.json` copy** (memory "Bug
  report"). The key is optional; absent means off.
- **L2 - The live service writes only `/var/lib/state`** (`DynamicUser`,
  `devops/aurad.service:21`). Any other path fails the boot (by design, D3).
- **L3 - The idle loop is allocation-pinned** (memory "Idle-loop allocation fix"). `Emit`
  with the log off must not allocate; a `map[string]any` per call does, so the off path
  returns before building anything, or events are small structs.
- **L4 - Kill XP is participation-based** (`mob.go` comment, `plan-xp-formula.md` L3): a
  gray kill worth 0 XP still credits. Log every credited player, `xp: 0` included; do not
  hook the log inside `AddExperience`'s `xp == 0` early return for the kill line.
- **L5 - `AddExperience` has several callers** (kill, interaction, quest, cheat). `xp_gain`
  needs the source from each; grep every caller, not just the kill path.
- **L6 - Ascension ends a session on a worker** (`sys/persist.go:215`
  `endAscendedSession`). The `session_end` and `ascension` lines must come from the tick
  side, not the DB goroutine, or they race the writer's ordering (harmless) and the player
  object (not harmless).
- **L7 - `vcs.revision` is only embedded when the binary is built inside a git checkout.**
  Check what `devops/deploy.sh` builds from; an empty commit field is allowed, not a bug.
- **L8 - Gameplay lines in journald stay.** Do not delete the existing `log.Printf` join and
  death lines in this plan; the PT-1206 pull method still uses them.

---

## 9. Schema impact

- **DB:** NONE (D7 avoids a play time column).
- **Wire:** NONE.
- **Conf:** +1 optional key `server.eventLogPath` (set in `devops/conf.json` and
  `devops/bundle/conf.json`, documented in `conf.default.json`).
- **Content / zone format / lang:** NONE.

---

## 10. Cross-references

- `docs/feedback.md` PT-1206 S1-S8 (the pull this answers).
- `docs/plan-bug-report.md` (the file pattern), `docs/plan-playtest-deploy.md` (the runbook).
- `docs/plan-playtest-versions.md` (A/B; `server_start` records the knobs that tell them apart).

---

## 11. Chunk ledgers

(none yet)
