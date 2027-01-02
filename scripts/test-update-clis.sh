#!/bin/sh
# Test update-clis.sh offline, with a temporary home and a stand-in for Go. The stand-in's programs
# are shell scripts whose second line holds their version.
set -u
script=$(cd "$(dirname "$0")" && pwd)/update-clis.sh
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
export HOME="$root/home" FAKE="$root/fake"
bin="$HOME/.local/bin"
state="$HOME/Library/Application Support/skill-clis"
v1=v0.0.0-20260101000000-aaaaaaaaaaaa
v2=v0.0.0-20260102000000-bbbbbbbbbbbb
v3=v0.0.0-20260103000000-cccccccccccc
mkdir -p "$root/tools" "$FAKE"
PATH="$root/tools:$PATH"
export PATH

cat >"$root/tools/go" <<'GO'
#!/bin/sh
case "$1 $2" in
  "version -m") printf '\tmod\tx\t%s\th1:x\n' "$(sed -n '2s/^# //p' "$3")" ;;
  "mod download")
    [ -z "${STALL:-}" ] || { trap '' ALRM; exec sleep 20; } # like Go, ignores SIGALRM
    version=${4##*@}
    [ "$version" = latest ] && version=$(cat "$FAKE/latest")
    [ -d "$FAKE/$version" ] || { echo '"Error": "not found"'; exit 1; }
    printf '{\n\t"Version": "%s",\n\t"Dir": "%s",\n\t"GoMod": "%s"\n}\n' "$version" "$FAKE/$version" "$FAKE/$version/go.mod" ;;
  "build -o")
    sleep "${SLOW:-0}"
    mkdir -p bin && cp "$FAKE/$(awk '$1 == "require" { print $3 }' go.mod).program" "$3" && chmod 755 "$3" ;;
  *) exit 1 ;;
esac
GO
chmod 755 "$root/tools/go"

# release VERSION SOURCE STATUS_EXIT: publish a version
release() {
  mkdir -p "$FAKE/$1"
  echo 'go 1.23' >"$FAKE/$1/go.mod"
  echo "$2" >"$FAKE/$1/source"
  # shellcheck disable=SC2016 # the program expands it
  printf '#!/bin/sh\n# %s\n[ "$1" != status ] || exit %s\n' "$1" "$3" >"$FAKE/$1.program"
}
# begin INSTALLED LATEST: start a case with a clean home
begin() {
  rm -rf "$HOME"
  mkdir -p "$bin"
  cp "$FAKE/$1.program" "$bin/xhs"
  chmod 755 "$bin/xhs"
  echo "$2" >"$FAKE/latest"
}
# expect CASE EXIT OUTPUT VERSION: run, then compare
expect() {
  out=$("$script" run 2>&1)
  code=$?
  compare "$1" "$2" "$3" "$4"
}
compare() {
  case "$out" in *"$3"*) matched=yes ;; *) matched=no ;; esac
  if [ "$code" = "$2" ] && [ $matched = yes ] && [ "$(sed -n '2s/^# //p' "$bin/xhs")" = "$4" ] &&
    [ ! -e "$bin/bili" ] && [ -z "$(find "$bin" -name '.*' -type f)" ]; then
    echo "ok   $1"
  else
    echo "FAIL $1: exit $code, output: $out"
    failed=1
  fi
}
failed=0

# A published version's files never change, so each case that needs other files publishes again.
release $v1 one 0
release $v2 two 0
begin $v1 $v2
expect "updates" 0 "updated from $v1 to $v2" $v2
cmp -s "$state/xhs.previous" "$FAKE/$v1.program" || { echo "FAIL keeps the previous copy"; failed=1; }
expect "is current after updating" 0 "xhs: current" $v2
begin $v2 $v1
expect "never goes back" 0 "keeping $v2" $v2
release $v3 two 0
begin $v2 $v3
expect "ignores commits that leave its files alone" 0 "xhs: current" $v2
[ ! -e "$state/xhs.previous" ] || { echo "FAIL leaves the previous copy alone"; failed=1; }
begin $v1 missing
expect "keeps the program when the check fails" 1 "check failed" $v1
release $v2 two 1
begin $v1 $v2
expect "rejects a broken release" 1 "kept the old program" $v1
release $v1 one 1
begin $v1 $v2
expect "updates when saved state breaks both" 0 "updated from" $v2
release $v2 two 0
begin $v1 $v2
echo junk >"$bin/xhs"
expect "repairs a damaged program" 0 "updated from" $v2
[ ! -e "$state/xhs.previous" ] || { echo "FAIL does not back up a damaged program"; failed=1; }

begin $v1 $v2
export STALL=1 CHECK_LIMIT=1
started=$(date +%s)
expect "gives up on a stalled download" 1 "check failed" $v1
[ $(($(date +%s) - started)) -lt 10 ] || { echo "FAIL gives up in time"; failed=1; }
unset STALL CHECK_LIMIT

begin $v1 $v2
SLOW=2 "$script" run >/dev/null 2>&1 &
sleep 1
out=$("$script" run 2>&1)
code=$?
compare "refuses a second run at once" 75 "" $v1
wait
[ "$(sed -n 2p "$bin/xhs")" = "# $v2" ] || { echo "FAIL the first run finishes"; failed=1; }
exit $failed
