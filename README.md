# WinSwitch

**Automated Alt+Tab for Windows.** WinSwitch cycles through a playlist of your
open windows on a fixed timer — and can optionally cycle the *tabs* inside
tabbed apps (Chrome, VS Code, Explorer, …) too. Great for dashboards, kiosks,
monitoring walls, screen recording, or just keeping several apps in rotation
hands-free.

> Windows 10 / 11 (64-bit) only.

---

## Features

- 🔎 **Auto window detection** — lists your visible, real top-level windows and
  refreshes automatically (system/tool/hidden windows are filtered out).
- 🎵 **Playlist** — add, remove, reorder, and enable/disable the windows you
  want in the rotation.
- ⏱️ **Single global timer** — one interval for everything (seconds, minutes,
  or hours). `0s → App 1`, `15s → App 2`, `30s → App 3`, …
- 🔁 **Repeat mode** — loop the playlist, or stop after the last window.
- 🗂️ **Inner tab switching (per window)** — mark a window (e.g. VS Code or
  Chrome) to also cycle its tabs. WinSwitch detects when the tabs have wrapped
  around (by watching the window title) and moves on — so it never dwells on an
  app that has fewer tabs than expected.
- ⏯️ **Full transport controls** — Start, Pause, Resume, Stop, Next, Previous.
- ⏳ **Live countdown** — a ring showing the current window, the next one, and
  seconds remaining.
- 💾 **Auto-save / restore** — your playlist and settings persist between runs.

---

## How it works

```
Frontend (React)  ──►  App facade  ──►  SchedulerService  ──►  WindowService  ──►  Windows API
```

- Only the **WindowService** (and the `internal/windows` package under it) ever
  touches the Windows API.
- The **scheduler** is OS-agnostic: it activates windows and sends tab
  shortcuts through an injected interface and reports progress via events.
- Window activation uses the `AttachThreadInput` + foreground-lock workaround so
  it works reliably even when WinSwitch is running in the background.

---

## Requirements

### To run the app
- Windows 10 or 11 (64-bit)
- The **WebView2 Runtime** — preinstalled on Windows 11 and on virtually all
  up-to-date Windows 10 machines (ships with Microsoft Edge). If missing, get
  the free *Evergreen* runtime from Microsoft.

### To build from source
- [Go](https://go.dev/dl/) **1.21+**
- [Wails CLI](https://wails.io/) **v2** — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- [Node.js](https://nodejs.org/) **18+** and npm

Verify your toolchain with:

```bash
wails doctor
```

---

## Getting started

Clone the repo:

```bash
git clone https://github.com/Saurabh4141/WinSwitch.git
cd WinSwitch
```

### Run in development (hot reload)

```bash
wails dev
```

### Build a production executable

```bash
wails build
```

The binary is produced at:

```
build/bin/WinSwitch.exe
```

Just double-click `WinSwitch.exe` to run it — it's a single self-contained
executable (aside from the WebView2 runtime described above).

---

## Usage

1. **Pick your windows.** In **Detected Windows** (left), click **Add** on each
   app you want in the rotation. The software name is shown on top with the
   open document/title beneath it. Use the search box to filter.
2. **Arrange the playlist** (center). Reorder with the ▲/▼ arrows, toggle an
   entry in/out of the rotation with its switch, or remove it with ✕.
3. **Set the timer** (left). Type an interval and choose **Seconds / Minutes /
   Hours**. Toggle **Repeat** to loop or stop at the end.
4. **(Optional) Enable tab switching per window.** On any playlist entry, click
   the **Tabs** chip to turn on inner tab cycling, then set the *max* number of
   tabs to cycle. WinSwitch stops early automatically if the app has fewer tabs.
5. **Start.** Use the transport controls (right): **Start / Pause / Resume /
   Stop**, and **◀ / ▶** to jump between windows manually. The ring shows the
   current window, the next one, and the countdown.

> Tip: hover any button to see a tooltip describing what it does.

---

## Configuration

Settings (playlist, interval, unit, repeat, and per-window tab options) are
saved automatically to:

```
%APPDATA%\AutoWindowSwitcher\config.json
```

and restored on the next launch. Delete this file to reset to defaults.

---

## Project structure

```
WinSwitch/
├── main.go                     # Wails entry point
├── app.go                      # Bound facade exposed to the frontend
├── internal/
│   ├── models/                 # Window, Settings, PlaylistItem
│   ├── windows/                # THE ONLY package that calls the Windows API
│   ├── scheduler/              # Global timer + tab-cycle engine (OS-agnostic)
│   ├── playlist/               # Pure add/remove/reorder/resolve logic
│   ├── storage/                # JSON config load/save
│   └── services/               # WindowService + SchedulerService
└── frontend/                   # React + TypeScript + Tailwind UI
```

---

## Testing

```bash
go test ./...
```

Live tests that steal focus or inject keystrokes are gated behind an
environment variable so they don't disrupt normal runs:

```powershell
# PowerShell
$env:AWS_ACTIVATE_TEST = "1"; go test ./internal/windows/ -v
```

---

## Limitations

- **Windows only.** WinSwitch relies on the Win32 API and WebView2.
- **Tab detection** works by watching the window title change as tabs switch,
  which covers Chrome/Edge, VS Code, and Windows 11 Explorer/Notepad. An app
  that keeps an identical title across tabs is treated as single-tab (shown
  once, then skipped) — a safe fallback.
- Some elevated/administrator windows can't be activated by a non-elevated app;
  run WinSwitch as administrator if you need to switch to those.

---

## License

Released under the [MIT License](LICENSE).
