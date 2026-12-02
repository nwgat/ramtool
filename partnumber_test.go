package main

import "testing"

func TestDecodePartNumberSpeed(t *testing.T) {
	tests := []struct {
		partNumber string
		wantSpeed  uint32
		wantOK     bool
	}{
		// G.Skill
		{"F4-3200C16-16GTZR", 3200, true},
		{"F4-3600C18D-32GVK", 3600, true},
		{"F5-6000J3038F16G", 6000, true},
		{"F5-6400J3239G16GX2-TZ5RK", 6400, true},
		{"F3-1600C9-4GAB", 1600, true},

		// Corsair
		{"CMK32GX4M2D3600C18", 3600, true},
		{"CMK16GX4M2B3200C16", 3200, true},
		{"CMH32GX5M2B6000C30", 6000, true},
		{"CMP32GX5M2B6000Z30", 6000, true},
		{"CMT32GX5M2X6200C36", 6200, true},
		{"CMSX32GX5M2A4800C40", 4800, true},
		{"CM4X8GD3000C16K4", 3000, true},

		// Kingston / HyperX / Fury
		{"KF432C16BB/16", 3200, true},
		{"KF436C18BBK2/32", 3600, true},
		{"KF426C16BB/8", 2666, true},
		{"KF560C36BBE-16", 6000, true},
		{"KF556C40BB-16", 5600, true},
		{"KHX3200C16D4/8GX", 3200, true},
		{"HX432C16FB3/16", 3200, true},
		{"HX426C16FB3/8", 2666, true},
		{"KVR32N22S8/16", 3200, true},
		{"KVR26N19S8/8", 2666, true},
		{"KVR48U40BS8-16", 4800, true},
		{"KVR56S46BS8-16", 5600, true},
		{"KSM32ED8/16HD", 3200, true},
		{"KCP432NS8/16", 3200, true},
		{"KCP556SS8-16", 5600, true},

		// Crucial / Ballistix / Micron
		{"BL8G32C16U4B.M8FE1", 3200, true},
		{"BL2K8G36C16U4B", 3600, true},
		{"BLS8G4D32AESBK.M8FE", 3200, true},
		{"CP2K16G60C36U5B", 6000, true},
		{"CP16G56C46U5", 5600, true},
		{"CT16G4DFRA32A", 3200, true},
		{"CT8G4DFS8266", 2666, true},
		{"CT8G4SFS824A", 2400, true},
		{"CT16G4DFD8213", 2133, true},
		{"CT16G48C40U5", 4800, true},
		{"CT16G56C46S5", 5600, true},
		{"CT32G52C42U5", 5200, true},
		{"MTA8ATF1G64AZ-3G2J1", 3200, true},
		{"MTA16ATF2G64HZ-2G6E1", 2666, true},
		{"MTA8ATF1G64HZ-2G3B1", 2400, true},
		{"MT16KTF1G64HZ-1G6E1", 1600, true},
		{"MTC8C1084S1SC48BA1", 4800, true},
		{"MTC8C1084S1SC56BD1", 5600, true},

		// TeamGroup
		{"TF3D416G3200HC16F01", 3200, true},
		{"TLZGD416G3600HC18J01", 3600, true},
		{"FF3D532G6000HC38ADC01", 6000, true},
		{"CTCED532G6000HC30DC01", 6000, true},
		{"TED416G3200C2201", 3200, true},
		{"TEAMGROUP-UD4-3200", 3200, true},
		{"TEAMGROUP-UD5-6000", 6000, true},

		// Patriot / Viper
		{"PV416G360C7K", 3600, true},
		{"PVS416G400C9K", 4000, true},
		{"PVV532G600C36K", 6000, true},
		{"PVXR532G640C32K", 6400, true},
		{"PSD416G26662", 2666, true},
		{"PSD48G320081", 3200, true},

		// ADATA / XPG
		{"AX4U32008G16A-SR30", 3200, true},
		{"AX4U360016G18I-DT50", 3600, true},
		{"AX5U6000C3016G-DCLARBK", 6000, true},
		{"AD4U32008G22-SGN", 3200, true},
		{"AD5U480016G-S", 4800, true},

		// Samsung OEM
		{"M378A1G43EB1-CPB", 2133, true},
		{"M378A1K43BB2-CRC", 2400, true},
		{"M378A2K43CB1-CTD", 2666, true},
		{"M393A4K40CB2-CVF", 2933, true},
		{"M378A1K43DB2-CWE", 3200, true},
		{"M471A1K43EB1-CWE", 3200, true},
		{"M323R2GA3BB0-CQK", 4800, true},
		{"M425R2GA3PB0-CWM", 5600, true},
		{"M323R4GA3PB0-CWMOL", 5600, true},

		// SK Hynix OEM DDR4
		{"HMA81GU6MFR8N-TF", 2133, true},
		{"HMA81GU6AFR8N-UH", 2400, true},
		{"HMA81GS6CJR8N-VK", 2666, true},
		{"HMA82GU6JJR8N-WM", 2933, true},
		{"HMA82GU6DJR8N-XN", 3200, true},
		{"HMAA2GU6AJR8N-XN", 3200, true},

		// Generic explicit ratings
		{"OEM-DDR4-3200-16G", 3200, true},
		{"DDR5 6000 32GB", 6000, true},
		{"PC4-25600", 3200, true},
		{"PC4-21300", 2666, true},
		{"PC5-44800", 5600, true},

		// Lowercase / padded whitespace
		{"  f4-3600c16-16gtznc  ", 3600, true},

		// Unrecognized / blank / junk (should fall back to WMI Speed)
		{"", 0, false},
		{"   ", 0, false},
		{"Not Specified", 0, false},
		{"Unknown", 0, false},
		{"00000000", 0, false},
		{"12345678", 0, false},
		{"HMCG66MEBSA092N", 0, false},
	}

	for _, tc := range tests {
		got, ok := decodePartNumberSpeed(tc.partNumber)
		if ok != tc.wantOK || got != tc.wantSpeed {
			t.Errorf("decodePartNumberSpeed(%q) = (%d, %v), want (%d, %v)",
				tc.partNumber, got, ok, tc.wantSpeed, tc.wantOK)
		}
	}
}
