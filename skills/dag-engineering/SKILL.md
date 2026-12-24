---
name: dag-engineering
description: "Use for large software engineering work that needs dependency-aware planning and coordinated subagents: implementing a PRD or roadmap, multi-module features, substantial refactors or migrations, or resuming a plan saved under .dag/. Investigates the relevant code, decomposes the work into independently verifiable DAG tasks, runs independent tasks in parallel in isolated git worktrees, and continuously integrates and verifies the results. Also use when only a plan of this scope is requested. Do not use for small or self-contained changes (quick fixes, routine or single-file edits, anything a few tool calls can finish) or non-code tasks."
---

# DAG Engineering

Split a large engineering task into dependent subtasks (nodes). Each node is implemented by a subagent in its own worktree and branch, and the main agent merges and accepts them one by one in an integration worktree. Rework follows the same isolation: subagents never enter the integration worktree to modify files or commit. The main agent owns investigation and planning, dispatch, integration, arranging rework, and final acceptance. Investigation subagents are read-only and answer specific questions; node subagents refine their steps first, then implement and commit a single node; review subagents review read-only.

Scale investigation depth, subagent count, and verification scope to the task's actual complexity; do not split work just to use subagents when there is no independent work.

When Codex dispatches any subagent, it explicitly sets `fork_turns="none"`.

## 0. Resume an existing plan

Before starting, check `.dag/` in the main workspace. If a plan with `Plan status: in progress` exists, read it and continue from current progress reconciled with the actual Git state; do not re-decompose it. When the plan and Git disagree, correct the plan against the verified code state.

1. The integration worktree has `MERGE_HEAD` (`git -C <integration-wt> rev-parse -q --verify MERGE_HEAD`): an integration was interrupted and its verification outcome is unknown. Run `git merge --abort`, then re-integrate that node as `submitted`.
2. Check each node in turn:
   - `done`: confirm the node commit is merged into the integration branch (`git -C <integration-wt> merge-base --is-ancestor <commit> HEAD`); do not execute it again.
   - `submitted`: if the node commit is already merged into the integration branch, mark it `done` directly (a merge commit is only produced after verification passes); otherwise integrate it per Step 6.
   - `running`: if the agent is still executing in this session, keep waiting. If the agent no longer exists, inspect commits and uncommitted changes in the node worktree, and dispatch a new agent in that same worktree to continue from the existing work rather than creating a new worktree.
   - `blocked`: read the reason and judge whether the blocking condition has cleared.
   - `pending`: schedule per Step 5. If a node is still written in the old format (objective, scope, steps, acceptance, verification), rewrite it into the template in Step 4 before dispatch.
3. If all nodes are `done`: continue from Step 7.

When status is unclear, never delete worktrees, branches, or uncommitted changes.

## 1. Open the integration worktree

Open one integration worktree and branch per DAG, written to only by the main agent; leave the main workspace untouched.

```bash
git worktree add "../<repo>-<plan-id>" -b "dag/<plan-id>"
```

- `<plan-id>` is a short kebab-case description of this effort; pick another name if the branch or directory already exists.
- If the main workspace has uncommitted changes, tell the user those changes will not enter the worktree, and let the user decide whether to commit them first or continue.
- If verification commands depend on an install step (such as `node_modules` or a virtual environment), run that install in the integration worktree first.
- Record the starting commit (`git rev-parse HEAD`); the overall review uses it as its baseline.

## 2. Investigation and key design

Order: requirements analysis → targeted code investigation → unified key design.

The main agent first locates existing implementations, relevant modules, call relationships, and tests from the requirements, and lists the unknowns that affect planning. If an ambiguity would change goals, scope, or acceptance criteria, ask the user first; put other uncertainties under `Assumptions` in the plan.

When there are several mutually independent investigation questions, dispatch read-only investigation subagents in parallel in a single message; when there are few questions or they depend on one another, the main agent investigates them itself. Split investigation by specific question (existing implementations and reuse, key interfaces and call chains, shared state and external resources, tests and engineering constraints, etc.), not mechanically by directory. Investigation subagents read the integration worktree directly and do not need worktrees of their own. Their instructions state:

> Read-only investigation of `<integration-wt>`: do not modify any file and do not dispatch other agents. Goal: <…>. Scope: <…>. Questions to answer: <question list>. Stop once the questions are answered; no exploration outside scope. Report only: key facts and locations (file:symbol), existing implementations that can be reused, engineering constraints, and anything you could not confirm; distinguish confirmed facts from speculation.

The main agent consolidates the results, resolves contradictory conclusions, and only follows up on gaps that affect planning. Stop investigating once the facts are sufficient to write each node's goal, scope, verify, and stop; leave step details for node subagents to refine when they start work (Step 5). Investigation during planning goes only as deep as needed to draw node boundaries: answer with structural queries (file and line counts, call relationships, dependency edges, manifest entries) instead of reading function implementations; understanding implementations is the node subagent's job.

Query cross-module facts on demand (who calls a symbol, what a module depends on, how large a group of files plus their dependencies is) using a language server, ast-grep, or search rather than reading whole source files to deduce them; record a fact once and reuse it: whatever the main agent or an investigation subagent finds goes into the relevant node's refine result or note. Node subagents list newly discovered cross-node facts in their reports, and the main agent writes them into the refine sections of downstream nodes that will use them. Downstream nodes check these records first when they start, and re-query only if the records are insufficient or may be stale (the relevant code was changed by later nodes).

Then settle and write into `Key design` in the plan:

- Target behaviour and non-goals;
- Existing implementations, dependencies, or platform capabilities reused directly;
- Ownership of features and code;
- Interfaces, data structures, and architectural constraints that must agree across nodes;
- Shared resources and integration conditions.

Fix only the design that cross-node collaboration requires; leave internal implementation of each node to its node subagent. Do not add abstractions for hypothetical future needs or reimplement existing capabilities.

## 3. Decompose the DAG

- **Node granularity**: one independently acceptable behaviour, including the minimal wiring needed to run and verify it. Configuration, scaffolding, and documentation used by only one node go into that node; when shared by multiple nodes, promote them to an upstream node. Merge highly coupled work whose separation would create unverifiable intermediate states or extensive repeated edits into one node; split loosely coupled work so it can run in parallel. Do not split artificially just to increase parallelism.
- **Item-by-item checks**: when a node must cover a large number of files or items, define the checklist and per-item acceptance criteria first; hand independently checkable ranges to read-only subagents in parallel, aggregate the gaps, and only then implement. Reuse existing check conclusions while they are still valid; do not rescan from scratch.
- **Dependencies**: declare a dependency only when downstream genuinely needs upstream's code, decisions, or verified behaviour, or when upstream failure would invalidate downstream. Do not declare a dependency when the shared interface is already fixed in Key design and each side can implement and test independently; allow parallelism and let integration verification test the real fit. Never invent dependencies to control ordering.
- **Conflicts**: mark a conflict only between nodes that have no dependency but cannot safely run at the same time: logically interacting edits, shared runtime resources such as databases or ports, or resources that must be allocated serially such as migration numbers. Ordinary overlapping edits to the same file are not a conflict: allow parallelism and let Git merge them; mark a conflict only when overlap is concentrated and merge cost is clearly higher than serial execution.
- **Approaches that still need experiments to decide**: create an investigation node that produces a conclusion, and have downstream nodes depend on it.

Write each node using the template in Step 4. During planning, write goal, scope, verify, stop, and refine; the node subagent refines steps from refine when starting work (Step 5), though steps you can already determine during planning may be written up front.

- goal: one or two sentences on what behaviour holds once done.
- scope: files or directories allowed to be modified, parts explicitly forbidden to change, and the key design and business constraints that must be obeyed.
- verify: observable acceptance outcomes and real commands that run directly, including existing guards affected by this node's changes, such as documentation size, code complexity, layering, and contract checks. Prefer narrow entry points; only run the full check when no narrow entry exists, and never run the full check concurrently with other verification.
- stop: conditions specific to this node for stopping and reporting back, such as "ownership cannot be determined by the rules" or "a given interface does not exist". Generic conditions are already in the dispatch instructions; do not repeat them.
- refine: what must be found out to write steps, phrased as executable queries, such as "list all entries under prefix X and the unhandled modules they depend on" or "list all callers of Y". Completed by the node subagent in its opening pass. Conclusions already found during planning or investigation are written directly into refine and marked as already verified so the subagent uses them without re-querying; refine leaves only unanswered items as queries. Write "none" if there is nothing to look up.
- steps: ordered steps, each doing one verifiable thing, specified down to the module, command, and interface level: what to do, where it lands, and what its external behaviour is. Go to function level only at boundaries: when the same file is split across different nodes, or when ownership of a function is disputed, list the functions on each side of the boundary.

Values, conditions, and boundaries already fixed by the source material and Key design are written directly into the relevant nodes, not left for subagents to deduce. Files, symbols, and commands must come from real code and must never be fabricated. Replace the following kinds of writing:

- Non-actionable descriptions like "implement as appropriate" or "handle edge cases";
- Acceptance criteria that merely restate the implementation action, such as "implemented X";
- Behavioural acceptance proven only by file existence, importability, or keyword search;
- Classification or trade-off rules that cite only a rule name or document section (such as "decide per D7") without stating the default action and exception conditions.

Before dispatch, check the plan by answering two sets of questions.

**Once the whole plan is finished, will the global acceptance criteria necessarily be met?** Look for gaps along each of these:

1. Scope is enumerated from actual sources, not deduced only from the requirements: affected code, configuration, files outside version control and local machine state, installation and deployment methods, other runtime platforms, external callers. Each item belongs to exactly one node or is listed in non-goals.
2. Every verification holds: it runs in the target environment; it does not write production data or external systems at runtime (nodes that genuinely must write state specify their isolation method); passing implies the corresponding acceptance conclusion; the tools used for verification have themselves been verified.
3. Every temporary exemption, compatibility shim, transitional data, and tool introduced by the plan has a node responsible for removing it or promoting it to permanent status.
4. Paths that write to external systems, switch production environments, or run only on other platforms are actually run once in the real environment by at least one node before delivery.
5. Interfaces and architecture agree across nodes; dependencies and conflicts have no errors or omissions; some node is responsible for integrating between nodes; each node's refine can produce its steps and its verify can be executed.

Fill gaps by adding nodes. If a gap cannot be filled, or filling it requires a user trade-off on cost, write it into `Completion gaps` in the plan and leave it to the user to decide.

**Does the design waste time?**

6. Every node's output has a downstream consumer, counting verification as a consumer; delete nodes with no consumer.
7. Nodes that need a user decision or presence, or would change existing behaviour, do not make other nodes wait on them; if downstream nodes must wait on one, split it into a part that does not change behaviour (done first) and a part that changes behaviour (done later).
8. The same capability or tool needed by two or more nodes is promoted to an upstream node rather than built separately by each. Check node by node what its verify relies on to prove its claim: when two or more nodes need the same verification method (old-vs-new comparison, replay, artifact diffing, etc.), promote that too to an upstream tooling node, whose verify includes proving with a sample known to differ that the tool can report the difference. When two or more nodes repeatedly consult the same large reference material (a manifest, mapping table, decision document) and the project has no on-demand query entry point, promote an upstream node to provide that query entry point as well.
9. Estimate how much code each node must read and modify (files in scope plus the code they depend on that has not yet been handled). If the volume is more than one subagent can reliably complete, or spans unrelated modules that could each be accepted independently, split it; if tightly cohesive and splitting would create unverifiable intermediate states, do not split even if large. Line counts are a guide only, with no fixed threshold. When volume cannot be estimated, write what to measure into refine and let the node subagent estimate it in its first pass; if the split must be settled before creating worktrees, dispatch an investigation subagent per Step 5 to estimate first.
10. No reimplementation of existing capabilities, no unnecessary splits or over-design, and nodes that can safely run in parallel are not serialized.

When there are 5 or fewer nodes, the main agent checks this itself. When there are more than 5 nodes, first write the draft to `.dag/<plan-id>.md` per Step 4, then dispatch a read-only subagent to review it, giving it only the plan, requirements, and code locations — not the main agent's reasoning process:

> Read-only review of `<plan path>`: do not modify any file and do not dispatch other agents. Requirements: <original requirements or their location>. Code: `<integration-wt>`. Check item by item against: <verbatim items 1–10 above>. Report only: gaps that would prevent meeting the goal, designs that waste time, and matters needing a user decision; for each, give location, evidence (file:symbol, command output, or verbatim plan text), and a minimal change suggestion, distinguishing definite problems from speculation.

The main agent changes only problems backed by concrete evidence.

## 4. Save the plan

Write to `.dag/<plan-id>.md` in the **main workspace**, not inside any worktree, so it cannot be committed. If `.dag/` is not ignored by Git, add it to `.git/info/exclude`.

```markdown
# <plan-id>

- Goal:
- Global acceptance criteria:
- Non-goals:
- Assumptions:
- Completion gaps: <parts the plan still cannot guarantee, and the user's decision; write "None" if there are none>
- Key design:
- Plan status: in progress
- Integration worktree: <path>  Branch: dag/<plan-id>  Base commit: <sha>
- Interface log: `.dag/<plan-id>-interfaces.md`

## Nodes

### N1 <title>
#### goal
#### scope
#### steps
<refined by the node subagent when starting work>
#### verify
#### stop
#### refine
#### state
- Depends on: none
- Conflicts with: none
- Status: pending
- Worktree:   Branch:   Commit:

## Execution log
- N1: <merge commit sha> <one-sentence result>. <rework, exceptions, or remaining issues; omit if none>
```

The interface log file lives next to the plan. Append a section each time a node is merged; node subagents may read it read-only:

```markdown
## N1 (<merge commit sha>)
- <interface, name, and location>: <shape and usage>
```

The execution log records only results and remaining issues; write external interfaces into the interface log file, cross-node facts into the refine of downstream nodes that will use them, and leave comparison details and similar specifics in the node's commit message and report file.

goal through refine are passed to the node subagent; state is for the main agent only.

Status values:

- `pending`: not dispatched;
- `running`: the subagent is implementing or reworking it;
- `submitted`: the subagent has committed it and is waiting for integration;
- `done`: merged into the integration branch and accepted by the main agent;
- `blocked`: cannot proceed; record the reason in the execution log.

Only the main agent modifies the plan. Update it immediately on every status change; it is the basis for resuming work across sessions.

After saving, briefly show the user the nodes, dependencies, parallelizable nodes, completion gaps, and every item needing a user decision (list them all at once rather than asking in rounds). Stop here if the user asked only for a plan; otherwise continue execution.

## 5. Dynamic dispatch

A `pending` node whose dependencies are all `done` and which has no conflict with any `running` or `submitted` node is a ready node. Find all ready nodes and dispatch them in parallel in a single message, with no fixed concurrency cap; actual concurrency follows what the agent tooling and environment allow. Thereafter, whenever a node becomes `done`, immediately find ready nodes again and dispatch them without waiting for other independent nodes to finish.

Before dispatching each node, the main agent performs only pre-dispatch checks: list the upstream decisions, interfaces, names, and rules this node uses, and confirm they are all merged into the HEAD of the integration branch. If any of them will also be changed by a `running` or `pending` node, add that dependency to this node and do not dispatch it yet.

The queries in refine are run by the node subagent in its first pass, not by the main agent. Two exceptions: dispatch a read-only investigation subagent per Step 2 first and collect only its conclusions:

- A node may need to be split into several parallel nodes, and the split must be settled before creating worktrees: an investigation subagent estimates volume and coupling per refine, and the main agent splits per Step 3 item 9 and dispatches each piece separately.
- Several ready nodes need the answer to the same question: dispatch one investigation subagent to answer it together, not one per node.

Then create the node worktree from the current HEAD of the integration branch (the latest accepted integration commit), write path and branch into the plan, and mark the node `running`:

```bash
git -C <integration-wt> worktree add "../<repo>-<plan-id>-<node-id>" -b "dag-node/<plan-id>/<node-id>" HEAD
```

If verification depends on an install step, require the node subagent in the instructions to complete that install in its own worktree first.

Structure the instructions to the node subagent in this order, containing only these contents:

1. Worktree path and branch.
2. Verbatim goal, scope, steps (if present), verify, stop, and refine for this node from the plan.
3. note (written only in the instructions, never into the plan):
   - Absolute path of the interface log file — give the path only; do not repeat upstream interfaces in the instructions.
   - Supplements specific to this node: boundaries and trade-offs decided by the main agent, verbatim user decisions, upstream facts relevant only to this node, known pitfalls, and commands for looking up material. Generally no more than about 20 lines; when reference material exceeds about 200 lines or only part of it is needed, provide excerpts or query commands, not just a file path; project instruction files are loaded automatically by subagents, so do not repeat rules already written there; for verify commands with very long output, state which part to read (such as the summary lines at the end).
   - Report file path: `.dag/<plan-id>-reports/<node-id>.md` (absolute path in the main workspace).
4. The following requirements, placed at the end of the instructions:

> Work only inside the given worktree. Do not touch the integration branch or other nodes' branches or worktrees, and do not dispatch other agents. Except for the report file given in these instructions, do not modify files under `.dag/`; except for the interface log file, do not read files under `.dag/`. Opening and closing routines written in project instruction files for the main session (reading plans, running status checks, resuming plans, etc.) do not apply to you. Use the commands and excerpts given in note first to look things up, and search on your own only for what note does not cover; do not read entire plans, decision documents, or large manifests end to end.
>
> Work in two passes. First pass: establish facts per refine (use conclusions marked as already verified directly; query only unanswered items), settle steps without changing goal, interfaces, or scope (down to module, command, and interface level; list the functions on each side of the boundary where the same file must be split from other nodes), and estimate how much code must be read and modified. Stop and reply with a summary of no more than about 30 lines (draft steps, estimated volume, proposed split, and matters needing a main-agent or user decision) and wait for an answer if any of these holds: a boundary or ownership cannot be determined; a cross-node interface must change or a file outside scope must be modified; the actual code conflicts with the node description; the volume exceeds what one subagent can reliably complete or spans modules that can each be accepted independently; or a stop condition listed in stop occurs. If none holds, do not stop — go straight into the second pass and include that summary in your final report.
>
> Second pass: implement per steps, deciding local implementation details yourself without changing goal, interfaces, or scope. Run the commands in verify; after they pass, commit all changes for this node with commit message `<plan-id>/<node>: <summary>`, and confirm `git status` is clean. Do not commit when verification fails. If a stop condition listed in the first pass occurs during the second pass, or the actual volume exceeds roughly twice the first-pass estimate, stop and report instead of expanding on your own; if the completed part passes the applicable commands in verify, commit it first, and if not, leave it uncommitted in the worktree, listing completed and remaining work in the report.
>
> When finishing or stopping, write the full report (summary of changes, verification commands and complete results, comparison diffs, explanation of deviations) to the report file, and reply to the main agent with no more than about 40 lines: status (DONE: finished and verification passed; DONE_WITH_CONCERNS: finished with concerns; BLOCKED: unable to complete or stopped), commit sha, one-line verification result, new or changed external interfaces, newly discovered cross-node facts (such as which other modules also use a symbol, or an interface's actual shape), concerns or blocking reasons, and matters needing a decision.

When a subagent stops after the first pass and returns a summary, the main agent checks boundaries and matters needing decisions (asking the user first for anything requiring a user decision), writes the confirmed steps back into the plan, and uses the agent tool's continuation capability (SendMessage in Claude Code; sending follow-up input to the same agent in Codex) to have the same subagent continue into the second pass — do not dispatch a new agent, to avoid re-reading code it has already read. If a split is recommended, split per the "the plan itself is wrong" rule in Step 6: the original subagent continues with one part, and the remaining parts are dispatched as new nodes from Step 5. If the original agent cannot be continued, dispatch a new agent in the same worktree to continue, attaching the summary.

After a subagent returns with a commit, write the commit sha into the plan, mark the node `submitted`, and proceed to Step 6.

Waiting rules (also apply to investigation and review subagents):

- When you have concrete independent work that does not conflict with a subagent's scope (such as integrating an already submitted node), do that work first; when you do not, enter native waiting.
- In Claude Code, use background-agent completion notifications or native waiting. In Codex, call the agent tool directly, not inside `functions.exec` or `functions.wait`; set `timeout_ms=600000` on `wait_agent`, or the longest allowed wait if the tool parameters do not support that value. When the tool can only return results in batches, work within its capability; do not simulate notifications that do not exist.
- Do not substitute loops of short sleeps, polling the agent list, or repeatedly checking Git status for waiting, and do not shorten waits just to send progress updates.
- Handle results or user messages immediately upon receipt. A wait timeout alone is not a failure: keep waiting, and do not redispatch a node that is still executing.

## 6. Per-node integration and acceptance

The main agent integrates one `submitted` node at a time in the integration worktree while other subagents keep working. Do not take a subagent's report on trust:

1. `git -C <integration-wt> diff --stat HEAD...<node-branch>`: all changed files are within the node's scope, and `git status` in the node worktree has no leftover uncommitted changes. Also read the full diff of files shared with other nodes (common modules, configuration, guard baselines, manifests, contract tests) to confirm they match goal and Key design. Judge a node's self-contained new code by the verification in item 3 of this step and by tested behaviour rather than reading it line by line; read relevant passages of the report file when you need detail.
2. Merge without committing yet:
   ```bash
   git -C <integration-wt> merge --no-ff --no-commit "dag-node/<plan-id>/<node-id>"
   ```
3. Run this node's verify commands in the integration worktree, plus integration checks affected by the merge; check each acceptance outcome in verify one by one, actually verifying at least one behaviour. New failures in affected guards are fixed within this node, not deferred to final acceptance; pre-existing failures are recorded separately without loosening thresholds or baselines. Running the full test suite every time is not required.
4. Once everything passes: `git -C <integration-wt> commit --no-edit`, mark the node `done`, write one execution-log line, append external interfaces to the interface log file, write cross-node facts into the refine of downstream nodes that will use them, then return to Step 5 to dispatch newly unlocked nodes.

Checklist-coverage acceptance must record verified conclusions, unverified items, and gaps item by item. Mark a node `done` only when its entire claimed scope has been verified and meets acceptance criteria; file existence, non-empty body text, or passing a sample cannot substitute for item-by-item coverage.

When a merge conflicts, resolve ordinary overlaps directly in the main agent when both sides' intent is clear, then run the verification in item 3 of this step.

For other conflicts or failed checks, abort the unfinished merge (`git -C <integration-wt> merge --abort`), leaving the integration branch at the last accepted commit and the node commit on the node branch. Handle by ownership of the problem:

- **Defect in node implementation**: set the node back to `running`, hand the concrete problem to the original node subagent to fix and re-commit in its original worktree; if the original agent cannot be continued, dispatch a new agent in the same worktree to continue. The main agent does not rewrite the node's implementation itself by default.
- **Conflict that needs the node to incorporate the latest integrated work**: have the node subagent merge `dag/<plan-id>` in its own worktree, resolve conflicts, re-verify, and commit.
- **Cross-node interface or logic conflict**: the main agent determines the correct design, updates Key design and the affected nodes in the plan, then hands them to the relevant node subagents to adjust.
- **The plan itself is wrong** (scope, steps, dependencies, or verify do not match actual code): using newly discovered code facts, modify only the affected nodes, dependencies, and acceptance, preserving valid completed work rather than redesigning the whole DAG. If changes touch global acceptance criteria or non-goals, ask the user first.
- Subagent reports `DONE_WITH_CONCERNS`: if the concerns affect acceptance criteria, treat as failed; otherwise integrate as usual and record the concerns in the execution log.
- Subagent stops because actual volume exceeds the estimate: if the committed part can be accepted independently, narrow this node's goal, scope, and verify to the completed part and integrate per this step; split the remaining work into a new node under "the plan itself is wrong" and dispatch from Step 5. If the committed part cannot be accepted independently, do not integrate; keep the node `running`, write the remaining work into its steps, and dispatch a new agent in the same worktree to continue from the existing work.
- Subagent reports `BLOCKED` or a node cannot continue: mark it `blocked` and record the specific reason; do not dispatch nodes that depend on it, and keep other nodes going. If no nodes are ready or running but `blocked` nodes remain, stop and report the blockers to the user, continuing only after the user decides; do not proceed to Step 7.

After a node becomes `done`, clean up its worktree and branch. If the worktree has uncommitted changes, stop and inspect; never use `--force` or `-D`:

```bash
git -C <node-wt> status --porcelain
git -C <integration-wt> worktree remove "<node-wt>"
git -C <integration-wt> branch -d "dag-node/<plan-id>/<node-id>"
```

Keep the worktree and branch for `blocked` nodes, nodes under rework, or nodes with unclear status.

## 7. Overall review

Once all nodes are `done`, dispatch a read-only subagent to review the full changes on the integration branch:

> Read-only review of all changes in `<base-sha>..HEAD` in `<integration-wt>`: do not modify any file and do not dispatch other agents. Check against the following goals, global acceptance criteria, and non-goals: requirements coverage, consistency of cross-node interfaces and behaviour, duplicate implementations, architecture diverging from Key design, correctness defects, leftover debug or temporary code, and whether important tests are missing or fail to actually cover the claimed behaviour. For each issue, give location, evidence, and the nodes involved, distinguishing definite problems from speculation; list separately matters needing a user decision.

Attach the plan's goals, global acceptance criteria, non-goals, and Key design to the instructions.

After verifying each issue, the main agent arranges fixes by ownership: issues needing implementation go into the plan as fix nodes (such as `F1`), dispatched and integrated per Steps 5–6; small, local, obvious issues (such as leftover debug statements) may be modified and committed directly by the main agent in the integration worktree. Do not decide matters needing a user decision yourself; write them into the report.

## 8. Final acceptance and reporting

The main agent completes the following checks in the integration worktree:

1. Review the full diff of `<base-sha>..HEAD` to confirm there are no changes outside the plan's goals.
2. Run every node's verification commands, plus the project's test, build, and lint commands covering the changed modules.
3. Check the global acceptance criteria item by item.

On check failure: if the problem is within the plan's goals, fix it per the ownership rules in Step 7 and re-check; if it lies outside the plan's goals (such as a test already failing at the base commit), do not fix it — write it into the report. Once everything is complete, change `Plan status` to `completed`.

The final report includes: completed nodes and their merge commits, review findings and how they were handled, verification results, unfinished or risky items, matters needing a user decision, integration worktree path and branch, and any retained node worktrees. Merging into the target branch and deleting the integration worktree happen only when the user asks.
