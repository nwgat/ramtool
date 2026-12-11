package main

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

const rebarThresholdBytes uint64 = 1 << 30 // 1 GiB (standard non-ReBAR GPU VRAM BAR is 256 MiB)

type ReBARStatus struct {
	Value   string
	Enabled bool
}

type pciMemoryRange struct {
	Base uint64
	End  uint64
}

func (r pciMemoryRange) Size() uint64 {
	if r.End < r.Base {
		return 0
	}
	if r.Base == 0 && r.End == ^uint64(0) {
		return ^uint64(0)
	}
	return r.End - r.Base + 1
}

// parseMemDesRange extracts AllocBase and AllocEnd from a Win32 MEM_DES or
// MEM_LARGE_DES structure (both have identical 32-byte little-endian headers:
// uint32 Count, uint32 Type, uint64 AllocBase, uint64 AllocEnd, uint32 Flags, uint32 Reserved).
func parseMemDesRange(buf []byte) (pciMemoryRange, bool) {
	if len(buf) < 24 {
		return pciMemoryRange{}, false
	}
	base := binary.LittleEndian.Uint64(buf[8:16])
	end := binary.LittleEndian.Uint64(buf[16:24])
	if end < base {
		return pciMemoryRange{}, false
	}
	return pciMemoryRange{Base: base, End: end}, true
}

func parseUTF16MultiSZ(buf []uint16) []string {
	var out []string
	start := 0
	for i, ch := range buf {
		if ch != 0 {
			continue
		}
		if i == start {
			break
		}
		out = append(out, string(utf16.Decode(buf[start:i])))
		start = i + 1
	}
	return out
}

func isPCIDeviceID(deviceID string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(deviceID)), "PCI\\")
}

func evaluateResizableBAR(ranges []pciMemoryRange, foundPCIGPU bool) ReBARStatus {
	if !foundPCIGPU || len(ranges) == 0 {
		return ReBARStatus{Value: "Unknown", Enabled: false}
	}
	for _, r := range ranges {
		if r.Size() >= rebarThresholdBytes {
			return ReBARStatus{Value: "Enabled", Enabled: true}
		}
	}
	return ReBARStatus{Value: "Disabled", Enabled: false}
}
