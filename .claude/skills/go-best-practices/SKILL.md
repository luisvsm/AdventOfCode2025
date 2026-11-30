---
name: go-best-practices
description: "On-demand only — not triggered automatically just because .go files changed. Pass 3 of 3 (terminal) in the Go review pipeline (go-style-guide -> go-style-decisions -> go-best-practices). Use this right after go-style-decisions finishes reviewing a task's .go changes (when that pass was explicitly invoked), or on its own if the user explicitly asks to review a Go diff and the earlier passes haven't run. Checks the diff against StyleGuides/go-best-practices.md for applicable design patterns, flagging them only when actually relevant so the codebase stays uniform and consistent. Do not use for non-Go changes."
---

# Go Best Practices review (pipeline step 3 of 3)

`StyleGuides/go-best-practices.md` documents design patterns for common problems, not hard rules. The bar here is relevance: only raise a pattern when the changed code is actually facing the problem that pattern solves, so suggestions stay useful rather than noisy, and the codebase stays uniform.

## 1. When this runs

On demand only — never automatically just because `.go` files changed in a task. It runs either because `go-style-decisions` was explicitly invoked and chains here automatically on completion, or because the user explicitly asked to review a Go diff directly and the earlier passes haven't run. Skip if no `.go` files changed. This is the last step — nothing chains after it.

## 2. Gather the diff

Same diff as the prior passes:

- `git diff -- '*.go'` for tracked changes.
- `git status --porcelain -- '*.go'` plus reading the file for new untracked files.

## 3. Dispatch the Sonnet review

Call the `Agent` tool with `subagent_type: "general-purpose"` and `model: "sonnet"` — this must run on Sonnet regardless of the driving model for this conversation. Give the subagent:

- The full text of `StyleGuides/go-best-practices.md` (~4100 lines — page through with `Read` until you've covered it; don't summarize from memory).
- The diff/new-file contents from step 2.
- An explicit read-only instruction: no Edit/Write/NotebookEdit, review only.
- The severity mapping and wider-impact rule below.
- Permission to read surrounding/existing code to judge whether an existing pattern is already in use elsewhere in the codebase (consistency matters more than novelty here).

## 4. Severity mapping — Conventional Comments (conventionalcomments.org)

The softest tier of the three — these are patterns to adopt where relevant, not rules:

- `suggestion: (if-minor)` when a documented pattern clearly applies to the problem the diff is solving — name the pattern and point at where go-best-practices.md describes it.
- `thought:` for a pattern that's a reasonable fit but more of an option than a clear win.
- `praise:` sparingly, when the diff already follows a relevant pattern well.

If no pattern in the doc is actually relevant to this diff, say so briefly and move on — don't force a match.

## 5. Wider-impact rule

Same as the other passes: if adopting a pattern would mean touching files outside the diff gathered in step 2 (e.g. introducing a shared helper other packages should also switch to), label it `wider-impact:` instead of a normal `suggestion:`/`thought:`, and flag that it needs the user's go-ahead before it's applied. Never bundle it silently with in-diff suggestions.

## 6. Act on the result

The subagent's reply returns as this tool call's result in the same turn, reaching you — the agent that just finished the Go task. Read the comments:

- For ordinary `suggestion:`/`thought:` findings, use your judgement — adopt the pattern if it clearly improves consistency, skip it if it's a toss-up.
- For any `wider-impact:` finding, stop and ask the user before applying it.
- If the change was made by a separate, still-addressable subagent (check `ListAgents`), you may relay via `SendMessage` instead — fallback, not the usual path.

This is the last step in the Go pipeline — once you've acted on (or deliberately skipped) its findings, the review is complete.
