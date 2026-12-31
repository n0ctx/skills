package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/chromedp/chromedp"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestKilledBrowserOwner(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	browser := chrome{chromedp.Flag("use-mock-keychain", true), chromedp.Flag("password-store", "basic"), chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND"), chromedp.Flag("no-proxy-server", true)}
	if os.Getenv("XHS_OWNER_CHILD") == "1" {
		t.Setenv("HOME", os.Getenv("XHS_TEST_HOME"))
		s, done, err := openSession(context.Background(), "status")
		if err != nil || s.Dir == "" {
			t.Fatal(err)
		}
		defer done()
		t.Fatal(browser.open(context.Background(), s.profile(), backgroundPage, func(b context.Context) error {
			fmt.Println(chromedp.FromContext(b).Browser.Process().Pid)
			<-b.Done()
			return b.Err()
		}))
	}
	s := saved(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestKilledBrowserOwner$")
	cmd.Env = append(os.Environ(), "XHS_OWNER_CHILD=1", "XHS_TEST_HOME="+os.Getenv("HOME"), "TMPDIR="+t.TempDir())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line := bufio.NewScanner(stdout)
	ok := line.Scan()
	pid, err := strconv.Atoi(line.Text())
	if ok && err == nil && pid > 1 {
		if err := syscall.Kill(pid, syscall.SIGSTOP); err != nil {
			t.Fatal(err)
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if !ok || err != nil || pid <= 1 {
		t.Fatalf("no browser: %q", line.Text())
	}
	wait, stop := context.WithTimeout(ctx, 200*time.Millisecond)
	_, unlock, blocked := openSession(wait, "logout")
	unlock()
	stop()
	_ = syscall.Kill(pid, syscall.SIGCONT)
	if blocked == nil {
		t.Error("logout acquired a live Chrome profile")
	}
	until := time.Now().Add(4 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(until) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatal("Chrome survived owner death")
		}
		time.Sleep(50 * time.Millisecond)
	}
	for range 2 {
		active, release, err := openSession(ctx, "status")
		if err != nil || active.Dir != s.Dir {
			t.Fatal(err)
		}
		err = browser.open(ctx, s.profile(), backgroundPage, func(context.Context) error { return nil })
		release()
		if err != nil {
			t.Fatal(err)
		}
	}
}
