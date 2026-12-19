// 本文件实现普通 envelope 请求、错误归一化、响应体上限和令牌脱敏喵~
package lolia

// 导入本文件所需的上下文、JSON、网络和 HTTP 工具喵~
import (
	// bytes 用于比较和复制响应数据喵~
	"bytes"
	// context 用于传递取消与超时信号喵~
	"context"
	// encoding/json 用于解码 envelope 和业务 data 喵~
	"encoding/json"
	// errors 用于识别 context 和网络错误喵~
	"errors"
	// fmt 用于生成带状态码的错误消息喵~
	"fmt"
	// io 用于有限读取响应体喵~
	"io"
	// net 用于识别网络超时错误喵~
	"net"
	// net/http 用于构造 HTTP 请求和状态文本喵~
	"net/http"
	// net/url 用于编码查询参数和转义令牌喵~
	"net/url"
	// strconv 用于把字符串业务码转换为整数喵~
	"strconv"
	// strings 用于清理错误文本喵~
	"strings"
)

// defaultHTTPClient 是未注入客户端时使用的默认 HTTP 客户端喵~
var defaultHTTPClient = &http.Client{Timeout: DefaultTimeout}

// flexibleCode 允许 envelope 的 code 是整数或字符串数字喵~
type flexibleCode struct {
	// value 是解析后的整数业务码喵~
	value int
	// present 表示响应中是否出现了非空 code 喵~
	present bool
}

// UnmarshalJSON 解析整数、字符串数字、空字符串或 null 形式的业务码喵~
func (c *flexibleCode) UnmarshalJSON(data []byte) error {
	// 喵~防御：nil 接收者不能安全写入解析结果喵~
	if c == nil {
		// 返回明确错误而不是 panic 喵~
		return errors.New("nil flexible code")
	}
	// 清理 JSON token 两侧空白喵~
	raw := strings.TrimSpace(string(data))
	// 喵~防御：空值或 null 表示 envelope 没有业务码喵~
	if raw == "" || raw == "null" {
		// 清空旧值喵~
		c.value = 0
		// 标记没有业务码喵~
		c.present = false
		// 解析成功返回喵~
		return nil
	}
	// 字符串形式需要先去引号再解析整数喵~
	if raw[0] == '"' {
		// text 保存解码后的字符串业务码喵~
		var text string
		// 解析 JSON 字符串喵~
		if err := json.Unmarshal(data, &text); err != nil {
			// 喵~防御：非法 JSON 字符串要原样报错喵~
			return err
		}
		// 清理字符串两侧空白喵~
		text = strings.TrimSpace(text)
		// 喵~防御：空字符串按缺省 code 处理喵~
		if text == "" {
			// 清空旧值喵~
			c.value = 0
			// 标记没有业务码喵~
			c.present = false
			// 解析成功返回喵~
			return nil
		}
		// 把字符串数字转换为 int 喵~
		value, err := strconv.Atoi(text)
		// 喵~防御：非整数或溢出必须报解码错误喵~
		if err != nil {
			// 返回带原始 code 的错误，不包含任何令牌喵~
			return fmt.Errorf("invalid envelope code %q: %w", text, err)
		}
		// 保存解析后的业务码喵~
		c.value = value
		// 标记业务码存在喵~
		c.present = true
		// 解析成功返回喵~
		return nil
	}
	// 数字形式必须也是合法整数喵~
	value, err := strconv.Atoi(raw)
	// 喵~防御：小数、布尔或非法数字不能静默当作成功喵~
	if err != nil {
		// 返回带原始 code 的解码错误喵~
		return fmt.Errorf("invalid envelope code %q: %w", raw, err)
	}
	// 保存解析后的业务码喵~
	c.value = value
	// 标记业务码存在喵~
	c.present = true
	// 解析成功返回喵~
	return nil
}

// envelope 是普通 API 响应的统一包装喵~
type envelope struct {
	// Code 是兼容整数和字符串数字的业务码喵~
	Code flexibleCode `json:"code"`
	// Msg 是优先使用的服务端消息喵~
	Msg string `json:"msg"`
	// Message 是兼容旧消息字段的服务端文本喵~
	Message string `json:"message"`
	// Data 是保留原始 JSON 的业务数据喵~
	Data json.RawMessage `json:"data"`
	// httpStatus 是实际 HTTP 状态码，不参与 JSON 编解码喵~
	httpStatus int
}

// codeValue 返回业务码，未出现时返回 0 喵~
func (e envelope) codeValue() int {
	// 喵~防御：缺省 code 不应被误认为业务失败喵~
	if !e.Code.present {
		// 用 0 表示没有业务码喵~
		return 0
	}
	// 返回解析后的业务码喵~
	return e.Code.value
}

// envelopeMessage 按 msg、message 的顺序返回非空消息喵~
func envelopeMessage(e envelope) string {
	// 喵~防御：优先使用 msg，只有它为空才回退 message 喵~
	if message := strings.TrimSpace(e.Msg); message != "" {
		// 返回 msg 喵~
		return message
	}
	// 喵~防御：msg 缺失时使用 message 兼容字段喵~
	if message := strings.TrimSpace(e.Message); message != "" {
		// 返回 message 喵~
		return message
	}
	// 两种消息都为空时返回空串喵~
	return ""
}

// normalizeContext 把 nil context 转为 Background，避免调用方空指针 panic 喵~
func normalizeContext(ctx context.Context) context.Context {
	// 喵~防御：nil context 采用可取消但当前不取消的后台上下文喵~
	if ctx == nil {
		// 返回标准后台上下文喵~
		return context.Background()
	}
	// 返回调用方提供的上下文喵~
	return ctx
}

// effectiveBaseURL 返回清理后的基础地址喵~
func (c *Client) effectiveBaseURL() string {
	// 喵~防御：nil 客户端也回退默认地址，便于后续返回清晰错误喵~
	if c == nil {
		// 返回默认基础地址喵~
		return DefaultBaseURL
	}
	// 清理调用方配置的地址喵~
	baseURL := strings.TrimSpace(c.BaseURL)
	// 喵~防御：空地址回退官方默认地址喵~
	if baseURL == "" {
		// 返回默认基础地址喵~
		return DefaultBaseURL
	}
	// 返回调用方配置的地址喵~
	return baseURL
}

// buildURL 拼接基础地址、已转义路径和查询参数喵~
func (c *Client) buildURL(escapedPath string, query url.Values) (string, *APIError) {
	// 取得有效基础地址喵~
	baseURL := c.effectiveBaseURL()
	// 解析基础地址喵~
	base, err := url.Parse(baseURL)
	// 喵~防御：基础地址必须是合法的 HTTP 或 HTTPS URL 喵~
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") || base.RawQuery != "" || base.Fragment != "" {
		// 返回参数错误而不回显可能含敏感信息的 URL 喵~
		return "", invalidInputError("invalid BaseURL")
	}
	// 喵~防御：内部路径必须以斜杠开头，避免拼出错误主机路径喵~
	if !strings.HasPrefix(escapedPath, "/") {
		// 补上路径分隔符喵~
		escapedPath = "/" + escapedPath
	}
	// 拼接已转义路径，保留调用方传入的 PathEscape 结果喵~
	target, err := url.Parse(strings.TrimRight(baseURL, "/") + escapedPath)
	// 喵~防御：拼接后的 URL 也必须可解析喵~
	if err != nil {
		// 返回参数错误喵~
		return "", invalidInputError("invalid request URL")
	}
	// 喵~防御：查询参数只通过 url.Values 编码，避免手工拼接错误喵~
	if query != nil {
		// 编码并写入查询字符串喵~
		target.RawQuery = query.Encode()
	}
	// 返回最终 URL 字符串喵~
	return target.String(), nil
}

// rawResponse 保存 HTTP 状态码和有限读取后的响应体喵~
type rawResponse struct {
	// status 是 HTTP 状态码喵~
	status int
	// body 是已读取的响应体字节喵~
	body []byte
}

// responseLimit 返回有效的响应体字节上限喵~
func (c *Client) responseLimit() int64 {
	// 喵~防御：nil 或非正配置回退默认上限喵~
	if c == nil || c.MaxResponseBytes <= 0 {
		// 返回默认上限喵~
		return DefaultMaxResponseBytes
	}
	// 返回调用方配置的上限喵~
	return c.MaxResponseBytes
}

// send 发送一次 HTTP 请求，统一处理超时、取消、网络失败、响应体上限和关闭喵~
func (c *Client) send(parent context.Context, req *http.Request, secrets ...string) (*rawResponse, *APIError) {
	// 喵~防御：nil 客户端不能发送请求喵~
	if c == nil {
		// 返回参数错误喵~
		return nil, invalidInputError("nil client")
	}
	// 清理 parent context，保证后续可安全读取 Err 喵~
	parent = normalizeContext(parent)
	// 为本次 HTTP 请求设置独立的 30 秒上限喵~
	requestCtx, cancel := context.WithTimeout(parent, DefaultTimeout)
	// 请求结束后释放超时资源喵~
	defer cancel()
	// 用单次请求上下文克隆请求，保留原方法、头和 body 喵~
	req = req.WithContext(requestCtx)
	// 选择调用方注入的 HTTP 客户端喵~
	httpClient := c.HTTPClient
	// 喵~防御：未注入客户端时使用默认 30 秒超时客户端喵~
	if httpClient == nil {
		// 使用包级默认客户端喵~
		httpClient = defaultHTTPClient
	}
	// 执行请求并取得响应喵~
	response, err := httpClient.Do(req)
	// 喵~防御：请求失败时区分取消、超时和普通网络错误喵~
	if err != nil {
		// 如果 CheckRedirect 失败仍可能返回非空响应，及时关闭它喵~
		if response != nil && response.Body != nil {
			// 关闭响应体防止连接泄漏喵~
			_ = response.Body.Close()
		}
		// 返回已分类且已脱敏的传输错误喵~
		return nil, classifyTransportError(parent, err, secrets...)
	}
	// 函数返回时关闭响应体，保证连接可复用喵~
	defer response.Body.Close()
	// 读取响应体，但最多读取上限加一字节以检测超限喵~
	body, readErr := io.ReadAll(io.LimitReader(response.Body, c.responseLimit()+1))
	// 喵~防御：读取 body 也可能因取消、超时或连接中断而失败喵~
	if readErr != nil {
		// 对读取错误按同样的传输规则分类喵~
		apiErr := classifyTransportError(parent, readErr, secrets...)
		// 尽量保留已经拿到的 HTTP 状态码喵~
		apiErr.HTTPStatus = response.StatusCode
		// 返回带状态码的错误喵~
		return nil, apiErr
	}
	// 喵~防御：超过上限时立即报错，避免无界读取耗尽内存喵~
	if int64(len(body)) > c.responseLimit() {
		// 返回明确的大小限制错误喵~
		return nil, &APIError{HTTPStatus: response.StatusCode, Kind: ErrorKindResponseTooLarge, Message: "response body exceeds configured limit", cause: ErrResponseTooLarge}
	}
	// 返回状态码和已读取的响应体喵~
	return &rawResponse{status: response.StatusCode, body: body}, nil
}

// classifyTransportError 把 context 和网络错误转换为稳定的 APIError 类别喵~
func classifyTransportError(parent context.Context, err error, secrets ...string) *APIError {
	// 默认按普通网络错误处理喵~
	kind := ErrorKindNetwork
	// 喵~防御：优先识别调用方主动取消，不能被误判为超时喵~
	if errors.Is(parent.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
		// 标记为取消喵~
		kind = ErrorKindCanceled
	} else if errors.Is(parent.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) { // 继续检查调用方或请求超时喵~
		// 喵~防御：调用方 deadline 或单次请求超时都归为超时喵~
		kind = ErrorKindTimeout
	} else { // 没有 context 信号时检查 net.Error 超时接口喵~
		// timeoutErr 用于检查实现 net.Error 的超时错误喵~
		var timeoutErr net.Error
		// 喵~防御：部分自定义 Transport 只通过 net.Error.Timeout 暴露超时喵~
		if errors.As(err, &timeoutErr) && timeoutErr.Timeout() {
			// 标记为超时喵~
			kind = ErrorKindTimeout
		}
	}
	// 清理错误消息中的已知令牌喵~
	message := redactSecrets(err.Error(), secrets...)
	// 返回带底层原因的 APIError 喵~
	return &APIError{Kind: kind, Message: message, cause: err}
}

// statusMessage 返回 HTTP 状态文本，缺失时回退为数字状态文本喵~
func statusMessage(status int) string {
	// 查询标准库状态文本喵~
	text := http.StatusText(status)
	// 喵~防御：未知状态没有标准文本时给出可读数字喵~
	if text == "" {
		// 返回包含状态码的兜底文本喵~
		return fmt.Sprintf("HTTP %d", status)
	}
	// 返回标准状态文本喵~
	return text
}

// redactSecrets 替换错误文本中的已知令牌及其 URL 转义形式喵~
func redactSecrets(text string, secrets ...string) string {
	// result 保存逐步脱敏后的文本喵~
	result := text
	// 逐个替换调用方声明的敏感值喵~
	for _, secret := range secrets {
		// 清理敏感值两侧空白喵~
		secret = strings.TrimSpace(secret)
		// 喵~防御：空敏感值不能用于替换，否则会破坏所有文本喵~
		if secret == "" {
			// 跳过空值喵~
			continue
		}
		// 替换原始令牌文本喵~
		result = strings.ReplaceAll(result, secret, "[REDACTED]")
		// 替换查询参数形式转义后的令牌喵~
		result = strings.ReplaceAll(result, url.QueryEscape(secret), "[REDACTED]")
		// 替换路径参数形式转义后的令牌喵~
		result = strings.ReplaceAll(result, url.PathEscape(secret), "[REDACTED]")
	}
	// 返回脱敏后的文本喵~
	return result
}

// redactRawData 复制失败 data，并替换其中可能回显的令牌喵~
func redactRawData(raw json.RawMessage, secrets ...string) json.RawMessage {
	// 喵~防御：没有 data 时返回 nil，避免把空片段当成有效 JSON 喵~
	if len(raw) == 0 {
		// 返回 nil 喵~
		return nil
	}
	// 复制并脱敏，避免修改响应原始切片喵~
	return json.RawMessage(redactSecrets(string(bytes.Clone(raw)), secrets...))
}

// isEmptyData 判断成功响应是否缺少 data 或 data 为 null 喵~
func isEmptyData(raw json.RawMessage) bool {
	// 清理 JSON 片段两侧空白喵~
	trimmed := bytes.TrimSpace(raw)
	// 喵~防御：缺失、空片段和 JSON null 都视为没有数据喵~
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

// decodeAPIError 把成功 envelope 的 JSON 解码失败转换为 APIError 喵~
func decodeAPIError(env envelope, err error) *APIError {
	// 返回解析错误，不携带可能含敏感数据的原始 body 喵~
	return &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindDecode, Message: "invalid JSON response: " + err.Error(), cause: ErrInvalidResponse}
}

// emptyResponseDataError 构造成功但缺少必需数据的错误喵~
func emptyResponseDataError(env envelope) *APIError {
	// 返回带状态码和业务码的空数据错误喵~
	return &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindEmptyData, Message: "response data is missing or null", RawData: redactRawData(env.Data), cause: ErrEmptyData}
}

// decodeRequired 解码必需的 data 对象，缺失或 null 时返回可判定错误喵~
func decodeRequired[T any](env envelope) (T, error) {
	// zero 用于失败时返回类型零值喵~
	var zero T
	// 喵~防御：成功 envelope 没有 data 时不能静默返回零值对象喵~
	if isEmptyData(env.Data) {
		// 返回带哨兵原因的空数据错误喵~
		return zero, emptyResponseDataError(env)
	}
	// out 保存解码后的业务对象喵~
	var out T
	// 解析 envelope 中的 data JSON 喵~
	if err := json.Unmarshal(env.Data, &out); err != nil {
		// 返回统一解析错误喵~
		return zero, decodeAPIError(env, err)
	}
	// 返回解码后的业务对象喵~
	return out, nil
}

// doAPI 发送普通 API 请求，并统一处理 HTTP 状态、业务码、错误数据和脱敏喵~
func (c *Client) doAPI(ctx context.Context, method string, escapedPath string, query url.Values, body any) (envelope, error) {
	// zero 用于失败时返回零值 envelope 喵~
	var zero envelope
	// 喵~防御：nil 客户端不能发起请求喵~
	if c == nil {
		// 返回参数错误喵~
		return zero, invalidInputError("nil client")
	}
	// 清理 nil context 喵~
	ctx = normalizeContext(ctx)
	// 构造包含查询参数的最终 URL 喵~
	target, urlErr := c.buildURL(escapedPath, query)
	// 喵~防御：URL 配置错误时直接返回，不发送请求喵~
	if urlErr != nil {
		// 返回参数错误喵~
		return zero, urlErr
	}
	// bodyBytes 保存序列化后的 JSON 请求体喵~
	var bodyBytes []byte
	// bodyReader 是传给 HTTP 请求的读取器喵~
	var bodyReader io.Reader
	// 只有调用方明确提供 body 时才做 JSON 编码喵~
	if body != nil {
		// 序列化请求体喵~
		encoded, err := json.Marshal(body)
		// 喵~防御：不可序列化的请求体要返回参数错误，不能发送空 body 喵~
		if err != nil {
			// 返回序列化错误，不回显请求内容喵~
			return zero, invalidInputError("encode request body: " + err.Error())
		}
		// 保存序列化结果喵~
		bodyBytes = encoded
		// 为请求创建字节读取器喵~
		bodyReader = bytes.NewReader(bodyBytes)
	}
	// 使用调用方 context 构造请求喵~
	req, err := http.NewRequestWithContext(ctx, method, target, bodyReader)
	// 喵~防御：非法 HTTP 方法或 URL 在这里报参数错误喵~
	if err != nil {
		// 返回参数错误喵~
		return zero, invalidInputError("build request: " + err.Error())
	}
	// 普通 API 期望 JSON 响应喵~
	req.Header.Set("Accept", "application/json")
	// 只有存在请求体时设置 JSON Content-Type 喵~
	if body != nil {
		// 设置请求体媒体类型喵~
		req.Header.Set("Content-Type", "application/json")
	}
	// 取得一致的令牌快照喵~
	token, _ := c.tokenSnapshot()
	// 喵~防御：只有非空令牌才添加 Authorization，不记录 token 喵~
	if token != "" {
		// 使用标准 Bearer 方案喵~
		req.Header.Set("Authorization", "Bearer "+token)
	}
	// 发送请求并读取有上限的响应喵~
	raw, sendErr := c.send(ctx, req, token)
	// 喵~防御：传输层失败直接返回已分类错误喵~
	if sendErr != nil {
		// 返回传输错误喵~
		return zero, sendErr
	}
	// 清理响应体两侧空白喵~
	trimmed := bytes.TrimSpace(raw.body)
	// 喵~防御：空响应不能静默当成成功对象喵~
	if len(trimmed) == 0 {
		// 2xx 空响应按缺少数据错误处理喵~
		if raw.status >= http.StatusOK && raw.status < http.StatusMultipleChoices {
			// 返回空数据错误喵~
			return zero, &APIError{HTTPStatus: raw.status, Kind: ErrorKindEmptyData, Message: "empty response body", cause: ErrEmptyData}
		}
		// 非 2xx 空响应按 HTTP 错误处理喵~
		return zero, &APIError{HTTPStatus: raw.status, Code: raw.status, Kind: ErrorKindHTTP, Message: statusMessage(raw.status)}
	}
	// parsed 保存解码后的 envelope 喵~
	var parsed envelope
	// 解析统一响应包装喵~
	if err := json.Unmarshal(raw.body, &parsed); err != nil {
		// 喵~防御：2xx 的非法 JSON 返回解析错误，不把原始 body 放进错误文本喵~
		if raw.status >= http.StatusOK && raw.status < http.StatusMultipleChoices {
			// 返回解析错误喵~
			return zero, &APIError{HTTPStatus: raw.status, Kind: ErrorKindDecode, Message: "invalid JSON response: " + err.Error(), cause: ErrInvalidResponse}
		}
		// 非 2xx 的非法 JSON 仍优先报告 HTTP 错误喵~
		return zero, &APIError{HTTPStatus: raw.status, Code: raw.status, Kind: ErrorKindHTTP, Message: statusMessage(raw.status)}
	}
	// 记录实际 HTTP 状态码供后续解析错误使用喵~
	parsed.httpStatus = raw.status
	// 喵~防御：HTTP 非 2xx 始终返回 HTTP 类 APIError，即使 envelope 的 code 是 2xx 喵~
	if raw.status < http.StatusOK || raw.status >= http.StatusMultipleChoices {
		// 业务码存在时保留 envelope code，否则回退 HTTP 状态码喵~
		code := raw.status
		// 只有 envelope 明确给出 code 时才覆盖回退值喵~
		if parsed.Code.present {
			// 保存业务码喵~
			code = parsed.Code.value
		}
		// 选择 msg 或 message，缺失时回退状态文本喵~
		message := envelopeMessage(parsed)
		// 喵~防御：错误消息为空时使用 HTTP 状态文本喵~
		if message == "" {
			// 回退标准状态文本喵~
			message = statusMessage(raw.status)
		}
		// 返回已脱敏的 HTTP 错误和失败 data 喵~
		return zero, &APIError{HTTPStatus: raw.status, Code: code, Kind: ErrorKindHTTP, Message: redactSecrets(message, token), RawData: redactRawData(parsed.Data, token)}
	}
	// 喵~防御：HTTP 2xx 但业务码非 2xx 时返回业务类 APIError 喵~
	if parsed.Code.present && (parsed.Code.value < http.StatusOK || parsed.Code.value >= http.StatusMultipleChoices) {
		// 选择 msg 或 message，缺失时回退状态文本喵~
		message := envelopeMessage(parsed)
		// 喵~防御：业务错误消息为空时使用 HTTP 状态文本喵~
		if message == "" {
			// 回退标准状态文本喵~
			message = statusMessage(raw.status)
		}
		// 返回已脱敏的业务错误并保留失败 data 喵~
		return zero, &APIError{HTTPStatus: raw.status, Code: parsed.Code.value, Kind: ErrorKindBusiness, Message: redactSecrets(message, token), RawData: redactRawData(parsed.Data, token)}
	}
	// 返回成功的 envelope 喵~
	return parsed, nil
}
