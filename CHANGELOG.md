# Changelog

## 1.1.0 - 2026-12-03

Renamed from "Lumio Smash" to "Smash" everywhere: window title, executable `smash.exe`, ZIP names `smash-<version>-windows-<arch>.zip`, `cmd/smash`, the CI snapshot variable `SMASH_SNAPSHOT`. Removed the shop links footer from the README and an unused leftover constant. Keys, sounds, locking and the exit combo are unchanged.

## 1.0.1 - 2026-12-01

Restyle. Keys, sounds, locking and the exit combo are unchanged.

- New warm color set (pink, amber, green, orange, light pink, red, yellow, olive). The blue, purple and teal shapes are gone.
- Stage is warm charcoal instead of navy. The faint drifting dots are now solid dark grey, not translucent color.
- Removed the soft halo around each shape. Faces use warm brown features.
- README image redrawn with an exact-color GIF palette. The old real-window screenshot is removed because it showed the old look.

## 1.0.0 - 2026-11-30

First release.

- Every key and click pops a bright shape: letters and numbers get a big letter badge, other keys make stars, hearts, rings and blobs.
- Every key plays a note from a pentatonic scale, so mashing always sounds fine. `--quiet` turns sound off.
- The keyboard is locked to the toy, so a toddler cannot close it, switch windows or open menus with the keys.
- Parent exit: hold Esc and F12 together for two seconds.
- Stops by itself after 60 minutes (`--minutes N`, 0 for never), so a bug can never lock the keyboard for good.
- Pure Go, no cgo, no network, no files written. Keys are never recorded.
