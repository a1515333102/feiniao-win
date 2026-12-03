package console

import (
	"bufio"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 最大保留 内存中保留的日志行数,超出后丢弃最旧的
const 最大保留 = 6000

// 输出中枢 收集程序全部标准输出,供界面实时展示
type 输出中枢 struct {
	mu    sync.RWMutex
	lines []string
	subs  map[chan string]struct{}
}

// Q中枢 全局日志中枢
var Q中枢 = &输出中枢{subs: make(map[chan string]struct{})}

// 追加 写入一行并广播给所有订阅者。订阅者阻塞时丢弃该行,绝不阻塞业务。
func (h *输出中枢) 追加(行 string) {
	h.mu.Lock()
	h.lines = append(h.lines, 行)
	if len(h.lines) > 最大保留 {
		h.lines = append(h.lines[:0], h.lines[len(h.lines)-最大保留:]...)
	}
	订阅者 := make([]chan string, 0, len(h.subs))
	for c := range h.subs {
		订阅者 = append(订阅者, c)
	}
	h.mu.Unlock()

	for _, c := range 订阅者 {
		select {
		case c <- 行:
		default:
		}
	}
}

// 订阅 返回历史快照与实时通道,调用方用完必须执行取消函数
func (h *输出中枢) 订阅() ([]string, chan string, func()) {
	ch := make(chan string, 512)

	h.mu.Lock()
	历史 := make([]string, len(h.lines))
	copy(历史, h.lines)
	h.subs[ch] = struct{}{}
	h.mu.Unlock()

	return 历史, ch, func() {
		h.mu.Lock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

// 行数 当前内存中保留的日志行数
func (h *输出中枢) 行数() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.lines)
}

var (
	原标准输出 io.Writer = os.Stdout
	输出写端   io.Writer = os.Stdout
	捕获一次   sync.Once

	回调mu   sync.RWMutex
	每行回调 func(string)

	文件mu   sync.Mutex
	日志文件 *os.File
	缓冲写   *bufio.Writer
)

// W输出 返回当前标准输出写端,供 gin 等第三方组件复用,保证日志不被漏掉
func W输出() io.Writer {
	return 输出写端
}

// T设置回调 注册每行日志的处理函数,用于推送到界面
func T设置回调(函数 func(string)) {
	回调mu.Lock()
	每行回调 = 函数
	回调mu.Unlock()
}

// K开始捕获 把标准输出与标准错误重定向到日志中枢。
// 必须在 gin 初始化路由之前调用,使访问日志同样被收集。
func K开始捕获() {
	捕获一次.Do(func() {
		读端, 写端, 错误 := os.Pipe()
		if 错误 != nil {
			return //管道创建失败则退化为原始行为,程序照常运行
		}

		os.Stdout = 写端
		os.Stderr = 写端
		输出写端 = 写端
		//global.GVA_LOG = log.Default(),与标准库默认实例同一个对象,改一次即可
		log.SetOutput(写端)

		go 读取管道(读端)
	})
}

// T初始化日志文件 按天把全部输出落盘,便于事后排查崩溃
func T初始化日志文件(目录 string) {
	if 错误 := os.MkdirAll(目录, 0o755); 错误 != nil {
		return
	}
	路径 := filepath.Join(目录, "运行日志-"+time.Now().Format("20060102")+".log")
	文件, 错误 := os.OpenFile(路径, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if 错误 != nil {
		return
	}

	文件mu.Lock()
	日志文件 = 文件
	缓冲写 = bufio.NewWriterSize(文件, 32*1024)
	文件mu.Unlock()

	_ = 写文件("\r\n========== " + time.Now().Format("2006-01-02 15:04:05") + " 程序启动 ==========")

	go 定期刷新()
}

func 写文件(行 string) error {
	文件mu.Lock()
	defer 文件mu.Unlock()
	if 缓冲写 == nil {
		return nil
	}
	_, 错误 := 缓冲写.WriteString(行 + "\r\n")
	return 错误
}

// 定期刷新 每2秒把缓冲写入磁盘,避免高频日志每次 write 系统调用
func 定期刷新() {
	for range time.Tick(2 * time.Second) {
		T刷新日志()
	}
}

// T刷新日志 立即把缓冲写入磁盘,退出前调用
func T刷新日志() {
	文件mu.Lock()
	if 缓冲写 != nil {
		_ = 缓冲写.Flush()
	}
	文件mu.Unlock()
}

func 读取管道(读端 *os.File) {
	缓冲 := bufio.NewReaderSize(读端, 64*1024)
	for {
		行, 错误 := 缓冲.ReadString('\n')
		if len(行) > 0 {
			分发(行)
		}
		if 错误 != nil {
			return
		}
	}
}

func 分发(行 string) {
	行 = strings.TrimRight(行, "\r\n")

	//回显到原控制台:从命令行启动时仍能看到输出
	if 原标准输出 != nil {
		_, _ = io.WriteString(原标准输出, 行+"\r\n")
	}

	Q中枢.追加(行)
	_ = 写文件(行)

	回调mu.RLock()
	回调 := 每行回调
	回调mu.RUnlock()
	if 回调 != nil {
		回调(行)
	}
}
