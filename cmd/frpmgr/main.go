package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"

	"github.com/koho/frpmgr/i18n"
	"github.com/koho/frpmgr/pkg/version"
	"github.com/koho/frpmgr/services"
	"github.com/koho/frpmgr/ui"
)

func fatal(v ...interface{}) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(fmt.Sprint(v...)), windows.StringToUTF16Ptr(ui.AppLocalName), windows.MB_ICONERROR)
	os.Exit(1)
}

func info(title string, format string, v ...interface{}) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(i18n.Sprintf(format, v...)), windows.StringToUTF16Ptr(title), windows.MB_ICONINFORMATION)
}

var (
	confPath    string
	showVersion bool
	showHelp    bool
	// elevatedRelaunch 标记当前进程是否由权限提升请求重新启动喵~
	elevatedRelaunch bool
	flagOutput       strings.Builder
)

func init() {
	flag.StringVar(&confPath, "c", "", "The path to config `file` (Service-only).")
	flag.BoolVar(&showVersion, "v", false, "Display version information.")
	flag.BoolVar(&showHelp, "h", false, "Show help information.")
	// 内部参数：权限提升后的进程不再重复请求 UAC，避免无限重试喵~
	flag.BoolVar(&elevatedRelaunch, "elevated", false, "Internal: process was relaunched after elevation.")
	flag.CommandLine.SetOutput(&flagOutput)
	flag.Parse()
}

func main() {
	if showHelp {
		flag.Usage()
		info(ui.AppLocalName, flagOutput.String())
		return
	}
	if showVersion {
		info(ui.AppLocalName, strings.Join([]string{
			i18n.Sprintf("Version: %s", version.FullNumber()),
			i18n.Sprintf("FRP version: %s", version.FRPVersion),
			i18n.Sprintf("Built on: %s", version.BuildDate),
		}, "\n"))
		return
	}
	inService, err := svc.IsWindowsService()
	if err != nil {
		fatal(err)
	}
	if inService {
		if confPath == "" {
			os.Exit(1)
			return
		}
		if err = services.Run(confPath); err != nil {
			fatal(err)
		}
	} else {
		// 喵~防御：服务管理需要管理员权限，进入界面前先确认能连接 Windows 服务管理器喵~
		if err = ensureServiceManagerAccess(); err != nil {
			// 喵~防御：只有权限不足且尚未提升过时才请求 UAC 提升喵~
			if !elevatedRelaunch && errors.Is(err, windows.ERROR_ACCESS_DENIED) {
				// 用 runas 重新启动自身，并把 -elevated 作为防循环标记喵~
				if relaunchErr := relaunchAsAdministrator(); relaunchErr != nil {
					// 显示明确的权限提示并结束当前非管理员进程喵~
					fatal(fmt.Errorf("需要管理员权限才能管理 Windows 服务，请以管理员身份运行 %s：%w", ui.AppName, relaunchErr))
				}
				// 喵~防御：提升请求已发出，当前非管理员进程立即退出，避免重复创建窗口喵~
				return
			}
			// 喵~防御：已提升仍无法连接 SCM 时显示具体错误并退出，避免无限重试喵~
			fatal(fmt.Errorf("无法连接 Windows 服务管理器：%w", err))
		}
		h, err := checkSingleton()
		defer windows.CloseHandle(h)
		if errors.Is(err, syscall.ERROR_ALREADY_EXISTS) {
			showMainWindow()
			return
		}
		if err = ui.RunUI(); err != nil {
			fatal(err)
		}
	}
}

// ensureServiceManagerAccess 用与服务层相同的访问掩码测试 Windows 服务管理器连接喵~
func ensureServiceManagerAccess() error {
	// 尝试以完整访问权限连接 SCM，确认后续可以管理 Windows 服务喵~
	handle, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_ALL_ACCESS)
	// 喵~防御：连接失败时返回原始错误，供调用方判断是否缺少管理员权限喵~
	if err != nil {
		// 返回 SCM 连接错误喵~
		return err
	}
	// 释放临时 SCM 句柄，避免资源泄漏喵~
	_ = windows.CloseServiceHandle(handle)
	// 返回成功喵~
	return nil
}

// relaunchAsAdministrator 通过 Windows UAC 以管理员身份重新启动当前程序喵~
func relaunchAsAdministrator() error {
	// 获取当前可执行文件路径，确保重新启动同一个程序喵~
	exePath, err := os.Executable()
	// 喵~防御：取不到自身路径时不能猜测启动目标喵~
	if err != nil {
		// 返回路径错误喵~
		return err
	}
	// 获取当前工作目录，保证新进程继续读取同一份会话和配置喵~
	workDir, err := os.Getwd()
	// 喵~防御：取不到工作目录时仍允许启动，但需要使用 nil 目录指针喵~
	if err != nil {
		// 清空目录让 ShellExecute 使用默认工作目录喵~
		workDir = ""
	}
	// 转换 runas 动词为 UTF-16，触发 UAC 提升喵~
	runAsVerb, err := windows.UTF16PtrFromString("runas")
	// 喵~防御：转换失败时返回错误喵~
	if err != nil {
		// 返回转换错误喵~
		return err
	}
	// 转换可执行文件路径为 UTF-16 喵~
	exePathPtr, err := windows.UTF16PtrFromString(exePath)
	// 喵~防御：转换失败时返回错误喵~
	if err != nil {
		// 返回转换错误喵~
		return err
	}
	// 传入防循环标记，让提升后的进程知道已经尝试过提升喵~
	argsPtr, err := windows.UTF16PtrFromString("-elevated")
	// 喵~防御：转换失败时返回错误喵~
	if err != nil {
		// 返回转换错误喵~
		return err
	}
	// 准备可选的工作目录指针喵~
	var workDirPtr *uint16
	// 只有工作目录非空时才转换，空目录使用 nil 喵~
	if workDir != "" {
		// 转换工作目录为 UTF-16 喵~
		workDirPtr, err = windows.UTF16PtrFromString(workDir)
		// 喵~防御：转换失败时返回错误喵~
		if err != nil {
			// 返回转换错误喵~
			return err
		}
	}
	// 用 ShellExecute 的 runas 动词重新启动自身并显示普通窗口喵~
	return windows.ShellExecute(0, runAsVerb, exePathPtr, argsPtr, workDirPtr, windows.SW_SHOWNORMAL)
}
