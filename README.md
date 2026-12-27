# Skills

Personal collection of agent skills. Each skill is a self-contained directory, with `SKILL.md` as its entry point.

## Index

| Skill | Purpose |
|---|---|
| character-creator | Complete, playable AI roleplay characters: character bible, Character Card V2 with lorebook, openings, example dialogue, probe testing; original, canon and real-person routes |
| dag-engineering | Planning and control for large multi-session engineering work |
| equity-research | Independent equity research and investment decisions: research playbook by route, checkable dossier with acceptance criteria, resumable research home (CLI) with tamper-checked forecasts, scorecard and cross-company lessons, offline interactive HTML reports |
| guard-ratchet | Executable quality guards for agent-maintained repos: adaptive thresholds, test integrity, security and supply chain, API and migration checks, tamper-resistant baselines |
| reader-first-writing | Reader-centered writing and editing: clear, faithful to the author's claims, in the author's voice |
| tavern-aesthetic | Immersive UI design for role-play, interactive fiction, and narrative pages |
| writing-for-agents | Writing and revising text agents read and execute: prompts, SKILL.md, AGENTS.md, handoffs |

### Gardening: missions that improve a repository

Fifteen skills that work as one set. Each is a complete assignment: type its name in a repository and the agent finds what matters, changes it, proves it, and keeps going, with no further instructions. Anything you add narrows or redirects it.

| Skill | Built-in goal |
|---|---|
| garden | Find what most limits this repository in any direction, fix it, repeat |
| engineer | Everyday requested work: write, change, debug, test, review. Alone: finish what is unfinished |
| bug-hunt | Find the bugs nobody has reported, make each kind impossible |
| simplify | Delete half the codebase without breaking anything |
| architect | Each future change touches one place; also architecture decisions and reviews |
| performance | 100x faster |
| harden | Survive `kill -9` anywhere and recover without a human |
| secure | An attacker holding the source gets nothing |
| compatibility | Every supported machine works on the first command, every old file still opens |
| constrain | Every past mistake becomes impossible to repeat |
| verify | An agent alone can prove everything works, with one command |
| agentify | The weakest model succeeds on the first try |
| polish | A newcomer never hesitates |
| evolve | Build what users could not go back from |
| devex | Fresh clone to verified change in minutes |

The goals are deliberately extreme. They stretch the search for a better structure; they are not acceptance numbers. The agent decides by itself on safe, reversible work and leaves breaking changes, irreversible data operations, new product directions, spending, and publishing to you. Changing nothing is an allowed result. Asking a question instead (`/harden could this lose jobs?`) gets an answer and leaves the files alone; a specific request is done and nothing beyond it.

A full run on its own can take 10 to 20 minutes with a strong model, because it tests its result and has it attacked. In Claude Code, `simplify` and `verify` replace the built-in skills of the same names unless the set is installed as a plugin.

Install the whole set in one step on Claude Code 2.1.275+ (skills are then named `/gardening:garden` and so on), or link single skills by any of the methods below to get `/garden`:

```
/plugin install gardening --marketplace n0ctx/skills
```

Each skill is one `SKILL.md` with no dependency on other skills, plugins, or tools. The section they share lives in `shared/gardening.md`; `node scripts/validate.mjs --write` copies it into each skill, and CI fails when a copy differs.

How they relate to the rest of this repository: `guard-ratchet` installs a complete, tamper-resistant gate for a repository, while `constrain` turns particular mistakes into the smallest constraint using the tools already there. `dag-engineering` plans and tracks a large known piece of work, while `garden` decides what is worth doing.

`software-engineering` and `software-architecture` are replaced by `engineer` and `architect`. Their last versions remain at the tag [`pre-gardening`](https://github.com/n0ctx/skills/tree/pre-gardening/skills).

## Install

Each skill can be installed on its own, into any agent. Three paths; pick one.

### 1. skills CLI — per skill, per agent

```bash
npx skills add n0ctx/skills --list
npx skills add n0ctx/skills --skill guard-ratchet -a claude-code -g
npx skills add n0ctx/skills --skill tavern-aesthetic -a cursor -g --copy
```

| Flag | Meaning |
|---|---|
| `-s, --skill <name>` | Install one skill; repeat, comma-separate, or use `*` for all |
| `-a, --agent <name>` | Target agent, e.g. `claude-code`, `cursor`, `codex`; omit to pick interactively |
| `-g, --global` | User-level directory instead of the current project |
| `--copy` | Copy files instead of symlinking |
| `-l, --list` | Preview available skills without installing |

The CLI discovers `skills/<name>/SKILL.md` automatically. No manifest required.

### 2. Claude Code plugin marketplace

```bash
/plugin marketplace add n0ctx/skills
/plugin install guard-ratchet@n0ctx-skills
```

One step on Claude Code 2.1.275+:

```
/plugin install guard-ratchet --marketplace n0ctx/skills
```

The marketplace name comes from `name` in `.claude-plugin/marketplace.json` (`n0ctx-skills`); check `/plugin marketplace list` if your client registers it under a different name. One plugin per skill, each with its own `.claude-plugin/plugin.json`, except the gardening set, which is a single plugin.

### 3. link.sh — self-hosted, symlink-based

```bash
git clone https://github.com/n0ctx/skills.git ~/Projects/skills
~/Projects/skills/scripts/link.sh --dry-run
~/Projects/skills/scripts/link.sh --skill guard-ratchet --agent claude,workbuddy
~/Projects/skills/scripts/link.sh --agent all
~/Projects/skills/scripts/link.sh --skill tavern-aesthetic --agent cursor --copy
```

| Flag | Meaning |
|---|---|
| `--skill NAME` | Only these skills; repeatable or comma-separated. Default: all |
| `--agent NAME` | `agents`, `claude`, `workbuddy`, `codex`, `cursor`, `all`. Repeatable |
| `--target DIR` | Append a custom target directory |
| `--copy` | Copy instead of symlink |
| `--dry-run` | Print changes without touching anything |
| `--force` | Replace a real directory of the same name (moves it into `.trash`) |

With no flags, all skills are symlinked into `~/.agents/skills`. Missing target directories are created automatically.

## Update

| Install path | Update |
|---|---|
| link.sh (symlink) | `git pull` — every agent sees changes immediately |
| link.sh `--copy` | Re-run the same command |
| skills CLI | `npx skills update` |
| plugin marketplace | `/plugin marketplace update n0ctx-skills` |

## Uninstall

- CLI: `npx skills remove guard-ratchet -g`
- Marketplace: `/plugin uninstall guard-ratchet@n0ctx-skills`
- link.sh: `unlink` the symlink inside the agent's skills directory. Never delete the target it points to.

## Layout

```
skills/
└── <name>/
    ├── SKILL.md                     # Required; YAML frontmatter with name/description
    ├── .claude-plugin/plugin.json  # Claude Code plugin manifest
    ├── references/                 # Optional; docs loaded on demand
    └── scripts/                    # Optional; executable scripts
.claude-plugin/marketplace.json     # Marketplace catalog, one plugin per skill
shared/                             # Text copied into several skills by validate.mjs --write
scripts/link.sh                     # Local installer
scripts/validate.mjs                # Consistency check, run by CI
```

After adding or renaming a skill, run `node scripts/validate.mjs`. It checks that the directory name, the `SKILL.md` frontmatter `name`, `plugin.json`, and the marketplace entry agree. Skills listed in a bundle entry (`"skills": [...]`) need no `plugin.json` or entry of their own.

## Compatibility notes

- Do not mix install paths in the same agent directory. If another tool already manages symlinks in `~/.claude/skills`, `~/.agents/skills`, or `~/.workbuddy/skills`, installing a skill with the same name will replace its link. Run `--dry-run` first; a "reset symlink" line means an existing link points somewhere else.
- Symlinks are the default for both the CLI and `link.sh`. Use `--copy` when the install must not depend on the clone path.
- Keep `SKILL.md` at `skills/<name>/SKILL.md`. Moving it deeper (e.g. `plugins/<name>/skills/<name>/SKILL.md`) breaks discovery by `npx skills add`. `plugin.json` uses `"skills": "./"` precisely to avoid that move.

## License

See the LICENSE file in each skill directory. Skills without one are all rights reserved.
