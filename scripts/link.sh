#!/usr/bin/env bash
# Install skills from this repository's skills/ directory into one or more agent skill directories.
# By default: symlinks all skills into ~/.agents/skills.
# Run with -h for full usage.

set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DRY_RUN=0
FORCE=0
COPY=0
TARGET_SET=0
SKILLS=()
TARGETS=("$HOME/.agents/skills")

usage() {
  cat <<'EOF'
Usage: link.sh [options]

  --skill NAME       Install only the specified skills; repeatable or comma-separated
  --agent NAME       Install into that agent's user-level skills directory; repeatable or comma-separated
                     Choices: agents, claude, workbuddy, codex, cursor, all
  --target DIR       Append a custom target directory (can be combined with --agent)
  --copy             Copy directories instead of symlinking (no auto-update on git pull)
  --dry-run          Only print the changes that would be made
  --force            Overwrite an existing real directory of the same name (moves it into .trash first)
  -h, --help         Show this help message

Default: symlink all skills into ~/.agents/skills
Examples:
  ./scripts/link.sh --skill guard-ratchet --agent claude,workbuddy --dry-run
  ./scripts/link.sh --agent all
  ./scripts/link.sh --skill tavern-aesthetic --agent cursor --copy
EOF
}

agent_dir() {
  case "$1" in
    agents)             printf '%s\n' "$HOME/.agents/skills" ;;
    claude|claude-code) printf '%s\n' "$HOME/.claude/skills" ;;
    workbuddy)          printf '%s\n' "$HOME/.workbuddy/skills" ;;
    codex)              printf '%s\n' "$HOME/.codex/skills" ;;
    cursor)             printf '%s\n' "$HOME/.cursor/skills" ;;
    *) return 1 ;;
  esac
}

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --force)   FORCE=1 ;;
    --copy)    COPY=1 ;;
    -h|--help) usage; exit 0 ;;
    --skill)
      shift
      [ -n "${1:-}" ] || { echo "--skill requires an argument" >&2; exit 2; }
      IFS=',' read -ra parts <<< "$1"
      for p in "${parts[@]}"; do
        p="$(printf '%s' "$p" | tr -d '[:space:]')"
        if [ -n "$p" ]; then SKILLS+=("$p"); fi
      done
      ;;
    --agent)
      shift
      [ -n "${1:-}" ] || { echo "--agent requires an argument" >&2; exit 2; }
      IFS=',' read -ra parts <<< "$1"
      for p in "${parts[@]}"; do
        a="$(printf '%s' "$p" | tr -d '[:space:]')"
        if [ -z "$a" ]; then continue; fi
        if [ "$TARGET_SET" -eq 0 ]; then TARGETS=(); TARGET_SET=1; fi
        if [ "$a" = "all" ]; then
          for n in agents claude workbuddy codex cursor; do
            TARGETS+=("$(agent_dir "$n")")
          done
        else
          if ! d="$(agent_dir "$a")"; then
            echo "Unknown agent: ${a} (choices: agents, claude, workbuddy, codex, cursor, all)" >&2
            exit 2
          fi
          TARGETS+=("$d")
        fi
      done
      ;;
    --target)
      shift
      [ -n "${1:-}" ] || { echo "--target requires an argument" >&2; exit 2; }
      if [ "$TARGET_SET" -eq 0 ]; then TARGETS=(); TARGET_SET=1; fi
      TARGETS+=("$1")
      ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

available="$(find "$REPO/skills" -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort | tr '\n' ' ')"

SKILL_SRCS=()
linked=0; kept=0; skipped=0; conflicts=0

if [ "${#SKILLS[@]}" -eq 0 ]; then
  for src in "$REPO"/skills/*/; do
    if [ -f "$src/SKILL.md" ]; then
      SKILL_SRCS+=("${src%/}")
    else
      echo "Skipping $(basename "$src"): missing SKILL.md"
      skipped=$((skipped+1))
    fi
  done
else
  for name in "${SKILLS[@]}"; do
    src="$REPO/skills/$name"
    if [ ! -f "$src/SKILL.md" ]; then
      echo "Skill not found: $name" >&2
      echo "Available: $available" >&2
      exit 2
    fi
    SKILL_SRCS+=("$src")
  done
fi

install_one() {
  if [ "$COPY" -eq 1 ]; then
    if [ "$DRY_RUN" -eq 0 ]; then cp -R "$src" "$dest"; fi
  else
    if [ "$DRY_RUN" -eq 0 ]; then ln -s "$src" "$dest"; fi
  fi
}

for target in "${TARGETS[@]}"; do
  if [ ! -d "$target" ]; then
    if [ "$DRY_RUN" -eq 1 ]; then
      echo "[dry] Creating directory $target"
    else
      mkdir -p "$target"
      echo "Creating directory $target"
    fi
  fi
  if [ "$COPY" -eq 1 ]; then mode="copy"; else mode="symlink"; fi
  echo "→ $target [$mode]"

  for src in "${SKILL_SRCS[@]}"; do
    name="$(basename "$src")"
    dest="$target/$name"

    if [ -L "$dest" ]; then
      current="$(readlink "$dest")"
      if [ "$COPY" -eq 0 ] && [ "$current" = "$src" ]; then
        echo "  Already up to date: $name"
        kept=$((kept+1))
        continue
      fi
      if [ "$DRY_RUN" -eq 1 ]; then
        if [ "$COPY" -eq 1 ]; then
          echo "[dry] Removing symlink and copying $name"
        else
          echo "[dry] Resetting symlink $name: $current → $src"
        fi
      else
        rm "$dest"
        install_one
        echo "  Reset $name"
      fi
      linked=$((linked+1))
      continue
    fi

    if [ -e "$dest" ]; then
      if [ "$FORCE" -ne 1 ]; then
        echo "  Conflict $name: target is an existing real directory, left unchanged (use --force to overwrite)"
        conflicts=$((conflicts+1))
        continue
      fi
      if [ "$DRY_RUN" -eq 1 ]; then
        echo "[dry] Moving $dest aside and reinstalling $name"
      else
        mkdir -p "$target/.trash"
        mv "$dest" "$target/.trash/$name.$(date +%Y%m%d%H%M%S)"
        install_one
        echo "  Replaced $name"
      fi
      linked=$((linked+1))
      continue
    fi

    if [ "$DRY_RUN" -eq 1 ]; then
      if [ "$COPY" -eq 1 ]; then
        echo "[dry] Copying $name → $dest"
      else
        echo "[dry] Creating symlink $name → $src"
      fi
    else
      install_one
      echo "  Installed $name"
    fi
    linked=$((linked+1))
  done
done

echo "---"
echo "Installed $linked / Up to date $kept / Conflicts $conflicts / Skipped $skipped"
[ "$conflicts" -eq 0 ] || exit 1
