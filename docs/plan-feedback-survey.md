# Plan: Feedback survey: players answer a few fixed questions in the game, we keep one line per answer set

**Status: DESIGNED 2026-12-06 (planning session, PO in chat). R1-R5 RULED, D1-D9 PROPOSED,
nothing built.** Open PO calls in §7. 1 chunk (§5); FS1 can start once the plan is approved.
Not for the upcoming playtest (R5).

**Owns:** the "Give feedback" entry in the settings panel, the survey panel, the v1 question
list, `POST /api/feedback` and the server's feedback file. **Builds on:** `plan-bug-report.md`
(BR-D1 the settings entry, BR-D10/D11 the route guards, BR-D12 the file), the panel
exclusivity family (`plan-ui-pass.md` C2). **Amends:** `bugreports.go` (its file + cap +
rate-limit half becomes shared, D5; behaviour unchanged). **Supersedes:** nothing.
**Schema (as designed):** DB none · wire none (HTTP JSON, not FlatBuffers) · conf none ·
content none · lang +~19 frontend keys (en + de).

⚑ Line references pinned 2026-12-06 at `5bbcbc63` (main); re-verify before relying on them.

---

## 1. What this is

For the playtest we ask open questions out loud. In general, though, we want a way to ask
every player the same few questions inside the game and keep their answers, so answers from
different people can be compared ("3 of 8 got lost"). The PO asked how hard this is if kept
simple; the answer was "one chunk, because the bug report already built the hard half".

The whole design in one sentence: **a "Give feedback" button in the settings panel opens a
panel built from one client-side question list (scale 1-5 or text, every question optional);
Submit posts the answers to `POST /api/feedback`, which reuses the bug report's guards and
appends one JSONL line per submission, stamped with the account and character from the
session.**

### 1.1 What already exists and is reused

- **The settings panel's bug group** (`game-settings/assets/settings.partial.html:111-124`,
  wired from `GameSettingsUI.ts:61` via `BugReport.setupForm`): the gear is reachable in the
  world and on the start screen.
- **A panel outside the HUD** (`bug-report/assets/bugReport.html`, `BugReport.ts`): own
  section, X + Esc + DONE close it, `preventShortcutPropagation` on every input,
  `pointerdown` handlers, `PanelExclusivity.register` (`PanelExclusivity.ts:19-20`).
- **The route guards** (`accounts/bugreports.go:222-284`): `requireCaller` before the body is
  read, `MaxBytesReader` cap (`server.go:225-229`), raw UTF-8 check before decoding,
  `DisallowUnknownFields`, `cleanReportText` (control characters stripped), the character id
  from `Sessions.Live`, refusal codes `rate_limited` / `reports_full` (`respond.go:40-41`).
- **The file** (`bugreports.go:61-160`): append-only, `0600`, one `Write` per record behind
  a mutex, a byte ceiling with a one-time warning, a per-account burst + daily rate limit in
  memory, a random hex id per record.
- **The client call** (`AccountsApi.ts:391-396`, `reportBug`) and the refusal-to-note
  mapping (`ReportText.ts`, `savedCopyLine`).
- **The live file location:** `devops/conf.json:6` puts bug reports in
  `/var/lib/state/`, the only durable place the `DynamicUser` unit may write.

## 2. PO rulings (2026-12-06)

- **R1 - The smallest shape.** One settings-panel button, a client-side question list
  (scale 1-5 or text), a POST appending a JSONL line. Why: it is the version that fits one
  chunk. **Not in scope:** opening the survey automatically, a DB table, a results page,
  changing questions without a deploy.
- **R2 - The file sits next to the bug report file; no new conf key.** Why: a new required
  conf key breaks every gitignored `conf.json` copy (BR2's finding); the bug report path
  already names a writable directory, on live `/var/lib/state/`.
- **R3 - Repeats are allowed; the newest submission per account wins when reading.** Why:
  no server state to keep, and the rate limit already stops spam.
- **R4 - Survey v1 carries the debrief questions plus two scales** (wording in D8).
- **R5 - Not for the upcoming playtest.** The playtest uses open questions asked out loud;
  this is the general tool for later.

## 3. Design

### D1 - The entry [proposed]

A new group in the settings panel under "Bugs": heading **Feedback**, one button **Give
feedback**. It opens the survey panel (D3), which closes the settings panel through the
family (`PanelExclusivity.notifyOpened('feedback')`, a new `PanelId`). The button is there
on the start screen too, like "Report bug"; a signed-out send gets a note (D3), not a hidden
button.

### D2 - The question list lives in the client [proposed]

One module, `frontend/src/features/feedback-survey/logic/Survey.ts`:

```ts
export const SURVEY = {
    id: 'v1',
    questions: [
        {id: 'fun', kind: 'scale'},
        {id: 'play-again', kind: 'scale'},
        {id: 'about', kind: 'text'},
        ...
    ],
} as const;
```

Each question's text is `survey.<surveyId>.<questionId>` in `frontend.arb` (en + de). The
server does not know the questions: it checks only the answers' shape (D4). Why: one source
of truth, and a new question is a client change plus two strings.

**The versioning rule (one rule, no machine):** a question id is never reused for a
different question. Rewording that changes the meaning, or removing questions, bumps the
survey id (`v2`); adding a question or fixing a typo does not.

### D3 - The panel [proposed]

Its own section, rendered like `bugReportPanel`: a title, the questions in order, then
**Send** and **Close**, X top right, Esc closes.

- **Scale question:** the label, then five buttons `1 2 3 4 5` with one shared pair of end
  labels under them ("not at all" / "very much", Q1). Pressing the selected button again
  clears it.
- **Text question:** the label, then a textarea with `maxlength` = the server cap (D4).
- **Every question is optional.** Send is disabled until at least one is answered. A text
  answer that is only whitespace counts as unanswered and is not sent.
- **After Send:** on success the panel shows "Thank you!" and clears its answers; on a
  refusal it keeps the answers and shows a note, mapped as the bug report does
  (`signed-out`, `rate-limited`, `offline`, `refused`; new strings, the same mapping
  function).
- All labels go in through `t()` and `textContent`, never `innerHTML`.

### D4 - The request and its checks [proposed]

`POST /api/feedback`, logged in:

```json
{"survey": "v1", "answers": [{"id": "fun", "scale": 4}, {"id": "about", "text": "..."}]}
```

The server refuses (400 unless noted) when:

1. the caller is not logged in (401, before the body is read);
2. the body exceeds **64 KiB** [PLACEHOLDER] (413);
3. the raw body is not valid UTF-8, or has an unknown field anywhere;
4. `survey` or an answer `id` is not a slug (a-z, 0-9, `-`) of at most **32** characters
   [PLACEHOLDER];
5. there are 0 answers or more than **12** [PLACEHOLDER], or two answers share an id;
6. an answer has both `scale` and `text`, or neither;
7. a `scale` is outside **1-5** [PLACEHOLDER];
8. a `text` is longer than **1000** characters [PLACEHOLDER] (413) or empty after cleaning.

Text goes through `cleanReportText`. The identity is the token's; the body names none.
Success is `201 {"id": "<hex>"}`.

### D5 - One shared append-only log, two instances [proposed]

The file half of `BugReportLog` (open, size, ceiling, one `Write` per line behind the mutex,
the per-account rate limit, the id) moves into one unexported type in `accounts`, say
`recordLog`, which takes its limits at open and appends any JSON-marshalable record.
`BugReportLog` and the new `FeedbackLog` are thin wrappers that build their own record.
Each instance keeps its own rate-limit budget: sending feedback never uses up bug reports.

Feedback limits: **3 per 10 minutes, 10 per day** per account, file ceiling **50 MiB**
[PLACEHOLDER all]. Refusals reuse `rate_limited` and `reports_full` (L7).

Why extract rather than copy: the guards are the security-relevant part (BR-D11), and two
copies would drift. The bug report's existing tests are the net for the move.

### D6 - The file location [proposed]

`feedback.jsonl` in `filepath.Dir(server.bugReportsPath)`, opened at boot next to the bug
report file (`cmd/aurad/accounts.go:71`); a failure to open fails the boot, as BR does. The
boot logs its path. Locally that is `backend/feedback.jsonl` (gitignored like
`bug-reports.jsonl`, `.gitignore:11`); on live `/var/lib/state/feedback.jsonl`.

### D7 - The record [proposed]

One line per submission:

```json
{"id":"…","received_utc":"2026-12-06T18:00:00Z","account_id":12,"character_id":34,
 "survey":"v1","answers":[{"id":"fun","scale":4},{"id":"about","text":"…"}]}
```

`character_id` is omitted when the account has no character in the world (start screen).
Reading, newest per account (R3):

```bash
jq -s 'group_by(.account_id) | map(max_by(.received_utc))' /var/lib/state/feedback.jsonl
```

### D8 - Survey v1 (R4) [proposed; wording is a PO look]

| id | kind | English |
|---|---|---|
| `fun` | scale | How much fun did you have? |
| `play-again` | scale | How likely are you to play again? |
| `about` | text | After your first minutes, what did you think the game was about? |
| `confused` | text | When were you confused or lost? |
| `bored` | text | When were you bored, or when would you have stopped? |
| `kept-going` | text | What made you want to keep going? |
| `anything-else` | text | Anything else you want to tell us? |

The fifth debrief question ("would you play again, why") is covered by the `play-again`
scale plus `anything-else`. German lands in the same change (`docs/manual-localization-de.md`).

### D9 - What the player is told [proposed]

The panel's intro line: "Your answers are saved with your account. You can send them again
any time; we read the newest." Nothing else; no promise about who reads them.

## 4. What changes for the author

Adding or changing a question: edit `Survey.ts` and the two `frontend.arb` files, follow the
versioning rule in D2, full deploy (the client is rebuilt). Reading answers: `jq` on the file
(D7), on live over ssh like the bug reports.

## 5. Chunks

| # | Chunk | Contents | Size |
|---|---|---|---|
| FS1 | The survey, end to end | D1-D9: shared log extraction, `FeedbackLog`, `POST /api/feedback`, the panel, survey v1, en + de | M |

### FS1 - The survey, end to end

**Needs first:** plan approval. Nothing else.

**Deliverables:**
1. `accounts`: extract `recordLog` from `BugReportLog` (D5) with the bug report tests
   unchanged and green; add `FeedbackLog`, the `/api/feedback` handler (D4) and its body cap
   in `withCORS`.
2. `cmd/aurad/accounts.go`: open `feedback.jsonl` beside the bug report file (D6), pass it to
   the server config; `server.go` refuses a nil log like `BugReports`.
3. Client: `feedback-survey/` (`Survey.ts`, the panel HTML + LESS + logic), the settings
   group (D1), `PanelId 'feedback'`, `AccountsApi.sendFeedback`.
4. Lang: the keys in en + de (`survey.*`), `UPDATE_LANG` not needed (frontend only), but the
   frontend lang completeness test must pass.
5. `.gitignore`: `feedback.jsonl`.

**Schema:** DB none · wire none · conf none · content none · lang +~19 frontend keys.

**In-game (PO):**
- Settings → Give feedback opens the panel; the settings panel closes.
- WASD typed into a text answer does not move the character; Esc closes the panel.
- Send is grey until one answer is given; a scale button pressed twice clears.
- Send shows "Thank you!"; the line appears in `backend/feedback.jsonl` with your account
  and character.
- Send again within a minute: works; the fourth within 10 minutes shows the rate-limit note.
- From the start screen (no character in the world): the line has no `character_id`.
- German UI: every label is German.

## 6. Test strategy

- **Go, red first** (`accounts`, mirroring `bugreports_endpoint_test.go`): 401 without a
  token; unknown field refused (top level and inside an answer); survey id not a slug; 0
  answers; 13 answers; a duplicate id; both `scale` and `text`; neither; scale 0 and 6
  refused, 1 and 5 accepted; text at 1000 accepted, 1001 refused; whitespace-only text
  refused; control characters stripped from the stored text; `character_id` present in the
  world and absent outside; the rate limit at the 4th send in the burst window; the feedback
  budget does not touch the bug report budget; the record round-trips through `jq`-style
  decoding.
- **Go, the refactor net:** `bugreports_test.go` and `bugreports_endpoint_test.go` pass
  without edits after D5.
- **Go, boot:** the feedback file opens beside a given bug report path (a temp dir).
- **Vitest:** `Survey.ts` pins: question ids unique and slugs, survey id a slug, every
  `survey.<id>.<q>` key present in en and de `frontend.arb`; the pure answer collector drops
  whitespace-only text and cleared scales and returns nothing when nothing is answered.
- **Verify harness:** one leg (a new `.claude/skills/verify/fs1-feedback-survey.mjs`): join,
  open settings, open the survey, answer one scale and one text, Send, read the new line from
  the file, check the account id.
- **PO look:** the §5 In-game list, and the German wording.

## 7. Open PO calls

- **Q1 - Scale end labels:** one shared pair ("not at all" / "very much") for every scale,
  or a pair per question? Proposed: shared (both v1 scales read fine with it).
- **Q2 - The German wording** of D8 and D9: a PO look after FS1, like BR's strings.
- **Q3 - Where the survey is announced** (Discord, a line in the help panel): out of scope
  here; proposed: nothing in the game until we actually want answers.

## 8. Landmines

- **L1 - Keys typed into a textarea must not drive the game:** `preventShortcutPropagation`
  on every input and button (BR-L1, `BugReport.ts:37`).
- **L2 - `pointerdown`, never `click`,** on every button (CLAUDE.md, `MouseManager`).
- **L3 - Esc inside a textarea** must close the panel itself (BR-L3, `BugReport.ts:56-62`).
- **L4 - The body cap is per route in `withCORS`** (`server.go:225-229`): without adding
  `/api/feedback` there, every survey with real text is refused at 4 KiB (`maxBodyBytes`,
  `server.go:45`) and the endpoint tests may still pass if they send short bodies. Test with
  a body above 4 KiB.
- **L5 - One `Write` per line behind the mutex** (`bugreports.go:149-151`): the extraction
  must keep it, or two sends interleave inside a line.
- **L6 - `innerHTML` is an XSS door;** labels and notes go in through `textContent`.
- **L7 - Reused refusal messages:** `msgRateLimited` / `msgReportsFull` may name bug reports;
  read them in `respond.go` before reusing, and make the client's note say "feedback".
- **L8 - Never reuse a question id for a different question** (D2): old lines would read as
  answers to the new question. The only guard is the rule.
- **L9 - Live writes only to `/var/lib/state/`** (DynamicUser, `deploy.sh` rsyncs
  `/opt/aurad/` with `--delete`): D6 inherits the right directory from the bug report path;
  check the boot log's path at the first live deploy.

## 9. Schema impact

- **DB:** NONE. Answers go to a file, not Postgres (R1).
- **Wire:** NONE (HTTP JSON on the accounts API, not FlatBuffers).
- **Conf:** NONE (R2: the path is derived from `bugReportsPath`).
- **Content:** NONE.
- **Lang:** +~19 frontend keys, en + de in the same change.

## 10. Cross-references

- `plan-bug-report.md` D1, D10-D12, L1-L9 (cited as BR-D#, BR-L#).
- `docs/manual-localization.md`, `docs/manual-localization-de.md`.

## 11. Chunk ledgers

(none yet)
