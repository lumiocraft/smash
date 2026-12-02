// Command smash turns the screen into a toddler toy. Every key and
// click pops a bright shape and plays a note, and the grown-up keys stay
// locked away until a parent holds the exit keys.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/smash/internal/smash"
)

// version is stamped by build.ps1 / the release workflow; the default
// matches the latest changelog entry so plain `go build` (as the README
// shows) still reports a real version.
var version = "1.1.0"

type options struct {
	Minutes int
	Quiet   bool
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		minutes     = flag.Int("minutes", 60, "stop by itself after this many minutes (0 = never)")
		quiet       = flag.Bool("quiet", false, "no sounds")
		selftest    = flag.Bool("selftest", false, "run a short self-test and exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF into assets/ and exit")
	)
	flag.Parse()
	if *showVersion {
		fmt.Println("smash", version)
		return
	}
	if *makeGIF {
		_ = os.MkdirAll("assets", 0o755)
		if err := smash.WriteDemoGIF(filepath.Join("assets", "demo.gif")); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif")
		return
	}
	if *selftest {
		m := smash.NewModel(1)
		for i := 0; i < 20; i++ {
			m.Spawn(rune('A'+i), -1, -1)
			m.Update(0.05)
		}
		img := smash.FrameImage(m, 160, 90, 1)
		lit := 0
		for i := 0; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 60 || img.Pix[i+1] > 60 || img.Pix[i+2] > 100 {
				lit++
			}
		}
		if lit < 300 {
			fmt.Fprintln(os.Stderr, "selftest failed: stage drew almost nothing")
			os.Exit(1)
		}
		if err := selftestOverlay(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: model, renderer and window")
		return
	}
	if *minutes < 0 {
		fmt.Fprintln(os.Stderr, "smash: -minutes must be 0 (never stop) or more")
		os.Exit(2)
	}

	if err := runOverlay(version, options{Minutes: *minutes, Quiet: *quiet}); err != nil {
		fmt.Fprintln(os.Stderr, "smash:", err)
		os.Exit(1)
	}
}
