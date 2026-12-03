//go:build windows

package ui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"unsafe"
)

// 字体句柄
var (
	字标题 uintptr
	字界面 uintptr
	字小号 uintptr
	字日志 uintptr
)

// 度量 随系统 DPI 等比缩放,高分屏下不会显得过小
var (
	行高       int32 = 21
	顶栏高     int32 = 56
	工具条高   int32 = 48
	状态栏高   int32 = 34
	日志左边距 int32 = 14
	时间列宽   int32 = 72
	日志内距   int32 = 6
)

// 界面缩放 依据系统 DPI,由 T运行 或自检模式设置
var 界面缩放 = 1.0

func 缩放值(v int32) int32 {
	结果 := int32(float64(v)*界面缩放 + 0.5)
	if 结果 < 1 {
		结果 = 1
	}
	return 结果
}

// 系统缩放比例 依据屏幕 DPI,96 为 100%
func 系统缩放比例() float64 {
	dc, _, _ := procGetDC.Call(0)
	if dc == 0 {
		return 1
	}
	defer procReleaseDC.Call(0, dc)

	dpi, _, _ := procGetDeviceCaps.Call(dc, 88) //LOGPIXELSX
	值 := int32(dpi)
	if 值 < 96 {
		return 1
	}
	比例 := float64(值) / 96
	if 比例 > 3 {
		比例 = 3
	}
	return 比例
}

// 初始化度量 按缩放比例算好各区域尺寸
func 初始化度量() {
	行高 = 缩放值(21)
	顶栏高 = 缩放值(56)
	工具条高 = 缩放值(48)
	状态栏高 = 缩放值(34)
	日志左边距 = 缩放值(14)
	时间列宽 = 缩放值(72)
	日志内距 = 缩放值(6)
}

type 按钮 struct {
	ID   int
	文字 string
	矩形 wRect
	主   bool
	开关 bool
	选中 bool
}

type 布局信息 struct {
	宽     int32
	高     int32
	顶栏   wRect
	工具条 wRect
	日志区 wRect
	状态栏 wRect
	按钮   []按钮
	可视行 int
}

const (
	钮管理后台 = iota + 1
	钮代理后台
	钮打开目录
	钮复制日志
	钮暂停
	钮清空
	钮自动滚动
	钮隐藏静态
)

func 格式化(格式 string, 参数 ...interface{}) string { return fmt.Sprintf(格式, 参数...) }

func 创建字体(高 int32, 粗 int32, 名 string) uintptr {
	指针 := u16(名)
	if 指针 == nil {
		return 0
	}
	句柄, _, _ := procCreateFontW.Call(
		uintptr(高), 0, 0, 0, uintptr(粗), 0, 0, 0,
		1,  //DEFAULT_CHARSET
		0, 0, 5, //CLEARTYPE_QUALITY
		0, uintptr(unsafe.Pointer(指针)))
	return 句柄
}

func 初始化字体() {
	if 字标题 != 0 {
		return
	}
	字标题 = 创建字体(-缩放值(16), 600, "Microsoft YaHei UI")
	字界面 = 创建字体(-缩放值(13), 400, "Microsoft YaHei UI")
	字小号 = 创建字体(-缩放值(12), 400, "Microsoft YaHei UI")
	字日志 = 创建字体(-缩放值(13), 400, "Consolas")
}

func 填充(hdc uintptr, x, y, w, h int32, 色 uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	画刷, _, _ := procCreateSolidBrush.Call(uintptr(色))
	if 画刷 == 0 {
		return
	}
	r := wRect{x, y, x + w, y + h}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), 画刷)
	procDeleteObject.Call(画刷)
}

func 圆角块(hdc uintptr, x, y, w, h, 半径 int32, 底色, 边色 uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	画刷, _, _ := procCreateSolidBrush.Call(uintptr(底色))
	画笔, _, _ := procCreatePen.Call(psSolid, 1, uintptr(边色))
	if 画刷 == 0 || 画笔 == 0 {
		return
	}
	旧刷, _, _ := procSelectObject.Call(hdc, 画刷)
	旧笔, _, _ := procSelectObject.Call(hdc, 画笔)
	procRoundRect.Call(hdc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h), uintptr(半径*2), uintptr(半径*2))
	procSelectObject.Call(hdc, 旧刷)
	procSelectObject.Call(hdc, 旧笔)
	procDeleteObject.Call(画刷)
	procDeleteObject.Call(画笔)
}

func 圆点(hdc uintptr, 中心x, 中心y, 半径 int32, 色 uint32) {
	画刷, _, _ := procCreateSolidBrush.Call(uintptr(色))
	画笔, _, _ := procCreatePen.Call(psSolid, 1, uintptr(色))
	if 画刷 == 0 || 画笔 == 0 {
		return
	}
	旧刷, _, _ := procSelectObject.Call(hdc, 画刷)
	旧笔, _, _ := procSelectObject.Call(hdc, 画笔)
	procEllipse.Call(hdc, uintptr(中心x-半径), uintptr(中心y-半径), uintptr(中心x+半径), uintptr(中心y+半径))
	procSelectObject.Call(hdc, 旧刷)
	procSelectObject.Call(hdc, 旧笔)
	procDeleteObject.Call(画刷)
	procDeleteObject.Call(画笔)
}

func 文本(hdc uintptr, 内容 string, x, y, w, h int32, 字体 uintptr, 色 uint32, 格式 uint32) {
	指针 := u16(内容)
	if 指针 == nil {
		return
	}
	procSelectObject.Call(hdc, 字体)
	procSetTextColor.Call(hdc, uintptr(色))
	procSetBkMode.Call(hdc, bkTransparent)
	r := wRect{x, y, x + w, y + h}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(指针)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(格式))
}

func 文本宽(hdc uintptr, 内容 string, 字体 uintptr) int32 {
	if 内容 == "" {
		return 0
	}
	指针 := u16(内容)
	if 指针 == nil {
		return 0
	}
	procSelectObject.Call(hdc, 字体)
	r := wRect{}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(指针)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtCalcRect|dtSingleLine|dtNoPrefix)
	return r.Right
}

// 计算布局 依据客户区尺寸重新排布
func 计算布局(宽, 高 int32) *布局信息 {
	布 := &布局信息{宽: 宽, 高: 高}
	布.顶栏 = wRect{0, 0, 宽, 顶栏高}
	布.工具条 = wRect{0, 顶栏高, 宽, 顶栏高 + 工具条高}
	布.状态栏 = wRect{0, 高 - 状态栏高, 宽, 高}
	布.日志区 = wRect{0, 顶栏高 + 工具条高, 宽, 高 - 状态栏高}

	按钮高 := 缩放值(30)
	按钮y := 顶栏高 + (工具条高-按钮高)/2
	x := 缩放值(14)
	for _, b := range []struct {
		id   int
		文字 string
		宽   int32
		主   bool
	}{
		{钮管理后台, "管理后台", 缩放值(92), true},
		{钮代理后台, "代理后台", 缩放值(92), false},
		{钮打开目录, "打开目录", 缩放值(92), false},
		{钮复制日志, "复制日志", 缩放值(92), false},
	} {
		布.按钮 = append(布.按钮, 按钮{ID: b.id, 文字: b.文字, 矩形: wRect{x, 按钮y, x + b.宽, 按钮y + 按钮高}, 主: b.主})
		x += b.宽 + 缩放值(8)
	}

	//右侧:自动滚动 / 隐藏静态资源 / 清空 / 暂停
	右x := 宽 - 缩放值(14)
	for _, b := range []struct {
		id   int
		文字 string
		宽   int32
		开关 bool
	}{
		{钮自动滚动, "自动滚动", 缩放值(88), true},
		{钮隐藏静态, "隐藏静态资源", 缩放值(122), true},
		{钮清空, "清空", 缩放值(60), false},
		{钮暂停, "暂停", 缩放值(60), false},
	} {
		选中 := 自动跟随
		if b.id == 钮隐藏静态 {
			选中 = 隐藏静态
		}
		右x -= b.宽
		布.按钮 = append(布.按钮, 按钮{ID: b.id, 文字: b.文字, 矩形: wRect{右x, 按钮y, 右x + b.宽, 按钮y + 按钮高}, 开关: b.开关, 选中: 选中})
		右x -= 缩放值(8)
	}

	可视 := (布.日志区.Bottom - 布.日志区.Top - 日志内距*2) / 行高
	if 可视 < 1 {
		可视 = 1
	}
	布.可视行 = int(可视)
	return 布
}

// 绘制 整个界面
func 绘制(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var 客户区 wRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&客户区)))
	宽, 高 := 客户区.Right, 客户区.Bottom
	if 宽 <= 0 || 高 <= 0 {
		return
	}

	内存dc, _, _ := procCreateCompatibleDC.Call(hdc)
	位图, _, _ := procCreateCompatibleBitmap.Call(hdc, uintptr(宽), uintptr(高))
	if 内存dc == 0 || 位图 == 0 {
		return
	}
	旧位图, _, _ := procSelectObject.Call(内存dc, 位图)

	布 := 计算布局(宽, 高)
	当前布局 = 布
	渲染界面(内存dc, 布)

	procBitBlt.Call(hdc, 0, 0, uintptr(宽), uintptr(高), 内存dc, 0, 0, srccopy)
	procSelectObject.Call(内存dc, 旧位图)
	procDeleteObject.Call(位图)
	procDeleteDC.Call(内存dc)
}

// 渲染界面 把整个界面画到指定 DC
func 渲染界面(hdc uintptr, 布 *布局信息) {
	填充(hdc, 0, 0, 布.宽, 布.高, 色背景)
	画顶栏(hdc, 布)
	画工具条(hdc, 布)
	画日志(hdc, 布)
	画状态栏(hdc, 布)
}

// T渲染PNG 离屏渲染一帧并保存为 PNG,用于界面自检,不依赖窗口与桌面会话
func T渲染PNG(宽, 高 int32, 路径 string) {
	屏幕dc, _, _ := procGetDC.Call(0)
	if 屏幕dc == 0 {
		fmt.Printf("[自检] GetDC 失败\n")
		return
	}
	defer procReleaseDC.Call(0, 屏幕dc)

	内存dc, _, _ := procCreateCompatibleDC.Call(屏幕dc)
	if 内存dc == 0 {
		fmt.Printf("[自检] CreateCompatibleDC 失败\n")
		return
	}
	defer procDeleteDC.Call(内存dc)

	信息 := 位图信息{
		Size:     uint32(unsafe.Sizeof(位图信息{})),
		Width:    宽,
		Height:   -高, //负高度表示自上而下存储
		Planes:   1,
		BitCount: 32,
	}
	var 像素 unsafe.Pointer
	位图, _, _ := procCreateDIBSection.Call(内存dc, uintptr(unsafe.Pointer(&信息)), 0,
		uintptr(unsafe.Pointer(&像素)), 0, 0)
	if 位图 == 0 || 像素 == nil {
		fmt.Printf("[自检] CreateDIBSection 失败 位图=%v 像素=%v 宽=%d 高=%d\n", 位图, 像素, 宽, 高)
		return
	}
	defer procDeleteObject.Call(位图)

	旧位图, _, _ := procSelectObject.Call(内存dc, 位图)

	布 := 计算布局(宽, 高)
	当前布局 = 布
	渲染界面(内存dc, 布)

	procSelectObject.Call(内存dc, 旧位图)

	字节 := unsafe.Slice((*byte)(像素), int(宽)*int(高)*4)
	图 := image.NewRGBA(image.Rect(0, 0, int(宽), int(高)))
	for i := 0; i < int(宽)*int(高); i++ {
		图.Pix[i*4+0] = 字节[i*4+2]
		图.Pix[i*4+1] = 字节[i*4+1]
		图.Pix[i*4+2] = 字节[i*4+0]
		图.Pix[i*4+3] = 255
	}

	文件, 错误 := os.Create(路径)
	if 错误 != nil {
		fmt.Printf("[自检] 创建文件失败:%v\n", 错误)
		return
	}
	defer 文件.Close()
	if 错误 := png.Encode(文件, 图); 错误 != nil {
		fmt.Printf("[自检] 写PNG失败:%v\n", 错误)
		return
	}
	fmt.Printf("[自检] 已生成 %s (%dx%d)\n", 路径, 宽, 高)
}

// 位图信息 对应 BITMAPINFOHEADER
type 位图信息 struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func 画顶栏(hdc uintptr, 布 *布局信息) {
	填充(hdc, 0, 0, 布.宽, 顶栏高, 色面板)
	填充(hdc, 0, 顶栏高-1, 布.宽, 1, 色分隔)

	中心y := 顶栏高 / 2
	圆点(hdc, 缩放值(20), 中心y, 缩放值(4), 色绿)

	x := 缩放值(34)
	标题 := "飞鸟快验"
	文本(hdc, 标题, x, 0, 200, 顶栏高, 字标题, rgb(0xE6, 0xED, 0xF3), dtLeft|dtVCenter|dtSingleLine)
	x += 文本宽(hdc, 标题, 字标题) + 缩放值(6)
	文本(hdc, "/", x, 0, 缩放值(20), 顶栏高, 字界面, 色分隔, dtLeft|dtVCenter|dtSingleLine)
	x += 缩放值(8)
	文本(hdc, "运行控制台", x, 0, 160, 顶栏高, 字界面, 色次要, dtLeft|dtVCenter|dtSingleLine)

	//右侧状态胶囊,从右往左排列
	type 胶囊 struct {
		文字 string
		色   uint32
		底   uint32
		边   uint32
	}
	数据库色, 数据库底, 数据库边 := 色次要, 色面板亮, 色分隔
	if 数据库状态 == "已连接" {
		数据库色, 数据库底, 数据库边 = rgb(0x7E, 0xE7, 0x87), rgb(0x0C, 0x17, 0x10), rgb(0x1C, 0x3A, 0x24)
	} else if 数据库状态 != "未知" {
		数据库色, 数据库底, 数据库边 = rgb(0xFF, 0x81, 0x77), rgb(0x1A, 0x0F, 0x0E), rgb(0x43, 0x20, 0x1D)
	}

	胶囊列表 := []胶囊{
		{"v" + 版本, 色次要, 色面板亮, 色分隔},
		{格式化(":%d", 端口号), 色次要, 色面板亮, 色分隔},
		{格式化("PID %d", 进程号), 色次要, 色面板亮, 色分隔},
		{"运行 " + 运行时长(), rgb(0x7E, 0xE7, 0x87), rgb(0x0C, 0x17, 0x10), rgb(0x1C, 0x3A, 0x24)},
		{"数据库 " + 数据库状态, 数据库色, 数据库底, 数据库边},
	}

	右 := 布.宽 - 缩放值(16)
	高 := 缩放值(24)
	顶 := (顶栏高 - 高) / 2
	for i := len(胶囊列表) - 1; i >= 0; i-- {
		c := 胶囊列表[i]
		宽 := 文本宽(hdc, c.文字, 字小号) + 缩放值(18)
		右 -= 宽
		圆角块(hdc, 右, 顶, 宽, 高, 缩放值(5), c.底, c.边)
		文本(hdc, c.文字, 右, 顶, 宽, 高, 字小号, c.色, dtCenter|dtVCenter|dtSingleLine)
		右 -= 缩放值(6)
	}
}

func 画工具条(hdc uintptr, 布 *布局信息) {
	填充(hdc, 0, 布.工具条.Top, 布.宽, 工具条高, 色面板)
	填充(hdc, 0, 布.工具条.Bottom-1, 布.宽, 1, 色分隔)

	for _, b := range 布.按钮 {
		焦点 := 鼠标悬停 == b.ID
		底, 边, 字色 := 色面板亮, 色分隔, 色文字

		switch {
		case b.开关:
			if b.选中 {
				底, 边, 字色 = 色蓝深, 色蓝边, rgb(0xCF, 0xE3, 0xFF)
			} else if 焦点 {
				底 = rgb(0x1B, 0x20, 0x29)
			} else {
				底, 边, 字色 = 色面板, 色分隔, 色次要
			}
		case b.主:
			底, 边, 字色 = 色蓝深, 色蓝边, rgb(0xCF, 0xE3, 0xFF)
			if 焦点 {
				底, 边 = rgb(0x1A, 0x3B, 0x6D), rgb(0x2F, 0x6F, 0xC4)
			}
		case 焦点:
			底, 边, 字色 = rgb(0x1B, 0x20, 0x29), rgb(0x2B, 0x32, 0x3D), rgb(0xE6, 0xED, 0xF3)
		}

		if b.ID == 钮暂停 && 暂停接收 {
			底, 边, 字色 = rgb(0x3A, 0x20, 0x18), rgb(0x5C, 0x2F, 0x22), rgb(0xFF, 0xB4, 0xAD)
		}

		圆角块(hdc, b.矩形.Left, b.矩形.Top, b.矩形.Right-b.矩形.Left, b.矩形.Bottom-b.矩形.Top, 缩放值(7), 底, 边)

		内文 := b.文字
		if b.ID == 钮暂停 && 暂停接收 {
			内文 = "继续"
		}
		格式 := uint32(dtCenter | dtVCenter | dtSingleLine)
		偏移 := int32(0)
		if b.开关 {
			//复选块 + 文字整体居中
			框 := 缩放值(13)
			文宽 := 文本宽(hdc, 内文, 字界面)
			总宽 := 框 + 缩放值(6) + 文宽
			起 := b.矩形.Left + (b.矩形.Right-b.矩形.Left-总宽)/2
			y := b.矩形.Top + (b.矩形.Bottom-b.矩形.Top-框)/2
			if b.选中 {
				圆角块(hdc, 起, y, 框, 框, 缩放值(3), 色蓝色, 色蓝色)
				文本(hdc, "✓", 起, y, 框, 框, 字小号, rgb(0xFF, 0xFF, 0xFF), dtCenter|dtVCenter|dtSingleLine)
			} else {
				圆角块(hdc, 起, y, 框, 框, 缩放值(3), rgb(0x0D, 0x10, 0x15), rgb(0x30, 0x36, 0x3D))
			}
			文本(hdc, 内文, 起+框+缩放值(6), b.矩形.Top, 文宽+缩放值(2), b.矩形.Bottom-b.矩形.Top, 字界面, 字色, dtLeft|dtVCenter|dtSingleLine)
			continue
		}
		文本(hdc, 内文, b.矩形.Left+偏移, b.矩形.Top, b.矩形.Right-b.矩形.Left, b.矩形.Bottom-b.矩形.Top, 字界面, 字色, 格式)
	}
}

func 画日志(hdc uintptr, 布 *布局信息) {
	区域 := 布.日志区
	填充(hdc, 区域.Left, 区域.Top, 布.宽, 区域.Bottom-区域.Top, 色背景)

	已保存, _, _ := procSaveDC.Call(hdc)
	procIntersectClipRect.Call(hdc, uintptr(区域.Left), uintptr(区域.Top), uintptr(区域.Right), uintptr(区域.Bottom))
	defer procRestoreDC.Call(hdc, 已保存)

	列表 := 快照()
	总 := len(列表)
	可视 := 布.可视行
	if 可视 < 1 {
		可视 = 1
	}

	最大顶 := 总 - 可视
	if 最大顶 < 0 {
		最大顶 = 0
	}
	if 自动跟随 {
		顶行 = 最大顶
	}
	if 顶行 > 最大顶 {
		顶行 = 最大顶
	}
	if 顶行 < 0 {
		顶行 = 0
	}

	if 总 == 0 {
		文本(hdc, "等待日志输出…", 区域.Left, 区域.Top, 布.宽, 区域.Bottom-区域.Top, 字界面, rgb(0x3B, 0x44, 0x53), dtCenter|dtVCenter|dtSingleLine)
		return
	}

	y := 区域.Top + 日志内距
	右界 := 布.宽 - 缩放值(22)
	for i := 顶行; i < 总; i++ {
		if y+行高 > 区域.Bottom-日志内距 {
			break
		}
		行 := 列表[i]
		if 行.级别 == 级警告 || 行.级别 == 级错误 {
			填充(hdc, 缩放值(6), y+缩放值(4), 缩放值(2), 行高-缩放值(8), 级别色(行.级别))
		}

		if 行.正文 == "" && 行.时间 == "" {
			y += 行高
			continue
		}
		文本x := 日志左边距
		if 行.时间 != "" {
			文本(hdc, 行.时间, 日志左边距, y, 时间列宽, 行高, 字日志, 色时间戳, dtLeft|dtVCenter|dtSingleLine)
			文本x = 日志左边距 + 时间列宽 + 缩放值(6)
		}
		文本(hdc, 行.正文, 文本x, y, 右界-文本x, 行高, 字日志, 级别色(行.级别),
			dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis|dtNoPrefix)
		y += 行高
	}

	//滚动条
	if 总 > 可视 {
		轨道x := 布.宽 - 缩放值(10)
		轨道高 := 区域.Bottom - 区域.Top - 日志内距*2
		填充(hdc, 轨道x, 区域.Top+日志内距, 缩放值(4), 轨道高, rgb(0x16, 0x1A, 0x21))

		滑块高 := 轨道高 * int32(可视) / int32(总)
		if 滑块高 < 缩放值(28) {
			滑块高 = 缩放值(28)
		}
		范围 := 轨道高 - 滑块高
		位置 := int32(0)
		if 最大顶 > 0 {
			位置 = 范围 * int32(顶行) / int32(最大顶)
		}
		填充(hdc, 轨道x, 区域.Top+日志内距+位置, 缩放值(4), 滑块高, rgb(0x3B, 0x44, 0x53))
	}
}

func 画状态栏(hdc uintptr, 布 *布局信息) {
	填充(hdc, 0, 布.状态栏.Top, 布.宽, 状态栏高, 色面板)
	填充(hdc, 0, 布.状态栏.Top, 布.宽, 1, 色分隔)

	中心y := 布.状态栏.Top + 状态栏高/2
	圆点(hdc, 缩放值(18), 中心y, 缩放值(3), 色绿)

	计数 := 格式化("%d 行", 行数())
	文本(hdc, 计数, 缩放值(28), 布.状态栏.Top, 缩放值(160), 状态栏高, 字小号, 色次要, dtLeft|dtVCenter|dtSingleLine)
	提示x := 缩放值(28) + 文本宽(hdc, 计数, 字小号) + 缩放值(16)

	提示 := "已接收全部服务输出 · 关闭窗口将停止服务"
	if 数 := 隐藏数(); 数 > 0 {
		提示 = 格式化("已隐藏 %d 条静态资源请求(日志文件仍完整记录) · 关闭窗口将停止服务", 数)
	}
	文本(hdc, 提示, 提示x, 布.状态栏.Top, 620, 状态栏高, 字小号, rgb(0x5C, 0x67, 0x76), dtLeft|dtVCenter|dtSingleLine)

	右侧 := "自动跟随中"
	if !自动跟随 {
		右侧 = "已暂停跟随，滚到底部恢复"
	}
	if 暂停接收 {
		右侧 = "已暂停接收日志"
	}
	宽 := 文本宽(hdc, 右侧, 字小号) + 缩放值(8)
	文本(hdc, 右侧, 布.宽-缩放值(16)-宽, 布.状态栏.Top, 宽, 状态栏高, 字小号, 色次要, dtRight|dtVCenter|dtSingleLine)
}


