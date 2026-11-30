---
name: ruby-style-guide
description: "Use this whenever you (or a subagent you dispatched) are about to report a coding task done and the task created or modified any .rb files in this repo. Checks changed Ruby code against StyleGuides/ruby.adoc (the community Ruby Style Guide, rubystyle.guide), which is strongly opinionated throughout. Standalone review, not chained to the Go pipeline. Do not use for non-Ruby changes, and do not use to review old/unrelated history — only the diff from the task just finished."
---

# Ruby Style Guide review

`StyleGuides/ruby.adoc` is strongly opinionated throughout, in the same spirit as `go-style-guide` — treat its guidance as should-fix, not optional taste.

## 1. When this runs

Right after a task that touched one or more `.rb` files finishes, before you consider the task fully done. Skip entirely if no `.rb` files changed. This is a standalone review — it does not chain into or out of the Go skills (`go-style-guide`, `go-style-decisions`, `go-best-practices`).

## 2. Gather the diff

Identify exactly which `.rb` files changed in the task just completed:

- `git diff -- '*.rb'` for tracked changes.
- `git status --porcelain -- '*.rb'` plus reading the file for brand-new untracked files.

This diff — not the whole repo's Ruby history — is the review scope.

## 3. Dispatch the Sonnet review

Call the `Agent` tool with `subagent_type: "general-purpose"` and `model: "sonnet"` (this review must run on Sonnet regardless of what model is driving this conversation). Give the subagent a self-contained prompt containing:

- The full text of `StyleGuides/ruby.adoc` (~6500 lines — page through with `Read` until you've covered it; don't summarize from memory).
- The diff/new-file contents gathered in step 2.
- An explicit instruction that it is **read-only**: no Edit/Write/NotebookEdit, review only.
- The severity mapping and wider-impact rule below, so it writes its findings already in the right format.
- Permission to read surrounding/existing code (callers, related files) purely to judge whether a changed line interacts with it — not to expand the edit itself.

## 4. Severity mapping — use Conventional Comments (conventionalcomments.org)

Communicate the same way the Go skills do, at the same weight as `go-style-guide` (ruby.adoc is opinionated cover to cover, not a "decisions" or "best-practices" split doc):

- `issue: (blocking)` — a clear violation of ruby.adoc.
- `suggestion: (blocking)` — a concrete fix for a violation, when a one-line fix is obvious.
- `praise:` — sparingly, for something the diff already does well per the guide.

Each comment should name the specific guide section/rule it's enforcing.

## 5. Wider-impact rule

If a finding's real fix would require touching files **outside** the diff gathered in step 2, do not fold it into a normal `issue:`/`suggestion:` comment. Prefix it `wider-impact:` instead, and make clear in the comment body that this needs the user's go-ahead before anyone applies it. Never let a wider-impact fix get applied silently alongside in-diff fixes.

## 6. Act on the result

The subagent's reply comes back as this tool call's result, in the same turn — i.e., it reaches you, the agent that just finished the Ruby task (the normal case in a single continuing session). Read the Conventional Comments:

- Apply fixes for ordinary `issue:`/`suggestion:` findings yourself, the way you would any other code-review feedback.
- For any `wider-impact:` finding, stop and ask the user before applying it. Do not bundle it with the ordinary fixes.
- If the change was actually made by a separate subagent you dispatched and that subagent is still addressable (check `ListAgents`), you may relay the comments to it via `SendMessage` instead of applying them yourself — this is a fallback, not the usual path.
