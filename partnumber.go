package main

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// G.Skill: F4-3200C16-16GTZR, F5-6000J3038F16G
	reGSkill = regexp.MustCompile(`^F[345]-(\d{4})[A-Z]`)

	// Corsair: CMK32GX4M2D3600C18, CMH32GX5M2B6000C30, CMP32GX5M2B6000Z30
	reCorsair = regexp.MustCompile(`^CM[A-Z0-9]+?(\d{4})[CZ](?:\d|$)`)

	// Kingston / HyperX / Fury
	reKingstonFury  = regexp.MustCompile(`^(?:KF|HX)[345](\d{2})C\d`)
	reKingstonKHX   = regexp.MustCompile(`^KHX(\d{4})C\d`)
	reKingstonValue = regexp.MustCompile(`^K(?:VR|SM)(\d{2})[A-Z]`)
	reKingstonKCP   = regexp.MustCompile(`^KCP[345](\d{2})[A-Z]`)

	// Crucial / Ballistix / Micron
	reCrucialPro     = regexp.MustCompile(`^(?:BL|CP)[A-Z0-9]*G(\d{2})C\d`)
	reBallistixSport = regexp.MustCompile(`^BLS[A-Z0-9]*G4[A-Z](\d{2})[A-Z]`)
	reCrucialDDR5    = regexp.MustCompile(`^CT\d+G(\d{2})C\d`)
	reCrucialDDR4    = regexp.MustCompile(`^CT\d+G4[A-Z0-9]+?(213|240|266|293|320|24A|26A|32A)(?:[.\-]|$)`)
	reMicronOEM      = regexp.MustCompile(`^MT[A-Z0-9]+-(1G6|1G9|2G1|2G3|2G6|2G9|3G2|4G8|5G6)`)
	reMicronDDR5OEM  = regexp.MustCompile(`^MTC[A-Z0-9]+?(48|52|56|60|64)B[A-Z0-9]`)

	// TeamGroup: TF3D416G3200HC16F01, FF3D532G6000HC38ADC01, TEAMGROUP-UD4-3200
	reTeamGroupName = regexp.MustCompile(`^TEAMGROUP-[A-Z0-9]+-(\d{4})`)
	reTeamGroupSKU  = regexp.MustCompile(`^(?:TF|TL|FF|FL|CTCE|TTCE|TED)[A-Z0-9]+G(\d{4})H?C\d`)

	// Patriot / Viper: PV416G360C7K, PVV532G600C36K, PSD416G26662
	rePatriotViper = regexp.MustCompile(`^PV[A-Z0-9]*G(\d{3})C\d`)
	rePatriotSig   = regexp.MustCompile(`^PSD[345]\d+G(\d{4})`)

	// ADATA / XPG: AX4U32008G16A-SR30, AX5U6000C3016G-DCLARBK, AD4U32008G22-SGN
	reAdata = regexp.MustCompile(`^A[XD][345][US](\d{4})`)

	// Samsung OEM: M378A1K43DB2-CWE, M471A1K43EB1-CWE, M323R2GA3BB0-CQK
	reSamsungOEM = regexp.MustCompile(`^M[34]\d{2}[A-Z0-9]+-(CPB|CRC|CTD|CVF|CWE|CQK|CWM|CWS)`)

	// SK Hynix OEM DDR4: HMA82GU6DJR8N-XN, HMA81GS6CJR8N-VK
	reHynixDDR4 = regexp.MustCompile(`^HMA[A-Z0-9]+-(TF|UH|VK|WM|XN)`)

	// Generic explicit DDR/PC ratings: DDR4-3200, DDR5-6000, PC4-25600, PC5-44800
	reGenericDDR = regexp.MustCompile(`DDR[345][-\s]?(\d{4})`)
	reGenericPC  = regexp.MustCompile(`PC[345]L?-(\d{5})`)
)

var (
	micronSpeedCode = map[string]uint32{
		"1G6": 1600,
		"1G9": 1866,
		"2G1": 2133,
		"2G3": 2400,
		"2G6": 2666,
		"2G9": 2933,
		"3G2": 3200,
		"4G8": 4800,
		"5G6": 5600,
	}

	samsungSpeedCode = map[string]uint32{
		"CPB": 2133,
		"CRC": 2400,
		"CTD": 2666,
		"CVF": 2933,
		"CWE": 3200,
		"CQK": 4800,
		"CWM": 5600,
		"CWS": 6400,
	}

	hynixSpeedCode = map[string]uint32{
		"TF": 2133,
		"UH": 2400,
		"VK": 2666,
		"WM": 2933,
		"XN": 3200,
	}

	crucialDDR4Code = map[string]uint32{
		"213": 2133,
		"240": 2400,
		"24A": 2400,
		"266": 2666,
		"26A": 2666,
		"293": 2933,
		"320": 3200,
		"32A": 3200,
	}

	pcBandwidthToMTs = map[uint32]uint32{
		10600: 1333,
		10666: 1333,
		14900: 1866,
		14933: 1866,
		17000: 2133,
		17066: 2133,
		21300: 2666,
		21333: 2666,
		23400: 2933,
		23466: 2933,
	}
)

func isPlausibleDDRSpeed(mts uint32) bool {
	return mts >= 1333 && mts <= 12000
}

func expandTwoDigitSpeed(code string) (uint32, bool) {
	v, err := strconv.ParseUint(code, 10, 32)
	if err != nil {
		return 0, false
	}
	switch v {
	case 13:
		return 1333, true
	case 18:
		return 1866, true
	case 21:
		return 2133, true
	case 26:
		return 2666, true
	case 29:
		return 2933, true
	}
	mts := uint32(v * 100)
	if !isPlausibleDDRSpeed(mts) {
		return 0, false
	}
	return mts, true
}

func expandThreeDigitSpeed(code string) (uint32, bool) {
	v, err := strconv.ParseUint(code, 10, 32)
	if err != nil {
		return 0, false
	}
	switch v {
	case 133:
		return 1333, true
	case 186:
		return 1866, true
	case 213:
		return 2133, true
	case 266:
		return 2666, true
	case 293:
		return 2933, true
	}
	mts := uint32(v * 10)
	if !isPlausibleDDRSpeed(mts) {
		return 0, false
	}
	return mts, true
}

func parseFourDigitSpeed(code string) (uint32, bool) {
	v, err := strconv.ParseUint(code, 10, 32)
	if err != nil {
		return 0, false
	}
	mts := uint32(v)
	if !isPlausibleDDRSpeed(mts) {
		return 0, false
	}
	return mts, true
}

// decodePartNumberSpeed attempts to extract the rated memory speed (in MT/s)
// from a DIMM's SMBIOS PartNumber string using vendor-specific patterns.
func decodePartNumberSpeed(partNumber string) (uint32, bool) {
	s := strings.ToUpper(strings.TrimSpace(partNumber))
	if s == "" {
		return 0, false
	}

	// 4-digit direct MT/s vendor patterns
	for _, re := range []*regexp.Regexp{
		reGSkill,
		reCorsair,
		reKingstonKHX,
		reTeamGroupName,
		reTeamGroupSKU,
		rePatriotSig,
		reAdata,
	} {
		if m := re.FindStringSubmatch(s); len(m) > 1 {
			if mts, ok := parseFourDigitSpeed(m[1]); ok {
				return mts, true
			}
		}
	}

	// 2-digit shorthand vendor patterns (e.g. "32" -> 3200, "26" -> 2666)
	for _, re := range []*regexp.Regexp{
		reKingstonFury,
		reKingstonValue,
		reKingstonKCP,
		reCrucialPro,
		reBallistixSport,
		reCrucialDDR5,
		reMicronDDR5OEM,
	} {
		if m := re.FindStringSubmatch(s); len(m) > 1 {
			if mts, ok := expandTwoDigitSpeed(m[1]); ok {
				return mts, true
			}
		}
	}

	// 3-digit shorthand vendor patterns (e.g. Patriot Viper "360" -> 3600)
	if m := rePatriotViper.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := expandThreeDigitSpeed(m[1]); ok {
			return mts, true
		}
	}

	// Vendor speed-bin lookup tables
	if m := reCrucialDDR4.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := crucialDDR4Code[m[1]]; ok {
			return mts, true
		}
	}
	if m := reMicronOEM.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := micronSpeedCode[m[1]]; ok {
			return mts, true
		}
	}
	if m := reSamsungOEM.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := samsungSpeedCode[m[1]]; ok {
			return mts, true
		}
	}
	if m := reHynixDDR4.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := hynixSpeedCode[m[1]]; ok {
			return mts, true
		}
	}

	// Generic explicit DDRx-NNNN or PCx-NNNNN
	if m := reGenericDDR.FindStringSubmatch(s); len(m) > 1 {
		if mts, ok := parseFourDigitSpeed(m[1]); ok {
			return mts, true
		}
	}
	if m := reGenericPC.FindStringSubmatch(s); len(m) > 1 {
		if bw, err := strconv.ParseUint(m[1], 10, 32); err == nil {
			if exact, ok := pcBandwidthToMTs[uint32(bw)]; ok {
				return exact, true
			}
			if bw%8 == 0 {
				mts := uint32(bw / 8)
				if isPlausibleDDRSpeed(mts) {
					return mts, true
				}
			}
		}
	}

	return 0, false
}
