//go:build windows

package main

import "github.com/lumiocraft/lumio-smash/internal/overlay"

func runOverlay(version string, opts options) error {
	return overlay.Run(version, overlay.Options(opts))
}

func selftestOverlay() error { return overlay.SelfTest() }
