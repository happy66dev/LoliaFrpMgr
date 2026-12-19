// 本文件提供 Lolia 节点与隧道表格的原生 walk 数据模型喵~
package ui

import (
	// fmt 用于拼接端口、负载和带宽等展示文本喵~
	"fmt"
	// sort 用于按列头选择对节点和隧道进行稳定排序喵~
	"sort"
	// strconv 用于把数字 ID 和端口转换为字符串喵~
	"strconv"
	// strings 用于处理协议、状态和空值展示喵~
	"strings"

	// walk 提供原生 Windows 表格模型基类喵~
	"github.com/lxn/walk"

	// lolia 提供节点和隧道 API 模型喵~
	"github.com/koho/frpmgr/pkg/lolia"
)

// loliaNodeColumnCount 是节点表的列数，供排序校验使用喵~
const loliaNodeColumnCount = 12

// loliaTunnelColumnCount 是隧道表的列数，供排序校验使用喵~
const loliaTunnelColumnCount = 10

// loliaNodeRow 是节点表的一行展示数据喵~
type loliaNodeRow struct {
	// Node 是该行对应的原始 Lolia 节点信息喵~
	Node lolia.Node
}

// loliaNodeFilter 是节点表的搜索与标签筛选条件喵~
type loliaNodeFilter struct {
	// Query 是搜索关键字，匹配节点 ID、名称、协议、状态和备注等文本喵~
	Query string
	// OnlineOnly 表示是否只显示在线或已认证节点喵~
	OnlineOnly bool
	// WithoutKYC 表示是否只显示不要求实名认证的节点喵~
	WithoutKYC bool
	// HighTraffic 表示是否只显示大流量节点喵~
	HighTraffic bool
	// RegionCode 是地区代码筛选，空字符串表示全部区域喵~
	RegionCode string
	// Protocol 是节点支持协议筛选，空字符串表示全部协议喵~
	Protocol string
}

// loliaNodeModel 是 Lolia 节点表使用的只读模型喵~
type loliaNodeModel struct {
	// ReflectTableModelBase 提供 walk 表格通知机制喵~
	walk.ReflectTableModelBase
	// all 保存当前账号返回的全部节点行喵~
	all []*loliaNodeRow
	// items 是当前展示的节点行喵~
	items []*loliaNodeRow
	// filter 保存搜索关键字和在线、实名、大流量、地区标签条件喵~
	filter loliaNodeFilter
	// sortColumn 是当前排序列索引，-1 表示保持接口返回顺序喵~
	sortColumn int
	// sortOrder 是当前升序或降序方向喵~
	sortOrder walk.SortOrder
	// sortChangedPublisher 用于通知 TableView 刷新列头排序图标喵~
	sortChangedPublisher walk.EventPublisher
}

// newLoliaNodeModel 创建一个空的节点表格模型喵~
func newLoliaNodeModel() *loliaNodeModel {
	// 返回可直接绑定到 TableView 的模型喵~
	return &loliaNodeModel{sortColumn: -1, sortOrder: walk.SortAscending}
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
	// 保存全部节点行，供筛选和排序后重新计算展示集合喵~
	m.all = rows
	// 按当前筛选和排序条件刷新表格喵~
	m.applyView()
}

// SetFilter 设置节点表的搜索关键字与标签筛选条件喵~
func (m *loliaNodeModel) SetFilter(filter loliaNodeFilter) {
	// 统一关键字大小写和两侧空白，方便匹配名称、协议和状态喵~
	filter.Query = strings.ToLower(strings.TrimSpace(filter.Query))
	// 统一地区代码大小写并清理两侧空白喵~
	filter.RegionCode = strings.ToUpper(strings.TrimSpace(filter.RegionCode))
	// 统一协议筛选值大小写并清理两侧空白喵~
	filter.Protocol = strings.ToLower(strings.TrimSpace(filter.Protocol))
	// 保存完整的节点筛选条件喵~
	m.filter = filter
	// 重新计算展示行并刷新表格喵~
	m.applyView()
}

// applyView 按筛选条件生成展示行并应用当前排序喵~
func (m *loliaNodeModel) applyView() {
	// 分配筛选后的行切片喵~
	visibleRows := make([]*loliaNodeRow, 0, len(m.all))
	// 逐行检查是否满足搜索和标签条件喵~
	for _, row := range m.all {
		// 喵~防御：nil 行没有可展示节点，直接跳过喵~
		if row == nil {
			// 跳过无效行喵~
			continue
		}
		// 满足条件时加入展示集合喵~
		if m.matchesFilter(row) {
			// 追加可见行喵~
			visibleRows = append(visibleRows, row)
		}
	}
	// 喵~防御：列索引无效时保持接口顺序，避免越界比较喵~
	if m.sortColumn >= 0 && m.sortColumn < loliaNodeColumnCount {
		// 使用稳定排序保持同值行之间的原有顺序喵~
		sort.SliceStable(visibleRows, func(leftIndex int, rightIndex int) bool {
			// 比较当前排序列的节点值喵~
			comparison := compareLoliaNodeRows(visibleRows[leftIndex], visibleRows[rightIndex], m.sortColumn)
			// 降序时反转比较结果喵~
			if m.sortOrder == walk.SortDescending {
				// 降序让较大的值排在前面喵~
				return comparison > 0
			}
			// 升序让较小的值排在前面喵~
			return comparison < 0
		})
	}
	// 保存筛选和排序后的展示行喵~
	m.items = visibleRows
	// 通知 TableView 重置全部行喵~
	m.PublishRowsReset()
}

// matchesFilter 判断节点行是否满足搜索关键字和全部标签条件喵~
func (m *loliaNodeModel) matchesFilter(row *loliaNodeRow) bool {
	// 取得节点原始数据喵~
	node := row.Node
	// 喵~防御：在线标签只允许 online 和 authenticated 状态喵~
	if m.filter.OnlineOnly && !loliaNodeIsOnline(node) {
		// 离线或未知状态不显示喵~
		return false
	}
	// 喵~防御：勾选无需实名筛选时只保留不要求实名认证的节点喵~
	if m.filter.WithoutKYC && node.NeedKYC {
		// 需要实名认证的节点不显示喵~
		return false
	}
	// 喵~防御：勾选大流量标签时只保留大流量节点喵~
	if m.filter.HighTraffic && !node.HighTraffic {
		// 非大流量节点不显示喵~
		return false
	}
	// 喵~防御：选择地区标签时只保留地区代码一致的节点喵~
	if m.filter.RegionCode != "" && !strings.EqualFold(strings.TrimSpace(node.RegionCode), m.filter.RegionCode) {
		// 其他地区节点不显示喵~
		return false
	}
	// 喵~防御：选择协议筛选时按统一协议组匹配节点喵~
	if !loliaNodeMatchesProtocolFilter(node, m.filter.Protocol) {
		// 不属于目标协议组或不支持目标协议的节点不显示喵~
		return false
	}
	// 喵~防御：关键字为空时无需拼接搜索文本喵~
	if m.filter.Query == "" {
		// 保留所有满足在线条件的节点喵~
		return true
	}
	// 把用户能看到的节点字段拼成不区分大小写的搜索文本喵~
	searchText := strings.ToLower(strings.Join([]string{
		strconv.Itoa(node.ID),
		node.Name,
		node.Status,
		loliaNodeStatusText(node.Status),
		node.RegionCode,
		strings.Join(node.SupportedProtocols, " "),
		node.Remark,
		node.FrpsVersion,
		node.AgentVersion,
	}, " "))
	// 检查关键字是否出现在节点文本中喵~
	return strings.Contains(searchText, m.filter.Query)
}

// ColumnSortable 返回节点表的指定列是否允许点击列头排序喵~
func (m *loliaNodeModel) ColumnSortable(col int) bool {
	// 喵~防御：只允许节点表中真实存在的列索引喵~
	return col >= 0 && col < loliaNodeColumnCount
}

// Sort 按列索引和排序方向重排节点表喵~
func (m *loliaNodeModel) Sort(col int, order walk.SortOrder) error {
	// 喵~防御：-1 表示取消排序，其他越界列索引必须拒绝喵~
	if col < -1 || col >= loliaNodeColumnCount {
		// 返回列索引错误喵~
		return fmt.Errorf("invalid Lolia node sort column: %d", col)
	}
	// 喵~防御：未知排序方向回退到升序喵~
	if order != walk.SortAscending && order != walk.SortDescending {
		// 使用安全的升序方向喵~
		order = walk.SortAscending
	}
	// 保存当前排序列喵~
	m.sortColumn = col
	// 保存当前排序方向喵~
	m.sortOrder = order
	// 按新排序条件刷新展示行喵~
	m.applyView()
	// 通知 TableView 更新列头排序图标喵~
	m.sortChangedPublisher.Publish()
	// 返回排序成功喵~
	return nil
}

// SortChanged 返回节点表排序变化事件喵~
func (m *loliaNodeModel) SortChanged() *walk.Event {
	// 返回事件发布器的原生事件喵~
	return m.sortChangedPublisher.Event()
}

// SortedColumn 返回节点表当前排序列索引喵~
func (m *loliaNodeModel) SortedColumn() int {
	// 返回当前排序列，-1 表示未排序喵~
	return m.sortColumn
}

// SortOrder 返回节点表当前排序方向喵~
func (m *loliaNodeModel) SortOrder() walk.SortOrder {
	// 返回当前升序或降序方向喵~
	return m.sortOrder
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
		// 第三列用 √/× 徽标文字展示节点状态喵~
		return loliaNodeStatusBadgeText(node.Status)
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

// loliaTunnelBadge 是隧道表最前面的综合状态徽标喵~
type loliaTunnelBadge int

const (
	// loliaTunnelBadgeLocalRunning 表示本机受管服务正在运行喵~
	loliaTunnelBadgeLocalRunning loliaTunnelBadge = iota
	// loliaTunnelBadgeLocalStopped 表示本机已导入配置但服务未启动喵~
	loliaTunnelBadgeLocalStopped
	// loliaTunnelBadgeNonLocalOnline 表示本机没有配置但远端隧道在线喵~
	loliaTunnelBadgeNonLocalOnline
	// loliaTunnelBadgeNonLocalOffline 表示本机没有配置且远端隧道离线喵~
	loliaTunnelBadgeNonLocalOffline
	// loliaTunnelBadgeNodeOffline 表示隧道所属 frp 节点离线喵~
	loliaTunnelBadgeNodeOffline
)

// loliaLocalTunnelState 表示本机受管配置对一条隧道的状态喵~
type loliaLocalTunnelState int

const (
	// loliaLocalTunnelAbsent 表示本机没有该隧道的受管配置喵~
	loliaLocalTunnelAbsent loliaLocalTunnelState = iota
	// loliaLocalTunnelStopped 表示本机已导入配置但服务未启动喵~
	loliaLocalTunnelStopped
	// loliaLocalTunnelRunning 表示本机受管服务正在运行喵~
	loliaLocalTunnelRunning
)

// loliaTunnelRow 是隧道表的一行展示数据喵~
type loliaTunnelRow struct {
	// Summary 是该行对应的原始 Lolia 隧道摘要喵~
	Summary lolia.TunnelSummary
	// Badge 是该隧道根据本机和节点状态计算出的徽标喵~
	Badge loliaTunnelBadge
	// isGroup 标记这一行是否为分组标题行喵~
	isGroup bool
	// groupKey 是分组标题行对应的分组键喵~
	groupKey string
	// groupTitle 是分组标题行显示的文本喵~
	groupTitle string
}

// loliaTunnelGroup 是隧道分组时的临时聚合结构喵~
type loliaTunnelGroup struct {
	// key 是分组唯一键喵~
	key string
	// title 是分组名称喵~
	title string
	// rows 是组内隧道行喵~
	rows []*loliaTunnelRow
	// badge 是状态分组对应的徽标枚举喵~
	badge loliaTunnelBadge
	// protocolOrder 是协议分组的固定展示顺序喵~
	protocolOrder int
}

// loliaTunnelFilter 是隧道表的搜索与标签筛选条件喵~
type loliaTunnelFilter struct {
	// Query 是搜索关键字，匹配备注、名称、类型、状态、节点和本地目标等文本喵~
	Query string
	// OnlineOnly 表示是否只显示在线隧道喵~
	OnlineOnly bool
	// TunnelType 是协议类型筛选，空字符串表示全部类型喵~
	TunnelType string
}

// loliaTunnelModel 是 Lolia 隧道表使用的只读模型喵~
type loliaTunnelModel struct {
	// ReflectTableModelBase 提供 walk 表格通知机制喵~
	walk.ReflectTableModelBase
	// all 保存当前账号返回的全部隧道行喵~
	all []*loliaTunnelRow
	// items 是当前展示的隧道行喵~
	items []*loliaTunnelRow
	// filter 保存搜索关键字、在线标签和协议类型条件喵~
	filter loliaTunnelFilter
	// groupBy 是当前分组维度，空字符串表示不分组喵~
	groupBy string
	// collapsedGroups 记录按分组键折叠的组，true 表示隐藏该组隧道行喵~
	collapsedGroups map[string]bool
	// localStates 保存本机受管配置对每条隧道的状态喵~
	localStates map[string]loliaLocalTunnelState
	// nodeOnline 保存已知节点的在线状态，缺失表示节点列表未包含该节点喵~
	nodeOnline map[int]bool
	// sortColumn 是当前排序列索引，-1 表示保持接口返回顺序喵~
	sortColumn int
	// sortOrder 是当前升序或降序方向喵~
	sortOrder walk.SortOrder
	// sortChangedPublisher 用于通知 TableView 刷新列头排序图标喵~
	sortChangedPublisher walk.EventPublisher
}

// newLoliaTunnelModel 创建一个空的隧道表格模型喵~
func newLoliaTunnelModel() *loliaTunnelModel {
	// 返回可直接绑定到 TableView 的模型喵~
	return &loliaTunnelModel{
		// 默认不分组喵~
		groupBy: "",
		// 默认没有折叠分组喵~
		collapsedGroups: make(map[string]bool),
		// 默认没有本机受管状态喵~
		localStates: make(map[string]loliaLocalTunnelState),
		// 默认没有节点在线快照喵~
		nodeOnline: make(map[int]bool),
		// 默认不排序喵~
		sortColumn: -1,
		// 默认排序方向为升序喵~
		sortOrder: walk.SortAscending,
	}
}

// SetTunnels 用最新隧道快照替换表格内容并通知原生控件刷新喵~
func (m *loliaTunnelModel) SetTunnels(tunnels []lolia.TunnelSummary) {
	// 分配与输入长度一致的新行切片喵~
	rows := make([]*loliaTunnelRow, 0, len(tunnels))
	// 逐个包装隧道摘要，保留名称和节点 ID 供启动使用喵~
	for _, tunnel := range tunnels {
		// 把摘要复制到行对象，避免后续界面修改影响 API 原始值喵~
		tunnelCopy := tunnel
		// 追加新的隧道行喵~
		rows = append(rows, &loliaTunnelRow{Summary: tunnelCopy})
	}
	// 保存全部隧道行，供筛选和排序后重新计算展示集合喵~
	m.all = rows
	// 按当前筛选和排序条件刷新表格喵~
	m.applyView()
}

// SetGroupBy 设置隧道表分组维度喵~
func (m *loliaTunnelModel) SetGroupBy(groupBy string) {
	// 统一小写并清理两侧空白，方便比较分组维度喵~
	normalizedGroupBy := strings.ToLower(strings.TrimSpace(groupBy))
	// 喵~防御：未知分组维度回退为不分组喵~
	switch normalizedGroupBy {
	case "node", "status", "protocol":
		// 保留已知分组维度喵~
	default:
		// 未知值不改变用户看到的分组方式喵~
		normalizedGroupBy = ""
	}
	// 喵~防御：分组维度没有变化时避免重复重置表格和选择喵~
	if m.groupBy == normalizedGroupBy {
		// 直接返回等待其他条件变化喵~
		return
	}
	// 保存新的分组维度喵~
	m.groupBy = normalizedGroupBy
	// 切换分组维度后清空旧维度的折叠状态喵~
	m.collapsedGroups = make(map[string]bool)
	// 按新分组维度重新生成展示行喵~
	m.applyView()
}

// SetTunnelContext 更新本机受管状态与节点在线快照喵~
func (m *loliaTunnelModel) SetTunnelContext(localStates map[string]loliaLocalTunnelState, nodes []lolia.Node) {
	// 复制本地状态映射，避免调用方后续修改影响表格喵~
	copiedLocalStates := make(map[string]loliaLocalTunnelState, len(localStates))
	// 逐个清理隧道名后保存本机状态喵~
	for tunnelName, localState := range localStates {
		// 清理隧道名两侧空白喵~
		normalizedTunnelName := strings.TrimSpace(tunnelName)
		// 喵~防御：空隧道名不写入状态映射喵~
		if normalizedTunnelName == "" {
			// 跳过无效名称喵~
			continue
		}
		// 保存本机状态喵~
		copiedLocalStates[normalizedTunnelName] = localState
	}
	// 替换本地状态映射喵~
	m.localStates = copiedLocalStates
	// 根据最新节点快照建立已知节点的在线映射喵~
	nodeOnline := make(map[int]bool, len(nodes))
	// 逐个节点计算在线状态喵~
	for _, node := range nodes {
		// 保存节点是否在线，缺失键表示节点列表未包含该节点喵~
		nodeOnline[node.ID] = loliaNodeIsOnline(node)
	}
	// 替换节点在线映射喵~
	m.nodeOnline = nodeOnline
	// 重新计算徽标和分组标题喵~
	m.applyView()
}

// refreshBadges 重新计算所有隧道的综合状态徽标喵~
func (m *loliaTunnelModel) refreshBadges() {
	// 逐条更新当前全部隧道行喵~
	for _, row := range m.all {
		// 喵~防御：nil 行没有隧道摘要可计算喵~
		if row == nil {
			// 跳过无效行喵~
			continue
		}
		// 保存根据当前上下文计算出的徽标喵~
		row.Badge = m.badgeForTunnel(row.Summary)
	}
}

// badgeForTunnel 根据节点离线、本机服务和远端状态计算徽标喵~
func (m *loliaTunnelModel) badgeForTunnel(tunnel lolia.TunnelSummary) loliaTunnelBadge {
	// 喵~防御：节点明确离线时优先显示节点离线，避免把无法连接的隧道误报为本机正在跑喵~
	if online, known := m.nodeOnline[tunnel.NodeID]; known && !online {
		// 返回节点离线徽标喵~
		return loliaTunnelBadgeNodeOffline
	}
	// 读取本机受管配置状态喵~
	switch m.localStates[strings.TrimSpace(tunnel.Name)] {
	case loliaLocalTunnelRunning:
		// 本机服务正在运行喵~
		return loliaTunnelBadgeLocalRunning
	case loliaLocalTunnelStopped:
		// 本机已经导入但服务尚未启动喵~
		return loliaTunnelBadgeLocalStopped
	}
	// 本机没有配置时根据远端隧道在线状态区分喵~
	if loliaTunnelIsOnline(tunnel) {
		// 返回非本机在线徽标喵~
		return loliaTunnelBadgeNonLocalOnline
	}
	// 返回非本机离线徽标喵~
	return loliaTunnelBadgeNonLocalOffline
}

// tunnelGroupInfo 返回隧道在当前分组维度下的键、标题和排序信息喵~
func (m *loliaTunnelModel) tunnelGroupInfo(row *loliaTunnelRow) (string, string, loliaTunnelBadge, int) {
	// 取得隧道摘要喵~
	tunnel := row.Summary
	// 按当前分组维度计算分组信息喵~
	switch m.groupBy {
	case "node":
		// 清理节点名称两侧空白喵~
		nodeName := strings.TrimSpace(tunnel.NodeName)
		// 喵~防御：节点名称为空时回退节点 ID，避免分组标题空白喵~
		if nodeName == "" {
			// 使用节点 ID 生成可读占位标题喵~
			nodeName = fmt.Sprintf("节点 %d", tunnel.NodeID)
		}
		// 返回节点分组键、标题和默认排序信息喵~
		return "node:" + strconv.Itoa(tunnel.NodeID), "节点：" + nodeName, 0, 0
	case "status":
		// 返回状态分组键、标题和徽标枚举顺序喵~
		return "status:" + strconv.Itoa(int(row.Badge)), "状态：" + row.Badge.Title(), row.Badge, 0
	case "protocol":
		// 统一协议名为小写喵~
		normalizedProtocol := strings.ToLower(strings.TrimSpace(tunnel.Type))
		// 转成大写展示文本喵~
		protocolTitle := strings.ToUpper(normalizedProtocol)
		// 喵~防御：空协议不能显示为空标题喵~
		if protocolTitle == "" {
			// 使用中性占位文本喵~
			protocolTitle = "未知协议"
		}
		// 返回协议分组键、标题和固定展示顺序喵~
		return "protocol:" + normalizedProtocol, "协议：" + protocolTitle, 0, loliaTunnelProtocolGroupOrder(normalizedProtocol)
	default:
		// 喵~防御：不分组时不使用分组信息喵~
		return "", "", 0, 0
	}
}

// compareLoliaTunnelGroups 比较两个分组的展示顺序喵~
func compareLoliaTunnelGroups(left *loliaTunnelGroup, right *loliaTunnelGroup, groupBy string) int {
	// 喵~防御：nil 分组不参与排序喵~
	if left == nil || right == nil {
		// 返回相等避免 panic 喵~
		return 0
	}
	// 按当前分组维度选择排序依据喵~
	switch groupBy {
	case "status":
		// 状态分组按徽标枚举顺序展示喵~
		return compareLoliaInts(int(left.badge), int(right.badge))
	case "protocol":
		// 协议分组先按固定顺序比较喵~
		if left.protocolOrder != right.protocolOrder {
			// 顺序不同时返回固定顺序差喵~
			return compareLoliaInts(left.protocolOrder, right.protocolOrder)
		}
		// 固定顺序相同后按协议键排序喵~
		return compareLoliaStrings(left.key, right.key)
	default:
		// 节点分组按可读标题排序喵~
		return compareLoliaStrings(left.title, right.title)
	}
}

// loliaTunnelProtocolGroupOrder 返回协议分组的固定展示顺序喵~
func loliaTunnelProtocolGroupOrder(protocol string) int {
	// 按筛选下拉框相同的常用顺序排列协议喵~
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "tcp":
		// TCP 分组排在最前喵~
		return 0
	case "udp":
		// UDP 分组排在第二位喵~
		return 1
	case "http":
		// HTTP 分组排在第三位喵~
		return 2
	case "https":
		// HTTPS 分组排在第四位喵~
		return 3
	default:
		// 未知协议统一排在后面喵~
		return 4
	}
}

// SetFilter 设置隧道表的搜索关键字与标签筛选条件喵~
func (m *loliaTunnelModel) SetFilter(filter loliaTunnelFilter) {
	// 统一关键字大小写和两侧空白，方便匹配名称、类型和节点喵~
	filter.Query = strings.ToLower(strings.TrimSpace(filter.Query))
	// 统一协议类型大小写并清理两侧空白喵~
	filter.TunnelType = strings.ToLower(strings.TrimSpace(filter.TunnelType))
	// 保存完整的隧道筛选条件喵~
	m.filter = filter
	// 重新计算展示行并刷新表格喵~
	m.applyView()
}

// applyView 按筛选条件生成展示行并应用当前排序喵~
func (m *loliaTunnelModel) applyView() {
	// 先刷新所有隧道的综合状态徽标喵~
	m.refreshBadges()
	// 分配筛选后的行切片喵~
	visibleRows := make([]*loliaTunnelRow, 0, len(m.all))
	// 逐行检查是否满足搜索和标签条件喵~
	for _, row := range m.all {
		// 喵~防御：nil 行没有可展示隧道，直接跳过喵~
		if row == nil {
			// 跳过无效行喵~
			continue
		}
		// 满足条件时加入展示集合喵~
		if m.matchesFilter(row) {
			// 追加可见行喵~
			visibleRows = append(visibleRows, row)
		}
	}
	// 喵~防御：列索引无效时保持接口顺序，避免越界比较喵~
	if m.sortColumn >= 0 && m.sortColumn < loliaTunnelColumnCount {
		// 使用稳定排序保持同值行之间的原有顺序喵~
		sort.SliceStable(visibleRows, func(leftIndex int, rightIndex int) bool {
			// 比较当前排序列的隧道值喵~
			comparison := compareLoliaTunnelRows(visibleRows[leftIndex], visibleRows[rightIndex], m.sortColumn)
			// 降序时反转比较结果喵~
			if m.sortOrder == walk.SortDescending {
				// 降序让较大的值排在前面喵~
				return comparison > 0
			}
			// 升序让较小的值排在前面喵~
			return comparison < 0
		})
	}
	// 喵~防御：不分组时直接展示筛选和排序后的隧道喵~
	if m.groupBy == "" {
		// 保存筛选和排序后的展示行喵~
		m.items = visibleRows
		// 通知 TableView 重置全部行喵~
		m.PublishRowsReset()
		// 返回等待下一次筛选或排序变化喵~
		return
	}
	// 按当前分组维度聚合可见隧道行喵~
	groups := make(map[string]*loliaTunnelGroup)
	// 记录分组首次出现的顺序，供后续稳定排序喵~
	groupKeys := make([]string, 0)
	// 逐个把隧道归入分组喵~
	for _, row := range visibleRows {
		// 取得分组键、标题和排序信息喵~
		key, title, badge, protocolOrder := m.tunnelGroupInfo(row)
		// 取得已有分组喵~
		group := groups[key]
		// 喵~防御：首次遇到的分组需要创建聚合结构喵~
		if group == nil {
			// 创建分组并保存显示所需信息喵~
			group = &loliaTunnelGroup{key: key, title: title, badge: badge, protocolOrder: protocolOrder}
			// 保存分组供后续行追加喵~
			groups[key] = group
			// 记录分组键喵~
			groupKeys = append(groupKeys, key)
		}
		// 把当前隧道追加到分组内喵~
		group.rows = append(group.rows, row)
	}
	// 按当前分组维度对分组排序喵~
	sort.SliceStable(groupKeys, func(leftIndex int, rightIndex int) bool {
		// 比较左右分组并保持稳定顺序喵~
		return compareLoliaTunnelGroups(groups[groupKeys[leftIndex]], groups[groupKeys[rightIndex]], m.groupBy) < 0
	})
	// 分配包含分组标题行的最终展示切片喵~
	groupedRows := make([]*loliaTunnelRow, 0, len(visibleRows)+len(groupKeys))
	// 按排序后的分组生成标题行和隧道行喵~
	for _, key := range groupKeys {
		// 取得当前分组喵~
		group := groups[key]
		// 根据分组是否折叠选择展开或折叠的指示符喵~
		groupMarker := "▾"
		// 已折叠分组使用向右三角并在标题中标注喵~
		if m.collapsedGroups[key] {
			// 提示用户可以双击或回车重新展开喵~
			groupMarker = "▸"
		}
		// 追加分组标题行，并附带折叠标记和组内隧道数量喵~
		groupedRows = append(groupedRows, &loliaTunnelRow{isGroup: true, groupKey: key, groupTitle: fmt.Sprintf("%s %s（%d）", groupMarker, group.title, len(group.rows))})
		// 已折叠时隐藏组内隧道行喵~
		if m.collapsedGroups[key] {
			// 继续处理下一个分组喵~
			continue
		}
		// 追加该组内的隧道行喵~
		groupedRows = append(groupedRows, group.rows...)
	}
	// 保存带分组标题行的展示集合喵~
	m.items = groupedRows
	// 通知 TableView 重置全部行喵~
	m.PublishRowsReset()
}

// ToggleTunnelGroup 切换指定展示行的分组折叠状态并返回是否切换成功喵~
func (m *loliaTunnelModel) ToggleTunnelGroup(rowIndex int) bool {
	// 喵~防御：越界或非分组标题行不处理喵~
	if rowIndex < 0 || rowIndex >= len(m.items) || m.items[rowIndex] == nil || !m.items[rowIndex].isGroup {
		// 返回未切换，让调用方保持原状态喵~
		return false
	}
	// 喵~防御：折叠状态表尚未初始化时创建空表喵~
	if m.collapsedGroups == nil {
		// 初始化空映射喵~
		m.collapsedGroups = make(map[string]bool)
	}
	// 取得当前分组唯一键喵~
	groupKey := m.items[rowIndex].groupKey
	// 反转该组的折叠状态喵~
	m.collapsedGroups[groupKey] = !m.collapsedGroups[groupKey]
	// 刷新显示行喵~
	m.applyView()
	// 返回已切换喵~
	return true
}

// matchesFilter 判断隧道行是否满足搜索关键字和全部标签条件喵~
func (m *loliaTunnelModel) matchesFilter(row *loliaTunnelRow) bool {
	// 取得隧道摘要原始数据喵~
	tunnel := row.Summary
	// 喵~防御：在线标签只显示 active 或 online 状态喵~
	if m.filter.OnlineOnly && !loliaTunnelIsOnline(tunnel) {
		// 离线或未知状态不显示喵~
		return false
	}
	// 喵~防御：选择协议类型标签时只保留类型一致的隧道喵~
	if m.filter.TunnelType != "" && !strings.EqualFold(strings.TrimSpace(tunnel.Type), m.filter.TunnelType) {
		// 其他协议类型不显示喵~
		return false
	}
	// 喵~防御：关键字为空时无需拼接搜索文本喵~
	if m.filter.Query == "" {
		// 保留所有满足在线条件的隧道喵~
		return true
	}
	// 把用户能看到的隧道字段拼成不区分大小写的搜索文本喵~
	searchText := strings.ToLower(strings.Join([]string{
		tunnel.Remark,
		tunnel.Name,
		tunnel.Type,
		tunnel.Status,
		loliaTunnelStatusText(tunnel.Status),
		tunnel.LocalIP,
		strconv.Itoa(tunnel.LocalPort),
		strconv.Itoa(tunnel.RemotePort),
		tunnel.CustomDomain,
		tunnel.NodeName,
		tunnel.NodeAddress,
		tunnel.ClientVersion,
		row.Badge.Title(),
	}, " "))
	// 检查关键字是否出现在隧道文本中喵~
	return strings.Contains(searchText, m.filter.Query)
}

// ColumnSortable 返回隧道表的指定列是否允许点击列头排序喵~
func (m *loliaTunnelModel) ColumnSortable(col int) bool {
	// 喵~防御：只允许隧道表中真实存在的列索引喵~
	return col >= 0 && col < loliaTunnelColumnCount
}

// Sort 按列索引和排序方向重排隧道表喵~
func (m *loliaTunnelModel) Sort(col int, order walk.SortOrder) error {
	// 喵~防御：-1 表示取消排序，其他越界列索引必须拒绝喵~
	if col < -1 || col >= loliaTunnelColumnCount {
		// 返回列索引错误喵~
		return fmt.Errorf("invalid Lolia tunnel sort column: %d", col)
	}
	// 喵~防御：未知排序方向回退到升序喵~
	if order != walk.SortAscending && order != walk.SortDescending {
		// 使用安全的升序方向喵~
		order = walk.SortAscending
	}
	// 保存当前排序列喵~
	m.sortColumn = col
	// 保存当前排序方向喵~
	m.sortOrder = order
	// 按新排序条件刷新展示行喵~
	m.applyView()
	// 通知 TableView 更新列头排序图标喵~
	m.sortChangedPublisher.Publish()
	// 返回排序成功喵~
	return nil
}

// SortChanged 返回隧道表排序变化事件喵~
func (m *loliaTunnelModel) SortChanged() *walk.Event {
	// 返回事件发布器的原生事件喵~
	return m.sortChangedPublisher.Event()
}

// SortedColumn 返回隧道表当前排序列索引喵~
func (m *loliaTunnelModel) SortedColumn() int {
	// 返回当前排序列，-1 表示未排序喵~
	return m.sortColumn
}

// SortOrder 返回隧道表当前排序方向喵~
func (m *loliaTunnelModel) SortOrder() walk.SortOrder {
	// 返回当前升序或降序方向喵~
	return m.sortOrder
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
	// 取出当前展示行喵~
	item := m.items[row]
	// 喵~防御：分组标题行只显示标题文本，不读取隧道摘要喵~
	if item.isGroup {
		// 分组标题只放在首列，避免其他列出现误导性文本喵~
		if col == 0 {
			// 返回带组内数量的分组标题喵~
			return item.groupTitle
		}
		// 其他列留空喵~
		return ""
	}
	// 取出对应隧道摘要喵~
	tunnel := item.Summary
	// 按列顺序返回适合中文界面的文本喵~
	switch col {
	case 0:
		// 第一列显示综合状态徽标文本喵~
		return item.Badge.Title()
	case 1:
		// 第二列显示备注，方便用户识别隧道用途喵~
		return displayOrDash(tunnel.Remark)
	case 2:
		// 第三列显示完整 Lolia 隧道名喵~
		return displayOrDash(tunnel.Name)
	case 3:
		// 第四列显示大写协议类型喵~
		return displayOrDash(strings.ToUpper(tunnel.Type))
	case 4:
		// 第五列显示隧道状态喵~
		return loliaTunnelStatusText(tunnel.Status)
	case 5:
		// 第六列显示本地转发目标喵~
		return loliaEndpointText(tunnel.LocalIP, tunnel.LocalPort)
	case 6:
		// 第七列显示公网访问入口或域名喵~
		return loliaTunnelRemoteText(tunnel)
	case 7:
		// 第八列显示所属节点名称喵~
		return displayOrDash(tunnel.NodeName)
	case 8:
		// 第九列显示带宽限制喵~
		return loliaTunnelBandwidthText(tunnel.BandwidthLimit)
	case 9:
		// 第十列显示最近连接的客户端版本喵~
		return displayOrDash(tunnel.ClientVersion)
	default:
		// 喵~防御：未知列返回空字符串而不是越界访问喵~
		return ""
	}
}

// TunnelAt 返回指定行对应的隧道摘要喵~
func (m *loliaTunnelModel) TunnelAt(index int) (lolia.TunnelSummary, bool) {
	// 喵~防御：索引越界时返回零值与 false 喵~
	if index < 0 || index >= len(m.items) || m.items[index].isGroup {
		// 返回未找到状态喵~
		return lolia.TunnelSummary{}, false
	}
	// 返回该行的隧道摘要副本和找到标记喵~
	return m.items[index].Summary, true
}

// RowAt 返回指定展示行的模型行对象，供样式回调读取分组和徽标喵~
func (m *loliaTunnelModel) RowAt(index int) *loliaTunnelRow {
	// 喵~防御：索引越界时返回 nil 喵~
	if index < 0 || index >= len(m.items) {
		// 返回 nil 让调用方跳过样式处理喵~
		return nil
	}
	// 返回当前展示行喵~
	return m.items[index]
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

// loliaNodeStatusBadgeText 为节点状态增加 √ 在线或 × 离线的前缀徽标喵~
func loliaNodeStatusBadgeText(status string) string {
	// 统一转为小写以匹配服务端可能的大小写差异喵~
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "online", "authenticated":
		// 可连接的在线节点使用对勾前缀喵~
		return "√ " + loliaNodeStatusText(status)
	case "offline":
		// 离线节点使用叉号前缀提醒不可选择喵~
		return "× " + loliaNodeStatusText(status)
	default:
		// 喵~防御：未知或空状态不猜测在线，保持原文本或占位符喵~
		return loliaNodeStatusText(status)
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

// Title 返回隧道综合状态徽标的中性展示文本喵~
func (badge loliaTunnelBadge) Title() string {
	// 按徽标枚举返回用户能直接理解的中文状态喵~
	switch badge {
	case loliaTunnelBadgeLocalRunning:
		// 本机服务正在运行喵~
		return "本机正在跑"
	case loliaTunnelBadgeLocalStopped:
		// 本机已有受管配置但服务未启动喵~
		return "本机已导入 · 未启动"
	case loliaTunnelBadgeNonLocalOnline:
		// 本机没有配置但远端隧道在线喵~
		return "非本机 · 在线"
	case loliaTunnelBadgeNonLocalOffline:
		// 本机没有配置且远端隧道离线喵~
		return "非本机 · 离线"
	case loliaTunnelBadgeNodeOffline:
		// 隧道所属 frp 节点离线喵~
		return "frp 节点离线"
	default:
		// 喵~防御：未知枚举值不猜测为某种业务状态喵~
		return "未知状态"
	}
}

// loliaTunnelBadgeTextColor 返回隧道徽标文字使用的颜色喵~
func loliaTunnelBadgeTextColor(badge loliaTunnelBadge) walk.Color {
	// 按徽标语义返回足够对比度的文字色，不再设置单元格底色喵~
	switch badge {
	case loliaTunnelBadgeLocalRunning:
		// 本机运行使用绿色文字喵~
		return walk.RGB(27, 94, 32)
	case loliaTunnelBadgeLocalStopped:
		// 已导入未启动使用琥珀色文字喵~
		return walk.RGB(120, 86, 0)
	case loliaTunnelBadgeNonLocalOnline:
		// 非本机在线使用蓝色文字喵~
		return walk.RGB(13, 71, 161)
	case loliaTunnelBadgeNonLocalOffline:
		// 非本机离线使用灰色文字喵~
		return walk.RGB(97, 97, 97)
	case loliaTunnelBadgeNodeOffline:
		// frp 节点离线使用红色文字喵~
		return walk.RGB(183, 28, 28)
	default:
		// 喵~防御：未知徽标使用普通黑色文字喵~
		return walk.RGB(0, 0, 0)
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

// loliaNodeMatchesProtocolFilter 判断节点是否匹配协议筛选，其中 HTTP 与 HTTPS 合并为一类喵~
func loliaNodeMatchesProtocolFilter(node lolia.Node, protocol string) bool {
	// 统一清理协议名大小写和两侧空白喵~
	normalizedProtocol := strings.ToLower(strings.TrimSpace(protocol))
	// 喵~防御：空协议表示不做协议筛选，保留所有节点喵~
	if normalizedProtocol == "" {
		// 空条件直接匹配喵~
		return true
	}
	// 按主人要求把 HTTP 和 HTTPS 合为同一筛选协议组喵~
	if normalizedProtocol == "http" || normalizedProtocol == "https" {
		// 节点支持 HTTP 或 HTTPS 任一协议都算匹配喵~
		return loliaNodeSupports(node, "http") || loliaNodeSupports(node, "https")
	}
	// 其他协议沿用原有的大小写不敏感精确匹配喵~
	return loliaNodeSupports(node, normalizedProtocol)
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

// loliaTunnelIsOnline 判断隧道是否处于在线状态喵~
func loliaTunnelIsOnline(tunnel lolia.TunnelSummary) bool {
	// 统一转为小写以兼容服务端大小写差异喵~
	switch strings.ToLower(strings.TrimSpace(tunnel.Status)) {
	case "active", "online":
		// 两种状态都视为在线隧道喵~
		return true
	default:
		// 喵~防御：inactive、空值或未知状态均按离线处理喵~
		return false
	}
}

// compareLoliaNodeRows 比较节点表两行的当前排序列值喵~
func compareLoliaNodeRows(left *loliaNodeRow, right *loliaNodeRow, column int) int {
	// 按列索引比较对应的节点字段喵~
	switch column {
	case 0:
		// 节点 ID 按数值排序喵~
		return compareLoliaInts(left.Node.ID, right.Node.ID)
	case 1:
		// 节点名称按不区分大小写的文本排序喵~
		return compareLoliaStrings(left.Node.Name, right.Node.Name)
	case 2:
		// 节点状态按中文展示文本排序喵~
		return compareLoliaStrings(loliaNodeStatusText(left.Node.Status), loliaNodeStatusText(right.Node.Status))
	case 3:
		// 地区代码按文本排序喵~
		return compareLoliaStrings(left.Node.RegionCode, right.Node.RegionCode)
	case 4:
		// 支持协议按展示文本排序喵~
		return compareLoliaStrings(loliaProtocolsText(left.Node.SupportedProtocols), loliaProtocolsText(right.Node.SupportedProtocols))
	case 5:
		// 节点带宽按数值排序喵~
		return compareLoliaInts(left.Node.Bandwidth, right.Node.Bandwidth)
	case 6:
		// 负载按浮点数值排序，缺失值放在升序末尾喵~
		return compareLoliaFloatPointers(left.Node.Load, right.Node.Load)
	case 7:
		// 流量倍率按浮点数值排序，缺失值放在升序末尾喵~
		return compareLoliaFloatPointers(left.Node.TrafficRatio, right.Node.TrafficRatio)
	case 8:
		// 是否要求实名按布尔值排序喵~
		return compareLoliaBools(left.Node.NeedKYC, right.Node.NeedKYC)
	case 9:
		// 是否大流量按布尔值排序喵~
		return compareLoliaBools(left.Node.HighTraffic, right.Node.HighTraffic)
	case 10:
		// 备注按文本排序喵~
		return compareLoliaStrings(left.Node.Remark, right.Node.Remark)
	case 11:
		// frps 版本按文本排序喵~
		return compareLoliaStrings(left.Node.FrpsVersion, right.Node.FrpsVersion)
	default:
		// 喵~防御：未知列不改变顺序喵~
		return 0
	}
}

// compareLoliaTunnelRows 比较隧道表两行的当前排序列值喵~
func compareLoliaTunnelRows(left *loliaTunnelRow, right *loliaTunnelRow, column int) int {
	// 按列索引比较对应的隧道字段喵~
	switch column {
	case 0:
		// 综合状态徽标按用户列出的状态顺序排序喵~
		return compareLoliaInts(int(left.Badge), int(right.Badge))
	case 1:
		// 备注按文本排序喵~
		return compareLoliaStrings(left.Summary.Remark, right.Summary.Remark)
	case 2:
		// 隧道名按文本排序喵~
		return compareLoliaStrings(left.Summary.Name, right.Summary.Name)
	case 3:
		// 类型按文本排序喵~
		return compareLoliaStrings(left.Summary.Type, right.Summary.Type)
	case 4:
		// 状态按中文展示文本排序喵~
		return compareLoliaStrings(loliaTunnelStatusText(left.Summary.Status), loliaTunnelStatusText(right.Summary.Status))
	case 5:
		// 本地目标按 host:port 展示文本排序喵~
		return compareLoliaStrings(loliaEndpointText(left.Summary.LocalIP, left.Summary.LocalPort), loliaEndpointText(right.Summary.LocalIP, right.Summary.LocalPort))
	case 6:
		// 公网入口按域名或节点地址展示文本排序喵~
		return compareLoliaStrings(loliaTunnelRemoteText(left.Summary), loliaTunnelRemoteText(right.Summary))
	case 7:
		// 所属节点按节点名文本排序喵~
		return compareLoliaStrings(left.Summary.NodeName, right.Summary.NodeName)
	case 8:
		// 带宽限制按数值排序喵~
		return compareLoliaInts(left.Summary.BandwidthLimit, right.Summary.BandwidthLimit)
	case 9:
		// 客户端版本按文本排序喵~
		return compareLoliaStrings(left.Summary.ClientVersion, right.Summary.ClientVersion)
	default:
		// 喵~防御：未知列不改变顺序喵~
		return 0
	}
}

// compareLoliaInts 比较两个整数并返回排序结果喵~
func compareLoliaInts(left int, right int) int {
	// 左值小于右值时返回 -1 喵~
	if left < right {
		// 表示升序时左值应排在前面喵~
		return -1
	}
	// 左值大于右值时返回 1 喵~
	if left > right {
		// 表示升序时右值应排在前面喵~
		return 1
	}
	// 相等时返回 0 喵~
	return 0
}

// compareLoliaStrings 比较两个展示文本并忽略大小写与两侧空白喵~
func compareLoliaStrings(left string, right string) int {
	// 统一清理并转为小写后比较喵~
	return strings.Compare(strings.ToLower(strings.TrimSpace(left)), strings.ToLower(strings.TrimSpace(right)))
}

// compareLoliaBools 比较两个布尔值喵~
func compareLoliaBools(left bool, right bool) int {
	// 相等时返回 0 喵~
	if left == right {
		// 无需调整顺序喵~
		return 0
	}
	// false 排在 true 前面喵~
	if !left {
		// 左值为 false 时返回 -1 喵~
		return -1
	}
	// 左值为 true 时返回 1 喵~
	return 1
}

// compareLoliaFloatPointers 比较两个可空浮点数并把缺失值放在升序末尾喵~
func compareLoliaFloatPointers(left *float64, right *float64) int {
	// 两边都缺失时视为相等喵~
	if left == nil && right == nil {
		// 返回相等喵~
		return 0
	}
	// 左值缺失时排在右值后面喵~
	if left == nil {
		// 缺失值靠后喵~
		return 1
	}
	// 右值缺失时左值排在前面喵~
	if right == nil {
		// 缺失值靠后喵~
		return -1
	}
	// 比较两个浮点数值喵~
	if *left < *right {
		// 左值较小时返回 -1 喵~
		return -1
	}
	// 左值较大时返回 1 喵~
	if *left > *right {
		// 左值较大喵~
		return 1
	}
	// 数值相等时返回 0 喵~
	return 0
}
