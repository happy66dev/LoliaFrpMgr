// 本文件定义对外导出的普通 API 数据模型喵~
package lolia

// UserInfo 是 GET /user/info 返回的当前用户信息喵~
type UserInfo struct {
	// ID 是用户数字 ID 喵~
	ID int `json:"id"`
	// Username 是用户名喵~
	Username string `json:"username"`
	// Email 是邮箱喵~
	Email string `json:"email"`
	// Avatar 是头像 URL 喵~
	Avatar string `json:"avatar"`
	// Role 是用户角色喵~
	Role string `json:"role"`
	// KycStatus 是实名认证状态喵~
	KycStatus string `json:"kyc_status"`
	// HasKyc 表示是否已完成实名认证喵~
	HasKyc bool `json:"has_kyc"`
	// HasQQ 表示是否已绑定 QQ 喵~
	HasQQ bool `json:"has_qq"`
	// IsBanned 表示账号是否被封禁喵~
	IsBanned bool `json:"is_banned"`
	// TodayChecked 表示当前是否处于签到冷却期喵~
	TodayChecked bool `json:"today_checked"`
	// MaxTunnelCount 是可创建隧道数量上限喵~
	MaxTunnelCount int `json:"max_tunnel_count"`
	// KycCount 是剩余实名认证次数喵~
	KycCount int `json:"kyc_count"`
	// BandwidthLimit 是带宽限制，单位 MB/s 喵~
	BandwidthLimit int `json:"bandwidth_limit"`
	// TrafficLimit 是流量上限，单位字节喵~
	TrafficLimit int64 `json:"traffic_limit"`
	// TrafficUsed 是已使用流量，单位字节喵~
	TrafficUsed int64 `json:"traffic_used"`
	// CreatedAt 是 RFC3339 格式的注册时间喵~
	CreatedAt string `json:"created_at"`
}

// CheckinResult 是签到成功或冷却期响应 data 中的流量结果喵~
type CheckinResult struct {
	// TrafficBytes 是本次或上一次签到获得的流量，单位字节喵~
	TrafficBytes int64 `json:"traffic_bytes"`
	// TrafficGB 是本次或上一次签到获得的流量，单位 GB 喵~
	TrafficGB int `json:"traffic_gb"`
}

// TunnelConfig 是隧道的高级配置喵~
type TunnelConfig struct {
	// AutoTLS 表示是否启用自动 TLS 喵~
	AutoTLS bool `json:"auto_tls"`
	// HTTPRedirect 表示是否启用 HTTP 自动跳转喵~
	HTTPRedirect bool `json:"http_redirect"`
	// Protocol 是协议类型，可能为 tcp 或 kcp 喵~
	Protocol string `json:"protocol"`
	// ProxyProtocolVersion 是代理协议版本，可能为 v1 或 v2 喵~
	ProxyProtocolVersion string `json:"proxy_protocol_version"`
}

// TunnelNodeCenter 是隧道列表附带的地图中心坐标喵~
type TunnelNodeCenter struct {
	// Latitude 是纬度喵~
	Latitude float64 `json:"latitude"`
	// Longitude 是经度喵~
	Longitude float64 `json:"longitude"`
}

// TunnelSummary 是隧道列表中的一条记录喵~
type TunnelSummary struct {
	// ID 是隧道数字 ID 喵~
	ID int `json:"id"`
	// Name 是隧道名称喵~
	Name string `json:"name"`
	// Remark 是备注喵~
	Remark string `json:"remark"`
	// Type 是隧道类型喵~
	Type string `json:"type"`
	// Status 是隧道状态喵~
	Status string `json:"status"`
	// LocalIP 是本地 IP 喵~
	LocalIP string `json:"local_ip"`
	// LocalPort 是本地端口喵~
	LocalPort int `json:"local_port"`
	// RemotePort 是远程端口喵~
	RemotePort int `json:"remote_port"`
	// CustomDomain 是自定义域名喵~
	CustomDomain string `json:"custom_domain"`
	// NodeID 是节点数字 ID 喵~
	NodeID int `json:"node_id"`
	// NodeName 是节点名称喵~
	NodeName string `json:"node_name"`
	// NodeAddress 是节点地址喵~
	NodeAddress string `json:"node_address"`
	// BandwidthLimit 是带宽限制喵~
	BandwidthLimit int `json:"bandwidth_limit"`
	// ClientVersion 是最近连接的客户端版本喵~
	ClientVersion string `json:"client_version"`
	// Config 是隧道高级配置喵~
	Config TunnelConfig `json:"config"`
	// NodeCenter 是请求 center=true 时才可能返回的地图中心喵~
	NodeCenter *TunnelNodeCenter `json:"node_center"`
}

// TunnelDetail 是 GET /user/tunnel/{name} 返回的完整隧道信息喵~
type TunnelDetail struct {
	// ID 是隧道数字 ID 喵~
	ID int `json:"id"`
	// Name 是隧道名称喵~
	Name string `json:"name"`
	// Remark 是备注喵~
	Remark string `json:"remark"`
	// Type 是隧道类型喵~
	Type string `json:"type"`
	// Status 是隧道状态喵~
	Status string `json:"status"`
	// NodeID 是节点数字 ID 喵~
	NodeID int `json:"node_id"`
	// NodeName 是节点名称喵~
	NodeName string `json:"node_name"`
	// NodeAddress 是节点地址喵~
	NodeAddress string `json:"node_address"`
	// LocalIP 是本地 IP 喵~
	LocalIP string `json:"local_ip"`
	// LocalPort 是本地端口喵~
	LocalPort int `json:"local_port"`
	// RemotePort 是远程端口喵~
	RemotePort int `json:"remote_port"`
	// CustomDomain 是自定义域名喵~
	CustomDomain string `json:"custom_domain"`
	// CreatedAt 是 RFC3339 格式的创建时间喵~
	CreatedAt string `json:"created_at"`
	// BandwidthLimit 是带宽限制喵~
	BandwidthLimit int `json:"bandwidth_limit"`
	// ClientVersion 是最近连接的客户端版本喵~
	ClientVersion string `json:"client_version"`
	// Config 是隧道高级配置喵~
	Config TunnelConfig `json:"config"`
	// TunnelToken 是启动 frpc 所需的隧道令牌喵~
	TunnelToken string `json:"tunnel_token"`
}

// CreateTunnelRequest 是创建单条隧道的请求体喵~
type CreateTunnelRequest struct {
	// NodeID 是目标节点 ID 喵~
	NodeID int `json:"node_id"`
	// Type 是隧道类型，支持 tcp、udp、http、https 喵~
	Type string `json:"type"`
	// LocalIP 是本地 IP 喵~
	LocalIP string `json:"local_ip"`
	// LocalPort 是本地端口，范围 1 到 65535 喵~
	LocalPort int `json:"local_port"`
	// RemotePort 是可选远程端口，零值时不发送喵~
	RemotePort int `json:"remote_port,omitempty"`
	// CustomDomain 是可选自定义域名，零值时不发送喵~
	CustomDomain string `json:"custom_domain,omitempty"`
	// Remark 是可选备注，零值时不发送喵~
	Remark string `json:"remark,omitempty"`
}

// UpdateTunnelRequest 是编辑隧道的可选字段请求体，nil 表示不修改喵~
type UpdateTunnelRequest struct {
	// LocalIP 是新的本地 IP，nil 表示保持原值喵~
	LocalIP *string `json:"local_ip,omitempty"`
	// LocalPort 是新的本地端口，nil 表示保持原值喵~
	LocalPort *int `json:"local_port,omitempty"`
	// CustomDomain 是新的自定义域名，nil 表示保持原值喵~
	CustomDomain *string `json:"custom_domain,omitempty"`
	// Remark 是新的备注，nil 表示保持原值，非 nil 空字符串表示清空喵~
	Remark *string `json:"remark,omitempty"`
}

// TunnelPage 是 GET /user/tunnel 的分页响应喵~
type TunnelPage struct {
	// Page 是当前页码喵~
	Page int `json:"page"`
	// Limit 是每页数量喵~
	Limit int `json:"limit"`
	// Total 是总条数喵~
	Total int `json:"total"`
	// TotalPage 是总页数喵~
	TotalPage int `json:"total_page"`
	// List 是当前页的隧道列表喵~
	List []TunnelSummary `json:"list"`
}

// Node 是 POST /user/nodes 返回的节点信息喵~
type Node struct {
	// ID 是节点数字 ID 喵~
	ID int `json:"id"`
	// Name 是节点名称喵~
	Name string `json:"name"`
	// Status 是节点状态，可能为 online、offline 或 authenticated 喵~
	Status string `json:"status"`
	// Load 是综合负载百分比，无上报时为 nil 喵~
	Load *float64 `json:"load"`
	// RegionCode 是地区代码喵~
	RegionCode string `json:"region_code"`
	// SupportedProtocols 是节点支持的隧道协议列表喵~
	SupportedProtocols []string `json:"supported_protocols"`
	// Bandwidth 是节点带宽，单位 Mbps 喵~
	Bandwidth int `json:"bandwidth"`
	// TrafficRatio 是流量扣费倍率喵~
	TrafficRatio *float64 `json:"traffic_ratio"`
	// HighTraffic 表示是否为大流量节点喵~
	HighTraffic bool `json:"high_traffic"`
	// Sponsor 是赞助者展示名喵~
	Sponsor string `json:"sponsor"`
	// Remark 是节点备注喵~
	Remark string `json:"remark"`
	// NeedKYC 表示创建隧道是否需要实名认证喵~
	NeedKYC bool `json:"need_kyc"`
	// BeianRequired 表示 HTTP 或 HTTPS 隧道是否需要 ICP 备案喵~
	BeianRequired bool `json:"beian_required"`
	// FrpsVersion 是 frps 版本喵~
	FrpsVersion string `json:"frps_version"`
	// AgentVersion 是节点 Agent 版本喵~
	AgentVersion string `json:"agent_version"`
}

// NodePage 是 POST /user/nodes 的分页响应喵~
type NodePage struct {
	// Page 是当前页码喵~
	Page int `json:"page"`
	// Limit 是每页数量喵~
	Limit int `json:"limit"`
	// Total 是总条数喵~
	Total int `json:"total"`
	// Nodes 是当前页的节点列表喵~
	Nodes []Node `json:"nodes"`
}

// FrpcConfig 是已解码的 frpc TOML 配置喵~
type FrpcConfig struct {
	// Standard 是原版 frpc 可用的标准 TOML 配置喵~
	Standard string
	// Lolia 是 LoliaFRP 扩展专用 TOML，可能为空喵~
	Lolia string
}
