//go:build !windows

package main

import "fmt"

func runOverlay(version string, opts options) error {
	fmt.Println("Lumio Smash is a Windows toy. Build it on Windows to run it.")
	fmt.Println("You can still render the demo with --gif and run --selftest here.")
	return nil
}

func selftestOverlay() error { return nil }
