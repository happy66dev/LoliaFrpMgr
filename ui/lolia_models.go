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
const loliaTunnelColumnCount = 9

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
	// NeedKYC 表示是否只显示需要实名认证的节点喵~
	NeedKYC bool
	// HighTraffic 表示是否只显示大流量节点喵~
	HighTraffic bool
	// RegionCode 是地区代码筛选，空字符串表示全部区域喵~
	RegionCode string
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
	// 喵~防御：勾选需实名标签时只保留要求实名认证的节点喵~
	if m.filter.NeedKYC && !node.NeedKYC {
		// 不需要实名的节点不显示喵~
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
	return &loliaTunnelModel{sortColumn: -1, sortOrder: walk.SortAscending}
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
	// 保存筛选和排序后的展示行喵~
	m.items = visibleRows
	// 通知 TableView 重置全部行喵~
	m.PublishRowsReset()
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
		// 备注按文本排序喵~
		return compareLoliaStrings(left.Summary.Remark, right.Summary.Remark)
	case 1:
		// 隧道名按文本排序喵~
		return compareLoliaStrings(left.Summary.Name, right.Summary.Name)
	case 2:
		// 类型按文本排序喵~
		return compareLoliaStrings(left.Summary.Type, right.Summary.Type)
	case 3:
		// 状态按中文展示文本排序喵~
		return compareLoliaStrings(loliaTunnelStatusText(left.Summary.Status), loliaTunnelStatusText(right.Summary.Status))
	case 4:
		// 本地目标按 host:port 展示文本排序喵~
		return compareLoliaStrings(loliaEndpointText(left.Summary.LocalIP, left.Summary.LocalPort), loliaEndpointText(right.Summary.LocalIP, right.Summary.LocalPort))
	case 5:
		// 公网入口按域名或节点地址展示文本排序喵~
		return compareLoliaStrings(loliaTunnelRemoteText(left.Summary), loliaTunnelRemoteText(right.Summary))
	case 6:
		// 所属节点按节点名文本排序喵~
		return compareLoliaStrings(left.Summary.NodeName, right.Summary.NodeName)
	case 7:
		// 带宽限制按数值排序喵~
		return compareLoliaInts(left.Summary.BandwidthLimit, right.Summary.BandwidthLimit)
	case 8:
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
