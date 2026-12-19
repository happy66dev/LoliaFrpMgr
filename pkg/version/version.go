package version

import (
	"github.com/fatedier/frp/pkg/util/version"
)

var (
	Number = "1.28.0"
	// LoliaVersion 是本项目在 frpmgr 基底版本上维护的自有版本号喵~
	LoliaVersion = "0.1.0"
	// FRPVersion is the version of FRP used by this program
	FRPVersion = version.Full()
	// BuildDate is the day that this program was built
	BuildDate = ""
)

// FullNumber 返回供界面和 Release tag 使用的完整版本号（frpmgr 基底版本 + Lolia 自有版本号）喵~
func FullNumber() string {
	// 使用 -lolia. 分隔基底版本与自有版本号，与 Release tag 的 v 前缀对应喵~
	return Number + "-lolia." + LoliaVersion
}
