//go:build windows

package ui

import "testing"

func TestFilter(t *testing.T) {
	应该隐藏 := []string{
		`[GIN] 2026/12/03 - 10:31:33 | 200 |     86.5447ms |       127.0.0.1 | GET      "/Admin/assets/index-a2a45238.js"`,
		`[GIN] 2026/12/03 - 10:31:33 | 200 |      1ms |  1.2.3.4 | GET      "/Admin/assets/index-5e4118ee.css"`,
		`[GIN] 2026/12/03 - 10:31:33 | 304 |      0s |  1.2.3.4 | GET      "/favicon.ico"`,
		"[GIN] 2026/12/03 - 10:31:33 | 200 | 0s | 1.2.3.4 | GET \"/img/a.png?v=2\"",
		"\x1b[97;42m[GIN]\x1b[0m 2026/12/03 - 10:31:33 | 200 | 0s | 1.2.3.4 | GET \"/fonts/x.woff2\"",
	}
	应该保留 := []string{
		`[GIN] 2026/12/03 - 10:31:33 | 200 |     86.5447ms |       127.0.0.1 | GET      "/Admin/"`,
		`[GIN] 2026/12/03 - 10:31:33 | 200 |      4.6ms |  1.2.3.4 | POST     "/Api?AppId=10002"`,
		`[GIN] 2026/12/03 - 10:31:33 | 404 |      0s |  1.2.3.4 | GET      "/Admin/xxx"`,
		`2026/12/03 10:31:33 已刷新定时任务,新任务hash:abc`,
		`2026/12/03 10:31:33 请求授权服务器失败(https://a.b/c):i/o timeout`,
		``,
	}
	for _, 行 := range 应该隐藏 {
		if !是静态请求(行) {
			t.Errorf("应隐藏但未隐藏: %s", 行)
		}
	}
	for _, 行 := range 应该保留 {
		if 是静态请求(行) {
			t.Errorf("应保留却被隐藏: %s", 行)
		}
	}
}
