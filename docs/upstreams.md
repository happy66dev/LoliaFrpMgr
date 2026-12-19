# 上游来源与基线

LoliaFrpMgr 的开发基线如下。上游源码保留各自原有历史与许可证；本项目未把上游 `.git` 目录复制进本仓库。

| 上游 | 地址 | 本次核对提交 | 用途 |
| --- | --- | --- | --- |
| koho/frpmgr | <https://github.com/koho/frpmgr> | `c6387cb3a3bb1d095f626eec8734e8ebe3bb475e` | Go + `lxn/walk` 桌面架构、普通 frp 配置模型、Windows 服务、日志、热重载与安装脚本 |
| SALTWOOD/LoliaFrpClient | <https://github.com/SALTWOOD/LoliaFrpClient> | `85bfe888f351fc3e3a86f767231162f40ff2a646` | Lolia 接口字段、OAuth2 设备授权流程、签到限制与界面交互参考 |

本次拉取的参考源码位于工作区同级目录：

- `D:\Users\Administrator\Desktop\Java项目\LoliaFrpClient-reference\`
- `D:\Users\Administrator\Desktop\Java项目\LoliaFrpMgr\`（基于 frpmgr 的本地 Git 仓库，`upstream` remote 指向 koho/frpmgr）

## 迁移边界

- LoliaFrpClient 的 `ApiOptions.BaseUrl` 默认值是 `https://api.lolia.link/api/v1`，普通 API 使用 `{code,msg,data}` envelope；OAuth2 设备码和令牌端点不使用 envelope，并使用表单编码。
- LoliaFrpClient 的签到实现调用 `POST /user/checkin`。接口明确要求旧版用户 JWT，OAuth2 访问令牌调用会返回 403；本项目的 Go 客户端在本地预先区分令牌来源并禁用 OAuth2 签到。
- LoliaFrpClient 桌面端的 `-t id:token` 启动方式依赖其定制 frpc；本项目不使用该启动参数，也不复用其 OAuth 公共 `client_id`。Lolia 隧道改用官方 `/user/frpc/config` 返回的标准 frpc TOML，并交给 frpmgr 原有的 fatedier/frp v0.72.1 运行链。
- LoliaFrpClient 仓库的 LICENSE 文本是 MIT 模板，版权行仍为占位符。本项目只参考其公开接口行为与数据模型，未复制其 C# 源码，也不默认复用其 OAuth 应用身份。
