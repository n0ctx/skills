package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/chromedp/chromedp"
)

// Chrome watches fd 3 for EOF even with CDP on the normal port. The
// otherwise unused reply fd 4 carries a flock through asynchronous exit.
// Neither guarantee depends on a defer running in the killed CLI.
func watchOwner(opts chrome, profile string) (chrome, func(), error) {
	input, owner, err := os.Pipe()
	if err != nil {
		return nil, nil, stateFailure
	}
	output, err := os.OpenFile(filepath.Join(filepath.Dir(profile), "browser.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		input.Close()
		owner.Close()
		return nil, nil, stateFailure
	}
	closeAll := func() { input.Close(); owner.Close(); output.Close() }
	if syscall.Flock(int(output.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		closeAll()
		return nil, nil, stateFailure
	}
	return append(opts, chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
		cmd.Args = append(cmd.Args, "--remote-debugging-pipe")
		cmd.ExtraFiles = []*os.File{input, output}
	})), closeAll, nil
}
