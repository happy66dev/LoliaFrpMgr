// 本文件实现 Lolia 新建隧道与 OAuth2 设备登录的原生对话框喵~
package ui

import (
	// fmt 用于格式化节点选项和提示消息喵~
	"fmt"
	// net 用于验证本地 IP 地址是否合法喵~
	"net"
	// strconv 用于转换端口和节点 ID 喵~
	"strconv"
	// strings 用于清理输入和拼接节点详情喵~
	"strings"
	// unicode/utf8 用于按字符数验证域名和备注长度喵~
	"unicode/utf8"

	// walk 提供原生 Windows 对话框和控件事件喵~
	"github.com/lxn/walk"
	// 点导入 declarative 包，保持与 frpmgr 其他对话框一致的声明式写法喵~
	. "github.com/lxn/walk/declarative"

	// lolia 提供节点、隧道请求与 OAuth2 模型喵~
	"github.com/koho/frpmgr/pkg/lolia"
	// res 提供与 frpmgr 一致的图标和字体喵~
	"github.com/koho/frpmgr/pkg/res"
)

// loliaTunnelTypes 是创建隧道对话框允许选择的协议顺序喵~
var loliaTunnelTypes = []string{"tcp", "udp", "http", "https"}

// loliaCreateTunnelDialog 保存新建隧道对话框的控件与节点快照喵~
type loliaCreateTunnelDialog struct {
	// page 是打开对话框的 Lolia 页面喵~
	page *LoliaPage
	// dlg 是原生 walk 对话框喵~
	dlg *walk.Dialog
	// typeCombo 选择隧道协议喵~
	typeCombo *walk.ComboBox
	// nodeCombo 只展示当前协议可用的节点喵~
	nodeCombo *walk.ComboBox
	// localIPEdit 输入本地 IP 地址喵~
	localIPEdit *walk.LineEdit
	// localPortEdit 输入本地端口喵~
	localPortEdit *walk.LineEdit
	// remotePortEdit 输入可选的远程端口喵~
	remotePortEdit *walk.LineEdit
	// domainEdit 输入 HTTP/HTTPS 的自定义域名喵~
	domainEdit *walk.LineEdit
	// remarkEdit 输入可选的隧道备注喵~
	remarkEdit *walk.LineEdit
	// nodeDetailLabel 展示选中节点的详细能力喵~
	nodeDetailLabel *walk.Label
	// nodes 是打开对话框时的节点快照喵~
	nodes []lolia.Node
	// choiceNodeIDs 与节点下拉框索引一一对应喵~
	choiceNodeIDs []int
	// submitting 标记是否已有创建请求进行中喵~
	submitting bool
	// closed 标记对话框已关闭，异步回调不得再访问控件喵~
	closed bool
}

// openCreateTunnelDialog 打开原生新建隧道对话框喵~
func (lp *LoliaPage) openCreateTunnelDialog(preselectedNodeID int) {
	// 喵~防御：已有操作进行中时不打开会修改服务端数据的对话框喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 复制节点快照，避免对话框期间主页面刷新改变切片喵~
	nodeSnapshot := append([]lolia.Node(nil), lp.nodes...)
	// 喵~防御：没有节点时无法选择创建位置喵~
	if len(nodeSnapshot) == 0 {
		// 提示用户先刷新节点列表喵~
		showWarningMessage(lp.Form(), "新建 Lolia 隧道", "节点列表为空，请先刷新账号与节点。")
		// 返回等待用户刷新喵~
		return
	}
	// 创建对话框状态对象喵~
	dialogState := &loliaCreateTunnelDialog{page: lp, nodes: nodeSnapshot}
	// 构造原生对话框声明喵~
	dialogWidget := dialogState.view()
	// 设置与原 frpmgr 对话框相近的最小尺寸喵~
	dialogWidget.MinSize = Size{Width: 620, Height: 430}
	// 创建原生窗口喵~
	if err := dialogWidget.Create(lp.Form()); err != nil {
		// 显示创建对话框失败原因喵~
		showError(err, lp.Form())
		// 返回喵~
		return
	}
	// 监听关闭事件，阻止异步回调访问已销毁控件喵~
	dialogState.dlg.Closing().Attach(func(canceled *bool, reason walk.CloseReason) {
		// 标记对话框已关闭喵~
		dialogState.closed = true
	})
	// 初始化协议相关的节点列表与字段状态喵~
	dialogState.fillNodes(preselectedNodeID)
	// 更新协议相关字段启用状态喵~
	dialogState.updateTypeDependentUI()
	// 以模态方式运行，保持与 frpmgr 原生对话框一致交互喵~
	dialogState.dlg.Run()
}

// view 返回新建隧道对话框的声明式布局喵~
func (d *loliaCreateTunnelDialog) view() Dialog {
	// 使用 frpmgr 现有 NewBasicDialog 提供的原生按钮、图标和字体喵~
	return NewBasicDialog(&d.dlg, "新建 Lolia 隧道", loadIcon(res.IconCreate, 32), DataBinder{}, d.onConfirm,
		// 表单主体使用两列 Grid，和普通客户端编辑对话框一致喵~
		Composite{
			// 两列分别放标签和输入控件喵~
			Layout: Grid{Columns: 2},
			// 声明协议、节点、端口、域名和备注字段喵~
			Children: []Widget{
				// 协议选择标签喵~
				Label{Text: "协议:"},
				// 协议下拉框，切换时重新筛选可用节点喵~
				ComboBox{
					// 保存控件引用喵~
					AssignTo: &d.typeCombo,
					// 值使用 API 的小写协议名，显示使用大写喵~
					Model:         NewListModel(loliaTunnelTypes, "TCP", "UDP", "HTTP", "HTTPS"),
					DisplayMember: "Title",
					BindingMember: "Value",
					// 协议改变时更新节点可用性和字段状态喵~
					OnCurrentIndexChanged: d.onTypeChanged,
				},
				// 节点选择标签喵~
				Label{Text: "节点:"},
				// 节点下拉框只显示在线且支持当前协议的节点喵~
				ComboBox{
					// 保存控件引用喵~
					AssignTo: &d.nodeCombo,
					// 显示节点名称、地区和协议标题，避免下拉项显示为空白喵~
					DisplayMember: "Title",
					// 下拉框内部值使用节点 ID 字符串，供 currentNode 反查快照喵~
					BindingMember: "Value",
					// 选中节点后更新详情标签喵~
					OnCurrentIndexChanged: d.updateNodeDetail,
					// 为节点选项留出足够宽度喵~
					MinSize: Size{Width: 420},
				},
				// 本地 IP 标签喵~
				Label{Text: "本地 IP:"},
				// 默认转发到本机回环地址，用户可改为局域网 IP 喵~
				LineEdit{AssignTo: &d.localIPEdit, Text: "127.0.0.1"},
				// 本地端口标签喵~
				Label{Text: "本地端口:"},
				// 本地端口由创建前校验确保在 1 到 65535 之间喵~
				LineEdit{AssignTo: &d.localPortEdit},
				// 远程端口标签喵~
				Label{Text: "远程端口:"},
				// TCP/UDP 可留空由服务端分配，HTTP/HTTPS 禁用该字段喵~
				LineEdit{AssignTo: &d.remotePortEdit},
				// 自定义域名标签喵~
				Label{Text: "自定义域名:"},
				// HTTP/HTTPS 必须填写，TCP/UDP 禁用该字段喵~
				LineEdit{AssignTo: &d.domainEdit},
				// 备注标签喵~
				Label{Text: "备注:"},
				// 备注可选，最多 500 个字符喵~
				LineEdit{AssignTo: &d.remarkEdit},
				// 节点详情标题横跨两列喵~
				Label{Text: "所选节点详情:", ColumnSpan: 2},
				// 节点详情标签横跨两列喵~
				Label{AssignTo: &d.nodeDetailLabel, ColumnSpan: 2},
				// 提示离线、协议不兼容和实名要求喵~
				Label{Text: "离线或协议不兼容的节点不会出现在可选列表中；要求实名的节点仍可创建，但需账号已完成实名认证。", ColumnSpan: 2},
			},
		},
	)
}

// onTypeChanged 在用户切换协议时刷新可选节点与字段状态喵~
func (d *loliaCreateTunnelDialog) onTypeChanged() {
	// 喵~防御：对话框关闭后事件不应继续访问控件喵~
	if d.closed {
		// 直接返回喵~
		return
	}
	// 记录切换前选中的节点 ID，尽可能保持用户选择喵~
	previousNodeID := 0
	// 读取当前节点选择喵~
	if selectedNode, ok := d.currentNode(); ok {
		// 保存节点 ID 供重新筛选后恢复喵~
		previousNodeID = selectedNode.ID
	}
	// 按新协议重新筛选节点喵~
	d.fillNodes(previousNodeID)
	// 更新远程端口和域名字段的启用状态喵~
	d.updateTypeDependentUI()
}

// selectedType 返回当前协议下拉框的值喵~
func (d *loliaCreateTunnelDialog) selectedType() string {
	// 读取当前索引喵~
	selectedIndex := d.typeCombo.CurrentIndex()
	// 喵~防御：索引异常时回退到 TCP，避免切片越界喵~
	if selectedIndex < 0 || selectedIndex >= len(loliaTunnelTypes) {
		// 返回默认协议喵~
		return loliaTunnelTypes[0]
	}
	// 返回对应协议字符串喵~
	return loliaTunnelTypes[selectedIndex]
}

// updateTypeDependentUI 根据协议启用远程端口或自定义域名喵~
func (d *loliaCreateTunnelDialog) updateTypeDependentUI() {
	// 取得当前协议喵~
	tunnelType := d.selectedType()
	// HTTP/HTTPS 使用域名，不使用远程端口喵~
	usesCustomDomain := tunnelType == "http" || tunnelType == "https"
	// 只有 TCP/UDP 允许填写远程端口喵~
	d.remotePortEdit.SetEnabled(!usesCustomDomain)
	// 只有 HTTP/HTTPS 允许填写自定义域名喵~
	d.domainEdit.SetEnabled(usesCustomDomain)
	// 切换到 HTTP/HTTPS 时清空禁用字段，避免用户误以为远程端口仍生效喵~
	if usesCustomDomain {
		// 清空远程端口输入框喵~
		d.remotePortEdit.SetText("")
	} else {
		// 清空自定义域名输入框喵~
		d.domainEdit.SetText("")
	}
	// 同步更新所选节点详情喵~
	d.updateNodeDetail()
}

// fillNodes 按当前协议筛选在线节点并保持原选择喵~
func (d *loliaCreateTunnelDialog) fillNodes(preferredNodeID int) {
	// 取得当前协议喵~
	tunnelType := d.selectedType()
	// 准备筛选后的节点 ID 列表喵~
	choiceIDs := make([]int, 0, len(d.nodes))
	// 准备节点下拉框的显示值列表喵~
	choiceValues := make([]string, 0, len(d.nodes))
	// 准备节点下拉框的友好标题列表喵~
	choiceTitles := make([]any, 0, len(d.nodes))
	// 逐条筛选在线且支持当前协议的节点喵~
	for _, node := range d.nodes {
		// 喵~防御：离线、空状态或不支持当前协议的节点不允许用于创建喵~
		if !loliaNodeIsOnline(node) || !loliaNodeSupports(node, tunnelType) {
			// 跳过不可用节点喵~
			continue
		}
		// 记录节点 ID 供选择后反查喵~
		choiceIDs = append(choiceIDs, node.ID)
		// 下拉框值使用稳定数字 ID 字符串喵~
		choiceValues = append(choiceValues, strconv.Itoa(node.ID))
		// 标题显示节点名、地区和协议，便于用户区分同名节点喵~
		choiceTitles = append(choiceTitles, fmt.Sprintf("%s · %s · %s", displayOrDash(node.Name), displayOrDash(strings.ToUpper(node.RegionCode)), loliaProtocolsText(node.SupportedProtocols)))
	}
	// 保存新筛选结果，供 currentNode 使用喵~
	d.choiceNodeIDs = choiceIDs
	// 更新下拉框模型；DisplayMember 与 BindingMember 已在声明中设置喵~
	d.nodeCombo.SetModel(NewListModel(choiceValues, choiceTitles...))
	// 喵~防御：没有可用节点时清空选择并显示说明喵~
	if len(choiceIDs) == 0 {
		// 设置无选中项喵~
		d.nodeCombo.SetCurrentIndex(-1)
		// 更新详情提示喵~
		d.updateNodeDetail()
		// 返回等待用户切换协议喵~
		return
	}
	// 默认选中首项喵~
	selectedIndex := 0
	// 优先恢复调用方传入的预选节点 ID 喵~
	if preferredNodeID > 0 {
		// 遍历筛选结果寻找匹配项喵~
		for index, nodeID := range choiceIDs {
			// 找到匹配节点时更新选中索引喵~
			if nodeID == preferredNodeID {
				// 选择该节点喵~
				selectedIndex = index
				// 停止搜索喵~
				break
			}
		}
	}
	// 设置节点下拉框当前项喵~
	d.nodeCombo.SetCurrentIndex(selectedIndex)
	// 更新节点详情喵~
	d.updateNodeDetail()
}

// currentNode 返回节点下拉框当前选中的节点快照喵~
func (d *loliaCreateTunnelDialog) currentNode() (lolia.Node, bool) {
	// 读取下拉框当前索引喵~
	selectedIndex := d.nodeCombo.CurrentIndex()
	// 喵~防御：索引越界或没有可选节点时返回未找到喵~
	if selectedIndex < 0 || selectedIndex >= len(d.choiceNodeIDs) {
		// 返回零值与 false 喵~
		return lolia.Node{}, false
	}
	// 取得所选节点 ID 喵~
	selectedNodeID := d.choiceNodeIDs[selectedIndex]
	// 在节点快照中查找对应完整信息喵~
	for _, node := range d.nodes {
		// 找到 ID 相同节点时返回副本喵~
		if node.ID == selectedNodeID {
			// 返回节点信息与找到标记喵~
			return node, true
		}
	}
	// 喵~防御：选择列表与快照不一致时返回未找到喵~
	return lolia.Node{}, false
}

// updateNodeDetail 更新所选节点的状态、能力与实名要求说明喵~
func (d *loliaCreateTunnelDialog) updateNodeDetail() {
	// 喵~防御：控件尚未创建时不访问空指针喵~
	if d.nodeDetailLabel == nil {
		// 直接返回喵~
		return
	}
	// 读取当前选中的节点喵~
	node, ok := d.currentNode()
	// 喵~防御：没有可用节点时明确说明原因喵~
	if !ok {
		// 显示无可用节点提示喵~
		d.nodeDetailLabel.SetText("没有在线且支持当前协议的节点，请切换协议或刷新节点列表。")
		// 返回等待用户切换协议喵~
		return
	}
	// 拼接节点详细能力说明，所有缺失值使用破折号喵~
	detail := fmt.Sprintf("状态：%s    地区：%s    带宽：%s    负载：%s\n支持协议：%s    流量倍率：%s\n需要实名：%s    大流量节点：%s    备案要求：%s\nfrps 版本：%s    客户端版本：%s\n备注：%s",
		loliaNodeStatusText(node.Status),
		displayOrDash(strings.ToUpper(node.RegionCode)),
		loliaBandwidthText(node.Bandwidth),
		loliaOptionalFloatText(node.Load, "%"),
		loliaProtocolsText(node.SupportedProtocols),
		loliaOptionalFloatText(node.TrafficRatio, "x"),
		loliaBoolText(node.NeedKYC),
		loliaBoolText(node.HighTraffic),
		loliaBoolText(node.BeianRequired),
		displayOrDash(node.FrpsVersion),
		displayOrDash(node.AgentVersion),
		displayOrDash(node.Remark),
	)
	// 更新节点详情标签喵~
	d.nodeDetailLabel.SetText(detail)
}

// onConfirm 在用户点击对话框“确定”时校验并创建隧道喵~
func (d *loliaCreateTunnelDialog) onConfirm() {
	// 喵~防御：已有请求进行中时不重复创建喵~
	if d.submitting || d.closed {
		// 直接返回喵~
		return
	}
	// 读取当前选择的节点喵~
	node, ok := d.currentNode()
	// 喵~防御：未选中可用节点时不能创建隧道喵~
	if !ok {
		// 显示选择错误喵~
		showErrorMessage(d.dlg, "新建 Lolia 隧道", "请选择一个在线且支持当前协议的节点。")
		// 返回等待用户修正喵~
		return
	}
	// 取得当前协议喵~
	tunnelType := d.selectedType()
	// 喵~防御：提交前再次验证节点状态和协议支持，防止节点快照过期喵~
	if !loliaNodeIsOnline(node) || !loliaNodeSupports(node, tunnelType) {
		// 显示节点不再可用的错误喵~
		showErrorMessage(d.dlg, "新建 Lolia 隧道", "所选节点当前离线或不支持当前协议，请刷新节点列表后重试。")
		// 返回等待用户修正喵~
		return
	}
	// 清理本地 IP 两侧空白喵~
	localIP := strings.TrimSpace(d.localIPEdit.Text())
	// 喵~防御：Lolia 创建接口要求合法 IP 地址喵~
	if net.ParseIP(localIP) == nil {
		// 显示 IP 格式错误喵~
		showErrorMessage(d.dlg, "新建 Lolia 隧道", "本地 IP 必须是合法的 IPv4 或 IPv6 地址。")
		// 返回等待用户修正喵~
		return
	}
	// 解析本地端口喵~
	localPort, ok := parseLoliaPort(d.localPortEdit.Text())
	// 喵~防御：本地端口为空、非数字或越界时不能创建隧道喵~
	if !ok {
		// 显示本地端口错误喵~
		showErrorMessage(d.dlg, "新建 Lolia 隧道", "本地端口必须是 1 到 65535 之间的整数。")
		// 返回等待用户修正喵~
		return
	}
	// 默认不指定远程端口，让 TCP/UDP 服务端自动分配喵~
	remotePort := 0
	// 只有 TCP/UDP 的远程端口输入有效喵~
	if tunnelType == "tcp" || tunnelType == "udp" {
		// 清理远程端口输入喵~
		remotePortText := strings.TrimSpace(d.remotePortEdit.Text())
		// 喵~防御：非空远程端口必须位于合法范围喵~
		if remotePortText != "" {
			// 解析远程端口喵~
			parsedRemotePort, validPort := parseLoliaPort(remotePortText)
			// 喵~防御：非法远程端口要明确提示喵~
			if !validPort {
				// 显示远程端口错误喵~
				showErrorMessage(d.dlg, "新建 Lolia 隧道", "远程端口留空表示自动分配；填写时必须是 1 到 65535 之间的整数。")
				// 返回等待用户修正喵~
				return
			}
			// 使用用户填写的远程端口喵~
			remotePort = parsedRemotePort
		}
	}
	// 默认不填写自定义域名喵~
	customDomain := ""
	// 只有 HTTP/HTTPS 需要自定义域名喵~
	if tunnelType == "http" || tunnelType == "https" {
		// 清理自定义域名两侧空白喵~
		customDomain = strings.TrimSpace(d.domainEdit.Text())
		// 喵~防御：HTTP/HTTPS 缺少域名时无法创建隧道喵~
		if customDomain == "" {
			// 显示域名必填错误喵~
			showErrorMessage(d.dlg, "新建 Lolia 隧道", "HTTP/HTTPS 隧道必须填写自定义域名。")
			// 返回等待用户修正喵~
			return
		}
		// 喵~防御：域名长度超过接口限制时提前拒绝喵~
		if utf8.RuneCountInString(customDomain) > 256 {
			// 显示域名长度错误喵~
			showErrorMessage(d.dlg, "新建 Lolia 隧道", "自定义域名最长 256 个字符。")
			// 返回等待用户修正喵~
			return
		}
	}
	// 清理备注两侧空白喵~
	remark := strings.TrimSpace(d.remarkEdit.Text())
	// 喵~防御：备注长度超过接口限制时提前拒绝喵~
	if utf8.RuneCountInString(remark) > 500 {
		// 显示备注长度错误喵~
		showErrorMessage(d.dlg, "新建 Lolia 隧道", "备注最长 500 个字符。")
		// 返回等待用户修正喵~
		return
	}
	// 标记已提交，阻止重复点击喵~
	d.submitting = true
	// 在主页面状态栏提示创建进度喵~
	d.page.setStatus("正在创建 Lolia 隧道...")
	// 构造创建请求，未使用的可选字段保持零值由 JSON omitempty 省略喵~
	request := lolia.CreateTunnelRequest{
		// 使用当前选中节点 ID 喵~
		NodeID: node.ID,
		// 使用当前选择的协议喵~
		Type: tunnelType,
		// 使用已验证的本地 IP 喵~
		LocalIP: localIP,
		// 使用已验证的本地端口喵~
		LocalPort: localPort,
		// TCP/UDP 可选远程端口，零值自动分配喵~
		RemotePort: remotePort,
		// HTTP/HTTPS 必填域名，TCP/UDP 为空喵~
		CustomDomain: customDomain,
		// 可选的用户备注喵~
		Remark: remark,
	}
	// 在后台调用创建接口喵~
	go func() {
		// 发送创建请求，避免阻塞原生对话框线程喵~
		createdTunnel, err := d.page.client.CreateTunnel(d.page.ctx, request)
		// 回到 UI 线程更新对话框和主页面喵~
		d.page.uiUpdate(func() {
			// 清除提交标记，允许失败后修改重试喵~
			d.submitting = false
			// 喵~防御：用户已关闭对话框时不再访问已销毁控件，只在成功后刷新列表喵~
			if d.closed {
				// 喵~防御：请求可能已在服务端成功，刷新列表让用户看到结果喵~
				if err == nil {
					// 刷新隧道列表喵~
					d.page.refreshAll()
				}
				// 返回喵~
				return
			}
			// 喵~防御：创建失败时保留表单内容并显示可读错误喵~
			if err != nil {
				// 在主页面状态栏同步记录失败喵~
				d.page.setStatus("创建 Lolia 隧道失败：" + loliaFriendlyError(err))
				// 在对话框上显示错误喵~
				showErrorMessage(d.dlg, "新建 Lolia 隧道", loliaFriendlyError(err))
				// 返回等待用户修改喵~
				return
			}
			// 读取成功返回的隧道名，便于提示用户喵~
			createdName := ""
			// 喵~防御：成功响应缺少数据时仍关闭对话框，但不 panic 喵~
			if createdTunnel != nil {
				// 使用服务端返回的隧道名喵~
				createdName = createdTunnel.Name
			}
			// 关闭对话框喵~
			d.dlg.Accept()
			// 喵~防御：服务端没有返回名称时使用通用成功文案喵~
			if strings.TrimSpace(createdName) == "" {
				// 显示通用创建成功消息喵~
				showInfoMessage(d.page.Form(), "新建 Lolia 隧道", "隧道已创建。\n\n请到“隧道”页选中它，再点击“启动所选”来启动。")
			} else {
				// 显示带隧道名的创建成功消息喵~
				showInfoMessage(d.page.Form(), "新建 Lolia 隧道", fmt.Sprintf("隧道 %s 已创建。\n\n请到“隧道”页选中它，再点击“启动所选”来启动。", createdName))
			}
			// 刷新账号与列表喵~
			d.page.refreshAll()
		})
	}()
}

// parseLoliaPort 校验并解析 1 到 65535 的端口喵~
func parseLoliaPort(text string) (int, bool) {
	// 清理端口两侧空白喵~
	trimmedText := strings.TrimSpace(text)
	// 喵~防御：空端口不能解析为有效值喵~
	if trimmedText == "" {
		// 返回无效标记喵~
		return 0, false
	}
	// 解析十进制整数喵~
	port, err := strconv.Atoi(trimmedText)
	// 喵~防御：解析失败或越界时返回 false 喵~
	if err != nil || port < 1 || port > 65535 {
		// 返回无效标记喵~
		return 0, false
	}
	// 返回有效端口喵~
	return port, true
}

// loliaEditTunnelDialog 保存编辑隧道对话框的控件与原始摘要喵~
type loliaEditTunnelDialog struct {
	// page 是打开对话框的 Lolia 页面喵~
	page *LoliaPage
	// dlg 是原生 walk 对话框喵~
	dlg *walk.Dialog
	// tunnel 是打开对话框时选中的隧道摘要喵~
	tunnel lolia.TunnelSummary
	// localIPEdit 输入新的本地 IP 地址喵~
	localIPEdit *walk.LineEdit
	// localPortEdit 输入新的本地端口喵~
	localPortEdit *walk.LineEdit
	// domainEdit 输入 HTTP/HTTPS 的自定义域名喵~
	domainEdit *walk.LineEdit
	// remarkEdit 输入新的备注喵~
	remarkEdit *walk.LineEdit
	// submitting 标记是否已有更新请求进行中喵~
	submitting bool
	// closed 标记对话框已关闭，异步回调不得再访问控件喵~
	closed bool
}

// openEditTunnelDialog 打开编辑 Lolia 隧道的原生对话框喵~
func (lp *LoliaPage) openEditTunnelDialog(tunnel lolia.TunnelSummary) {
	// 喵~防御：已有操作进行中时不打开会修改服务端数据的对话框喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 喵~防御：空隧道名不能作为编辑接口的路径参数喵~
	if strings.TrimSpace(tunnel.Name) == "" {
		// 提示用户刷新列表喵~
		showWarningMessage(lp.Form(), "编辑 Lolia 隧道", "隧道名称为空，请刷新列表后重试。")
		// 返回喵~
		return
	}
	// 创建对话框状态对象喵~
	dialogState := &loliaEditTunnelDialog{page: lp, tunnel: tunnel}
	// 构造原生对话框声明喵~
	dialogWidget := dialogState.view()
	// 设置与原 frpmgr 对话框相近的最小尺寸喵~
	dialogWidget.MinSize = Size{Width: 640, Height: 390}
	// 创建原生窗口喵~
	if err := dialogWidget.Create(lp.Form()); err != nil {
		// 显示创建对话框失败原因喵~
		showError(err, lp.Form())
		// 返回喵~
		return
	}
	// 监听关闭事件，阻止异步回调访问已销毁控件喵~
	dialogState.dlg.Closing().Attach(func(canceled *bool, reason walk.CloseReason) {
		// 标记对话框已关闭喵~
		dialogState.closed = true
	})
	// 以模态方式运行，保持与 frpmgr 原生对话框一致交互喵~
	dialogState.dlg.Run()
}

// view 返回编辑隧道对话框的声明式布局喵~
func (d *loliaEditTunnelDialog) view() Dialog {
	// 统一隧道类型为小写，用于判断是否需要自定义域名喵~
	tunnelType := strings.ToLower(strings.TrimSpace(d.tunnel.Type))
	// HTTP/HTTPS 隧道才允许编辑自定义域名喵~
	usesCustomDomain := tunnelType == "http" || tunnelType == "https"
	// 默认把本地端口显示为空，避免非法值被误当成有效输入喵~
	localPortText := ""
	// 喵~防御：只有合法本地端口才预填到输入框喵~
	if d.tunnel.LocalPort >= 1 && d.tunnel.LocalPort <= 65535 {
		// 把本地端口转换为十进制文本喵~
		localPortText = strconv.Itoa(d.tunnel.LocalPort)
	}
	// 默认远程端口显示为破折号喵~
	remotePortText := "—"
	// 只有正数远程端口才显示数字喵~
	if d.tunnel.RemotePort > 0 {
		// 把远程端口转换为十进制文本喵~
		remotePortText = strconv.Itoa(d.tunnel.RemotePort)
	}
	// 默认节点文本使用节点名或破折号喵~
	nodeText := displayOrDash(d.tunnel.NodeName)
	// 节点 ID 有效时补充显示 ID，方便用户确认编辑对象喵~
	if d.tunnel.NodeID > 0 {
		// 节点名为空时只显示 ID，否则显示名称和 ID 喵~
		if strings.TrimSpace(d.tunnel.NodeName) == "" {
			// 仅显示节点 ID 喵~
			nodeText = fmt.Sprintf("ID %d", d.tunnel.NodeID)
		} else {
			// 显示节点名和 ID 喵~
			nodeText = fmt.Sprintf("%s（ID %d）", nodeText, d.tunnel.NodeID)
		}
	}
	// 使用 frpmgr 现有 NewBasicDialog 提供的原生按钮、图标和字体喵~
	return NewBasicDialog(&d.dlg, "编辑 Lolia 隧道", loadIcon(res.IconEdit, 32), DataBinder{}, d.onConfirm,
		// 表单主体使用两列 Grid，和普通客户端编辑对话框一致喵~
		Composite{
			// 两列分别放标签和输入控件喵~
			Layout: Grid{Columns: 2},
			// 声明只读信息和可编辑字段喵~
			Children: []Widget{
				// 隧道名标签喵~
				Label{Text: "隧道名:"},
				// 隧道名由 Lolia API 限制为不可编辑，只读展示喵~
				Label{Text: displayOrDash(d.tunnel.Name)},
				// 类型标签喵~
				Label{Text: "类型:"},
				// 类型由 Lolia API 限制为不可编辑，只读展示喵~
				Label{Text: displayOrDash(strings.ToUpper(d.tunnel.Type))},
				// 节点标签喵~
				Label{Text: "节点:"},
				// 节点由 Lolia API 限制为不可编辑，只读展示喵~
				Label{Text: nodeText},
				// 远程端口标签喵~
				Label{Text: "远程端口:"},
				// 远程端口由 Lolia API 限制为不可编辑，只读展示喵~
				Label{Text: remotePortText},
				// 本地 IP 标签喵~
				Label{Text: "本地 IP:"},
				// 本地 IP 可以编辑，提交前会再次校验合法性喵~
				LineEdit{AssignTo: &d.localIPEdit, Text: d.tunnel.LocalIP},
				// 本地端口标签喵~
				Label{Text: "本地端口:"},
				// 本地端口可以编辑，提交前会再次校验范围喵~
				LineEdit{AssignTo: &d.localPortEdit, Text: localPortText},
				// 自定义域名标签喵~
				Label{Text: "自定义域名:"},
				// 只有 HTTP/HTTPS 隧道允许编辑自定义域名喵~
				LineEdit{AssignTo: &d.domainEdit, Text: d.tunnel.CustomDomain, Enabled: usesCustomDomain},
				// 备注标签喵~
				Label{Text: "备注:"},
				// 备注可以编辑，非 nil 空字符串可用于清空备注喵~
				LineEdit{AssignTo: &d.remarkEdit, Text: d.tunnel.Remark},
				// 可编辑字段说明横跨两列喵~
				Label{Text: "可编辑本地 IP、本地端口、自定义域名和备注；类型、节点和远程端口由 Lolia API 限制，不能在此修改。", ColumnSpan: 2},
				// 在线隧道修改关键字段后的下线提醒横跨两列喵~
				Label{Text: "若修改本地 IP、本地端口或自定义域名且隧道在线，服务端会将其置为 inactive，需要重新连接客户端使配置生效。", ColumnSpan: 2},
			},
		},
	)
}

// onConfirm 在用户点击编辑对话框“确定”时校验并更新隧道喵~
func (d *loliaEditTunnelDialog) onConfirm() {
	// 喵~防御：已有请求进行中或对话框已关闭时不重复提交喵~
	if d.submitting || d.closed {
		// 直接返回喵~
		return
	}
	// 清理本地 IP 两侧空白喵~
	localIP := strings.TrimSpace(d.localIPEdit.Text())
	// 喵~防御：Lolia 编辑接口要求合法 IP 地址喵~
	if net.ParseIP(localIP) == nil {
		// 显示 IP 格式错误喵~
		showErrorMessage(d.dlg, "编辑 Lolia 隧道", "本地 IP 必须是合法的 IPv4 或 IPv6 地址。")
		// 返回等待用户修正喵~
		return
	}
	// 解析本地端口喵~
	localPort, ok := parseLoliaPort(d.localPortEdit.Text())
	// 喵~防御：本地端口为空、非数字或越界时不能更新隧道喵~
	if !ok {
		// 显示本地端口错误喵~
		showErrorMessage(d.dlg, "编辑 Lolia 隧道", "本地端口必须是 1 到 65535 之间的整数。")
		// 返回等待用户修正喵~
		return
	}
	// 判断当前隧道是否需要自定义域名喵~
	tunnelType := strings.ToLower(strings.TrimSpace(d.tunnel.Type))
	// HTTP/HTTPS 隧道必须保留自定义域名喵~
	usesCustomDomain := tunnelType == "http" || tunnelType == "https"
	// 默认不发送自定义域名字段喵~
	customDomain := ""
	// 只有 HTTP/HTTPS 隧道才校验并提交自定义域名喵~
	if usesCustomDomain {
		// 清理自定义域名两侧空白喵~
		customDomain = strings.TrimSpace(d.domainEdit.Text())
		// 喵~防御：HTTP/HTTPS 隧道缺少域名时无法更新喵~
		if customDomain == "" {
			// 显示域名必填错误喵~
			showErrorMessage(d.dlg, "编辑 Lolia 隧道", "HTTP/HTTPS 隧道必须填写自定义域名。")
			// 返回等待用户修正喵~
			return
		}
		// 喵~防御：域名长度超过接口限制时提前拒绝喵~
		if utf8.RuneCountInString(customDomain) > 256 {
			// 显示域名长度错误喵~
			showErrorMessage(d.dlg, "编辑 Lolia 隧道", "自定义域名最长 256 个字符。")
			// 返回等待用户修正喵~
			return
		}
	}
	// 清理备注两侧空白喵~
	remark := strings.TrimSpace(d.remarkEdit.Text())
	// 喵~防御：备注长度超过接口限制时提前拒绝喵~
	if utf8.RuneCountInString(remark) > 500 {
		// 显示备注长度错误喵~
		showErrorMessage(d.dlg, "编辑 Lolia 隧道", "备注最长 500 个字符。")
		// 返回等待用户修正喵~
		return
	}
	// 标记已提交，阻止重复点击喵~
	d.submitting = true
	// 在主页面状态栏提示更新进度喵~
	d.page.setStatus("正在更新 Lolia 隧道...")
	// 构造更新请求，本地 IP、端口和备注始终提交喵~
	request := lolia.UpdateTunnelRequest{
		// 使用已验证的本地 IP 喵~
		LocalIP: &localIP,
		// 使用已验证的本地端口喵~
		LocalPort: &localPort,
		// 提交备注，空字符串表示清空备注喵~
		Remark: &remark,
	}
	// 只有 HTTP/HTTPS 隧道才提交自定义域名，TCP/UDP 不发送该字段喵~
	if usesCustomDomain {
		// 使用已验证的自定义域名喵~
		request.CustomDomain = &customDomain
	}
	// 在后台调用编辑接口喵~
	go func() {
		// 发送更新请求，避免阻塞原生对话框线程喵~
		_, message, err := d.page.client.UpdateTunnel(d.page.ctx, d.tunnel.Name, request)
		// 回到 UI 线程更新对话框和主页面喵~
		d.page.uiUpdate(func() {
			// 清除提交标记，允许失败后修改重试喵~
			d.submitting = false
			// 喵~防御：用户已关闭对话框时不再访问已销毁控件，只在成功后刷新列表喵~
			if d.closed {
				// 喵~防御：请求可能已在服务端成功，刷新列表让用户看到结果喵~
				if err == nil {
					// 刷新账号与列表喵~
					d.page.refreshAll()
				}
				// 返回喵~
				return
			}
			// 喵~防御：更新失败时保留表单内容并显示可读错误喵~
			if err != nil {
				// 在主页面状态栏同步记录失败喵~
				d.page.setStatus("更新 Lolia 隧道失败：" + loliaFriendlyError(err))
				// 在对话框上显示错误喵~
				showErrorMessage(d.dlg, "编辑 Lolia 隧道", loliaFriendlyError(err))
				// 返回等待用户修改喵~
				return
			}
			// 关闭对话框喵~
			d.dlg.Accept()
			// 默认使用通用成功文案喵~
			successMessage := "隧道已更新。"
			// 喵~防御：服务端提示为空时保留通用成功文案喵~
			if strings.TrimSpace(message) != "" {
				// 使用服务端返回的更新说明喵~
				successMessage = "隧道已更新：" + strings.TrimSpace(message)
			}
			// 提醒用户重新同步本地配置，使本地 frpc 配置与服务端同步喵~
			successMessage += "\n\n若该节点的本地服务已启动，请重新选中该隧道并点击“启动所选”，使本地配置与服务端同步。"
			// 显示更新成功消息喵~
			showInfoMessage(d.page.Form(), "编辑 Lolia 隧道", successMessage)
			// 刷新账号与列表喵~
			d.page.refreshAll()
		})
	}()
}

// startOAuthLogin 打开 OAuth2 设备登录参数对话框喵~
func (lp *LoliaPage) startOAuthLogin() {
	// 喵~防御：操作进行中时不允许开始新的登录流程喵~
	if lp.busy {
		// 直接返回喵~
		return
	}
	// 声明 Client ID 输入框指针喵~
	var clientIDEdit *walk.LineEdit
	// 声明 scope 输入框指针喵~
	var scopeEdit *walk.LineEdit
	// 声明对话框指针，供按钮回调检查输入喵~
	var dialog *walk.Dialog
	// 记录用户是否通过校验并确认喵~
	accepted := false
	// 保存对话框关闭前确认的 Client ID，避免关闭后输入框被销毁导致读取为空喵~
	confirmedClientID := ""
	// 保存对话框关闭前确认的 scope，避免关闭后输入框被销毁导致读取为空喵~
	confirmedScope := ""
	// 创建原生参数对话框喵~
	dialogWidget := NewBasicDialog(&dialog, "Lolia OAuth2 设备登录", loadIcon(res.IconKey, 32), DataBinder{}, func() {
		// 清理 Client ID 输入喵~
		clientID := strings.TrimSpace(clientIDEdit.Text())
		// 喵~防御：没有 OAuth2 公共客户端 ID 时无法开始设备授权喵~
		if clientID == "" {
			// 提示用户填写自己的客户端 ID 喵~
			showErrorMessage(dialog, "OAuth2 设备登录", "请填写你在 Lolia 注册的 OAuth2 公共客户端 ID。")
			// 返回等待用户填写喵~
			return
		}
		// 读取用户填写或默认的 scope，此时对话框仍存在且输入框仍可读取喵~
		scope := strings.TrimSpace(scopeEdit.Text())
		// 喵~防御：scope 留空时使用客户端默认最小权限集喵~
		if scope == "" {
			// 使用默认 scope 喵~
			scope = lolia.DefaultOAuthScope
		}
		// 在对话框销毁前保存确认的 Client ID 喵~
		confirmedClientID = clientID
		// 在对话框销毁前保存确认的 scope 喵~
		confirmedScope = scope
		// 标记参数校验通过喵~
		accepted = true
		// 关闭参数对话框，后续授权在后台进行喵~
		dialog.Accept()
	}, Composite{
		// 使用两列 Grid 对齐标签与输入框喵~
		Layout: Grid{Columns: 2},
		// 声明 OAuth2 参数与说明喵~
		Children: []Widget{
			// Client ID 标签喵~
			Label{Text: "Client ID:"},
			// 预填上次保存的 OAuth2 客户端 ID，方便再次登录喵~
			LineEdit{AssignTo: &clientIDEdit, Text: lp.session.OAuthClientID},
			// scope 标签喵~
			Label{Text: "Scope:"},
			// 默认使用只读账号与隧道管理所需的最小 scope 喵~
			LineEdit{AssignTo: &scopeEdit, Text: lolia.DefaultOAuthScope},
			// 说明文字横跨两列喵~
			Label{Text: "请填写你在 Lolia 注册的 OAuth2 公共客户端 ID。\n程序不内置他人的 OAuth 应用身份；默认 scope 为 user:read tunnel:read tunnel:write node:read。", ColumnSpan: 2},
		},
	})
	// 给对话框合适的初始宽度喵~
	dialogWidget.MinSize = Size{Width: 560, Height: 230}
	// 创建原生窗口喵~
	if err := dialogWidget.Create(lp.Form()); err != nil {
		// 显示创建失败错误喵~
		showError(err, lp.Form())
		// 返回喵~
		return
	}
	// 以模态方式等待用户填写参数喵~
	dialog.Run()
	// 喵~防御：用户取消或未通过校验时不开始网络流程喵~
	if !accepted {
		// 直接返回喵~
		return
	}
	// 使用对话框关闭前保存的 Client ID，避免已销毁输入框返回空字符串喵~
	clientID := confirmedClientID
	// 使用对话框关闭前保存的 scope 喵~
	scope := confirmedScope
	// 保存 Client ID 供 OAuth 刷新和后续登录使用喵~
	lp.session.OAuthClientID = clientID
	// 开始异步设备授权登录喵~
	lp.beginOAuthLogin(clientID, scope)
}

// beginOAuthLogin 执行 OAuth2 设备授权申请、轮询和令牌保存喵~
func (lp *LoliaPage) beginOAuthLogin(clientID string, scope string) {
	// 喵~防御：已有操作进行中时不开始新的 OAuth 流程喵~
	if !lp.beginBusy() {
		// 直接返回喵~
		return
	}
	// 显示设备授权申请状态喵~
	lp.setStatus("正在申请 OAuth2 设备授权...")
	// 在后台执行完整授权流程，不阻塞 UI 线程喵~
	go func() {
		// 向 Lolia 申请设备码与用户验证地址喵~
		deviceCode, err := lp.client.StartDeviceAuthorization(lp.ctx, clientID, scope)
		// 喵~防御：申请失败时结束忙碌状态并展示错误喵~
		if err != nil {
			// 回到 UI 线程报告失败喵~
			lp.uiUpdate(func() {
				// 结束互斥操作喵~
				lp.endBusy()
				// 更新状态标签喵~
				lp.setStatus("OAuth2 设备授权申请失败：" + loliaFriendlyError(err))
				// 显示错误消息喵~
				showErrorMessage(lp.Form(), "OAuth2 设备登录", loliaFriendlyError(err))
			})
			// 结束当前流程喵~
			return
		}
		// 喵~防御：设备码响应为空时无法继续轮询喵~
		if deviceCode == nil {
			// 回到 UI 线程报告空响应喵~
			lp.uiUpdate(func() {
				// 结束互斥操作喵~
				lp.endBusy()
				// 更新状态标签喵~
				lp.setStatus("OAuth2 设备授权申请失败：服务端返回空响应。")
				// 显示错误消息喵~
				showErrorMessage(lp.Form(), "OAuth2 设备登录", "服务端返回了空的设备授权响应。")
			})
			// 结束当前流程喵~
			return
		}
		// 回到 UI 线程向用户展示授权地址和短码喵~
		lp.uiUpdate(func() {
			// 选择一次性完整地址，若服务端未提供则退回普通验证地址喵~
			verificationURI := deviceCode.VerificationURIComplete
			// 喵~防御：完整地址为空时使用普通验证地址喵~
			if strings.TrimSpace(verificationURI) == "" {
				// 使用标准 verification_uri 喵~
				verificationURI = deviceCode.VerificationURI
			}
			// 在状态栏显示短码与地址，方便用户回看喵~
			lp.setStatus(fmt.Sprintf("请在浏览器完成 OAuth2 授权，用户代码：%s", deviceCode.UserCode))
			// 用带复制按钮的原生对话框告知用户短码和地址喵~
			showLoliaDeviceAuthorizationPrompt(lp.Form(), verificationURI, deviceCode.UserCode)
			// 打开系统默认浏览器直达授权页喵~
			openPath(verificationURI)
		})
		// 等待用户在浏览器完成授权并轮询令牌喵~
		tokenSet, err := lp.client.PollDeviceToken(lp.ctx, clientID, *deviceCode)
		// 回到 UI 线程处理授权结果喵~
		lp.uiUpdate(func() {
			// 结束互斥操作喵~
			lp.endBusy()
			// 喵~防御：授权失败或过期时展示错误并恢复按钮喵~
			if err != nil {
				// 更新状态标签喵~
				lp.setStatus("OAuth2 登录失败：" + loliaFriendlyError(err))
				// 显示错误消息喵~
				showErrorMessage(lp.Form(), "OAuth2 设备登录", loliaFriendlyError(err))
				// 结束当前流程喵~
				return
			}
			// 喵~防御：令牌响应缺少访问令牌时不能保存为空会话喵~
			if tokenSet == nil || strings.TrimSpace(tokenSet.AccessToken) == "" {
				// 更新状态标签喵~
				lp.setStatus("OAuth2 登录失败：服务端未返回访问令牌。")
				// 显示错误消息喵~
				showErrorMessage(lp.Form(), "OAuth2 设备登录", "服务端未返回有效的 OAuth2 访问令牌。")
				// 结束当前流程喵~
				return
			}
			// 构造待保存的 OAuth2 会话喵~
			newSession := loliaSession{
				// 保存 OAuth2 访问令牌喵~
				AccessToken: tokenSet.AccessToken,
				// 标记令牌来源为 OAuth2，签到入口将保持禁用喵~
				Kind: string(lolia.TokenKindOAuth2),
				// 保存客户端 ID 供刷新令牌使用喵~
				OAuthClientID: clientID,
				// 保存刷新令牌，服务端未返回时为空喵~
				RefreshToken: tokenSet.RefreshToken,
				// 保存到期时间供后续刷新判断喵~
				OAuthExpiresAt: oauthSessionExpiresAt(tokenSet.ExpiresIn),
			}
			// 保存内存会话喵~
			lp.session = newSession
			// 设置当前令牌来源为 OAuth2 喵~
			lp.tokenKind = lolia.TokenKindOAuth2
			// 把新访问令牌写入 API 客户端喵~
			lp.client.SetToken(newSession.AccessToken, lp.tokenKind)
			// 在密码输入框中显示新令牌喵~
			lp.tokenEdit.SetText(newSession.AccessToken)
			// 同步令牌类型下拉框选择 OAuth2 喵~
			lp.tokenKindCombo.SetCurrentIndex(1)
			// 加密保存会话，失败时只影响持久化不影响本次使用喵~
			if saveErr := saveLoliaSession(newSession); saveErr != nil {
				// 显示会话保存失败消息喵~
				showErrorMessage(lp.Form(), "保存 Lolia 登录信息", saveErr.Error())
			}
			// 清除旧账号数据，避免跨账号显示残留信息喵~
			lp.clearData()
			// 提示 OAuth2 登录成功喵~
			lp.setStatus("OAuth2 登录成功，正在刷新账号与列表。")
			// 启动异步刷新喵~
			lp.refreshAll()
		})
	}()
}

// showLoliaDeviceAuthorizationPrompt 显示带复制按钮的 OAuth2 设备授权提示喵~
func showLoliaDeviceAuthorizationPrompt(owner walk.Form, verificationURI string, userCode string) {
	// 保存原生对话框指针供按钮回调使用喵~
	var dialog *walk.Dialog
	// 保存复制结果状态标签喵~
	var copyStatusLabel *walk.Label
	// 保存默认按钮引用，按回车时复制授权链接喵~
	var copyURLButton *walk.PushButton
	// 保存关闭按钮引用，支持 Esc 关闭对话框喵~
	var closeButton *walk.PushButton
	// 使用原生 Dialog 声明，保留 frpmgr 的字体与控件风格喵~
	dialogWidget := Dialog{
		// 把创建后的对话框保存到变量喵~
		AssignTo: &dialog,
		// 使用与 frpmgr 一致的钥匙图标喵~
		Icon: loadIcon(res.IconKey, 32),
		// 标题明确说明这是设备授权步骤喵~
		Title: "Lolia OAuth2 设备授权",
		// 使用 frpmgr 正文字体喵~
		Font: res.TextRegular,
		// 默认按钮执行复制链接，方便用户按回车喵~
		DefaultButton: &copyURLButton,
		// 关闭按钮响应 Esc 喵~
		CancelButton: &closeButton,
		// 使用纵向布局排列说明、按钮行和复制状态喵~
		Layout: VBox{Margins: Margins{Left: 16, Top: 16, Right: 16, Bottom: 16}, Spacing: 10},
		// 声明授权提示内容喵~
		Children: []Widget{
			// 显示完整验证地址和用户代码喵~
			Label{Text: "请在浏览器打开以下地址并完成授权：\n" + verificationURI + "\n\n用户代码：" + userCode + "\n\n程序将自动等待授权完成。"},
			// 放置复制授权链接、复制用户代码和关闭按钮喵~
			Composite{
				// 使用水平布局，关闭按钮靠右喵~
				Layout: HBox{MarginsZero: true, Spacing: 8},
				// 声明三个按钮喵~
				Children: []Widget{
					// 复制完整授权链接到系统剪贴板喵~
					PushButton{AssignTo: &copyURLButton, Text: "复制授权链接", OnClicked: func() {
						// 复制链接并把结果写到状态标签喵~
						copyLoliaText(dialog, copyStatusLabel, verificationURI, "授权链接")
					}},
					// 复制用户代码到系统剪贴板喵~
					PushButton{Text: "复制用户代码", OnClicked: func() {
						// 复制用户代码并把结果写到状态标签喵~
						copyLoliaText(dialog, copyStatusLabel, userCode, "用户代码")
					}},
					// 弹性空白把关闭按钮推到右侧喵~
					HSpacer{},
					// 关闭提示对话框，随后继续打开浏览器并等待授权喵~
					PushButton{AssignTo: &closeButton, Text: "关闭", OnClicked: func() {
						// 关闭对话框喵~
						dialog.Cancel()
					}},
				},
			},
			// 显示复制操作的成功或失败状态喵~
			Label{AssignTo: &copyStatusLabel, Text: "可复制授权链接或用户代码。"},
		},
	}
	// 给对话框合适的初始宽度，避免授权链接被截断喵~
	dialogWidget.MinSize = Size{Width: 620, Height: 270}
	// 创建原生模态窗口喵~
	if err := dialogWidget.Create(owner); err != nil {
		// 喵~防御：创建失败时显示错误而不是让授权流程卡住喵~
		showError(err, owner)
		// 返回等待上层继续处理喵~
		return
	}
	// 运行模态消息循环，直到用户关闭提示喵~
	dialog.Run()
}

// copyLoliaText 把指定文本复制到剪贴板并更新提示状态喵~
func copyLoliaText(owner walk.Form, statusLabel *walk.Label, text string, description string) {
	// 喵~防御：空文本不应覆盖用户剪贴板中的有效内容喵~
	if strings.TrimSpace(text) == "" {
		// 显示空内容错误喵~
		showErrorMessage(owner, "复制失败", "没有可复制的内容。")
		// 返回等待用户操作喵~
		return
	}
	// 调用原生剪贴板服务写入文本喵~
	if err := walk.Clipboard().SetText(text); err != nil {
		// 喵~防御：剪贴板被其他程序占用时显示错误并保留对话框喵~
		showErrorMessage(owner, "复制失败", err.Error())
		// 返回等待用户重试喵~
		return
	}
	// 喵~防御：状态标签可能尚未创建，避免空指针喵~
	if statusLabel != nil {
		// 更新复制成功状态喵~
		statusLabel.SetText("已复制" + description + "。")
	}
}
