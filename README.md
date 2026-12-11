# ramtool
[![Go](https://github.com/nwgat/ramtool/actions/workflows/go.yml/badge.svg)](https://github.com/nwgat/ramtool/actions/workflows/go.yml)

A lightweight native Windows GUI utility written in Go to inspect installed RAM, channel mode, and memory speeds via WMI (`Win32_PhysicalMemory`), with an automatic PowerShell `Get-CimInstance` fallback if WMI is unavailable.

<img height="300" alt="image" src="https://github.com/user-attachments/assets/2f038a09-d0ba-4537-b3db-63b716b88eb7" />

# Explanation

**OK** everything is running as it should
**!** 4 sticks with different speeds detected, or 2 sticks in non-preferred slots like A1/B1 on a 4-slot board (orange warning)
**X** your not running in dual channel or your speed is wrong

## Features

- **Summary overview**: Displays channel mode (`Single-Channel` / `Dual-Channel`), total installed RAM, active memory speed(s), and Resizable BAR status (`Enabled` / `Disabled` / `Unknown`, detected via Windows CfgMgr32 PCI display adapter memory ranges).
- **Per-DIMM breakdown**: Lists each installed module with Slot (Locator), Bank / Channel, Capacity, Rated Speed (decoded from the DIMM part number for major vendors with automatic fallback to WMI `Speed`), Active Speed, and Part Number.
- **Health / status indicators**:
  - **Mode** turns green when running in Dual-Channel (2 or more channels), or orange when 2 sticks are installed in non-preferred inner slots (e.g. `A1`/`B1` instead of `A2`/`B2`) on a 4-slot motherboard.
  - **Active Speed** (per-DIMM and summary) turns green when the active clock speed is **2933 MT/s or above** and within **±10%** of the module's rated speed (and orange in the summary when 4 sticks of different speeds are detected).
  - **Resizable BAR** turns green when a PCI display adapter has a large memory BAR (>= 1 GiB) allocated.
  - **Status card** shows a green **OK** when Dual-Channel is active and all DIMMs are running at **2933 MT/s or above** and within ±10% of their rated speed, an orange **!** with a hover tooltip when Dual-Channel is active with 4 sticks of different speeds or 2 sticks in non-preferred slots (`A1`/`B1` on a 4-slot board), or a red **X** with a `"not running at optimal settings"` hover tooltip otherwise.
- **Clipboard shortcuts**: Press `Ctrl+C` to copy the report as an ASCII table, or `Ctrl+Shift+C` to copy a screenshot of the window to the clipboard.
- **Native Win32 GUI**: No external GUI framework dependencies and no console/terminal window on startup.

## Requirements

- Windows
- Go (see `go.mod`)

## Build

Build as a Windows GUI executable (no console window):

```sh
go build -ldflags="-H=windowsgui" -o ramtool.exe .
```

To cross-compile from Linux or macOS:

```sh
GOOS=windows GOARCH=amd64 go build -ldflags="-H=windowsgui" -o ramtool.exe .
```

## License

Licensed under the [GNU General Public License v3.0](LICENSE).
