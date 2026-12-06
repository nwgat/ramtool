package main

import "testing"

func TestEvaluateMemoryReportStatus(t *testing.T) {
	const gb8 = 8 * 1024 * 1024 * 1024

	tests := []struct {
		name      string
		dimms     []Win32_PhysicalMemory
		wantStat  MemoryStatus
		wantMixed bool
	}{
		{
			name: "two matched sticks dual channel optimal",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
			},
			wantStat:  StatusOK,
			wantMixed: false,
		},
		{
			name: "four matched sticks dual channel optimal",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
			},
			wantStat:  StatusOK,
			wantMixed: false,
		},
		{
			name: "four matched sticks running slow without XMP",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133, PartNumber: "F4-3200C16-8GTZR"},
			},
			wantStat:  StatusBad,
			wantMixed: false,
		},
		{
			name: "four sticks with different rated speeds running at slower kit speed",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3600, ConfiguredClockSpeed: 3200, PartNumber: "CMK16GX4M2D3600C18"},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200, PartNumber: "F4-3200C16-8GTZR"},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3600, ConfiguredClockSpeed: 3200, PartNumber: "CMK16GX4M2D3600C18"},
			},
			wantStat:  StatusWarn,
			wantMixed: true,
		},
		{
			name: "four sticks with different rated speeds within 10 percent tolerance",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3400, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3400, ConfiguredClockSpeed: 3200},
			},
			wantStat:  StatusWarn,
			wantMixed: true,
		},
		{
			name: "four sticks with different configured speeds",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2666},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2666},
			},
			wantStat:  StatusWarn,
			wantMixed: true,
		},
		{
			name: "two sticks with different speeds stays bad not orange",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_B2", BankLabel: "Channel B", Capacity: gb8, Speed: 3600, ConfiguredClockSpeed: 3200},
			},
			wantStat:  StatusBad,
			wantMixed: false,
		},
		{
			name: "four sticks with different speeds but single channel stays bad",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_A2", BankLabel: "Channel A", Capacity: gb8, Speed: 3600, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_A3", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_A4", BankLabel: "Channel A", Capacity: gb8, Speed: 3600, ConfiguredClockSpeed: 3200},
			},
			wantStat:  StatusBad,
			wantMixed: true,
		},
		{
			name:      "no dimms",
			dimms:     nil,
			wantStat:  StatusBad,
			wantMixed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := evaluateMemoryReport(tt.dimms)
			if report.Status != tt.wantStat {
				t.Errorf("Status = %v, want %v", report.Status, tt.wantStat)
			}
			if report.HasFourMixedSpeeds != tt.wantMixed {
				t.Errorf("HasFourMixedSpeeds = %v, want %v", report.HasFourMixedSpeeds, tt.wantMixed)
			}
		})
	}
}

func TestEvaluateMemoryReportSuboptimalSlots(t *testing.T) {
	const gb8 = 8 * 1024 * 1024 * 1024

	tests := []struct {
		name           string
		dimms          []Win32_PhysicalMemory
		totalSlots     int
		wantStat       MemoryStatus
		wantSuboptimal bool
	}{
		{
			name: "two sticks in DIMMA1 and DIMMB1 on 4-slot board warns",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMMA1", BankLabel: "P0 CHANNEL A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMMB1", BankLabel: "P0 CHANNEL B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusWarn,
			wantSuboptimal: true,
		},
		{
			name: "two sticks in DIMM_A1 and DIMM_B1 on 4-slot board warns",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMM_A1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMM_B1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusWarn,
			wantSuboptimal: true,
		},
		{
			name: "two sticks in DIMMA1 and DIMMB2 on 4-slot board warns",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMMA1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMMB2", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusWarn,
			wantSuboptimal: true,
		},
		{
			name: "two sticks in DIMMA2 and DIMMB2 on 4-slot board is OK",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMMA2", BankLabel: "P0 CHANNEL A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMMB2", BankLabel: "P0 CHANNEL B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusOK,
			wantSuboptimal: false,
		},
		{
			name: "two sticks in ChannelA-DIMM0 and ChannelB-DIMM0 on 4-slot board warns",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "ChannelA-DIMM0", BankLabel: "BANK 0", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "ChannelB-DIMM0", BankLabel: "BANK 2", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusWarn,
			wantSuboptimal: true,
		},
		{
			name: "two sticks in ChannelA-DIMM1 and ChannelB-DIMM1 on 4-slot board is OK",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "ChannelA-DIMM1", BankLabel: "BANK 1", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "ChannelB-DIMM1", BankLabel: "BANK 3", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     4,
			wantStat:       StatusOK,
			wantSuboptimal: false,
		},
		{
			name: "two sticks in DIMMA1 and DIMMB1 on 2-slot board is OK",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMMA1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
				{DeviceLocator: "DIMMB1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 3200},
			},
			totalSlots:     2,
			wantStat:       StatusOK,
			wantSuboptimal: false,
		},
		{
			name: "two sticks in DIMMA1 and DIMMB1 running slow stays bad not warn",
			dimms: []Win32_PhysicalMemory{
				{DeviceLocator: "DIMMA1", BankLabel: "Channel A", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133},
				{DeviceLocator: "DIMMB1", BankLabel: "Channel B", Capacity: gb8, Speed: 3200, ConfiguredClockSpeed: 2133},
			},
			totalSlots:     4,
			wantStat:       StatusBad,
			wantSuboptimal: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := evaluateMemoryReportWithSlots(tt.dimms, tt.totalSlots)
			if report.Status != tt.wantStat {
				t.Errorf("Status = %v, want %v", report.Status, tt.wantStat)
			}
			if report.HasSuboptimalSlots != tt.wantSuboptimal {
				t.Errorf("HasSuboptimalSlots = %v, want %v", report.HasSuboptimalSlots, tt.wantSuboptimal)
			}
			if tt.wantStat == StatusWarn && report.WarnReason == "" {
				t.Errorf("WarnReason is empty for StatusWarn")
			}
		})
	}
}

func TestCountSystemMemorySlots(t *testing.T) {
	if got := countSystemMemorySlots([]Win32_PhysicalMemoryArray{{MemoryDevices: 4, Use: 3}}); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if got := countSystemMemorySlots([]Win32_PhysicalMemoryArray{{MemoryDevices: 4, Use: 3}, {MemoryDevices: 1, Use: 5}}); got != 4 {
		t.Errorf("got %d, want 4 (system memory only)", got)
	}
	if got := countSystemMemorySlots([]Win32_PhysicalMemoryArray{{MemoryDevices: 2, Use: 0}}); got != 2 {
		t.Errorf("got %d, want 2 (fallback when Use unset)", got)
	}
}
