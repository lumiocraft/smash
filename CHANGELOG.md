# Changelog

## 1.0.0 - 2026-11-30

First release.

- Every key and click pops a bright shape: letters and numbers get a big letter badge, other keys make stars, hearts, rings and blobs.
- Every key plays a note from a pentatonic scale, so mashing always sounds fine. `--quiet` turns sound off.
- The keyboard is locked to the toy, so a toddler cannot close it, switch windows or open menus with the keys.
- Parent exit: hold Esc and F12 together for two seconds.
- Stops by itself after 60 minutes (`--minutes N`, 0 for never), so a bug can never lock the keyboard for good.
- Pure Go, no cgo, no network, no files written. Keys are never recorded.
