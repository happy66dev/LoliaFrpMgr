// 本文件测试客户端配置、令牌状态、普通 envelope 和传输错误处理喵~
package lolia

// 导入本文件所需的上下文、JSON、错误和同步测试工具喵~
import (
	// context 用于构造超时和取消测试喵~
	"context"
	// encoding/json 用于检查失败 data 喵~
	"encoding/json"
	// errors 用于检查哨兵错误和 APIError 类型喵~
	"errors"
	// net/http 用于编写测试处理器喵~
	"net/http"
	// net/http/httptest 用于创建已关闭或阻塞的本地测试服务器喵~
	"net/http/httptest"
	// strings 用于检查错误脱敏和消息文本喵~
	"strings"
	// sync 用于并发令牌测试的等待组喵~
	"sync"
	// testing 用于测试入口喵~
	"testing"
	// time 用于超时测试喵~
	"time"
)

// TestDefaultConfigurationAndTokenState 验证默认配置和线程安全令牌接口的语义喵~
func TestDefaultConfigurationAndTokenState(t *testing.T) {
	// 使用空 BaseURL 创建默认客户端喵~
	client := NewClient("")
	// 喵~防御：空地址应回退官方默认地址喵~
	if client.BaseURL != DefaultBaseURL {
		// 报告默认地址不符合预期喵~
		t.Fatalf("BaseURL = %q, want %q", client.BaseURL, DefaultBaseURL)
	}
	// 默认注入点应保持 nil 以便使用时选默认 HTTP 客户端喵~
	if client.HTTPClient != nil {
		// 报告默认注入点异常喵~
		t.Fatalf("HTTPClient = %v, want nil", client.HTTPClient)
	}
	// 默认响应体上限应为公开常量喵~
	if client.MaxResponseBytes != DefaultMaxResponseBytes {
		// 报告默认上限异常喵~
		t.Fatalf("MaxResponseBytes = %d, want %d", client.MaxResponseBytes, DefaultMaxResponseBytes)
	}
	// 包级默认 HTTP 客户端应使用 30 秒超时喵~
	if defaultHTTPClient.Timeout != DefaultTimeout {
		// 报告默认超时异常喵~
		t.Fatalf("default timeout = %s, want %s", defaultHTTPClient.Timeout, DefaultTimeout)
	}
	// 注入自定义 HTTP 客户端应原样保存喵~
	injected := &http.Client{}
	// 使用可选参数创建注入客户端喵~
	injectedClient := NewClient("", injected)
	// 验证注入指针一致喵~
	if injectedClient.HTTPClient != injected {
		// 报告注入客户端未保存喵~
		t.Fatal("injected HTTPClient was not stored")
	}
	// 保存 OAuth2 令牌和来源喵~
	client.SetToken("token-1", TokenKindOAuth2)
	// 令牌应被识别为非空喵~
	if !client.HasToken() {
		// 报告令牌未保存喵~
		t.Fatal("HasToken() = false after SetToken")
	}
	// 来源应保持 OAuth2 喵~
	if client.TokenKind() != TokenKindOAuth2 {
		// 报告来源不符喵~
		t.Fatalf("TokenKind() = %q, want %q", client.TokenKind(), TokenKindOAuth2)
	}
	// 未知手工类型也应原样保存喵~
	client.SetToken("manual-token", TokenKind("custom"))
	// 验证未知来源可以保存喵~
	if client.TokenKind() != TokenKind("custom") {
		// 报告手工来源被错误改写喵~
		t.Fatalf("TokenKind() = %q, want custom", client.TokenKind())
	}
	// 空白令牌应清空状态喵~
	client.SetToken("   ", OAuth2)
	// 验证空白输入不被当成有效令牌喵~
	if client.HasToken() || client.TokenKind() != TokenKindUnknown {
		// 报告空白令牌处理异常喵~
		t.Fatal("whitespace token should clear token state")
	}
	// 保存旧 JWT 来源喵~
	client.SetToken("legacy", LegacyJWT)
	// 验证短别名与常量一致喵~
	if client.TokenKind() != TokenKindLegacyJWT {
		// 报告旧 JWT 来源不符喵~
		t.Fatalf("TokenKind() = %q, want %q", client.TokenKind(), TokenKindLegacyJWT)
	}
	// 清空令牌喵~
	client.ClearToken()
	// 验证清空后的状态喵~
	if client.HasToken() || client.TokenKind() != TokenKindUnknown {
		// 报告清空不彻底喵~
		t.Fatal("ClearToken did not clear token state")
	}
	// nil 客户端应安全地表现为无令牌喵~
	var nilClient *Client
	// nil 客户端不 panic 地执行空操作喵~
	nilClient.SetToken("ignored", OAuth2)
	// nil 客户端清空不 panic 喵~
	nilClient.ClearToken()
	// nil 客户端没有令牌喵~
	if nilClient.HasToken() || nilClient.TokenKind() != TokenKindUnknown {
		// 报告 nil 客户端令牌状态异常喵~
		t.Fatal("nil client token state is not empty")
	}
}

// TestTokenStateConcurrent 并发读写令牌状态，配合 race 检查验证锁保护喵~
func TestTokenStateConcurrent(t *testing.T) {
	// 创建无网络依赖的客户端喵~
	client := NewClient("")
	// 等待所有并发 goroutine 结束喵~
	var wg sync.WaitGroup
	// 启动八个并发读写任务喵~
	for range 8 {
		// 登记一个等待任务喵~
		wg.Add(1)
		// 每个任务循环设置、读取和清空令牌喵~
		go func() {
			// 任务结束时通知等待组喵~
			defer wg.Done()
			// 反复切换令牌状态以增加竞态覆盖喵~
			for range 200 {
				// 写入 OAuth2 令牌喵~
				client.SetToken("token", OAuth2)
				// 读取令牌存在性喵~
				_ = client.HasToken()
				// 读取令牌来源喵~
				_ = client.TokenKind()
				// 清空令牌喵~
				client.ClearToken()
			}
		}() // 并发任务启动完成喵~
	}
	// 等待所有任务完成喵~
	wg.Wait()
	// 所有任务最后一次操作都是清空，因此最终应无令牌喵~
	if client.HasToken() {
		// 报告并发结束后仍有令牌喵~
		t.Fatal("token remains after concurrent clear operations")
	}
}

// TestMeAuthorizationAndStringCode 验证 GET /user/info、Bearer header 和字符串业务码喵~
func TestMeAuthorizationAndStringCode(t *testing.T) {
	// captured 接收处理器观察到的请求喵~
	captured := make(chan observedRequest, 1)
	// 创建返回完整用户信息的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回字符串 code 和超过 32 位的流量数字喵~
		writeTestResponse(w, http.StatusOK, `{"code":"200","msg":"ok","data":{"id":7,"username":"alice","email":"a@example.com","role":"user","kyc_status":"success","has_kyc":true,"has_qq":true,"is_banned":false,"today_checked":true,"max_tunnel_count":5,"kyc_count":2,"bandwidth_limit":100,"traffic_limit":9000000000,"traffic_used":123,"created_at":"2026-01-01T00:00:00Z"}}`)
	})
	// 设置将被发送的令牌喵~
	client.SetToken("secret-token-abc", LegacyJWT)
	// 发起 Me 请求喵~
	info, err := client.Me(context.Background())
	// 喵~防御：成功响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("Me() error = %v", err)
	}
	// 读取捕获到的请求喵~
	request := <-captured
	// 验证 HTTP 方法喵~
	if request.method != http.MethodGet {
		// 报告方法不符喵~
		t.Fatalf("method = %q, want GET", request.method)
	}
	// 验证路径喵~
	if request.path != "/user/info" {
		// 报告路径不符喵~
		t.Fatalf("path = %q, want /user/info", request.path)
	}
	// 验证没有查询参数喵~
	if request.rawQuery != "" {
		// 报告意外查询参数喵~
		t.Fatalf("rawQuery = %q, want empty", request.rawQuery)
	}
	// 验证 Bearer header 喵~
	if request.authorization != "Bearer secret-token-abc" {
		// 报告鉴权 header 不符喵~
		t.Fatalf("Authorization = %q", request.authorization)
	}
	// 验证响应字段和 int64 大数喵~
	if info.ID != 7 || info.Username != "alice" || info.TrafficLimit != 9000000000 || info.TrafficUsed != 123 || !info.TodayChecked || !info.HasQQ {
		// 报告 DTO 解码结果异常喵~
		t.Fatalf("unexpected UserInfo: %+v", info)
	}
}

// TestHTTPStatusErrors 验证 401、403、404、500 均转换为带 HTTPStatus 的 APIError 喵~
func TestHTTPStatusErrors(t *testing.T) {
	// cases 描述每个 HTTP 状态和期望消息喵~
	cases := []struct {
		// name 是子测试名称喵~
		name string
		// status 是 HTTP 状态码喵~
		status int
		// body 是响应文本喵~
		body string
		// code 是期望的 APIError.Code 喵~
		code int
		// message 是期望的 APIError.Message 喵~
		message string
		// 为每个 HTTP 状态场景提供字段喵~
	}{
		// 401 应使用 message 字段喵~
		{name: "unauthorized", status: http.StatusUnauthorized, body: `{"code":401,"message":"nope"}`, code: 401, message: "nope"},
		// 403 应保留 Forbidden 类别和业务消息喵~
		{name: "forbidden", status: http.StatusForbidden, body: `{"code":403,"message":"denied"}`, code: 403, message: "denied"},
		// 404 应保留 Not Found 类别和业务消息喵~
		{name: "not_found", status: http.StatusNotFound, body: `{"code":404,"message":"missing"}`, code: 404, message: "missing"},
		// 500 无响应体时应回退 HTTP 状态文本喵~
		{name: "server_error", status: http.StatusInternalServerError, body: "", code: 500, message: "Internal Server Error"},
	}
	// 逐个状态运行子测试喵~
	for _, tc := range cases {
		// 固定循环变量以避免闭包捕获问题喵~
		tc := tc
		// 运行当前 HTTP 状态测试喵~
		t.Run(tc.name, func(t *testing.T) {
			// 创建返回指定状态的本地服务器喵~
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				// 写入指定状态和响应体喵~
				writeTestResponse(w, tc.status, tc.body)
			})
			// 调用 Me 触发 HTTP 错误路径喵~
			_, err := client.Me(context.Background())
			// 喵~防御：非 2xx 必须返回错误喵~
			if err == nil {
				// 报告缺少错误喵~
				t.Fatal("Me() error = nil, want APIError")
			}
			// apiErr 用于检查具体错误字段喵~
			var apiErr *APIError
			// 喵~防御：必须能通过 errors.As 得到 *APIError 喵~
			if !errors.As(err, &apiErr) {
				// 报告错误类型不符喵~
				t.Fatalf("error type = %T, want *APIError", err)
			}
			// 验证 HTTP 状态码和业务码喵~
			if apiErr.HTTPStatus != tc.status || apiErr.Code != tc.code {
				// 报告状态码字段不符喵~
				t.Fatalf("HTTPStatus=%d Code=%d, want %d/%d", apiErr.HTTPStatus, apiErr.Code, tc.status, tc.code)
			}
			// 验证错误类别为 HTTP 喵~
			if apiErr.Kind != ErrorKindHTTP {
				// 报告错误类别不符喵~
				t.Fatalf("Kind = %q, want %q", apiErr.Kind, ErrorKindHTTP)
			}
			// 验证消息回退规则喵~
			if apiErr.Message != tc.message {
				// 报告消息不符喵~
				t.Fatalf("Message = %q, want %q", apiErr.Message, tc.message)
			}
		})
	}
}

// TestBusinessErrorAndCooldownRawData 验证 HTTP 200 的业务 400 和签到冷却 data 保留喵~
func TestBusinessErrorAndCooldownRawData(t *testing.T) {
	// captured 接收签到请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回业务错误的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回 HTTP 200、字符串业务码 400 和冷却期流量数据喵~
		writeTestResponse(w, http.StatusOK, `{"code":"400","msg":"距离上次签到未满 24 小时","data":{"traffic_bytes":4294967296,"traffic_gb":4}}`)
	})
	// 使用旧 JWT 来源允许签到请求喵~
	client.SetToken("legacy-token", LegacyJWT)
	// 调用签到并期望业务错误喵~
	result, err := client.CheckIn(context.Background())
	// 喵~防御：业务失败不能返回成功结果喵~
	if result != nil || err == nil {
		// 报告业务错误处理异常喵~
		t.Fatalf("CheckIn() = (%v, %v), want nil result and error", result, err)
	}
	// apiErr 保存可检查的业务错误喵~
	var apiErr *APIError
	// 喵~防御：必须得到 *APIError 才能读取 RawData 喵~
	if !errors.As(err, &apiErr) {
		// 报告错误类型不符喵~
		t.Fatalf("error type = %T, want *APIError", err)
	}
	// 验证 HTTP 200 但业务 400 的字段喵~
	if apiErr.HTTPStatus != http.StatusOK || apiErr.Code != 400 || apiErr.Kind != ErrorKindBusiness {
		// 报告业务错误字段不符喵~
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	// 验证冷却期消息可读喵~
	if !strings.Contains(apiErr.Message, "未满 24 小时") {
		// 报告消息缺失喵~
		t.Fatalf("Message = %q", apiErr.Message)
	}
	// 解码失败 data 验证 int64 流量和 GB 字段喵~
	var data CheckinResult
	// 喵~防御：RawData 必须是合法 JSON 才能供调用方读取喵~
	if err := json.Unmarshal(apiErr.RawData, &data); err != nil {
		// 报告失败 data 丢失或损坏喵~
		t.Fatalf("unmarshal RawData: %v", err)
	}
	// 验证失败 data 保留了大数字喵~
	if data.TrafficBytes != 4294967296 || data.TrafficGB != 4 {
		// 报告失败 data 内容不符喵~
		t.Fatalf("RawData = %+v", data)
	}
	// 验证签到请求无请求体和 Authorization header 喵~
	request := <-captured
	// 检查方法和路径喵~
	if request.method != http.MethodPost || request.path != "/user/checkin" || request.body != "" {
		// 报告签到请求形状不符喵~
		t.Fatalf("unexpected checkin request: %+v", request)
	}
	// 检查旧 JWT 被原样作为 Bearer 发送喵~
	if request.authorization != "Bearer legacy-token" {
		// 报告鉴权 header 不符喵~
		t.Fatalf("Authorization = %q", request.authorization)
	}
}

// TestNetworkFailure 验证关闭本地服务器后的连接失败被分类为网络错误喵~
func TestNetworkFailure(t *testing.T) {
	// 启动一个马上关闭的本地服务器喵~
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	// 先保留地址和客户端喵~
	client := NewClient(server.URL, server.Client())
	// 关闭服务器以触发真实的本机连接失败喵~
	server.Close()
	// 发起请求并期望网络错误喵~
	_, err := client.Me(context.Background())
	// apiErr 用于检查类别喵~
	var apiErr *APIError
	// 喵~防御：网络失败必须返回可判定 APIError 喵~
	if !errors.As(err, &apiErr) {
		// 报告错误类型不符喵~
		t.Fatalf("error type = %T, want *APIError", err)
	}
	// 验证错误类别为网络喵~
	if apiErr.Kind != ErrorKindNetwork {
		// 报告网络错误分类不符喵~
		t.Fatalf("Kind = %q, want %q: %v", apiErr.Kind, ErrorKindNetwork, err)
	}
}

// TestTimeoutAndCancellation 验证调用方 deadline 和主动取消被区分且不吞掉喵~
func TestTimeoutAndCancellation(t *testing.T) {
	// 运行超时场景喵~
	t.Run("timeout", func(t *testing.T) {
		// 创建一直等待直到请求 context 被取消的服务器喵~
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 阻塞直到客户端超时取消请求喵~
			<-r.Context().Done()
		}))
		// 测试结束时关闭服务器喵~
		defer server.Close()
		// 使用该服务器创建客户端喵~
		client := NewClient(server.URL, server.Client())
		// 设置很短的调用方 deadline 喵~
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		// 测试结束时释放 timer 喵~
		defer cancel()
		// 发起请求并等待超时喵~
		_, err := client.Me(ctx)
		// apiErr 用于检查超时分类喵~
		var apiErr *APIError
		// 喵~防御：必须返回 *APIError 且可 errors.Is deadline 喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindTimeout || !errors.Is(err, context.DeadlineExceeded) {
			// 报告超时分类异常喵~
			t.Fatalf("timeout error = %v, kind=%v", err, apiErr)
		}
	})
	// 运行主动取消场景喵~
	t.Run("canceled_before_request", func(t *testing.T) {
		// hit 标记处理器是否被调用喵~
		hit := make(chan struct{}, 1)
		// 创建记录是否收到请求的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 记录请求已经到达喵~
			hit <- struct{}{}
			// 返回成功响应以防万一喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{}}`)
		})
		// 创建并立即取消 context 喵~
		ctx, cancel := context.WithCancel(context.Background())
		// 在发请求前取消喵~
		cancel()
		// 发起请求并期望取消错误喵~
		_, err := client.Me(ctx)
		// apiErr 用于检查取消分类喵~
		var apiErr *APIError
		// 喵~防御：必须返回 *APIError 且 errors.Is context.Canceled 喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindCanceled || !errors.Is(err, context.Canceled) {
			// 报告取消分类异常喵~
			t.Fatalf("cancel error = %v, kind=%v", err, apiErr)
		}
		// 确认取消发生在发请求之前喵~
		select {
		// 收到请求说明调用方取消没有被尊重喵~
		case <-hit:
			// 报告不应发送请求喵~
			t.Fatal("request was sent after context cancellation")
		// 没有请求符合预期喵~
		default:
		}
	})
}

// TestResponseSizeLimit 验证响应体上限保护会返回可判定错误喵~
func TestResponseSizeLimit(t *testing.T) {
	// 创建返回较大 JSON 的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 写入超过测试上限的响应喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"username":"`+strings.Repeat("a", 256)+`"}}`)
	})
	// 设置很小但明确的上限喵~
	client.MaxResponseBytes = 32
	// 发起请求并期望大小限制错误喵~
	_, err := client.Me(context.Background())
	// apiErr 用于检查错误类别喵~
	var apiErr *APIError
	// 喵~防御：必须返回 *APIError 且可 errors.Is ErrResponseTooLarge 喵~
	if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindResponseTooLarge || !errors.Is(err, ErrResponseTooLarge) {
		// 报告大小限制错误异常喵~
		t.Fatalf("size error = %v, kind=%v", err, apiErr)
	}
}

// TestInvalidJSONAndNullData 验证非法 JSON、null data 和空响应不会 panic 或被当成成功对象喵~
func TestInvalidJSONAndNullData(t *testing.T) {
	// cases 覆盖三种畸形成功响应喵~
	cases := []struct {
		// name 是子测试名称喵~
		name string
		// body 是畸形响应文本喵~
		body string
		// kind 是期望的错误类别喵~
		kind ErrorKind
		// sentinel 是期望 errors.Is 识别的哨兵喵~
		sentinel error
		// 为每个畸形响应场景提供字段喵~
	}{
		// 非法 JSON 应归为解析错误喵~
		{name: "invalid_json", body: `{`, kind: ErrorKindDecode, sentinel: ErrInvalidResponse},
		// data=null 应归为缺少数据喵~
		{name: "null_data", body: `{"code":200,"data":null}`, kind: ErrorKindEmptyData, sentinel: ErrEmptyData},
		// 空响应体应归为缺少数据喵~
		{name: "empty_body", body: ``, kind: ErrorKindEmptyData, sentinel: ErrEmptyData},
	}
	// 逐个畸形响应运行子测试喵~
	for _, tc := range cases {
		// 固定循环变量以避免闭包问题喵~
		tc := tc
		// 运行当前畸形响应测试喵~
		t.Run(tc.name, func(t *testing.T) {
			// 创建返回指定响应体的本地服务器喵~
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				// 写入测试响应喵~
				writeTestResponse(w, http.StatusOK, tc.body)
			})
			// 调用 Me 触发响应解析喵~
			_, err := client.Me(context.Background())
			// apiErr 用于检查错误类别喵~
			var apiErr *APIError
			// 喵~防御：畸形响应必须返回可判定错误喵~
			if !errors.As(err, &apiErr) || apiErr.Kind != tc.kind || !errors.Is(err, tc.sentinel) {
				// 报告错误类别或哨兵不符喵~
				t.Fatalf("error = %v, kind=%v", err, apiErr)
			}
		})
	}
}

// TestTokenRedactedFromError 验证服务端回显 token 时错误文本和 RawData 都会脱敏喵~
func TestTokenRedactedFromError(t *testing.T) {
	// token 是绝不能出现在错误文本中的测试值喵~
	token := "tok-secret-123"
	// 创建回显 token 的错误服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 返回包含 token 的业务错误消息和失败 data 喵~
		writeTestResponse(w, http.StatusOK, `{"code":400,"msg":"bad token `+token+`","data":{"echo":"`+token+`"}}`)
	})
	// 设置会被回显的令牌喵~
	client.SetToken(token, LegacyJWT)
	// 发起请求并获取错误喵~
	_, err := client.Me(context.Background())
	// 喵~防御：错误不能泄露 token 喵~
	if err == nil {
		// 报告缺少错误喵~
		t.Fatal("Me() error = nil")
	}
	// 检查完整错误文本已脱敏喵~
	if strings.Contains(err.Error(), token) {
		// 报告 token 泄漏喵~
		t.Fatalf("error text leaks token: %v", err)
	}
	// apiErr 用于检查 RawData 脱敏喵~
	var apiErr *APIError
	// 喵~防御：必须能读取 APIError 的 RawData 喵~
	if !errors.As(err, &apiErr) {
		// 报告错误类型不符喵~
		t.Fatalf("error type = %T, want *APIError", err)
	}
	// 检查 RawData 也不包含原始 token 喵~
	if strings.Contains(string(apiErr.RawData), token) {
		// 报告 RawData 泄漏喵~
		t.Fatalf("RawData leaks token: %s", apiErr.RawData)
	}
	// 验证脱敏后的 RawData 仍是合法 JSON 喵~
	if !json.Valid(apiErr.RawData) {
		// 报告脱敏破坏了 JSON 喵~
		t.Fatalf("RawData is not valid JSON after redaction: %s", apiErr.RawData)
	}
}
