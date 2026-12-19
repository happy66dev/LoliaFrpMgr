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
	// config 用于声明待导入的 frpmgr 配置类型喵~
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

// LoliaPage 是主窗口内的原生 Lolia 账号、节点与隧道管理页喵~
type LoliaPage struct {
	// TabPage 让页面直接嵌入现有主窗口 TabWidget 喵~
	*walk.TabPage
	// confPage 用于把导入的节点配置加入普通 frpmgr 配置列表并启动喵~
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
	// tunnelDeleteAction 是隧道页删除按钮喵~
	tunnelDeleteAction *walk.Action
	// tunnelImportAction 是把所选隧道导入并运行按钮喵~
	tunnelImportAction *walk.Action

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
		// 保存配置页引用，供导入后启动与热重载使用喵~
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
	// 使用与首选项页一致的 VBox、原生 GroupBox、TabWidget 和表格控件喵~
	return TabPage{
		// 把创建后的 TabPage 指针保存到页面对象喵~
		AssignTo: &lp.TabPage,
		// 顶层标签名保持简短，与 Configuration、Logs 等页面并列喵~
		Title: "Lolia",
		// 使用与其他页面相同的紧凑原生布局喵~
		Layout: VBox{Margins: Margins{Left: 6, Top: 6, Right: 6, Bottom: 6}, Spacing: 6},
		// 账号区在顶部，节点与隧道作为原生子标签页在下方喵~
		Children: []Widget{
			// 账号区使用 GroupBox 与现有设置页保持一致视觉层级喵~
			lp.accountGroup(),
			// 下方使用原生 TabWidget 分离节点信息和隧道操作喵~
			TabWidget{
				// 节点页展示全部可见节点，并提供按节点创建入口喵~
				Pages: []TabPage{
					// 节点列表页喵~
					lp.nodePage(),
					// 隧道列表页喵~
					lp.tunnelPage(),
				},
			},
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
			Label{AssignTo: &lp.userInfoLabel, Text: "尚未登录"},
			// 状态标签展示加载与错误信息喵~
			Label{AssignTo: &lp.statusLabel, Text: "请输入 Lolia 访问令牌并保存。"},
		},
	}
}

// nodePage 创建原生节点表格与工具栏喵~
func (lp *LoliaPage) nodePage() TabPage {
	// 节点页保持和其他 frpmgr 页一样的 VBox 布局喵~
	return TabPage{
		// 子标签标题使用中性中文喵~
		Title: "节点",
		// 表格占据主要高度，底部放工具栏喵~
		Layout: VBox{Margins: Margins{Left: 0, Top: 4, Right: 0, Bottom: 0}, Spacing: 4},
		// 声明节点页控件喵~
		Children: []Widget{
			// 说明节点选择规则，避免误选离线节点喵~
			Label{Text: "节点信息来自当前账号。创建隧道时只能选择在线且支持目标协议的节点。"},
			// 原生表格展示节点详情喵~
			TableView{
				// 保存表格引用，用于选中行和更新按钮状态喵~
				AssignTo: &lp.nodeTable,
				// 固定名称便于原生辅助功能和调试定位喵~
				Name: "loliaNodeTable",
				// 绑定只读节点模型喵~
				Model: lp.nodeModel,
				// 节点表只允许单选，创建时选择一个节点喵~
				MultiSelection: false,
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
			// 底部工具栏使用与配置页相同的 ToolBar 控件喵~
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
	}
}

// tunnelPage 创建支持多选的原生隧道表格与操作工具栏喵~
func (lp *LoliaPage) tunnelPage() TabPage {
	// 隧道页与节点页共用同样的布局风格喵~
	return TabPage{
		// 子标签标题喵~
		Title: "隧道",
		// 表格占主要空间，工具栏位于底部喵~
		Layout: VBox{Margins: Margins{Left: 0, Top: 4, Right: 0, Bottom: 0}, Spacing: 4},
		// 声明隧道页控件喵~
		Children: []Widget{
			// 说明多选导入会按节点自动分组喵~
			Label{Text: "选择同一节点的一条或多条隧道，可合并到同一个原版 frpc 服务运行；不同节点会分别生成配置。"},
			// 原生表格展示隧道并支持多选喵~
			TableView{
				// 保存表格引用，供导入、删除和选择状态使用喵~
				AssignTo: &lp.tunnelTable,
				// 固定名称便于调试和辅助功能识别喵~
				Name: "loliaTunnelTable",
				// 绑定只读隧道模型喵~
				Model: lp.tunnelModel,
				// 支持 Ctrl/Shift 多选隧道喵~
				MultiSelection: true,
				// 最后一列拉伸填满可用宽度喵~
				LastColumnStretched: true,
				// 列顺序与 loliaTunnelModel.Value 一致喵~
				Columns: []TableViewColumn{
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
			// 底部工具栏提供刷新、新建、删除与导入运行喵~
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
					// 删除所有选中隧道喵~
					Action{AssignTo: &lp.tunnelDeleteAction, Text: "删除所选", Image: loadIcon(res.IconDelete, 16), OnTriggered: lp.deleteSelectedTunnels},
					// 把选中隧道按节点合并导入并启动喵~
					Action{AssignTo: &lp.tunnelImportAction, Text: "导入并运行所选", Image: loadIcon(res.IconProxyRunning, 16), OnTriggered: lp.importSelectedTunnels},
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
	// 表格选中行变化时更新工具栏按钮可用状态喵~
	lp.nodeTable.CurrentIndexChanged().Attach(lp.updateActionStates)
	// 隧道多选变化时更新删除与导入按钮喵~
	lp.tunnelTable.SelectedIndexesChanged().Attach(lp.updateActionStates)
	// 恢复本机加密会话喵~
	lp.loadSession()
	// 根据登录态初始化按钮可用状态喵~
	lp.updateActionStates()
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
	// 只有选中至少一条隧道时才能删除或导入喵~
	hasTunnelSelection := len(lp.tunnelTable.SelectedIndexes()) > 0
	// 更新删除按钮状态喵~
	lp.tunnelDeleteAction.SetEnabled(hasToken && !lp.busy && hasTunnelSelection)
	// 更新导入运行按钮状态喵~
	lp.tunnelImportAction.SetEnabled(hasToken && !lp.busy && hasTunnelSelection)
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

// deleteSelectedTunnels 删除隧道表中选中的所有隧道喵~
func (lp *LoliaPage) deleteSelectedTunnels() {
	// 喵~防御：操作进行中或没有选中隧道时不执行删除喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 取得所有选中行索引喵~
	selectedIndexes := lp.tunnelTable.SelectedIndexes()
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
	confirmMessage := fmt.Sprintf("确定要删除选中的 %d 条 Lolia 隧道吗？\n\n此操作不可恢复。已导入的本地 frpmgr 配置不会被自动删除，请在“配置”页另行处理。", len(selectedTunnels))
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

// importSelectedTunnels 按节点分组获取标准配置、合并为原版 frpc 配置并运行喵~
func (lp *LoliaPage) importSelectedTunnels() {
	// 喵~防御：操作进行中时不重复导入喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 取得用户选中的隧道行索引喵~
	selectedIndexes := lp.tunnelTable.SelectedIndexes()
	// 喵~防御：没有选中隧道时提示用户喵~
	if len(selectedIndexes) == 0 {
		// 提示用户选择至少一条隧道喵~
		showWarningMessage(lp.Form(), "导入 Lolia 隧道", "请先选择至少一条隧道。")
		// 返回等待用户选择喵~
		return
	}
	// 收集选中隧道摘要并保持顺序喵~
	selectedTunnels := make([]lolia.TunnelSummary, 0, len(selectedIndexes))
	// 按索引取出隧道摘要喵~
	for _, selectedIndex := range selectedIndexes {
		// 喵~防御：跳过无效索引喵~
		tunnel, ok := lp.tunnelModel.TunnelAt(selectedIndex)
		// 索引有效时加入导入列表喵~
		if ok {
			// 追加隧道摘要喵~
			selectedTunnels = append(selectedTunnels, tunnel)
		}
	}
	// 喵~防御：没有有效隧道时提示用户喵~
	if len(selectedTunnels) == 0 {
		// 提示刷新后重试喵~
		showWarningMessage(lp.Form(), "导入 Lolia 隧道", "没有可导入的有效隧道，请刷新后重试。")
		// 返回喵~
		return
	}
	// 开始互斥导入操作喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示正在获取标准配置状态喵~
	lp.setStatus("正在获取所选隧道的标准 frpc 配置...")
	// 复制节点快照供后台线程读取，避免 UI 线程同时修改切片喵~
	nodeSnapshot := append([]lolia.Node(nil), lp.nodes...)
	// 后台获取配置并完成纯数据合并喵~
	go func() {
		// 按节点 ID 分组，保证同一节点的多条隧道进入同一个 frpc 配置喵~
		groupedSources := make(map[int][]loliaimport.TunnelSource)
		// 记录节点 ID 的首次出现顺序，保证导入结果稳定喵~
		nodeOrder := make([]int, 0)
		// 按节点 ID 查找节点名喵~
		nodeNames := make(map[int]string)
		// 用当前节点快照补全名称喵~
		for _, node := range nodeSnapshot {
			// 记录节点名称喵~
			nodeNames[node.ID] = node.Name
		}
		// 收集导入过程中遇到的错误喵~
		problems := make([]string, 0)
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
			// 喵~防御：任一配置获取失败时不把不完整隧道集合当成成功导入喵~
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
		// 准备按节点构建后的导入任务喵~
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
			// 保存成功构建的节点任务喵~
			preparedProfiles = append(preparedProfiles, preparedNodeProfile{nodeID: nodeID, tunnelCount: len(sources), profile: profile})
		}
		// 回到 UI 线程执行配置列表更新与服务启动喵~
		lp.uiUpdate(func() {
			// 记录成功导入的节点配置数量喵~
			importedNodeCount := 0
			// 记录成功导入的隧道数量喵~
			importedTunnelCount := 0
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
					// 停止状态的新配置交给原服务层创建并启动 Windows 服务喵~
					if err = lp.confPage.detailView.panelView.StartService(conf); err != nil {
						// 记录启动错误喵~
						problems = append(problems, fmt.Sprintf("节点 %d 启动失败：%s", preparedProfile.nodeID, err.Error()))
						// 继续处理其他节点喵~
						continue
					}
				}
				// 增加成功节点计数喵~
				importedNodeCount++
				// 增加成功导入的隧道计数喵~
				importedTunnelCount += preparedProfile.tunnelCount
			}
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：只要存在获取、合并、保存或启动错误，就明确展示部分失败结果喵~
			if len(problems) > 0 {
				// 构造包含成功数量和失败原因的摘要喵~
				summary := fmt.Sprintf("已导入并提交启动 %d 条隧道（%d 个节点配置），仍存在问题：%s", importedTunnelCount, importedNodeCount, strings.Join(problems, "；"))
				// 显示部分失败提示喵~
				showWarningMessage(lp.Form(), "导入 Lolia 隧道", summary)
			} else {
				// 显示成功导入与启动提示喵~
				showInfoMessage(lp.Form(), "导入 Lolia 隧道", fmt.Sprintf("已导入并提交启动 %d 条隧道，共 %d 个节点配置；可在“配置”页查看运行状态。", importedTunnelCount, importedNodeCount))
			}
			// 刷新 Lolia 列表喵~
			lp.refreshAll()
		})
	}()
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
