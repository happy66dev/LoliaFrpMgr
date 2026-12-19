package ui

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unsafe"

	frpconfig "github.com/fatedier/frp/pkg/config"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"

	"github.com/koho/frpmgr/i18n"
	"github.com/koho/frpmgr/pkg/config"
	"github.com/koho/frpmgr/pkg/consts"
	"github.com/koho/frpmgr/pkg/res"
	"github.com/koho/frpmgr/pkg/util"
)

var proxyStateDescription = map[consts.ProxyState]string{
	consts.ProxyStateUnknown: i18n.Sprintf("Unknown"),
	consts.ProxyStateRunning: i18n.Sprintf("Running"),
	consts.ProxyStateError:   i18n.Sprintf("Error"),
}

var cachedProxyViewIconsForWidthAndState = make(map[widthAndProxyState]*walk.Bitmap)

type ProxyView struct {
	*walk.Composite

	model   *ProxyModel
	toolbar *walk.ToolBar
	table   *walk.TableView
	tracker *ProxyTracker

	// Actions
	newAction         *walk.Action
	portAction        *walk.Action
	rdAction          *walk.Action
	sshAction         *walk.Action
	webAction         *walk.Action
	vncAction         *walk.Action
	ftpAction         *walk.Action
	httpFileAction    *walk.Action
	proxyServerAction *walk.Action
	editAction        *walk.Action
	deleteAction      *walk.Action
	toggleAction      *walk.Action
	// toggleHintActive 表示“禁用”按钮当前因只剩最后一条启用映射而不可用喵~
	toggleHintActive bool
	// toggleTooltipShown 记录当前是否已显示“禁用”按钮的悬停提示喵~
	toggleTooltipShown    bool
	copyAction            *walk.Action
	clipboardImportAction *walk.Action
}

func NewProxyView() *ProxyView {
	return new(ProxyView)
}

func (pv *ProxyView) View() Widget {
	return Composite{
		AssignTo: &pv.Composite,
		Layout:   VBox{MarginsZero: true},
		Children: []Widget{
			Composite{
				Layout:          HBox{MarginsZero: true, SpacingZero: true},
				Alignment:       AlignHNearVNear,
				DoubleBuffering: true,
				Children: []Widget{
					pv.createToolbar(),
				},
			},
			pv.createProxyTable(),
		},
	}
}

func (pv *ProxyView) OnCreate() {
	pv.editAction.SetDefault(true)
	pv.table.SelectedIndexesChanged().Attach(func() {
		if indexes := pv.table.SelectedIndexes(); len(indexes) == 1 {
			pv.table.SetCurrentIndex(indexes[0])
		}
	})
	pv.table.SelectedIndexesChanged().Attach(pv.switchToggleAction)
	// 鼠标移动时按命中的工具栏按钮精确显示或清除提示，避免上下移等按钮也显示喵~
	pv.toolbar.MouseMove().Attach(pv.onToolbarMouseMove)
	// 选中代理变化后重新应用 Lolia 受管配置的限制喵~
	pv.table.SelectedIndexesChanged().Attach(pv.applyLoliaRestrictions)
	// 数据绑定重置或配置切换后重新应用 Lolia 受管配置的限制喵~
	if confDB != nil {
		confDB.ResetFinished().Attach(pv.applyLoliaRestrictions)
	}
	pv.table.FitColumnHeader(3, 0)
	pv.table.FitColumnHeader(4, 68)
	// 创建完成后立即应用一次 Lolia 受管配置的限制喵~
	pv.applyLoliaRestrictions()
}

func (pv *ProxyView) Invalidate() {
	pv.stopTracker()
	if conf := getCurrentConf(); conf != nil {
		pv.model = NewProxyModel(conf)
		pv.table.SetModel(pv.model)
		if conf.State == consts.ConfigStateStarted {
			pv.startTracker(false)
		}
		// 切换配置后更新代理相关操作的 Lolia 限制喵~
		pv.applyLoliaRestrictions()
		return
	}
	pv.model = nil
	pv.table.SetModel(nil)
	// 清空模型后同步限制状态喵~
	pv.applyLoliaRestrictions()
}

func (pv *ProxyView) startTracker(refresh bool) bool {
	if pv.tracker == nil && pv.model != nil {
		pv.tracker = NewProxyTracker(pv.Form(), pv.model, refresh)
		return true
	}
	return false
}

func (pv *ProxyView) stopTracker() bool {
	if pv.tracker != nil {
		pv.tracker.Close()
		pv.tracker = nil
		return true
	}
	return false
}

func (pv *ProxyView) resetProxyState(row int) {
	if pv.model == nil {
		return
	}
	items := pv.model.items
	if row >= 0 {
		items = pv.model.items[row : row+1]
	} else {
		defer pv.table.DisposeImageList()
	}
	for i, item := range items {
		item.ProxyStatusInfo = ProxyStatusInfo{}
		if item.RemotePort != item.DisplayRemotePort {
			item.DisplayRemotePort = item.RemotePort
			if row < 0 {
				pv.model.PublishRowChanged(i)
			}
		}
	}
}

func (pv *ProxyView) createToolbar() ToolBar {
	mc := movingConditions()
	return ToolBar{
		AssignTo:    &pv.toolbar,
		ButtonStyle: ToolBarButtonImageBeforeText,
		Orientation: Horizontal,
		Items: []MenuItem{
			Action{
				AssignTo: &pv.newAction,
				Text:     i18n.Sprintf("Add"),
				Image:    loadIcon(res.IconCreate, 16),
				OnTriggered: func() {
					pv.onEdit(nil, true)
				},
			},
			Menu{
				Text:  i18n.Sprintf("Quick Add"),
				Image: loadIcon(res.IconQuickAdd, 16),
				Items: []MenuItem{
					Action{
						AssignTo: &pv.portAction,
						Text:     i18n.Sprintf("Open Port"),
						Image:    loadIcon(res.IconOpenPort, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewPortProxyDialog())
						},
					},
					Action{
						AssignTo: &pv.rdAction,
						Text:     i18n.Sprintf("Remote Desktop"),
						Image:    loadIcon(res.IconRemote, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewSimpleProxyDialog(i18n.Sprintf("Add Remote Desktop"), loadIcon(res.IconRemote, 32),
								"rdp", []string{consts.ProxyTypeTCP, consts.ProxyTypeUDP}, 3389))
						},
					},
					Action{
						AssignTo: &pv.vncAction,
						Text:     "VNC",
						Image:    loadIcon(res.IconVNC, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewSimpleProxyDialog(i18n.Sprintf("Add VNC"), loadIcon(res.IconVNC, 32),
								"vnc", []string{consts.ProxyTypeTCP, consts.ProxyTypeUDP}, 5900))
						},
					},
					Action{
						AssignTo: &pv.sshAction,
						Text:     "SSH",
						Image:    loadIcon(res.IconSSH, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewSimpleProxyDialog(i18n.Sprintf("Add SSH"), loadIcon(res.IconSSH, 32),
								"ssh", []string{consts.ProxyTypeTCP}, 22))
						},
					},
					Action{
						AssignTo: &pv.webAction,
						Text:     "Web",
						Image:    loadIcon(res.IconWeb, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewSimpleProxyDialog(i18n.Sprintf("Add Web"), loadIcon(res.IconWeb, 32),
								"web", []string{consts.ProxyTypeTCP}, 80))
						},
					},
					Action{
						AssignTo: &pv.ftpAction,
						Text:     "FTP",
						Image:    loadIcon(res.IconFtp, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewSimpleProxyDialog(i18n.Sprintf("Add FTP"), loadIcon(res.IconFtp, 32),
								"ftp", []string{consts.ProxyTypeTCP}, 21))
						},
					},
					Action{
						AssignTo: &pv.httpFileAction,
						Text:     i18n.Sprintf("HTTP File Server"),
						Image:    loadIcon(res.IconHttpFile, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewPluginProxyDialog(i18n.Sprintf("Add HTTP File Server"), loadIcon(res.IconHttpFile, 32),
								consts.PluginStaticFile))
						},
					},
					Action{
						AssignTo: &pv.proxyServerAction,
						Text:     i18n.Sprintf("Proxy Server"),
						Image:    loadIcon(res.IconHttpProxy, 16),
						OnTriggered: func() {
							pv.onQuickAdd(NewPluginProxyDialog(i18n.Sprintf("Add Proxy Server"), loadIcon(res.IconHttpProxy, 32),
								consts.PluginHttpProxy))
						},
					},
				},
			},
			Action{
				AssignTo:    &pv.editAction,
				Image:       loadIcon(res.IconEdit, 16),
				Text:        i18n.Sprintf("Edit"),
				Enabled:     Bind("proxy.SelectedCount == 1"),
				OnTriggered: pv.editCurrent,
			},
			Action{
				AssignTo:    &pv.toggleAction,
				Image:       loadIcon(res.IconDisable, 16),
				Text:        i18n.Sprintf("Disable"),
				Enabled:     false,
				OnTriggered: pv.onToggleProxy,
			},
			Action{
				Image:   loadIcon(res.IconArrowUp, 16),
				Text:    i18n.Sprintf("Move Up"),
				Enabled: mc[0],
				OnTriggered: func() {
					pv.onMove(-1)
				},
			},
			Action{
				Image:   flipIcon(res.IconArrowUp, 16),
				Text:    i18n.Sprintf("Move Down"),
				Enabled: mc[1],
				OnTriggered: func() {
					pv.onMove(1)
				},
			},
			Action{
				AssignTo:    &pv.deleteAction,
				Image:       loadIcon(res.IconDelete, 16),
				Text:        i18n.Sprintf("Delete"),
				Enabled:     Bind("proxy.SelectedCount > 0"),
				OnTriggered: pv.onDelete,
			},
		},
	}
}

func (pv *ProxyView) createProxyTable() TableView {
	mc := movingConditions()
	return TableView{
		Name:     "proxy",
		AssignTo: &pv.table,
		Columns: []TableViewColumn{
			{Title: i18n.Sprintf("Name"), DataMember: "DisplayName", Width: 100},
			{Title: i18n.Sprintf("Type"), DataMember: "Type", Width: 56},
			{Title: i18n.Sprintf("Local Address"), DataMember: "DisplayLocalIP", Width: 110},
			{Title: i18n.Sprintf("Local Port"), DataMember: "DisplayLocalPort"},
			{Title: i18n.Sprintf("Remote Port"), DataMember: "DisplayRemotePort"},
			{Title: i18n.Sprintf("Domains"), DataMember: "Domains", Width: 80},
			{Title: i18n.Sprintf("Plugin"), DataMember: "Plugin", Width: 80},
			{Title: i18n.Sprintf("Remote Address"), DataMember: "RemoteAddr", Width: 110, Name: "remoteAddr", Hidden: true},
		},
		MultiSelection: true,
		ContextMenuItems: []MenuItem{
			ActionRef{Action: &pv.editAction},
			ActionRef{Action: &pv.toggleAction},
			Menu{
				Text:    i18n.Sprintf("Move"),
				Image:   loadIcon(res.IconMove, 16),
				Enabled: Bind("proxy.SelectedCount == 1 && proxy.ItemCount > 1"),
				Items: []MenuItem{
					Action{
						Text:    i18n.Sprintf("Up"),
						Enabled: mc[0],
						OnTriggered: func() {
							pv.onMove(-1)
						},
					},
					Action{
						Text:    i18n.Sprintf("Down"),
						Enabled: mc[1],
						OnTriggered: func() {
							pv.onMove(1)
						},
					},
					Action{
						Text:    i18n.Sprintf("To Top"),
						Enabled: mc[0],
						OnTriggered: func() {
							pv.onMove(-pv.table.CurrentIndex())
						},
					},
					Action{
						Text:    i18n.Sprintf("To Bottom"),
						Enabled: mc[1],
						OnTriggered: func() {
							if pv.model == nil {
								return
							}
							pv.onMove(len(pv.model.items) - pv.table.CurrentIndex() - 1)
						},
					},
				},
			},
			Separator{},
			ActionRef{Action: &pv.newAction},
			Menu{
				Text:  i18n.Sprintf("Quick Add"),
				Image: loadIcon(res.IconQuickAdd, 16),
				Items: []MenuItem{
					ActionRef{Action: &pv.portAction},
					ActionRef{Action: &pv.rdAction},
					ActionRef{Action: &pv.vncAction},
					ActionRef{Action: &pv.sshAction},
					ActionRef{Action: &pv.webAction},
					ActionRef{Action: &pv.ftpAction},
					ActionRef{Action: &pv.httpFileAction},
					ActionRef{Action: &pv.proxyServerAction},
				},
			},
			Action{
				AssignTo:    &pv.copyAction,
				Enabled:     Bind("proxy.SelectedCount == 1"),
				Text:        i18n.Sprintf("Create a Copy"),
				Image:       loadIcon(res.IconSysCopy, 16),
				OnTriggered: pv.onEditCopy,
			},
			Action{
				AssignTo:    &pv.clipboardImportAction,
				Text:        i18n.Sprintf("Import from Clipboard"),
				Image:       loadIcon(res.IconClipboard, 16),
				OnTriggered: pv.onClipboardImport,
			},
			Separator{},
			Action{
				Text:      i18n.Sprintf("Show Remote Address"),
				Checkable: true,
				OnTriggered: func() {
					if col := pv.table.Columns().ByName("remoteAddr"); col != nil {
						col.SetVisible(!col.Visible())
						if col.Visible() {
							pv.table.ScrollToLastColumn()
						}
					}
				},
			},
			Action{
				Enabled:     Bind("proxy.SelectedCount == 1"),
				Text:        i18n.Sprintf("Copy Access Address"),
				Image:       loadIcon(res.IconNat, 16),
				OnTriggered: pv.onCopyAccessAddr,
			},
			Action{
				Enabled: Bind("proxy.SelectedCount < proxy.ItemCount"),
				Text:    i18n.Sprintf("Select all"),
				Image:   loadIcon(res.IconSelectAll, 16),
				OnTriggered: func() {
					pv.table.SetSelectedIndexes([]int{-1})
				},
			},
			Separator{},
			ActionRef{Action: &pv.deleteAction},
		},
		OnItemActivated: pv.editCurrent,
		ImageAsState:    true,
		StyleCell: func(style *walk.CellStyle) {
			if pv.model == nil {
				return
			}
			proxy := pv.model.items[style.Row()]
			if proxy.Disabled {
				// Disabled proxy
				style.TextColor = res.ColorGray
				style.BackgroundColor = res.ColorGrayBG
			} else if proxy.IsVisitor() {
				// Visitor proxy
				style.TextColor = res.ColorBlue
			}
			// Normal proxy is default black text
			if style.Col() == 0 && pv.model.conf.State == consts.ConfigStateStarted {
				margin := pv.IntFrom96DPI(2)
				bitmapWidth := pv.IntFrom96DPI(16)
				cacheKey := widthAndProxyState{bitmapWidth, proxy.State}
				if cacheValue, ok := cachedProxyViewIconsForWidthAndState[cacheKey]; ok {
					style.Image = cacheValue
					return
				}
				bitmap, err := walk.NewBitmapWithTransparentPixelsForDPI(walk.Size{Width: bitmapWidth, Height: bitmapWidth}, pv.DPI())
				if err != nil {
					return
				}
				canvas, err := walk.NewCanvasFromImage(bitmap)
				if err != nil {
					return
				}
				bounds := walk.Rectangle{X: margin, Y: margin, Height: bitmapWidth - 2*margin, Width: bitmapWidth - 2*margin}
				err = canvas.DrawImageStretchedPixels(iconForProxyState(proxy.State, 12), bounds)
				canvas.Dispose()
				if err != nil {
					return
				}
				cachedProxyViewIconsForWidthAndState[cacheKey] = bitmap
				style.Image = bitmap
			} else {
				style.Image = nil
			}
		},
		ItemToolTip: func(i int) string {
			if pv.model == nil || pv.model.items[i].Disabled {
				return ""
			}
			if pv.model.conf.State == consts.ConfigStateStarted {
				proxy := pv.model.items[i]
				tooltip := i18n.SprintfColon("Status") + " " + proxyStateDescription[proxy.State]
				if proxy.Error != "" {
					tooltip += "\n" + i18n.SprintfColon("Error message") + " " + proxy.Error
					if proxy.StateSource != proxy.Name {
						tooltip += "\n" + i18n.SprintfColon("Source") + " " + proxy.StateSource
					}
				}
				return tooltip
			}
			return ""
		},
	}
}

func (pv *ProxyView) editCurrent() {
	idx := pv.table.CurrentIndex()
	if idx < 0 || pv.model == nil {
		return
	}
	pv.onEdit(pv.model.items[idx].Proxy, false)
}

func (pv *ProxyView) onCopyAccessAddr() {
	idx := pv.table.CurrentIndex()
	if idx < 0 || pv.model == nil {
		return
	}
	proxy := pv.model.items[idx]
	var access string
	switch proxy.Type {
	case consts.ProxyTypeTCP, consts.ProxyTypeUDP:
		if proxy.RemoteAddr != "" {
			access = proxy.RemoteAddr
		} else if proxy.RemotePort != "" {
			access = pv.model.data.ServerAddress + ":" + strings.Split(strings.Split(proxy.RemotePort, ",")[0], "-")[0]
		}
	case consts.ProxyTypeXTCP, consts.ProxyTypeSTCP, consts.ProxyTypeSUDP:
		if proxy.Role == "visitor" {
			if proxy.BindPort > 0 {
				access = util.GetOrElse(proxy.BindAddr, "127.0.0.1") + ":" + strconv.Itoa(proxy.BindPort)
			}
		} else {
			access = util.GetOrElse(proxy.LocalIP, "127.0.0.1") + ":" + proxy.LocalPort
		}
	case consts.ProxyTypeHTTP, consts.ProxyTypeHTTPS, consts.ProxyTypeTCPMUX:
		scheme := proxy.Type
		if proxy.Type == consts.ProxyTypeTCPMUX {
			scheme = "http"
		}
		if proxy.RemoteAddr != "" {
			access = fmt.Sprintf("%s://%s", scheme, strings.Split(proxy.RemoteAddr, ",")[0])
		} else if proxy.CustomDomains != "" {
			access = fmt.Sprintf("%s://%s", scheme, strings.Split(proxy.CustomDomains, ",")[0])
		} else if proxy.SubDomain != "" && net.ParseIP(pv.model.data.ServerAddress) == nil {
			// Assume subdomain_host is equal to server_address
			access = fmt.Sprintf("%s://%s.%s", scheme, proxy.SubDomain, pv.model.data.ServerAddress)
		}
	}
	walk.Clipboard().SetText(access)
}

func (pv *ProxyView) onClipboardImport() {
	// 喵~防御：模型尚未创建时不处理导入喵~
	if pv.model == nil {
		// 直接返回喵~
		return
	}
	// 喵~防御：Lolia 受管配置禁用剪贴板导入映射喵~
	if isLoliaManagedConf(pv.model.conf) {
		// 提示主人该操作不适用于受管配置喵~
		showLoliaManagedNotice(pv.Form())
		return
	}
	text, err := walk.Clipboard().Text()
	if err != nil || strings.TrimSpace(text) == "" {
		return
	}
	var proxy *config.Proxy
	if strings.HasPrefix(text, "[[proxies]]") {
		var proxies struct {
			C []config.TypedProxyConfig `json:"proxies"`
		}
		if err = frpconfig.LoadConfigure([]byte(text), &proxies, false); err == nil && len(proxies.C) > 0 {
			proxy = config.ClientProxyFromV1(proxies.C[0])
		}
	} else if strings.HasPrefix(text, "[[visitors]]") {
		var visitors struct {
			C []config.TypedVisitorConfig `json:"visitors"`
		}
		if err = frpconfig.LoadConfigure([]byte(text), &visitors, false); err == nil && len(visitors.C) > 0 {
			proxy = config.ClientVisitorFromV1(visitors.C[0])
		}
	} else if strings.HasPrefix(text, "[") {
		proxy, err = config.UnmarshalProxyFromIni([]byte(text))
	} else {
		showErrorMessage(pv.Form(), "", i18n.Sprintf("This feature only supports text in INI or TOML format."))
		return
	}
	if err != nil {
		showError(err, pv.Form())
		return
	}
	if proxy == nil {
		return
	}
	pv.onEdit(proxy, true)
}

func (pv *ProxyView) onEditCopy() {
	idx := pv.table.CurrentIndex()
	if idx < 0 || pv.model == nil {
		return
	}
	// 喵~防御：Lolia 受管配置禁用创建副本喵~
	if isLoliaManagedConf(pv.model.conf) {
		// 提示主人该操作不适用于受管配置喵~
		showLoliaManagedNotice(pv.Form())
		return
	}
	var newProxy = *pv.model.items[idx].Proxy
	newProxy.Name = ""
	pv.onEdit(&newProxy, true)
}

func (pv *ProxyView) onDelete() {
	if pv.model == nil {
		return
	}
	indexes := pv.table.SelectedIndexes()
	count := len(indexes)
	if count == 1 {
		name := pv.model.items[indexes[0]].Name
		if walk.MsgBox(pv.Form(), i18n.Sprintf("Delete proxy \"%s\"", name),
			i18n.Sprintf("Are you sure you would like to delete proxy \"%s\"?", name),
			walk.MsgBoxYesNo|walk.MsgBoxIconWarning) == walk.DlgCmdNo {
			return
		}
		pv.model.Remove(indexes[0])
	} else if count > 1 {
		if walk.MsgBox(pv.Form(), i18n.Sprintf("Delete %d proxies", count),
			i18n.Sprintf("Are you sure that you want to delete these %d proxies?", count),
			walk.MsgBoxYesNo|walk.MsgBoxIconWarning) == walk.DlgCmdNo {
			return
		}
		pv.model.Remove(indexes...)
	}
	pv.commit()
}

func (pv *ProxyView) onEdit(proxy *config.Proxy, create bool) {
	if pv.model == nil {
		return
	}
	// 喵~防御：Lolia 受管配置禁用原版添加或编辑映射喵~
	if isLoliaManagedConf(pv.model.conf) {
		// 提示主人只支持删除或禁用映射喵~
		showLoliaManagedNotice(pv.Form())
		return
	}
	except := proxy
	if create {
		except = nil
	}
	var oldName string
	var oldAliasLen int
	if proxy != nil {
		oldName = proxy.Name
		oldAliasLen = len(proxy.GetAlias())
	}
	dlg := NewEditProxyDialog(proxy, pv.visitors(except), create, pv.model.data.LegacyFormat, pv.model.HasName)
	if result, _ := dlg.Run(pv.Form()); result == walk.DlgCmdOK {
		if create {
			pv.model.Add(dlg.Proxy)
			pv.table.SetCurrentIndex(len(pv.model.items) - 1)
			pv.table.SetFocus()
		} else {
			if dlg.Proxy.Name != oldName || oldAliasLen != len(dlg.Proxy.GetAlias()) {
				pv.model.PublishRowRenamed(pv.table.CurrentIndex())
			}
			if i := pv.table.CurrentIndex(); i >= 0 {
				pv.model.Reset(i)
			}
		}
		pv.commit()
	}
}

func (pv *ProxyView) onToggleProxy() {
	indexes := pv.table.SelectedIndexes()
	count := len(indexes)
	if count == 0 || pv.model == nil {
		return
	}
	proxy := pv.model.items[indexes[0]]
	if !proxy.Disabled {
		// 喵~防御：所有配置都至少保留一条启用映射，不能禁用全部映射喵~
		if pv.model.data.CountStart()-count <= 0 {
			return
		}
		if cc := getCurrentConf(); cc != nil && cc.State == consts.ConfigStateStarted {
			if count == 1 {
				if walk.MsgBox(pv.Form(), i18n.Sprintf("Disable proxy \"%s\"", proxy.Name),
					i18n.Sprintf("Are you sure you would like to disable proxy \"%s\"?", proxy.Name),
					walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) == walk.DlgCmdNo {
					return
				}
			} else {
				if walk.MsgBox(pv.Form(), i18n.Sprintf("Disable %d proxies", count),
					i18n.Sprintf("Are you sure that you want to disable these %d proxies?", count),
					walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) == walk.DlgCmdNo {
					return
				}
			}
		}
	} else {
		defer pv.model.PublishRowEdited(indexes[0])
	}
	if pv.tracker != nil {
		pv.tracker.Lock()
	}
	for _, idx := range indexes {
		proxy = pv.model.items[idx]
		proxy.Disabled = !proxy.Disabled
		if proxy.Disabled {
			pv.resetProxyState(idx)
		}
		pv.model.PublishRowChanged(idx)
	}
	if pv.tracker != nil {
		pv.tracker.Unlock()
	}
	pv.switchToggleAction()
	pv.commit()
}

func (pv *ProxyView) onQuickAdd(qa QuickAdd) {
	if pv.model == nil {
		return
	}
	// 喵~防御：Lolia 受管配置禁用快速添加映射喵~
	if isLoliaManagedConf(pv.model.conf) {
		// 提示主人该操作不适用于受管配置喵~
		showLoliaManagedNotice(pv.Form())
		return
	}
	var proxies []*config.Proxy
	if r, _ := qa.Run(pv.Form()); r == walk.DlgCmdOK {
		for _, proxy := range qa.GetProxies() {
			if pv.model.HasName(proxy.Name) {
				showWarningMessage(pv.Form(), i18n.Sprintf("Proxy already exists"), i18n.Sprintf("The proxy name \"%s\" already exists.", proxy.Name))
			} else {
				proxies = append(proxies, proxy)
			}
		}
		if len(proxies) > 0 {
			pv.model.Add(proxies...)
			pv.table.SetCurrentIndex(len(pv.model.items) - 1)
			pv.table.SetFocus()
			pv.commit()
		}
	}
}

func (pv *ProxyView) onMove(delta int) {
	if pv.model == nil {
		return
	}
	curIdx := pv.table.CurrentIndex()
	if curIdx < 0 || curIdx >= len(pv.model.items) {
		return
	}
	targetIdx := curIdx + delta
	if targetIdx < 0 || targetIdx >= len(pv.model.items) {
		return
	}
	pv.model.Move(curIdx, targetIdx)
	commitConf(pv.model.conf, runFlagReload)
	pv.table.SetCurrentIndex(targetIdx)
}

// cannotDisableAllProxiesHint 是“禁用”按钮因只剩最后一条启用映射而不可用时的悬停提示喵~
const cannotDisableAllProxiesHint = "你可以停止配置来禁用所有映射"

// onToolbarMouseMove 只在鼠标悬停置灰的“禁用”按钮时显示提示，其他工具按钮不提示喵~
func (pv *ProxyView) onToolbarMouseMove(x, y int, button walk.MouseButton) {
	// 喵~防御：工具栏尚未创建时不处理鼠标移动喵~
	if pv == nil || pv.toolbar == nil {
		// 直接返回喵~
		return
	}
	// 默认不显示提示喵~
	showHint := false
	// 只有“禁用”按钮因最后一条启用映射规则置灰时才考虑显示提示喵~
	if pv.toggleHintActive {
		// 使用工具栏客户区坐标做按钮命中测试喵~
		point := win.POINT{X: int32(x), Y: int32(y)}
		// TB_HITTEST 返回鼠标下方的按钮索引，失败时为 -1喵~
		hitIndex := int(int32(pv.toolbar.SendMessage(win.TB_HITTEST, 0, uintptr(unsafe.Pointer(&point)))))
		// 喵~防御：索引合法时再取按钮动作做比较喵~
		if hitIndex >= 0 {
			// 取得工具栏当前动作列表喵~
			actions := pv.toolbar.Actions()
			// 只有命中“禁用”动作才显示提示，上下移等其他按钮不提示喵~
			if hitIndex < actions.Len() && actions.At(hitIndex) == pv.toggleAction {
				// 命中禁用按钮时显示提示喵~
				showHint = true
			}
		}
	}
	// 喵~防御：提示状态未变化时不重复设置，避免鼠标移动不断重置 tooltip 喵~
	if showHint == pv.toggleTooltipShown {
		// 状态相同直接返回喵~
		return
	}
	// 记录新的提示显示状态喵~
	pv.toggleTooltipShown = showHint
	// 悬停命中时显示提示，否则清空提示喵~
	if showHint {
		// 显示“你可以停止配置来禁用所有映射”喵~
		_ = pv.toolbar.SetToolTipText(cannotDisableAllProxiesHint)
	} else {
		// 移出禁用按钮后清除提示喵~
		_ = pv.toolbar.SetToolTipText("")
	}
}

// switchToggleAction updates the toggle action based on the current selected proxies
func (pv *ProxyView) switchToggleAction() {
	indexes := pv.table.SelectedIndexes()
	// 每次选中变化先清除旧的悬停提示，避免提示残留喵~
	if pv.toggleTooltipShown && pv.toolbar != nil {
		// 清空工具栏提示文本喵~
		_ = pv.toolbar.SetToolTipText("")
	}
	// 重置提示显示状态喵~
	pv.toggleTooltipShown = false
	// 重置按钮是否因最后一条启用映射而置灰的状态喵~
	pv.toggleHintActive = false
	if len(indexes) == 0 || pv.model == nil {
		pv.toggleAction.SetEnabled(false)
		return
	}
	count := 0
	for _, idx := range indexes {
		if !pv.model.items[idx].Disabled {
			count++
		}
	}
	if count == 0 {
		pv.toggleAction.SetText(i18n.Sprintf("Enable"))
		pv.toggleAction.SetImage(loadIcon(res.IconEnable, 16))
		pv.toggleAction.SetEnabled(true)
	} else if count == len(indexes) {
		pv.toggleAction.SetText(i18n.Sprintf("Disable"))
		pv.toggleAction.SetImage(loadIcon(res.IconDisable, 16))
		remainingEnabled := pv.model.data.CountStart() - len(indexes)
		pv.toggleAction.SetEnabled(remainingEnabled >= 1)
		// 只剩最后一条启用映射时按钮会置灰，记录状态供鼠标命中按钮时显示提示喵~
		if remainingEnabled <= 0 {
			// 允许鼠标移动处理函数显示悬停提示喵~
			pv.toggleHintActive = true
		}
	} else {
		pv.toggleAction.SetEnabled(false)
	}
}

// commit will update the views and save the config to disk, then reload service
func (pv *ProxyView) commit() {
	if pv.model != nil {
		commitConf(pv.model.conf, runFlagReload)
	}
}

// applyLoliaRestrictions 禁用 Lolia 受管配置中不适用的原版映射操作喵~
func (pv *ProxyView) applyLoliaRestrictions() {
	// 喵~防御：工具栏动作尚未创建时不处理喵~
	if pv == nil || pv.newAction == nil || pv.copyAction == nil || pv.clipboardImportAction == nil {
		// 直接返回喵~
		return
	}
	// 只有当前模型对应 Lolia 受管配置时才限制原版编辑功能喵~
	isManagedLolia := pv.model != nil && isLoliaManagedConf(pv.model.conf)
	// 准备快速添加的全部原版映射动作喵~
	quickAddActions := []*walk.Action{
		pv.portAction, pv.rdAction, pv.vncAction, pv.sshAction,
		pv.webAction, pv.ftpAction, pv.httpFileAction, pv.proxyServerAction,
	}
	// 配置切换时先恢复普通配置的默认启用状态喵~
	pv.newAction.SetEnabled(!isManagedLolia)
	// 剪贴板导入仅在普通配置时可用喵~
	pv.clipboardImportAction.SetEnabled(!isManagedLolia)
	// 逐个恢复或禁用快速添加子动作喵~
	for _, action := range quickAddActions {
		// 喵~防御：空动作引用跳过，避免 panic喵~
		if action != nil {
			// 普通配置启用，Lolia 配置禁用喵~
			action.SetEnabled(!isManagedLolia)
		}
	}
	// 编辑与创建副本仅在普通配置且单选一条映射时启用喵~
	allowEdit := !isManagedLolia && len(pv.table.SelectedIndexes()) == 1
	// 应用编辑映射操作状态喵~
	pv.editAction.SetEnabled(allowEdit)
	// 应用创建副本操作状态喵~
	pv.copyAction.SetEnabled(allowEdit)
}

// visitors returns a list of visitor names except the given proxy.
func (pv *ProxyView) visitors(except *config.Proxy) (visitors []string) {
	if pv.model == nil {
		return
	}
	for _, item := range pv.model.items {
		if item.Proxy != except && item.IsVisitor() {
			visitors = append(visitors, item.Name)
		}
	}
	return
}

// The minimum width that can display all visible columns.
// Use the formula `window width + return value` to get the desired width.
func (pv *ProxyView) minWidthBias() int {
	cols := pv.table.Columns()
	width := 0
	for i := 0; i < cols.Len(); i++ {
		col := cols.At(i)
		if col.Visible() {
			width += col.Width()
		}
	}
	dpi := pv.DPI()
	// Reserve space for the vertical scroll bar.
	sbv := int(win.GetSystemMetricsForDpi(win.SM_CYVSCROLL, uint32(dpi)))
	return walk.IntFrom96DPI(width, dpi) + sbv - pv.SizeHint().Width
}

// Conditions for moving up/down proxy.
func movingConditions() [2]Property {
	return [2]Property{
		Bind("proxy.SelectedCount == 1 && proxy.CurrentIndex > 0"),
		Bind("proxy.SelectedCount == 1 && proxy.CurrentIndex < proxy.ItemCount - 1"),
	}
}
