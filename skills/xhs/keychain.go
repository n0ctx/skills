package main

import (
	"context"
	"os/exec"
	"runtime"
	"time"
)

// keychainOpen reports whether Chrome can decrypt its cookies here. With the
// macOS keychain locked, as it usually is over SSH, Chrome deletes cookies it
// cannot read, which would destroy the saved login.
var keychainOpen = func(ctx context.Context) bool {
	if runtime.GOOS != "darwin" {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/security", "show-keychain-info").Run() == nil
}

var keychainLocked = failure{"keychain_locked", "the macOS keychain is locked or unavailable in this session, which is usual over SSH; run xhs from the computer's own desktop session. The saved login was not touched"}
