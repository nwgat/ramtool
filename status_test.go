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
