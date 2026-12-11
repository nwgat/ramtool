package main

import (
	"encoding/binary"
	"reflect"
	"testing"
	"unicode/utf16"
)

func TestParseMemDesRange(t *testing.T) {
	// 16 GiB Large Memory Range: 0x000000FC00000000 - 0x000000FFFFFFFFFF
	buf := make([]byte, 32)
	binary.LittleEndian.PutUint32(buf[0:4], 0)
	binary.LittleEndian.PutUint32(buf[4:8], 24)
	binary.LittleEndian.PutUint64(buf[8:16], 0x000000FC00000000)
	binary.LittleEndian.PutUint64(buf[16:24], 0x000000FFFFFFFFFF)

	r, ok := parseMemDesRange(buf)
	if !ok {
		t.Fatal("expected parseMemDesRange to succeed")
	}
	const want16GiB uint64 = 16 << 30
	if got := r.Size(); got != want16GiB {
		t.Fatalf("r.Size() = %d, want %d", got, want16GiB)
	}

	if _, ok := parseMemDesRange(make([]byte, 16)); ok {
		t.Fatal("expected short buffer to fail")
	}

	inverted := make([]byte, 32)
	binary.LittleEndian.PutUint64(inverted[8:16], 0x2000)
	binary.LittleEndian.PutUint64(inverted[16:24], 0x1000)
	if _, ok := parseMemDesRange(inverted); ok {
		t.Fatal("expected inverted range to fail")
	}
}

func TestParseUTF16MultiSZ(t *testing.T) {
	var raw []uint16
	for _, s := range []string{`PCI\VEN_10DE&DEV_2684`, `ROOT\DISPLAY\0000`} {
		raw = append(raw, utf16.Encode([]rune(s))...)
		raw = append(raw, 0)
	}
	raw = append(raw, 0)

	got := parseUTF16MultiSZ(raw)
	want := []string{`PCI\VEN_10DE&DEV_2684`, `ROOT\DISPLAY\0000`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseUTF16MultiSZ() = %#v, want %#v", got, want)
	}
}

func TestIsPCIDeviceID(t *testing.T) {
	if !isPCIDeviceID(`PCI\VEN_10DE&DEV_2684&SUBSYS_12345678`) {
		t.Fatal("expected PCI device ID to match")
	}
	if !isPCIDeviceID(`pci\ven_1002&dev_744c`) {
		t.Fatal("expected lowercase PCI device ID to match")
	}
	if isPCIDeviceID(`ROOT\BASICDISPLAY\0000`) {
		t.Fatal("expected ROOT device ID not to match")
	}
}

func TestEvaluateResizableBAR(t *testing.T) {
	const (
		mb16  uint64 = 16 << 20
		mb256 uint64 = 256 << 20
		mb512 uint64 = 512 << 20
		gb8   uint64 = 8 << 30
		gb16  uint64 = 16 << 30
	)

	makeRange := func(base, size uint64) pciMemoryRange {
		return pciMemoryRange{Base: base, End: base + size - 1}
	}

	tests := []struct {
		name        string
		ranges      []pciMemoryRange
		foundPCIGPU bool
		want        ReBARStatus
	}{
		{
			name:        "no PCI GPU found",
			ranges:      nil,
			foundPCIGPU: false,
			want:        ReBARStatus{Value: "Unknown", Enabled: false},
		},
		{
			name:        "PCI GPU with no allocated memory ranges",
			ranges:      nil,
			foundPCIGPU: true,
			want:        ReBARStatus{Value: "Unknown", Enabled: false},
		},
		{
			name: "standard 256MB VRAM BAR only (ReBAR disabled)",
			ranges: []pciMemoryRange{
				makeRange(0xD0000000, mb16),
				makeRange(0xE0000000, mb256),
			},
			foundPCIGPU: true,
			want:        ReBARStatus{Value: "Disabled", Enabled: false},
		},
		{
			name: "512MB iGPU aperture does not false-positive as ReBAR",
			ranges: []pciMemoryRange{
				makeRange(0xC0000000, mb512),
				makeRange(0xE0000000, mb256),
			},
			foundPCIGPU: true,
			want:        ReBARStatus{Value: "Disabled", Enabled: false},
		},
		{
			name: "8GB large BAR (ReBAR enabled)",
			ranges: []pciMemoryRange{
				makeRange(0xD0000000, mb16),
				makeRange(0x7C00000000, gb8),
			},
			foundPCIGPU: true,
			want:        ReBARStatus{Value: "Enabled", Enabled: true},
		},
		{
			name: "iGPU 256MB plus dGPU 16GB large BAR (ReBAR enabled)",
			ranges: []pciMemoryRange{
				makeRange(0xE0000000, mb256),
				makeRange(0xFC00000000, gb16),
			},
			foundPCIGPU: true,
			want:        ReBARStatus{Value: "Enabled", Enabled: true},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateResizableBAR(tc.ranges, tc.foundPCIGPU)
			if got != tc.want {
				t.Fatalf("evaluateResizableBAR() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
