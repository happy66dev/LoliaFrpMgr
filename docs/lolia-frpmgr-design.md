# LoliaFrpMgr 设计说明

## 目标与基线

LoliaFrpMgr 以 `koho/frpmgr`（commit `c6387cb3a3bb1d095f626eec8734e8ebe3bb475e`）的 Go + `lxn/walk` 原生 Windows 桌面架构为基线，把 `SALTWOOD/LoliaFrpClient`（commit `85bfe888f351fc3e3a86f767231162f40ff2a646`）中已核实可迁移的 Lolia 账号、节点和隧道能力接入其中。现有普通 frp 配置、代理编辑、日志、首选项、服务安装、热重载和开机自启流程保持不变。

首版提供：

- 账号令牌保存、OAuth2 设备授权、个人信息查询；
- 旧版用户 JWT 下的每日签到（Lolia 官方接口明确禁止 OAuth2 访问签到）；
- 节点列表、节点协议/状态筛选、节点详情展示；
- 隧道列表、创建和删除；
- 选择一条或多条隧道，各自同步为稳定的 frpmgr 配置，并由现有 Windows 服务层并行运行；
- 普通 frp 配置继续使用原页面、原配置模型和原运行链路。

首版不实现密码登录、自动破解人机验证、域名管理、支付或赞助节点管理，也不在程序中内置他人的 OAuth 应用身份。

## 分层

| 层 | 位置 | 职责 |
| --- | --- | --- |
| Lolia API 客户端 | `pkg/lolia/` | HTTP 传输、Bearer 鉴权、响应 envelope、错误模型、分页、OAuth2 设备授权和令牌刷新。 |
| 配置导入 | `pkg/loliaimport/` | 把 Lolia 返回的标准 frpc TOML 解码并转换为 frpmgr `config.ClientConfig`，分配稳定文件名和显示名。 |
| 原生界面 | `ui/lolia*.go` | 与 frpmgr 一致的 `walk` 标签页、`TableView`、分组框和原生对话框；网络请求不阻塞 UI 线程。 |
| 凭据存储 | `ui/lolia_session.go` | 账号令牌用 Windows DPAPI（当前用户范围）加密保存，不写入 `app.json` 或普通 frp 配置。 |
| 运行 | 原有 `ui.Conf`、`ui.ConfView`、`services` | 导入后的每条隧道成为普通 frpmgr 配置，由现有服务机制独立运行、热重载和开机自启。 |

## 账号与认证

- 手工账号令牌输入框使用密码掩码；令牌只用于 `Authorization: Bearer`，不会写入日志或错误消息。
- OAuth2 设备授权允许用户填写自己注册的 `client_id` 和 scope。设备码、轮询间隔、过期时间、`authorization_pending`、`slow_down`、`access_denied`、`expired_token`、`invalid_grant` 均由客户端处理。默认 scope 为 `user:read tunnel:read tunnel:write node:read`。
- 不硬编码 LoliaFrpClient 的 OAuth `client_id`，因为参考仓库的 LICENSE 版权行是占位符，且复用其他应用的 OAuth 身份不应被默认假定为已获授权。
- 签到入口只在令牌来源为旧版用户 JWT 时启用；若当前为 OAuth2 会话，界面显示“OAuth2 不支持签到，请使用旧版用户 JWT”，不会发送请求。若用户提供旧版用户 JWT，则调用 `POST /user/checkin`；冷却期的 400 消息作为业务提示展示，不当作网络故障。
- 会话令牌经 DPAPI 加密后保存在程序工作目录下的独立会话文件中；损坏或无法解密时安全清空并要求重新登录。

## 节点列表与创建隧道对话框

主页面是顶层“Lolia”原生 `TabPage`，与“配置、日志、首选项、关于”同层级。账号信息放在顶部 `GroupBox`，下方用原生子标签页承载“节点”和“隧道”两个只读 `TableView`。

节点表列包括：节点 ID、名称、状态、地区、支持协议、带宽（Mbps）、负载、流量倍率、是否要求实名、是否大流量节点、备注和 frps 版本。缺失字段显示 `—`，不猜测服务端默认值。节点通过 `POST /user/nodes` 分页拉取，页面保存当前节点快照供创建对话框使用。

“新建隧道”使用原生对话框：

1. 先选隧道类型（TCP、UDP、HTTP、HTTPS），再选节点。
2. 节点下拉框只提供“状态为 online 且 `supported_protocols` 明确包含当前协议”的节点；离线、未知协议或不兼容节点保留在节点表中可查看，但不可选。
3. 选中节点后展示其地区、带宽、负载、流量倍率、实名要求、备注和 frps 版本，避免只看名称误选。
4. 对话框提供“刷新节点”，刷新后按节点 ID 尽量保留原选择；若不再满足条件则清空并禁用创建。
5. 本地 IP 默认 `127.0.0.1`；本地端口必须为 1–65535。TCP/UDP 的远程端口留空表示由服务端自动分配，填写时必须为 1–65535；HTTP/HTTPS 必须填写域名，不发送远程端口。
6. 创建成功后关闭对话框、提示结果并刷新隧道列表。创建失败保留表单内容并显示服务端业务消息。

## 隧道、删除与多隧道运行

- 隧道表列包括：名称、备注、类型、状态、本地目标、远程入口、节点、带宽限制和客户端版本。缺失字段显示 `—`。
- 删除前使用与 frpmgr 一致的原生确认框，并明确提示“远端删除不可恢复，已导入的本地配置需在配置页另行删除”。批量删除逐条执行并汇总成功/失败数量，不把部分成功误报为全部成功。
- 每条选中的 Lolia 隧道单独生成一个 frpmgr 配置。原因是 Lolia 各隧道可能使用不同隧道凭据，强行合并到一个 frpc 配置不能保证认证正确。
- 生成配置使用 Lolia `GET /user/frpc/config?tunnel=<name>` 返回的标准 frpc TOML（Base64 解码），不把仅供 Lolia 客户端使用的 `lolia_config` 交给原版 frpc。
- 配置使用稳定文件名 `profiles/lolia-<隧道名>.conf` 和稳定元数据 `lolia_tunnel=<隧道名>`。再次同步同一条隧道时更新原配置，不重复新建；若配置正在运行，只做必要的服务重载或重启。
- 每条配置是一个普通 frpmgr profile，因此由现有 Windows 服务机制并行运行、独立启停、支持热重载和开机自启。界面不维护第二套进程状态机。
- 导入按钮为“导入并运行所选隧道”。用户也可以只导入后到“配置”页手动启动。

## 错误与边界

- HTTP 非 2xx、业务 envelope code 非 2xx、网络超时、调用者取消和响应解析失败分别返回可识别错误。
- 请求体、响应体大小和分页次数有上限；空页、重复页、`total_page` 不一致时安全停止，避免无限循环。
- 所有异步回调先检查页面是否已关闭，再回到 UI 线程更新控件；关闭页面时取消未完成请求。
- 令牌不进入日志、普通配置、错误文本或最终提交的测试夹具。
- 不在测试中访问真实 Lolia 账号或写接口；全部使用 `httptest` 本地模拟服务。

## 验证

- `pkg/lolia`：请求方法/路径/查询参数/JSON 字段、201 与字符串业务码、错误矩阵、分页、签到限制、OAuth2 状态机、配置 Base64 解码、取消和敏感信息保护。
- `pkg/loliaimport`：标准 TOML 转换、名称与元数据、重复同步、缺少 server/proxy、非法配置、配置列表重载。
- 回归：现有 `pkg/config`、`pkg/util` 等测试，`go test ./...`，以及普通 frp 配置的解析/保存回归用例。
- 冒烟：构建 Windows GUI 可执行文件并启动到主窗口；无真实账号时验证未登录界面、可访问的 Lolia 标签页和原有四个页面。
