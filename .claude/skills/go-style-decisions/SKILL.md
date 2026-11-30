---
name: go-style-decisions
description: "On-demand only — not triggered automatically just because .go files changed. Pass 2 of 3 in the Go review pipeline (go-style-guide -> go-style-decisions -> go-best-practices). Use this right after go-style-guide finishes reviewing a task's .go changes (when the user explicitly invoked that pass), or on its own if the user explicitly asks to review a Go diff and go-style-guide hasn't already run. Checks the diff against StyleGuides/go-decisions.md, Google's Go Style Decisions doc: still strongly opinionated, but gives wider context and more subjective tips/tricks than the normative style guide. Do not use for non-Go changes."
---

# Go Style Decisions review (pipeline step 2 of 3)

`StyleGuides/go-decisions.md` is still strongly opinionated, but it's one layer softer than the normative guide: it documents *why* Google made specific calls on contentious points, and gives wider-context tips rather than hard rules. Weight findings accordingly — one notch below `go-style-guide`.

## 1. When this runs

On demand only — never automatically just because `.go` files changed in a task. It runs either because `go-style-guide` was explicitly invoked and chains here automatically on completion, or because the user explicitly asked to review a Go diff directly and `go-style-guide` hasn't already run. Skip if no `.go` files changed.

## 2. Gather the diff

Same diff as the prior pass — don't re-derive it differently:

- `git diff -- '*.go'` for tracked changes.
- `git status --porcelain -- '*.go'` plus reading the file for new untracked files.

## 3. Dispatch the Sonnet review

Call the `Agent` tool with `subagent_type: "general-purpose"` and `model: "sonnet"` — this must run on Sonnet regardless of the driving model for this conversation. Give the subagent:

- The full text of `StyleGuides/go-decisions.md` (~4000 lines — page through with `Read` until you've covered it; don't summarize from memory).
- The diff/new-file contents from step 2.
- An explicit read-only instruction: no Edit/Write/NotebookEdit, review only.
- The severity mapping and wider-impact rule below.
- Permission to read surrounding/existing code to judge whether a change interacts with it, not to expand the edit.

## 4. Severity mapping — Conventional Comments (conventionalcomments.org)

One notch softer than `go-style-guide`:

- `suggestion:` (no decoration, i.e. non-blocking) for a clear decisions-doc recommendation the diff doesn't follow. Phrase it as "the decisions doc recommends X because Y" so the rationale travels with the comment.
- `thought:` for a genuinely subjective tip/trick worth considering but not a documented rule as such.
- `praise:` sparingly, for a decision the diff already got right.

Don't use `(blocking)` here — this tier is tips, not should-fix rules.

## 5. Wider-impact rule

Same as the other passes: if a recommendation's real fix would touch files outside the diff gathered in step 2, label it `wider-impact:` instead of a normal `suggestion:`/`thought:`, and flag that it needs the user's go-ahead before it's applied. Never bundle it silently with in-diff suggestions.

## 6. Act on the result

The subagent's reply returns as this tool call's result in the same turn, reaching you — the agent that just finished the Go task. Read the comments:

- For ordinary `suggestion:`/`thought:` findings, use your judgement on whether to apply them (they're tips, not blocking rules).
- For any `wider-impact:` finding, stop and ask the user before applying it.
- If the change was made by a separate, still-addressable subagent (check `ListAgents`), you may relay via `SendMessage` instead — fallback, not the usual path.

## 7. Chain to the next pipeline step

Once this pass is complete, invoke the `go-best-practices` skill against the same diff. It is pass 3 of 3 and checks for relevant design patterns. Do this even if this pass found nothing to flag.
