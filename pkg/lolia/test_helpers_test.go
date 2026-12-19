// 本文件提供本地 httptest 服务器、请求捕获和 OAuth 假时钟测试辅助函数喵~
package lolia

// 导入本文件所需的上下文、HTTP 测试和时钟工具喵~
import (
	// context 用于测试等待函数和取消信号喵~
	"context"
	// io 用于读取请求体和写入响应喵~
	"io"
	// net/http 用于声明测试处理器喵~
	"net/http"
	// net/http/httptest 用于启动仅本机可访问的测试服务器喵~
	"net/http/httptest"
	// testing 用于测试辅助函数的生命周期喵~
	"testing"
	// time 用于假时钟的起始时间和等待记录喵~
	"time"
)

// observedRequest 保存测试处理器捕获到的请求快照喵~
type observedRequest struct {
	// method 是 HTTP 方法喵~
	method string
	// path 是解码后的 URL 路径喵~
	path string
	// rawQuery 是原始查询字符串喵~
	rawQuery string
	// requestURI 是原始 RequestURI，可验证路径转义喵~
	requestURI string
	// authorization 是 Authorization header 喵~
	authorization string
	// contentType 是 Content-Type header 喵~
	contentType string
	// body 是请求体文本喵~
	body string
}

// observeRequest 读取请求体和关键 header，供断言使用喵~
func observeRequest(r *http.Request) observedRequest {
	// 读取请求体，测试请求通常很小喵~
	body, _ := io.ReadAll(r.Body)
	// 返回请求快照喵~
	return observedRequest{method: r.Method, path: r.URL.Path, rawQuery: r.URL.RawQuery, requestURI: r.RequestURI, authorization: r.Header.Get("Authorization"), contentType: r.Header.Get("Content-Type"), body: string(body)}
}

// newTestClient 启动本地 httptest 服务器并返回使用该服务器 HTTP 客户端的 Client 喵~
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	// 标记这是测试辅助函数，方便失败定位喵~
	t.Helper()
	// 启动只监听本机回环地址的测试服务器喵~
	server := httptest.NewServer(handler)
	// 测试结束时关闭服务器，避免端口和 goroutine 泄漏喵~
	t.Cleanup(server.Close)
	// 返回注入测试 HTTP 客户端的 Lolia 客户端喵~
	return NewClient(server.URL, server.Client())
}

// writeTestResponse 写入指定状态码和响应体喵~
func writeTestResponse(w http.ResponseWriter, status int, body string) {
	// 设置 JSON 响应类型喵~
	w.Header().Set("Content-Type", "application/json")
	// 写入指定 HTTP 状态码喵~
	w.WriteHeader(status)
	// 写入响应文本，测试中忽略极少数写失败喵~
	_, _ = io.WriteString(w, body)
}

// fakeClock 提供可推进的 OAuth 时钟和等待记录喵~
type fakeClock struct {
	// now 是当前假时间喵~
	now time.Time
	// sleeps 按调用顺序记录等待时长喵~
	sleeps []time.Duration
}

// Now 返回假时钟当前时间喵~
func (f *fakeClock) Now() time.Time {
	// 返回保存的假时间喵~
	return f.now
}

// Sleep 立即推进假时间并记录等待时长，同时尊重 context 取消喵~
func (f *fakeClock) Sleep(ctx context.Context, duration time.Duration) error {
	// 喵~防御：context 已取消时先返回错误，模拟真实等待被中断喵~
	if err := ctx.Err(); err != nil {
		// 返回 context 的取消或超时原因喵~
		return err
	}
	// 推进假时钟喵~
	f.now = f.now.Add(duration)
	// 记录本次等待时长喵~
	f.sleeps = append(f.sleeps, duration)
	// 返回 nil 表示等待完成喵~
	return nil
}

// installFakeClock 把测试假时钟注入客户端喵~
func installFakeClock(client *Client, clock *fakeClock) {
	// 替换客户端当前时间函数喵~
	client.nowFn = clock.Now
	// 替换客户端等待函数喵~
	client.sleepFn = clock.Sleep
}
