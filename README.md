# mempress

A small macOS utility that displays real-time memory pressure as a scrolling bar graph. **Built for monitoring RAM usage and pressure while running local AI models.**

![mempress Screenshot](mempress.png)

## Overview

mempress opens a **small always-on-top window** showing your system's memory pressure as a "graph". The bars are color-coded:

| Pressure | Color  | Meaning           |
| -------- | ------ | ----------------- |
| 0–70%    | Green  | Normal            |
| 70–80%   | Orange | Moderate pressure |
| 80–100%  | Red    | High pressure     |

## How it works

1. Calls the `memory_pressure` macOS CLI tool every 1.5 seconds
2. Parses the free memory percentage from the output
3. Calculates pressure: `100 - free%`
4. Displays the last 100 readings as a scrolling bar graph

## Requirements

- macOS (uses the built-in `memory_pressure` command)
- Go 1.26+
- [Wails CLI](https://wails.io/) (required — this app cannot be built with `go build` alone)

## Build & Run

This project requires the Wails CLI to build.

```bash
# Install the Wails CLI once
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Dev server with hot reload
wails dev

# Production build (creates mempress.app)
wails build
```

The built binary will be in `build/bin/mempress.app`.

## License

MIT
