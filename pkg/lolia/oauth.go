// 本文件实现 OAuth2 设备授权、轮询令牌和刷新令牌流程喵~
package lolia

// 导入本文件所需的上下文、JSON、HTTP 表单和时钟工具喵~
import (
	// context 用于传递取消、截止时间和单次请求超时喵~
	"context"
	// encoding/json 用于解析 OAuth JSON 响应喵~
	"encoding/json"
	// net/http 用于构造 OAuth POST 请求喵~
	"net/http"
	// net/url 用于编码表单参数喵~
	"net/url"
	// strings 用于清理和校验输入喵~
	"strings"
	// time 用于设备码轮询间隔和到期控制喵~
	"time"
)

// DeviceCode 是设备授权端点和轮询流程使用的设备码响应喵~
type DeviceCode struct {
	// DeviceCode 是轮询令牌时提交的设备码喵~
	DeviceCode string `json:"device_code"`
	// UserCode 是让用户在验证页面输入的短码喵~
	UserCode string `json:"user_code"`
	// VerificationURI 是用户完成授权的验证地址喵~
	VerificationURI string `json:"verification_uri"`
	// VerificationURIComplete 是可选的一次性直达验证地址喵~
	VerificationURIComplete string `json:"verification_uri_complete,omitempty"`
	// ExpiresIn 是设备码有效期，单位为秒喵~
	ExpiresIn int `json:"expires_in"`
	// Interval 是建议轮询间隔，单位为秒喵~
	Interval int `json:"interval"`
}

// TokenSet 是 OAuth2 令牌端点的原始响应喵~
type TokenSet struct {
	// AccessToken 是访问普通 API 的 OAuth2 令牌喵~
	AccessToken string `json:"access_token"`
	// TokenType 是令牌类型，通常为 Bearer 喵~
	TokenType string `json:"token_type"`
	// ExpiresIn 是访问令牌有效期，单位为秒喵~
	ExpiresIn int `json:"expires_in"`
	// RefreshToken 是刷新访问令牌的许可喵~
	RefreshToken string `json:"refresh_token"`
	// Scope 是服务端最终授予的权限范围喵~
	Scope string `json:"scope"`
}

// OAuthToken 是 TokenSet 的兼容别名喵~
type OAuthToken = TokenSet

// oauthErrorPayload 是 OAuth 端点的标准错误响应喵~
type oauthErrorPayload struct {
	// Error 是机器可读错误码，例如 authorization_pending 喵~
	Error string `json:"error"`
	// ErrorDescription 是可选的人类可读错误说明喵~
	ErrorDescription string `json:"error_description"`
}

// postOAuthForm 发送不带 Bearer 和 envelope 的 OAuth 表单请求喵~
func (c *Client) postOAuthForm(ctx context.Context, path string, form url.Values, secrets ...string) (int, []byte, *APIError) {
	// 喵~防御：nil 客户端不能发起 OAuth 请求喵~
	if c == nil {
		// 返回参数错误喵~
		return 0, nil, invalidInputError("nil client")
	}
	// 清理 nil context 喵~
	ctx = normalizeContext(ctx)
	// 构造 OAuth 端点地址喵~
	target, urlErr := c.buildURL(path, nil)
	// 喵~防御：基础 URL 无效时直接返回参数错误喵~
	if urlErr != nil {
		// 返回 URL 错误喵~
		return 0, nil, urlErr
	}
	// 把表单编码为 application/x-www-form-urlencoded 文本喵~
	encodedForm := form.Encode()
	// 使用调用方 context 创建 POST 请求喵~
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(encodedForm))
	// 喵~防御：请求构造失败时返回参数错误喵~
	if err != nil {
		// 返回参数错误喵~
		return 0, nil, invalidInputError("build OAuth request: " + err.Error())
	}
	// 设置 OAuth 表单媒体类型喵~
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// OAuth 端点返回 JSON 喵~
	req.Header.Set("Accept", "application/json")
	// OAuth 端点不携带客户端已保存的 Bearer 令牌喵~
	raw, sendErr := c.send(ctx, req, secrets...)
	// 喵~防御：传输错误或响应体超限时直接返回喵~
	if sendErr != nil {
		// 返回传输错误喵~
		return 0, nil, sendErr
	}
	// 返回 HTTP 状态和已有限读取的响应体喵~
	return raw.status, raw.body, nil
}

// oauthDecodeError 构造 OAuth JSON 解析错误喵~
func oauthDecodeError(status int, err error) *APIError {
	// 返回解析错误，不包含原始响应体喵~
	return &APIError{HTTPStatus: status, Kind: ErrorKindDecode, Message: "invalid OAuth JSON response: " + err.Error(), cause: ErrInvalidResponse}
}

// oauthInvalidResponseError 构造 OAuth 响应字段缺失错误喵~
func oauthInvalidResponseError(status int, message string) *APIError {
	// 返回解析错误并允许 errors.Is 识别无效响应喵~
	return &APIError{HTTPStatus: status, Kind: ErrorKindDecode, Message: message, cause: ErrInvalidResponse}
}

// oauthErrorFromBody 把 OAuth 错误响应归一化为已脱敏的 APIError 喵~
func oauthErrorFromBody(status int, body []byte, secrets ...string) *APIError {
	// payload 保存解析后的标准 OAuth 错误喵~
	var payload oauthErrorPayload
	// 尝试解析 error 和 error_description 喵~
	parseErr := json.Unmarshal(body, &payload)
	// 只有解析成功且 error 非空时才按标准 OAuth 错误处理喵~
	if parseErr == nil && strings.TrimSpace(payload.Error) != "" {
		// 清理 OAuth 错误码喵~
		code := strings.TrimSpace(payload.Error)
		// 优先使用 error_description 作为可读消息喵~
		message := strings.TrimSpace(payload.ErrorDescription)
		// 喵~防御：没有错误说明时至少返回错误码喵~
		if message == "" {
			// 使用 OAuth 错误码喵~
			message = code
		}
		// 返回带 OAuthCode、状态和脱敏 data 的错误喵~
		return &APIError{HTTPStatus: status, Kind: ErrorKindOAuth, OAuthCode: code, Message: redactSecrets(message, secrets...), RawData: redactRawData(body, secrets...)}
	}
	// 没有标准错误体时使用 HTTP 状态文本喵~
	message := statusMessage(status)
	// 喵~防御：2xx 响应没有 error 也没有可解析内容时按非法响应处理喵~
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		// 使用固定非法响应说明喵~
		message = "invalid OAuth response"
	}
	// 返回已脱敏的 OAuth 类错误喵~
	return &APIError{HTTPStatus: status, Kind: ErrorKindOAuth, Message: message, RawData: redactRawData(body, secrets...)}
}

// StartDeviceAuthorization 申请 OAuth2 设备码，scope 为空时使用最小默认权限喵~
func (c *Client) StartDeviceAuthorization(ctx context.Context, clientID string, scope string) (*DeviceCode, error) {
	// 清理 client_id 两侧空白喵~
	clientID = strings.TrimSpace(clientID)
	// 喵~防御：空 client_id 必须明确报错，不能偷偷使用内置 client_id 喵~
	if clientID == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("client_id is required")
	}
	// 清理调用方传入的 scope 两侧空白喵~
	scope = strings.TrimSpace(scope)
	// 喵~防御：scope 为空时使用默认的最小权限集合喵~
	if scope == "" {
		// 使用包级默认 scope 喵~
		scope = DefaultOAuthScope
	}
	// form 保存设备码申请表单喵~
	form := url.Values{}
	// 设置调用方的 client_id 喵~
	form.Set("client_id", clientID)
	// 设置调用方或默认的 scope 喵~
	form.Set("scope", scope)
	// 向设备授权端点发送表单请求喵~
	status, body, apiErr := c.postOAuthForm(ctx, "/oauth2/device/code", form)
	// 喵~防御：传输失败时直接返回错误喵~
	if apiErr != nil {
		// 返回传输错误喵~
		return nil, apiErr
	}
	// 喵~防御：非 2xx 必须按 OAuth 错误响应解析喵~
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		// 返回 OAuth 错误喵~
		return nil, oauthErrorFromBody(status, body)
	}
	// 喵~防御：2xx 空响应无法得到设备码喵~
	if strings.TrimSpace(string(body)) == "" {
		// 返回空数据错误喵~
		return nil, &APIError{HTTPStatus: status, Kind: ErrorKindEmptyData, Message: "empty device authorization response", cause: ErrEmptyData}
	}
	// code 保存解析后的设备授权响应喵~
	var code DeviceCode
	// 解析设备授权 JSON 喵~
	if err := json.Unmarshal(body, &code); err != nil {
		// 返回解析错误喵~
		return nil, oauthDecodeError(status, err)
	}
	// 喵~防御：缺少 device_code 时无法继续轮询喵~
	if strings.TrimSpace(code.DeviceCode) == "" {
		// 返回缺少必需字段错误喵~
		return nil, oauthInvalidResponseError(status, "device authorization response missing device_code")
	}
	// 返回设备码喵~
	return &code, nil
}

// requestOAuthToken 发送令牌表单并解析无 envelope 的 TokenSet 或 OAuth 错误喵~
func (c *Client) requestOAuthToken(ctx context.Context, form url.Values, secrets ...string) (*TokenSet, *APIError) {
	// 向 OAuth 令牌端点发送表单请求喵~
	status, body, apiErr := c.postOAuthForm(ctx, "/oauth2/token", form, secrets...)
	// 喵~防御：传输失败时直接返回错误喵~
	if apiErr != nil {
		// 返回传输错误喵~
		return nil, apiErr
	}
	// 喵~防御：空响应不能当作令牌成功结果喵~
	if strings.TrimSpace(string(body)) == "" {
		// 返回空数据错误喵~
		return nil, &APIError{HTTPStatus: status, Kind: ErrorKindEmptyData, Message: "empty OAuth token response", cause: ErrEmptyData}
	}
	// 喵~防御：非 2xx 必须先按 OAuth 错误体解析，保留 authorization_pending 等错误码喵~
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		// 返回 OAuth 错误喵~
		return nil, oauthErrorFromBody(status, body, secrets...)
	}
	// token 保存解析后的令牌响应喵~
	var token TokenSet
	// 解析令牌 JSON 喵~
	if err := json.Unmarshal(body, &token); err != nil {
		// 喵~防御：有些服务端可能用 2xx 返回 OAuth error，因此再检查一次错误体喵~
		var payload oauthErrorPayload
		// 只有能解析出非空 error 时才返回 OAuth 错误喵~
		if json.Unmarshal(body, &payload) == nil && strings.TrimSpace(payload.Error) != "" {
			// 返回 OAuth 错误喵~
			return nil, oauthErrorFromBody(status, body, secrets...)
		}
		// 返回解析错误喵~
		return nil, oauthDecodeError(status, err)
	}
	// 喵~防御：没有 access_token 的 2xx 响应不能当作成功令牌喵~
	if strings.TrimSpace(token.AccessToken) == "" {
		// 检查是否其实是 2xx 返回的 OAuth error 喵~
		var payload oauthErrorPayload
		// 只有能解析出非空 error 时才返回 OAuth 错误喵~
		if json.Unmarshal(body, &payload) == nil && strings.TrimSpace(payload.Error) != "" {
			// 返回 OAuth 错误喵~
			return nil, oauthErrorFromBody(status, body, secrets...)
		}
		// 返回缺少必需字段错误喵~
		return nil, oauthInvalidResponseError(status, "OAuth token response missing access_token")
	}
	// 返回令牌响应喵~
	return &token, nil
}

// deviceCodeExpiredError 构造本地设备码到期错误喵~
func deviceCodeExpiredError() *APIError {
	// 返回可被 errors.Is 判定为 ErrDeviceCodeExpired 的超时错误喵~
	return &APIError{Kind: ErrorKindTimeout, Message: ErrDeviceCodeExpired.Error(), OAuthCode: "expired_token", cause: ErrDeviceCodeExpired}
}

// currentTime 返回客户端可测试时钟的当前时间喵~
func (c *Client) currentTime() time.Time {
	// 喵~防御：nil 客户端也使用真实时钟避免 panic 喵~
	if c != nil && c.nowFn != nil {
		// 返回测试注入的时钟喵~
		return c.nowFn()
	}
	// 返回系统当前时间喵~
	return time.Now()
}

// wait 等待指定时长，支持调用方取消和测试注入的立即等待喵~
func (c *Client) wait(ctx context.Context, duration time.Duration) error {
	// 喵~防御：测试注入的等待函数存在时优先使用它喵~
	if c != nil && c.sleepFn != nil {
		// 返回测试等待函数的错误，通常为 nil 或 context 错误喵~
		return c.sleepFn(ctx, duration)
	}
	// 创建真实定时器喵~
	timer := time.NewTimer(duration)
	// 函数返回时停止定时器，避免泄漏资源喵~
	defer timer.Stop()
	// 等待定时器或调用方取消，谁先发生就返回谁喵~
	select {
	// 定时器到点时继续流程喵~
	case <-timer.C:
		// 等待正常完成喵~
		return nil
	// 调用方取消或 deadline 到点时返回 context 错误喵~
	case <-ctx.Done():
		// 返回调用方 context 的原因喵~
		return ctx.Err()
	}
}

// PollDeviceToken 按设备码的 interval/expires_in 轮询令牌，并处理标准 OAuth 错误喵~
func (c *Client) PollDeviceToken(ctx context.Context, clientID string, deviceCode DeviceCode) (*TokenSet, error) {
	// 喵~防御：nil 客户端不能轮询设备码喵~
	if c == nil {
		// 返回参数错误喵~
		return nil, invalidInputError("nil client")
	}
	// 清理 nil context 喵~
	ctx = normalizeContext(ctx)
	// 清理 client_id 两侧空白喵~
	clientID = strings.TrimSpace(clientID)
	// 喵~防御：空 client_id 必须明确报错，不能硬编码默认值喵~
	if clientID == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("client_id is required")
	}
	// 清理 device_code 两侧空白喵~
	deviceCodeValue := strings.TrimSpace(deviceCode.DeviceCode)
	// 喵~防御：空 device_code 不能发起轮询喵~
	if deviceCodeValue == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("device_code is required")
	}
	// intervalSeconds 保存校验后的轮询间隔秒数喵~
	intervalSeconds := deviceCode.Interval
	// 喵~防御：非正间隔回退 RFC 8628 建议的 5 秒喵~
	if intervalSeconds <= 0 {
		// 使用默认间隔喵~
		intervalSeconds = 5
	}
	// expiresSeconds 保存校验后的设备码有效期秒数喵~
	expiresSeconds := deviceCode.ExpiresIn
	// 喵~防御：非正有效期回退参考实现的 900 秒喵~
	if expiresSeconds <= 0 {
		// 使用默认有效期喵~
		expiresSeconds = 900
	}
	// interval 是当前轮询等待时长喵~
	interval := time.Duration(intervalSeconds) * time.Second
	// 喵~防御：极大秒数转换为 Duration 可能溢出，溢出时回退 5 秒喵~
	if interval <= 0 {
		// 使用安全默认间隔喵~
		interval = 5 * time.Second
	}
	// expires 是设备码总有效期喵~
	expires := time.Duration(expiresSeconds) * time.Second
	// 喵~防御：极大有效期转换溢出时回退 900 秒喵~
	if expires <= 0 {
		// 使用安全默认有效期喵~
		expires = 900 * time.Second
	}
	// deadline 是本次轮询的本地截止时间喵~
	deadline := c.currentTime().Add(expires)
	// 轮询直到成功、收到终止错误或本地到期喵~
	for {
		// 计算距离设备码到期的剩余时间喵~
		remaining := deadline.Sub(c.currentTime())
		// 喵~防御：已经超过 expires_in 时不再发送请求喵~
		if remaining <= 0 {
			// 返回本地设备码过期错误喵~
			return nil, deviceCodeExpiredError()
		}
		// waitFor 默认使用当前轮询间隔喵~
		waitFor := interval
		// 喵~防御：最后一次等待不能超过剩余有效期喵~
		if waitFor > remaining {
			// 缩短为剩余时间喵~
			waitFor = remaining
		}
		// 等待下一次轮询，支持调用方取消喵~
		if err := c.wait(ctx, waitFor); err != nil {
			// 返回已分类的取消或超时错误喵~
			return nil, classifyTransportError(ctx, err)
		}
		// 喵~防御：等待期间可能已到达设备码到期时间，不能继续请求喵~
		if !c.currentTime().Before(deadline) {
			// 返回本地设备码过期错误喵~
			return nil, deviceCodeExpiredError()
		}
		// form 保存设备码令牌请求表单喵~
		form := url.Values{}
		// 设置设备码授权类型喵~
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		// 设置设备码喵~
		form.Set("device_code", deviceCodeValue)
		// 设置调用方 client_id 喵~
		form.Set("client_id", clientID)
		// 向令牌端点请求令牌，并传入设备码用于错误脱敏喵~
		token, apiErr := c.requestOAuthToken(ctx, form, deviceCodeValue)
		// 喵~防御：令牌请求失败时按 OAuthCode 分支处理喵~
		if apiErr != nil {
			// 喵~防御：非 OAuth 业务错误直接返回，不参与轮询判断喵~
			if apiErr.OAuthCode == "" {
				// 返回传输或解析错误喵~
				return nil, apiErr
			}
			// 按标准设备码轮询错误码分支处理喵~
			switch apiErr.OAuthCode {
			// 用户尚未完成授权，继续下一轮喵~
			case "authorization_pending":
				// 继续轮询喵~
				continue
			// 服务端要求放慢轮询，增加 5 秒喵~
			case "slow_down":
				// 按 RFC 8628 增加轮询间隔喵~
				interval += 5 * time.Second
				// 继续轮询喵~
				continue
			// 用户拒绝授权，返回可判定哨兵错误喵~
			case "access_denied":
				// 设置底层原因供 errors.Is 使用喵~
				apiErr.cause = ErrAccessDenied
				// 返回拒绝授权错误喵~
				return nil, apiErr
			// 服务端确认设备码过期，返回可判定哨兵错误喵~
			case "expired_token":
				// 设置底层原因供 errors.Is 使用喵~
				apiErr.cause = ErrDeviceCodeExpired
				// 返回设备码过期错误喵~
				return nil, apiErr
			// 授权许可无效，返回可判定哨兵错误喵~
			case "invalid_grant":
				// 设置底层原因供 errors.Is 使用喵~
				apiErr.cause = ErrOAuthInvalidGrant
				// 返回无效授权错误喵~
				return nil, apiErr
			// 其他 OAuth 错误直接返回给调用方喵~
			default:
				// 返回带 OAuthCode 的原始错误喵~
				return nil, apiErr
			}
		}
		// 返回成功令牌喵~
		return token, nil
	}
}

// RefreshOAuthToken 使用 refresh_token 换取新访问令牌，响应未返回新 refresh_token 时保留旧值喵~
func (c *Client) RefreshOAuthToken(ctx context.Context, clientID string, refreshToken string) (*TokenSet, error) {
	// 清理 client_id 两侧空白喵~
	clientID = strings.TrimSpace(clientID)
	// 喵~防御：空 client_id 必须明确报错，不能硬编码默认值喵~
	if clientID == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("client_id is required")
	}
	// 清理 refresh_token 两侧空白喵~
	refreshToken = strings.TrimSpace(refreshToken)
	// 喵~防御：空 refresh_token 无法刷新令牌喵~
	if refreshToken == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("refresh_token is required")
	}
	// form 保存刷新令牌请求表单喵~
	form := url.Values{}
	// 设置 refresh_token 授权类型喵~
	form.Set("grant_type", "refresh_token")
	// 设置调用方 client_id 喵~
	form.Set("client_id", clientID)
	// 设置旧 refresh_token 喵~
	form.Set("refresh_token", refreshToken)
	// 请求新令牌，并把旧 refresh_token 作为脱敏敏感值喵~
	token, apiErr := c.requestOAuthToken(ctx, form, refreshToken)
	// 喵~防御：刷新失败时直接返回错误喵~
	if apiErr != nil {
		// 返回刷新错误喵~
		return nil, apiErr
	}
	// 喵~防御：服务端未返回新 refresh_token 时保留调用方旧值，避免后续无法刷新喵~
	if strings.TrimSpace(token.RefreshToken) == "" {
		// 保留旧 refresh_token 喵~
		token.RefreshToken = refreshToken
	}
	// 返回新令牌集合喵~
	return token, nil
}
