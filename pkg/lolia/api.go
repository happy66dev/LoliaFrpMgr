// 本文件实现用户、签到、隧道、节点和 frpc 配置的便捷方法喵~
package lolia

// 导入本文件所需的上下文、配置解码和 HTTP 工具喵~
import (
	// context 用于传递调用方取消和超时信号喵~
	"context"
	// encoding/base64 用于解码 frpc TOML 配置喵~
	"encoding/base64"
	// encoding/json 用于解码业务 data 和创建响应喵~
	"encoding/json"
	// net 用于验证编辑隧道时的本地 IP 地址喵~
	"net"
	// net/http 用于声明请求方法喵~
	"net/http"
	// net/url 用于安全编码查询参数和路径参数喵~
	"net/url"
	// strconv 用于把分页数字转换为字符串喵~
	"strconv"
	// strings 用于清理输入和校验空值喵~
	"strings"
	// unicode/utf8 用于按字符数验证域名和备注长度喵~
	"unicode/utf8"
)

// 定义自动分页使用的每页数量和最大安全页数喵~
const (
	// tunnelPageLimit 是自动拉取全部隧道时使用的每页数量喵~
	tunnelPageLimit = 100
	// nodePageLimit 是自动拉取全部节点时使用的每页数量喵~
	nodePageLimit = 1000
	// maxPaginationPages 是防止服务端重复分页导致无限循环的安全页数喵~
	maxPaginationPages = 10000
)

// Me 获取当前登录用户的详细信息喵~
func (c *Client) Me(ctx context.Context) (*UserInfo, error) {
	// 发起 GET /user/info 请求喵~
	env, err := c.doAPI(ctx, http.MethodGet, "/user/info", nil, nil)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回原错误供调用方判定类别喵~
		return nil, err
	}
	// 解码必需的 UserInfo 数据喵~
	info, err := decodeRequired[UserInfo](env)
	// 喵~防御：成功响应缺少 data 或 JSON 不合法时返回明确错误喵~
	if err != nil {
		// 返回解码错误喵~
		return nil, err
	}
	// 返回用户信息喵~
	return &info, nil
}

// CheckIn 执行每日签到，OAuth2 会话会在本地被拦截喵~
func (c *Client) CheckIn(ctx context.Context) (*CheckinResult, error) {
	// 喵~防御：OAuth2 访问令牌不允许调用签到，提前返回哨兵错误且不发送请求喵~
	if c != nil && c.TokenKind() == TokenKindOAuth2 {
		// 返回稳定的哨兵错误供 errors.Is 判定喵~
		return nil, ErrOAuthCheckinUnsupported
	}
	// 发起无请求体的 POST /user/checkin 请求喵~
	env, err := c.doAPI(ctx, http.MethodPost, "/user/checkin", nil, nil)
	// 喵~防御：HTTP 400 冷却期或其他失败都保留为 APIError 喵~
	if err != nil {
		// 返回错误，调用方可读取 Message 和 RawData 喵~
		return nil, err
	}
	// 解码签到结果数据喵~
	result, err := decodeRequired[CheckinResult](env)
	// 喵~防御：成功响应没有 data 时不能返回空指针成功结果喵~
	if err != nil {
		// 返回解码错误喵~
		return nil, err
	}
	// 返回签到结果喵~
	return &result, nil
}

// ListTunnels 获取一页隧道列表，page 或 limit 为零时交给服务端使用默认值喵~
func (c *Client) ListTunnels(ctx context.Context, page int, limit int, center bool) (*TunnelPage, error) {
	// 喵~防御：负页码或负 limit 没有合法含义，直接报参数错误喵~
	if page < 0 || limit < 0 {
		// 返回参数错误喵~
		return nil, invalidInputError("page and limit must not be negative")
	}
	// query 保存按 url.Values 编码的查询参数喵~
	query := url.Values{}
	// 只有调用方明确给出页码时才发送 page 喵~
	if page > 0 {
		// 写入页码喵~
		query.Set("page", strconv.Itoa(page))
	}
	// 只有调用方明确给出每页数量时才发送 limit 喵~
	if limit > 0 {
		// 写入每页数量喵~
		query.Set("limit", strconv.Itoa(limit))
	}
	// 只有请求地图中心坐标时才发送 center 喵~
	if center {
		// 写入布尔查询参数喵~
		query.Set("center", "true")
	}
	// 发起 GET /user/tunnel 请求喵~
	env, err := c.doAPI(ctx, http.MethodGet, "/user/tunnel", query, nil)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, err
	}
	// 创建空页对象供 data 为 null 时返回喵~
	result := &TunnelPage{}
	// 喵~防御：列表接口成功但 data=null 时按空页处理，与参考封装一致喵~
	if isEmptyData(env.Data) {
		// 返回空页而不 panic 喵~
		return result, nil
	}
	// 解码分页响应喵~
	if err := json.Unmarshal(env.Data, result); err != nil {
		// 返回统一解析错误喵~
		return nil, decodeAPIError(env, err)
	}
	// 返回当前页喵~
	return result, nil
}

// ListAllTunnels 按 limit=100 自动拉取全部隧道，并防止重复页和无限页喵~
func (c *Client) ListAllTunnels(ctx context.Context) ([]TunnelSummary, error) {
	// all 保存去重后的全部隧道喵~
	all := make([]TunnelSummary, 0)
	// seen 记录已经收集的隧道标识喵~
	seen := make(map[string]struct{})
	// 主人注意：这里最多遍历 maxPaginationPages 页，避免恶意或异常服务端无限返回新页导致内存和请求无限增长喵~
	for page := 1; page <= maxPaginationPages; page++ {
		// 拉取当前页喵~
		current, err := c.ListTunnels(ctx, page, tunnelPageLimit, false)
		// 喵~防御：任意一页失败都停止并返回错误喵~
		if err != nil {
			// 返回失败页错误喵~
			return nil, err
		}
		// 喵~防御：空页是正常终止条件喵~
		if len(current.List) == 0 {
			// 返回已收集的数据喵~
			return all, nil
		}
		// added 记录本页新增的唯一隧道数喵~
		added := 0
		// 逐项去重并收集当前页喵~
		for _, item := range current.List {
			// 生成隧道去重键喵~
			key := tunnelKey(item)
			// 喵~防御：既无名称也无 ID 的异常项不参与去重和返回喵~
			if key == "" {
				// 跳过异常项喵~
				continue
			}
			// 喵~防御：已出现过的键直接跳过，避免重复计数喵~
			if _, exists := seen[key]; exists {
				// 跳过重复项喵~
				continue
			}
			// 记录新键喵~
			seen[key] = struct{}{}
			// 收集新隧道喵~
			all = append(all, item)
			// 增加新增计数喵~
			added++
		}
		// 喵~防御：整页没有任何新项说明服务端重复页或分页停滞，必须报错而不是无限重试喵~
		if added == 0 {
			// 返回分页停滞错误喵~
			return nil, newPaginationError(ErrPaginationStalled)
		}
		// 喵~防御：服务端给出总页数且已到达时立即结束喵~
		if current.TotalPage > 0 && page >= current.TotalPage {
			// 返回全部结果喵~
			return all, nil
		}
		// 喵~防御：服务端给出总条数且已收齐时立即结束喵~
		if current.Total > 0 && len(all) >= current.Total {
			// 返回全部结果喵~
			return all, nil
		}
		// 喵~防御：缺少分页元数据时，短页就是最后一页喵~
		if current.TotalPage <= 0 && current.Total <= 0 && len(current.List) < tunnelPageLimit {
			// 返回全部结果喵~
			return all, nil
		}
	}
	// 喵~防御：超过安全页数仍没有终止条件时返回错误喵~
	return nil, newPaginationError(ErrTooManyPages)
}

// tunnelKey 生成列表去重键，名称优先，缺名称时使用数字 ID 喵~
func tunnelKey(item TunnelSummary) string {
	// 喵~防御：优先使用名称，服务端保证隧道名称唯一喵~
	if name := strings.TrimSpace(item.Name); name != "" {
		// 返回带前缀的名称键喵~
		return "name:" + name
	}
	// 喵~防御：没有名称时使用正数 ID，两个字段都缺失则返回空键喵~
	if item.ID > 0 {
		// 返回带前缀的 ID 键喵~
		return "id:" + strconv.Itoa(item.ID)
	}
	// 无法识别时返回空键喵~
	return ""
}

// newPaginationError 构造可分页错误类别的 APIError 喵~
func newPaginationError(cause error) *APIError {
	// 返回带稳定哨兵原因的 APIError 喵~
	return &APIError{Kind: ErrorKindPagination, Message: cause.Error(), cause: cause}
}

// GetTunnel 按隧道名称获取完整详情，名称在路径中安全转义喵~
func (c *Client) GetTunnel(ctx context.Context, name string) (*TunnelDetail, error) {
	// 清理隧道名称两侧空白喵~
	name = strings.TrimSpace(name)
	// 喵~防御：空隧道名称不能用于路径查询喵~
	if name == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("tunnel name is required")
	}
	// 对单个路径段做转义，防止斜杠和问号注入喵~
	path := "/user/tunnel/" + url.PathEscape(name)
	// 发起 GET /user/tunnel/{name} 请求喵~
	env, err := c.doAPI(ctx, http.MethodGet, path, nil, nil)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, err
	}
	// 解码隧道详情喵~
	detail, err := decodeRequired[TunnelDetail](env)
	// 喵~防御：缺少 data 或 JSON 不合法时返回明确错误喵~
	if err != nil {
		// 返回解码错误喵~
		return nil, err
	}
	// 返回隧道详情喵~
	return &detail, nil
}

// normalizeCreateTunnelRequest 清理并校验创建隧道请求，返回可发送的副本喵~
func normalizeCreateTunnelRequest(req CreateTunnelRequest) (CreateTunnelRequest, *APIError) {
	// normalized 保存清理后的请求副本喵~
	normalized := req
	// 统一隧道类型为小写并去除两侧空白喵~
	normalized.Type = strings.ToLower(strings.TrimSpace(req.Type))
	// 清理本地 IP 两侧空白喵~
	normalized.LocalIP = strings.TrimSpace(req.LocalIP)
	// 清理自定义域名两侧空白喵~
	normalized.CustomDomain = strings.TrimSpace(req.CustomDomain)
	// 喵~防御：节点 ID 必须为正数喵~
	if normalized.NodeID <= 0 {
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("node_id must be positive")
	}
	// 喵~防御：只接受接口支持的四种隧道类型喵~
	switch normalized.Type {
	// tcp 是合法类型喵~
	case "tcp":
	// udp 是合法类型喵~
	case "udp":
	// http 是合法类型喵~
	case "http":
	// https 是合法类型喵~
	case "https":
	// 其他类型一律拒绝喵~
	default:
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("type must be one of tcp, udp, http, https")
	}
	// 喵~防御：本地 IP 不能为空喵~
	if normalized.LocalIP == "" {
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("local_ip is required")
	}
	// 喵~防御：本地端口必须在合法范围内喵~
	if normalized.LocalPort < 1 || normalized.LocalPort > 65535 {
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("local_port must be between 1 and 65535")
	}
	// 喵~防御：非零远程端口也必须在合法范围内喵~
	if normalized.RemotePort < 0 || normalized.RemotePort > 65535 {
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("remote_port must be between 0 and 65535")
	}
	// 喵~防御：HTTP 和 HTTPS 隧道必须提供自定义域名喵~
	if (normalized.Type == "http" || normalized.Type == "https") && normalized.CustomDomain == "" {
		// 返回参数错误喵~
		return CreateTunnelRequest{}, invalidInputError("custom_domain is required for http and https tunnels")
	}
	// 喵~防御：HTTP 和 HTTPS 的远程端口由服务端固定，清除调用方传入值以保持 omitempty 语义喵~
	if normalized.Type == "http" || normalized.Type == "https" {
		// 清空不需要发送的远程端口喵~
		normalized.RemotePort = 0
	}
	// 返回规范化后的请求喵~
	return normalized, nil
}

// CreateTunnel 创建一条隧道，并把创建响应中的 token 映射到 TunnelToken 喵~
func (c *Client) CreateTunnel(ctx context.Context, req CreateTunnelRequest) (*TunnelDetail, error) {
	// 清理并校验请求参数喵~
	normalized, validationErr := normalizeCreateTunnelRequest(req)
	// 喵~防御：参数错误时不发送请求喵~
	if validationErr != nil {
		// 返回参数错误喵~
		return nil, validationErr
	}
	// 发起 POST /user/tunnel 请求喵~
	env, err := c.doAPI(ctx, http.MethodPost, "/user/tunnel", nil, normalized)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, err
	}
	// 解码创建响应到 TunnelDetail 的公共字段喵~
	created, err := decodeRequired[TunnelDetail](env)
	// 喵~防御：创建响应缺少必需 data 时不能报告成功喵~
	if err != nil {
		// 返回解码错误喵~
		return nil, err
	}
	// tokenWire 只用于读取创建响应中的 token 字段喵~
	var tokenWire struct {
		// Token 是创建响应中的用户节点隧道令牌喵~
		Token string `json:"token"`
	}
	// 再次解析同一 data 以取出 token，不修改公共模型 JSON 标签喵~
	if err := json.Unmarshal(env.Data, &tokenWire); err != nil {
		// 返回统一解析错误喵~
		return nil, decodeAPIError(env, err)
	}
	// 喵~防御：创建成功却没有隧道名称时认为响应异常喵~
	if strings.TrimSpace(created.Name) == "" {
		// 返回解析错误喵~
		return nil, &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindDecode, Message: "create tunnel response missing name", cause: ErrInvalidResponse}
	}
	// 把创建响应 token 映射为详情的隧道令牌字段喵~
	created.TunnelToken = tokenWire.Token
	// 返回创建后的隧道详情喵~
	return &created, nil
}

// normalizeUpdateTunnelRequest 清理并校验编辑隧道请求，返回可发送的副本喵~
func normalizeUpdateTunnelRequest(req UpdateTunnelRequest) (UpdateTunnelRequest, *APIError) {
	// normalized 只保存调用方明确提供的字段喵~
	normalized := UpdateTunnelRequest{}
	// provided 标记调用方是否至少提供一个可更新字段喵~
	provided := false
	// 喵~防御：本地 IP 为 nil 时保持原值，非 nil 时必须为合法 IP 喵~
	if req.LocalIP != nil {
		// 标记本次请求至少包含一个可更新字段喵~
		provided = true
		// 清理本地 IP 两侧空白喵~
		localIP := strings.TrimSpace(*req.LocalIP)
		// 喵~防御：空地址或非法 IP 不能发送给编辑接口喵~
		if localIP == "" || net.ParseIP(localIP) == nil {
			// 返回参数错误喵~
			return UpdateTunnelRequest{}, invalidInputError("local_ip must be a valid IPv4 or IPv6 address")
		}
		// 保存清理后的本地 IP 指针喵~
		normalized.LocalIP = &localIP
	}
	// 喵~防御：本地端口为 nil 时保持原值，非 nil 时必须在合法范围内喵~
	if req.LocalPort != nil {
		// 标记本次请求至少包含一个可更新字段喵~
		provided = true
		// 复制端口值，避免调用方后续修改指针内容喵~
		localPort := *req.LocalPort
		// 喵~防御：端口必须位于 1 到 65535 之间喵~
		if localPort < 1 || localPort > 65535 {
			// 返回参数错误喵~
			return UpdateTunnelRequest{}, invalidInputError("local_port must be between 1 and 65535")
		}
		// 保存本地端口副本指针喵~
		normalized.LocalPort = &localPort
	}
	// 喵~防御：自定义域名为 nil 时保持原值，非 nil 时必须非空且不超过长度限制喵~
	if req.CustomDomain != nil {
		// 标记本次请求至少包含一个可更新字段喵~
		provided = true
		// 清理域名两侧空白喵~
		customDomain := strings.TrimSpace(*req.CustomDomain)
		// 喵~防御：HTTP/HTTPS 自定义域名不能通过编辑接口清空喵~
		if customDomain == "" {
			// 返回参数错误喵~
			return UpdateTunnelRequest{}, invalidInputError("custom_domain cannot be empty")
		}
		// 喵~防御：域名长度超过接口限制时提前拒绝喵~
		if utf8.RuneCountInString(customDomain) > 256 {
			// 返回参数错误喵~
			return UpdateTunnelRequest{}, invalidInputError("custom_domain must be at most 256 characters")
		}
		// 保存清理后的自定义域名指针喵~
		normalized.CustomDomain = &customDomain
	}
	// 喵~防御：备注为 nil 时保持原值，非 nil 时空字符串可用于清空备注喵~
	if req.Remark != nil {
		// 标记本次请求至少包含一个可更新字段喵~
		provided = true
		// 清理备注两侧空白喵~
		remark := strings.TrimSpace(*req.Remark)
		// 喵~防御：备注长度超过接口限制时提前拒绝喵~
		if utf8.RuneCountInString(remark) > 500 {
			// 返回参数错误喵~
			return UpdateTunnelRequest{}, invalidInputError("remark must be at most 500 characters")
		}
		// 保存清理后的备注指针喵~
		normalized.Remark = &remark
	}
	// 喵~防御：至少提供一个字段，避免发送无意义的空更新请求喵~
	if !provided {
		// 返回参数错误喵~
		return UpdateTunnelRequest{}, invalidInputError("at least one updatable field is required")
	}
	// 返回规范化后的更新请求喵~
	return normalized, nil
}

// UpdateTunnel 编辑指定隧道并返回更新后的详情与服务端提示喵~
func (c *Client) UpdateTunnel(ctx context.Context, name string, req UpdateTunnelRequest) (*TunnelDetail, string, error) {
	// 清理隧道名称两侧空白喵~
	name = strings.TrimSpace(name)
	// 喵~防御：空隧道名称不能用于编辑喵~
	if name == "" {
		// 返回参数错误喵~
		return nil, "", invalidInputError("tunnel name is required")
	}
	// 清理并校验编辑请求喵~
	normalized, validationErr := normalizeUpdateTunnelRequest(req)
	// 喵~防御：参数错误时不发送请求喵~
	if validationErr != nil {
		// 返回参数错误喵~
		return nil, "", validationErr
	}
	// 对单个路径段做转义，防止斜杠和问号注入喵~
	path := "/user/tunnel/" + url.PathEscape(name)
	// 发起 PUT /user/tunnel/{name} 请求喵~
	env, err := c.doAPI(ctx, http.MethodPut, path, nil, normalized)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, "", err
	}
	// 解码编辑接口返回的隧道详情喵~
	updated, err := decodeRequired[TunnelDetail](env)
	// 喵~防御：响应缺少 data 或 JSON 不合法时不能报告成功喵~
	if err != nil {
		// 返回解码错误喵~
		return nil, "", err
	}
	// 返回更新后的详情、服务端提示和成功状态喵~
	return &updated, envelopeMessage(env), nil
}

// DeleteTunnel 删除指定隧道并返回 data.message 喵~
func (c *Client) DeleteTunnel(ctx context.Context, name string) (string, error) {
	// 清理隧道名称两侧空白喵~
	name = strings.TrimSpace(name)
	// 喵~防御：空隧道名称不能用于删除喵~
	if name == "" {
		// 返回参数错误喵~
		return "", invalidInputError("tunnel name is required")
	}
	// 对单个路径段做转义喵~
	path := "/user/tunnel/" + url.PathEscape(name)
	// 发起 DELETE /user/tunnel/{name} 请求喵~
	env, err := c.doAPI(ctx, http.MethodDelete, path, nil, nil)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return "", err
	}
	// 喵~防御：删除成功但 data=null 时 message 为空串，不视为失败喵~
	if isEmptyData(env.Data) {
		// 返回空消息喵~
		return "", nil
	}
	// messageWire 保存删除响应的 message 字段喵~
	var messageWire struct {
		// Message 是服务端返回的删除结果说明喵~
		Message string `json:"message"`
	}
	// 解析删除响应喵~
	if err := json.Unmarshal(env.Data, &messageWire); err != nil {
		// 返回统一解析错误喵~
		return "", decodeAPIError(env, err)
	}
	// 返回删除结果说明喵~
	return messageWire.Message, nil
}

// nodeListRequest 是 POST /user/nodes 的分页请求体喵~
type nodeListRequest struct {
	// Page 是可选页码，零值时不发送喵~
	Page int `json:"page,omitempty"`
	// Limit 是可选每页数量，零值时不发送喵~
	Limit int `json:"limit,omitempty"`
}

// ListNodes 获取一页节点，page 和 limit 都为零时发送合法空对象 {} 喵~
func (c *Client) ListNodes(ctx context.Context, page int, limit int) (*NodePage, error) {
	// 喵~防御：负页码或负 limit 没有合法含义喵~
	if page < 0 || limit < 0 {
		// 返回参数错误喵~
		return nil, invalidInputError("page and limit must not be negative")
	}
	// request 是带 omitempty 的分页请求体喵~
	request := nodeListRequest{}
	// 只有调用方给出页码时才填写 Page 喵~
	if page > 0 {
		// 保存页码喵~
		request.Page = page
	}
	// 只有调用方给出每页数量时才填写 Limit 喵~
	if limit > 0 {
		// 保存每页数量喵~
		request.Limit = limit
	}
	// 发起 POST /user/nodes 请求，request 永远不是 nil 因而至少发送 {} 喵~
	env, err := c.doAPI(ctx, http.MethodPost, "/user/nodes", nil, request)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, err
	}
	// 创建空页对象供 data 为 null 时返回喵~
	result := &NodePage{}
	// 喵~防御：列表接口成功但 data=null 时按空页处理喵~
	if isEmptyData(env.Data) {
		// 返回空页而不 panic 喵~
		return result, nil
	}
	// 解码节点分页响应喵~
	if err := json.Unmarshal(env.Data, result); err != nil {
		// 返回统一解析错误喵~
		return nil, decodeAPIError(env, err)
	}
	// 返回当前页喵~
	return result, nil
}

// ListAllNodes 按 limit=1000 自动拉取全部节点，并防止重复页和无限页喵~
func (c *Client) ListAllNodes(ctx context.Context) ([]Node, error) {
	// all 保存去重后的全部节点喵~
	all := make([]Node, 0)
	// seen 记录已经收集的节点标识喵~
	seen := make(map[string]struct{})
	// 主人注意：这里最多遍历 maxPaginationPages 页，避免异常服务端无限返回新页导致请求和内存增长喵~
	for page := 1; page <= maxPaginationPages; page++ {
		// 拉取当前页喵~
		current, err := c.ListNodes(ctx, page, nodePageLimit)
		// 喵~防御：任意一页失败都停止并返回错误喵~
		if err != nil {
			// 返回失败页错误喵~
			return nil, err
		}
		// 喵~防御：空页是正常终止条件喵~
		if len(current.Nodes) == 0 {
			// 返回已收集的节点喵~
			return all, nil
		}
		// added 记录本页新增的唯一节点数喵~
		added := 0
		// 逐项去重并收集当前页喵~
		for _, item := range current.Nodes {
			// 生成节点去重键喵~
			key := nodeKey(item)
			// 喵~防御：既无 ID 也无名称的异常项不参与去重和返回喵~
			if key == "" {
				// 跳过异常项喵~
				continue
			}
			// 喵~防御：已出现过的键直接跳过，避免重复计数喵~
			if _, exists := seen[key]; exists {
				// 跳过重复项喵~
				continue
			}
			// 记录新键喵~
			seen[key] = struct{}{}
			// 收集新节点喵~
			all = append(all, item)
			// 增加新增计数喵~
			added++
		}
		// 喵~防御：整页没有任何新项说明分页停滞，必须报错而不是无限重试喵~
		if added == 0 {
			// 返回分页停滞错误喵~
			return nil, newPaginationError(ErrPaginationStalled)
		}
		// 喵~防御：服务端给出总条数且已收齐时立即结束喵~
		if current.Total > 0 && len(all) >= current.Total {
			// 返回全部结果喵~
			return all, nil
		}
		// 喵~防御：缺少总数时，短页就是最后一页喵~
		if current.Total <= 0 && len(current.Nodes) < nodePageLimit {
			// 返回全部结果喵~
			return all, nil
		}
	}
	// 喵~防御：超过安全页数仍没有终止条件时返回错误喵~
	return nil, newPaginationError(ErrTooManyPages)
}

// nodeKey 生成节点去重键，ID 优先，缺 ID 时使用名称喵~
func nodeKey(item Node) string {
	// 喵~防御：优先使用正数 ID，避免同名节点被误去重喵~
	if item.ID > 0 {
		// 返回带前缀的 ID 键喵~
		return "id:" + strconv.Itoa(item.ID)
	}
	// 喵~防御：没有 ID 时使用名称作为次选键喵~
	if name := strings.TrimSpace(item.Name); name != "" {
		// 返回带前缀的名称键喵~
		return "name:" + name
	}
	// 无法识别时返回空键喵~
	return ""
}

// GetFrpcConfig 获取指定隧道的 frpc 配置，并把两段 Base64 解码为 TOML 文本喵~
func (c *Client) GetFrpcConfig(ctx context.Context, tunnelName string) (*FrpcConfig, error) {
	// 清理隧道名称两侧空白喵~
	tunnelName = strings.TrimSpace(tunnelName)
	// 喵~防御：空隧道名称无法构造有效的 tunnel 查询参数喵~
	if tunnelName == "" {
		// 返回参数错误喵~
		return nil, invalidInputError("tunnel name is required")
	}
	// 用 url.Values 编码 tunnel 查询参数喵~
	query := url.Values{"tunnel": []string{tunnelName}}
	// 发起 GET /user/frpc/config 请求喵~
	env, err := c.doAPI(ctx, http.MethodGet, "/user/frpc/config", query, nil)
	// 喵~防御：请求失败直接返回错误喵~
	if err != nil {
		// 返回错误喵~
		return nil, err
	}
	// configWire 保存 envelope data 中两段 Base64 配置喵~
	var configWire struct {
		// Config 是标准 frpc 的 Base64 TOML 配置喵~
		Config string `json:"config"`
		// LoliaConfig 是 LoliaFRP 扩展的 Base64 TOML 配置喵~
		LoliaConfig string `json:"lolia_config"`
	}
	// 喵~防御：成功但 data 缺失时不能返回空配置成功对象喵~
	if isEmptyData(env.Data) {
		// 返回空数据错误喵~
		return nil, emptyResponseDataError(env)
	}
	// 解析配置响应喵~
	if err := json.Unmarshal(env.Data, &configWire); err != nil {
		// 返回统一解析错误喵~
		return nil, decodeAPIError(env, err)
	}
	// 清理标准配置字符串两侧空白喵~
	standardEncoded := strings.TrimSpace(configWire.Config)
	// 喵~防御：标准配置为空时无法启动原版 frpc，必须报错喵~
	if standardEncoded == "" {
		// 返回空数据错误喵~
		return nil, &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindEmptyData, Message: "standard frpc config is empty", cause: ErrEmptyData}
	}
	// 解码标准 frpc Base64 配置喵~
	standard, decodeErr := base64.StdEncoding.DecodeString(standardEncoded)
	// 喵~防御：坏 Base64 必须返回解析错误而不是空字符串喵~
	if decodeErr != nil {
		// 返回 Base64 解析错误喵~
		return nil, &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindDecode, Message: "invalid base64 standard frpc config: " + decodeErr.Error(), cause: ErrInvalidResponse}
	}
	// lolia 保存解码后的 Lolia 扩展 TOML 文本喵~
	var lolia []byte
	// 清理 Lolia 配置字符串两侧空白喵~
	loliaEncoded := strings.TrimSpace(configWire.LoliaConfig)
	// 喵~防御：Lolia 扩展允许为空，只有非空时才解码喵~
	if loliaEncoded != "" {
		// 解码 Lolia 扩展 Base64 配置喵~
		decoded, err := base64.StdEncoding.DecodeString(loliaEncoded)
		// 喵~防御：非空但损坏的 Lolia 配置也要返回解析错误喵~
		if err != nil {
			// 返回 Base64 解析错误喵~
			return nil, &APIError{HTTPStatus: env.httpStatus, Code: env.codeValue(), Kind: ErrorKindDecode, Message: "invalid base64 lolia frpc config: " + err.Error(), cause: ErrInvalidResponse}
		}
		// 保存解码后的扩展配置喵~
		lolia = decoded
	}
	// 返回两段已解码的 TOML 文本喵~
	return &FrpcConfig{Standard: string(standard), Lolia: string(lolia)}, nil
}
