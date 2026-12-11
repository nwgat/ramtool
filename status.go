package main

import (
	"fmt"
	"regexp"
	"strings"
)

type MemoryStatus int

const (
	StatusBad MemoryStatus = iota
	StatusWarn
	StatusOK
)

type Win32_PhysicalMemory struct {
	DeviceLocator        string
	BankLabel            string
	Capacity             uint64
	Speed                uint32
	ConfiguredClockSpeed uint32
	PartNumber           string
}

type Win32_PhysicalMemoryArray struct {
	MemoryDevices uint16
	Use           uint16
}

type MemoryReport struct {
	ModeValue          string
	TotalValue         string
	SpeedValue         string
	ReBARValue         string
	ReBAREnabled       bool
	IsDualChannel      bool
	IsFastSpeed        bool
	HasFourMixedSpeeds bool
	HasSuboptimalSlots bool
	WarnReason         string
	Status             MemoryStatus
	DIMMs              []Win32_PhysicalMemory
}

var (
	reBank          = regexp.MustCompile(`(?i)CHANNEL\s*([A-Z0-9]+)`)
	reLoc           = regexp.MustCompile(`(?i)DIMM[\s_-]?([A-Z])\d`)
	reOneBasedSlot  = regexp.MustCompile(`(?i)(?:^|[\s_-]|DIMM[\s_-]*|DDR\d[\s_-]*)([A-D])([12])(?:$|[\s_-])`)
	reZeroBasedSlot = regexp.MustCompile(`(?i)(?:^|[\s_-])DIMM[\s_-]*([01])(?:$|[\s_-])`)
)

func countSystemMemorySlots(arrays []Win32_PhysicalMemoryArray) int {
	const systemMemoryUse = 3
	systemTotal := 0
	allTotal := 0
	for _, a := range arrays {
		n := int(a.MemoryDevices)
		allTotal += n
		if a.Use == systemMemoryUse {
			systemTotal += n
		}
	}
	if systemTotal > 0 {
		return systemTotal
	}
	return allTotal
}

func isInnerSlot(d Win32_PhysicalMemory) bool {
	loc := strings.TrimSpace(d.DeviceLocator)
	if m := reOneBasedSlot.FindStringSubmatch(loc); len(m) > 2 {
		return m[2] == "1"
	}
	if m := reZeroBasedSlot.FindStringSubmatch(loc); len(m) > 1 {
		return m[1] == "0"
	}
	return false
}

func hasSuboptimalDualChannelSlots(dimms []Win32_PhysicalMemory, totalSlots int) bool {
	if len(dimms) != 2 || totalSlots < 4 {
		return false
	}
	for _, d := range dimms {
		if isInnerSlot(d) {
			return true
		}
	}
	return false
}

func isSpeedOK(active, rated uint32) bool {
	if active < 2933 || rated == 0 {
		return false
	}
	a := uint64(active) * 10
	r := uint64(rated)
	return a >= r*9 && a <= r*11
}

func ratedSpeed(d Win32_PhysicalMemory) uint32 {
	if decoded, ok := decodePartNumberSpeed(d.PartNumber); ok {
		return decoded
	}
	return d.Speed
}

func hasFourSticksMixedSpeeds(dimms []Win32_PhysicalMemory) bool {
	if len(dimms) != 4 {
		return false
	}
	ratedSpeeds := make(map[uint32]bool)
	activeSpeeds := make(map[uint32]bool)
	for _, d := range dimms {
		if r := ratedSpeed(d); r > 0 {
			ratedSpeeds[r] = true
		}
		if d.ConfiguredClockSpeed > 0 {
			activeSpeeds[d.ConfiguredClockSpeed] = true
		}
	}
	return len(ratedSpeeds) > 1 || len(activeSpeeds) > 1
}

func evaluateMemoryReport(dst []Win32_PhysicalMemory) MemoryReport {
	return evaluateMemoryReportWithSlots(dst, 0)
}

func evaluateMemoryReportWithSlots(dst []Win32_PhysicalMemory, totalSlots int) MemoryReport {
	channels := make(map[string]bool)
	speeds := make(map[uint32]bool)
	var totalBytes uint64

	fast := len(dst) > 0
	for _, d := range dst {
		totalBytes += d.Capacity
		if d.ConfiguredClockSpeed > 0 {
			speeds[d.ConfiguredClockSpeed] = true
		}
		if !isSpeedOK(d.ConfiguredClockSpeed, ratedSpeed(d)) {
			fast = false
		}
		if m := reBank.FindStringSubmatch(d.BankLabel); len(m) > 1 {
			channels[strings.ToUpper(m[1])] = true
		} else if m := reLoc.FindStringSubmatch(d.DeviceLocator); len(m) > 1 {
			channels[strings.ToUpper(m[1])] = true
		} else if strings.TrimSpace(d.BankLabel) != "" {
			channels[strings.TrimSpace(d.BankLabel)] = true
		}
	}

	dual := len(channels) >= 2
	mode := "Single-Channel"
	if dual {
		mode = fmt.Sprintf("Dual-Channel (%d channels)", len(channels))
	} else if len(dst) == 0 {
		mode = "Unknown"
	}

	var speedList []string
	for s := range speeds {
		speedList = append(speedList, fmt.Sprintf("%d MT/s", s))
	}
	if len(speedList) == 0 {
		speedList = []string{"Unknown"}
		fast = false
	}

	fourMixed := hasFourSticksMixedSpeeds(dst)
	suboptimalSlots := dual && hasSuboptimalDualChannelSlots(dst, totalSlots)

	status := StatusBad
	warnReason := ""
	if dual && fourMixed {
		status = StatusWarn
		warnReason = "4 sticks with different speeds detected"
	} else if dual && fast && suboptimalSlots {
		status = StatusWarn
		warnReason = "2 sticks in non-preferred slots; A2/B2 is recommended for dual-channel"
	} else if dual && fast {
		status = StatusOK
	}

	return MemoryReport{
		ModeValue:          mode,
		TotalValue:         fmt.Sprintf("%d GB", totalBytes/(1024*1024*1024)),
		SpeedValue:         strings.Join(speedList, ", "),
		IsDualChannel:      dual,
		IsFastSpeed:        fast,
		HasFourMixedSpeeds: fourMixed,
		HasSuboptimalSlots: suboptimalSlots,
		WarnReason:         warnReason,
		Status:             status,
		DIMMs:              dst,
	}
}
