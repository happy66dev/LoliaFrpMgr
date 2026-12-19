// 本文件实现与 frpmgr 风格一致的原生 Lolia 标签页及账号操作喵~
package ui

import (
	// context 用于取消页面关闭时尚未完成的网络请求喵~
	"context"
	// errors 用于识别业务错误和页面关闭取消喵~
	"errors"
	// fmt 用于格式化用户信息、状态和提示消息喵~
	"fmt"
	// os 用于区分会话文件不存在等正常情况喵~
	"os"
	// sort 用于把节点地区标签按字母顺序排列喵~
	"sort"
	// strings 用于清理输入、拼接状态和判断空值喵~
	"strings"
	// sync 用于保护页面关闭状态，避免异步回调访问已销毁控件喵~
	"sync"
	// time 用于计算 OAuth2 访问令牌到期时间喵~
	"time"

	// walk 提供原生 Windows 控件与事件喵~
	"github.com/lxn/walk"
	// 点导入 declarative 包，使用与 frpmgr 其他页面一致的声明式控件写法喵~
	. "github.com/lxn/walk/declarative"

	// consts 提供配置服务状态常量喵~
	"github.com/koho/frpmgr/pkg/consts"
	// config 用于声明待同步的 frpmgr 配置类型喵~
	"github.com/koho/frpmgr/pkg/config"
	// lolia 是 Lolia API 客户端喵~
	"github.com/koho/frpmgr/pkg/lolia"
	// loliaimport 用于合并同节点隧道并生成原版 frpc 标准 TOML 喵~
	"github.com/koho/frpmgr/pkg/loliaimport"
	// res 提供与 frpmgr 一致的图标、字体和颜色喵~
	"github.com/koho/frpmgr/pkg/res"
	// util 提供字节数量格式化喵~
	"github.com/koho/frpmgr/pkg/util"
	// services 提供运行中配置的热重载喵~
	"github.com/koho/frpmgr/services"
)

// loliaTunnelFilterValues 是隧道类型标签的内部值，首项表示全部类型喵~
var loliaTunnelFilterValues = []string{"", "tcp", "udp", "http", "https"}

// loliaTunnelFilterTitles 是隧道类型标签显示文本，与内部值顺序一致喵~
var loliaTunnelFilterTitles = []any{"全部类型", "TCP", "UDP", "HTTP", "HTTPS"}

// loliaNodeProtocolFilterValues 是节点协议筛选的内部值，HTTP 与 HTTPS 合并为同一项喵~
var loliaNodeProtocolFilterValues = []string{"", "tcp", "udp", "http"}

// loliaNodeProtocolFilterTitles 是节点协议筛选显示文本，HTTP/HTTPS 明确表示合并匹配喵~
var loliaNodeProtocolFilterTitles = []any{"全部协议", "TCP", "UDP", "HTTP/HTTPS"}

// loliaTunnelGroupValues 是隧道分组维度的内部值，首项表示不分组喵~
var loliaTunnelGroupValues = []string{"", "node", "status", "protocol"}

// loliaTunnelGroupTitles 是隧道分组维度显示文本，与内部值顺序一致喵~
var loliaTunnelGroupTitles = []any{"不分组", "按节点", "按状态", "按协议"}

// LoliaPage 是主窗口内的原生 Lolia 账号、节点与隧道管理页喵~
type LoliaPage struct {
	// TabPage 让页面直接嵌入现有主窗口 TabWidget 喵~
	*walk.TabPage
	// confPage 用于把同步的节点配置加入普通 frpmgr 配置列表并启动喵~
	confPage *ConfPage
	// client 是所有 Lolia API 请求共用的客户端喵~
	client *lolia.Client

	// tokenEdit 是保存访问令牌的密码输入框喵~
	tokenEdit *walk.LineEdit
	// tokenKindCombo 让用户明确选择旧版 JWT 或 OAuth2 令牌喵~
	tokenKindCombo *walk.ComboBox
	// saveButton 保存并查询账号信息喵~
	saveButton *walk.PushButton
	// oauthButton 打开 OAuth2 设备授权登录喵~
	oauthButton *walk.PushButton
	// logoutButton 清除本地登录信息喵~
	logoutButton *walk.PushButton
	// refreshButton 刷新账号、节点和隧道喵~
	refreshButton *walk.PushButton
	// checkinButton 执行每日签到喵~
	checkinButton *walk.PushButton
	// userInfoLabel 显示已查询到的账号、流量和额度摘要喵~
	userInfoLabel *walk.Label
	// statusLabel 显示加载、错误和操作结果提示喵~
	statusLabel *walk.Label
	// navList 是左侧原生导航列表，用于切换用户信息、节点信息和隧道喵~
	navList *walk.ListBox
	// contentHost 承载当前左侧导航选中的右侧内容面板喵~
	contentHost *walk.Composite
	// userInfoPanel 是用户信息与账号操作的右侧内容面板喵~
	userInfoPanel *walk.Composite
	// nodePanel 是节点信息的右侧内容面板喵~
	nodePanel *walk.Composite
	// tunnelPanel 是隧道信息的右侧内容面板喵~
	tunnelPanel *walk.Composite
	// nodeFilterEdit 是节点表搜索框喵~
	nodeFilterEdit *walk.LineEdit
	// nodeOnlineOnlyCheck 控制节点表是否只显示在线节点喵~
	nodeOnlineOnlyCheck *walk.CheckBox
	// nodeNoKYCCheck 控制节点表是否只显示无需实名认证的节点喵~
	nodeNoKYCCheck *walk.CheckBox
	// nodeHighTrafficCheck 控制节点表是否只显示大流量节点喵~
	nodeHighTrafficCheck *walk.CheckBox
	// nodeRegionCombo 选择节点地区标签，首项表示全部区域喵~
	nodeRegionCombo *walk.ComboBox
	// nodeRegionCodes 与地区下拉框索引一一对应，空字符串表示全部区域喵~
	nodeRegionCodes []string
	// nodeTypeCombo 选择节点支持的协议，首项表示全部协议喵~
	nodeTypeCombo *walk.ComboBox
	// tunnelFilterEdit 是隧道表搜索框喵~
	tunnelFilterEdit *walk.LineEdit
	// tunnelOnlineOnlyCheck 控制隧道表是否只显示在线隧道喵~
	tunnelOnlineOnlyCheck *walk.CheckBox
	// tunnelTypeCombo 选择隧道协议类型标签，首项表示全部类型喵~
	tunnelTypeCombo *walk.ComboBox
	// tunnelGroupCombo 选择隧道分组维度，首项表示不分组喵~
	tunnelGroupCombo *walk.ComboBox

	// nodeTable 是原生节点列表控件喵~
	nodeTable *walk.TableView
	// tunnelTable 是支持多选的隧道列表控件喵~
	tunnelTable *walk.TableView
	// nodeModel 是节点表格模型喵~
	nodeModel *loliaNodeModel
	// tunnelModel 是隧道表格模型喵~
	tunnelModel *loliaTunnelModel
	// nodeRefreshAction 是节点页刷新按钮喵~
	nodeRefreshAction *walk.Action
	// nodeCreateAction 是用当前选中节点创建隧道的按钮喵~
	nodeCreateAction *walk.Action
	// tunnelRefreshAction 是隧道页刷新按钮喵~
	tunnelRefreshAction *walk.Action
	// tunnelCreateAction 是隧道页新建按钮喵~
	tunnelCreateAction *walk.Action
	// tunnelEditAction 是隧道页编辑所选按钮喵~
	tunnelEditAction *walk.Action
	// tunnelDeleteAction 是隧道页删除按钮喵~
	tunnelDeleteAction *walk.Action
	// tunnelStartAction 是启动所选隧道按钮喵~
	tunnelStartAction *walk.Action
	// tunnelStopAction 是停止所选隧道的按钮喵~
	tunnelStopAction *walk.Action

	// nodes 保存最近一次成功获取的节点快照喵~
	nodes []lolia.Node
	// tunnels 保存最近一次成功获取的隧道快照喵~
	tunnels []lolia.TunnelSummary
	// userInfo 保存最近一次成功查询的账号信息喵~
	userInfo *lolia.UserInfo
	// tokenKind 保存当前令牌来源，用于判断是否允许签到喵~
	tokenKind lolia.TokenKind
	// session 保存已加载或新生成的加密会话信息喵~
	session loliaSession

	// ctx 是页面生命周期上下文，关闭页面时取消喵~
	ctx context.Context
	// cancel 用于取消页面所有网络请求喵~
	cancel context.CancelFunc
	// busy 标记是否有操作进行中，防止并发修改列表喵~
	busy bool
	// oauthRefreshAttemptedAt 记录上次自动刷新 OAuth2 令牌的时间，防止刷新后立即重复触发喵~
	oauthRefreshAttemptedAt time.Time
	// closeMu 保护 closed 字段喵~
	closeMu sync.Mutex
	// closed 标记页面已关闭，异步回调不得再操作控件喵~
	closed bool
}

// NewLoliaPage 创建 Lolia 页面并绑定现有配置页喵~
func NewLoliaPage(confPage *ConfPage) *LoliaPage {
	// 初始化页面字段与 API 客户端喵~
	return &LoliaPage{
		// 保存配置页引用，供同步后启动与热重载使用喵~
		confPage: confPage,
		// 使用官方默认 API 地址和 30 秒超时喵~
		client: lolia.NewClient(lolia.DefaultBaseURL),
		// 创建空节点模型喵~
		nodeModel: newLoliaNodeModel(),
		// 创建空隧道模型喵~
		tunnelModel: newLoliaTunnelModel(),
	}
}

// Page 返回符合 frpmgr 现有页面风格的顶层 Lolia 标签页喵~
func (lp *LoliaPage) Page() TabPage {
	// 使用左侧原生列表作为标签导航，右侧只显示当前选中内容面板喵~
	return TabPage{
		// 把创建后的 TabPage 指针保存到页面对象喵~
		AssignTo: &lp.TabPage,
		// 顶层标签名保持简短，与 Configuration、Logs 等页面并列喵~
		Title: "Lolia",
		// 左侧导航贴左显示，显式靠左对齐避免右侧内容切换时列表水平偏移喵~
		Layout: HBox{Margins: Margins{Left: 0, Top: 6, Right: 6, Bottom: 6}, Spacing: 6, Alignment: AlignHNearVNear},
		// 左侧放导航列表，右侧放对应内容面板喵~
		Children: []Widget{
			// 左侧原生 ListBox 充当标签页导航，三个条目对应三个内容面板喵~
			ListBox{
				// 保存导航列表引用，供默认选中和事件处理使用喵~
				AssignTo: &lp.navList,
				// 显示文本与内部值分开，显示中文标签而值保持稳定英文键喵~
				Model: NewListModel(
					[]string{"userInfo", "nodes", "tunnels"},
					"用户信息",
					"节点信息",
					"隧道",
				),
				// 原生列表用 Title 显示中文标签喵~
				DisplayMember: "Title",
				// 固定导航栏最小宽度，切换右侧面板时不再伸缩喵~
				MinSize: Size{Width: 140},
				// 固定导航栏最大宽度，让左侧标签栏始终贴左且位置稳定喵~
				MaxSize: Size{Width: 140},
				// 用户切换左侧条目时显示对应内容面板喵~
				OnCurrentIndexChanged: lp.onNavigationChanged,
			},
			// 右侧内容容器按当前导航项显示一个面板喵~
			Composite{
				// 保存内容容器引用，切换面板后请求重新布局喵~
				AssignTo: &lp.contentHost,
				// 内容面板使用无外边距的纵向布局喵~
				Layout: VBox{MarginsZero: true, Spacing: 0},
				// 声明三个右侧内容面板喵~
				Children: []Widget{
					// 用户信息与账号操作面板喵~
					lp.userInfoPanelView(),
					// 节点信息与筛选排序面板喵~
					lp.nodePanelView(),
					// 隧道管理与筛选排序面板喵~
					lp.tunnelPanelView(),
				},
			},
		},
	}
}

// onNavigationChanged 在左侧导航切换时显示对应内容面板喵~
func (lp *LoliaPage) onNavigationChanged() {
	// 喵~防御：导航控件尚未创建时不读取索引喵~
	if lp.navList == nil {
		// 直接返回喵~
		return
	}
	// 按当前导航索引显示用户信息、节点信息或隧道面板喵~
	lp.showPanel(lp.navList.CurrentIndex())
}

// showPanel 按索引显示右侧内容面板并重新布局喵~
func (lp *LoliaPage) showPanel(index int) {
	// 喵~防御：三个内容面板尚未创建时不操作控件喵~
	if lp.userInfoPanel == nil || lp.nodePanel == nil || lp.tunnelPanel == nil {
		// 直接返回喵~
		return
	}
	// 喵~防御：导航没有有效选中项时保持当前内容，避免右侧出现空白喵~
	if index < 0 || index > 2 {
		// 直接返回喵~
		return
	}
	// 第一项显示用户信息面板喵~
	lp.userInfoPanel.SetVisible(index == 0)
	// 第二项显示节点信息面板喵~
	lp.nodePanel.SetVisible(index == 1)
	// 第三项显示隧道面板喵~
	lp.tunnelPanel.SetVisible(index == 2)
	// 喵~防御：内容容器尚未创建时无需请求布局喵~
	if lp.contentHost != nil {
		// 通知容器重新计算可见面板的布局喵~
		lp.contentHost.RequestLayout()
	}
}

// onNodeFilterChanged 在节点搜索或在线、实名、大流量、地区标签变化时刷新节点表喵~
func (lp *LoliaPage) onNodeFilterChanged() {
	// 喵~防御：筛选控件或模型尚未创建时不处理事件喵~
	if lp.nodeModel == nil || lp.nodeFilterEdit == nil || lp.nodeOnlineOnlyCheck == nil || lp.nodeNoKYCCheck == nil || lp.nodeHighTrafficCheck == nil || lp.nodeRegionCombo == nil || lp.nodeTypeCombo == nil {
		// 直接返回喵~
		return
	}
	// 组装搜索框和全部标签条件后交给节点模型喵~
	lp.nodeModel.SetFilter(loliaNodeFilter{
		// 搜索关键字匹配节点 ID、名称、协议、状态和备注等文本喵~
		Query: lp.nodeFilterEdit.Text(),
		// 在线标签只在复选框明确勾选时生效喵~
		OnlineOnly: lp.nodeOnlineOnlyCheck.CheckState() == walk.CheckChecked,
		// 无需实名筛选只在复选框明确勾选时生效喵~
		WithoutKYC: lp.nodeNoKYCCheck.CheckState() == walk.CheckChecked,
		// 大流量标签只在复选框明确勾选时生效喵~
		HighTraffic: lp.nodeHighTrafficCheck.CheckState() == walk.CheckChecked,
		// 地区标签读取下拉框当前选中值，空字符串表示全部区域喵~
		RegionCode: lp.selectedNodeRegion(),
		// 协议标签读取下拉框当前选中值，空字符串表示全部协议喵~
		Protocol: lp.selectedNodeProtocolFilter(),
	})
	// 筛选后选中行可能变化，重新计算按钮状态喵~
	lp.updateActionStates()
}

// onTunnelFilterChanged 在隧道搜索或在线、类型标签变化时刷新隧道表喵~
func (lp *LoliaPage) onTunnelFilterChanged() {
	// 喵~防御：筛选控件或模型尚未创建时不处理事件喵~
	if lp.tunnelModel == nil || lp.tunnelFilterEdit == nil || lp.tunnelOnlineOnlyCheck == nil || lp.tunnelTypeCombo == nil {
		// 直接返回喵~
		return
	}
	// 组装搜索框、在线标签和协议类型标签后交给隧道模型喵~
	lp.tunnelModel.SetFilter(loliaTunnelFilter{
		// 搜索关键字匹配备注、名称、类型、状态、节点和本地目标等文本喵~
		Query: lp.tunnelFilterEdit.Text(),
		// 在线标签只在复选框明确勾选时生效喵~
		OnlineOnly: lp.tunnelOnlineOnlyCheck.CheckState() == walk.CheckChecked,
		// 协议类型标签读取下拉框当前选中值，空字符串表示全部类型喵~
		TunnelType: lp.selectedTunnelTypeFilter(),
	})
	// 保持当前分组选择与隧道模型一致喵~
	lp.tunnelModel.SetGroupBy(lp.selectedTunnelGroup())
	// 筛选后选中行可能变化，重新计算按钮状态喵~
	lp.updateActionStates()
}

// selectedNodeRegion 返回地区标签下拉框当前选中的地区代码喵~
func (lp *LoliaPage) selectedNodeRegion() string {
	// 喵~防御：地区下拉框尚未创建时不读取当前索引喵~
	if lp.nodeRegionCombo == nil {
		// 返回空字符串表示全部区域喵~
		return ""
	}
	// 读取地区下拉框当前索引喵~
	selectedIndex := lp.nodeRegionCombo.CurrentIndex()
	// 喵~防御：索引越界或尚未选择时回退到全部区域喵~
	if selectedIndex < 0 || selectedIndex >= len(lp.nodeRegionCodes) {
		// 返回空字符串表示全部区域喵~
		return ""
	}
	// 返回与索引对应的地区代码喵~
	return lp.nodeRegionCodes[selectedIndex]
}

// selectedNodeProtocolFilter 返回节点协议标签下拉框当前选中的协议值喵~
func (lp *LoliaPage) selectedNodeProtocolFilter() string {
	// 喵~防御：协议下拉框尚未创建时不读取当前索引喵~
	if lp.nodeTypeCombo == nil {
		// 返回空字符串表示全部协议喵~
		return ""
	}
	// 读取协议下拉框当前索引喵~
	selectedIndex := lp.nodeTypeCombo.CurrentIndex()
	// 喵~防御：索引越界或尚未选择时回退到全部协议喵~
	if selectedIndex < 0 || selectedIndex >= len(loliaNodeProtocolFilterValues) {
		// 返回空字符串表示全部协议喵~
		return ""
	}
	// 返回与索引对应的内部协议值喵~
	return loliaNodeProtocolFilterValues[selectedIndex]
}

// selectedTunnelTypeFilter 返回隧道类型标签下拉框当前选中的协议值喵~
func (lp *LoliaPage) selectedTunnelTypeFilter() string {
	// 喵~防御：类型下拉框尚未创建时不读取当前索引喵~
	if lp.tunnelTypeCombo == nil {
		// 返回空字符串表示全部类型喵~
		return ""
	}
	// 读取类型下拉框当前索引喵~
	selectedIndex := lp.tunnelTypeCombo.CurrentIndex()
	// 喵~防御：索引越界或尚未选择时回退到全部类型喵~
	if selectedIndex < 0 || selectedIndex >= len(loliaTunnelFilterValues) {
		// 返回空字符串表示全部类型喵~
		return ""
	}
	// 返回与索引对应的内部协议值喵~
	return loliaTunnelFilterValues[selectedIndex]
}

// selectedTunnelGroup 返回隧道分组下拉框当前选中的分组维度喵~
func (lp *LoliaPage) selectedTunnelGroup() string {
	// 喵~防御：分组下拉框尚未创建时不读取当前索引喵~
	if lp.tunnelGroupCombo == nil {
		// 返回空字符串表示不分组喵~
		return ""
	}
	// 读取分组下拉框当前索引喵~
	selectedIndex := lp.tunnelGroupCombo.CurrentIndex()
	// 喵~防御：索引越界或尚未选择时回退到不分组喵~
	if selectedIndex < 0 || selectedIndex >= len(loliaTunnelGroupValues) {
		// 返回空字符串表示不分组喵~
		return ""
	}
	// 返回与索引对应的分组维度值喵~
	return loliaTunnelGroupValues[selectedIndex]
}

// onTunnelGroupChanged 在隧道分组维度变化时刷新表格喵~
func (lp *LoliaPage) onTunnelGroupChanged() {
	// 喵~防御：分组控件或模型尚未创建时不处理事件喵~
	if lp.tunnelModel == nil || lp.tunnelGroupCombo == nil {
		// 直接返回喵~
		return
	}
	// 把当前分组维度交给隧道模型喵~
	lp.tunnelModel.SetGroupBy(lp.selectedTunnelGroup())
	// 分组变化后选中行可能变化，重新计算按钮状态喵~
	lp.updateActionStates()
}

// onTunnelItemActivated 在双击或回车分组标题时折叠或展开该组喵~
func (lp *LoliaPage) onTunnelItemActivated() {
	// 喵~防御：模型或表格尚未创建时不处理激活事件喵~
	if lp.tunnelModel == nil || lp.tunnelTable == nil {
		// 直接返回喵~
		return
	}
	// 尝试切换当前激活行的分组折叠状态喵~
	if lp.tunnelModel.ToggleTunnelGroup(lp.tunnelTable.CurrentIndex()) {
		// 折叠后组内行可能不再可见，刷新按钮状态喵~
		lp.updateActionStates()
	}
}

// styleNodeCell 为节点表的状态列设置 √/× 徽标文字颜色喵~
func (lp *LoliaPage) styleNodeCell(style *walk.CellStyle) {
	// 喵~防御：节点模型或样式参数缺失时不处理喵~
	if lp.nodeModel == nil || style == nil {
		// 保持默认样式喵~
		return
	}
	// 只有第三列是节点状态徽标列喵~
	if style.Col() != 2 {
		// 其他列保持普通单元格样式喵~
		return
	}
	// 取得当前绘制行对应的节点喵~
	node, ok := lp.nodeModel.NodeAt(style.Row())
	// 喵~防御：索引失效时保持默认样式喵~
	if !ok {
		// 返回等待下一行绘制喵~
		return
	}
	// 按节点状态选择徽标文字色，不设置背景色喵~
	switch strings.ToLower(strings.TrimSpace(node.Status)) {
	case "online", "authenticated":
		// 在线节点的 √ 徽标使用绿色文字喵~
		style.TextColor = walk.RGB(27, 94, 32)
	case "offline":
		// 离线节点的 × 徽标使用红色文字喵~
		style.TextColor = walk.RGB(183, 28, 28)
	}
}

// styleTunnelCell 为隧道表的综合状态徽标列和分组标题行设置样式喵~
func (lp *LoliaPage) styleTunnelCell(style *walk.CellStyle) {
	// 喵~防御：模型尚未创建时无法取得对应行喵~
	if lp.tunnelModel == nil || style == nil {
		// 直接返回让表格使用默认样式喵~
		return
	}
	// 取得当前绘制行喵~
	row := lp.tunnelModel.RowAt(style.Row())
	// 喵~防御：索引失效时直接跳过样式处理喵~
	if row == nil {
		// 返回等待下一行绘制喵~
		return
	}
	// 分组标题行使用系统灰底和深蓝文字，和真实隧道区分喵~
	if row.isGroup {
		// 为整个分组标题行设置背景色喵~
		style.BackgroundColor = res.ColorGrayBG
		// 为分组标题文字设置颜色喵~
		style.TextColor = res.ColorDarkBlue
		// 返回避免覆盖其他列样式喵~
		return
	}
	// 只有第一列是综合状态徽标列喵~
	if style.Col() != 0 {
		// 其他列保持普通单元格样式喵~
		return
	}
	// 只取徽标文字色，不再设置底色，让“标记”列保持默认白底喵~
	style.TextColor = loliaTunnelBadgeTextColor(row.Badge)
	// 使用项目已有图标作为状态徽标，和文字一起展示喵~
	if icon := loadIcon(loliaTunnelBadgeIcon(row.Badge), 16); icon != nil {
		// 把已有图标放入标记单元格喵~
		style.Image = icon
	}
}

// loliaTunnelBadgeIcon 返回隧道综合状态徽标对应的现有图标喵~
func loliaTunnelBadgeIcon(badge loliaTunnelBadge) res.Icon {
	// 按徽标语义选择项目中已有的状态图标喵~
	switch badge {
	case loliaTunnelBadgeLocalRunning:
		// 本机正在跑使用运行状态图标喵~
		return res.IconStateRunning
	case loliaTunnelBadgeLocalStopped:
		// 本机已导入未启动使用停止状态图标喵~
		return res.IconStateStopped
	case loliaTunnelBadgeNonLocalOnline:
		// 非本机在线使用远程图标喵~
		return res.IconRemote
	case loliaTunnelBadgeNonLocalOffline:
		// 非本机离线使用禁用图标喵~
		return res.IconDisable
	case loliaTunnelBadgeNodeOffline:
		// frp 节点离线使用代理错误图标喵~
		return res.IconProxyError
	default:
		// 喵~防御：未知徽标使用信息图标而不是空图标喵~
		return res.IconInfo
	}
}

// refreshNodeRegionChoices 根据最新节点快照重建地区标签选项并尽量保持原选择喵~
func (lp *LoliaPage) refreshNodeRegionChoices() {
	// 喵~防御：地区下拉框尚未创建时不访问控件喵~
	if lp.nodeRegionCombo == nil {
		// 直接返回喵~
		return
	}
	// 记录刷新前选中的地区，尽量保持用户当前标签喵~
	previousRegion := lp.selectedNodeRegion()
	// 用集合收集当前节点出现的非空地区代码喵~
	regionSet := make(map[string]struct{})
	// 逐个节点读取地区代码喵~
	for _, node := range lp.nodes {
		// 统一地区代码大小写并清理两侧空白喵~
		regionCode := strings.ToUpper(strings.TrimSpace(node.RegionCode))
		// 喵~防御：空地区不加入下拉框，避免出现无意义选项喵~
		if regionCode == "" {
			// 跳过空地区喵~
			continue
		}
		// 记录当前地区代码喵~
		regionSet[regionCode] = struct{}{}
	}
	// 把地区代码按字母顺序排列，方便用户查找 CN、HK、JP 等标签喵~
	regionCodes := make([]string, 0, len(regionSet))
	// 逐个取出地区代码喵~
	for regionCode := range regionSet {
		// 追加地区代码喵~
		regionCodes = append(regionCodes, regionCode)
	}
	// 按字母顺序排序地区代码喵~
	sort.Strings(regionCodes)
	// 在首项放空字符串表示全部区域，其余项是实际地区代码喵~
	values := make([]string, 0, len(regionCodes)+1)
	// 添加全部区域值喵~
	values = append(values, "")
	// 追加所有地区代码喵~
	values = append(values, regionCodes...)
	// 生成与值顺序一致的显示标题喵~
	titles := make([]any, 0, len(values))
	// 首项显示全部区域喵~
	titles = append(titles, "全部区域")
	// 其余项直接显示地区代码喵~
	for _, regionCode := range regionCodes {
		// 追加地区显示标题喵~
		titles = append(titles, regionCode)
	}
	// 保存新的索引映射，供 selectedNodeRegion 使用喵~
	lp.nodeRegionCodes = values
	// 更新地区下拉框选项喵~
	lp.nodeRegionCombo.SetModel(NewListModel(values, titles...))
	// 默认选中全部区域喵~
	selectedIndex := 0
	// 尽量恢复刷新前选中的地区标签喵~
	for index, regionCode := range values {
		// 找到原地区时保存对应索引喵~
		if regionCode == previousRegion {
			// 恢复原选择喵~
			selectedIndex = index
			// 停止搜索喵~
			break
		}
	}
	// 设置地区下拉框当前项喵~
	lp.nodeRegionCombo.SetCurrentIndex(selectedIndex)
}

// userInfoPanelView 创建用户信息与账号操作的右侧内容面板喵~
func (lp *LoliaPage) userInfoPanelView() Composite {
	// 右侧用户信息面板与账号输入区使用同样的原生控件风格喵~
	return Composite{
		// 保存面板引用，供左侧导航切换显示状态喵~
		AssignTo: &lp.userInfoPanel,
		// 面板纵向排列账号区和弹性空白喵~
		Layout: VBox{MarginsZero: true, Spacing: 6},
		// 声明用户信息面板子控件喵~
		Children: []Widget{
			// 账号输入、令牌操作和用户摘要使用原有 GroupBox 布局喵~
			lp.accountGroup(),
			// 弹性空白让账号区保持在上方喵~
			VSpacer{},
		},
	}
}

// accountGroup 创建原生账号输入、用户信息与操作按钮区域喵~
func (lp *LoliaPage) accountGroup() GroupBox {
	// 使用 frpmgr 既有 GroupBox 外观，不引入 Web 页面或自定义主题喵~
	return GroupBox{
		// 与现有设置页一样使用简洁中文标题喵~
		Title: "Lolia 账号",
		// 纵向排列令牌行、操作行和两个状态标签喵~
		Layout: VBox{Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}, Spacing: 6},
		// 声明账号区子控件喵~
		Children: []Widget{
			// 令牌与令牌类型使用四列 Grid，保持标签和输入框对齐喵~
			Composite{
				// 四列分别放令牌标签、输入框、类型标签和类型下拉框喵~
				Layout: Grid{Columns: 4},
				// 声明输入控件喵~
				Children: []Widget{
					// 令牌输入框左侧标签喵~
					Label{Text: "访问令牌:"},
					// 密码模式避免屏幕共享时直接暴露令牌喵~
					LineEdit{AssignTo: &lp.tokenEdit, PasswordMode: true, MinSize: Size{Width: 320}},
					// 令牌类型标签喵~
					Label{Text: "令牌类型:"},
					// 明确区分支持签到的旧版 JWT 与 OAuth2 令牌喵~
					ComboBox{
						// 保存控件引用，供保存与加载会话时读取或设置喵~
						AssignTo: &lp.tokenKindCombo,
						// 值与显示标题分开，方便持久化稳定 kind 字符串喵~
						Model: NewListModel(
							[]string{string(lolia.TokenKindLegacyJWT), string(lolia.TokenKindOAuth2)},
							"旧版用户 JWT（支持签到）",
							"OAuth2 访问令牌",
						),
						// 原生 ComboBox 用 Title 显示友好说明喵~
						DisplayMember: "Title",
						// 选中项的值是稳定的 token kind 喵~
						BindingMember: "Value",
						// 给下拉框合适的最小宽度，避免说明文本被截断喵~
						MinSize: Size{Width: 210},
					},
				},
			},
			// 操作按钮行与现有 frpmgr 的工具栏风格一致喵~
			Composite{
				// 水平排列按钮并把剩余空间留给右对齐刷新与签到按钮喵~
				Layout: HBox{MarginsZero: true, Spacing: 6},
				// 声明账号操作按钮喵~
				Children: []Widget{
					// 保存令牌后立即查询账号信息喵~
					PushButton{AssignTo: &lp.saveButton, Text: "保存并查询", OnClicked: lp.saveToken},
					// 打开 OAuth2 设备授权对话框喵~
					PushButton{AssignTo: &lp.oauthButton, Text: "OAuth2 设备登录...", OnClicked: lp.startOAuthLogin},
					// 清除本地加密会话喵~
					PushButton{AssignTo: &lp.logoutButton, Text: "退出登录", OnClicked: lp.logout},
					// 弹性空白把刷新与签到按钮推到右侧喵~
					HSpacer{},
					// 刷新账号、节点与隧道列表喵~
					PushButton{AssignTo: &lp.refreshButton, Text: "刷新账号与列表", OnClicked: lp.refreshAll},
					// 使用当前令牌执行每日签到喵~
					PushButton{AssignTo: &lp.checkinButton, Text: "每日签到", OnClicked: lp.checkIn},
				},
			},
			// 用原生标签展示账号摘要，不额外引入 WebView 喵~
			// 末尾省略避免超长摘要或报错文本撑大主窗口喵~
			Label{AssignTo: &lp.userInfoLabel, Text: "尚未登录", EllipsisMode: EllipsisEnd},
			// 状态标签展示加载与错误信息喵~
			// 末尾省略并保留完整文本悬停提示，防止超长错误撑宽窗口喵~
			Label{AssignTo: &lp.statusLabel, Text: "请输入 Lolia 访问令牌并保存。", EllipsisMode: EllipsisEnd},
		},
	}
}

// nodePanelView 创建节点表格、筛选排序与工具栏的右侧内容面板喵~
func (lp *LoliaPage) nodePanelView() Composite {
	// 右侧节点面板默认隐藏，由左侧导航选择时显示喵~
	return Composite{
		// 保存节点面板引用，供导航切换显示状态喵~
		AssignTo: &lp.nodePanel,
		// 启动时先隐藏，避免三个内容面板同时出现喵~
		Visible: false,
		// 面板内部使用纵向布局喵~
		Layout: VBox{MarginsZero: true, Spacing: 4},
		// 声明节点面板控件喵~
		Children: []Widget{
			// 顶部工具栏固定在筛选区上方，避免默认窗口高度下被裁切喵~
			Composite{
				// 水平布局承载工具栏，沿用普通配置页的原生工具栏包装方式喵~
				Layout: HBox{MarginsZero: true, SpacingZero: true},
				// 工具栏靠左上对齐，与普通配置页一致喵~
				Alignment: AlignHNearVNear,
				// 双缓冲减少工具栏重绘闪烁喵~
				DoubleBuffering: true,
				// 声明工具栏控件喵~
				Children: []Widget{
					// 节点页工具栏使用原生 ToolBar 控件喵~
					ToolBar{
						// 图标在文字前，保持 frpmgr 现有工具栏风格喵~
						ButtonStyle: ToolBarButtonImageBeforeText,
						// 水平工具栏喵~
						Orientation: Horizontal,
						// 声明节点页操作喵~
						Items: []MenuItem{
							// 刷新全部账号数据，保持节点与隧道一致喵~
							Action{AssignTo: &lp.nodeRefreshAction, Text: "刷新节点", Image: loadIcon(res.IconUpdate, 16), OnTriggered: lp.refreshAll},
							// 用选中节点打开创建隧道对话框喵~
							Action{AssignTo: &lp.nodeCreateAction, Text: "用此节点创建隧道", Image: loadIcon(res.IconCreate, 16), OnTriggered: lp.createTunnelFromSelectedNode},
						},
					},
				},
			},
			// 顶部筛选区分成搜索行和标签行，避免窄窗口横向溢出喵~
			Composite{
				// 纵向排列搜索行和标签行喵~
				Layout: VBox{MarginsZero: true, Spacing: 4},
				// 声明两行筛选控件喵~
				Children: []Widget{
					// 搜索行放关键字输入框和排序提示喵~
					Composite{
						// 水平排列搜索框和排序提示喵~
						Layout: HBox{MarginsZero: true, Spacing: 6},
						// 声明搜索行控件喵~
						Children: []Widget{
							// 搜索标签喵~
							Label{Text: "搜索:"},
							// 搜索名称、ID、地区、协议、状态和备注喵~
							LineEdit{
								// 保存搜索框引用，供事件处理读取当前文字喵~
								AssignTo: &lp.nodeFilterEdit,
								// 文字变化时立即刷新节点表喵~
								OnTextChanged: lp.onNodeFilterChanged,
								// 给搜索框合适的宽度喵~
								MinSize: Size{Width: 280},
							},
							// 弹性空白把排序提示推到右侧喵~
							HSpacer{},
							// 提醒用户可以通过列头切换排序喵~
							Label{Text: "点击列头排序 · 拖动列头调整顺序"},
						},
					},
					// 标签行放在线、实名、大流量和地区条件喵~
					Composite{
						// 水平排列标签筛选控件喵~
						Layout: HBox{MarginsZero: true, Spacing: 6},
						// 声明标签筛选控件喵~
						Children: []Widget{
							// 标签筛选标题说明后面的控件属于标签条件喵~
							Label{Text: "标签筛选:"},
							// 复选框只显示在线节点喵~
							CheckBox{
								// 保存复选框引用，供事件处理读取勾选状态喵~
								AssignTo: &lp.nodeOnlineOnlyCheck,
								// 在线标签让用户筛选当前可用的节点喵~
								Text: "在线",
								// 勾选变化时立即刷新节点表喵~
								OnCheckedChanged: lp.onNodeFilterChanged,
							},
							// 无需实名筛选只显示不要求实名认证的节点喵~
							CheckBox{
								// 保存复选框引用，供事件处理读取勾选状态喵~
								AssignTo: &lp.nodeNoKYCCheck,
								// 中文标签对应节点的 need_kyc 字段取反结果喵~
								Text: "无需实名",
								// 勾选变化时立即刷新节点表喵~
								OnCheckedChanged: lp.onNodeFilterChanged,
							},
							// 大流量标签只显示大流量节点喵~
							CheckBox{
								// 保存复选框引用，供事件处理读取勾选状态喵~
								AssignTo: &lp.nodeHighTrafficCheck,
								// 中文标签明确对应节点的 high_traffic 字段喵~
								Text: "大流量",
								// 勾选变化时立即刷新节点表喵~
								OnCheckedChanged: lp.onNodeFilterChanged,
							},
							// 地区标签标题喵~
							Label{Text: "区域:"},
							// 地区标签下拉框显示全部区域和当前节点出现的地区代码喵~
							ComboBox{
								// 保存地区下拉框引用，供读取当前地区和刷新选项使用喵~
								AssignTo: &lp.nodeRegionCombo,
								// 初始只有全部区域，刷新节点后动态加入 CN、HK 等地区喵~
								Model:         NewListModel([]string{""}, "全部区域"),
								DisplayMember: "Title",
								BindingMember: "Value",
								// 给地区代码留出足够宽度喵~
								MinSize: Size{Width: 110},
								// 切换地区时立即刷新节点表喵~
								OnCurrentIndexChanged: lp.onNodeFilterChanged,
							},
							// 协议标签标题喵~
							Label{Text: "协议:"},
							// 协议标签下拉框显示全部协议和四种节点支持协议喵~
							ComboBox{
								// 保存协议下拉框引用，供读取当前协议筛选使用喵~
								AssignTo: &lp.nodeTypeCombo,
								// 值使用 API 小写协议名，显示使用大写标题喵~
								Model:         NewListModel(loliaNodeProtocolFilterValues, loliaNodeProtocolFilterTitles...),
								DisplayMember: "Title",
								BindingMember: "Value",
								// 给协议名称留出足够宽度喵~
								MinSize: Size{Width: 110},
								// 切换协议时立即刷新节点表喵~
								OnCurrentIndexChanged: lp.onNodeFilterChanged,
							},
							// 弹性空白把标签行剩余空间留在右侧喵~
							HSpacer{},
						},
					},
				},
			},
			// 说明节点选择规则，避免误选离线节点喵~
			Label{Text: "节点信息来自当前账号。创建隧道时只能选择在线且支持目标协议的节点。"},
			// 原生表格展示节点详情喵~
			TableView{
				// 保存表格引用，用于选中行和更新按钮状态喵~
				AssignTo: &lp.nodeTable,
				// 固定名称便于原生辅助功能和调试定位喵~
				Name: "loliaNodeTable",
				// 绑定支持筛选与排序的只读节点模型喵~
				Model: lp.nodeModel,
				// 节点表只允许单选，创建时选择一个节点喵~
				MultiSelection: false,
				// 为节点“状态”列设置 √/× 徽标文字颜色喵~
				StyleCell: lp.styleNodeCell,
				// 允许拖拽列头调整显示顺序，同时保留点击列头排序喵~
				ColumnsOrderable: true,
				// 最后一列拉伸填满可用宽度喵~
				LastColumnStretched: true,
				// 列顺序与 loliaNodeModel.Value 的列号一致喵~
				Columns: []TableViewColumn{
					// 节点数字 ID 喵~
					{Title: "ID", Width: 55},
					// 节点名称喵~
					{Title: "名称", Width: 150},
					// 在线状态喵~
					{Title: "状态", Width: 100},
					// 地区代码喵~
					{Title: "地区", Width: 70},
					// 支持协议喵~
					{Title: "支持协议", Width: 160},
					// 节点带宽喵~
					{Title: "带宽", Width: 90},
					// 综合负载喵~
					{Title: "负载", Width: 70},
					// 流量扣费倍率喵~
					{Title: "倍率", Width: 65},
					// 是否要求实名喵~
					{Title: "需实名", Width: 65},
					// 是否大流量节点喵~
					{Title: "大流量", Width: 65},
					// 节点备注喵~
					{Title: "备注", Width: 160},
					// frps 版本喵~
					{Title: "frps 版本", Width: 100},
				},
			},
		},
	}
}

// tunnelPanelView 创建隧道表格、筛选排序与操作工具栏的右侧内容面板喵~
func (lp *LoliaPage) tunnelPanelView() Composite {
	// 右侧隧道面板默认隐藏，由左侧导航选择时显示喵~
	return Composite{
		// 保存隧道面板引用，供导航切换显示状态喵~
		AssignTo: &lp.tunnelPanel,
		// 启动时先隐藏，避免三个内容面板同时出现喵~
		Visible: false,
		// 面板内部使用纵向布局喵~
		Layout: VBox{MarginsZero: true, Spacing: 4},
		// 声明隧道面板控件喵~
		Children: []Widget{
			// 顶部工具栏固定在筛选区上方，避免默认窗口高度下被裁切喵~
			Composite{
				// 水平布局承载工具栏，沿用普通配置页的原生工具栏包装方式喵~
				Layout: HBox{MarginsZero: true, SpacingZero: true},
				// 工具栏靠左上对齐，与普通配置页一致喵~
				Alignment: AlignHNearVNear,
				// 双缓冲减少工具栏重绘闪烁喵~
				DoubleBuffering: true,
				// 声明工具栏控件喵~
				Children: []Widget{
					// 隧道页工具栏使用原生 ToolBar 控件喵~
					ToolBar{
						// 图标在文字前，与普通配置页一致喵~
						ButtonStyle: ToolBarButtonImageBeforeText,
						// 水平工具栏喵~
						Orientation: Horizontal,
						// 声明隧道页操作喵~
						Items: []MenuItem{
							// 刷新账号、节点和隧道喵~
							Action{AssignTo: &lp.tunnelRefreshAction, Text: "刷新隧道", Image: loadIcon(res.IconUpdate, 16), OnTriggered: lp.refreshAll},
							// 新建一条 Lolia 隧道喵~
							Action{AssignTo: &lp.tunnelCreateAction, Text: "新建隧道...", Image: loadIcon(res.IconCreate, 16), OnTriggered: func() { lp.openCreateTunnelDialog(0) }},
							// 编辑选中隧道的本地 IP、本地端口、自定义域名和备注喵~
							Action{AssignTo: &lp.tunnelEditAction, Text: "编辑所选...", Image: loadIcon(res.IconEdit, 16), OnTriggered: lp.editSelectedTunnel},
							// 删除所有选中隧道喵~
							Action{AssignTo: &lp.tunnelDeleteAction, Text: "删除所选", Image: loadIcon(res.IconDelete, 16), OnTriggered: lp.deleteSelectedTunnels},
							// 把选中隧道按节点合并配置并启动原版 frpc 服务喵~
							Action{AssignTo: &lp.tunnelStartAction, Text: "启动所选", Image: loadIcon(res.IconProxyRunning, 16), OnTriggered: lp.startSelectedTunnels},
							// 停止所选隧道所在节点的原版 frpc 服务喵~
							Action{AssignTo: &lp.tunnelStopAction, Text: "停止所选", Image: loadIcon(res.IconStateStopped, 16), OnTriggered: lp.stopSelectedTunnels},
						},
					},
				},
			},
			// 顶部筛选区分成搜索行和标签行，避免窄窗口横向溢出喵~
			Composite{
				// 纵向排列搜索行和标签行喵~
				Layout: VBox{MarginsZero: true, Spacing: 4},
				// 声明两行筛选控件喵~
				Children: []Widget{
					// 搜索行放关键字输入框和排序提示喵~
					Composite{
						// 水平排列搜索框和排序提示喵~
						Layout: HBox{MarginsZero: true, Spacing: 6},
						// 声明搜索行控件喵~
						Children: []Widget{
							// 搜索标签喵~
							Label{Text: "搜索:"},
							// 搜索备注、隧道名、类型、状态、节点和本地目标喵~
							LineEdit{
								// 保存搜索框引用，供事件处理读取当前文字喵~
								AssignTo: &lp.tunnelFilterEdit,
								// 文字变化时立即刷新隧道表喵~
								OnTextChanged: lp.onTunnelFilterChanged,
								// 给搜索框合适的宽度喵~
								MinSize: Size{Width: 280},
							},
							// 弹性空白把排序提示推到右侧喵~
							HSpacer{},
							// 提醒用户可以通过列头切换排序喵~
							Label{Text: "点击列头排序 · 拖动列头调整顺序"},
						},
					},
					// 标签行放在线标签和协议类型标签喵~
					Composite{
						// 水平排列标签筛选控件喵~
						Layout: HBox{MarginsZero: true, Spacing: 6},
						// 声明标签筛选控件喵~
						Children: []Widget{
							// 标签筛选标题说明后面的控件属于标签条件喵~
							Label{Text: "标签筛选:"},
							// 复选框只显示在线隧道喵~
							CheckBox{
								// 保存复选框引用，供事件处理读取勾选状态喵~
								AssignTo: &lp.tunnelOnlineOnlyCheck,
								// 在线标签让用户筛选当前在线的隧道喵~
								Text: "在线",
								// 勾选变化时立即刷新隧道表喵~
								OnCheckedChanged: lp.onTunnelFilterChanged,
							},
							// 类型标签标题喵~
							Label{Text: "类型:"},
							// 类型标签下拉框显示全部类型和四种隧道协议喵~
							ComboBox{
								// 保存类型下拉框引用，供读取当前类型筛选使用喵~
								AssignTo: &lp.tunnelTypeCombo,
								// 值使用 API 小写协议名，显示使用大写标题喵~
								Model:         NewListModel(loliaTunnelFilterValues, loliaTunnelFilterTitles...),
								DisplayMember: "Title",
								BindingMember: "Value",
								// 给类型名称留出足够宽度喵~
								MinSize: Size{Width: 110},
								// 切换类型时立即刷新隧道表喵~
								OnCurrentIndexChanged: lp.onTunnelFilterChanged,
							},
							// 分组标签标题喵~
							Label{Text: "分组:"},
							// 分组下拉框按节点、状态或协议展示分组标题行喵~
							ComboBox{
								// 保存分组下拉框引用，供读取当前分组维度使用喵~
								AssignTo: &lp.tunnelGroupCombo,
								// 值使用模型分组键，显示使用中性中文标题喵~
								Model:         NewListModel(loliaTunnelGroupValues, loliaTunnelGroupTitles...),
								DisplayMember: "Title",
								BindingMember: "Value",
								// 给分组标题留出足够宽度喵~
								MinSize: Size{Width: 110},
								// 切换分组维度时立即刷新隧道表喵~
								OnCurrentIndexChanged: lp.onTunnelGroupChanged,
							},
							// 提示用户可以用分组标题切换折叠状态喵~
							Label{Text: "双击或回车分组标题可折叠/展开"},
							// 弹性空白把标签行剩余空间留在右侧喵~
							HSpacer{},
						},
					},
				},
			},
			// 说明多选启动会按节点自动分组喵~
			Label{Text: "选择同一节点的一条或多条隧道后，点击工具栏的“启动所选”即可启动；同一节点共用一个原版 frpc 服务。"},
			// 说明停止操作影响整个节点服务喵~
			Label{Text: "“停止所选”会停止所选隧道所在节点的服务，该节点下其他隧道也会停止。"},
			// 原生表格展示隧道并支持多选喵~
			TableView{
				// 保存表格引用，供启动、停止、删除和选择状态使用喵~
				AssignTo: &lp.tunnelTable,
				// 固定名称便于调试和辅助功能识别喵~
				Name: "loliaTunnelTable",
				// 绑定支持筛选与排序的只读隧道模型喵~
				Model: lp.tunnelModel,
				// 支持 Ctrl/Shift 多选隧道喵~
				MultiSelection: true,
				// 允许拖拽列头调整显示顺序，同时保留点击列头排序喵~
				ColumnsOrderable: true,
				// 最后一列拉伸填满可用宽度喵~
				LastColumnStretched: true,
				// 为标记列设置图标与文字色（不设底色），并让分组标题行更易识别喵~
				StyleCell: lp.styleTunnelCell,
				// 列顺序与 loliaTunnelModel.Value 一致喵~
				Columns: []TableViewColumn{
					// 综合状态徽标喵~
					{Title: "标记", Width: 165},
					// 用户备注喵~
					{Title: "备注", Width: 150},
					// 完整隧道名喵~
					{Title: "隧道名", Width: 250},
					// 协议类型喵~
					{Title: "类型", Width: 65},
					// 在线状态喵~
					{Title: "状态", Width: 65},
					// 本地目标喵~
					{Title: "本地目标", Width: 150},
					// 公网入口或域名喵~
					{Title: "公网入口", Width: 180},
					// 所属节点喵~
					{Title: "节点", Width: 150},
					// 带宽限制喵~
					{Title: "带宽限制", Width: 90},
					// 客户端版本喵~
					{Title: "客户端版本", Width: 110},
				},
			},
		},
	}
}

// OnCreate 初始化事件、会话和首次数据加载喵~
func (lp *LoliaPage) OnCreate() {
	// 为页面生命周期创建可取消上下文喵~
	lp.ctx, lp.cancel = context.WithCancel(context.Background())
	// 默认选中旧版用户 JWT，避免首次打开时令牌类型下拉框为空喵~
	lp.tokenKind = lolia.TokenKindLegacyJWT
	// 把令牌类型下拉框同步到默认项喵~
	lp.tokenKindCombo.SetCurrentIndex(0)
	// 节点协议标签默认显示全部协议喵~
	lp.nodeTypeCombo.SetCurrentIndex(0)
	// 隧道类型标签默认显示全部类型喵~
	lp.tunnelTypeCombo.SetCurrentIndex(0)
	// 隧道分组默认显示不分组喵~
	lp.tunnelGroupCombo.SetCurrentIndex(0)
	// 节点地区标签默认显示全部区域喵~
	lp.nodeRegionCombo.SetCurrentIndex(0)
	// 默认选中左侧“用户信息”导航项喵~
	lp.navList.SetCurrentIndex(0)
	// 显式显示用户信息面板，确保首次打开时右侧内容正确喵~
	lp.showPanel(0)
	// 同时监听列表选中项变化，让辅助功能触发的选择也能切换面板喵~
	lp.navList.SelectedIndexesChanged().Attach(lp.onNavigationChanged)
	// 表格选中行变化时更新工具栏按钮可用状态喵~
	lp.nodeTable.CurrentIndexChanged().Attach(lp.updateActionStates)
	// 隧道多选变化时更新删除、启动与停止按钮喵~
	lp.tunnelTable.SelectedIndexesChanged().Attach(lp.updateActionStates)
	// 双击或回车分组标题时折叠或展开该组喵~
	lp.tunnelTable.ItemActivated().Attach(lp.onTunnelItemActivated)
	// 行集重置后强制整表重绘，避免虚拟列表只刷新鼠标悬停行喵~
	lp.nodeTable.ItemCountChanged().Attach(func() { _ = lp.nodeTable.Invalidate() })
	lp.tunnelTable.ItemCountChanged().Attach(func() { _ = lp.tunnelTable.Invalidate() })
	// 配置服务状态变化时刷新隧道状态徽标喵~
	if lp.confPage != nil && lp.confPage.confView != nil && lp.confPage.confView.model != nil {
		// 监听配置列表的服务状态变化喵~
		lp.confPage.confView.model.StateChanged().Attach(lp.refreshTunnelBadges)
	}
	// 恢复本机加密会话喵~
	lp.loadSession()
	// 根据登录态初始化按钮可用状态喵~
	lp.updateActionStates()
	// 使用当前本机配置和节点快照初始化隧道状态徽标喵~
	lp.refreshTunnelBadges()
	// 已有会话时自动刷新账号、节点与隧道喵~
	if lp.client.HasToken() {
		// 调用异步刷新入口喵~
		lp.refreshAll()
	}
}

// Close 取消未完成请求并阻止后续异步回调访问已销毁控件喵~
func (lp *LoliaPage) Close() error {
	// 通知所有后台请求取消喵~
	if lp.cancel != nil {
		// 取消页面生命周期上下文喵~
		lp.cancel()
	}
	// 加锁标记页面已关闭喵~
	lp.closeMu.Lock()
	// 保存关闭状态喵~
	lp.closed = true
	// 释放锁喵~
	lp.closeMu.Unlock()
	// 清除内存中的访问令牌喵~
	lp.client.ClearToken()
	// 清除内存中的会话数据，减少进程退出前保留敏感信息的时间喵~
	lp.session = loliaSession{}
	// 返回 nil 表示清理完成喵~
	return nil
}

// isClosed 线程安全地返回页面是否已经关闭喵~
func (lp *LoliaPage) isClosed() bool {
	// 加锁读取关闭状态喵~
	lp.closeMu.Lock()
	// 函数返回时释放锁喵~
	defer lp.closeMu.Unlock()
	// 返回关闭标记喵~
	return lp.closed
}

// uiUpdate 将异步结果安全投递回 UI 线程喵~
func (lp *LoliaPage) uiUpdate(update func()) {
	// 喵~防御：页面已关闭时不再排队更新喵~
	if lp.isClosed() {
		// 直接返回喵~
		return
	}
	// 使用 walk 原生同步机制回到 UI 线程喵~
	lp.Synchronize(func() {
		// 喵~防御：排队期间页面可能被关闭，再次检查喵~
		if lp.isClosed() {
			// 直接返回，避免访问已销毁控件喵~
			return
		}
		// 执行调用方提供的界面更新喵~
		update()
	})
}

// beginBusy 尝试开始一个互斥操作喵~
func (lp *LoliaPage) beginBusy() bool {
	// 喵~防御：页面关闭或已有操作进行中时不启动新操作喵~
	if lp.isClosed() || lp.busy {
		// 返回 false 让调用方停止喵~
		return false
	}
	// 标记操作进行中喵~
	lp.busy = true
	// 立即刷新按钮可用状态喵~
	lp.updateActionStates()
	// 返回已成功占用操作状态喵~
	return true
}

// endBusy 结束互斥操作并恢复按钮状态喵~
func (lp *LoliaPage) endBusy() {
	// 清除操作进行中标记喵~
	lp.busy = false
	// 重新计算按钮可用状态喵~
	lp.updateActionStates()
}

// loadSession 从本机加密文件恢复登录态喵~
func (lp *LoliaPage) loadSession() {
	// 读取并解密保存的会话喵~
	savedSession, err := loadLoliaSession()
	// 喵~防御：文件不存在代表尚未登录，是正常状态喵~
	if errors.Is(err, os.ErrNotExist) {
		// 不显示错误，保留默认提示喵~
		return
	}
	// 喵~防御：损坏或无法解密的会话只提示重新登录，不阻止页面打开喵~
	if err != nil {
		// 在状态标签中说明失败原因，不包含令牌喵~
		lp.setStatus("读取本地登录信息失败：" + err.Error())
		// 返回等待用户重新输入令牌喵~
		return
	}
	// 保存会话元数据供后续保存和刷新使用喵~
	lp.session = savedSession
	// 将令牌来源字符串转换为稳定枚举喵~
	lp.tokenKind = lolia.TokenKind(savedSession.Kind)
	// 喵~防御：旧版本或损坏会话没有 kind 时按旧版 JWT 处理，仍允许用户重选喵~
	if lp.tokenKind == lolia.TokenKindUnknown {
		// 使用旧版 JWT 作为默认来源喵~
		lp.tokenKind = lolia.TokenKindLegacyJWT
	}
	// 把令牌写入 API 客户端喵~
	lp.client.SetToken(savedSession.AccessToken, lp.tokenKind)
	// 在密码框中显示令牌，方便用户确认已载入喵~
	lp.tokenEdit.SetText(savedSession.AccessToken)
	// 同步令牌类型下拉框选中项喵~
	if lp.tokenKind == lolia.TokenKindOAuth2 {
		// 选择 OAuth2 项喵~
		lp.tokenKindCombo.SetCurrentIndex(1)
	} else {
		// 选择旧版 JWT 项喵~
		lp.tokenKindCombo.SetCurrentIndex(0)
	}
	// 提示已载入本地会话喵~
	lp.setStatus("已载入本机保存的登录信息。")
}

// saveToken 保存手工输入的访问令牌并开始查询喵~
func (lp *LoliaPage) saveToken() {
	// 喵~防御：操作进行中不允许更改令牌，避免旧请求结果写入新会话喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 清理令牌两侧空白，避免把复制时带入的换行发给服务端喵~
	enteredToken := strings.TrimSpace(lp.tokenEdit.Text())
	// 喵~防御：空令牌没有可用登录态喵~
	if enteredToken == "" {
		// 提示用户输入令牌喵~
		showWarningMessage(lp.Form(), "Lolia 登录", "请输入访问令牌。")
		// 返回等待输入喵~
		return
	}
	// 默认使用支持签到的旧版用户 JWT 喵~
	selectedKind := lolia.TokenKindLegacyJWT
	// 读取下拉框选择结果喵~
	if lp.tokenKindCombo.CurrentIndex() == 1 {
		// 用户选择了 OAuth2 访问令牌喵~
		selectedKind = lolia.TokenKindOAuth2
	}
	// 更新内存中的令牌来源喵~
	lp.tokenKind = selectedKind
	// 更新会话中的访问令牌喵~
	lp.session.AccessToken = enteredToken
	// 保存稳定令牌来源字符串喵~
	lp.session.Kind = string(selectedKind)
	// 手工保存的令牌没有对应的刷新许可，清除旧的 OAuth 刷新信息，避免误用旧令牌喵~
	lp.session.RefreshToken = ""
	// 清除旧的 OAuth 到期时间喵~
	lp.session.OAuthExpiresAt = time.Time{}
	// 喵~防御：切换到旧版 JWT 时不再保留旧的 OAuth 客户端标识喵~
	if selectedKind != lolia.TokenKindOAuth2 {
		// 清除 OAuth 客户端标识喵~
		lp.session.OAuthClientID = ""
	}
	// 把新令牌放入 API 客户端喵~
	lp.client.SetToken(enteredToken, selectedKind)
	// 保存加密会话；失败时仍允许本次会话使用但提示无法持久化喵~
	if err := saveLoliaSession(lp.session); err != nil {
		// 提示保存失败原因，不输出令牌本身喵~
		showErrorMessage(lp.Form(), "保存 Lolia 登录信息", err.Error())
	}
	// 清除旧账号的数据，避免把上一账号信息显示在新令牌下喵~
	lp.clearData()
	// 显示正在刷新状态喵~
	lp.setStatus("访问令牌已保存，正在查询账号信息、节点和隧道...")
	// 启动异步刷新喵~
	lp.refreshAll()
}

// logout 清除本机会话并清空页面数据喵~
func (lp *LoliaPage) logout() {
	// 喵~防御：操作进行中不允许退出，避免并发刷新写回旧数据喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 清除 API 客户端内存令牌喵~
	lp.client.ClearToken()
	// 清空内存会话数据喵~
	lp.session = loliaSession{}
	// 重置 OAuth2 刷新节流时间，方便重新登录后立即按新令牌状态判断喵~
	lp.oauthRefreshAttemptedAt = time.Time{}
	// 清空当前令牌来源喵~
	lp.tokenKind = lolia.TokenKindUnknown
	// 清除加密会话文件并提示失败原因喵~
	if err := clearLoliaSession(); err != nil {
		// 显示清除失败消息喵~
		showErrorMessage(lp.Form(), "清除 Lolia 登录信息", err.Error())
	}
	// 清空密码输入框喵~
	lp.tokenEdit.SetText("")
	// 重置令牌类型下拉框到默认旧版 JWT 喵~
	lp.tokenKindCombo.SetCurrentIndex(0)
	// 清除账号、节点和隧道数据喵~
	lp.clearData()
	// 提示已退出登录喵~
	lp.setStatus("已退出登录。")
	// 更新按钮状态喵~
	lp.updateActionStates()
}

// clearData 清空账号相关的界面模型喵~
func (lp *LoliaPage) clearData() {
	// 清空账号信息引用喵~
	lp.userInfo = nil
	// 清空节点快照喵~
	lp.nodes = nil
	// 清空隧道快照喵~
	lp.tunnels = nil
	// 重置节点表格喵~
	lp.nodeModel.SetNodes(nil)
	// 重置隧道表格喵~
	lp.tunnelModel.SetTunnels(nil)
	// 重置用户信息摘要喵~
	lp.userInfoLabel.SetText("尚未登录")
	// 更新按钮可用状态喵~
	lp.updateActionStates()
}

// buildLocalTunnelStates 根据本机受管配置和 Windows 服务状态构建本机隧道状态表喵~
func (lp *LoliaPage) buildLocalTunnelStates() map[string]loliaLocalTunnelState {
	// 把配置列表交给纯函数计算，便于用单元测试验证隧道级状态喵~
	return buildLocalTunnelStatesFromConfs(getConfList())
}

// buildLocalTunnelStatesFromConfs 根据受管配置和 Windows 服务状态按映射级计算本机隧道状态喵~
func buildLocalTunnelStatesFromConfs(confs []*Conf) map[string]loliaLocalTunnelState {
	// 准备隧道名到本机状态的映射喵~
	localStates := make(map[string]loliaLocalTunnelState)
	// 遍历当前全部 frpmgr 配置喵~
	for _, conf := range confs {
		// 喵~防御：跳过 nil 配置或普通 frp 配置喵~
		if conf == nil || conf.Data == nil || !loliaimport.IsManagedLoliaProfile(conf.Data) {
			// 只处理 Lolia 受管配置喵~
			continue
		}
		// 默认认为已导入的配置尚未启动喵~
		localState := loliaLocalTunnelStopped
		// 只有 Windows 服务明确处于运行状态才标记为正在跑喵~
		if conf.State == consts.ConfigStateStarted {
			// 保存正在运行的本机状态喵~
			localState = loliaLocalTunnelRunning
		}
		// 逐个读取该节点配置当前真实存在的代理，按映射级判断隧道本机状态喵~
		for _, proxy := range conf.Data.Proxies {
			// 喵~防御：跳过损坏的空代理喵~
			if proxy == nil {
				// 忽略无效代理喵~
				continue
			}
			// 取得真实代理名作为隧道名，清理两侧空白喵~
			tunnelName := strings.TrimSpace(proxy.Name)
			// 喵~防御：空代理名不建立状态映射喵~
			if tunnelName == "" {
				// 跳过无效名称喵~
				continue
			}
			// 单个映射被禁用时不应算作正在跑，归为本机已导入未启动喵~
			proxyState := localState
			// 只有配置服务运行且该代理未被禁用才算该隧道正在跑喵~
			if proxyState == loliaLocalTunnelRunning && proxy.Disabled {
				// 已禁用的映射实际没有运行喵~
				proxyState = loliaLocalTunnelStopped
			}
			// 取得已有状态，缺失时为零值表示本机未导入喵~
			existingState := localStates[tunnelName]
			// 运行状态优先，未运行时只要本机有配置就保留已导入未启动喵~
			if proxyState == loliaLocalTunnelRunning || existingState == loliaLocalTunnelAbsent {
				// 保存当前隧道的本机状态喵~
				localStates[tunnelName] = proxyState
			}
		}
	}
	// 返回本机状态映射喵~
	return localStates
}

// refreshTunnelBadges 根据本机配置和节点快照刷新隧道状态徽标喵~
func (lp *LoliaPage) refreshTunnelBadges() {
	// 喵~防御：模型尚未创建或页面已关闭时不更新表格喵~
	if lp.tunnelModel == nil || lp.isClosed() {
		// 直接返回喵~
		return
	}
	// 把最新本机状态和节点快照交给隧道模型喵~
	lp.tunnelModel.SetTunnelContext(lp.buildLocalTunnelStates(), lp.nodes)
}

// applyTunnelDisplayNamesToManagedConfigs 用最新 Lolia 列表补全本机受管配置的显示备注喵~
func (lp *LoliaPage) applyTunnelDisplayNamesToManagedConfigs() {
	// 喵~防御：没有隧道列表时保留已有显示名喵~
	if len(lp.tunnels) == 0 {
		// 直接返回等待下一次刷新喵~
		return
	}
	// 建立隧道名到可读备注的映射喵~
	remarks := make(map[string]string)
	// 逐个读取当前隧道列表的备注喵~
	for _, tunnel := range lp.tunnels {
		// 清理备注两侧空白喵~
		remark := strings.TrimSpace(tunnel.Remark)
		// 喵~防御：空备注不覆盖已有映射，显示层会回退原始隧道名喵~
		if remark == "" || strings.TrimSpace(tunnel.Name) == "" {
			// 跳过空项喵~
			continue
		}
		// 保存隧道名到备注的映射喵~
		remarks[tunnel.Name] = remark
	}
	// 喵~防御：没有任何可读备注时不需要更新配置喵~
	if len(remarks) == 0 {
		// 直接返回喵~
		return
	}
	// 记录当前配置是否发生了显示名更新喵~
	currentChanged := false
	// 取得配置页当前选中的配置，便于按需刷新代理表喵~
	currentConf := getCurrentConf()
	// 遍历全部受管配置喵~
	for _, conf := range getConfList() {
		// 喵~防御：跳过 nil 配置或普通 frp 配置喵~
		if conf == nil || conf.Data == nil || !loliaimport.IsManagedLoliaProfile(conf.Data) {
			// 只处理 Lolia 受管配置喵~
			continue
		}
		// 先复制已有备注映射，避免刷新时丢失未出现在当前列表的隧道备注喵~
		mergedDisplayNames := loliaimport.ManagedTunnelDisplayNames(conf.Data)
		// 记录当前配置的显示名是否发生变化喵~
		changed := false
		// 逐个检查该配置包含的隧道喵~
		for _, tunnelName := range loliaimport.ManagedTunnelNames(conf.Data) {
			// 取得最新 Lolia 备注喵~
			remark := remarks[tunnelName]
			// 喵~防御：列表中没有备注时保留旧值喵~
			if remark == "" || mergedDisplayNames[tunnelName] == remark {
				// 跳过未变化项喵~
				continue
			}
			// 更新可读备注映射喵~
			mergedDisplayNames[tunnelName] = remark
			// 标记该配置的显示名已变化喵~
			changed = true
		}
		// 喵~防御：没有变化时不重写元数据或刷新表格喵~
		if !changed {
			// 继续处理下一份配置喵~
			continue
		}
		// 把更新后的备注映射写回内存元数据喵~
		loliaimport.SetManagedTunnelDisplayNames(conf.Data, mergedDisplayNames)
		// 当前选中的配置发生变化时记录需要刷新代理表喵~
		if conf == currentConf {
			// 标记当前配置已更新喵~
			currentChanged = true
		}
	}
	// 当前配置的显示名变化时重新创建代理表模型喵~
	if currentChanged && lp.confPage != nil && lp.confPage.detailView != nil && lp.confPage.detailView.proxyView != nil {
		// 重新读取配置的显示名并刷新代理表喵~
		lp.confPage.detailView.proxyView.Invalidate()
	}
}

// refreshAll 异步刷新账号信息、节点列表和隧道列表喵~
func (lp *LoliaPage) refreshAll() {
	// 喵~防御：没有令牌时不能调用需要鉴权的 API 喵~
	if !lp.client.HasToken() {
		// 提示用户先保存访问令牌喵~
		lp.setStatus("尚未登录，请输入并保存 Lolia 访问令牌。")
		// 更新按钮状态喵~
		lp.updateActionStates()
		// 返回等待用户操作喵~
		return
	}
	// 喵~防御：OAuth2 访问令牌临近过期时先刷新令牌，避免随后请求必然失败喵~
	if lp.shouldRefreshOAuth() {
		// 启动异步刷新并结束本次刷新入口喵~
		lp.startOAuthRefresh()
		// 返回等待令牌刷新完成后的完整刷新喵~
		return
	}
	// 喵~防御：已有操作进行中或页面已关闭时不重复请求喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 提示正在刷新喵~
	lp.setStatus("正在刷新账号信息、节点和隧道...")
	// 启动后台请求，避免阻塞原生 UI 线程喵~
	go func() {
		// 使用页面生命周期上下文，关闭页面时可取消喵~
		requestContext := lp.ctx
		// 查询当前账号信息喵~
		userInfo, userErr := lp.client.Me(requestContext)
		// 查询全部节点喵~
		nodes, nodesErr := lp.client.ListAllNodes(requestContext)
		// 查询全部隧道喵~
		tunnels, tunnelsErr := lp.client.ListAllTunnels(requestContext)
		// 回到 UI 线程更新控件喵~
		lp.uiUpdate(func() {
			// 结束本次互斥操作喵~
			lp.endBusy()
			// 收集各部分错误，保留其他成功结果喵~
			problems := make([]string, 0, 3)
			// 喵~防御：账号信息失败时清空旧账号摘要，避免显示错误账号喵~
			if userErr != nil {
				// 清除旧账号信息喵~
				lp.userInfo = nil
				// 记录账号信息错误喵~
				problems = append(problems, "账号信息："+loliaFriendlyError(userErr))
			} else {
				// 保存最新账号信息喵~
				lp.userInfo = userInfo
			}
			// 喵~防御：节点请求失败时保留原有节点列表并报告错误喵~
			if nodesErr != nil {
				// 记录节点错误喵~
				problems = append(problems, "节点："+loliaFriendlyError(nodesErr))
			} else {
				// 保存最新节点快照喵~
				lp.nodes = nodes
				// 根据最新节点地区重建地区标签选项并保留原选择喵~
				lp.refreshNodeRegionChoices()
				// 更新节点表格喵~
				lp.nodeModel.SetNodes(nodes)
			}
			// 喵~防御：隧道请求失败时保留原有隧道列表并报告错误喵~
			if tunnelsErr != nil {
				// 记录隧道错误喵~
				problems = append(problems, "隧道："+loliaFriendlyError(tunnelsErr))
			} else {
				// 保存最新隧道快照喵~
				lp.tunnels = tunnels
				// 更新隧道表格喵~
				lp.tunnelModel.SetTunnels(tunnels)
			}
			// 根据最新本机配置和节点快照刷新隧道状态徽标喵~
			lp.refreshTunnelBadges()
			// 用最新 Lolia 备注补全受管配置的显示名喵~
			lp.applyTunnelDisplayNamesToManagedConfigs()
			// 刷新账号摘要和签到按钮状态喵~
			lp.renderUserInfo()
			// 喵~防御：任一请求失败时把具体问题显示给用户喵~
			if len(problems) > 0 {
				// 显示部分失败摘要喵~
				lp.setStatus("刷新未完全成功：" + strings.Join(problems, "；"))
			} else {
				// 显示刷新成功状态喵~
				lp.setStatus("已刷新账号信息、节点和隧道。")
			}
			// 根据最新数据更新按钮可用状态喵~
			lp.updateActionStates()
		})
	}()
}

// shouldRefreshOAuth 判断当前 OAuth2 会话是否需要提前刷新访问令牌喵~
func (lp *LoliaPage) shouldRefreshOAuth() bool {
	// 只有 OAuth2 会话且具备刷新令牌和公共客户端标识时才允许刷新喵~
	if lp.tokenKind != lolia.TokenKindOAuth2 || strings.TrimSpace(lp.session.RefreshToken) == "" || strings.TrimSpace(lp.session.OAuthClientID) == "" {
		// 返回 false 交给普通 API 请求处理喵~
		return false
	}
	// 喵~防御：到期时间未知时无法可靠判断是否需要提前刷新喵~
	if lp.session.OAuthExpiresAt.IsZero() {
		// 返回 false 避免无依据刷新喵~
		return false
	}
	// 喵~防御：刚尝试过刷新时短时间内不重复发起，避免服务端返回短有效期时循环刷新喵~
	if !lp.oauthRefreshAttemptedAt.IsZero() && time.Since(lp.oauthRefreshAttemptedAt) < 30*time.Second {
		// 返回 false 让本次请求先使用当前令牌喵~
		return false
	}
	// 在访问令牌到期前两分钟开始刷新，给网络请求留出余量喵~
	return time.Until(lp.session.OAuthExpiresAt) <= 2*time.Minute
}

// startOAuthRefresh 使用已保存的刷新令牌异步换取新的 OAuth2 访问令牌喵~
func (lp *LoliaPage) startOAuthRefresh() {
	// 喵~防御：页面已关闭或已有操作进行中时不启动刷新喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 记录本次刷新尝试时间，防止成功后立即再次触发喵~
	lp.oauthRefreshAttemptedAt = time.Now()
	// 提示用户正在刷新令牌喵~
	lp.setStatus("OAuth2 访问令牌即将过期，正在刷新...")
	// 在后台调用令牌刷新接口，不阻塞 UI 线程喵~
	go func() {
		// 使用页面生命周期上下文，关闭页面时可取消喵~
		requestContext := lp.ctx
		// 使用会话中的客户端 ID 与刷新令牌换取新令牌喵~
		tokenSet, err := lp.client.RefreshOAuthToken(requestContext, lp.session.OAuthClientID, lp.session.RefreshToken)
		// 回到 UI 线程处理刷新结果喵~
		lp.uiUpdate(func() {
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：刷新失败时提示用户重新授权，不误报为已刷新喵~
			if err != nil {
				// 更新状态标签喵~
				lp.setStatus("OAuth2 令牌刷新失败：" + loliaFriendlyError(err))
				// 显示错误消息，提醒用户重新进行设备登录喵~
				showErrorMessage(lp.Form(), "OAuth2 令牌刷新", loliaFriendlyError(err))
				// 结束当前流程喵~
				return
			}
			// 喵~防御：服务端未返回访问令牌时不能覆盖现有会话喵~
			if tokenSet == nil || strings.TrimSpace(tokenSet.AccessToken) == "" {
				// 更新状态标签喵~
				lp.setStatus("OAuth2 令牌刷新失败：服务端未返回访问令牌。")
				// 显示错误消息喵~
				showErrorMessage(lp.Form(), "OAuth2 令牌刷新", "服务端未返回有效的 OAuth2 访问令牌。")
				// 结束当前流程喵~
				return
			}
			// 更新内存中的访问令牌喵~
			lp.session.AccessToken = tokenSet.AccessToken
			// 喵~防御：服务端未轮换刷新令牌时保留原刷新令牌喵~
			if strings.TrimSpace(tokenSet.RefreshToken) != "" {
				// 更新刷新令牌喵~
				lp.session.RefreshToken = tokenSet.RefreshToken
			}
			// 更新访问令牌到期时间喵~
			lp.session.OAuthExpiresAt = oauthSessionExpiresAt(tokenSet.ExpiresIn)
			// 确保当前令牌来源仍为 OAuth2 喵~
			lp.tokenKind = lolia.TokenKindOAuth2
			// 把新访问令牌写入 API 客户端喵~
			lp.client.SetToken(lp.session.AccessToken, lp.tokenKind)
			// 在密码输入框中显示新令牌喵~
			lp.tokenEdit.SetText(lp.session.AccessToken)
			// 加密保存新会话，失败时只影响持久化不影响本次使用喵~
			if saveErr := saveLoliaSession(lp.session); saveErr != nil {
				// 显示会话保存失败消息喵~
				showErrorMessage(lp.Form(), "保存 Lolia 登录信息", saveErr.Error())
			}
			// 提示令牌已刷新喵~
			lp.setStatus("OAuth2 访问令牌已刷新，正在刷新账号与列表。")
			// 使用新令牌刷新账号、节点和隧道喵~
			lp.refreshAll()
		})
	}()
}

// renderUserInfo 把账号信息格式化为原生标签文本喵~
func (lp *LoliaPage) renderUserInfo() {
	// 喵~防御：尚未取得账号信息时显示未登录提示喵~
	if lp.userInfo == nil {
		// 设置默认提示喵~
		lp.userInfoLabel.SetText("尚未登录")
		// 返回等待刷新喵~
		return
	}
	// 取得账号信息指针喵~
	info := lp.userInfo
	// 格式化流量上限，零值表示服务端未设置上限喵~
	trafficLimitText := "未设置"
	// 喵~防御：只有正数上限才进行字节格式化喵~
	if info.TrafficLimit > 0 {
		// 使用 frpmgr 现有的字节大小格式化函数喵~
		trafficLimitText = util.ByteCountIEC(info.TrafficLimit)
	}
	// 格式化已使用流量喵~
	trafficUsedText := util.ByteCountIEC(info.TrafficUsed)
	// 把今日签到状态转成中文提示喵~
	checkinText := "未签到"
	// 喵~防御：已签到或冷却中时明确显示喵~
	if info.TodayChecked {
		// 设置已签到文本喵~
		checkinText = "今日已签到"
	}
	// 把账号信息组装为两行原生标签文本喵~
	summary := fmt.Sprintf("用户：%s（ID %d）    角色：%s    邮箱：%s\n流量：已用 %s / 上限 %s    隧道：已创建 %d / 上限 %d    今日签到：%s",
		displayOrDash(info.Username),
		info.ID,
		displayOrDash(info.Role),
		displayOrDash(info.Email),
		trafficUsedText,
		trafficLimitText,
		len(lp.tunnels),
		info.MaxTunnelCount,
		checkinText,
	)
	// 更新账号摘要标签喵~
	lp.userInfoLabel.SetText(summary)
}

// checkIn 在旧版 JWT 会话下执行每日签到喵~
func (lp *LoliaPage) checkIn() {
	// 喵~防御：操作进行中或未登录时不发送签到请求喵~
	if lp.busy || !lp.client.HasToken() {
		// 直接返回喵~
		return
	}
	// 喵~防御：OAuth2 令牌被官方明确禁止用于签到，先本地拦截并解释原因喵~
	if lp.tokenKind == lolia.TokenKindOAuth2 {
		// 用中性文案告知用户如何启用签到喵~
		showInfoMessage(lp.Form(), "每日签到", "OAuth2 访问令牌不支持签到，请使用旧版用户 JWT。")
		// 返回避免发送必然被拒绝的请求喵~
		return
	}
	// 喵~防御：已知今日已签到时无需重复请求喵~
	if lp.userInfo != nil && lp.userInfo.TodayChecked {
		// 告知用户当前处于签到冷却期喵~
		showInfoMessage(lp.Form(), "每日签到", "今日已签到。")
		// 直接返回喵~
		return
	}
	// 开始互斥操作并禁用按钮喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示签到中状态喵~
	lp.setStatus("正在执行每日签到...")
	// 在后台调用签到接口喵~
	go func() {
		// 发送签到请求，OAuth2 令牌的本地拦截已在上方完成喵~
		result, err := lp.client.CheckIn(lp.ctx)
		// 回到 UI 线程展示结果喵~
		lp.uiUpdate(func() {
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：签到失败时区分冷却业务消息和其他错误喵~
			if err != nil {
				// 尝试识别 API 业务错误喵~
				var apiErr *lolia.APIError
				// 冷却期 400 属于正常业务提示，不应显示成程序错误喵~
				if errors.As(err, &apiErr) && apiErr.HTTPStatus == 400 {
					// 展示服务端提示的中文消息喵~
					showInfoMessage(lp.Form(), "每日签到", apiErr.Message)
				} else {
					// 展示其他错误喵~
					showErrorMessage(lp.Form(), "每日签到", loliaFriendlyError(err))
				}
				// 刷新账号信息以更新签到状态喵~
				lp.refreshAll()
				// 返回等待刷新完成喵~
				return
			}
			// 喵~防御：成功响应缺少数据时给出明确提示喵~
			if result == nil {
				// 显示空响应错误喵~
				showErrorMessage(lp.Form(), "每日签到", "签到成功但服务端未返回奖励信息。")
			} else {
				// 显示本次签到获得的流量奖励喵~
				showInfoMessage(lp.Form(), "每日签到", fmt.Sprintf("签到成功，获得 %d GB 流量。", result.TrafficGB))
			}
			// 刷新账号信息与列表喵~
			lp.refreshAll()
		})
	}()
}

// selectedTunnelIndexes 返回当前选中的真实隧道行索引，跳过分组标题行喵~
func (lp *LoliaPage) selectedTunnelIndexes() []int {
	// 喵~防御：表格或模型尚未创建时返回空选择喵~
	if lp.tunnelTable == nil || lp.tunnelModel == nil {
		// 返回空列表让调用方安全处理喵~
		return nil
	}
	// 取得表格当前选中的全部展示行索引喵~
	selectedIndexes := lp.tunnelTable.SelectedIndexes()
	// 准备只包含真实隧道的索引列表喵~
	validIndexes := make([]int, 0, len(selectedIndexes))
	// 逐个过滤分组标题行和过期索引喵~
	for _, selectedIndex := range selectedIndexes {
		// 喵~防御：分组标题行和过期索引不能参与隧道操作喵~
		if _, ok := lp.tunnelModel.TunnelAt(selectedIndex); ok {
			// 保存有效的真实隧道行索引喵~
			validIndexes = append(validIndexes, selectedIndex)
		}
	}
	// 返回过滤后的索引列表喵~
	return validIndexes
}

// updateActionStates 根据登录态、选中项和忙碌状态更新按钮喵~
func (lp *LoliaPage) updateActionStates() {
	// 喵~防御：控件尚未创建时无需更新喵~
	if lp.saveButton == nil || lp.nodeTable == nil || lp.tunnelTable == nil {
		// 直接返回喵~
		return
	}
	// 判断是否已有访问令牌喵~
	hasToken := lp.client.HasToken()
	// 非忙碌时可保存新令牌喵~
	lp.saveButton.SetEnabled(!lp.busy)
	// 非忙碌时可打开 OAuth2 登录喵~
	lp.oauthButton.SetEnabled(!lp.busy)
	// 有令牌且非忙碌时可退出登录喵~
	lp.logoutButton.SetEnabled(hasToken && !lp.busy)
	// 有令牌且非忙碌时可刷新喵~
	lp.refreshButton.SetEnabled(hasToken && !lp.busy)
	// 只有旧版 JWT、已取得未签到账号信息且非忙碌时才允许签到喵~
	canCheckIn := hasToken && !lp.busy && lp.tokenKind != lolia.TokenKindOAuth2 && lp.userInfo != nil && !lp.userInfo.TodayChecked
	// 更新签到按钮状态喵~
	lp.checkinButton.SetEnabled(canCheckIn)
	// 读取节点表当前选中行喵~
	_, nodeSelected := lp.nodeModel.NodeAt(lp.nodeTable.CurrentIndex())
	// 只有已登录、非忙碌且选中节点时可从节点页创建隧道喵~
	lp.nodeCreateAction.SetEnabled(hasToken && !lp.busy && nodeSelected)
	// 已登录且非忙碌时可在隧道页新建隧道喵~
	lp.tunnelCreateAction.SetEnabled(hasToken && !lp.busy)
	// 读取隧道表当前选中的有效隧道行索引喵~
	tunnelSelectedIndexes := lp.selectedTunnelIndexes()
	// 只有选中至少一条隧道时才能删除、启动或停止喵~
	hasTunnelSelection := len(tunnelSelectedIndexes) > 0
	// 只有恰好选中一条隧道时才能编辑喵~
	hasSingleTunnelSelection := len(tunnelSelectedIndexes) == 1
	// 更新删除按钮状态喵~
	lp.tunnelDeleteAction.SetEnabled(hasToken && !lp.busy && hasTunnelSelection)
	// 更新编辑按钮状态喵~
	lp.tunnelEditAction.SetEnabled(hasToken && !lp.busy && hasSingleTunnelSelection)
	// 更新启动按钮状态喵~
	lp.tunnelStartAction.SetEnabled(hasToken && !lp.busy && hasTunnelSelection)
	// 更新停止按钮状态喵~
	lp.tunnelStopAction.SetEnabled(hasToken && !lp.busy && hasTunnelSelection)
	// 更新节点页刷新按钮状态喵~
	lp.nodeRefreshAction.SetEnabled(hasToken && !lp.busy)
	// 更新隧道页刷新按钮状态喵~
	lp.tunnelRefreshAction.SetEnabled(hasToken && !lp.busy)
}

// setStatus 更新状态标签文本喵~
func (lp *LoliaPage) setStatus(text string) {
	// 喵~防御：控件尚未创建时不访问空指针喵~
	if lp.statusLabel == nil {
		// 直接返回喵~
		return
	}
	// 设置状态文本喵~
	lp.statusLabel.SetText(text)
}

// loliaFriendlyError 将 API 错误转换为不重复前缀的界面文案喵~
func loliaFriendlyError(err error) string {
	// 喵~防御：nil 错误没有可展示消息喵~
	if err == nil {
		// 返回空字符串喵~
		return ""
	}
	// 尝试取出带服务端消息的 API 错误喵~
	var apiErr *lolia.APIError
	// 喵~防御：网络、解析和取消错误直接使用原始文本喵~
	if !errors.As(err, &apiErr) {
		// 返回原始错误文本喵~
		return err.Error()
	}
	// 喵~防御：服务端消息可能为空，此时使用完整错误文本喵~
	if strings.TrimSpace(apiErr.Message) == "" {
		// 返回带类别和状态的错误文本喵~
		return apiErr.Error()
	}
	// 返回服务端可读消息喵~
	return apiErr.Message
}

// createTunnelFromSelectedNode 用节点表当前行打开创建隧道对话框喵~
func (lp *LoliaPage) createTunnelFromSelectedNode() {
	// 读取当前选中的节点喵~
	node, ok := lp.nodeModel.NodeAt(lp.nodeTable.CurrentIndex())
	// 喵~防御：没有选中有效节点时提示用户喵~
	if !ok {
		// 提示先选择节点喵~
		showWarningMessage(lp.Form(), "新建 Lolia 隧道", "请先在节点列表中选择一个节点。")
		// 返回等待用户选择喵~
		return
	}
	// 以该节点 ID 打开创建对话框喵~
	lp.openCreateTunnelDialog(node.ID)
}

// editSelectedTunnel 打开隧道表中当前选中隧道的编辑对话框喵~
func (lp *LoliaPage) editSelectedTunnel() {
	// 喵~防御：已有操作进行中时不打开会修改服务端数据的对话框喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 读取隧道表当前选中的行索引喵~
	selectedIndexes := lp.selectedTunnelIndexes()
	// 喵~防御：编辑只能针对一条隧道喵~
	if len(selectedIndexes) != 1 {
		// 提示用户只选择一条隧道喵~
		showWarningMessage(lp.Form(), "编辑 Lolia 隧道", "请先在隧道列表中选择一条要编辑的隧道。")
		// 返回等待用户选择喵~
		return
	}
	// 取得选中行对应的隧道摘要喵~
	tunnel, ok := lp.tunnelModel.TunnelAt(selectedIndexes[0])
	// 喵~防御：索引已失效时提示刷新后重试喵~
	if !ok {
		// 提示用户刷新列表喵~
		showWarningMessage(lp.Form(), "编辑 Lolia 隧道", "没有可编辑的有效隧道，请刷新列表后重试。")
		// 返回喵~
		return
	}
	// 打开编辑对话框喵~
	lp.openEditTunnelDialog(tunnel)
}

// deleteSelectedTunnels 删除隧道表中选中的所有隧道喵~
func (lp *LoliaPage) deleteSelectedTunnels() {
	// 喵~防御：操作进行中或没有选中隧道时不执行删除喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 取得所有选中行索引喵~
	selectedIndexes := lp.selectedTunnelIndexes()
	// 喵~防御：未选中隧道时提示用户喵~
	if len(selectedIndexes) == 0 {
		// 提示用户先选择隧道喵~
		showWarningMessage(lp.Form(), "删除 Lolia 隧道", "请先选择要删除的隧道。")
		// 返回等待用户选择喵~
		return
	}
	// 收集选中隧道摘要，避免删除过程中索引变化喵~
	selectedTunnels := make([]lolia.TunnelSummary, 0, len(selectedIndexes))
	// 按索引取出隧道快照喵~
	for _, selectedIndex := range selectedIndexes {
		// 喵~防御：跳过已经过期的索引喵~
		tunnel, ok := lp.tunnelModel.TunnelAt(selectedIndex)
		// 索引有效时加入删除列表喵~
		if ok {
			// 保存隧道摘要喵~
			selectedTunnels = append(selectedTunnels, tunnel)
		}
	}
	// 喵~防御：没有有效隧道可删除时提示用户喵~
	if len(selectedTunnels) == 0 {
		// 提示用户刷新后重试喵~
		showWarningMessage(lp.Form(), "删除 Lolia 隧道", "没有可删除的有效隧道，请刷新后重试。")
		// 返回喵~
		return
	}
	// 使用与 frpmgr 一致的原生确认框，并明确说明不可恢复喵~
	confirmMessage := fmt.Sprintf("确定要删除选中的 %d 条 Lolia 隧道吗？\n\n此操作不可恢复。已同步的本地 frpmgr 配置不会被自动删除，请在“配置”页另行处理。", len(selectedTunnels))
	// 喵~防御：用户取消时立即停止喵~
	if walk.MsgBox(lp.Form(), "删除 Lolia 隧道", confirmMessage, walk.MsgBoxYesNo|walk.MsgBoxIconWarning) == walk.DlgCmdNo {
		// 返回等待用户操作喵~
		return
	}
	// 开始互斥删除操作喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示删除中状态喵~
	lp.setStatus(fmt.Sprintf("正在删除 %d 条 Lolia 隧道...", len(selectedTunnels)))
	// 后台逐条删除，避免阻塞 UI 线程喵~
	go func() {
		// 记录成功删除数量喵~
		deletedCount := 0
		// 收集逐条失败原因喵~
		problems := make([]string, 0)
		// 按用户选择顺序逐条删除喵~
		for _, tunnel := range selectedTunnels {
			// 调用删除接口，远端操作不可恢复喵~
			serverMessage, err := lp.client.DeleteTunnel(lp.ctx, tunnel.Name)
			// 喵~防御：单条失败不伪装成成功，继续处理其余隧道并汇总喵~
			if err != nil {
				// 使用备注或名称标识失败项喵~
				displayName := tunnel.Remark
				// 备注为空时退回隧道名喵~
				if strings.TrimSpace(displayName) == "" {
					// 使用隧道名喵~
					displayName = tunnel.Name
				}
				// 记录失败项与服务端消息喵~
				problems = append(problems, fmt.Sprintf("%s：%s", displayName, loliaFriendlyError(err)))
				// 继续删除下一条喵~
				continue
			}
			// 记录成功删除数量喵~
			deletedCount++
			// 忽略空白服务端消息，仅用于可诊断信息喵~
			_ = serverMessage
		}
		// 回到 UI 线程更新状态喵~
		lp.uiUpdate(func() {
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：部分失败时明确提示已成功和失败数量喵~
			if len(problems) > 0 {
				// 构造部分成功摘要喵~
				summary := fmt.Sprintf("已删除 %d 条，%d 条失败：%s", deletedCount, len(problems), strings.Join(problems, "；"))
				// 显示部分失败消息喵~
				showWarningMessage(lp.Form(), "删除 Lolia 隧道", summary)
			} else {
				// 全部成功时显示结果喵~
				showInfoMessage(lp.Form(), "删除 Lolia 隧道", fmt.Sprintf("已删除 %d 条隧道。", deletedCount))
			}
			// 刷新列表以反映服务端最新状态喵~
			lp.refreshAll()
		})
	}()
}

// startSelectedTunnels 按节点分组获取标准配置、合并为原版 frpc 配置并运行喵~
func (lp *LoliaPage) startSelectedTunnels() {
	// 声明现有受管映射的只读快照结构，供本次增量启动合并喵~
	type existingTunnelSnapshot struct {
		// Name 是原版 frpc 的代理名，同时也是 Lolia 隧道名喵~
		Name string
		// Remark 是隧道显示备注，可为空喵~
		Remark string
		// Disabled 表示该代理当前是否被禁用喵~
		Disabled bool
		// ServiceStarted 表示读取快照时所在节点服务是否正在运行喵~
		ServiceStarted bool
	}
	// 喵~防御：操作进行中时不重复启动喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 取得用户选中的隧道行索引喵~
	selectedIndexes := lp.selectedTunnelIndexes()
	// 喵~防御：没有选中隧道时提示用户喵~
	if len(selectedIndexes) == 0 {
		// 提示用户选择至少一条隧道喵~
		showWarningMessage(lp.Form(), "启动 Lolia 隧道", "请先选择至少一条隧道。")
		// 返回等待用户选择喵~
		return
	}
	// 收集选中隧道摘要并保持顺序喵~
	selectedTunnels := make([]lolia.TunnelSummary, 0, len(selectedIndexes))
	// 按索引取出隧道摘要喵~
	for _, selectedIndex := range selectedIndexes {
		// 喵~防御：跳过无效索引喵~
		tunnel, ok := lp.tunnelModel.TunnelAt(selectedIndex)
		// 索引有效时加入启动列表喵~
		if ok {
			// 追加隧道摘要喵~
			selectedTunnels = append(selectedTunnels, tunnel)
		}
	}
	// 喵~防御：没有有效隧道时提示用户喵~
	if len(selectedTunnels) == 0 {
		// 提示刷新后重试喵~
		showWarningMessage(lp.Form(), "启动 Lolia 隧道", "没有可启动的有效隧道，请刷新后重试。")
		// 返回喵~
		return
	}
	// 开始互斥启动操作喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示正在获取标准配置状态喵~
	lp.setStatus("正在准备所选隧道的原版 frpc 配置并启动...")
	// 复制节点快照供后台线程读取，避免 UI 线程同时修改切片喵~
	nodeSnapshot := append([]lolia.Node(nil), lp.nodes...)
	// 记录每个选中节点现有受管配置的代理快照，供启动时合并旧映射喵~
	existingTunnelsByNode := make(map[int][]existingTunnelSnapshot)
	// 避免对同一节点重复查询现有配置喵~
	checkedNodes := make(map[int]bool)
	// 逐个选中隧道所属节点读取其已有受管配置喵~
	for _, tunnel := range selectedTunnels {
		// 喵~防御：仅在首次遇到有效节点时查询喵~
		if tunnel.NodeID <= 0 || checkedNodes[tunnel.NodeID] {
			// 跳过已检查或无效节点喵~
			continue
		}
		// 标记该节点已检查喵~
		checkedNodes[tunnel.NodeID] = true
		// 查找该节点已有的受管配置喵~
		existingConf, found, err := lp.confPage.confView.loliaProfileForNode(tunnel.NodeID)
		// 喵~防御：无现有配置或查找失败时不补旧映射喵~
		if err != nil || !found || existingConf == nil || existingConf.Data == nil {
			// 继续下一个节点喵~
			continue
		}
		// 读取现有隧道备注映射喵~
		existingDisplayNames := loliaimport.ManagedTunnelDisplayNames(existingConf.Data)
		// 逐个复制当前代理的元数据，避免后台线程访问界面对象喵~
		for _, proxy := range existingConf.Data.Proxies {
			// 喵~防御：跳过损坏的 nil 代理喵~
			if proxy == nil {
				// 继续下一个代理喵~
				continue
			}
			// 清理代理名两侧空白喵~
			proxyName := strings.TrimSpace(proxy.Name)
			// 喵~防御：空代理名不纳入增量合并喵~
			if proxyName == "" {
				// 继续下一个代理喵~
				continue
			}
			// 保存现有代理的快照喵~
			existingTunnelsByNode[tunnel.NodeID] = append(existingTunnelsByNode[tunnel.NodeID], existingTunnelSnapshot{
				// 保存代理名作为隧道业务键喵~
				Name: proxyName,
				// 保存显示备注供新配置沿用喵~
				Remark: strings.TrimSpace(existingDisplayNames[proxyName]),
				// 保存原有禁用状态喵~
				Disabled: proxy.Disabled,
				// 保存该节点服务是否正在运行，供隧道级启动时判断是否要阻止其他映射被一起拉起喵~
				ServiceStarted: existingConf.State == consts.ConfigStateStarted,
			})
		}
	}
	// 后台获取配置并完成纯数据合并喵~
	go func() {
		// 按节点 ID 分组，保证同一节点的多条隧道进入同一个 frpc 配置喵~
		groupedSources := make(map[int][]loliaimport.TunnelSource)
		// 记录节点 ID 的首次出现顺序，保证启动结果稳定喵~
		nodeOrder := make([]int, 0)
		// 按节点 ID 查找节点名喵~
		nodeNames := make(map[int]string)
		// 用当前节点快照补全名称喵~
		for _, node := range nodeSnapshot {
			// 记录节点名称喵~
			nodeNames[node.ID] = node.Name
		}
		// 收集启动过程中遇到的错误喵~
		problems := make([]string, 0)
		// 记录各节点本次实际选中的隧道数量，用于成功提示喵~
		selectedCountByNode := make(map[int]int)
		// 逐条统计选中隧道数量喵~
		for _, tunnel := range selectedTunnels {
			// 喵~防御：无节点 ID 的隧道不计数喵~
			if tunnel.NodeID > 0 {
				// 累加该节点选中数喵~
				selectedCountByNode[tunnel.NodeID]++
			}
		}
		// 逐条获取标准配置喵~
		for _, tunnel := range selectedTunnels {
			// 隧道备注或名称用于错误提示喵~
			displayName := tunnel.Remark
			// 备注为空时使用隧道名喵~
			if strings.TrimSpace(displayName) == "" {
				// 使用隧道名喵~
				displayName = tunnel.Name
			}
			// 喵~防御：没有节点 ID 的隧道无法稳定合并或生成文件名喵~
			if tunnel.NodeID <= 0 {
				// 记录缺少节点 ID 的错误喵~
				problems = append(problems, fmt.Sprintf("%s：缺少节点 ID", displayName))
				// 继续处理其他隧道喵~
				continue
			}
			// 请求该隧道的标准 frpc 配置喵~
			frpcConfig, err := lp.client.GetFrpcConfig(lp.ctx, tunnel.Name)
			// 喵~防御：任一配置获取失败时不把不完整隧道集合当成成功启动喵~
			if err != nil {
				// 记录获取配置失败原因喵~
				problems = append(problems, fmt.Sprintf("%s：%s", displayName, loliaFriendlyError(err)))
				// 继续收集其他隧道错误喵~
				continue
			}
			// 喵~防御：空标准配置不能被交给原版 frpc 喵~
			if frpcConfig == nil || strings.TrimSpace(frpcConfig.Standard) == "" {
				// 记录空标准配置错误喵~
				problems = append(problems, fmt.Sprintf("%s：服务端未返回标准 frpc 配置", displayName))
				// 继续处理其他隧道喵~
				continue
			}
			// 首次遇到该节点时记录顺序和名称喵~
			if _, exists := groupedSources[tunnel.NodeID]; !exists {
				// 记录节点顺序喵~
				nodeOrder = append(nodeOrder, tunnel.NodeID)
				// 喵~防御：节点快照可能没有名称，回退到隧道摘要中的节点名喵~
				if strings.TrimSpace(nodeNames[tunnel.NodeID]) == "" {
					// 使用隧道列表返回的节点名喵~
					nodeNames[tunnel.NodeID] = tunnel.NodeName
				}
			}
			// 把标准配置加入该节点的分组喵~
			groupedSources[tunnel.NodeID] = append(groupedSources[tunnel.NodeID], loliaimport.TunnelSource{
				// 保存隧道名作为幂等业务键喵~
				TunnelName: tunnel.Name,
				// 保存备注供展示或诊断喵~
				Remark: tunnel.Remark,
				// 保存已解码的标准 frpc TOML 喵~
				StandardTOML: frpcConfig.Standard,
			})
		}
		// 保存需保持禁用状态的旧映射名喵~
		existingDisabledByNode := make(map[int]map[string]bool)
		// 记录旧映射获取失败而不能更新的节点喵~
		nodeMergeFailed := make(map[int]bool)
		// 对每个有选中来源的节点补齐现有配置里的其他映射喵~
		for nodeID, existingSnapshots := range existingTunnelsByNode {
			// 只处理本次有选中来源的节点喵~
			if _, exists := groupedSources[nodeID]; !exists {
				// 跳过未选中的节点喵~
				continue
			}
			// 记录该节点当前已收集的隧道名，避免重复喵~
			seenNames := make(map[string]bool, len(groupedSources[nodeID]))
			// 逐条标记本次选中的隧道名喵~
			for _, source := range groupedSources[nodeID] {
				// 记录隧道名作为去重键喵~
				seenNames[strings.TrimSpace(source.TunnelName)] = true
			}
			// 逐个把未选中的旧代理补入本次合并来源喵~
			for _, existing := range existingSnapshots {
				// 已被本次选中的隧道无需重复补入喵~
				if seenNames[existing.Name] {
					// 继续下一个旧代理喵~
					continue
				}
				// 从 Lolia API 重新获取该旧隧道的最新标准配置喵~
				frpcConfig, err := lp.client.GetFrpcConfig(lp.ctx, existing.Name)
				// 喵~防御：旧映射配置获取失败时中止该节点合并，避免意外丢映射喵~
				if err != nil {
					// 记录获取错误喵~
					problems = append(problems, fmt.Sprintf("%s：%s", existing.Name, loliaFriendlyError(err)))
					// 标记该节点本次不可更新喵~
					nodeMergeFailed[nodeID] = true
					// 继续收集其他错误喵~
					continue
				}
				// 喵~防御：空标准配置不能用于增量合并喵~
				if frpcConfig == nil || strings.TrimSpace(frpcConfig.Standard) == "" {
					// 记录空配置错误喵~
					problems = append(problems, fmt.Sprintf("%s：服务端未返回标准 frpc 配置", existing.Name))
					// 标记该节点本次不可更新喵~
					nodeMergeFailed[nodeID] = true
					// 继续收集其他错误喵~
					continue
				}
				// 把旧隧道的最新配置追加到同节点来源喵~
				groupedSources[nodeID] = append(groupedSources[nodeID], loliaimport.TunnelSource{
					// 使用原代理名作为隧道业务键喵~
					TunnelName: existing.Name,
					// 沿用现有显示备注喵~
					Remark: existing.Remark,
					// 使用从 API 获取的最新标准配置喵~
					StandardTOML: frpcConfig.Standard,
				})
				// 记录该旧代理已加入来源喵~
				seenNames[existing.Name] = true
				// 旧代理原本禁用，或服务原本未运行时，重建后保持禁用且不随本次启动被拉起喵~
				if existing.Disabled || !existing.ServiceStarted {
					// 初始化该节点的禁用代理集合喵~
					if existingDisabledByNode[nodeID] == nil {
						// 创建禁用代理集合喵~
						existingDisabledByNode[nodeID] = make(map[string]bool)
					}
					// 保存禁用代理名喵~
					existingDisabledByNode[nodeID][existing.Name] = true
				}
			}
		}
		// 准备按节点构建后的启动任务喵~
		type preparedNodeProfile struct {
			// nodeID 是目标 Lolia 节点 ID 喵~
			nodeID int
			// tunnelCount 是该节点配置包含的隧道数量喵~
			tunnelCount int
			// profile 是待交给 frpmgr 配置页的完整配置喵~
			profile *config.ClientConfig
		}
		// 准备构建成功的节点配置列表喵~
		preparedProfiles := make([]preparedNodeProfile, 0, len(nodeOrder))
		// 按稳定顺序构建每个节点的合并配置喵~
		for _, nodeID := range nodeOrder {
			// 喵~防御：旧映射未能完整获取时跳过该节点，保留原配置不动喵~
			if nodeMergeFailed[nodeID] {
				// 继续处理其他节点喵~
				continue
			}
			// 读取该节点的隧道来源列表喵~
			sources := groupedSources[nodeID]
			// 合并为同一原版 frpc 服务的多代理配置喵~
			profile, err := loliaimport.BuildNodeProfile(nodeID, nodeNames[nodeID], sources, "")
			// 喵~防御：连接参数不一致或代理冲突时拒绝合并并报告原因喵~
			if err != nil {
				// 记录节点级合并错误喵~
				problems = append(problems, err.Error())
				// 继续处理其他节点喵~
				continue
			}
			// 逐条恢复旧映射的禁用状态，避免增量合并意外启用它们喵~
			for _, proxy := range profile.Proxies {
				// 喵~防御：空代理或未标记禁用的保持可用喵~
				if proxy != nil && existingDisabledByNode[nodeID][proxy.Name] {
					// 恢复禁用状态喵~
					proxy.Disabled = true
				}
			}
			// 保存成功构建的节点任务喵~
			preparedProfiles = append(preparedProfiles, preparedNodeProfile{nodeID: nodeID, tunnelCount: selectedCountByNode[nodeID], profile: profile})
		}
		// 回到 UI 线程执行配置列表更新与服务启动喵~
		lp.uiUpdate(func() {
			// 记录成功启动的节点服务数量喵~
			startedNodeCount := 0
			// 记录成功启动的隧道数量喵~
			startedTunnelCount := 0
			// 逐个保存节点配置并启动服务喵~
			for _, preparedProfile := range preparedProfiles {
				// 把配置加入或更新到普通 frpmgr 配置列表喵~
				conf, _, err := lp.confPage.confView.upsertLoliaProfile(preparedProfile.profile, preparedProfile.nodeID)
				// 喵~防御：保存或冲突失败时记录错误，不误报为成功喵~
				if err != nil {
					// 记录配置列表错误喵~
					problems = append(problems, err.Error())
					// 继续处理其他节点喵~
					continue
				}
				// 喵~防御：运行中的配置只热重载代理集合，避免中断其他已运行隧道喵~
				if conf.State == consts.ConfigStateStarted {
					// 向现有 Windows 服务发送热重载控制码喵~
					if err = services.ReloadService(conf.Path); err != nil {
						// 记录热重载错误喵~
						problems = append(problems, fmt.Sprintf("节点 %d 热重载失败：%s", preparedProfile.nodeID, err.Error()))
						// 继续处理其他节点喵~
						continue
					}
				} else {
					// 同步创建并启动 Windows 服务，只有真实成功才计入启动数量喵~
					if err = lp.confPage.detailView.panelView.StartServiceSync(conf); err != nil {
						// 记录启动错误喵~
						problems = append(problems, fmt.Sprintf("节点 %d 启动失败：%s", preparedProfile.nodeID, err.Error()))
						// 继续处理其他节点喵~
						continue
					}
				}
				// 增加成功节点服务计数喵~
				startedNodeCount++
				// 增加成功启动的隧道计数喵~
				startedTunnelCount += preparedProfile.tunnelCount
			}
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：只要存在获取、合并、保存或启动错误，就明确展示部分失败结果喵~
			if len(problems) > 0 {
				// 全部失败时不要显示“已启动 0 条”的成功措辞喵~
				if startedNodeCount == 0 {
					// 直接展示失败原因喵~
					showWarningMessage(lp.Form(), "启动 Lolia 隧道", "启动失败："+strings.Join(problems, "；"))
				} else {
					// 构造包含成功数量和失败原因的摘要喵~
					summary := fmt.Sprintf("已启动 %d 条隧道（%d 个节点服务），仍存在问题：%s", startedTunnelCount, startedNodeCount, strings.Join(problems, "；"))
					// 显示部分失败提示喵~
					showWarningMessage(lp.Form(), "启动 Lolia 隧道", summary)
				}
			} else {
				// 显示成功启动提示喵~
				showInfoMessage(lp.Form(), "启动 Lolia 隧道", fmt.Sprintf("已启动 %d 条隧道，共 %d 个节点服务；可在“配置”页查看运行状态。", startedTunnelCount, startedNodeCount))
			}
			// 刷新 Lolia 列表喵~
			lp.refreshAll()
		})
	}()
}

// stopSelectedTunnels 以隧道级停止所选映射：仅禁用所选代理，不停止同节点其他隧道喵~
func (lp *LoliaPage) stopSelectedTunnels() {
	// 喵~防御：操作进行中时不重复停止喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 读取隧道表当前选中的行索引喵~
	selectedIndexes := lp.selectedTunnelIndexes()
	// 喵~防御：未选中隧道时提示用户喵~
	if len(selectedIndexes) == 0 {
		// 提示用户先选择隧道喵~
		showWarningMessage(lp.Form(), "停止 Lolia 隧道", "请先选择要停止的隧道。")
		// 返回等待用户选择喵~
		return
	}
	// 收集所选隧道的摘要快照喵~
	selectedTunnels := make([]lolia.TunnelSummary, 0, len(selectedIndexes))
	// 按索引取出隧道摘要喵~
	for _, selectedIndex := range selectedIndexes {
		// 喵~防御：跳过已经过期的索引喵~
		if tunnel, ok := lp.tunnelModel.TunnelAt(selectedIndex); ok {
			// 追加选中的隧道喵~
			selectedTunnels = append(selectedTunnels, tunnel)
		}
	}
	// 喵~防御：没有有效隧道时提示用户喵~
	if len(selectedTunnels) == 0 {
		// 提示刷新后重试喵~
		showWarningMessage(lp.Form(), "停止 Lolia 隧道", "没有可停止的有效隧道，请刷新后重试。")
		// 返回等待刷新喵~
		return
	}
	// 按节点分组收集所选隧道名，后续只在各自共享配置里禁用它们喵~
	selectedByNode := make(map[int]map[string]struct{})
	// 逐条选中隧道收集节点与名称喵~
	for _, tunnel := range selectedTunnels {
		// 喵~防御：无效节点或无名称的隧道不参与停止计划喵~
		if tunnel.NodeID <= 0 || strings.TrimSpace(tunnel.Name) == "" {
			// 跳过无效项喵~
			continue
		}
		// 初始化该节点的选中名称集合喵~
		if selectedByNode[tunnel.NodeID] == nil {
			// 创建节点对应的名称集合喵~
			selectedByNode[tunnel.NodeID] = make(map[string]struct{})
		}
		// 记录标准化后的隧道名喵~
		selectedByNode[tunnel.NodeID][strings.TrimSpace(tunnel.Name)] = struct{}{}
	}
	// 喵~防御：没有可映射到本地配置的有效隧道时提示用户喵~
	if len(selectedByNode) == 0 {
		// 提示刷新后重试喵~
		showWarningMessage(lp.Form(), "停止 Lolia 隧道", "没有可停止的有效隧道，请刷新后重试。")
		// 返回等待刷新喵~
		return
	}
	// 明确说明只停止所选隧道，不影响同一节点的其他映射喵~
	confirmMessage := fmt.Sprintf("确定要停止所选的 %d 条隧道吗？\n\n只停止所选隧道的映射，不会影响同一节点下的其他隧道。", len(selectedTunnels))
	// 喵~防御：用户取消时立即停止喵~
	if walk.MsgBox(lp.Form(), "停止 Lolia 隧道", confirmMessage, walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) == walk.DlgCmdNo {
		// 返回等待用户操作喵~
		return
	}
	// 开始互斥停止操作喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示正在停止状态喵~
	lp.setStatus("正在按隧道停止所选映射...")
	// 记录成功停止的隧道数量喵~
	stoppedCount := 0
	// 记录原本已经停止的隧道数量喵~
	alreadyStoppedCount := 0
	// 收集处理过程中遇到的部分错误喵~
	problems := make([]string, 0)
	// 取得配置视图以便查找共享配置并通知界面刷新喵~
	confView := lp.confPage.confView
	// 逐个节点处理所选映射喵~
	for nodeID, selectedNames := range selectedByNode {
		// 按稳定节点文件名查找该节点的共享配置喵~
		conf, found, err := confView.loliaProfileForNode(nodeID)
		// 喵~防御：查找本地配置失败时记录问题喵~
		if err != nil {
			// 记录节点查找错误喵~
			problems = append(problems, fmt.Sprintf("节点 %d：%s", nodeID, err.Error()))
			// 继续处理其他节点喵~
			continue
		}
		// 喵~防御：没有本地配置或数据时无法停止映射喵~
		if !found || conf == nil || conf.Data == nil {
			// 记录缺少本地配置的问题喵~
			problems = append(problems, fmt.Sprintf("节点 %d：未找到本地服务配置", nodeID))
			// 继续处理其他节点喵~
			continue
		}
		// 根据共享服务状态决定是否可以按映射停止喵~
		switch conf.State {
		case consts.ConfigStateStarting, consts.ConfigStateStopping:
			// 服务正在切换状态时避免并发修改喵~
			problems = append(problems, fmt.Sprintf("节点 %d：服务正在启动或停止中，请稍后重试", nodeID))
			// 继续处理其他节点喵~
			continue
		case consts.ConfigStateStarted:
			// 服务正在运行时继续按映射禁用所选隧道喵~
		default:
			// 服务本就不在运行，所选隧道都按已经停止计数喵~
			alreadyStoppedCount += len(selectedNames)
			// 继续处理其他节点喵~
			continue
		}
		// 统计所选映射中仍在启用的条数，以及未选中的启用映射条数喵~
		activeSelected, activeRemaining := countLoliaActiveProxySelection(conf.Data.Proxies, selectedNames)
		// 喵~防御：所选映射全部已禁用或不在配置里时无需再次停止喵~
		if activeSelected == 0 {
			// 记录为原本已停止喵~
			alreadyStoppedCount += len(selectedNames)
			// 继续处理其他节点喵~
			continue
		}
		// 喵~防御：若所选正好是该节点全部启用映射，就停止服务以遵守“不可以禁用所有映射”喵~
		if activeRemaining == 0 {
			// 调用现有服务层停止整个节点服务，但此时节点内没有其他运行映射会受影响喵~
			if err := lp.confPage.detailView.panelView.StopService(conf); err != nil {
				// 记录节点停止失败原因喵~
				problems = append(problems, fmt.Sprintf("节点 %d 停止服务失败：%s", nodeID, err.Error()))
				// 继续处理其他节点喵~
				continue
			}
			// 累加成功停止的启用所选隧道数喵~
			stoppedCount += activeSelected
			// 累加原本已禁用的所选隧道数喵~
			alreadyStoppedCount += len(selectedNames) - activeSelected
			// 已完成该节点处理喵~
			continue
		}
		// 还有至少一条其他启用映射时只禁用所选映射，保留服务继续运行喵~
		for _, proxy := range conf.Data.Proxies {
			// 喵~防御：跳过损坏的空代理喵~
			if proxy == nil {
				// 继续下一个代理喵~
				continue
			}
			// 仅对本次选中的代理设置禁用标记喵~
			if _, selected := selectedNames[strings.TrimSpace(proxy.Name)]; selected {
				// 禁用选中的映射喵~
				proxy.Disabled = true
			}
		}
		// 保存修改后的共享配置喵~
		if err := conf.Save(); err != nil {
			// 记录保存失败原因喵~
			problems = append(problems, fmt.Sprintf("节点 %d 保存配置失败：%s", nodeID, err.Error()))
			// 继续处理其他节点喵~
			continue
		}
		// 找到该配置在列表里的索引，刷新代理表展示的禁用状态喵~
		editedIndex := -1
		// 逐项比较指针找出当前配置喵~
		for index, item := range confView.model.items {
			// 找到同一条配置时记录索引喵~
			if item == conf {
				// 保存索引喵~
				editedIndex = index
				// 结束查找喵~
				break
			}
		}
		// 通知配置页该行已更新并重建当前代理表喵~
		if editedIndex >= 0 {
			// 发布行编辑事件刷新代理表与 Lolia 徽标喵~
			confView.model.PublishRowEdited(editedIndex)
		}
		// 热重载仍在运行的 frpc 服务，让所选映射下线而其他映射继续运行喵~
		if err := services.ReloadService(conf.Path); err != nil {
			// 记录热重载失败原因喵~
			problems = append(problems, fmt.Sprintf("节点 %d 重载配置失败：%s", nodeID, err.Error()))
			// 继续处理其他节点喵~
			continue
		}
		// 累加成功停止的启用所选隧道数喵~
		stoppedCount += activeSelected
		// 累加原本已禁用的所选隧道数喵~
		alreadyStoppedCount += len(selectedNames) - activeSelected
	}
	// 结束互斥操作喵~
	lp.endBusy()
	// 喵~防御：存在问题时明确报告已停止数量和问题喵~
	if len(problems) > 0 {
		// 构造部分成功摘要喵~
		summary := fmt.Sprintf("已停止 %d 条隧道，仍存在问题：%s", stoppedCount, strings.Join(problems, "；"))
		// 显示部分失败提示喵~
		showWarningMessage(lp.Form(), "停止 Lolia 隧道", summary)
	} else if stoppedCount == 0 {
		// 所有所选隧道当前都不在运行时给出说明喵~
		showInfoMessage(lp.Form(), "停止 Lolia 隧道", "所选隧道当前未在运行。")
	} else if alreadyStoppedCount > 0 {
		// 说明已停止数量和原本未运行数量喵~
		showInfoMessage(lp.Form(), "停止 Lolia 隧道", fmt.Sprintf("已停止 %d 条隧道，另有 %d 条当前未运行。", stoppedCount, alreadyStoppedCount))
	} else {
		// 显示全部停止成功消息喵~
		showInfoMessage(lp.Form(), "停止 Lolia 隧道", fmt.Sprintf("已停止 %d 条隧道。", stoppedCount))
	}
	// 刷新 Lolia 列表和本地状态徽标喵~
	lp.refreshAll()
}

// countLoliaActiveProxySelection 统计所选映射中启用数和未选中的启用映射数，供隧道级停止决策喵~
func countLoliaActiveProxySelection(proxies []*config.Proxy, selectedNames map[string]struct{}) (int, int) {
	// 记录所选且启用的映射数量喵~
	activeSelected := 0
	// 记录未选中的启用映射数量喵~
	activeRemaining := 0
	// 逐个检查当前节点配置里的代理喵~
	for _, proxy := range proxies {
		// 喵~防御：跳过空代理与已禁用的映射喵~
		if proxy == nil || proxy.Disabled {
			// 继续下一个代理喵~
			continue
		}
		// 清理代理名两侧空白用于匹配选中集合喵~
		proxyName := strings.TrimSpace(proxy.Name)
		// 判断该启用代理是否被本次选中喵~
		if _, selected := selectedNames[proxyName]; selected {
			// 统计选中的启用映射喵~
			activeSelected++
			// 继续下一个代理喵~
			continue
		}
		// 统计其他保持启用的映射喵~
		activeRemaining++
	}
	// 返回所选启用数和未选中启用数喵~
	return activeSelected, activeRemaining
}

// oauthSessionExpiresAt 计算 OAuth2 到期时间，供会话持久化喵~
func oauthSessionExpiresAt(expiresInSeconds int) time.Time {
	// 喵~防御：服务端未返回有效期时保留零值，表示到期时间未知喵~
	if expiresInSeconds <= 0 {
		// 返回零值时间喵~
		return time.Time{}
	}
	// 以当前时间加上服务端返回的有效秒数喵~
	return time.Now().Add(time.Duration(expiresInSeconds) * time.Second)
}
