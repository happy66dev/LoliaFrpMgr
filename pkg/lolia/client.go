// Package lolia 提供 Lolia FRP 的 Go API 客户端喵~
package lolia

// 导入本文件所需的上下文、HTTP、字符串、锁和时钟工具喵~
import (
	// context 用于保存可测试的等待函数签名喵~
	"context"
	// net/http 用于注入 HTTP 客户端喵~
	"net/http"
	// strings 用于清理和检查 token 喵~
	"strings"
	// sync 用于保护客户端令牌喵~
	"sync"
	// time 用于默认超时与可测试时钟喵~
	"time"
)

// 定义默认地址、超时、响应上限和 OAuth 默认 scope 喵~
const (
	// DefaultBaseURL 是 Lolia API 的默认基础地址喵~
	DefaultBaseURL = "https://api.lolia.link/api/v1"
	// DefaultTimeout 是单次 HTTP 请求的默认超时时间喵~
	DefaultTimeout = 30 * time.Second
	// DefaultMaxResponseBytes 是默认的响应体大小上限，单位为字节喵~
	DefaultMaxResponseBytes int64 = 4 << 20
	// DefaultOAuthScope 是设备码申请未传 scope 时使用的默认权限喵~
	DefaultOAuthScope = "user:read tunnel:read tunnel:write node:read"
)

// TokenKind 表示客户端当前保存的令牌来源喵~
type TokenKind string

// 定义令牌来源常量及其短别名喵~
const (
	// TokenKindUnknown 表示没有令牌或调用方使用了未知的手工令牌类型喵~
	TokenKindUnknown TokenKind = ""
	// TokenKindLegacyJWT 表示通过旧版用户登录获得的 JWT 喵~
	TokenKindLegacyJWT TokenKind = "legacy_jwt"
	// TokenKindOAuth2 表示通过 OAuth2 设备码或刷新流程获得的访问令牌喵~
	TokenKindOAuth2 TokenKind = "oauth2"
	// LegacyJWT 是 TokenKindLegacyJWT 的短别名喵~
	LegacyJWT = TokenKindLegacyJWT
	// OAuth2 是 TokenKindOAuth2 的短别名喵~
	OAuth2 = TokenKindOAuth2
)

// Client 是 Lolia API 的 HTTP 客户端喵~
type Client struct {
	// BaseURL 是 API 根地址，留空时使用 DefaultBaseURL 喵~
	BaseURL string
	// HTTPClient 是调用方注入的 HTTP 客户端，留空时使用 30 秒超时的默认客户端喵~
	HTTPClient *http.Client
	// MaxResponseBytes 是响应体读取上限，零值或负值使用默认上限喵~
	MaxResponseBytes int64
	// mu 保护 token 和 tokenKind 的并发读写喵~
	mu sync.RWMutex
	// token 是当前访问令牌，绝不出现在日志或错误文本中喵~
	token string
	// tokenKind 是当前令牌来源，手工设置的未知类型也允许保存喵~
	tokenKind TokenKind
	// sleepFn 是可替换的等待函数，仅测试用它消除真实等待喵~
	sleepFn func(context.Context, time.Duration) error
	// nowFn 是可替换的时钟函数，仅测试用它推进设备码到期时间喵~
	nowFn func() time.Time
}

// NewClient 创建客户端，baseURL 为空时使用默认地址，可选传入注入的 HTTP 客户端喵~
func NewClient(baseURL string, httpClients ...*http.Client) *Client {
	// 喵~防御：空白 BaseURL 会回退到官方默认地址，避免构造无效请求喵~
	if strings.TrimSpace(baseURL) == "" {
		// 这里回退默认地址喵~
		baseURL = DefaultBaseURL
	}
	// 先构造包含默认响应体上限的客户端喵~
	client := &Client{BaseURL: baseURL, MaxResponseBytes: DefaultMaxResponseBytes}
	// 喵~防御：只有调用方确实提供 HTTP 客户端时才覆盖默认注入点喵~
	if len(httpClients) > 0 {
		// 保存调用方注入的 HTTP 客户端喵~
		client.HTTPClient = httpClients[0]
	}
	// 返回可直接使用的客户端喵~
	return client
}

// SetToken 线程安全地保存访问令牌及来源，空令牌会清空状态喵~
func (c *Client) SetToken(token string, kind TokenKind) {
	// 喵~防御：nil 客户端不执行任何操作喵~
	if c == nil {
		// 直接返回避免解引用空指针喵~
		return
	}
	// 去除令牌两侧空白，防止把空白当成有效令牌喵~
	token = strings.TrimSpace(token)
	// 喵~防御：包含换行的令牌会破坏 HTTP header，拒绝保存喵~
	if strings.ContainsAny(token, "\r\n") {
		// 把危险输入按空令牌处理喵~
		token = ""
	}
	// 加写锁保护令牌状态喵~
	c.mu.Lock()
	// 函数返回时释放写锁喵~
	defer c.mu.Unlock()
	// 喵~防御：空令牌直接清空，不保留无效 kind 喵~
	if token == "" {
		// 清空令牌喵~
		c.token = ""
		// 清空令牌来源喵~
		c.tokenKind = TokenKindUnknown
		// 提前返回喵~
		return
	}
	// 保存清理后的令牌喵~
	c.token = token
	// 保存调用方提供的令牌来源，未知类型也原样接受喵~
	c.tokenKind = kind
}

// ClearToken 线程安全地清空访问令牌和令牌来源喵~
func (c *Client) ClearToken() {
	// 喵~防御：nil 客户端不执行任何操作喵~
	if c == nil {
		// 直接返回避免解引用空指针喵~
		return
	}
	// 加写锁保护令牌状态喵~
	c.mu.Lock()
	// 函数返回时释放写锁喵~
	defer c.mu.Unlock()
	// 清空访问令牌喵~
	c.token = ""
	// 清空令牌来源喵~
	c.tokenKind = TokenKindUnknown
}

// TokenKind 返回当前令牌来源，没有令牌时返回 TokenKindUnknown 喵~
func (c *Client) TokenKind() TokenKind {
	// 喵~防御：nil 客户端没有令牌来源喵~
	if c == nil {
		// 返回未知来源喵~
		return TokenKindUnknown
	}
	// 加读锁获取一致的令牌来源喵~
	c.mu.RLock()
	// 函数返回时释放读锁喵~
	defer c.mu.RUnlock()
	// 返回当前令牌来源喵~
	return c.tokenKind
}

// HasToken 返回当前是否存在非空访问令牌喵~
func (c *Client) HasToken() bool {
	// 喵~防御：nil 客户端视为没有令牌喵~
	if c == nil {
		// 返回 false 避免解引用空指针喵~
		return false
	}
	// 加读锁获取一致的令牌状态喵~
	c.mu.RLock()
	// 函数返回时释放读锁喵~
	defer c.mu.RUnlock()
	// 只有非空令牌才算已认证喵~
	return c.token != ""
}

// tokenSnapshot 在同一把读锁下取得令牌和来源喵~
func (c *Client) tokenSnapshot() (string, TokenKind) {
	// 喵~防御：nil 客户端返回空状态喵~
	if c == nil {
		// 返回空令牌和未知来源喵~
		return "", TokenKindUnknown
	}
	// 加读锁保证令牌与来源配对一致喵~
	c.mu.RLock()
	// 函数返回时释放读锁喵~
	defer c.mu.RUnlock()
	// 返回当前令牌快照喵~
	return c.token, c.tokenKind
}
