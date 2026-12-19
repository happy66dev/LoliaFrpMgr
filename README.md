# LoliaFrpMgr

English | [简体中文](README_zh.md)

LoliaFrpMgr is a Windows native desktop client based on [koho/frpmgr](https://github.com/koho/frpmgr). It keeps the Go + `lxn/walk` architecture and the original frpmgr workflows for normal FRP profiles, Windows services, logs, hot reload, and auto-start, while adding Lolia FRP account, node, and tunnel management.

Lolia-specific code lives in `pkg/lolia`, `pkg/loliaimport`, and `ui/lolia*.go`. The generated Lolia profiles are plain standard frpc TOML and are validated with the original `fatedier/frp` strict configuration loader.

See [LoliaFrpMgr design](docs/lolia-frpmgr-design.md) and [upstream baselines](docs/upstreams.md) for details. For a quick development build:

```powershell
go test -tags noweb ./...
go build -tags noweb -ldflags="-H windowsgui" -o dist\LoliaFrpMgr.exe ./cmd/frpmgr
```

To embed the icon, administrator manifest, and version resources, make sure `windres` is on `PATH`, then run `$env:FRPMGR_TARGET='amd64'; go run resource.go` before building.

### Screenshots

![LoliaFrpMgr tunnel page grouped by node](docs/screenshots/lolia-tab.png)

![LoliaFrpMgr tunnel page showing locally running tunnels](docs/screenshots/lolia-local-running.png)

![LoliaFrpMgr configuration page for a Lolia-managed profile](docs/screenshots/lolia-config.png)

## Features

- **Closable GUI:** All launched configurations will run independently as background services, so you can close the GUI after finishing all settings.
- **Auto-start:** A launched configuration is registered as an auto-start service by default and starts automatically during system boot (no login required).
- **Hot reload:** Allows users to apply proxy changes to a running configuration without restarting the service and without losing proxy state.
- **Multiple configurations:** It's easy to connect to multiple nodes by creating multiple configurations.
- **Import and export configurations:** Provides the option to import configuration file from multiple sources, including local file, clipboard, and HTTP.
- **Self-destructing configuration:** A special configuration that disappears and becomes unreachable after a certain amount of time.
- **Status tracking:** You can check the proxy status directly in the table view without looking at the logs.

Visit the **[Wiki](https://github.com/koho/frpmgr/wiki)** for comprehensive guides, including:

- **[Installation Instructions](https://github.com/koho/frpmgr/wiki#how-to-install):** Install or upgrade FRP Manager on Windows.
- **[Quick Start Guide](https://github.com/koho/frpmgr/wiki/Quick-Start):** Learn how to connect to your node and setup a proxy in minutes.
- **[Configuration](https://github.com/koho/frpmgr/wiki/Configuration):** Explore configuration, proxy, visitor, and log.
- **[Examples](https://github.com/koho/frpmgr/wiki/Examples):** There are some common examples to help you learn FRP Manager.

## Building

To build FRP Manager from source, you need to install the following dependencies:

- Go
- Node v22
- [Windows SDK](https://developer.microsoft.com/en-us/windows/downloads/windows-sdk/)
- [MinGW](https://github.com/mstorsjo/llvm-mingw)
- [WiX Toolset](https://wixtoolset.org/) v3.14

Once installed, the `WindowsSdkVerBinPath` environment variable should be set to tell build script where to find the specific version of Windows SDK, e.g., `set WindowsSdkVerBinPath=C:\Program Files (x86)\Windows Kits\10\bin\10.0.26100.0\`. You should also add the `bin` directory of MinGW to the `PATH` environment variable.

You can compile the project by opening the terminal:

```shell
git clone https://github.com/koho/frpmgr
cd frpmgr
build.bat
```

The generated installation files are located in the `bin` directory.

You can also skip building the installation package and get a portable application by passing the `-p` option to the `build` command:

```shell
build.bat -p
```

In this case, you only need to install Go and MinGW.

### Debugging

If you're building the project for the first time, you need to compile resources:

```shell
go generate
```

The command does not need to be executed again unless the project's resources change.

After that, the application can be run directly:

```shell
go run ./cmd/frpmgr
```

## Sponsors

> We are really thankful for all of our users, contributors, and sponsors that has been keeping this project alive and well. We are also giving our gratitude for these company/organization for providing their service for us.

1. SignPath Foundation for providing us free code signing!
<p align=center>
	<a href="https://about.signpath.io/">
 		<img src="./docs/sponsor_signpath.png" alt="SignPath Logo" height=50 />
	</a>
</p>

## Code Signing Policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

Team roles:

- Committers and reviewers: [Members team](https://github.com/koho/frpmgr/graphs/contributors)
- Approvers: [Owners](https://github.com/koho)

Read our full [Privacy Policy](#privacy-policy).

## Privacy Policy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

FRP Manager has integrated the following services for additional functions, which can be enabled or disabled at any time in the settings:

- [api.github.com](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement) (Check for program updates)

## Donation

If this project is useful to you, consider supporting its development in one of the following ways:

- [**WeChat**](/docs/donate-wechat.jpg)
