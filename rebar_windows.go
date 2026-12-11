package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	cfgmgr32 = windows.NewLazySystemDLL("cfgmgr32.dll")

	procCMGetDeviceIDListSizeW = cfgmgr32.NewProc("CM_Get_Device_ID_List_SizeW")
	procCMGetDeviceIDListW     = cfgmgr32.NewProc("CM_Get_Device_ID_ListW")
	procCMLocateDevNodeW       = cfgmgr32.NewProc("CM_Locate_DevNodeW")
	procCMGetFirstLogConf      = cfgmgr32.NewProc("CM_Get_First_Log_Conf")
	procCMFreeLogConfHandle    = cfgmgr32.NewProc("CM_Free_Log_Conf_Handle")
	procCMGetNextResDes        = cfgmgr32.NewProc("CM_Get_Next_Res_Des")
	procCMGetResDesDataSize    = cfgmgr32.NewProc("CM_Get_Res_Des_Data_Size")
	procCMGetResDesData        = cfgmgr32.NewProc("CM_Get_Res_Des_Data")
	procCMFreeResDesHandle     = cfgmgr32.NewProc("CM_Free_Res_Des_Handle")
)

const (
	crSuccess = 0x00000000

	cmGetIDListFilterPresent = 0x00000100
	cmGetIDListFilterClass   = 0x00000200
	cmLocateDevNodeNormal    = 0x00000000

	allocLogConf    = 0x00000002
	resTypeMem      = 0x00000001
	resTypeMemLarge = 0x00000007

	guidDevClassDisplay = "{4d36e968-e325-11ce-bfc1-08002be10318}"
)

func collectLogConfMemoryRanges(logConf uintptr, resType uint32) []pciMemoryRange {
	var ranges []pciMemoryRange
	cur := logConf

	for {
		var nextRes uintptr
		var foundType uint32
		ret, _, _ := procCMGetNextResDes.Call(
			uintptr(unsafe.Pointer(&nextRes)),
			cur,
			uintptr(resType),
			uintptr(unsafe.Pointer(&foundType)),
			0,
		)
		if cur != logConf {
			procCMFreeResDesHandle.Call(cur)
		}
		if uint32(ret) != crSuccess {
			break
		}

		var dataSize uint32
		ret, _, _ = procCMGetResDesDataSize.Call(
			uintptr(unsafe.Pointer(&dataSize)),
			nextRes,
			0,
		)
		if uint32(ret) == crSuccess && dataSize >= 24 {
			buf := make([]byte, dataSize)
			ret, _, _ = procCMGetResDesData.Call(
				nextRes,
				uintptr(unsafe.Pointer(&buf[0])),
				uintptr(dataSize),
				0,
			)
			if uint32(ret) == crSuccess {
				if r, ok := parseMemDesRange(buf); ok {
					ranges = append(ranges, r)
				}
			}
		}

		cur = nextRes
	}

	return ranges
}

func queryResizableBAR() ReBARStatus {
	filter := toUTF16Ptr(guidDevClassDisplay)
	flags := uintptr(cmGetIDListFilterClass | cmGetIDListFilterPresent)

	var bufLen uint32
	ret, _, _ := procCMGetDeviceIDListSizeW.Call(
		uintptr(unsafe.Pointer(&bufLen)),
		uintptr(unsafe.Pointer(filter)),
		flags,
	)
	if uint32(ret) != crSuccess || bufLen == 0 {
		return ReBARStatus{Value: "Unknown", Enabled: false}
	}

	buf := make([]uint16, bufLen)
	ret, _, _ = procCMGetDeviceIDListW.Call(
		uintptr(unsafe.Pointer(filter)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(bufLen),
		flags,
	)
	if uint32(ret) != crSuccess {
		return ReBARStatus{Value: "Unknown", Enabled: false}
	}

	var allRanges []pciMemoryRange
	foundPCIGPU := false

	for _, devID := range parseUTF16MultiSZ(buf) {
		if !isPCIDeviceID(devID) {
			continue
		}

		var devInst uint32
		ret, _, _ := procCMLocateDevNodeW.Call(
			uintptr(unsafe.Pointer(&devInst)),
			uintptr(unsafe.Pointer(toUTF16Ptr(devID))),
			cmLocateDevNodeNormal,
		)
		if uint32(ret) != crSuccess {
			continue
		}

		var logConf uintptr
		ret, _, _ = procCMGetFirstLogConf.Call(
			uintptr(unsafe.Pointer(&logConf)),
			uintptr(devInst),
			allocLogConf,
		)
		if uint32(ret) != crSuccess {
			continue
		}

		largeRanges := collectLogConfMemoryRanges(logConf, resTypeMemLarge)
		memRanges := collectLogConfMemoryRanges(logConf, resTypeMem)
		procCMFreeLogConfHandle.Call(logConf)

		if len(largeRanges) > 0 || len(memRanges) > 0 {
			foundPCIGPU = true
			allRanges = append(allRanges, largeRanges...)
			allRanges = append(allRanges, memRanges...)
		}
	}

	return evaluateResizableBAR(allRanges, foundPCIGPU)
}
