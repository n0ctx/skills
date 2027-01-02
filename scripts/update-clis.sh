#!/bin/sh
# Keep the bili and xhs programs current on macOS. Run with -h for usage.
set -u

LABEL=io.github.n0ctx.skill-clis
REPO=github.com/n0ctx/skills/skills
BIN="$HOME/.local/bin"
SELF="$BIN/update-skill-clis"
STATE="$HOME/Library/Application Support/skill-clis"
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"
# launchd starts with a minimal PATH, and a user's saved GOFLAGS must not change the build.
PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin"
export PATH GOFLAGS=-mod=mod GOWORK=off

usage() {
  cat <<'EOF'
Usage: update-clis.sh [run|install|uninstall|status]

  run        Update bili and xhs in ~/.local/bin now (default). Skips a program that is not there.
  install    Update now, then every hour and at login, through launchd
  uninstall  Stop the scheduled updates; the programs stay
  status     Show installed versions, the schedule and the latest results
EOF
}

note() {
  printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M')" "$1" >>"$STATE/log"
  tail -n 200 "$STATE/log" >"$STATE/log.new" && mv "$STATE/log.new" "$STATE/log"
  printf '%s\n' "$1"
}

field() { sed -n "s/^[[:space:]]*\"$1\": \"\(.*\)\",\{0,1\}\$/\1/p"; }

# The commit time inside a Go pseudo-version, such as 20270102132657.
stamp() { printf '%s' "$1" | sed -n 's/.*[.-]\([0-9]\{14\}\)-[0-9a-f]\{12\}.*/\1/p'; }

# limited SECONDS COMMAND...: a stalled download must not hold the lock forever. Go ignores SIGALRM,
# so the parent has to kill it.
limited() {
  perl -e '
    my $seconds = shift;
    my $pid = fork;
    die "fork: $!\n" unless defined $pid;
    unless ($pid) { exec @ARGV; exit 127 }
    $SIG{$_} = sub { kill "KILL", $pid } for qw(ALRM INT TERM HUP);
    alarm $seconds;
    1 while waitpid($pid, 0) == -1 && $!{EINTR};
    exit($? & 127 ? 128 + ($? & 127) : $? >> 8);
  ' "$@"
}

# The body is a subshell, so its trap and temporary folder stay private.
update() (
  name=$1
  current="$BIN/$name"
  [ -f "$current" ] || exit 0
  rm -f "$BIN/.$name".?????? # left by a run that was killed
  tmp=$(mktemp -d) || exit 1
  staged=
  trap 'rm -rf "$tmp" ${staged:+"$staged"}' EXIT
  cd "$tmp" || exit 1 # away from any go.mod
  if ! limited "${CHECK_LIMIT:-300}" go mod download -json "$REPO/$name@latest" >info 2>err; then
    note "$name: check failed: $(cat info err | tr '\n\t' '  ' | tail -c 300)"
    exit 1
  fi
  version=$(field Version <info)
  installed=$(go version -m "$current" 2>/dev/null | awk '$1 == "mod" { print $3 }')
  if "$current" --help >/dev/null 2>&1; then
    have=$(stamp "$installed")
    new=$(stamp "$version")
    if [ -n "$have" ] && [ -n "$new" ] && [ "$have" -gt "$new" ]; then
      echo "$name: keeping $installed, newer than $version"
      exit 0
    fi
    # Every commit to the repository makes a new version and sum, so compare the files themselves.
    if limited 300 go mod download -json "$REPO/$name@$installed" >old 2>/dev/null &&
      diff -rq "$(field Dir <old)" "$(field Dir <info)" >/dev/null 2>&1; then
      echo "$name: current"
      exit 0
    fi
  fi
  # "go install $name@version" also looks up the repository root, which is not a Go module, and
  # can fail on its missing checksum. Requiring the module directly keeps every checksum check.
  { echo "module build"; grep '^go ' "$(field GoMod <info)"; echo "require $REPO/$name $version"; } >go.mod
  if ! limited 900 go build -o "bin/$name" "$REPO/$name" 2>err; then
    note "$name: build of $version failed: $(tr '\n\t' '  ' <err | tail -c 300)"
    exit 1
  fi
  # Both commands are local. status reads saved state; if the old program cannot either, the new
  # one is not to blame and may be the fix.
  if ! "$tmp/bin/$name" --help >/dev/null 2>err ||
    { ! "$tmp/bin/$name" status >/dev/null 2>err && "$current" status >/dev/null 2>&1; }; then
    note "$name: kept the old program; $version failed: $(tr '\n\t' '  ' <err | tail -c 300)"
    exit 1
  fi
  # Keep one old copy, and rename into place so no caller sees half a program.
  staged=$(mktemp "$BIN/.$name.XXXXXX") || exit 1
  # A damaged program must not replace the last good copy.
  if { ! "$current" --help >/dev/null 2>&1 || cp -p "$current" "$STATE/$name.previous"; } &&
    cp "$tmp/bin/$name" "$staged" && chmod 755 "$staged" && mv -f "$staged" "$current"; then
    note "$name: updated from ${installed:-an unknown version} to $version"
  else
    note "$name: could not replace $current"
    exit 1
  fi
)

run() {
  mkdir -p "$STATE" || return 1
  command -v go >/dev/null || { note "Go is not installed"; return 1; }
  result=0
  for name in bili xhs; do update "$name" || result=1; done
  date '+%Y-%m-%d %H:%M' >"$STATE/last-run"
  return $result
}

install_job() {
  [ "$(uname)" = Darwin ] || { echo "install needs macOS; use run from your own scheduler" >&2; return 1; }
  command -v go >/dev/null || { echo "install Go first" >&2; return 1; }
  # launchd may not read ~/Desktop or ~/Documents, so it runs a copy.
  mkdir -p "$BIN" "$STATE" "$(dirname "$PLIST")" || return 1
  cp "$0" "$SELF.new" && chmod 755 "$SELF.new" && mv -f "$SELF.new" "$SELF" || return 1
  cat >"$PLIST" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$LABEL</string>
  <key>ProgramArguments</key><array><string>/bin/sh</string><string>$SELF</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>StartInterval</key><integer>3600</integer>
  <key>ProcessType</key><string>Background</string>
</dict>
</plist>
EOF
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null
  # bootout finishes in the background; the next bootstrap can briefly fail.
  for _ in 1 2 3 4 5; do
    if launchctl bootstrap "gui/$(id -u)" "$PLIST" 2>/dev/null; then
      echo "Scheduled: updating now in the background, then every hour and at login. Check with: $SELF status"
      return 0
    fi
    sleep 1
  done
  echo "launchd did not accept $PLIST" >&2
  return 1
}

uninstall_job() {
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null
  rm -rf "$PLIST" "$SELF" "$STATE"
  echo "Scheduled updates removed"
}

status() {
  for name in bili xhs; do
    [ -f "$BIN/$name" ] && echo "$name $(go version -m "$BIN/$name" 2>/dev/null | awk '$1 == "mod" { print $3 }')"
  done
  if launchctl print "gui/$(id -u)/$LABEL" >/dev/null 2>&1; then echo "schedule: on"; else echo "schedule: off"; fi
  echo "last run: $(cat "$STATE/last-run" 2>/dev/null || echo never)"
  tail -n 5 "$STATE/log" 2>/dev/null
  return 0
}

case "${1:-run}" in
  run)
    # One run at a time: the schedule and a manual run can overlap.
    mkdir -p "$STATE" || exit 1
    if [ -x /usr/bin/lockf ]; then
      exec /usr/bin/lockf -k -t 0 "$STATE/lock" /bin/sh "$0" locked
    else
      exec flock -n -E 75 "$STATE/lock" /bin/sh "$0" locked
    fi
    ;;
  locked) run ;; # internal: run, with the lock held
  install) install_job ;;
  uninstall) uninstall_job ;;
  status) status ;;
  -h | --help) usage ;;
  *) usage >&2; exit 2 ;;
esac
