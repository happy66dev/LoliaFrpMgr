// 本文件提供 Lolia 节点与隧道表格的原生 walk 数据模型喵~
package ui

import (
	// fmt 用于拼接端口、负载和带宽等展示文本喵~
	"fmt"
	// strconv 用于把数字 ID 和端口转换为字符串喵~
	"strconv"
	// strings 用于处理协议、状态和空值展示喵~
	"strings"

	// walk 提供原生 Windows 表格模型基类喵~
	"github.com/lxn/walk"

	// lolia 提供节点和隧道 API 模型喵~
	"github.com/koho/frpmgr/pkg/lolia"
)

// loliaNodeRow 是节点表的一行展示数据喵~
type loliaNodeRow struct {
	// Node 是该行对应的原始 Lolia 节点信息喵~
	Node lolia.Node
}

// loliaNodeModel 是 Lolia 节点表使用的只读模型喵~
type loliaNodeModel struct {
	// ReflectTableModelBase 提供 walk 表格通知机制喵~
	walk.ReflectTableModelBase
	// items 是当前展示的节点行喵~
	items []*loliaNodeRow
}

// newLoliaNodeModel 创建一个空的节点表格模型喵~
func newLoliaNodeModel() *loliaNodeModel {
	// 返回可直接绑定到 TableView 的模型喵~
	return &loliaNodeModel{}
}

// SetNodes 用最新节点快照替换表格内容并通知原生控件刷新喵~
func (m *loliaNodeModel) SetNodes(nodes []lolia.Node) {
	// 分配与输入长度一致的新行切片喵~
	rows := make([]*loliaNodeRow, 0, len(nodes))
	// 逐个包装节点，保留原始字段供选择和创建使用喵~
	for _, node := range nodes {
		// 把节点复制到行对象，避免后续界面修改影响 API 原始值喵~
		nodeCopy := node
		// 追加新的节点行喵~
		rows = append(rows, &loliaNodeRow{Node: nodeCopy})
	}
	// 替换当前行集合喵~
	m.items = rows
	// 通知 TableView 重置全部行喵~
	m.PublishRowsReset()
}

// RowCount 返回节点表的行数喵~
func (m *loliaNodeModel) RowCount() int {
	// 返回当前节点数量喵~
	return len(m.items)
}

// Value 返回节点表指定行列的展示文本喵~
func (m *loliaNodeModel) Value(row int, col int) interface{} {
	// 喵~防御：行号越界时返回空字符串，避免表格绘制期间 panic 喵~
	if row < 0 || row >= len(m.items) {
		// 返回安全占位文本喵~
		return ""
	}
	// 取出对应节点信息喵~
	node := m.items[row].Node
	// 按列顺序返回适合中文界面的文本喵~
	switch col {
	case 0:
		// 第一列显示节点数字 ID 喵~
		return strconv.Itoa(node.ID)
	case 1:
		// 第二列显示节点名称喵~
		return displayOrDash(node.Name)
	case 2:
		// 第三列显示状态的中文含义喵~
		return loliaNodeStatusText(node.Status)
	case 3:
		// 第四列显示地区代码喵~
		return displayOrDash(strings.ToUpper(node.RegionCode))
	case 4:
		// 第五列显示支持的协议列表喵~
		return loliaProtocolsText(node.SupportedProtocols)
	case 5:
		// 第六列显示节点带宽，单位 Mbps 喵~
		return loliaBandwidthText(node.Bandwidth)
	case 6:
		// 第七列显示综合负载百分比喵~
		return loliaOptionalFloatText(node.Load, "%")
	case 7:
		// 第八列显示流量计费倍率喵~
		return loliaOptionalFloatText(node.TrafficRatio, "x")
	case 8:
		// 第九列显示是否要求实名认证喵~
		return loliaBoolText(node.NeedKYC)
	case 9:
		// 第十列显示是否为大流量节点喵~
		return loliaBoolText(node.HighTraffic)
	case 10:
		// 第十一列显示节点备注喵~
		return displayOrDash(node.Remark)
	case 11:
		// 第十二列显示 frps 版本喵~
		return displayOrDash(node.FrpsVersion)
	default:
		// 喵~防御：未知列返回空字符串而不是越界访问喵~
		return ""
	}
}

// NodeAt 返回指定行对应的节点快照喵~
func (m *loliaNodeModel) NodeAt(index int) (lolia.Node, bool) {
	// 喵~防御：索引越界时返回零值与 false 喵~
	if index < 0 || index >= len(m.items) {
		// 返回未找到状态喵~
		return lolia.Node{}, false
	}
	// 返回该行的节点副本和找到标记喵~
	return m.items[index].Node, true
}

// loliaTunnelRow 是隧道表的一行展示数据喵~
type loliaTunnelRow struct {
	// Summary 是该行对应的原始 Lolia 隧道摘要喵~
	Summary lolia.TunnelSummary
}

// loliaTunnelModel 是 Lolia 隧道表使用的只读模型喵~
type loliaTunnelModel struct {
	// ReflectTableModelBase 提供 walk 表格通知机制喵~
	walk.ReflectTableModelBase
	// items 是当前展示的隧道行喵~
	items []*loliaTunnelRow
}

// newLoliaTunnelModel 创建一个空的隧道表格模型喵~
func newLoliaTunnelModel() *loliaTunnelModel {
	// 返回可直接绑定到 TableView 的模型喵~
	return &loliaTunnelModel{}
}

// SetTunnels 用最新隧道快照替换表格内容并通知原生控件刷新喵~
func (m *loliaTunnelModel) SetTunnels(tunnels []lolia.TunnelSummary) {
	// 分配与输入长度一致的新行切片喵~
	rows := make([]*loliaTunnelRow, 0, len(tunnels))
	// 逐个包装隧道摘要，保留名称和节点 ID 供导入使用喵~
	for _, tunnel := range tunnels {
		// 把摘要复制到行对象，避免后续界面修改影响 API 原始值喵~
		tunnelCopy := tunnel
		// 追加新的隧道行喵~
		rows = append(rows, &loliaTunnelRow{Summary: tunnelCopy})
	}
	// 替换当前行集合喵~
	m.items = rows
	// 通知 TableView 重置全部行喵~
	m.PublishRowsReset()
}

// RowCount 返回隧道表的行数喵~
func (m *loliaTunnelModel) RowCount() int {
	// 返回当前隧道数量喵~
	return len(m.items)
}

// Value 返回隧道表指定行列的展示文本喵~
func (m *loliaTunnelModel) Value(row int, col int) interface{} {
	// 喵~防御：行号越界时返回空字符串，避免表格绘制期间 panic 喵~
	if row < 0 || row >= len(m.items) {
		// 返回安全占位文本喵~
		return ""
	}
	// 取出对应隧道摘要喵~
	tunnel := m.items[row].Summary
	// 按列顺序返回适合中文界面的文本喵~
	switch col {
	case 0:
		// 第一列显示备注，方便用户识别隧道用途喵~
		return displayOrDash(tunnel.Remark)
	case 1:
		// 第二列显示完整 Lolia 隧道名喵~
		return displayOrDash(tunnel.Name)
	case 2:
		// 第三列显示大写协议类型喵~
		return displayOrDash(strings.ToUpper(tunnel.Type))
	case 3:
		// 第四列显示隧道状态喵~
		return loliaTunnelStatusText(tunnel.Status)
	case 4:
		// 第五列显示本地转发目标喵~
		return loliaEndpointText(tunnel.LocalIP, tunnel.LocalPort)
	case 5:
		// 第六列显示公网访问入口或域名喵~
		return loliaTunnelRemoteText(tunnel)
	case 6:
		// 第七列显示所属节点名称喵~
		return displayOrDash(tunnel.NodeName)
	case 7:
		// 第八列显示带宽限制喵~
		return loliaTunnelBandwidthText(tunnel.BandwidthLimit)
	case 8:
		// 第九列显示最近连接的客户端版本喵~
		return displayOrDash(tunnel.ClientVersion)
	default:
		// 喵~防御：未知列返回空字符串而不是越界访问喵~
		return ""
	}
}

// TunnelAt 返回指定行对应的隧道摘要喵~
func (m *loliaTunnelModel) TunnelAt(index int) (lolia.TunnelSummary, bool) {
	// 喵~防御：索引越界时返回零值与 false 喵~
	if index < 0 || index >= len(m.items) {
		// 返回未找到状态喵~
		return lolia.TunnelSummary{}, false
	}
	// 返回该行的隧道摘要副本和找到标记喵~
	return m.items[index].Summary, true
}

// loliaNodeStatusText 把 API 节点状态转换为中性中文文本喵~
func loliaNodeStatusText(status string) string {
	// 统一转为小写以兼容服务端大小写差异喵~
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "online":
		// 在线节点可用于创建隧道喵~
		return "在线"
	case "authenticated":
		// authenticated 同样属于可连接在线状态喵~
		return "在线（已认证）"
	case "offline":
		// 离线节点不可用于创建隧道喵~
		return "离线"
	default:
		// 喵~防御：未知或空状态不猜测为在线喵~
		return displayOrDash(status)
	}
}

// loliaTunnelStatusText 把 API 隧道状态转换为中性中文文本喵~
func loliaTunnelStatusText(status string) string {
	// 统一转为小写以兼容服务端大小写差异喵~
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active":
		// active 表示隧道在线喵~
		return "在线"
	case "inactive":
		// inactive 表示隧道离线喵~
		return "离线"
	default:
		// 喵~防御：未知状态直接展示原值或破折号喵~
		return displayOrDash(status)
	}
}

// displayOrDash 将空字符串显示为破折号，避免表格出现空白歧义喵~
func displayOrDash(value string) string {
	// 清理两侧空白喵~
	trimmedValue := strings.TrimSpace(value)
	// 喵~防御：空值用破折号表示缺失喵~
	if trimmedValue == "" {
		// 返回统一占位符喵~
		return "—"
	}
	// 返回清理后的值喵~
	return trimmedValue
}

// loliaProtocolsText 将协议列表转为大写斜杠分隔文本喵~
func loliaProtocolsText(protocols []string) string {
	// 喵~防御：空列表或 nil 没有协议可展示喵~
	if len(protocols) == 0 {
		// 返回统一占位符喵~
		return "—"
	}
	// 创建与输入长度一致的展示切片喵~
	displayProtocols := make([]string, 0, len(protocols))
	// 逐个清理并转为大写喵~
	for _, protocol := range protocols {
		// 忽略空白协议项喵~
		normalizedProtocol := strings.ToUpper(strings.TrimSpace(protocol))
		// 喵~防御：空白项不加入展示列表喵~
		if normalizedProtocol == "" {
			// 跳过损坏或空值项喵~
			continue
		}
		// 追加规范化协议名喵~
		displayProtocols = append(displayProtocols, normalizedProtocol)
	}
	// 喵~防御：过滤后为空时仍显示破折号喵~
	if len(displayProtocols) == 0 {
		// 返回统一占位符喵~
		return "—"
	}
	// 使用与 LoliaFrpClient 一致的斜杠分隔格式喵~
	return strings.Join(displayProtocols, " / ")
}

// loliaBandwidthText 格式化节点带宽文本喵~
func loliaBandwidthText(bandwidth int) string {
	// 喵~防御：非正数表示服务端未提供带宽喵~
	if bandwidth <= 0 {
		// 返回统一占位符喵~
		return "—"
	}
	// 返回带单位的带宽文本喵~
	return fmt.Sprintf("%d Mbps", bandwidth)
}

// loliaTunnelBandwidthText 格式化隧道带宽限制文本喵~
func loliaTunnelBandwidthText(bandwidth int) string {
	// 喵~防御：零值通常表示未设置限制或未返回喵~
	if bandwidth <= 0 {
		// 返回统一占位符喵~
		return "—"
	}
	// 返回带单位的带宽限制文本喵~
	return fmt.Sprintf("%d MB/s", bandwidth)
}

// loliaOptionalFloatText 格式化可空浮点数并附加单位喵~
func loliaOptionalFloatText(value *float64, suffix string) string {
	// 喵~防御：指针为空表示服务端未返回指标喵~
	if value == nil {
		// 返回统一占位符喵~
		return "—"
	}
	// 保留最多两位小数并去除多余尾零喵~
	formattedValue := strconv.FormatFloat(*value, 'f', -1, 64)
	// 返回数值和单位喵~
	return formattedValue + suffix
}

// loliaBoolText 将布尔值转为中性中文文本喵~
func loliaBoolText(value bool) string {
	// 真值表示要求或支持喵~
	if value {
		// 返回“是”喵~
		return "是"
	}
	// 假值返回“否”喵~
	return "否"
}

// loliaEndpointText 格式化 host:port 展示文本喵~
func loliaEndpointText(host string, port int) string {
	// 清理主机两侧空白喵~
	normalizedHost := strings.TrimSpace(host)
	// 喵~防御：缺少主机时无法组成有效地址喵~
	if normalizedHost == "" {
		// 返回统一占位符喵~
		return "—"
	}
	// 喵~防御：端口无效时只展示主机名喵~
	if port <= 0 {
		// 返回主机名喵~
		return normalizedHost
	}
	// 返回 host:port 形式喵~
	return fmt.Sprintf("%s:%d", normalizedHost, port)
}

// loliaTunnelRemoteText 生成隧道公网入口文本喵~
func loliaTunnelRemoteText(tunnel lolia.TunnelSummary) string {
	// 优先展示 HTTP/HTTPS 隧道绑定的自定义域名喵~
	if strings.TrimSpace(tunnel.CustomDomain) != "" {
		// 返回去除两侧空白的域名喵~
		return strings.TrimSpace(tunnel.CustomDomain)
	}
	// 否则展示节点地址与远程端口喵~
	return loliaEndpointText(tunnel.NodeAddress, tunnel.RemotePort)
}

// loliaNodeIsOnline 判断节点是否处于可创建隧道的在线状态喵~
func loliaNodeIsOnline(node lolia.Node) bool {
	// 统一转为小写以兼容服务端大小写差异喵~
	switch strings.ToLower(strings.TrimSpace(node.Status)) {
	case "online", "authenticated":
		// 两种状态均被 LoliaFrpClient 视为在线喵~
		return true
	default:
		// 喵~防御：offline、空值或未知状态均不允许创建隧道喵~
		return false
	}
}

// loliaNodeSupports 判断节点是否明确支持指定隧道协议喵~
func loliaNodeSupports(node lolia.Node, tunnelType string) bool {
	// 统一清理目标协议名喵~
	normalizedType := strings.ToLower(strings.TrimSpace(tunnelType))
	// 喵~防御：空协议不应匹配任何节点喵~
	if normalizedType == "" {
		// 返回 false 喵~
		return false
	}
	// 逐个比较节点声明的协议，忽略大小写与两侧空白喵~
	for _, supportedProtocol := range node.SupportedProtocols {
		// 检查当前协议是否与目标一致喵~
		if strings.EqualFold(strings.TrimSpace(supportedProtocol), normalizedType) {
			// 找到匹配协议，允许选择该节点喵~
			return true
		}
	}
	// 喵~防御：协议列表缺失或不包含目标协议时不可选择喵~
	return false
}
