# writing-for-agents

An agent skill for writing or improving text that another AI agent reads and acts on: system prompts, subagent delegation briefs, SKILL.md files, MCP and tool descriptions, handoff documents, GitHub issues and plan files for coding agents, AGENTS.md / CLAUDE.md rules.

It is deliberately light. You give a rough request or an existing prompt, and the agent improves it in one pass, with no testing, A/B comparison, or eval loop.

The skill is built around a single idea: the reader has only the page. It clarifies the goal and working conditions, identifies useful references or how to find them, and designs checks that let the reader catch mistakes, repair them, and show what worked. It then writes in words the reader can use without the writer around. The specific rules were distilled from current Anthropic, OpenAI, and Google guidance (November 2026), keeping only advice that has a stated benefit, visibly changes what gets written, and that frontier models did not already list on their own when asked.

## Install

Install just this skill, globally:

```bash
npx skills add n0ctx/skills --skill writing-for-agents -g
```

Or link it from a local clone:

```bash
git clone https://github.com/n0ctx/skills.git ~/Projects/skills
~/Projects/skills/scripts/link.sh --skill writing-for-agents --agent all
```

Full flags, updates and uninstall: [repo README](../../README.md).

Agents without skill support can be told to read `SKILL.md` first and follow it.

## Install as a Claude Code plugin

```
/plugin install writing-for-agents --marketplace n0ctx/skills
```
