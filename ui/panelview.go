package ui

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/koho/frpmgr/i18n"
	"github.com/koho/frpmgr/pkg/consts"
	"github.com/koho/frpmgr/pkg/res"
	"github.com/koho/frpmgr/pkg/util"
	"github.com/koho/frpmgr/services"
)

var configStateDescription = map[consts.ConfigState]string{
	consts.ConfigStateUnknown:  i18n.Sprintf("Unknown"),
	consts.ConfigStateStarted:  i18n.Sprintf("Running"),
	consts.ConfigStateStopped:  i18n.Sprintf("Stopped"),
	consts.ConfigStateStarting: i18n.Sprintf("Starting"),
	consts.ConfigStateStopping: i18n.Sprintf("Stopping"),
}

type PanelView struct {
	*walk.GroupBox

	stateText   *walk.Label
	stateImage  *walk.ImageView
	addressText *walk.Label
	copyStatus  *walk.Label
	protoText   *walk.Label
	protoImage  *walk.ImageView
	toggleBtn   *walk.PushButton
}

func NewPanelView() *PanelView {
	return new(PanelView)
}

func (pv *PanelView) View() Widget {
	var cpIcon *walk.CustomWidget
	cpIconColor := res.ColorDarkGray
	setCopyIconColor := func(button walk.MouseButton, color walk.Color) {
		if button == walk.LeftButton {
			cpIconColor = color
			cpIcon.Invalidate()
		}
	}
	return GroupBox{
		AssignTo: &pv.GroupBox,
		Title:    "",
		Layout:   Grid{Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}, Spacing: 10},
		Children: []Widget{
			Label{Text: i18n.SprintfColon("Status"), Row: 0, Column: 0, Alignment: AlignHFarVCenter},
			Label{Text: i18n.SprintfColon("Server Address"), Row: 1, Column: 0, Alignment: AlignHFarVCenter},
			Label{Text: i18n.SprintfColon("Protocol"), Row: 2, Column: 0, Alignment: AlignHFarVCenter},
			Composite{
				Layout: HBox{SpacingZero: true, MarginsZero: true},
				Row:    0, Column: 1,
				Alignment: AlignHNearVCenter,
				Children: []Widget{
					ImageView{AssignTo: &pv.stateImage, Margin: 0},
					HSpacer{Size: 4},
					Label{AssignTo: &pv.stateText},
				},
			},
			Composite{
				Layout: HBox{SpacingZero: true, MarginsZero: true},
				Row:    1, Column: 1,
				Alignment: AlignHNearVCenter,
				Children: []Widget{
					Label{
						AssignTo: &pv.addressText,
						// 点击地址文本本身也能复制，扩大复制热区喵~
						OnMouseUp: func(x, y int, button walk.MouseButton) {
							// 只在左键松开时执行复制喵~
							if button == walk.LeftButton {
								// 调用统一复制入口以显示成功或失败反馈喵~
								pv.copyAddress()
							}
						},
					},
					HSpacer{Size: 5},
					CustomWidget{
						AssignTo:            &cpIcon,
						Background:          TransparentBrush{},
						ClearsBackground:    true,
						InvalidatesOnResize: true,
						MinSize:             Size{Width: 16, Height: 16},
						ToolTipText:         i18n.Sprintf("Copy"),
						PaintPixels: func(canvas *walk.Canvas, updateBounds walk.Rectangle) error {
							return drawCopyIcon(canvas, cpIconColor)
						},
						OnMouseDown: func(x, y int, button walk.MouseButton) {
							setCopyIconColor(button, res.ColorLightBlue)
						},
						OnMouseUp: func(x, y int, button walk.MouseButton) {
							setCopyIconColor(button, res.ColorDarkGray)
							bounds := cpIcon.ClientBoundsPixels()
							if x >= 0 && x <= bounds.Right() && y >= 0 && y <= bounds.Bottom() {
								// 调用统一复制入口并处理剪贴板写入错误喵~
								pv.copyAddress()
							}
						},
					},
					// 显示最近一次复制的成功或失败提示喵~
					Label{AssignTo: &pv.copyStatus, Text: "", MinSize: Size{Width: 56}},
					VSpacer{Size: 20},
				},
			},
			Composite{
				Layout: HBox{Spacing: 2, MarginsZero: true},
				Row:    2, Column: 1,
				Alignment: AlignHNearVCenter,
				Children: []Widget{
					ImageView{
						AssignTo:    &pv.protoImage,
						Image:       loadIcon(res.IconFlatLock, 14),
						ToolTipText: i18n.Sprintf("Your connection to the server is encrypted"),
					},
					Label{AssignTo: &pv.protoText},
				},
			},
			Composite{
				Layout: HBox{MarginsZero: true},
				Row:    3, Column: 1,
				Alignment: AlignHNearVCenter,
				Children: []Widget{
					PushButton{
						AssignTo:  &pv.toggleBtn,
						Text:      i18n.Sprintf("Start"),
						MaxSize:   Size{Width: 80},
						Enabled:   false,
						OnClicked: pv.ToggleService,
					},
					HSpacer{},
				},
			},
		},
	}
}

func (pv *PanelView) OnCreate() {
	pv.setState(consts.ConfigStateUnknown)
}

func (pv *PanelView) setState(state consts.ConfigState) {
	pv.stateImage.SetImage(iconForConfigState(state, 14))
	pv.stateText.SetText(configStateDescription[state])
	// Lolia 受管配置只能在隧道页启停，配置页按钮保持禁用喵~
	isLoliaManaged := isLoliaManagedConf(getCurrentConf())
	// 喵~防御：状态切换中或未知状态也要禁用按钮喵~
	pv.toggleBtn.SetEnabled(!isLoliaManaged && state != consts.ConfigStateStarting && state != consts.ConfigStateStopping && state != consts.ConfigStateUnknown)
	if state == consts.ConfigStateStarted || state == consts.ConfigStateStopping {
		pv.toggleBtn.SetText(i18n.Sprintf("Stop"))
	} else {
		pv.toggleBtn.SetText(i18n.Sprintf("Start"))
	}
}

func (pv *PanelView) ToggleService() {
	conf := getCurrentConf()
	if conf == nil {
		return
	}
	// 喵~防御：Lolia 受管配置禁止从配置页直接启停喵~
	if isLoliaManagedConf(conf) {
		// 提示主人到隧道页操作喵~
		showLoliaManagedNotice(pv.Form())
		return
	}
	var err error
	if conf.State == consts.ConfigStateStarted {
		if walk.MsgBox(pv.Form(), i18n.Sprintf("Stop config \"%s\"", conf.Name()),
			i18n.Sprintf("Are you sure you would like to stop config \"%s\"?", conf.Name()),
			walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) == walk.DlgCmdNo {
			return
		}
		err = pv.StopService(conf)
	} else {
		if !util.FileExists(conf.Path) {
			warnConfigRemoved(pv.Form(), conf.Name())
			return
		}
		err = pv.StartService(conf)
	}
	if err != nil {
		showError(err, pv.Form())
	}
}

// prepareStartService 校验配置、准备日志目录并切到启动中状态，返回启动前状态喵~
// 调用方必须位于 UI 线程，因为它会更新配置列表和详情面板的状态喵~
func (pv *PanelView) prepareStartService(conf *Conf) (consts.ConfigState, error) {
	// 记录启动前状态，失败时需要恢复喵~
	oldState := conf.State
	// 验证配置文件能被原版 frpc 解析喵~
	if err := services.VerifyClientConfig(conf.Path); err != nil {
		// 返回验证错误喵~
		return oldState, err
	}
	// 确保日志目录存在，避免服务启动后无法写日志喵~
	if logFile := conf.Data.LogFile; logFile != "" && logFile != "console" {
		// 递归创建日志目录喵~
		if err := os.MkdirAll(filepath.Dir(logFile), os.ModePerm); err != nil {
			// 返回目录创建错误喵~
			return oldState, err
		}
	}
	// 把配置状态切到启动中喵~
	setConfState(conf, consts.ConfigStateStarting)
	// 把详情面板状态切到启动中喵~
	pv.setState(consts.ConfigStateStarting)
	// 返回启动前状态喵~
	return oldState, nil
}

// restoreStartFailure 在服务启动失败时恢复配置与详情面板状态喵~
func (pv *PanelView) restoreStartFailure(conf *Conf, oldState consts.ConfigState) {
	// 喵~防御：只有仍处于启动中才恢复，避免覆盖并发的状态变化喵~
	if conf.State != consts.ConfigStateStarting {
		// 直接返回喵~
		return
	}
	// 恢复配置列表里的状态喵~
	setConfState(conf, oldState)
	// 只有当前配置才是详情面板展示对象时恢复面板喵~
	if getCurrentConf() == conf {
		// 恢复详情面板状态喵~
		pv.setState(oldState)
	}
}

// StartService 异步创建并启动 Windows 服务，不阻塞界面喵~
func (pv *PanelView) StartService(conf *Conf) error {
	// 校验并进入启动中状态喵~
	oldState, err := pv.prepareStartService(conf)
	// 喵~防御：准备失败时不启动服务喵~
	if err != nil {
		// 返回准备错误喵~
		return err
	}
	// 在后台执行服务安装和启动喵~
	go func() {
		// 调用原版服务层创建并启动服务喵~
		if err := services.InstallService(conf.Name(), conf.Path, !conf.Data.AutoStart()); err != nil {
			// 回到 UI 线程报告错误喵~
			pv.Synchronize(func() {
				// 显示原服务层错误提示喵~
				showErrorMessage(pv.Form(), i18n.Sprintf("Start config \"%s\"", conf.Name()), err.Error())
				// 恢复启动前状态喵~
				pv.restoreStartFailure(conf, oldState)
			})
		}
	}()
	// 返回 nil 表示已开始异步启动喵~
	return nil
}

// StartServiceSync 在调用线程同步创建并启动服务，并返回真实结果喵~
// 调用方必须位于 UI 线程；用于需要等待启动结果后再汇总的操作喵~
func (pv *PanelView) StartServiceSync(conf *Conf) error {
	// 校验并进入启动中状态喵~
	oldState, err := pv.prepareStartService(conf)
	// 喵~防御：准备失败时不启动服务喵~
	if err != nil {
		// 返回准备错误喵~
		return err
	}
	// 同步调用原版服务层，只有真正启动成功才返回 nil 喵~
	if err = services.InstallService(conf.Name(), conf.Path, !conf.Data.AutoStart()); err != nil {
		// 恢复配置与面板状态喵~
		pv.restoreStartFailure(conf, oldState)
		// 返回真实启动错误喵~
		return err
	}
	// 返回成功喵~
	return nil
}

// StopService stops the service of the given config, then removes it
func (pv *PanelView) StopService(conf *Conf) (err error) {
	oldState := conf.State
	setConfState(conf, consts.ConfigStateStopping)
	pv.setState(consts.ConfigStateStopping)
	defer func() {
		if err != nil {
			setConfState(conf, oldState)
			pv.setState(oldState)
		}
	}()
	err = services.UninstallService(conf.Path, false)
	return
}

// Invalidate updates views using the current config
func (pv *PanelView) Invalidate(state bool) {
	conf := getCurrentConf()
	// 配置切换或刷新时清除旧复制提示喵~
	if pv.copyStatus != nil {
		// 避免旧配置的复制提示误导当前配置喵~
		pv.copyStatus.SetText("")
	}
	if conf == nil {
		pv.SetTitle("")
		pv.setState(consts.ConfigStateUnknown)
		pv.addressText.SetText("")
		pv.protoText.SetText("")
		pv.protoImage.SetVisible(false)
		return
	}
	data := conf.Data
	if pv.Title() != conf.Name() {
		pv.SetTitle(conf.Name())
	}
	addr := data.ServerAddress
	if addr == "" {
		addr = "0.0.0.0"
	}
	if pv.addressText.Text() != addr {
		pv.addressText.SetText(addr)
	}
	pv.protoImage.SetVisible(data.TLSEnable || data.Protocol == consts.ProtoWSS || data.Protocol == consts.ProtoQUIC)
	proto := util.GetOrElse(data.Protocol, consts.ProtoTCP)
	if proto == consts.ProtoWebsocket {
		proto = "ws"
	}
	proto = strings.ToUpper(proto)
	if data.HTTPProxy != "" && data.Protocol != consts.ProtoQUIC {
		if u, err := url.Parse(data.HTTPProxy); err == nil {
			proto += " + " + strings.ToUpper(u.Scheme)
		}
	}
	if pv.protoText.Text() != proto {
		pv.protoText.SetText(proto)
	}
	if state {
		pv.setState(conf.State)
	}
}

// copyAddress 复制当前配置的服务器地址并显示明确反馈喵~
func (pv *PanelView) copyAddress() {
	// 喵~防御：地址标签尚未创建时不能复制喵~
	if pv.addressText == nil {
		// 直接返回避免空指针访问喵~
		return
	}
	// 清理服务器地址两侧空白喵~
	address := strings.TrimSpace(pv.addressText.Text())
	// 喵~防御：空地址不能写入剪贴板喵~
	if address == "" {
		// 显示失败反馈喵~
		pv.setCopyStatus("无地址")
		// 返回等待配置刷新喵~
		return
	}
	// 写入并回读校验剪贴板，只有确认成功才显示“已复制”喵~
	if err := verifiedClipboardSetText(address); err != nil {
		// 显示复制失败反馈喵~
		pv.setCopyStatus("复制失败")
		// 弹出明确错误，避免用户以为复制成功喵~
		showErrorMessage(pv.Form(), "复制服务器地址", "无法写入剪贴板："+err.Error())
		// 返回等待下一次尝试喵~
		return
	}
	// 显示复制成功反馈喵~
	pv.setCopyStatus("已复制")
}

// verifiedClipboardSetText 清空并写入文本，再回读确认，避免显示成功但剪贴板为空喵~
func verifiedClipboardSetText(text string) error {
	// 按 Windows 剪贴板规范先清空，避免旧所有者造成写入无效喵~
	if err := walk.Clipboard().Clear(); err != nil {
		// 返回可理解的清空失败原因喵~
		return fmt.Errorf("清空剪贴板失败：%w", err)
	}
	// 把目标文本写入系统 Unicode 剪贴板喵~
	if err := walk.Clipboard().SetText(text); err != nil {
		// 返回可理解的写入失败原因喵~
		return fmt.Errorf("写入剪贴板失败：%w", err)
	}
	// 立即回读剪贴板，确认系统实际保存了目标文本喵~
	readBackText, err := walk.Clipboard().Text()
	// 喵~防御：回读失败时不能提示复制成功喵~
	if err != nil {
		// 返回剪贴板回读失败喵~
		return fmt.Errorf("回读剪贴板失败：%w", err)
	}
	// 喵~防御：回读内容不一致说明剪贴板被清空或被其他程序改写喵~
	if readBackText != text {
		// 返回明确的内容不一致错误喵~
		return fmt.Errorf("剪贴板回读内容与要复制的文本不一致")
	}
	// 确认剪贴板内容可用后返回成功喵~
	return nil
}

// setCopyStatus 更新服务器地址复制提示喵~
func (pv *PanelView) setCopyStatus(text string) {
	// 喵~防御：提示标签尚未创建时不访问空指针喵~
	if pv.copyStatus == nil {
		// 直接返回喵~
		return
	}
	// 设置中性复制提示文本喵~
	pv.copyStatus.SetText(text)
}
