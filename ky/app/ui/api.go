//go:build windows

package ui

import (
	"syscall"
)

var (
	库user32   = syscall.NewLazyDLL("user32.dll")
	库gdi32    = syscall.NewLazyDLL("gdi32.dll")
	库kernel32 = syscall.NewLazyDLL("kernel32.dll")
	库shell32  = syscall.NewLazyDLL("shell32.dll")
	库dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
)

var (
	procRegisterClassExW    = 库user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = 库user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = 库user32.NewProc("DefWindowProcW")
	procDestroyWindow       = 库user32.NewProc("DestroyWindow")
	procShowWindow          = 库user32.NewProc("ShowWindow")
	procUpdateWindow        = 库user32.NewProc("UpdateWindow")
	procGetMessageW         = 库user32.NewProc("GetMessageW")
	procTranslateMessage    = 库user32.NewProc("TranslateMessage")
	procDispatchMessageW    = 库user32.NewProc("DispatchMessageW")
	procPostQuitMessage     = 库user32.NewProc("PostQuitMessage")
	procSetTimer            = 库user32.NewProc("SetTimer")
	procKillTimer           = 库user32.NewProc("KillTimer")
	procInvalidateRect      = 库user32.NewProc("InvalidateRect")
	procGetClientRect       = 库user32.NewProc("GetClientRect")
	procBeginPaint          = 库user32.NewProc("BeginPaint")
	procEndPaint            = 库user32.NewProc("EndPaint")
	procGetDC               = 库user32.NewProc("GetDC")
	procReleaseDC           = 库user32.NewProc("ReleaseDC")
	procLoadCursorW         = 库user32.NewProc("LoadCursorW")
	procLoadIconW           = 库user32.NewProc("LoadIconW")
	procSetCursor           = 库user32.NewProc("SetCursor")
	procDrawTextW           = 库user32.NewProc("DrawTextW")
	procSetWindowTextW      = 库user32.NewProc("SetWindowTextW")
	procGetModuleHandleW    = 库kernel32.NewProc("GetModuleHandleW")
	procSetForegroundWindow = 库user32.NewProc("SetForegroundWindow")
	procMessageBoxW         = 库user32.NewProc("MessageBoxW")
	procOpenClipboard       = 库user32.NewProc("OpenClipboard")
	procEmptyClipboard      = 库user32.NewProc("EmptyClipboard")
	procSetClipboardData    = 库user32.NewProc("SetClipboardData")
	procCloseClipboard      = 库user32.NewProc("CloseClipboard")
	procScreenToClient      = 库user32.NewProc("ScreenToClient")
	procGetCursorPos        = 库user32.NewProc("GetCursorPos")
	procSetProcessDPIAware  = 库user32.NewProc("SetProcessDPIAware")
	procTrackMouseEvent     = 库user32.NewProc("TrackMouseEvent")
	procGetSystemMetrics    = 库user32.NewProc("GetSystemMetrics")

	procCreateSolidBrush     = 库gdi32.NewProc("CreateSolidBrush")
	procFillRect             = 库user32.NewProc("FillRect")
	procCreatePen            = 库gdi32.NewProc("CreatePen")
	procCreateFontW          = 库gdi32.NewProc("CreateFontW")
	procSelectObject         = 库gdi32.NewProc("SelectObject")
	procDeleteObject         = 库gdi32.NewProc("DeleteObject")
	procSetTextColor         = 库gdi32.NewProc("SetTextColor")
	procSetBkMode            = 库gdi32.NewProc("SetBkMode")
	procCreateCompatibleDC   = 库gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = 库gdi32.NewProc("CreateCompatibleBitmap")
	procBitBlt               = 库gdi32.NewProc("BitBlt")
	procDeleteDC             = 库gdi32.NewProc("DeleteDC")
	procRoundRect            = 库gdi32.NewProc("RoundRect")
	procRectangle            = 库gdi32.NewProc("Rectangle")
	procEllipse              = 库gdi32.NewProc("Ellipse")
	procIntersectClipRect    = 库gdi32.NewProc("IntersectClipRect")
	procGetDIBits           = 库gdi32.NewProc("GetDIBits")
	procGetDeviceCaps       = 库gdi32.NewProc("GetDeviceCaps")
	procCreateDIBSection    = 库gdi32.NewProc("CreateDIBSection")
	procSaveDC              = 库gdi32.NewProc("SaveDC")
	procRestoreDC           = 库gdi32.NewProc("RestoreDC")
	procSetPixel             = 库gdi32.NewProc("SetPixel")

	procShellExecuteW       = 库shell32.NewProc("ShellExecuteW")
	procDwmSetWindowAttribute = 库dwmapi.NewProc("DwmSetWindowAttribute")
	procGlobalAlloc         = 库kernel32.NewProc("GlobalAlloc")
	procGlobalLock          = 库kernel32.NewProc("GlobalLock")
	procGlobalUnlock        = 库kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory       = 库kernel32.NewProc("RtlMoveMemory")
)

type wPoint struct{ X, Y int32 }

type wRect struct{ Left, Top, Right, Bottom int32 }

type wMsg struct {
	Hwnd     uintptr
	Message  uint32
	_        uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       wPoint
	LPrivate uint32
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     wRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type trackMouseEvent struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	csHRedraw          = 0x0002
	csVRedraw          = 0x0001
	csDblClks          = 0x0008

	wmDestroy      = 0x0002
	wmSize         = 0x0005
	wmSetCursor    = 0x0020
	wmCreate       = 0x0001
	wmPaint        = 0x000F
	wmClose        = 0x0010
	wmEraseBkgnd   = 0x0014
	wmTimer        = 0x0113
	wmMouseMove    = 0x0200
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wmLButtonDbl   = 0x0203
	wmMouseWheel   = 0x020A
	wmMouseLeave   = 0x02A3
	wmGetMinMaxInfo = 0x0024

	idcArrow = 32512
	idcHand  = 32649
	idiApplication = 32512

	swShow     = 5
	swMinimize = 6

	dtLeft       = 0x0000
	dtCenter     = 0x0001
	dtRight      = 0x0002
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800
	dtEndEllipsis = 0x8000
	dtCalcRect   = 0x0400

	bkTransparent = 1
	psSolid       = 0
	srccopy       = 0x00CC0020
	tmeLeave      = 0x00000002
	gmemMoveable  = 0x0002
	cfUnicodeText = 13

	dwmwaUseImmersiveDarkMode = 20
)

// rgb COLORREF 是 0x00BBGGRR
func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func u16(s string) *uint16 {
	p, 错误 := syscall.UTF16PtrFromString(s)
	if 错误 != nil {
		return nil
	}
	return p
}

func 低位字(v uintptr) int32  { return int32(int16(v & 0xFFFF)) }
func 高位字(v uintptr) int32  { return int32(int16((v >> 16) & 0xFFFF)) }
