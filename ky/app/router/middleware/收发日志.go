package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"server/app/global"
	"server/app/utils"
)

const (
	收发_请求体上限 = 8 * 1024 //超过部分不记录,避免大文件上传拖慢程序
	收发_响应体上限 = 8 * 1024
	收发_折行字数  = 78 //多行模式下按字符折行,避免界面被截断
	收发_缩进上限  = 1600
	收发_单行折宽  = 90 //单行模式下每行最多占的显示宽度,ASCII 算 1 中文算 2,按 900px 窗口留足余量
	收发_单行默认限 = 2000
)

// 收发_静态后缀 静态资源请求不记录收发
var 收发_静态后缀 = []string{
	".js", ".mjs", ".css", ".map",
	".png", ".jpg", ".jpeg", ".gif", ".ico", ".svg", ".bmp", ".webp",
	".woff", ".woff2", ".ttf", ".eot", ".otf",
}

// 收发_敏感字段 口令类字段,开启 "收发脱敏" 后打印成 ***
var 收发_敏感字段 = regexp.MustCompile(`(?i)"([a-z0-9_]*(?:password|passwd|pwd|token|secret|apikey|privatekey|密码|私钥)[a-z0-9_]*)"\s*:\s*"[^"]*"`)

// 收发_脱敏 是否对口令类字段打码。自有服务器默认关闭,配置 "收发脱敏": true 才开启
func 收发_脱敏() bool {
	if global.GVA_Viper == nil {
		return false
	}
	return global.GVA_Viper.GetBool("收发脱敏")
}

// 收发_打码 按开关决定是否替换敏感值
func 收发_打码(内容 string) string {
	if !收发_脱敏() {
		return 内容
	}
	return 收发_敏感字段.ReplaceAllString(内容, `"$1":"***"`)
}

// 收发记录器 包一层响应写入器,把返回内容同时留一份用于打印
type 收发记录器 struct {
	gin.ResponseWriter
	体  bytes.Buffer
	截断 bool
}

func (r *收发记录器) Write(字节 []byte) (int, error) {
	r.留存(字节)
	return r.ResponseWriter.Write(字节)
}

func (r *收发记录器) WriteString(文本 string) (int, error) {
	r.留存([]byte(文本))
	return r.ResponseWriter.WriteString(文本)
}

func (r *收发记录器) 留存(字节 []byte) {
	剩余 := 收发_响应体上限 - r.体.Len()
	if 剩余 <= 0 {
		r.截断 = true
		return
	}
	if len(字节) > 剩余 {
		r.体.Write(字节[:剩余])
		r.截断 = true
		return
	}
	r.体.Write(字节)
}

// S收发日志 打印每个业务请求的入参与返回,直接显示在控制台窗口。
// 配置项 "收发日志": false 可整体关闭。
func S收发日志() gin.HandlerFunc {
	return func(c *gin.Context) {
		if global.GVA_Viper != nil && !global.GVA_Viper.GetBool("收发日志") {
			c.Next()
			return
		}
		if 收发_跳过(c) {
			c.Next()
			return
		}

		开始 := time.Now()

		var 原始请求 []byte
		if c.Request.Body != nil {
			原始请求, _ = io.ReadAll(io.LimitReader(c.Request.Body, 收发_请求体上限+1))
			c.Request.Body = io.NopCloser(bytes.NewReader(原始请求))
		}

		记录 := &收发记录器{ResponseWriter: c.Writer}
		c.Writer = 记录

		c.Next()

		请求 := 收发_取明文请求(c, 原始请求)
		返回 := 收发_取明文响应(c, 记录)

		//整块一次写出,避免并发时多个请求的日志交错
		块 := &bytes.Buffer{}
		写 := func(格式 string, 参数 ...interface{}) { fmt.Fprintf(块, 格式, 参数...) }

		switch 收发_格式() {
		case "多行":
			写("[收发] 请求 %s %s  %s  %s  %d字节\n",
				c.Request.Method, c.Request.URL.RequestURI(), c.ClientIP(),
				开始.Format("15:04:05"), len(原始请求))
			收发_打印体(写, "请求", 请求)

			写("[收发] 返回 %d  %s  %d字节\n", 记录.Status(), time.Since(开始).Round(100*time.Microsecond), 记录.体.Len())
			if 记录.截断 {
				写("[收发]   返回超过 %d 字节,只记录前面部分\n", 收发_响应体上限)
			}
			收发_打印体(写, "返回", 返回)

		case "摘要":
			//只留一行概要,不含报文,高并发时最省版面
			写("[收发] %s %s %s 返回 %d %s %d→%dB\n",
				开始.Format("15:04:05"), c.Request.Method, c.Request.URL.RequestURI(),
				记录.Status(), time.Since(开始).Round(100*time.Microsecond),
				len(原始请求), 记录.体.Len())

		default: //单行:请求概要一行,入参/出参各占一行并自动折行,内容完整不截断
			写("[收发] %s %s %s 返回 %d %s %d→%dB\n",
				开始.Format("15:04:05"), c.Request.Method, c.Request.URL.RequestURI(),
				记录.Status(), time.Since(开始).Round(100*time.Microsecond),
				len(原始请求), 记录.体.Len())
			收发_单行体(写, "入参", 请求)
			收发_单行体(写, "出参", 返回)
		}

		fmt.Print(块.String())
	}
}

// 收发_格式 输出格式: 单行(默认)/多行/摘要,由配置项 "收发日志格式" 决定
func 收发_格式() string {
	if global.GVA_Viper == nil {
		return "单行"
	}
	switch 值 := strings.TrimSpace(global.GVA_Viper.GetString("收发日志格式")); 值 {
	case "多行", "单行", "摘要":
		return 值
	default:
		return "单行"
	}
}

// 收发_单行体 单行模式下输出一段报文:报文压成一行,超过一屏宽度就折到续行,
// 续行同样带 [收发] 前缀,界面里仍属于同一条记录,不会和其他请求串在一起。
// 只有超过 "收发单行字数"(默认 2000,0 表示不限制)才截断并提示全文长度。
func 收发_单行体(写 func(string, ...interface{}), 标签, 内容 string) {
	内容 = 收发_紧凑(内容, 0)
	if 内容 == "" {
		return
	}

	全文 := []rune(内容)
	超限 := false
	if 上限 := 收发_单行总限(); 上限 > 0 && len(全文) > 上限 {
		全文 = 全文[:上限]
		超限 = true
	}

	首行 := true
	for _, 段 := range 收发_按宽折行(string(全文), 收发_单行折宽) {
		if 首行 {
			写("[收发]   %s%s\n", 标签, 段)
			首行 = false
			continue
		}
		写("[收发]      %s\n", 段)
	}
	if 超限 {
		写("[收发]      …(全文%d字符)\n", len([]rune(内容)))
	}
}

// 收发_单行总限 单行模式下每段报文最多展示的字符数,0 表示不限制
func 收发_单行总限() int {
	if global.GVA_Viper == nil {
		return 收发_单行默认限
	}
	if !global.GVA_Viper.IsSet("收发单行字数") {
		return 收发_单行默认限
	}
	switch 值 := global.GVA_Viper.GetInt("收发单行字数"); {
	case 值 == 0:
		return 0
	case 值 < 0:
		return 收发_单行默认限
	default:
		return 值
	}
}

// 收发_按宽折行 按显示宽度切分,ASCII 占 1 格,中文等占 2 格
func 收发_按宽折行(文本 string, 上限 int) []string {
	if 上限 <= 0 {
		return []string{文本}
	}
	var 结果 []string
	var 当前 []rune
	宽 := 0
	for _, 字 := range 文本 {
		字宽 := 1
		if 字 > unicode.MaxASCII {
			字宽 = 2
		}
		if 宽+字宽 > 上限 && len(当前) > 0 {
			结果 = append(结果, string(当前))
			当前 = 当前[:0]
			宽 = 0
		}
		当前 = append(当前, 字)
		宽 += 字宽
	}
	if len(当前) > 0 {
		结果 = append(结果, string(当前))
	}
	if len(结果) == 0 {
		结果 = []string{文本}
	}
	return 结果
}

// 收发_紧凑 把报文压成一行:脱敏、去缩进,超长截断
func 收发_紧凑(内容 string, 上限 int) string {
	内容 = strings.TrimSpace(内容)
	if 内容 == "" {
		return ""
	}
	内容 = 收发_打码(内容)

	if json.Valid([]byte(内容)) {
		var 缓冲 bytes.Buffer
		if 错误 := json.Compact(&缓冲, []byte(内容)); 错误 == nil {
			内容 = 缓冲.String()
		}
	}
	内容 = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(内容)
	for strings.Contains(内容, "  ") {
		内容 = strings.ReplaceAll(内容, "  ", " ")
	}
	内容 = strings.TrimSpace(内容)

	if 上限 > 0 {
		符号 := []rune(内容)
		if len(符号) > 上限 {
			内容 = string(符号[:上限]) + "…"
		}
	}
	return 内容
}

// 收发_跳过 过滤掉无需记录的请求:静态资源、页面浏览、WebSocket 升级
func 收发_跳过(c *gin.Context) bool {
	if c.Request == nil {
		return true
	}
	if strings.EqualFold(c.Request.Header.Get("Upgrade"), "websocket") {
		return true
	}

	路径 := strings.ToLower(c.Request.URL.Path)
	for _, 后缀 := range 收发_静态后缀 {
		if strings.HasSuffix(路径, 后缀) {
			return true
		}
	}

	//GET 不记页面浏览,但 /Api 上的 GET 仍然记录
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return !strings.HasPrefix(路径, "/api")
	}
	return false
}

// 收发_取明文请求 优先用解密后的明文,加密接口失败时退回原始报文
func 收发_取明文请求(c *gin.Context, 原始 []byte) string {
	if ctx := utils.Q取上下文(c); ctx != nil && ctx.Q请求明文 != nil && !ctx.Q请求明文.IsNil() {
		return ctx.Q请求明文.String()
	}
	if len(原始) == 0 {
		return ""
	}
	if 收发_像密文(原始) {
		return fmt.Sprintf("<加密报文 %d 字节,明文未取到>", len(原始))
	}
	if len(原始) > 收发_请求体上限 {
		return string(原始[:收发_请求体上限]) + "\n<超过上限,已截断>"
	}
	return string(原始)
}

// 收发_取明文响应 优先用加密前的明文,否则用实际写出的响应体
func 收发_取明文响应(c *gin.Context, 记录 *收发记录器) string {
	if ctx := utils.Q取上下文(c); ctx != nil && ctx.X响应明文 != nil && !ctx.X响应明文.IsNil() {
		return ctx.X响应明文.String()
	}
	return 记录.体.String()
}

// 收发_像密文 加密包形如 {"a":"长base64...","b":"签名"}
func 收发_像密文(字节 []byte) bool {
	var 结构 struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	if 错误 := json.Unmarshal(字节, &结构); 错误 != nil {
		return false
	}
	return len(结构.A) > 64
}

// 收发_打印体 脱敏、必要时缩进,再按长度折行输出
func 收发_打印体(写 func(string, ...interface{}), 标签, 内容 string) {
	内容 = strings.TrimRight(内容, "\r\n")
	if 内容 == "" {
		写("[收发]   %s: (空)\n", 标签)
		return
	}

	内容 = 收发_打码(内容)

	if len(内容) <= 收发_缩进上限 && json.Valid([]byte(内容)) {
		var 缓冲 bytes.Buffer
		if 错误 := json.Indent(&缓冲, []byte(内容), "", "  "); 错误 == nil {
			内容 = 缓冲.String()
		}
	}

	首行 := true
	for _, 段 := range strings.Split(内容, "\n") {
		段 = strings.TrimRight(段, " \t")
		if strings.TrimSpace(段) == "" {
			continue
		}
		for _, 折 := range 收发_折行(段) {
			if 首行 {
				写("[收发]   %s: %s\n", 标签, 折)
				首行 = false
				continue
			}
			写("[收发]      %s\n", 折)
		}
	}
	if 首行 {
		写("[收发]   %s: (空)\n", 标签)
	}
}

// 收发_折行 按显示宽度折行,中文按两格计算
func 收发_折行(段 string) []string {
	return 收发_按宽折行(段, 收发_折行字数+收发_折行字数/2)
}
