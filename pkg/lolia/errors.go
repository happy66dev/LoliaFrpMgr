// 本文件定义客户端错误类型、错误类别和可判定的哨兵错误喵~
package lolia

// 导入本文件所需的 JSON、错误和格式化工具喵~
import (
	// encoding/json 用于保留失败响应的原始 data 喵~
	"encoding/json"
	// errors 用于创建哨兵错误喵~
	"errors"
	// fmt 用于格式化错误文本喵~
	"fmt"
	// strings 用于清理错误消息喵~
	"strings"
)

// ErrorKind 表示错误类别，调用方可用它区分传输、业务与解析问题喵~
type ErrorKind string

// 定义稳定的错误类别字符串喵~
const (
	// ErrorKindUnknown 表示尚未分类的错误喵~
	ErrorKindUnknown ErrorKind = "unknown"
	// ErrorKindInvalidInput 表示调用参数或客户端配置无效喵~
	ErrorKindInvalidInput ErrorKind = "invalid_input"
	// ErrorKindNetwork 表示网络连接失败喵~
	ErrorKindNetwork ErrorKind = "network"
	// ErrorKindTimeout 表示请求或设备码流程超时喵~
	ErrorKindTimeout ErrorKind = "timeout"
	// ErrorKindCanceled 表示调用方主动取消了 context 喵~
	ErrorKindCanceled ErrorKind = "canceled"
	// ErrorKindHTTP 表示 HTTP 状态码不在 2xx 范围喵~
	ErrorKindHTTP ErrorKind = "http"
	// ErrorKindBusiness 表示 HTTP 成功但 envelope 的业务 code 不在 2xx 范围喵~
	ErrorKindBusiness ErrorKind = "business"
	// ErrorKindDecode 表示响应 JSON 或 Base64 无法解析喵~
	ErrorKindDecode ErrorKind = "decode"
	// ErrorKindEmptyData 表示成功响应缺少必需的数据喵~
	ErrorKindEmptyData ErrorKind = "empty_data"
	// ErrorKindResponseTooLarge 表示响应体超过读取上限喵~
	ErrorKindResponseTooLarge ErrorKind = "response_too_large"
	// ErrorKindOAuth 表示 OAuth2 设备码或令牌端点返回错误喵~
	ErrorKindOAuth ErrorKind = "oauth"
	// ErrorKindPagination 表示分页出现停滞或超过安全页数喵~
	ErrorKindPagination ErrorKind = "pagination"
)

// 定义可供 errors.Is 判定的哨兵错误喵~
var (
	// ErrOAuthCheckinUnsupported 表示 OAuth2 令牌不允许调用签到接口喵~
	ErrOAuthCheckinUnsupported = errors.New("lolia: check-in is only supported with a legacy JWT")
	// ErrEmptyData 表示成功响应缺少必需数据或数据为 null 喵~
	ErrEmptyData = errors.New("lolia: response data is missing or null")
	// ErrInvalidResponse 表示成功响应格式不合法喵~
	ErrInvalidResponse = errors.New("lolia: invalid response")
	// ErrResponseTooLarge 表示响应体超过客户端限制喵~
	ErrResponseTooLarge = errors.New("lolia: response body exceeds configured limit")
	// ErrPaginationStalled 表示分页返回的条目全部重复喵~
	ErrPaginationStalled = errors.New("lolia: pagination returned no new items")
	// ErrTooManyPages 表示分页超过最大安全页数喵~
	ErrTooManyPages = errors.New("lolia: pagination exceeded the maximum page count")
	// ErrDeviceCodeExpired 表示设备授权码已过期喵~
	ErrDeviceCodeExpired = errors.New("lolia: device authorization expired")
	// ErrAccessDenied 表示用户在设备授权页面拒绝授权喵~
	ErrAccessDenied = errors.New("lolia: authorization denied")
	// ErrOAuthInvalidGrant 表示 OAuth 授权许可无效喵~
	ErrOAuthInvalidGrant = errors.New("lolia: invalid OAuth grant")
)

// APIError 是 API 请求失败时返回的统一错误类型喵~
type APIError struct {
	// HTTPStatus 是实际 HTTP 状态码，传输失败时为 0 喵~
	HTTPStatus int
	// Code 是 envelope 业务码；业务码缺失时回退为 HTTP 状态码喵~
	Code int
	// Message 是已脱敏的面向调用方错误消息喵~
	Message string
	// Kind 是稳定的错误类别喵~
	Kind ErrorKind
	// RawData 是失败 envelope 的原始 data，已对已知令牌脱敏喵~
	RawData json.RawMessage
	// OAuthCode 是 OAuth 错误响应中的 error 字段喵~
	OAuthCode string
	// cause 保存可被 errors.Is/As 判定的底层原因喵~
	cause error
}

// Error 返回不包含访问令牌的错误文本喵~
func (e *APIError) Error() string {
	// 喵~防御：nil 错误对象也要给出可读文本喵~
	if e == nil {
		// 返回固定的空错误说明喵~
		return "lolia: <nil error>"
	}
	// 没有设置类别时回退到未知类别喵~
	kind := e.Kind
	// 喵~防御：空 Kind 会让错误文本难以辨认，因此补默认值喵~
	if kind == "" {
		// 使用未知类别喵~
		kind = ErrorKindUnknown
	}
	// 清理消息两侧空白喵~
	message := strings.TrimSpace(e.Message)
	// 喵~防御：空消息也要避免输出只有前缀的难读文本喵~
	if message == "" {
		// 使用通用失败说明喵~
		message = "request failed"
	}
	// 返回包含类别、HTTP 状态、业务码和脱敏消息的错误文本喵~
	return fmt.Sprintf("lolia: %s (http=%d, code=%d): %s", kind, e.HTTPStatus, e.Code, message)
}

// Unwrap 返回底层原因，使 errors.Is 可以识别超时、取消和设备码错误喵~
func (e *APIError) Unwrap() error {
	// 喵~防御：nil 错误对象没有底层原因喵~
	if e == nil {
		// 返回 nil 喵~
		return nil
	}
	// 返回保存的底层原因喵~
	return e.cause
}

// invalidInputError 构造参数错误喵~
func invalidInputError(message string) *APIError {
	// 返回统一类别的参数错误喵~
	return &APIError{Kind: ErrorKindInvalidInput, Message: message}
}
