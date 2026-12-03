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

type MemoryReport struct {
	ModeValue          string
	TotalValue         string
	SpeedValue         string
	IsDualChannel      bool
	IsFastSpeed        bool
	HasFourMixedSpeeds bool
	Status             MemoryStatus
	DIMMs              []Win32_PhysicalMemory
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
	channels := make(map[string]bool)
	speeds := make(map[uint32]bool)
	var totalBytes uint64

	reBank := regexp.MustCompile(`(?i)CHANNEL\s*([A-Z0-9]+)`)
	reLoc := regexp.MustCompile(`(?i)DIMM_?([A-Z])\d`)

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
	status := StatusBad
	if dual && fourMixed {
		status = StatusWarn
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
		Status:             status,
		DIMMs:              dst,
	}
}
