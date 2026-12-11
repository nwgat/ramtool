package main

import (
	"strings"
	"testing"
)

func TestFormatMemoryReportASCII(t *testing.T) {
	const gb8 = 8 * 1024 * 1024 * 1024

	report := evaluateMemoryReportWithSlots([]Win32_PhysicalMemory{
		{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
		{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
	}, 4)
	report.ReBARValue = "Enabled"
	report.ReBAREnabled = true

	out := formatMemoryReportASCII(report)

	wantSubstrings := []string{
		"Status: OK\n",
		"Mode:   Dual-Channel (2 channels)\n",
		"Total:  16 GB\n",
		"Speed:  3200 MT/s\n",
		"ReBAR:  Enabled\n",
		"| Slot (Locator) | Bank / Channel | Capacity | Rated Speed | Active Speed | Part Number      |",
		"| DIMM_A2        | Channel A      | 8 GB     | 3200 MT/s   | 3200 MT/s    | F4-3200C16-8GTZR |",
		"| DIMM_B2        | Channel B      | 8 GB     | 3200 MT/s   | 3200 MT/s    | F4-3200C16-8GTZR |",
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(out, want) {
			t.Errorf("ASCII output missing %q\nGot:\n%s", want, out)
		}
	}

	for i := 0; i < len(out); i++ {
		if out[i] > 127 {
			t.Errorf("ASCII output contains non-ASCII byte 0x%x at index %d", out[i], i)
		}
	}
}

func TestFormatMemoryReportASCIIWarnAndEmpty(t *testing.T) {
	const gb8 = 8 * 1024 * 1024 * 1024

	warnReport := evaluateMemoryReportWithSlots([]Win32_PhysicalMemory{
		{DeviceLocator: "DIMMA1", BankLabel: "P0 CHANNEL A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
		{DeviceLocator: "DIMMB1", BankLabel: "P0 CHANNEL B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
	}, 4)

	warnOut := formatMemoryReportASCII(warnReport)
	if !strings.Contains(warnOut, "Status: ! (2 sticks in non-preferred slots; A2/B2 is recommended for dual-channel)\n") {
		t.Errorf("expected warning status line, got:\n%s", warnOut)
	}

	emptyReport := evaluateMemoryReport(nil)
	emptyOut := formatMemoryReportASCII(emptyReport)
	if !strings.Contains(emptyOut, "Status: X (not running at optimal settings)\n") {
		t.Errorf("expected bad status line for empty report, got:\n%s", emptyOut)
	}
	if strings.Contains(emptyOut, "+---") {
		t.Errorf("expected no table for empty report, got:\n%s", emptyOut)
	}
}
