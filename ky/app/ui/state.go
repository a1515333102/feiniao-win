//go:build windows

package ui

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

// 颜色主题
var (
	色背景   = rgb(0x0B, 0x0D, 0x11)
	色面板   = rgb(0x11, 0x14, 0x1A)
	色面板亮 = rgb(0x15, 0x19, 0x22)
	色分隔   = rgb(0x1E, 0x23, 0x2C)
	色文字   = rgb(0xC9, 0xD1, 0xD9)
	色次要   = rgb(0x6B, 0x76, 0x84)
	色蓝色   = rgb(0x2F, 0x81, 0xF7)
	色蓝深   = rgb(0x16, 0x30, 0x5A)
	色蓝边   = rgb(0x1F, 0x4D, 0x8F)
	色绿     = rgb(0x3F, 0xB9, 0x50)
	色黄     = rgb(0xD2, 0x99, 0x22)
	色红     = rgb(0xF8, 0x51, 0x49)

	色日志普通 = rgb(0xA9, 0xB4, 0xC2)
	色日志系统 = rgb(0x74, 0xCB, 0x8C)
	色日志请求 = rgb(0x7C, 0x88, 0x99)
	色日志警告 = rgb(0xE3, 0xB3, 0x41)
	色日志错误 = rgb(0xFF, 0x9D, 0x94)
	色时间戳  = rgb(0x4D, 0x57, 0x66)
	色日志收发 = rgb(0x63, 0xB0, 0xC0)
)

const 日志上限 = 5000

// 日志级别
const (
	级普通 = iota
	级系统
	级请求
	级警告
	级错误
	级收发
)

type 日志项 struct {
	时间 string
	正文 string
	级别 int
	静态 bool //是否为静态资源请求(.js/.css/图片等)
}

var (
	mu       sync.Mutex
	行列表   []日志项
	待加入   []日志项
	版本     = "unknown"
	端口号   = 0
	进程号   = 0
	启动时刻 = time.Now()
	数据库状态 = "未知"

	//界面交互状态
	顶行     int
	自动跟随 = true
	暂停接收 = false

	//静态资源过滤:开启后 js/css/图片等请求不进入界面,但日志文件仍完整记录
	隐藏静态 = true
	已隐藏   int

	//视图列表 按当前过滤条件从 行列表 派生,绘制与滚动都基于它
	视图列表 []日志项
)

var (
	时间前缀 = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2}\s*[-–]?\s*)?(\d{2}:\d{2}:\d{2})\s*`)
	转义序列 = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
)

// T设置状态 由主程序在启动服务前调用
func T设置状态(v string, 端口 int, pid int, 数据库 string) {
	版本 = v
	端口号 = 端口
	进程号 = pid
	数据库状态 = 数据库
	启动时刻 = time.Now()
}

// 静态后缀 命中这些扩展名的请求属于静态资源
var 静态后缀 = []string{
	".js", ".mjs", ".css", ".map",
	".png", ".jpg", ".jpeg", ".gif", ".ico", ".svg", ".bmp", ".webp",
	".woff", ".woff2", ".ttf", ".eot", ".otf",
}

// 是静态请求 判断一行访问日志是否在取静态资源
func 是静态请求(原文 string) bool {
	文本 := 转义序列.ReplaceAllString(原文, "")
	if !strings.Contains(文本, "[GIN] ") {
		return false
	}

	起 := strings.Index(文本, "\"")
	if 起 < 0 {
		return false
	}
	剩余 := 文本[起+1:]
	止 := strings.Index(剩余, "\"")
	if 止 < 0 {
		return false
	}

	路径 := 剩余[:止]
	if i := strings.IndexByte(路径, '?'); i >= 0 {
		路径 = 路径[:i]
	}
	路径 = strings.ToLower(路径)

	for _, 后缀 := range 静态后缀 {
		if strings.HasSuffix(路径, 后缀) {
			return true
		}
	}
	return false
}

// 解析行 拆分时间戳并判定级别
func 解析行(原文 string) 日志项 {
	文本 := 转义序列.ReplaceAllString(原文, "")
	项 := 日志项{正文: 文本, 级别: 判级(文本)}

	前缀 := ""
	剩余 := 文本
	if strings.HasPrefix(剩余, "[GIN] ") {
		前缀 = "[GIN] "
		剩余 = 剩余[6:]
	}
	if m := 时间前缀.FindStringSubmatch(剩余); m != nil {
		项.时间 = m[2]
		正文 := strings.TrimSpace(剩余[len(m[0]):])
		if 前缀 != "" {
			正文 = 前缀 + 正文
		}
		项.正文 = 正文
	}
	return 项
}

func 判级(行 string) int {
	if strings.Contains(行, "[收发]") {
		if strings.Contains(行, "返回 5") {
			return 级错误
		}
		if strings.Contains(行, "返回 4") {
			return 级警告
		}
		return 级收发
	}
	if strings.Contains(行, "[GIN]") {
		if 含状态码(行, '5') {
			return 级错误
		}
		if 含状态码(行, '4') {
			return 级警告
		}
		return 级请求
	}
	for _, k := range []string{"panic", "fatal", "致命错误", "崩溃", "失败", "错误", "异常", "超时", "拒绝", "error", "Error", "ERROR"} {
		if strings.Contains(行, k) {
			return 级错误
		}
	}
	for _, k := range []string{"警告", "注意", "重试", "延迟", "warn", "WARN"} {
		if strings.Contains(行, k) {
			return 级警告
		}
	}
	for _, k := range []string{"欢迎使用", "当前版本", "后台端口", "运行地址", "已加载", "已刷新", "已连接", "已启动", "监听", "已就绪"} {
		if strings.Contains(行, k) {
			return 级系统
		}
	}
	return 级普通
}

// 含状态码 判断 gin 日志中的 HTTP 状态码首位
func 含状态码(行 string, 首位 byte) bool {
	for i := 0; i+2 < len(行); i++ {
		if 行[i] == '|' {
			j := i + 1
			for j < len(行) && (行[j] == ' ' || 行[j] == '\t') {
				j++
			}
			if j < len(行) && 行[j] == 首位 {
				return true
			}
		}
	}
	return false
}

// T推送 由日志中枢回调,写入待渲染队列,不阻塞调用方
func T推送(行 string) {
	项 := 解析行(行)
	项.静态 = 是静态请求(行)

	mu.Lock()
	待加入 = append(待加入, 项)
	if len(待加入) > 2000 {
		待加入 = 待加入[len(待加入)-2000:]
	}
	mu.Unlock()
}

// 取新行 由界面定时器调用
func 取新行() []日志项 {
	if 暂停接收 {
		return nil
	}
	mu.Lock()
	if len(待加入) == 0 {
		mu.Unlock()
		return nil
	}
	批 := 待加入
	待加入 = nil
	行列表 = append(行列表, 批...)
	if len(行列表) > 日志上限 {
		行列表 = append(行列表[:0], 行列表[len(行列表)-日志上限:]...)
	}

	可见 := make([]日志项, 0, len(批))
	for _, 项 := range 批 {
		if 项.静态 && 隐藏静态 {
			已隐藏++
			continue
		}
		视图列表 = append(视图列表, 项)
		可见 = append(可见, 项)
	}
	if len(视图列表) > 日志上限 {
		视图列表 = append(视图列表[:0], 视图列表[len(视图列表)-日志上限:]...)
	}
	mu.Unlock()
	return 可见
}

// 快照 返回当前可见行的切片引用
func 快照() []日志项 {
	mu.Lock()
	defer mu.Unlock()
	return 视图列表
}

// 清空
func 清空() {
	mu.Lock()
	行列表 = nil
	视图列表 = nil
	待加入 = nil
	已隐藏 = 0
	顶行 = 0
	mu.Unlock()
}

// 行数 当前界面上可见的行数
func 行数() int {
	mu.Lock()
	defer mu.Unlock()
	return len(视图列表)
}

// 隐藏数 本次运行已过滤掉的静态资源请求条数
func 隐藏数() int {
	mu.Lock()
	defer mu.Unlock()
	return 已隐藏
}

// 重建视图 切换过滤开关后按新条件重新派生可见行
func 重建视图() {
	mu.Lock()
	defer mu.Unlock()

	视图列表 = 视图列表[:0]
	已隐藏 = 0
	for _, 项 := range 行列表 {
		if 项.静态 && 隐藏静态 {
			已隐藏++
			continue
		}
		视图列表 = append(视图列表, 项)
	}
}

// 级别色
func 级别色(级 int) uint32 {
	switch 级 {
	case 级系统:
		return 色日志系统
	case 级请求:
		return 色日志请求
	case 级警告:
		return 色日志警告
	case 级错误:
		return 色日志错误
	case 级收发:
		return 色日志收发
	default:
		return 色日志普通
	}
}

// 运行时长文本
func 运行时长() string {
	秒 := int(time.Since(启动时刻).Seconds())
	if 秒 < 0 {
		return "--"
	}
	天 := 秒 / 86400
	时 := (秒 % 86400) / 3600
	分 := (秒 % 3600) / 60
	秒2 := 秒 % 60
	if 天 > 0 {
		return 格式化("%d天%d时%d分", 天, 时, 分)
	}
	if 时 > 0 {
		return 格式化("%d时%d分", 时, 分)
	}
	if 分 > 0 {
		return 格式化("%d分%d秒", 分, 秒2)
	}
	return 格式化("%d秒", 秒2)
}


// T注入示例 界面自检时预填若干日志,覆盖各种级别
func T注入示例() {
	示例 := []string{
		"2026/12/03 10:20:01 已刷新定时任务,新任务hash:bc9bde371ba06e58b8cc044f02edf56c",
		"",
		"\t欢迎使用 飞鸟快验后台管理",
		"\t当前版本:v.1.0.551",
		"\t后台端口::18888",
		"\t管理员后台运行地址:http://127.0.0.1:18888/Admin",
		"\t代理后台运行地址:http://127.0.0.1:18888/Agent",
		"文件权限 -rw-rw-rw-",
		"是否有读写文件权限:true",
		"[GIN] 2026/12/03 - 10:20:05 | 200 |     12.0362ms |  101.251.176.94 | POST     \"/Api?AppId=10002\"",
		"[GIN] 2026/12/03 - 10:20:08 | 200 |      4.6969ms |   113.46.194.53 | POST     \"/Api?AppId=10003\"",
		"[GIN] 2026/12/03 - 10:20:12 | 404 |       1.2ms |   127.0.0.1 | GET      \"/Admin/xxx\"",
		"[GIN] 2026/12/03 - 10:20:15 | 500 |      88.3ms |   221.230.169.171 | POST     \"/Api?AppId=10002\"",
		"2026/12/03 10:20:18 数据库连接失败,等待输入数据库信息",
		"2026/12/03 10:20:20 通讯重试:授权服务器响应超时,2 秒后重试(1/3)",
		"2026/12/03 10:20:22 已连接授权服务器,当前连接方式:1",
		"[收发] 请求 POST /Api?AppId=10002  101.251.176.94  10:20:05  68字节",
		"[收发]   请求: {",
		"[收发]      \"Api\": \"UserLogin\",",
		"[收发]      \"User\": \"test001\",",
		"[收发]      \"Password\": \"***\",",
		"[收发]      \"Status\": 10001,",
		"[收发]      \"Time\": 1764728405",
		"[收发]    }",
		"[收发] 返回 200  4.6ms  126字节",
		"[收发]   返回: {\"Time\":1764728405,\"Status\":10001,\"Msg\":\"\",\"Data\":{\"Token\":\"***\",\"VipTime\":0}}",
		"[GIN] 2026/12/03 - 10:20:24 | 200 |            0s |  127.0.0.1 | GET      \"/Admin/assets/index-7f2c.js\"",
		"[GIN] 2026/12/03 - 10:20:25 | 200 |            0s |  127.0.0.1 | GET      \"/Admin/assets/index-7f2c.css\"",
		"[GIN] 2026/12/03 - 10:20:26 | 200 |            0s |  127.0.0.1 | GET      \"/Admin/\"",
	}
	for _, 行 := range 示例 {
		T推送(行)
	}
	取新行()
}
