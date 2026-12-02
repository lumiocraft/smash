<p align="center">
  <img src="assets/demo.gif" alt="Smash: warm letters, stars and faces pop up as keys are mashed" width="480">
</p>

<h1 align="center">Smash</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/smash/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/smash/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/smash/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/smash?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/smash?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  Let your toddler mash the keyboard without breaking anything.<br>
  Every key pops a bright shape and plays a note. The real keys are locked away until you say so.<br>
  One small exe. No installer, no account, no network, no sound files.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#how-to-exit">How to exit</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## Step by step

1. Double-click `smash.exe` (or run `smash.exe --quiet --minutes 20`). The screen goes dark and the toy takes the keyboard.
2. Hand over the keyboard. Each key pops a letter, a number or a shape; clicks make stars, hearts and faces.
3. To stop, hold **Esc and F12** for two seconds.

**1. The program** (real run on Windows)

![smash.exe -version on Windows](assets/win-1-version.png)

**2. The real window** after the self-test mashes some keys (pixels handed to Windows, from a windows-latest CI run)

![the Smash window on Windows with letters, stars and hearts](assets/win-2-window.png)

**3. The self-test result**

![smash.exe -selftest exits 0](assets/win-3-selftest.png)

These three come from the `screens` workflow (GitHub Actions, windows-latest). The window picture is the stage buffer the app gives to Windows, placed on a plain dark backdrop; it is not a desktop screen capture. `assets/demo.gif` at the top is drawn by the app's own renderer.

## About the image

`assets/demo.gif` is drawn by the app's own renderer (`go run ./cmd/smash --gif`) with pretend key presses ("SMASH 123 ABC"). It is not a screenshot of the Windows window. The real-window pictures above come from a Windows CI run of the current build.

## Design

Warm charcoal stage, solid shapes in warm pinks, oranges, yellows and greens. No gradients, glow, blur or fading halos. No blue or purple. Warm and friendly suits a toddler toy.

## What it does

- **Every key is a toy.** Press a letter or a number and a big badge with that letter pops up, which is a nice way to meet the alphabet. Other keys and every mouse click make stars, hearts, rings and little faces.
- **Every key is a note.** Keys play notes from a pentatonic scale, so any amount of mashing sounds okay. Use `--quiet` for silence.
- **Nothing else can be reached.** The toy covers the screen and takes the keyboard, so little hands cannot close windows, switch apps or send half an email to your boss.
- **It never gets stuck.** It stops by itself after 60 minutes, and a parent can leave any time (see below).

## How to exit

**Hold Esc and F12 together for two seconds.** A child mashing at random almost never does this. If you forget, the toy stops by itself after 60 minutes (`--minutes 30` for a shorter limit, `--minutes 0` for no limit).

Windows keeps a few shortcuts to itself, and no program can take them: **Ctrl+Alt+Del** always works, and so does **Win+L** (lock). Use Ctrl+Alt+Del, then Task Manager, if you ever need to end it from outside.

## Install

1. Open the [latest release](../../releases/latest) and download the `windows-amd64` zip (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `smash.exe`.
3. Hand over the keyboard.

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. Some antivirus programs are wary of any program that takes over the keyboard, which this one does by design. You can [build it yourself](#build-it-yourself) and read every line first.

Options: `smash.exe --quiet --minutes 20`.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash` on the downloaded zip in PowerShell and compare it with the matching line.

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **Keys are not recorded.** The keyboard lock reads each key only to draw a shape and pick a note, then forgets it. No log, no file, nothing written to disk.

## Why another baby keyboard toy?

Parents have been running "baby keyboard" programs for years. The classics are old, many are no longer maintained, and some come with installers, ads or unknown downloads. Smash is one small exe with no assets: the shapes are drawn in code, the notes are generated, and it cleans up after itself, with a time limit so it can never lock you out for good.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/smash.git
cd smash
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o smash.exe ./cmd/smash
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/smash --gif` regenerates the README clip on any OS.

## How it works

- `internal/smash/model.go` holds the pops, their motion and the note scale. No Windows code, which is what the unit tests cover.
- `internal/smash/render.go` is a small anti-aliased software renderer with a built-in 5x7 pixel font. The picture is drawn at 480 by 270 and stretched to your screen.
- `internal/overlay` is the Win32 layer: a full-screen window, a low-level keyboard hook that swallows keys, and `Beep` for the notes.

## Known limits

- Windows 10 and 11 only, and only the main screen.
- Ctrl+Alt+Del and Win+L cannot be blocked by any program. Holding Shift five times may show the Windows Sticky Keys prompt.
- The notes are plain beeps from the system, so how they sound depends on your PC.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` opens the window and runs 120 frames, without the keyboard lock), not by a person on a physical PC. The keyboard lock and the sound have only been compiled, never run. Please try it yourself with the exit combo in mind, and open an issue with your Windows version if something is off.

## License

MIT, see [LICENSE](LICENSE). All shapes are original, drawn in code by this project.


---

Made by Lumiocraft - https://github.com/lumiocraft
