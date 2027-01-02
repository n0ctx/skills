#!/bin/sh
# Deliberately no dependency downloads, workspace overrides or cached test results.
set -eu
cd "$(dirname "$0")"
unset XHS_TEST_URL GOFLAGS
export GOPRIVATE= GONOPROXY=none GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off GOENV=off
export XHS_TEST_BROWSER=1
echo 'OFFLINE: synthetic site replay, not a live compatibility check. No scan needed.'
log=$(mktemp)
trap 'rm -f "$log"' EXIT
result=0
go test -mod=readonly -count=1 -v ./... >"$log" 2>&1 || result=$?
# Hide the simulated QR prompt. Preserve Go's exit status even without pipefail.
awk '!/^Scan the temporary login QR /' "$log"
[ "$result" -eq 0 ] || exit "$result"
for test in TestBrowserSession TestLockedKeychain TestReplayAnonymous TestRemoteLogin TestExpiredRemoteLogin TestReopenedGuest \
    TestSearchReuseProcess TestBrowserServerDelay TestProcessRefresh TestRetryAcrossProcesses TestKilledOperation \
    TestBatchReuse TestBatchStop TestDocumentRefusal TestRestrictionReason TestVerifyGuest TestDuplicateLimit TestDoubleLoginDiagnostics TestDeviceLoginDiagnostics TestShortVideo TestLongerAudio; do
    grep -q "^--- PASS: $test " "$log" || { echo "Missing replay: $test" >&2; exit 1; }
done
go vet -mod=readonly ./...
echo 'Verified offline: login, search, reference reads, anonymous fallback, cache isolation and media.'
