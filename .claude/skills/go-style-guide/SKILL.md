---
name: go-style-guide
description: "On-demand only: use this when the user explicitly asks for a Go style/code review (by name, or a request like 'review my Go changes'). Do not trigger this automatically just because a task modified .go files. This is pass 1 of 3 in the Go review pipeline (go-style-guide -> go-style-decisions -> go-best-practices) and carries the most weight: it checks changed Go code against StyleGuides/go-guide.md, Google's normative Go Style Guide. When run, it still chains automatically into go-style-decisions and then go-best-practices. Do not use for non-Go changes, and do not use to review old/unrelated history — only the diff from the task just finished."
---

# Go Style Guide review (pipeline step 1 of 3)

This is the strictest, highest-weight pass in the Go review pipeline. `StyleGuides/go-guide.md` is normative and canonical — treat its rules as should-fix, not optional taste.

## 1. When this runs

Only when the user explicitly asks for it — by name, or with a request like "review my Go changes" or "run the Go style guide pass". Do not run this automatically just because a task finished editing `.go` files. Skip entirely if no `.go` files changed.

## 2. Gather the diff

Identify exactly which `.go` files changed in the task just completed:

- `git diff -- '*.go'` for tracked changes.
- `git status --porcelain -- '*.go'` plus reading the file for brand-new untracked files.

This diff — not the whole repo's Go history — is the review scope.

## 3. Dispatch the Sonnet review

Call the `Agent` tool with `subagent_type: "general-purpose"` and `model: "sonnet"` (this review must run on Sonnet regardless of what model is driving this conversation). Give the subagent a self-contained prompt containing:

- The full text of `StyleGuides/go-guide.md` (495 lines — read it whole, don't summarize from memory).
- The diff/new-file contents gathered in step 2.
- An explicit instruction that it is **read-only**: it must not use Edit/Write/NotebookEdit or otherwise modify any file. Its only job is to produce a review.
- The severity mapping and wider-impact rule below, so it writes its findings already in the right format.
- Permission to read surrounding/existing code (callers, related files) purely to judge whether a changed line interacts with it — not to expand the edit itself.

## 4. Severity mapping — use Conventional Comments (conventionalcomments.org)

This tier is the strongest-weighted of the three. For every finding, label it as one of:

- `issue: (blocking)` — a clear violation of go-guide.md.
- `suggestion: (blocking)` — a concrete fix for a violation, when a one-line fix is obvious.
- `praise:` — sparingly, for something the diff already does well per the guide.

Avoid `nitpick:`/`thought:` here — if it's worth raising at this tier, it's worth `(blocking)`. Each comment should name the specific guide section/rule it's enforcing.

## 5. Wider-impact rule

If a finding's real fix would require touching files **outside** the diff gathered in step 2 (e.g. renaming an exported identifier that other files already call), do not fold it into a normal `issue:`/`suggestion:` comment. Prefix it `wider-impact:` instead, and make clear in the comment body that this needs the user's go-ahead before anyone applies it. Never let a wider-impact fix get applied silently alongside in-diff fixes.

## 6. Act on the result

The subagent's reply comes back as this tool call's result, in the same turn — i.e., it reaches you, the agent that just finished the Go task (the normal case in a single continuing session). Read the Conventional Comments:

- Apply fixes for ordinary `issue:`/`suggestion:` findings yourself, the way you would any other code-review feedback.
- For any `wider-impact:` finding, stop and ask the user before applying it. Do not bundle it with the ordinary fixes.
- If the change was actually made by a separate subagent you dispatched and that subagent is still addressable (check `ListAgents`), you may relay the comments to it via `SendMessage` instead of applying them yourself — this is a fallback, not the usual path.

## 7. Chain to the next pipeline step

Once this pass is complete (whether or not you applied fixes), invoke the `go-style-decisions` skill against the same diff. It is pass 2 of 3 and provides wider-context, more subjective recommendations. Do this even if this pass found nothing to flag.
