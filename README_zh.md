# LoliaFrpMgr

[English](README.md) | 简体中文

LoliaFrpMgr 是基于 [koho/frpmgr](https://github.com/koho/frpmgr) 的 Windows 原生桌面客户端，沿用其 Go + `lxn/walk` 架构、普通 frp 配置编辑、Windows 服务运行、日志、热重载和开机自启能力，并加入 Lolia FRP 的账号、节点与隧道管理。

项目以 `frpmgr` 为基础扩展，不替换普通 frp 的配置模型或运行链路。Lolia 专属代码主要位于 `pkg/lolia`、`pkg/loliaimport` 和 `ui/lolia*.go`。

## Lolia 功能

- **左侧导航：** 用“用户信息”“节点信息”“隧道”三个原生标签切换账号、节点和隧道面板，右侧只显示当前内容。
- **账号与个人信息：** 支持手工保存旧版用户 JWT 或 OAuth2 访问令牌、使用自己注册的 OAuth2 公共客户端进行设备授权（提示框可复制授权链接与用户代码），并查询用户信息、流量与隧道额度。
- **每日签到：** 在旧版用户 JWT 会话下调用 Lolia 签到接口；OAuth2 会话按官方限制禁用签到并给出说明。
- **节点信息：** 以原生表格展示节点状态、地区、支持协议、带宽、负载、倍率、实名要求、备注和版本；“状态”列用 √/× 文字徽标标识在线与离线（在线含已认证），在线为绿色文字、离线为红色文字且不设背景色；支持搜索、点击列头排序、拖动列头调整列顺序，以及“在线”“无需实名”“大流量”“区域”和“协议”筛选（HTTP/HTTPS 合并为一项，任一协议满足即匹配）。
- **创建、编辑与删除隧道：** 新建对话框按协议只列出在线且兼容的节点；编辑对话框可修改本地 IP、本地端口、自定义域名和备注（类型、节点和远程端口由 Lolia API 限制，不能修改）；删除前有不可恢复确认，并汇总部分成功/失败结果。
- **多隧道运行：** 在“隧道”页选中同一节点的一条或多条隧道后点击“启动所选”，即可合并为一个包含多个 `[[proxies]]` 的配置，由同一个原版 frpc 服务运行；不同节点分别生成配置并并行运行。点击“停止所选”只停止所选隧道对应的映射：同一节点还有其它启用映射时只禁用所选代理并热重载，其他隧道继续运行；只有所选正好是该节点全部启用映射时才停止该节点服务，且不会把所有映射设为禁用。
- **隧道状态、分组与筛选：** 隧道表最前面的标记列使用项目已有图标和状态文字显示五种综合状态，文字不设底色；支持按节点、状态或协议分组，分组标题可双击或按回车折叠/展开组内隧道；可按 TCP、UDP、HTTP、HTTPS 筛选，并可拖动节点表或隧道表的列头调整列顺序。
- **配置页显示与复制：** 受管 Lolia 配置的代理名称显示 Lolia 备注（空备注回退原始隧道名），底层 frpc 代理名保持不变；配置页服务器地址旁的复制图标和地址文本都可复制，复制前先清空剪贴板并回读校验，只有确认写入成功才显示“已复制”，失败时显示错误反馈。
- **Lolia 受管配置保护：** Lolia 隧道页生成的配置在配置页可用于删除/禁用映射、上下移（仅展示顺序）、删除配置和启停服务；其他针对该配置的原版 frp 编辑入口（编辑/复制配置、分享链接、属性、添加/快速添加/编辑/复制映射、剪贴板导入）均禁用。导出所有配置时会跳过 Lolia 受管配置；隧道页的“本机正在跑”按当前映射是否存在且启用判定。
- **原版 frpc 兼容：** 生成的 Lolia 配置是纯标准 frpc TOML，不含 frpmgr 私有字段，并通过 `fatedier/frp` 原版严格模式加载与校验测试。

详细设计见 [LoliaFrpMgr 设计说明](docs/lolia-frpmgr-design.md)，上游来源见 [上游基线](docs/upstreams.md)。

### 界面预览

![LoliaFrpMgr 隧道页：按节点分组查看隧道与状态](docs/screenshots/lolia-tab.png)

![LoliaFrpMgr 隧道页：本机正在跑的隧道](docs/screenshots/lolia-local-running.png)

![LoliaFrpMgr 配置页：Lolia 受管配置与映射](docs/screenshots/lolia-config.png)

## Lolia 使用流程

1. 在左侧“用户信息”完成登录或保存访问令牌，再点击“刷新账号与列表”。
2. 进入“节点信息”，用搜索框、标签筛选和列头排序找到合适节点；可点击“用此节点创建隧道”，也可进入“隧道”点击“新建隧道...”。
3. 创建完成后进入“隧道”，选中刚创建的隧道（可按住 Ctrl 或 Shift 多选），点击“启动所选”即可启动。不同节点会分别生成配置，之后可在“配置”页查看运行状态；点击“停止所选”只停止所选隧道的映射，不影响同一节点下其他隧道；如果所选正好是该节点全部启用映射，则停止该节点服务，让这些隧道全部离线。
4. 要修改已有隧道，选中一条后点击“编辑所选...”，可修改本地 IP、本地端口、自定义域名和备注；类型、节点和远程端口不能修改。修改后若该节点的本地服务已启动，请重新选中该隧道并点击“启动所选”同步并启动。

## Lolia 开发与验证

```powershell
go test -tags noweb ./...
go build -tags noweb -ldflags="-H windowsgui" -o dist\LoliaFrpMgr.exe ./cmd/frpmgr
```

若需要嵌入图标、管理员清单和版本资源，请先确保 `windres` 在 `PATH` 中，再执行 `$env:FRPMGR_TARGET='amd64'; go run resource.go`。

`noweb` 标签跳过 frp 内嵌 Web 仪表盘资源，不影响 frpmgr 普通配置或 Lolia 管理功能。若需要包含上游 frp Web 资源或构建安装包，可继续使用上游 `build.bat` 流程。

## 特征

- **界面可退出：**&#8203;所有已启动的配置都将作为后台服务独立运行，因此您可以在完成所有设置后关闭界面。
- **开机自启：**&#8203;已启动的配置默认注册为自动启动服务，并在系统启动时自动启动（无需登录）。
- **热重载：**&#8203;允许用户将代理更改应用于正在运行的配置，而无需重启服务，也不会丢失代理状态。
- **多配置文件管理：**&#8203;通过创建多个配置，可以轻松连接到多个节点。
- **导入和导出配置：**&#8203;提供从多个来源导入配置文件的选项，包括本地文件、剪贴板和 HTTP。
- **自毁配置：**&#8203;一种特殊配置，会在指定的时间后删除并无法访问。
- **状态跟踪：**&#8203;您可以直接在表格视图中查看代理状态，而无需查看日志。

访问 **[Wiki](https://github.com/koho/frpmgr/wiki)** 获取完整指南，包括：

- **[安装说明](https://github.com/koho/frpmgr/wiki#how-to-install)：**&#8203;在 Windows 上安装或升级 FRP 管理器。
- **[快速入门指南](https://github.com/koho/frpmgr/wiki/Quick-Start)：**&#8203;了解如何在几分钟内连接到您的节点并设置代理。
- **[配置](https://github.com/koho/frpmgr/wiki/Configuration)：**&#8203;探索配置、代理、访问者和日志。
- **[示例](https://github.com/koho/frpmgr/wiki/Examples)：**&#8203;这里有一些常见的示例可以帮助您学习 FRP 管理器。

## 构建

要从源代码构建 FRP 管理器，您需要安装以下依赖项：

- Go
- Node v22
- [Windows SDK](https://developer.microsoft.com/en-us/windows/downloads/windows-sdk/)
- [MinGW](https://github.com/mstorsjo/llvm-mingw)
- [WiX Toolset](https://wixtoolset.org/) v3.14

安装完成后，您需要设置 `WindowsSdkVerBinPath` 环境变量，以指示构建脚本在哪里找到特定版本的 Windows SDK，例如 `set WindowsSdkVerBinPath=C:\Program Files (x86)\Windows Kits\10\bin\10.0.26100.0\`。您还需要将 MinGW 的 `bin` 目录添加到 `PATH` 环境变量中。

您可以通过打开终端来编译项目：

```shell
git clone https://github.com/koho/frpmgr
cd frpmgr
build.bat
```

生成的安装文件位于 `bin` 目录。

如果您想跳过构建安装包，可以在 `build` 命令中添加 `-p` 选项来获得一个便携软件：

```shell
build.bat -p
```

在这种情况下，您只需安装 Go 和 MinGW 即可。

### 调试

如果您是首次构建项目，则需要编译资源：

```shell
go generate
```

除非项目资源发生变化，否则无需再次执行该命令。

之后，即可直接运行该应用程序：

```shell
go run ./cmd/frpmgr
```

## 赞助商

> 我们非常感谢所有为项目发展而努力的用户、贡献者和赞助者。同时也感谢这些公司/组织为我们提供服务。

1. SignPath Foundation 为我们提供免费的代码签名！
<p align=center>
	<a href="https://about.signpath.io/">
 		<img src="./docs/sponsor_signpath.png" alt="SignPath Logo" height=50 />
	</a>
</p>

## 代码签名政策

免费代码签名由 [SignPath.io](https://about.signpath.io/) 提供，证书由 [SignPath Foundation](https://signpath.org/) 提供。

团队角色：

- 提交者和审阅者：[团队成员](https://github.com/koho/frpmgr/graphs/contributors)
- 审批者：[所有者](https://github.com/koho)

请阅读我们的完整[隐私政策](#隐私政策)。

## 隐私政策

除非得到用户、安装或操作人员的许可，否则该程序不会将任何信息传输到其他联网系统。

FRP 管理器集成了以下服务以实现附加功能，您可以随时在设置中启用或禁用这些服务：

- [api.github.com](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)（检查程序更新）

## 捐助

如果本项目对您有帮助，请考虑通过以下方式支持其开发：

- [**微信**](/docs/donate-wechat.jpg)
