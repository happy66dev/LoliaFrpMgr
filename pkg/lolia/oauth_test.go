// 本文件测试 OAuth2 设备码、轮询、刷新、取消、错误分类和脱敏喵~
package lolia

// 导入本文件所需的上下文、错误、HTTP 和原子计数工具喵~
import (
	// context 用于测试 OAuth 请求取消喵~
	"context"
	// errors 用于检查 OAuth 哨兵错误喵~
	"errors"
	// net/http 用于编写 OAuth 测试处理器喵~
	"net/http"
	// net/url 用于解析表单请求体喵~
	"net/url"
	// strings 用于检查脱敏和表单字段喵~
	"strings"
	// sync/atomic 用于统计 OAuth 轮询请求次数喵~
	"sync/atomic"
	// testing 用于测试入口喵~
	"testing"
	// time 用于假时钟起始时间喵~
	"time"
)

// TestStartDeviceAuthorization 验证设备码请求表单、默认 scope、响应字段和不带 Bearer 喵~
func TestStartDeviceAuthorization(t *testing.T) {
	// captured 接收设备码请求快照喵~
	captured := make(chan observedRequest, 2)
	// 创建返回设备授权响应的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回设备码、用户码、验证地址和有效期喵~
		writeTestResponse(w, http.StatusOK, `{"device_code":"dev-123","user_code":"USER","verification_uri":"https://dash.example/oauth/device","verification_uri_complete":"https://dash.example/oauth/device?user_code=USER","expires_in":900,"interval":5}`)
	})
	// 预先保存 API 令牌，验证 OAuth 端点不会携带它喵~
	client.SetToken("existing-api-token", OAuth2)
	// 使用空 scope 申请设备码，触发默认 scope 喵~
	code, err := client.StartDeviceAuthorization(context.Background(), "client-abc", "")
	// 喵~防御：合法设备码响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("StartDeviceAuthorization() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 解析表单请求体喵~
	form, err := url.ParseQuery(request.body)
	// 喵~防御：表单必须可解析喵~
	if err != nil {
		// 报告表单解析错误喵~
		t.Fatalf("ParseQuery() error = %v", err)
	}
	// 验证方法、路径和表单 Content-Type 喵~
	if request.method != http.MethodPost || request.path != "/oauth2/device/code" || request.contentType != "application/x-www-form-urlencoded" {
		// 报告 OAuth 请求形状不符喵~
		t.Fatalf("unexpected device request: %+v", request)
	}
	// 验证默认 scope 和 client_id 喵~
	if form.Get("client_id") != "client-abc" || form.Get("scope") != DefaultOAuthScope {
		// 报告表单字段不符喵~
		t.Fatalf("unexpected device form: %v", form)
	}
	// 验证 OAuth 端点没有携带普通 API 的 Bearer 令牌喵~
	if request.authorization != "" {
		// 报告 OAuth 端点错误携带了 Bearer 喵~
		t.Fatalf("Authorization = %q, want empty", request.authorization)
	}
	// 验证响应字段全部解析喵~
	if code.DeviceCode != "dev-123" || code.UserCode != "USER" || code.VerificationURI != "https://dash.example/oauth/device" || code.VerificationURIComplete != "https://dash.example/oauth/device?user_code=USER" || code.ExpiresIn != 900 || code.Interval != 5 {
		// 报告设备码字段不符喵~
		t.Fatalf("unexpected DeviceCode: %+v", code)
	}
	// 再次使用调用方显式 scope 验证它不会被默认值覆盖喵~
	_, err = client.StartDeviceAuthorization(context.Background(), "client-abc", "user:read tunnel:read")
	// 喵~防御：合法自定义 scope 不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("StartDeviceAuthorization(custom scope) error = %v", err)
	}
	// 读取第二次请求喵~
	request = <-captured
	// 解析第二次表单喵~
	form, err = url.ParseQuery(request.body)
	// 喵~防御：表单必须可解析喵~
	if err != nil {
		// 报告表单解析错误喵~
		t.Fatalf("ParseQuery() error = %v", err)
	}
	// 验证显式 scope 原样发送喵~
	if form.Get("scope") != "user:read tunnel:read" {
		// 报告自定义 scope 被改写喵~
		t.Fatalf("scope = %q, want custom scope", form.Get("scope"))
	}
}

// TestPollDeviceTokenPendingThenSuccess 验证 authorization_pending 后成功，以及请求字段和等待间隔喵~
func TestPollDeviceTokenPendingThenSuccess(t *testing.T) {
	// captured 接收两次轮询请求喵~
	captured := make(chan observedRequest, 4)
	// calls 统计处理器被调用次数喵~
	var calls atomic.Int32
	// 创建第一次 pending、第二次成功的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 读取当前调用序号喵~
		call := calls.Add(1)
		// 第一次返回标准待授权错误喵~
		if call == 1 {
			// 写入 authorization_pending 喵~
			writeTestResponse(w, http.StatusBadRequest, `{"error":"authorization_pending","error_description":"wait for user"}`)
			// 结束本次响应喵~
			return
		}
		// 第二次返回令牌集合喵~
		writeTestResponse(w, http.StatusOK, `{"access_token":"access-123","token_type":"Bearer","expires_in":3600,"refresh_token":"refresh-123","scope":"user:read"}`)
	})
	// 预先保存普通 API 令牌以验证轮询端点不发送它喵~
	client.SetToken("existing-api-token", OAuth2)
	// 安装可推进时间的假时钟喵~
	clock := &fakeClock{now: time.Unix(1700000000, 0).UTC()}
	// 注入假时钟喵~
	installFakeClock(client, clock)
	// 设置 5 秒轮询间隔和 30 秒设备码有效期喵~
	deviceCode := DeviceCode{DeviceCode: "dev-123", Interval: 5, ExpiresIn: 30}
	// 轮询直到拿到令牌喵~
	token, err := client.PollDeviceToken(context.Background(), "client-abc", deviceCode)
	// 喵~防御：pending 后成功不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("PollDeviceToken() error = %v", err)
	}
	// 验证成功令牌字段喵~
	if token.AccessToken != "access-123" || token.RefreshToken != "refresh-123" || token.TokenType != "Bearer" || token.ExpiresIn != 3600 || token.Scope != "user:read" {
		// 报告令牌字段不符喵~
		t.Fatalf("unexpected TokenSet: %+v", token)
	}
	// 验证恰好请求两次喵~
	if calls.Load() != 2 {
		// 报告请求次数不符喵~
		t.Fatalf("poll calls = %d, want 2", calls.Load())
	}
	// 验证两次轮询等待都为 5 秒喵~
	if len(clock.sleeps) != 2 || clock.sleeps[0] != 5*time.Second || clock.sleeps[1] != 5*time.Second {
		// 报告等待时长不符喵~
		t.Fatalf("sleeps = %v, want [5s 5s]", clock.sleeps)
	}
	// 检查两次请求的表单和方法喵~
	for range 2 {
		// 读取请求快照喵~
		request := <-captured
		// 解析表单喵~
		form, parseErr := url.ParseQuery(request.body)
		// 喵~防御：表单必须可解析喵~
		if parseErr != nil {
			// 报告表单解析错误喵~
			t.Fatalf("ParseQuery() error = %v", parseErr)
		}
		// 验证令牌端点的路径、表单字段和不带 Bearer 喵~
		if request.method != http.MethodPost || request.path != "/oauth2/token" || request.contentType != "application/x-www-form-urlencoded" || request.authorization != "" {
			// 报告轮询请求形状不符喵~
			t.Fatalf("unexpected poll request: %+v", request)
		}
		// 验证设备码授权类型、设备码和 client_id 喵~
		if form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" || form.Get("device_code") != "dev-123" || form.Get("client_id") != "client-abc" {
			// 报告轮询表单字段不符喵~
			t.Fatalf("unexpected poll form: %v", form)
		}
	}
}

// TestPollDeviceTokenSlowDown 验证 slow_down 会增加 5 秒轮询间隔并继续轮询喵~
func TestPollDeviceTokenSlowDown(t *testing.T) {
	// calls 统计处理器被调用次数喵~
	var calls atomic.Int32
	// 创建第一次 slow_down、第二次成功的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 读取当前调用序号喵~
		call := calls.Add(1)
		// 第一次返回 slow_down 喵~
		if call == 1 {
			// 写入 slow_down 错误喵~
			writeTestResponse(w, http.StatusBadRequest, `{"error":"slow_down","error_description":"slow down"}`)
			// 结束本次响应喵~
			return
		}
		// 第二次返回成功令牌喵~
		writeTestResponse(w, http.StatusOK, `{"access_token":"access-slow","token_type":"Bearer","expires_in":3600}`)
	})
	// 安装可推进时间的假时钟喵~
	clock := &fakeClock{now: time.Unix(1700000000, 0).UTC()}
	// 注入假时钟喵~
	installFakeClock(client, clock)
	// 设置 5 秒初始间隔和 60 秒有效期喵~
	deviceCode := DeviceCode{DeviceCode: "dev-slow", Interval: 5, ExpiresIn: 60}
	// 轮询令牌喵~
	token, err := client.PollDeviceToken(context.Background(), "client-abc", deviceCode)
	// 喵~防御：slow_down 后成功不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("PollDeviceToken() error = %v", err)
	}
	// 验证最终拿到访问令牌喵~
	if token.AccessToken != "access-slow" {
		// 报告令牌不符喵~
		t.Fatalf("AccessToken = %q", token.AccessToken)
	}
	// 验证等待时长先从 5 秒增加到 10 秒喵~
	if len(clock.sleeps) != 2 || clock.sleeps[0] != 5*time.Second || clock.sleeps[1] != 10*time.Second {
		// 报告 slow_down 间隔不符喵~
		t.Fatalf("sleeps = %v, want [5s 10s]", clock.sleeps)
	}
	// 验证确实请求了两次喵~
	if calls.Load() != 2 {
		// 报告请求次数不符喵~
		t.Fatalf("poll calls = %d, want 2", calls.Load())
	}
}

// TestPollDeviceTokenTerminalErrors 验证 access_denied、expired_token、invalid_grant 终止并保留 OAuthCode 喵~
func TestPollDeviceTokenTerminalErrors(t *testing.T) {
	// cases 覆盖三个终止错误码和对应哨兵喵~
	cases := []struct {
		// code 是 OAuth 错误码喵~
		code string
		// sentinel 是对应的可判定错误喵~
		sentinel error
		// 为每个 OAuth 终止错误场景提供字段喵~
	}{
		// 用户拒绝授权喵~
		{code: "access_denied", sentinel: ErrAccessDenied},
		// 设备码已过期喵~
		{code: "expired_token", sentinel: ErrDeviceCodeExpired},
		// 授权许可无效喵~
		{code: "invalid_grant", sentinel: ErrOAuthInvalidGrant},
	}
	// 逐个错误码运行子测试喵~
	for _, tc := range cases {
		// 固定循环变量以避免闭包问题喵~
		tc := tc
		// 运行当前错误码测试喵~
		t.Run(tc.code, func(t *testing.T) {
			// 创建返回指定 OAuth 错误的本地服务器喵~
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				// 写入 OAuth 错误体和描述喵~
				writeTestResponse(w, http.StatusBadRequest, `{"error":"`+tc.code+`","error_description":"terminal error"}`)
			})
			// 安装立即推进的假时钟避免真实等待喵~
			clock := &fakeClock{now: time.Unix(1700000000, 0).UTC()}
			// 注入假时钟喵~
			installFakeClock(client, clock)
			// 设置合法设备码和较短有效期喵~
			deviceCode := DeviceCode{DeviceCode: "dev-terminal", Interval: 1, ExpiresIn: 30}
			// 轮询并期望终止错误喵~
			_, err := client.PollDeviceToken(context.Background(), "client-abc", deviceCode)
			// apiErr 用于检查 OAuthCode 和 HTTPStatus 喵~
			var apiErr *APIError
			// 喵~防御：终止错误必须是 OAuth APIError 且可 errors.Is 对应哨兵喵~
			if !errors.As(err, &apiErr) || apiErr.OAuthCode != tc.code || apiErr.HTTPStatus != http.StatusBadRequest || apiErr.Kind != ErrorKindOAuth || !errors.Is(err, tc.sentinel) {
				// 报告终止错误分类不符喵~
				t.Fatalf("error = %v, apiErr=%+v, want code %s and sentinel %v", err, apiErr, tc.code, tc.sentinel)
			}
		})
	}
}

// TestPollDeviceTokenLocalExpiry 验证本地 expires_in 到期时在发请求前返回设备码过期错误喵~
func TestPollDeviceTokenLocalExpiry(t *testing.T) {
	// calls 统计服务器被调用的次数喵~
	var calls atomic.Int32
	// 创建只返回 pending 的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 记录服务器被调用喵~
		calls.Add(1)
		// 返回待授权响应喵~
		writeTestResponse(w, http.StatusBadRequest, `{"error":"authorization_pending"}`)
	})
	// 安装可推进时间的假时钟喵~
	clock := &fakeClock{now: time.Unix(1700000000, 0).UTC()}
	// 注入假时钟喵~
	installFakeClock(client, clock)
	// 设备码一秒后到期，首次等待就会到达截止时间喵~
	deviceCode := DeviceCode{DeviceCode: "dev-expired", Interval: 1, ExpiresIn: 1}
	// 轮询并期望本地过期错误喵~
	_, err := client.PollDeviceToken(context.Background(), "client-abc", deviceCode)
	// apiErr 用于检查超时类别喵~
	var apiErr *APIError
	// 喵~防御：本地到期必须返回可判定 ErrDeviceCodeExpired 且不发请求喵~
	if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindTimeout || !errors.Is(err, ErrDeviceCodeExpired) {
		// 报告本地过期错误不符喵~
		t.Fatalf("error = %v, apiErr=%+v", err, apiErr)
	}
	// 验证到期后没有发送令牌请求喵~
	if calls.Load() != 0 {
		// 报告过期后仍发送请求喵~
		t.Fatalf("server calls = %d, want 0", calls.Load())
	}
}

// TestPollDeviceTokenCancellation 验证等待期间调用方取消时返回可判定取消错误喵~
func TestPollDeviceTokenCancellation(t *testing.T) {
	// calls 统计服务器是否被调用喵~
	var calls atomic.Int32
	// 创建记录请求的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 记录服务器被调用喵~
		calls.Add(1)
		// 返回 pending 以防请求真的发生喵~
		writeTestResponse(w, http.StatusBadRequest, `{"error":"authorization_pending"}`)
	})
	// 安装尊重 context 的假时钟喵~
	clock := &fakeClock{now: time.Unix(1700000000, 0).UTC()}
	// 注入假时钟喵~
	installFakeClock(client, clock)
	// 创建并立即取消 context 喵~
	ctx, cancel := context.WithCancel(context.Background())
	// 在轮询前取消喵~
	cancel()
	// 轮询并期望取消错误喵~
	_, err := client.PollDeviceToken(ctx, "client-abc", DeviceCode{DeviceCode: "dev-cancel", Interval: 5, ExpiresIn: 30})
	// apiErr 用于检查取消类别喵~
	var apiErr *APIError
	// 喵~防御：调用方取消必须返回 KindCanceled 且可 errors.Is context.Canceled 喵~
	if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindCanceled || !errors.Is(err, context.Canceled) {
		// 报告取消错误分类不符喵~
		t.Fatalf("error = %v, apiErr=%+v", err, apiErr)
	}
	// 验证取消后没有发送请求喵~
	if calls.Load() != 0 {
		// 报告取消后仍发送请求喵~
		t.Fatalf("server calls = %d, want 0", calls.Load())
	}
}

// TestRefreshOAuthToken 验证刷新表单、无 Bearer、保留旧 refresh_token 和返回新 refresh_token 两种分支喵~
func TestRefreshOAuthToken(t *testing.T) {
	// captured 接收刷新请求快照喵~
	captured := make(chan observedRequest, 2)
	// calls 统计处理器被调用次数喵~
	var calls atomic.Int32
	// 创建第一次不返回新 refresh_token、第二次返回新值的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 读取当前调用序号喵~
		call := calls.Add(1)
		// 第一次省略 refresh_token 字段喵~
		if call == 1 {
			// 写入新访问令牌但不写 refresh_token 喵~
			writeTestResponse(w, http.StatusOK, `{"access_token":"new-access","token_type":"Bearer","expires_in":3600,"scope":"user:read"}`)
			// 结束本次响应喵~
			return
		}
		// 第二次返回新 refresh_token 喵~
		writeTestResponse(w, http.StatusOK, `{"access_token":"new-access-2","token_type":"Bearer","expires_in":3600,"refresh_token":"new-refresh","scope":"user:read"}`)
	})
	// 预先设置普通 API 令牌，验证刷新端点不携带 Bearer 喵~
	client.SetToken("existing-api-token", OAuth2)
	// 使用旧 refresh_token 刷新喵~
	token, err := client.RefreshOAuthToken(context.Background(), "client-abc", "old-refresh")
	// 喵~防御：合法刷新响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("RefreshOAuthToken() error = %v", err)
	}
	// 验证新访问令牌和缺失 refresh_token 时保留旧值喵~
	if token.AccessToken != "new-access" || token.RefreshToken != "old-refresh" {
		// 报告刷新令牌字段不符喵~
		t.Fatalf("unexpected refreshed token: %+v", token)
	}
	// 读取第一次刷新请求喵~
	request := <-captured
	// 解析表单喵~
	form, err := url.ParseQuery(request.body)
	// 喵~防御：表单必须可解析喵~
	if err != nil {
		// 报告表单解析错误喵~
		t.Fatalf("ParseQuery() error = %v", err)
	}
	// 验证刷新请求的路径、Content-Type 和不带 Bearer 喵~
	if request.method != http.MethodPost || request.path != "/oauth2/token" || request.contentType != "application/x-www-form-urlencoded" || request.authorization != "" {
		// 报告刷新请求形状不符喵~
		t.Fatalf("unexpected refresh request: %+v", request)
	}
	// 验证刷新表单三个字段喵~
	if form.Get("grant_type") != "refresh_token" || form.Get("client_id") != "client-abc" || form.Get("refresh_token") != "old-refresh" {
		// 报告刷新表单字段不符喵~
		t.Fatalf("unexpected refresh form: %v", form)
	}
	// 第二次刷新并验证服务端返回的新 refresh_token 会被采用喵~
	token, err = client.RefreshOAuthToken(context.Background(), "client-abc", "old-refresh")
	// 喵~防御：合法刷新响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("RefreshOAuthToken(new refresh) error = %v", err)
	}
	// 验证新 refresh_token 被采用喵~
	if token.AccessToken != "new-access-2" || token.RefreshToken != "new-refresh" {
		// 报告新 refresh_token 未采用喵~
		t.Fatalf("unexpected refreshed token: %+v", token)
	}
}

// TestOAuthErrorRedaction 验证 OAuth 错误描述和 RawData 回显 refresh_token 时会脱敏喵~
func TestOAuthErrorRedaction(t *testing.T) {
	// secret 是绝不能出现在错误文本中的 refresh_token 测试值喵~
	secret := "refresh-secret-xyz"
	// 创建回显 refresh_token 的 OAuth 错误服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 返回 invalid_grant 和含 secret 的描述与原始错误体喵~
		writeTestResponse(w, http.StatusBadRequest, `{"error":"invalid_grant","error_description":"bad `+secret+`","echo":"`+secret+`"}`)
	})
	// 刷新并期望 OAuth 错误喵~
	_, err := client.RefreshOAuthToken(context.Background(), "client-abc", secret)
	// 喵~防御：错误不能为空且不能泄露 refresh_token 喵~
	if err == nil || strings.Contains(err.Error(), secret) {
		// 报告 token 泄漏或缺少错误喵~
		t.Fatalf("RefreshOAuthToken() error = %v, leaks=%v", err, strings.Contains(err.Error(), secret))
	}
	// apiErr 用于检查 OAuthCode 和 RawData 脱敏喵~
	var apiErr *APIError
	// 喵~防御：必须能读取 APIError 喵~
	if !errors.As(err, &apiErr) {
		// 报告错误类型不符喵~
		t.Fatalf("error type = %T, want *APIError", err)
	}
	// 验证 OAuthCode 保留 invalid_grant 喵~
	if apiErr.OAuthCode != "invalid_grant" {
		// 报告 OAuthCode 不符喵~
		t.Fatalf("OAuthCode = %q, want invalid_grant", apiErr.OAuthCode)
	}
	// 验证 RawData 也不包含原始 secret 喵~
	if strings.Contains(string(apiErr.RawData), secret) {
		// 报告 RawData 泄漏喵~
		t.Fatalf("RawData leaks secret: %s", apiErr.RawData)
	}
	// 验证错误消息使用脱敏占位符喵~
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		// 报告消息没有脱敏标记喵~
		t.Fatalf("Message = %q, want redaction marker", apiErr.Message)
	}
}

// TestOAuthNilAndEmptyInputs 验证 nil 客户端、空 clientID、空设备码和空 refresh_token 都明确报错喵~
func TestOAuthNilAndEmptyInputs(t *testing.T) {
	// assertInvalid 是检查参数错误类别的测试辅助闭包喵~
	assertInvalid := func(t *testing.T, err error) {
		// 标记当前测试辅助调用位置喵~
		t.Helper()
		// apiErr 用于检查错误类别喵~
		var apiErr *APIError
		// 喵~防御：非法输入必须是 InvalidInput 类 APIError 喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindInvalidInput {
			// 报告参数错误分类不符喵~
			t.Fatalf("error = %v, kind=%v, want invalid input", err, apiErr)
		}
	}
	// nil 客户端调用设备码申请应安全返回参数错误喵~
	var nilClient *Client
	// 调用 nil 客户端设备码申请喵~
	_, err := nilClient.StartDeviceAuthorization(context.Background(), "client-abc", "")
	// 检查 nil 客户端错误喵~
	assertInvalid(t, err)
	// 调用 nil 客户端轮询应安全返回参数错误喵~
	_, err = nilClient.PollDeviceToken(context.Background(), "client-abc", DeviceCode{DeviceCode: "dev"})
	// 检查 nil 客户端错误喵~
	assertInvalid(t, err)
	// 调用 nil 客户端刷新应安全返回参数错误喵~
	_, err = nilClient.RefreshOAuthToken(context.Background(), "client-abc", "refresh")
	// 检查 nil 客户端错误喵~
	assertInvalid(t, err)
	// 创建无网络客户端用于空字段校验喵~
	client := NewClient("")
	// 空 clientID 的设备码申请应报错喵~
	_, err = client.StartDeviceAuthorization(context.Background(), "  ", "")
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 空 clientID 的轮询应报错喵~
	_, err = client.PollDeviceToken(context.Background(), "", DeviceCode{DeviceCode: "dev"})
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 空 device_code 的轮询应报错喵~
	_, err = client.PollDeviceToken(context.Background(), "client-abc", DeviceCode{DeviceCode: "  "})
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 空 clientID 的刷新应报错喵~
	_, err = client.RefreshOAuthToken(context.Background(), "", "refresh")
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 空 refresh_token 的刷新应报错喵~
	_, err = client.RefreshOAuthToken(context.Background(), "client-abc", "  ")
	// 检查错误类别喵~
	assertInvalid(t, err)
}
