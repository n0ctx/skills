//go:build !darwin

package main

// Keep chromedp's native process setup (including Linux Pdeathsig).
func watchOwner(opts chrome, _ string) (chrome, func(), error) { return opts, func() {}, nil }
