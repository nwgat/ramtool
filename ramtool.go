package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/StackExchange/wmi"
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")

	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procSetWindowTextW       = user32.NewProc("SetWindowTextW")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procMoveWindow           = user32.NewProc("MoveWindow")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procPrintWindow            = user32.NewProc("PrintWindow")
	procOpenClipboard          = user32.NewProc("OpenClipboard")
	procEmptyClipboard         = user32.NewProc("EmptyClipboard")
	procSetClipboardData       = user32.NewProc("SetClipboardData")
	procCloseClipboard         = user32.NewProc("CloseClipboard")
	procGetKeyState            = user32.NewProc("GetKeyState")
	procSetTimer               = user32.NewProc("SetTimer")
	procKillTimer              = user32.NewProc("KillTimer")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procFreeConsole            = kernel32.NewProc("FreeConsole")
	procGlobalAlloc            = kernel32.NewProc("GlobalAlloc")
	procGlobalLock             = kernel32.NewProc("GlobalLock")
	procGlobalUnlock           = kernel32.NewProc("GlobalUnlock")
	procGlobalFree             = kernel32.NewProc("GlobalFree")
	procSetTextColor           = gdi32.NewProc("SetTextColor")
	procSetBkColor             = gdi32.NewProc("SetBkColor")
	procCreateFontW            = gdi32.NewProc("CreateFontW")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procCreatePen              = gdi32.NewProc("CreatePen")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procRoundRect              = gdi32.NewProc("RoundRect")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procInitCommonControlsEx   = comctl32.NewProc("InitCommonControlsEx")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_POPUP            = 0x80000000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_BORDER           = 0x00800000
	WS_CLIPCHILDREN     = 0x02000000

	SS_LEFT        = 0x00000000
	SS_CENTER      = 0x00000001
	SS_RIGHT       = 0x00000002
	SS_NOTIFY      = 0x00000100
	SS_CENTERIMAGE = 0x00000200
	SS_ENDELLIPSIS = 0x00004000

	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_SIZE           = 0x0005
	WM_PAINT          = 0x000F
	WM_SETFONT        = 0x0030
	WM_NOTIFY         = 0x004E
	WM_KEYDOWN        = 0x0100
	WM_TIMER          = 0x0113
	WM_CTLCOLORSTATIC = 0x0138
	WM_USER           = 0x0400

	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12
	VK_C       = 0x43

	CF_BITMAP            = 2
	CF_UNICODETEXT       = 13
	GMEM_MOVEABLE        = 0x0002
	SRCCOPY              = 0x00CC0020
	PW_CLIENTONLY        = 0x00000001
	PW_RENDERFULLCONTENT = 0x00000002

	TIMER_COPY_FEEDBACK = 1
	APP_TITLE           = "RAM & Channel Inspector"

	SW_SHOW   = 5
	IDC_ARROW = 32512

	FW_NORMAL         = 400
	FW_SEMIBOLD       = 600
	FW_BOLD           = 700
	DEFAULT_CHARSET   = 1
	CLEARTYPE_QUALITY = 5
	PS_SOLID          = 0

	// CrystalDiskInfo-inspired light palette (Win32 COLORREF: 0x00BBGGRR)
	COLOR_BG         = 0x00F9F5F2 // #F2F5F9 cool light gray canvas
	COLOR_WHITE      = 0x00FFFFFF // #FFFFFF field & card background
	COLOR_BORDER     = 0x00E1D7CC // #CCD7E1 crisp muted border
	COLOR_LABEL      = 0x0077655A // #5A6577 muted label text
	COLOR_TEXT       = 0x0037291F // #1F2937 primary dark text
	COLOR_GREEN       = 0x00368A13 // #138A36 status green text
	COLOR_OK_BG       = 0x00EAF6EC // #ECF6EA soft green OK card fill
	COLOR_OK_BORDER   = 0x006BC27A // #7AC26B soft green OK card border
	COLOR_ORANGE      = 0x00025FD9 // #D95F02 status orange text
	COLOR_WARN_BG     = 0x00E0F3FF // #FFF3E0 soft orange warning card fill
	COLOR_WARN_BORDER = 0x004C9BE6 // #E69B4C soft orange warning card border
	COLOR_RED         = 0x002626DC // #DC2626 status red text
	COLOR_BAD_BG      = 0x00ECECFD // #FDECEC soft red warning card fill
	COLOR_BAD_BORDER  = 0x007A7AE0 // #E07A7A soft red warning card border
	COLOR_ROW_ALT     = 0x00FCF8F4 // #F4F8FC subtle zebra striping

	LVS_REPORT                   = 0x0001
	LVS_SINGLESEL                = 0x0004
	LVM_FIRST                    = 0x1000
	LVM_DELETEALLITEMS           = LVM_FIRST + 9
	LVM_INSERTITEMW              = LVM_FIRST + 77
	LVM_SETITEMTEXTW             = LVM_FIRST + 116
	LVM_INSERTCOLUMNW            = LVM_FIRST + 97
	LVM_SETEXTENDEDLISTVIEWSTYLE = LVM_FIRST + 54
	LVS_EX_FULLROWSELECT         = 0x0020
	LVS_EX_GRIDLINES             = 0x0001
	LVS_EX_DOUBLEBUFFER          = 0x00010000

	LVCF_FMT   = 0x0001
	LVCF_WIDTH = 0x0002
	LVCF_TEXT  = 0x0004
	LVIF_TEXT  = 0x0001

	// Custom draw constants for ListView
	NM_CUSTOMDRAW         = ^uint32(11) // (UINT)(0 - 12)
	CDDS_PREPAINT         = 0x00000001
	CDDS_ITEM             = 0x00010000
	CDDS_SUBITEM          = 0x00020000
	CDDS_ITEMPREPAINT     = CDDS_ITEM | CDDS_PREPAINT
	CDRF_NEWFONT          = 0x00000002
	CDRF_NOTIFYITEMDRAW   = 0x00000020
	CDRF_NOTIFYSUBITEMDRAW = 0x00000020

	// Tooltip constants
	TTS_ALWAYSTIP      = 0x01
	TTS_NOPREFIX       = 0x02
	TTF_IDISHWND       = 0x0001
	TTF_SUBCLASS       = 0x0010
	TTM_ACTIVATE       = WM_USER + 1
	TTM_ADDTOOLW       = WM_USER + 50
	TTM_UPDATETIPTEXTW = WM_USER + 57

	ICC_LISTVIEW_CLASSES = 0x00000001
	ICC_BAR_CLASSES      = 0x00000004
	CREATE_NO_WINDOW     = 0x08000000
)

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     windows.Handle
	HIcon         windows.Handle
	HCursor       windows.Handle
	HbrBackground windows.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       windows.Handle
}

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

type PAINTSTRUCT struct {
	Hdc         windows.Handle
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type MSG struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type INITCOMMONCONTROLSEX struct {
	DwSize uint32
	DwICC  uint32
}

type LVCOLUMNW struct {
	Mask       uint32
	Fmt        int32
	Cx         int32
	PszText    *uint16
	CchTextMax int32
	ISubItem   int32
	IImage     int32
	IOrder     int32
}

type LVITEMW struct {
	Mask       uint32
	IItem      int32
	ISubItem   int32
	State      uint32
	StateMask  uint32
	PszText    *uint16
	CchTextMax int32
	IImage     int32
	LParam     uintptr
}

type NMHDR struct {
	HwndFrom windows.Handle
	IdFrom   uintptr
	Code     uint32
}

type NMCUSTOMDRAW struct {
	Hdr         NMHDR
	DwDrawStage uint32
	Hdc         windows.Handle
	Rc          RECT
	DwItemSpec  uintptr
	UItemState  uint32
	LItemlParam uintptr
}

type NMLVCUSTOMDRAW struct {
	Nmcd      NMCUSTOMDRAW
	ClrText   uint32
	ClrTextBk uint32
	ISubItem  int32
}

type TOOLINFOW struct {
	CbSize   uint32
	UFlags   uint32
	Hwnd     windows.Handle
	UId      uintptr
	Rect     RECT
	Hinst    windows.Handle
	LpszText *uint16
	LParam   uintptr
}

const (
	layoutMargin      = int32(14)
	layoutOkBoxW      = int32(126)
	layoutOkBoxH      = int32(128) // 4 rows * 26 + 3 gaps * 8
	layoutGap         = int32(16)
	layoutLabelW      = int32(100)
	layoutLabelGap    = int32(10)
	layoutRowH        = int32(26)
	layoutRowGap      = int32(8)
	layoutSummaryRows = int32(4)
)

var (
	hwndMain     windows.Handle
	hwndLblMode  windows.Handle
	hwndLblTotal windows.Handle
	hwndLblSpeed windows.Handle
	hwndLblReBAR windows.Handle
	hwndMode     windows.Handle
	hwndTotal    windows.Handle
	hwndSpeed    windows.Handle
	hwndReBAR    windows.Handle
	hwndOk       windows.Handle
	hwndTooltip  windows.Handle
	hwndListView windows.Handle

	hFontUI    windows.Handle
	hFontValue windows.Handle
	hFontBigOk windows.Handle

	hBrushBg       windows.Handle
	hBrushWhite    windows.Handle
	hBrushOkBg     windows.Handle
	hBrushWarnBg   windows.Handle
	hBrushBadBg    windows.Handle
	hPenBorder     windows.Handle
	hPenOkBorder   windows.Handle
	hPenWarnBorder windows.Handle
	hPenBadBorder  windows.Handle

	isDualChannel      bool
	isFastSpeed        bool
	isReBAREnabled     bool
	hasFourMixedSpeeds bool
	hasSuboptimalSlots bool
	memoryStatus       MemoryStatus
	currentDIMMs       []Win32_PhysicalMemory
	currentReport      MemoryReport
)

func toUTF16Ptr(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return p
}

func createSegoeFont(height int32, weight uintptr) windows.Handle {
	f, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0,
		weight, 0, 0, 0,
		DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0,
		uintptr(unsafe.Pointer(toUTF16Ptr("Segoe UI"))),
	)
	return windows.Handle(f)
}

func queryPhysicalMemoryCIM() ([]Win32_PhysicalMemory, error) {
	const psScript = `Get-CimInstance -ClassName Win32_PhysicalMemory -ErrorAction Stop | Select-Object DeviceLocator,BankLabel,Capacity,Speed,ConfiguredClockSpeed,PartNumber | ConvertTo-Json -Compress`

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var lastErr error
	for _, shell := range []string{"powershell.exe", "pwsh.exe"} {
		cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psScript)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: CREATE_NO_WINDOW,
		}
		out, err := cmd.Output()
		if err != nil {
			lastErr = err
			continue
		}

		data := bytes.TrimSpace(bytes.TrimPrefix(out, []byte{0xEF, 0xBB, 0xBF}))
		if len(data) == 0 || bytes.Equal(data, []byte("null")) {
			return nil, nil
		}

		if data[0] == '{' {
			var single Win32_PhysicalMemory
			if err := json.Unmarshal(data, &single); err != nil {
				return nil, err
			}
			return []Win32_PhysicalMemory{single}, nil
		}

		var dst []Win32_PhysicalMemory
		if err := json.Unmarshal(data, &dst); err != nil {
			return nil, err
		}
		return dst, nil
	}

	return nil, lastErr
}

func queryPhysicalMemory() ([]Win32_PhysicalMemory, error) {
	var dst []Win32_PhysicalMemory
	q := wmi.CreateQuery(&dst, "")
	wmiErr := wmi.Query(q, &dst)
	if wmiErr == nil && len(dst) > 0 {
		return dst, nil
	}

	cimDst, cimErr := queryPhysicalMemoryCIM()
	if cimErr == nil {
		return cimDst, nil
	}

	if wmiErr != nil {
		return nil, fmt.Errorf("WMI failed (%v); Get-CimInstance fallback failed (%v)", wmiErr, cimErr)
	}
	return dst, nil
}

func queryTotalMemorySlotsCIM() (int, error) {
	const psScript = `Get-CimInstance -ClassName Win32_PhysicalMemoryArray -ErrorAction Stop | Select-Object MemoryDevices,Use | ConvertTo-Json -Compress`

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var lastErr error
	for _, shell := range []string{"powershell.exe", "pwsh.exe"} {
		cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psScript)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: CREATE_NO_WINDOW,
		}
		out, err := cmd.Output()
		if err != nil {
			lastErr = err
			continue
		}

		data := bytes.TrimSpace(bytes.TrimPrefix(out, []byte{0xEF, 0xBB, 0xBF}))
		if len(data) == 0 || bytes.Equal(data, []byte("null")) {
			return 0, nil
		}

		if data[0] == '{' {
			var single Win32_PhysicalMemoryArray
			if err := json.Unmarshal(data, &single); err != nil {
				return 0, err
			}
			return countSystemMemorySlots([]Win32_PhysicalMemoryArray{single}), nil
		}

		var arrays []Win32_PhysicalMemoryArray
		if err := json.Unmarshal(data, &arrays); err != nil {
			return 0, err
		}
		return countSystemMemorySlots(arrays), nil
	}

	return 0, lastErr
}

func queryTotalMemorySlots() int {
	var arrays []Win32_PhysicalMemoryArray
	q := wmi.CreateQuery(&arrays, "")
	if err := wmi.Query(q, &arrays); err == nil && len(arrays) > 0 {
		return countSystemMemorySlots(arrays)
	}

	if slots, err := queryTotalMemorySlotsCIM(); err == nil {
		return slots
	}
	return 0
}

func getMemoryReport() (MemoryReport, error) {
	dst, err := queryPhysicalMemory()
	if err != nil {
		return MemoryReport{}, err
	}
	totalSlots := queryTotalMemorySlots()
	report := evaluateMemoryReportWithSlots(dst, totalSlots)
	rebar := queryResizableBAR()
	report.ReBARValue = rebar.Value
	report.ReBAREnabled = rebar.Enabled
	return report, nil
}

func setStatusTooltip(text string, active bool) {
	if hwndTooltip == 0 {
		return
	}
	if active {
		ti := TOOLINFOW{
			CbSize:   uint32(unsafe.Sizeof(TOOLINFOW{})),
			UFlags:   TTF_IDISHWND | TTF_SUBCLASS,
			Hwnd:     hwndMain,
			UId:      uintptr(hwndOk),
			LpszText: toUTF16Ptr(text),
		}
		procSendMessageW.Call(uintptr(hwndTooltip), TTM_UPDATETIPTEXTW, 0, uintptr(unsafe.Pointer(&ti)))
		procSendMessageW.Call(uintptr(hwndTooltip), TTM_ACTIVATE, 1, 0)
	} else {
		procSendMessageW.Call(uintptr(hwndTooltip), TTM_ACTIVATE, 0, 0)
	}
}

func isKeyDown(vk uintptr) bool {
	state, _, _ := procGetKeyState.Call(vk)
	return (uint16(state) & 0x8000) != 0
}

func copyTextToClipboard(hwnd windows.Handle, text string) bool {
	utf16, err := windows.UTF16FromString(strings.ReplaceAll(text, "\n", "\r\n"))
	if err != nil || len(utf16) == 0 {
		return false
	}

	byteLen := uintptr(len(utf16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(GMEM_MOVEABLE, byteLen)
	if hMem == 0 {
		return false
	}

	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return false
	}

	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(utf16))
	copy(dst, utf16)
	procGlobalUnlock.Call(hMem)

	opened, _, _ := procOpenClipboard.Call(uintptr(hwnd))
	if opened == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	res, _, _ := procSetClipboardData.Call(CF_UNICODETEXT, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	return true
}

func copyWindowImageToClipboard(hwnd windows.Handle) bool {
	var rc RECT
	procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return false
	}

	hdcWin, _, _ := procGetDC.Call(uintptr(hwnd))
	if hdcWin == 0 {
		return false
	}
	defer procReleaseDC.Call(uintptr(hwnd), hdcWin)

	memDC, _, _ := procCreateCompatibleDC.Call(hdcWin)
	if memDC == 0 {
		return false
	}
	defer procDeleteDC.Call(memDC)

	hBitmap, _, _ := procCreateCompatibleBitmap.Call(hdcWin, uintptr(w), uintptr(h))
	if hBitmap == 0 {
		return false
	}

	oldObj, _, _ := procSelectObject.Call(memDC, hBitmap)
	printed, _, _ := procPrintWindow.Call(uintptr(hwnd), memDC, PW_CLIENTONLY|PW_RENDERFULLCONTENT)
	if printed == 0 {
		procBitBlt.Call(memDC, 0, 0, uintptr(w), uintptr(h), hdcWin, 0, 0, SRCCOPY)
	}
	procSelectObject.Call(memDC, oldObj)

	opened, _, _ := procOpenClipboard.Call(uintptr(hwnd))
	if opened == 0 {
		procDeleteObject.Call(hBitmap)
		return false
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	res, _, _ := procSetClipboardData.Call(CF_BITMAP, hBitmap)
	if res == 0 {
		procDeleteObject.Call(hBitmap)
		return false
	}
	return true
}

func flashCopiedTitle(hwnd windows.Handle, label string) {
	procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(toUTF16Ptr(APP_TITLE+" - "+label))))
	procSetTimer.Call(uintptr(hwnd), TIMER_COPY_FEEDBACK, 2000, 0)
}

func populateData() {
	report, err := getMemoryReport()
	if err != nil {
		rebar := queryResizableBAR()
		isDualChannel = false
		isFastSpeed = false
		isReBAREnabled = rebar.Enabled
		hasFourMixedSpeeds = false
		hasSuboptimalSlots = false
		memoryStatus = StatusBad
		currentDIMMs = nil
		currentReport = MemoryReport{
			ModeValue:    "Query Error: " + err.Error(),
			TotalValue:   "-",
			SpeedValue:   "-",
			ReBARValue:   rebar.Value,
			ReBAREnabled: rebar.Enabled,
			Status:       StatusBad,
		}
		procSetWindowTextW.Call(uintptr(hwndMode), uintptr(unsafe.Pointer(toUTF16Ptr("Query Error: "+err.Error()))))
		procSetWindowTextW.Call(uintptr(hwndTotal), uintptr(unsafe.Pointer(toUTF16Ptr("-"))))
		procSetWindowTextW.Call(uintptr(hwndSpeed), uintptr(unsafe.Pointer(toUTF16Ptr("-"))))
		procSetWindowTextW.Call(uintptr(hwndReBAR), uintptr(unsafe.Pointer(toUTF16Ptr(rebar.Value))))
		procSetWindowTextW.Call(uintptr(hwndOk), uintptr(unsafe.Pointer(toUTF16Ptr("X"))))
		setStatusTooltip("not running at optimal settings", true)
		procInvalidateRect.Call(uintptr(hwndMain), 0, 1)
		procInvalidateRect.Call(uintptr(hwndReBAR), 0, 1)
		procInvalidateRect.Call(uintptr(hwndOk), 0, 1)
		return
	}

	isDualChannel = report.IsDualChannel
	isFastSpeed = report.IsFastSpeed
	isReBAREnabled = report.ReBAREnabled
	hasFourMixedSpeeds = report.HasFourMixedSpeeds
	hasSuboptimalSlots = report.HasSuboptimalSlots
	memoryStatus = report.Status
	currentDIMMs = report.DIMMs
	currentReport = report

	procSetWindowTextW.Call(uintptr(hwndMode), uintptr(unsafe.Pointer(toUTF16Ptr(report.ModeValue))))
	procSetWindowTextW.Call(uintptr(hwndTotal), uintptr(unsafe.Pointer(toUTF16Ptr(report.TotalValue))))
	procSetWindowTextW.Call(uintptr(hwndSpeed), uintptr(unsafe.Pointer(toUTF16Ptr(report.SpeedValue))))
	procSetWindowTextW.Call(uintptr(hwndReBAR), uintptr(unsafe.Pointer(toUTF16Ptr(report.ReBARValue))))

	switch memoryStatus {
	case StatusOK:
		procSetWindowTextW.Call(uintptr(hwndOk), uintptr(unsafe.Pointer(toUTF16Ptr("OK"))))
		setStatusTooltip("", false)
	case StatusWarn:
		procSetWindowTextW.Call(uintptr(hwndOk), uintptr(unsafe.Pointer(toUTF16Ptr("!"))))
		tooltip := report.WarnReason
		if tooltip == "" {
			tooltip = "not running at optimal settings"
		}
		setStatusTooltip(tooltip, true)
	default:
		procSetWindowTextW.Call(uintptr(hwndOk), uintptr(unsafe.Pointer(toUTF16Ptr("X"))))
		setStatusTooltip("not running at optimal settings", true)
	}

	procInvalidateRect.Call(uintptr(hwndMain), 0, 1)
	procInvalidateRect.Call(uintptr(hwndMode), 0, 1)
	procInvalidateRect.Call(uintptr(hwndTotal), 0, 1)
	procInvalidateRect.Call(uintptr(hwndSpeed), 0, 1)
	procInvalidateRect.Call(uintptr(hwndReBAR), 0, 1)
	procInvalidateRect.Call(uintptr(hwndOk), 0, 1)

	procSendMessageW.Call(uintptr(hwndListView), LVM_DELETEALLITEMS, 0, 0)

	for i, d := range report.DIMMs {
		gb := d.Capacity / (1024 * 1024 * 1024)
		cols := []string{
			strings.TrimSpace(d.DeviceLocator),
			strings.TrimSpace(d.BankLabel),
			fmt.Sprintf("%d GB", gb),
			fmt.Sprintf("%d MT/s", ratedSpeed(d)),
			fmt.Sprintf("%d MT/s", d.ConfiguredClockSpeed),
			strings.TrimSpace(d.PartNumber),
		}

		item := LVITEMW{
			Mask:    LVIF_TEXT,
			IItem:   int32(i),
			PszText: toUTF16Ptr(cols[0]),
		}
		idx, _, _ := procSendMessageW.Call(uintptr(hwndListView), LVM_INSERTITEMW, 0, uintptr(unsafe.Pointer(&item)))

		for c := 1; c < len(cols); c++ {
			sub := LVITEMW{
				ISubItem: int32(c),
				PszText:  toUTF16Ptr(cols[c]),
			}
			procSendMessageW.Call(uintptr(hwndListView), LVM_SETITEMTEXTW, idx, uintptr(unsafe.Pointer(&sub)))
		}
	}
}

func layoutControls(w, h int32) {
	if w < 260 {
		return
	}

	topY := layoutMargin

	// Big OK static inside left status box
	procMoveWindow.Call(uintptr(hwndOk), uintptr(layoutMargin+4), uintptr(topY+4), uintptr(layoutOkBoxW-8), uintptr(layoutOkBoxH-8), 1)

	// Right-side CrystalDiskInfo-style key/value rows
	lblX := layoutMargin + layoutOkBoxW + layoutGap
	valBoxX := lblX + layoutLabelW + layoutLabelGap
	valBoxW := w - valBoxX - layoutMargin
	if valBoxW < 80 {
		valBoxW = 80
	}

	y0 := topY
	y1 := topY + layoutRowH + layoutRowGap
	y2 := topY + 2*(layoutRowH+layoutRowGap)
	y3 := topY + 3*(layoutRowH+layoutRowGap)

	procMoveWindow.Call(uintptr(hwndLblMode), uintptr(lblX), uintptr(y0), uintptr(layoutLabelW), uintptr(layoutRowH), 1)
	procMoveWindow.Call(uintptr(hwndMode), uintptr(valBoxX+8), uintptr(y0+2), uintptr(valBoxW-14), uintptr(layoutRowH-4), 1)

	procMoveWindow.Call(uintptr(hwndLblTotal), uintptr(lblX), uintptr(y1), uintptr(layoutLabelW), uintptr(layoutRowH), 1)
	procMoveWindow.Call(uintptr(hwndTotal), uintptr(valBoxX+8), uintptr(y1+2), uintptr(valBoxW-14), uintptr(layoutRowH-4), 1)

	procMoveWindow.Call(uintptr(hwndLblSpeed), uintptr(lblX), uintptr(y2), uintptr(layoutLabelW), uintptr(layoutRowH), 1)
	procMoveWindow.Call(uintptr(hwndSpeed), uintptr(valBoxX+8), uintptr(y2+2), uintptr(valBoxW-14), uintptr(layoutRowH-4), 1)

	procMoveWindow.Call(uintptr(hwndLblReBAR), uintptr(lblX), uintptr(y3), uintptr(layoutLabelW), uintptr(layoutRowH), 1)
	procMoveWindow.Call(uintptr(hwndReBAR), uintptr(valBoxX+8), uintptr(y3+2), uintptr(valBoxW-14), uintptr(layoutRowH-4), 1)

	// Bottom ListView table
	lvTop := topY + layoutOkBoxH + layoutMargin
	lvH := h - lvTop - layoutMargin
	if lvH < 60 {
		lvH = 60
	}
	procMoveWindow.Call(uintptr(hwndListView), uintptr(layoutMargin), uintptr(lvTop), uintptr(w-2*layoutMargin), uintptr(lvH), 1)
}

func drawBox(hdc windows.Handle, left, top, right, bottom int32, brush, pen windows.Handle) {
	oldBrush, _, _ := procSelectObject.Call(uintptr(hdc), uintptr(brush))
	oldPen, _, _ := procSelectObject.Call(uintptr(hdc), uintptr(pen))
	procRoundRect.Call(uintptr(hdc), uintptr(left), uintptr(top), uintptr(right), uintptr(bottom), 6, 6)
	procSelectObject.Call(uintptr(hdc), oldPen)
	procSelectObject.Call(uintptr(hdc), oldBrush)
}

func wndProc(hwnd windows.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_CREATE:
		hwndMain = hwnd
		hInst, _, _ := procGetModuleHandleW.Call(0)

		hFontUI = createSegoeFont(-14, FW_NORMAL)
		hFontValue = createSegoeFont(-14, FW_SEMIBOLD)
		hFontBigOk = createSegoeFont(-42, FW_BOLD)

		bWhite, _, _ := procCreateSolidBrush.Call(COLOR_WHITE)
		hBrushWhite = windows.Handle(bWhite)
		bOk, _, _ := procCreateSolidBrush.Call(COLOR_OK_BG)
		hBrushOkBg = windows.Handle(bOk)
		bWarn, _, _ := procCreateSolidBrush.Call(COLOR_WARN_BG)
		hBrushWarnBg = windows.Handle(bWarn)
		bBad, _, _ := procCreateSolidBrush.Call(COLOR_BAD_BG)
		hBrushBadBg = windows.Handle(bBad)
		pBorder, _, _ := procCreatePen.Call(PS_SOLID, 1, COLOR_BORDER)
		hPenBorder = windows.Handle(pBorder)
		pOkBorder, _, _ := procCreatePen.Call(PS_SOLID, 2, COLOR_OK_BORDER)
		hPenOkBorder = windows.Handle(pOkBorder)
		pWarnBorder, _, _ := procCreatePen.Call(PS_SOLID, 2, COLOR_WARN_BORDER)
		hPenWarnBorder = windows.Handle(pWarnBorder)
		pBadBorder, _, _ := procCreatePen.Call(PS_SOLID, 2, COLOR_BAD_BORDER)
		hPenBadBorder = windows.Handle(pBadBorder)

		// Left big OK / ! / X indicator (SS_NOTIFY required for hover tooltip)
		stOk, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr(""))),
			WS_CHILD|WS_VISIBLE|SS_CENTER|SS_CENTERIMAGE|SS_NOTIFY,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndOk = windows.Handle(stOk)
		procSendMessageW.Call(stOk, WM_SETFONT, uintptr(hFontBigOk), 1)

		// Tooltip for non-optimal status hover
		tt, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("tooltips_class32"))),
			0,
			WS_POPUP|TTS_ALWAYSTIP|TTS_NOPREFIX,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndTooltip = windows.Handle(tt)
		if hwndTooltip != 0 {
			ti := TOOLINFOW{
				CbSize:   uint32(unsafe.Sizeof(TOOLINFOW{})),
				UFlags:   TTF_IDISHWND | TTF_SUBCLASS,
				Hwnd:     hwnd,
				UId:      uintptr(hwndOk),
				LpszText: toUTF16Ptr("not running at optimal settings"),
			}
			procSendMessageW.Call(uintptr(hwndTooltip), TTM_ADDTOOLW, 0, uintptr(unsafe.Pointer(&ti)))
			procSendMessageW.Call(uintptr(hwndTooltip), TTM_ACTIVATE, 0, 0)
		}

		// Right-aligned labels
		lblMode, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr("Mode"))),
			WS_CHILD|WS_VISIBLE|SS_RIGHT|SS_CENTERIMAGE,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndLblMode = windows.Handle(lblMode)
		procSendMessageW.Call(lblMode, WM_SETFONT, uintptr(hFontUI), 1)

		lblTotal, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr("Total RAM"))),
			WS_CHILD|WS_VISIBLE|SS_RIGHT|SS_CENTERIMAGE,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndLblTotal = windows.Handle(lblTotal)
		procSendMessageW.Call(lblTotal, WM_SETFONT, uintptr(hFontUI), 1)

		lblSpeed, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr("Active Speed"))),
			WS_CHILD|WS_VISIBLE|SS_RIGHT|SS_CENTERIMAGE,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndLblSpeed = windows.Handle(lblSpeed)
		procSendMessageW.Call(lblSpeed, WM_SETFONT, uintptr(hFontUI), 1)

		lblReBAR, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr("Resizable BAR"))),
			WS_CHILD|WS_VISIBLE|SS_RIGHT|SS_CENTERIMAGE,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndLblReBAR = windows.Handle(lblReBAR)
		procSendMessageW.Call(lblReBAR, WM_SETFONT, uintptr(hFontUI), 1)

		// Value fields
		stMode, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr("Loading..."))),
			WS_CHILD|WS_VISIBLE|SS_LEFT|SS_CENTERIMAGE|SS_ENDELLIPSIS,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndMode = windows.Handle(stMode)
		procSendMessageW.Call(stMode, WM_SETFONT, uintptr(hFontValue), 1)

		stTotal, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr(""))),
			WS_CHILD|WS_VISIBLE|SS_LEFT|SS_CENTERIMAGE|SS_ENDELLIPSIS,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndTotal = windows.Handle(stTotal)
		procSendMessageW.Call(stTotal, WM_SETFONT, uintptr(hFontValue), 1)

		stSpeed, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr(""))),
			WS_CHILD|WS_VISIBLE|SS_LEFT|SS_CENTERIMAGE|SS_ENDELLIPSIS,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndSpeed = windows.Handle(stSpeed)
		procSendMessageW.Call(stSpeed, WM_SETFONT, uintptr(hFontValue), 1)

		stReBAR, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("STATIC"))),
			uintptr(unsafe.Pointer(toUTF16Ptr(""))),
			WS_CHILD|WS_VISIBLE|SS_LEFT|SS_CENTERIMAGE|SS_ENDELLIPSIS,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndReBAR = windows.Handle(stReBAR)
		procSendMessageW.Call(stReBAR, WM_SETFONT, uintptr(hFontValue), 1)

		// ListView control
		lv, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(toUTF16Ptr("SysListView32"))),
			0,
			WS_CHILD|WS_VISIBLE|WS_BORDER|LVS_REPORT|LVS_SINGLESEL,
			0, 0, 0, 0, uintptr(hwnd), 0, hInst, 0)
		hwndListView = windows.Handle(lv)
		procSendMessageW.Call(lv, WM_SETFONT, uintptr(hFontUI), 1)
		procSendMessageW.Call(lv, LVM_SETEXTENDEDLISTVIEWSTYLE, 0, LVS_EX_FULLROWSELECT|LVS_EX_GRIDLINES|LVS_EX_DOUBLEBUFFER)

		headers := []struct {
			title string
			width int32
		}{
			{"Slot (Locator)", 115},
			{"Bank / Channel", 125},
			{"Capacity", 80},
			{"Rated Speed", 100},
			{"Active Speed", 100},
			{"Part Number", 180},
		}
		for i, h := range headers {
			col := LVCOLUMNW{
				Mask:    LVCF_FMT | LVCF_WIDTH | LVCF_TEXT,
				Cx:      h.width,
				PszText: toUTF16Ptr(h.title),
			}
			procSendMessageW.Call(lv, LVM_INSERTCOLUMNW, uintptr(i), uintptr(unsafe.Pointer(&col)))
		}

		var rc RECT
		procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		layoutControls(rc.Right-rc.Left, rc.Bottom-rc.Top)
		populateData()
		return 0

	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

		var rc RECT
		procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		w := rc.Right - rc.Left

		topY := layoutMargin

		// Draw CrystalDiskInfo-style left status box
		switch memoryStatus {
		case StatusOK:
			drawBox(windows.Handle(hdc), layoutMargin, topY, layoutMargin+layoutOkBoxW, topY+layoutOkBoxH, hBrushOkBg, hPenOkBorder)
		case StatusWarn:
			drawBox(windows.Handle(hdc), layoutMargin, topY, layoutMargin+layoutOkBoxW, topY+layoutOkBoxH, hBrushWarnBg, hPenWarnBorder)
		default:
			drawBox(windows.Handle(hdc), layoutMargin, topY, layoutMargin+layoutOkBoxW, topY+layoutOkBoxH, hBrushBadBg, hPenBadBorder)
		}

		// Draw flat white bordered boxes behind each value field
		valBoxX := layoutMargin + layoutOkBoxW + layoutGap + layoutLabelW + layoutLabelGap
		valBoxRight := w - layoutMargin
		if valBoxRight > valBoxX+40 {
			for i := int32(0); i < layoutSummaryRows; i++ {
				y := topY + i*(layoutRowH+layoutRowGap)
				drawBox(windows.Handle(hdc), valBoxX, y, valBoxRight, y+layoutRowH, hBrushWhite, hPenBorder)
			}
		}

		procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		return 0

	case WM_CTLCOLORSTATIC:
		hdc := wParam
		ctrl := windows.Handle(lParam)

		switch ctrl {
		case hwndLblMode, hwndLblTotal, hwndLblSpeed, hwndLblReBAR:
			procSetBkColor.Call(hdc, COLOR_BG)
			procSetTextColor.Call(hdc, COLOR_LABEL)
			return uintptr(hBrushBg)

		case hwndOk:
			switch memoryStatus {
			case StatusOK:
				procSetBkColor.Call(hdc, COLOR_OK_BG)
				procSetTextColor.Call(hdc, COLOR_GREEN)
				return uintptr(hBrushOkBg)
			case StatusWarn:
				procSetBkColor.Call(hdc, COLOR_WARN_BG)
				procSetTextColor.Call(hdc, COLOR_ORANGE)
				return uintptr(hBrushWarnBg)
			default:
				procSetBkColor.Call(hdc, COLOR_BAD_BG)
				procSetTextColor.Call(hdc, COLOR_RED)
				return uintptr(hBrushBadBg)
			}

		case hwndMode:
			procSetBkColor.Call(hdc, COLOR_WHITE)
			if memoryStatus == StatusWarn && hasSuboptimalSlots {
				procSetTextColor.Call(hdc, COLOR_ORANGE)
			} else if isDualChannel {
				procSetTextColor.Call(hdc, COLOR_GREEN)
			} else {
				procSetTextColor.Call(hdc, COLOR_TEXT)
			}
			return uintptr(hBrushWhite)

		case hwndSpeed:
			procSetBkColor.Call(hdc, COLOR_WHITE)
			if memoryStatus == StatusWarn && hasFourMixedSpeeds {
				procSetTextColor.Call(hdc, COLOR_ORANGE)
			} else if isFastSpeed {
				procSetTextColor.Call(hdc, COLOR_GREEN)
			} else {
				procSetTextColor.Call(hdc, COLOR_TEXT)
			}
			return uintptr(hBrushWhite)

		case hwndReBAR:
			procSetBkColor.Call(hdc, COLOR_WHITE)
			if isReBAREnabled {
				procSetTextColor.Call(hdc, COLOR_GREEN)
			} else {
				procSetTextColor.Call(hdc, COLOR_TEXT)
			}
			return uintptr(hBrushWhite)

		case hwndTotal:
			procSetBkColor.Call(hdc, COLOR_WHITE)
			procSetTextColor.Call(hdc, COLOR_TEXT)
			return uintptr(hBrushWhite)
		}

	case WM_NOTIFY:
		nmhdr := (*NMHDR)(unsafe.Pointer(lParam))
		if nmhdr.HwndFrom == hwndListView && nmhdr.Code == NM_CUSTOMDRAW {
			lvcd := (*NMLVCUSTOMDRAW)(unsafe.Pointer(lParam))
			switch lvcd.Nmcd.DwDrawStage {
			case CDDS_PREPAINT:
				return CDRF_NOTIFYITEMDRAW
			case CDDS_ITEMPREPAINT:
				return CDRF_NOTIFYSUBITEMDRAW
			case CDDS_SUBITEM | CDDS_ITEMPREPAINT:
				row := int(lvcd.Nmcd.DwItemSpec)
				if row%2 == 1 {
					lvcd.ClrTextBk = COLOR_ROW_ALT
				} else {
					lvcd.ClrTextBk = COLOR_WHITE
				}

				if lvcd.ISubItem == 4 && row >= 0 && row < len(currentDIMMs) &&
					isSpeedOK(currentDIMMs[row].ConfiguredClockSpeed, ratedSpeed(currentDIMMs[row])) {
					lvcd.ClrText = COLOR_GREEN
				} else {
					lvcd.ClrText = COLOR_TEXT
				}
				return CDRF_NEWFONT
			}
		}
		return 0

	case WM_SIZE:
		var rc RECT
		procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		layoutControls(rc.Right-rc.Left, rc.Bottom-rc.Top)
		procInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0

	case WM_TIMER:
		if wParam == TIMER_COPY_FEEDBACK {
			procKillTimer.Call(uintptr(hwnd), TIMER_COPY_FEEDBACK)
			procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(toUTF16Ptr(APP_TITLE))))
		}
		return 0

	case WM_DESTROY:
		procKillTimer.Call(uintptr(hwnd), TIMER_COPY_FEEDBACK)
		for _, obj := range []windows.Handle{
			hFontUI, hFontValue, hFontBigOk,
			hBrushWhite, hBrushOkBg, hBrushWarnBg, hBrushBadBg,
			hPenBorder, hPenOkBorder, hPenWarnBorder, hPenBadBorder,
		} {
			if obj != 0 {
				procDeleteObject.Call(uintptr(obj))
			}
		}
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func main() {
	procFreeConsole.Call()
	runtime.LockOSThread()

	procSetProcessDPIAware.Call(0)

	icc := INITCOMMONCONTROLSEX{
		DwSize: uint32(unsafe.Sizeof(INITCOMMONCONTROLSEX{})),
		DwICC:  ICC_LISTVIEW_CLASSES | ICC_BAR_CLASSES,
	}
	procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	hInst, _, _ := procGetModuleHandleW.Call(0)
	cursor, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	className := toUTF16Ptr("NativeRamInspectorWnd")

	bgBrush, _, _ := procCreateSolidBrush.Call(COLOR_BG)
	hBrushBg = windows.Handle(bgBrush)
	defer procDeleteObject.Call(uintptr(hBrushBg))

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     windows.Handle(hInst),
		HCursor:       windows.Handle(cursor),
		HbrBackground: hBrushBg,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(toUTF16Ptr(APP_TITLE))),
		WS_OVERLAPPEDWINDOW|WS_VISIBLE|WS_CLIPCHILDREN,
		200, 200, 748, 444,
		0, 0, hInst, 0,
	)

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)

	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		if msg.Message == WM_KEYDOWN && msg.WParam == VK_C && isKeyDown(VK_CONTROL) && !isKeyDown(VK_MENU) {
			if isKeyDown(VK_SHIFT) {
				if copyWindowImageToClipboard(windows.Handle(hwnd)) {
					flashCopiedTitle(windows.Handle(hwnd), "Copied Image")
				}
			} else {
				if copyTextToClipboard(windows.Handle(hwnd), formatMemoryReportASCII(currentReport)) {
					flashCopiedTitle(windows.Handle(hwnd), "Copied ASCII")
				}
			}
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}