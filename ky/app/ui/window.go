//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	秒计数     int
	主窗口     uintptr
	当前布局   *布局信息
	鼠标悬停   int
	实例句柄   uintptr
	手型光标   uintptr
	箭头光标   uintptr
	资源图标   uintptr
)

const (
	mbYesNo        = 0x00000004
	mbIconQuestion = 0x00000020
	mbIconInfo     = 0x00000040
	idYes          = 6
)

// T运行 创建窗口并进入消息循环,阻塞直到窗口关闭
func T运行() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDPIAware.Call()

	界面缩放 = 系统缩放比例()
	if 覆盖 := os.Getenv("FN_SCALE"); 覆盖 != "" {
		if 值, 错误 := strconv.ParseFloat(覆盖, 64); 错误 == nil && 值 > 0.5 && 值 < 4 {
			界面缩放 = 值
		}
	}
	初始化度量()
	初始化字体()

	//自检模式:离屏渲染一帧后直接返回,不创建窗口
	if 路径 := os.Getenv("FN_RENDER"); 路径 != "" {
		if os.Getenv("FN_DEMO") != "" {
			T注入示例()
		}
		T渲染PNG(缩放值(1264), 缩放值(781), 路径)
		return
	}

	实例, _, _ := procGetModuleHandleW.Call(0)
	实例句柄 = 实例
	资源图标, _, _ = procLoadIconW.Call(实例, 1)
	if 资源图标 == 0 {
		资源图标, _, _ = procLoadIconW.Call(0, idiApplication)
	}
	箭头光标, _, _ = procLoadCursorW.Call(0, idcArrow)
	手型光标, _, _ = procLoadCursorW.Call(0, idcHand)

	类名 := u16("FeiNiaoConsoleWindow")
	标题 := u16("飞鸟快验 · 控制台")

	wc := wndClassEx{
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   syscall.NewCallback(窗口过程),
		HInstance:     实例,
		HIcon:         资源图标,
		HCursor:       箭头光标,
		LpszClassName: 类名,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	屏宽, _, _ := procGetSystemMetrics.Call(0)
	屏高, _, _ := procGetSystemMetrics.Call(1)
	宽, 高 := 缩放值(1280), 缩放值(820)
	if int32(屏宽) < 宽+80 {
		宽 = int32(屏宽) - 80
	}
	if int32(屏高) < 高+100 {
		高 = int32(屏高) - 100
	}
	if 宽 < 缩放值(900) {
		宽 = 缩放值(900)
	}
	if 高 < 缩放值(560) {
		高 = 缩放值(560)
	}
	x := (int32(屏宽) - 宽) / 2
	y := (int32(屏高) - 高) / 2

	句柄, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(类名)),
		uintptr(unsafe.Pointer(标题)),
		wsOverlappedWindow|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(宽), uintptr(高),
		0, 0, 实例, 0)
	if 句柄 == 0 {
		弹框("窗口创建失败，服务将继续在后台运行，可用浏览器访问管理后台。", "飞鸟快验", mbIconInfo)
		select {} //窗口没了也不让进程退出,保证服务可用
	}
	主窗口 = 句柄

	//深色标题栏,与界面配色统一
	深色 := int32(1)
	procDwmSetWindowAttribute.Call(句柄, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&深色)), 4)

	procShowWindow.Call(句柄, swShow)
	procUpdateWindow.Call(句柄)
	procSetForegroundWindow.Call(句柄)

	procSetTimer.Call(句柄, 1, 220, 0)

	var 消息 wMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&消息)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&消息)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&消息)))
	}
}

func 窗口过程(hwnd uintptr, 消息 uint32, wParam, lParam uintptr) uintptr {
	switch 消息 {
	case wmPaint:
		绘制(hwnd)
		return 0

	case wmEraseBkgnd:
		return 1 //自己绘制背景,避免闪烁

	case wmSize:
		var 客户区 wRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&客户区)))
		当前布局 = 计算布局(客户区.Right, 客户区.Bottom)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmTimer:
		if wParam == 1 {
			if 批 := 取新行(); len(批) > 0 {
				procInvalidateRect.Call(hwnd, 0, 0)
			} else {
				//无新日志时只按秒刷新运行时长,避免空转重绘
				秒计数++
				if 秒计数%5 == 0 {
					procInvalidateRect.Call(hwnd, 0, 0)
				}
			}
		}
		return 0

	case wmMouseMove:
		x, y := 低位字(lParam), 高位字(lParam)
		更新悬停(hwnd, x, y)
		var tme trackMouseEvent
		tme.CbSize = uint32(unsafe.Sizeof(tme))
		tme.DwFlags = tmeLeave
		tme.HwndTrack = hwnd
		procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
		return 0

	case wmMouseLeave:
		if 鼠标悬停 != 0 {
			鼠标悬停 = 0
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmSetCursor:
		if 鼠标悬停 != 0 && 手型光标 != 0 {
			procSetCursor.Call(手型光标)
			return 1
		}

	case wmLButtonUp:
		if 当前布局 != nil {
			点击(低位字(lParam), 高位字(lParam))
		}
		return 0

	case wmMouseWheel:
		delta := 高位字(wParam)
		滚动(delta)
		return 0

	case wmClose:
		if 弹框("关闭窗口将停止快验服务，确定要退出吗？", "飞鸟快验 · 控制台", mbYesNo|mbIconQuestion) == idYes {
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmDestroy:
		procKillTimer.Call(hwnd, 1)
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(消息), wParam, lParam)
	return r
}

func 更新悬停(hwnd uintptr, x, y int32) {
	新悬停 := 0
	if 当前布局 != nil {
		for _, b := range 当前布局.按钮 {
			if x >= b.矩形.Left && x < b.矩形.Right && y >= b.矩形.Top && y < b.矩形.Bottom {
				新悬停 = b.ID
				break
			}
		}
	}
	if 新悬停 != 鼠标悬停 {
		鼠标悬停 = 新悬停
		procInvalidateRect.Call(hwnd, 0, 0)
	}
}

func 滚动(delta int32) {
	if 当前布局 == nil {
		return
	}
	列表 := 快照()
	可视 := 当前布局.可视行
	最大顶 := len(列表) - 可视
	if 最大顶 < 0 {
		最大顶 = 0
	}

	if delta > 0 {
		顶行 -= 3
	} else {
		顶行 += 3
	}

	if 顶行 <= 0 {
		顶行 = 0
	}
	if 顶行 >= 最大顶 {
		顶行 = 最大顶
		自动跟随 = true
	} else {
		自动跟随 = false
	}
	procInvalidateRect.Call(主窗口, 0, 0)
}

func 点击(x, y int32) {
	for _, b := range 当前布局.按钮 {
		if x >= b.矩形.Left && x < b.矩形.Right && y >= b.矩形.Top && y < b.矩形.Bottom {
			执行(b.ID)
			return
		}
	}
}

func 执行(id int) {
	switch id {
	case 钮管理后台:
		打开网址("http://127.0.0.1:" + 格式化("%d", 端口号) + "/Admin/")
	case 钮代理后台:
		打开网址("http://127.0.0.1:" + 格式化("%d", 端口号) + "/Agent/")
	case 钮打开目录:
		打开目录()
	case 钮复制日志:
		复制全部()
	case 钮暂停:
		暂停接收 = !暂停接收
	case 钮清空:
		清空()
	case 钮隐藏静态:
		隐藏静态 = !隐藏静态
		重建视图()
		顶行 = len(快照()) - 当前布局.可视行
		if 顶行 < 0 {
			顶行 = 0
		}
	case 钮自动滚动:
		自动跟随 = !自动跟随
		if 自动跟随 {
			列表 := 快照()
			顶行 = len(列表) - 当前布局.可视行
			if 顶行 < 0 {
				顶行 = 0
			}
		}
	}
	procInvalidateRect.Call(主窗口, 0, 0)
}

func 打开网址(地址 string) {
	操作 := u16("open")
	目标 := u16(地址)
	if 操作 == nil || 目标 == nil {
		return
	}
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(操作)), uintptr(unsafe.Pointer(目标)), 0, 0, swShow)
}

func 打开目录() {
	程序, 错误 := os.Executable()
	if 错误 != nil {
		return
	}
	打开网址(filepath.Dir(程序))
}

func 复制全部() {
	列表 := 快照()
	var 构造 strings.Builder
	for _, 行 := range 列表 {
		if 行.时间 != "" {
			构造.WriteString(行.时间)
			构造.WriteString("  ")
		}
		构造.WriteString(行.正文)
		构造.WriteString("\r\n")
	}

	内容, 错误 := syscall.UTF16FromString(构造.String())
	if 错误 != nil || len(内容) == 0 {
		return
	}
	字节数 := uintptr(len(内容) * 2)

	if r, _, _ := procOpenClipboard.Call(主窗口); r == 0 {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	句柄, _, _ := procGlobalAlloc.Call(gmemMoveable, 字节数)
	if 句柄 == 0 {
		return
	}
	指针, _, _ := procGlobalLock.Call(句柄)
	if 指针 == 0 {
		return
	}
	procRtlMoveMemory.Call(指针, uintptr(unsafe.Pointer(&内容[0])), 字节数)
	procGlobalUnlock.Call(句柄)
	procSetClipboardData.Call(cfUnicodeText, 句柄)
}

func 弹框(内容, 标题 string, 样式 uintptr) uintptr {
	内容指针 := u16(内容)
	标题指针 := u16(标题)
	if 内容指针 == nil || 标题指针 == nil {
		return 0
	}
	r, _, _ := procMessageBoxW.Call(主窗口, uintptr(unsafe.Pointer(内容指针)), uintptr(unsafe.Pointer(标题指针)), 样式)
	return r
}
