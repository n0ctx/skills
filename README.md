# Skills

Personal collection of agent skills. Each skill is a self-contained directory, with `SKILL.md` as its entry point.

## Index

| Skill | Purpose |
|---|---|
| [bili](skills/bili) | Search Bilibili videos and read subtitles, chapters, frames and audio |
| character-creator | Complete, playable AI roleplay characters: character bible, Character Card V2 with lorebook, openings, example dialogue, probe testing; original, canon and real-person routes |
| dag-engineering | Planning and control for large multi-session engineering work |
| equity-research | Independent equity research and investment decisions: research playbook by route, checkable dossier with acceptance criteria, resumable research home (CLI) with tamper-checked forecasts, scorecard and cross-company lessons, offline interactive HTML reports |
| guard-ratchet | Executable quality guards for agent-maintained repos: adaptive thresholds, test integrity, security and supply chain, API and migration checks, tamper-resistant baselines |
| reader-first-writing | Reader-centered writing and editing: clear, faithful to the author's claims, in the author's voice |
| tavern-aesthetic | Immersive UI design for role-play, interactive fiction, and narrative pages |
| writing-for-agents | Writing and revising text agents read and execute: prompts, SKILL.md, AGENTS.md, handoffs |
| [xhs](skills/xhs) | Search and read Xiaohongshu notes and save images, video, frames or audio |

The skills that improve a repository on their own (`garden`, `engineer`, `simplify`, `performance`, and eleven more) live in [n0ctx/code-garden](https://github.com/n0ctx/code-garden). Its `engineer` and `architect` replace `software-engineering` and `software-architecture`, whose last versions remain at the tag [`pre-gardening`](https://github.com/n0ctx/skills/tree/pre-gardening/skills).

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

The marketplace name comes from `name` in `.claude-plugin/marketplace.json` (`n0ctx-skills`); check `/plugin marketplace list` if your client registers it under a different name. One plugin per skill, each with its own `.claude-plugin/plugin.json`.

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

The Skill and its program update separately. On macOS, keep the `bili` and `xhs` programs in `~/.local/bin` current with:

```bash
scripts/update-clis.sh install   # update now, then every hour and at login
scripts/update-clis.sh run       # update once, no schedule
scripts/update-clis.sh status    # versions, schedule and recent results
```

It needs Go. It rebuilds a program only when its files changed, tries the new one before replacing the old one, and keeps the previous copy. Local builds in `~/.local/bin` are replaced too. Programs that are not there are skipped; if you used `go install`, first run `GOBIN=~/.local/bin go install …`. The schedule runs a copy of the script, so after the script itself changes, run `install` again.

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
scripts/link.sh                     # Local installer
scripts/update-clis.sh              # Keeps the bili and xhs programs current on macOS
scripts/test-update-clis.sh         # Offline test of the updater, run by CI
scripts/validate.mjs                # Consistency check, run by CI
```

After adding or renaming a skill, run `node scripts/validate.mjs`. It checks that the directory name, the `SKILL.md` frontmatter `name`, `plugin.json`, and the marketplace entry agree.

## Compatibility notes

- Do not mix install paths in the same agent directory. If another tool already manages symlinks in `~/.claude/skills`, `~/.agents/skills`, or `~/.workbuddy/skills`, installing a skill with the same name will replace its link. Run `--dry-run` first; a "reset symlink" line means an existing link points somewhere else.
- Symlinks are the default for both the CLI and `link.sh`. Use `--copy` when the install must not depend on the clone path.
- Keep `SKILL.md` at `skills/<name>/SKILL.md`. Moving it deeper (e.g. `plugins/<name>/skills/<name>/SKILL.md`) breaks discovery by `npx skills add`. `plugin.json` uses `"skills": "./"` precisely to avoid that move.

## License

See the LICENSE file in each skill directory. Skills without one are all rights reserved.
