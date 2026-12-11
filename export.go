package main

import (
	"fmt"
	"strings"
)

func formatMemoryReportASCII(report MemoryReport) string {
	var b strings.Builder

	statusText := "X (not running at optimal settings)"
	switch report.Status {
	case StatusOK:
		statusText = "OK"
	case StatusWarn:
		if report.WarnReason != "" {
			statusText = fmt.Sprintf("! (%s)", report.WarnReason)
		} else {
			statusText = "!"
		}
	}

	b.WriteString(fmt.Sprintf("Status: %s\n", statusText))
	b.WriteString(fmt.Sprintf("Mode:   %s\n", report.ModeValue))
	b.WriteString(fmt.Sprintf("Total:  %s\n", report.TotalValue))
	b.WriteString(fmt.Sprintf("Speed:  %s\n", report.SpeedValue))
	if report.ReBARValue != "" {
		b.WriteString(fmt.Sprintf("ReBAR:  %s\n", report.ReBARValue))
	}

	if len(report.DIMMs) == 0 {
		return b.String()
	}

	headers := []string{
		"Slot (Locator)",
		"Bank / Channel",
		"Capacity",
		"Rated Speed",
		"Active Speed",
		"Part Number",
	}

	rows := make([][]string, 0, len(report.DIMMs))
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}

	for _, d := range report.DIMMs {
		gb := d.Capacity / (1024 * 1024 * 1024)
		row := []string{
			strings.TrimSpace(d.DeviceLocator),
			strings.TrimSpace(d.BankLabel),
			fmt.Sprintf("%d GB", gb),
			fmt.Sprintf("%d MT/s", ratedSpeed(d)),
			fmt.Sprintf("%d MT/s", d.ConfiguredClockSpeed),
			strings.TrimSpace(d.PartNumber),
		}
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
		rows = append(rows, row)
	}

	writeSep := func() {
		b.WriteByte('+')
		for _, w := range widths {
			b.WriteString(strings.Repeat("-", w+2))
			b.WriteByte('+')
		}
		b.WriteByte('\n')
	}

	writeRow := func(cols []string) {
		b.WriteByte('|')
		for i, col := range cols {
			b.WriteByte(' ')
			b.WriteString(col)
			if pad := widths[i] - len(col); pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
			}
			b.WriteString(" |")
		}
		b.WriteByte('\n')
	}

	b.WriteByte('\n')
	writeSep()
	writeRow(headers)
	writeSep()
	for _, row := range rows {
		writeRow(row)
	}
	writeSep()

	return b.String()
}
