// 本文件验证 Lolia 标准 frpc 配置到 frpmgr 配置的转换与边界行为喵~
package loliaimport

import (
	// os 用于读取写出的标准 TOML 内容并检查是否含私有字段喵~
	"os"
	// path/filepath 用于构造跨平台临时配置文件路径喵~
	"path/filepath"
	// regexp 用于检查摘要文件名是否满足安全格式喵~
	"regexp"
	// strings 用于构造测试输入和检查错误文本喵~
	"strings"
	// testing 提供 Go 单元测试框架喵~
	"testing"

	// frpconfig 使用原版 frp 配置加载器验证合并后的多代理配置喵~
	frpconfig "github.com/fatedier/frp/pkg/config"
	// validation 使用原版 frp 校验逻辑确认配置可被原版 frpc 接受喵~
	"github.com/fatedier/frp/pkg/config/v1/validation"

	// 引用 frpmgr 配置包以验证保存后可由原加载器重新读取喵~
	"github.com/koho/frpmgr/pkg/config"
)

// sampleStandardTOML 是 Lolia 配置接口可能返回的标准 frpc TOML 测试样例喵~
const sampleStandardTOML = `serverAddr = "node.example.com"
serverPort = 7000
auth.method = "token"
auth.token = "tunnel-token-for-test"

[[proxies]]
name = "0123456789abcdef0123456789abcdef"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 2222
`

// TestBuildProfileMapsAndRoundTrips 验证字段映射、来源元数据及保存后重载喵~
func TestBuildProfileMapsAndRoundTrips(t *testing.T) {
	// 使用稳定隧道名模拟真实 Lolia 的 32 位十六进制名称喵~
	const tunnelName = "0123456789abcdef0123456789abcdef"
	// 构造配置并覆盖正常导入路径喵~
	profile, err := BuildProfile(sampleStandardTOML, tunnelName, "Lolia · 测试 SSH")
	// 喵~防御：正常输入不应返回错误喵~
	if err != nil {
		// 直接报告解析失败原因喵~
		t.Fatalf("BuildProfile 返回错误：%v", err)
	}
	// 核对配置展示名使用传入值喵~
	if profile.Name() != "Lolia · 测试 SSH" {
		// 展示名错误会导致配置列表难以识别喵~
		t.Fatalf("Name = %q，期望 %q", profile.Name(), "Lolia · 测试 SSH")
	}
	// 核对服务器地址来自标准 frpc 配置喵~
	if profile.ServerAddress != "node.example.com" {
		// 地址映射错误会让隧道无法连接喵~
		t.Fatalf("ServerAddress = %q", profile.ServerAddress)
	}
	// 核对服务器端口来自标准 frpc 配置喵~
	if profile.ServerPort != 7000 {
		// 端口映射错误会让隧道无法连接喵~
		t.Fatalf("ServerPort = %d", profile.ServerPort)
	}
	// 核对认证令牌保留在配置模型中供 frpmgr 启动使用喵~
	if profile.Token != "tunnel-token-for-test" {
		// 令牌丢失会导致服务认证失败喵~
		t.Fatalf("Token 未被正确保留")
	}
	// 核对 Lolia 标准配置中的代理被完整带入喵~
	if len(profile.Proxies) != 1 {
		// 代理数量不符说明转换丢失了数据喵~
		t.Fatalf("Proxies 数量 = %d，期望 1", len(profile.Proxies))
	}
	// 检查代理名称和本地目标喵~
	proxy := profile.Proxies[0]
	if proxy.Name != tunnelName || proxy.LocalIP != "127.0.0.1" || proxy.LocalPort != "22" || proxy.RemotePort != "2222" {
		// 打印脱敏后的字段值，不输出认证令牌喵~
		t.Fatalf("代理映射不符合预期：name=%q local=%q:%q remote=%q", proxy.Name, proxy.LocalIP, proxy.LocalPort, proxy.RemotePort)
	}
	// 核对来源元数据已写入，供重复同步识别喵~
	if profile.Metas[TunnelMetadataKey] != tunnelName {
		// 元数据缺失会导致重复导入创建重复配置喵~
		t.Fatalf("来源元数据 = %q", profile.Metas[TunnelMetadataKey])
	}
	// 核对长驻服务不会因首次连接失败而立即退出喵~
	if profile.LoginFailExit {
		// 此处必须为 false 才能复用 frpmgr 的自动重试行为喵~
		t.Fatalf("LoginFailExit 应为 false")
	}
	// 核对自动删除策略已清空，避免长期配置被误删喵~
	if profile.AutoDelete.DeleteMethod != "" {
		// 非空删除策略会危害持久配置喵~
		t.Fatalf("AutoDelete 应为空，实际为 %q", profile.AutoDelete.DeleteMethod)
	}
	// 核对新配置使用现代 TOML 而非旧 INI 格式喵~
	if profile.LegacyFormat {
		// 新导入配置不应强制旧格式喵~
		t.Fatalf("LegacyFormat 应为 false")
	}
	// 写入临时目录，验证 frpmgr 原加载器可重新读取喵~
	profilePath := filepath.Join(t.TempDir(), "lolia-roundtrip.conf")
	// 喵~防御：保存失败应立刻让测试失败喵~
	if err := profile.Save(profilePath); err != nil {
		// 报告保存错误喵~
		t.Fatalf("保存配置失败：%v", err)
	}
	// 使用普通 frpmgr 配置加载入口重新读取喵~
	reloaded, err := config.UnmarshalClientConf(profilePath)
	// 喵~防御：保存后的配置必须能被既有加载器读取喵~
	if err != nil {
		// 报告重载错误喵~
		t.Fatalf("重新加载配置失败：%v", err)
	}
	// 核对来源元数据经过序列化仍存在喵~
	if !IsManagedProfile(reloaded, tunnelName) {
		// 元数据丢失会导致下次同步无法识别已有配置喵~
		t.Fatalf("重载后来源元数据丢失：%#v", reloaded.Metas)
	}
	// 核对展示名经过序列化仍存在喵~
	if reloaded.Name() != "Lolia · 测试 SSH" {
		// 展示名丢失会导致配置页显示文件名喵~
		t.Fatalf("重载后 Name = %q", reloaded.Name())
	}
}

// TestBuildProfileRejectsInvalidInputs 验证非法或缺失配置被安全拒绝喵~
func TestBuildProfileRejectsInvalidInputs(t *testing.T) {
	// 准备覆盖空值、损坏 TOML、缺少关键字段和重名代理的用例喵~
	testCases := []struct {
		// caseName 是便于定位失败项的用例名喵~
		caseName string
		// standardTOML 是待转换的标准 frpc 配置文本喵~
		standardTOML string
		// tunnelName 是待导入的 Lolia 隧道名喵~
		tunnelName string
	}{
		{caseName: "空隧道名", standardTOML: sampleStandardTOML, tunnelName: "   "},
		{caseName: "空配置", standardTOML: "  \n", tunnelName: "valid-tunnel"},
		{caseName: "非法 TOML", standardTOML: "serverAddr = [", tunnelName: "valid-tunnel"},
		{caseName: "缺少 serverAddr", standardTOML: "serverPort = 7000\n[[proxies]]\nname = \"p1\"\ntype = \"tcp\"\nlocalIP = \"127.0.0.1\"\nlocalPort = 22\n", tunnelName: "valid-tunnel"},
		{caseName: "缺少代理", standardTOML: "serverAddr = \"node.example.com\"\nserverPort = 7000\n", tunnelName: "valid-tunnel"},
		{caseName: "端口越界", standardTOML: "serverAddr = \"node.example.com\"\nserverPort = 70000\n[[proxies]]\nname = \"p1\"\ntype = \"tcp\"\nlocalIP = \"127.0.0.1\"\nlocalPort = 22\n", tunnelName: "valid-tunnel"},
		{caseName: "代理缺名", standardTOML: "serverAddr = \"node.example.com\"\nserverPort = 7000\n[[proxies]]\nname = \"\"\ntype = \"tcp\"\nlocalIP = \"127.0.0.1\"\nlocalPort = 22\n", tunnelName: "valid-tunnel"},
		{caseName: "代理重名", standardTOML: "serverAddr = \"node.example.com\"\nserverPort = 7000\n[[proxies]]\nname = \"same\"\ntype = \"tcp\"\nlocalIP = \"127.0.0.1\"\nlocalPort = 22\n[[proxies]]\nname = \"same\"\ntype = \"tcp\"\nlocalIP = \"127.0.0.1\"\nlocalPort = 23\n", tunnelName: "valid-tunnel"},
	}
	// 逐个执行错误路径，确保不会生成可被误用的配置喵~
	for _, testCase := range testCases {
		// 使用子测试隔离每个边界场景喵~
		t.Run(testCase.caseName, func(t *testing.T) {
			// 调用被测转换入口喵~
			profile, err := BuildProfile(testCase.standardTOML, testCase.tunnelName, "")
			// 喵~防御：非法输入必须返回错误喵~
			if err == nil {
				// 返回 nil 错误会让损坏配置进入列表，测试应失败喵~
				t.Fatalf("期望返回错误，实际 profile=%#v", profile)
			}
			// 喵~防御：错误路径不应返回半成品配置喵~
			if profile != nil {
				// 半成品可能被调用方误保存喵~
				t.Fatalf("错误路径不应返回配置，实际为 %#v", profile)
			}
		})
	}
}

// TestBuildProfileUsesFallbackDisplayName 验证未提供展示名时的稳定默认值喵~
func TestBuildProfileUsesFallbackDisplayName(t *testing.T) {
	// 传入仅含空白的展示名，模拟调用方没有备注的情况喵~
	profile, err := BuildProfile(sampleStandardTOML, "tunnel-fallback", "   ")
	// 喵~防御：合法标准配置不应因展示名为空而失败喵~
	if err != nil {
		// 报告解析错误喵~
		t.Fatalf("BuildProfile 返回错误：%v", err)
	}
	// 默认展示名应带统一前缀和隧道名喵~
	if profile.Name() != "Lolia · tunnel-fallback" {
		// 名称不稳定会导致配置列表难以识别喵~
		t.Fatalf("Name = %q", profile.Name())
	}
	// 核对空备注时 DisplayName 也返回同样格式喵~
	if got := DisplayName(" tunnel-fallback ", "  "); got != "Lolia · tunnel-fallback" {
		// 展示名辅助函数与导入结果必须一致喵~
		t.Fatalf("DisplayName = %q", got)
	}
	// 核对有备注时优先使用备注喵~
	if got := DisplayName("tunnel-name", " SSH 入口 "); got != "Lolia · SSH 入口" {
		// 备注应去除两侧空白后展示喵~
		t.Fatalf("DisplayName = %q", got)
	}
}

// secondStandardTOML 是同一 Lolia 节点下另一条 UDP 隧道的标准 frpc 配置喵~
const secondStandardTOML = `serverAddr = "node.example.com"
serverPort = 7000
auth.method = "token"
auth.token = "tunnel-token-for-test"

[[proxies]]
name = "fedcba9876543210fedcba9876543210"
type = "udp"
localIP = "127.0.0.1"
localPort = 53
remotePort = 5353
`

// TestBuildNodeProfileMergesSameNodeTunnels 验证同一节点的多条隧道可共用一个原版 frpc 服务喵~
func TestBuildNodeProfileMergesSameNodeTunnels(t *testing.T) {
	// 使用稳定隧道名模拟 Lolia 接口返回的两条不同隧道喵~
	const firstTunnelName = "0123456789abcdef0123456789abcdef"
	// 第二条隧道使用另一个稳定名称喵~
	const secondTunnelName = "fedcba9876543210fedcba9876543210"
	// 把两条同一节点的标准配置传给节点级导入入口喵~
	profile, err := BuildNodeProfile(12, "香港一区", []TunnelSource{
		// 第一条隧道使用 TCP 代理喵~
		{TunnelName: firstTunnelName, Remark: "SSH", StandardTOML: sampleStandardTOML},
		// 第二条隧道使用 UDP 代理喵~
		{TunnelName: secondTunnelName, Remark: "DNS", StandardTOML: secondStandardTOML},
	}, "")
	// 喵~防御：同一节点、同一认证参数的两条隧道应成功合并喵~
	if err != nil {
		// 报告导致合并失败的解析或兼容性错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 一条服务必须同时包含两个代理条目喵~
	if len(profile.Proxies) != 2 {
		// 代理数量不足说明只导入了部分隧道喵~
		t.Fatalf("Proxies 数量 = %d，期望 2", len(profile.Proxies))
	}
	// 核对第一个代理保留原隧道名和 TCP 类型喵~
	if profile.Proxies[0].Name != firstTunnelName || profile.Proxies[0].Type != "tcp" {
		// 代理身份错误会导致服务端无法匹配隧道喵~
		t.Fatalf("第一个代理不符合预期：%#v", profile.Proxies[0])
	}
	// 核对第二个代理保留原隧道名和 UDP 类型喵~
	if profile.Proxies[1].Name != secondTunnelName || profile.Proxies[1].Type != "udp" {
		// 代理身份错误会导致服务端无法匹配隧道喵~
		t.Fatalf("第二个代理不符合预期：%#v", profile.Proxies[1])
	}
	// 默认展示名应使用节点名称，方便在配置页识别喵~
	if profile.Name() != "Lolia · 香港一区" {
		// 名称不稳定会让用户难以分辨多份节点配置喵~
		t.Fatalf("Name = %q", profile.Name())
	}
	// 核对来源节点 ID 元数据已写入喵~
	if !IsManagedNodeProfile(profile, 12) {
		// 元数据缺失会破坏幂等同步喵~
		t.Fatalf("节点来源元数据缺失：%#v", profile.Metas)
	}
	// 核对两条隧道名均被记录喵~
	if profile.Metas[TunnelsMetadataKey] != firstTunnelName+","+secondTunnelName {
		// 来源列表缺失会降低可诊断性喵~
		t.Fatalf("TunnelsMetadataKey = %q", profile.Metas[TunnelsMetadataKey])
	}
	// 节点级配置不再声明单隧道来源字段，避免误导为单隧道配置喵~
	if _, exists := profile.Metas[TunnelMetadataKey]; exists {
		// 多隧道配置应只记录节点和隧道列表喵~
		t.Fatalf("多隧道配置不应写入单隧道元数据")
	}
	// 核对两条隧道的可读备注映射已写入元数据喵~
	displayNames := ManagedTunnelDisplayNames(profile)
	if displayNames[firstTunnelName] != "SSH" || displayNames[secondTunnelName] != "DNS" {
		// 备注映射缺失会让配置页只能显示服务器下发的代理名喵~
		t.Fatalf("隧道备注映射 = %#v", displayNames)
	}
	// 核对受管隧道名列表保持用户选择顺序喵~
	managedTunnelNames := ManagedTunnelNames(profile)
	if len(managedTunnelNames) != 2 || managedTunnelNames[0] != firstTunnelName || managedTunnelNames[1] != secondTunnelName {
		// 顺序错误会让配置页和状态徽标对应错隧道喵~
		t.Fatalf("ManagedTunnelNames = %#v", managedTunnelNames)
	}
	// 生成稳定的节点级配置文件名喵~
	fileName, err := NodeProfileFileName(12)
	// 喵~防御：合法节点 ID 应能生成文件名喵~
	if err != nil {
		// 报告文件名生成错误喵~
		t.Fatalf("NodeProfileFileName 返回错误：%v", err)
	}
	// 核对文件名符合稳定映射约定喵~
	if fileName != "lolia-node-12.conf" {
		// 文件名变化会破坏重复同步的幂等性喵~
		t.Fatalf("NodeProfileFileName = %q", fileName)
	}
	// 把合并结果保存到临时配置文件，供原版 frp 加载器验证喵~
	profilePath := filepath.Join(t.TempDir(), fileName)
	// 喵~防御：保存失败应让测试失败，避免验证未落盘的配置喵~
	if err := profile.Save(profilePath); err != nil {
		// 报告保存错误喵~
		t.Fatalf("保存合并配置失败：%v", err)
	}
	// 使用原版 frp 的非严格加载路径读取配置，复现 frpmgr 服务启动时的校验喵~
	common, proxies, visitors, legacyFormat, err := frpconfig.LoadClientConfig(profilePath, false)
	// 喵~防御：原版 frp 必须能够读取这份合并配置喵~
	if err != nil {
		// 报告 frp 加载错误喵~
		t.Fatalf("原版 frp 加载合并配置失败：%v", err)
	}
	// 新配置不应回退成旧 INI 格式喵~
	if legacyFormat {
		// 旧格式与多代理 TOML 目标不符喵~
		t.Fatalf("合并配置不应被识别为旧格式")
	}
	// 核对原版 frp 加载后仍得到两个代理喵~
	if len(proxies) != 2 {
		// 代理数量丢失说明序列化或解析不兼容喵~
		t.Fatalf("原版 frp 加载代理数量 = %d，期望 2", len(proxies))
	}
	// 使用原版 frp 的配置校验器检查服务器、认证与代理字段喵~
	if _, validateErr := validation.ValidateAllClientConfig(common, proxies, visitors, nil); validateErr != nil {
		// 报告校验错误喵~
		t.Fatalf("原版 frp 校验合并配置失败：%v", validateErr)
	}
	// 为纯标准输出设置原版 frpc 支持的日志文件路径喵~
	profile.LogFile = filepath.Join(t.TempDir(), "lolia-node-12.log")
	// 为纯标准输出设置 frpmgr 服务状态存储路径喵~
	profile.Store.Path = filepath.Join(t.TempDir(), "lolia-node-12-store.json")
	// 生成不含 frpmgr 私有字段的标准 frpc 文件喵~
	standardPath := filepath.Join(t.TempDir(), fileName)
	// 喵~防御：写出纯标准 TOML 失败应让测试失败喵~
	if err := WriteStandardTOML(profile, standardPath); err != nil {
		// 报告写出错误喵~
		t.Fatalf("WriteStandardTOML 返回错误：%v", err)
	}
	// 使用原版 frpc 默认的严格配置模式加载，验证无自定义字段喵~
	strictCommon, strictProxies, strictVisitors, _, strictErr := frpconfig.LoadClientConfig(standardPath, true)
	// 喵~防御：原版 frpc 严格模式必须能读取生成的配置喵~
	if strictErr != nil {
		// 报告严格模式错误喵~
		t.Fatalf("原版 frpc 严格模式加载失败：%v", strictErr)
	}
	// 核对严格模式仍得到两个代理喵~
	if len(strictProxies) != 2 {
		// 代理丢失说明标准输出不完整喵~
		t.Fatalf("严格模式加载代理数量 = %d，期望 2", len(strictProxies))
	}
	// 使用原版 frp 校验严格模式加载出的配置喵~
	if _, strictValidateErr := validation.ValidateAllClientConfig(strictCommon, strictProxies, strictVisitors, nil); strictValidateErr != nil {
		// 报告严格模式校验错误喵~
		t.Fatalf("原版 frpc 严格模式校验失败：%v", strictValidateErr)
	}
	// 读取写出的标准文件内容以检查没有私有块喵~
	standardContent, readErr := os.ReadFile(standardPath)
	// 喵~防御：写出的文件必须可读喵~
	if readErr != nil {
		// 报告读取错误喵~
		t.Fatalf("读取标准配置失败：%v", readErr)
	}
	// 喵~防御：frpmgr 私有块会让原版 frpc 严格模式拒绝配置喵~
	if strings.Contains(string(standardContent), "[frpmgr]") {
		// 输出内容含私有块，应修复写出逻辑喵~
		t.Fatalf("标准 frpc 配置不应包含 [frpmgr] 私有块")
	}
	// 核对管理注释头仍存在，便于 frpmgr 下次加载恢复展示名喵~
	if !strings.Contains(string(standardContent), managedHeaderMarker) {
		// 管理头丢失会降低配置页可读性喵~
		t.Fatalf("标准配置缺少 LoliaFrpMgr 管理注释头")
	}
	// 用 frpmgr 普通加载器读取同一份纯标准配置喵~
	reloadedProfile, reloadErr := config.UnmarshalClientConf(standardPath)
	// 喵~防御：frpmgr 也必须能读取纯标准配置喵~
	if reloadErr != nil {
		// 报告 frpmgr 加载错误喵~
		t.Fatalf("frpmgr 加载标准配置失败：%v", reloadErr)
	}
	// 从注释头恢复展示名和来源元数据喵~
	if !ApplyManagedMetadata(reloadedProfile, standardPath) {
		// 元数据恢复失败会让重复同步无法识别该配置喵~
		t.Fatalf("ApplyManagedMetadata 未识别管理头")
	}
	// 核对展示名通过注释头恢复喵~
	if reloadedProfile.Name() != "Lolia · 香港一区" {
		// 展示名未恢复说明注释头字段有误喵~
		t.Fatalf("恢复后的 Name = %q", reloadedProfile.Name())
	}
	// 核对节点来源元数据通过注释头恢复喵~
	if !IsManagedNodeProfile(reloadedProfile, 12) {
		// 节点来源未恢复会破坏幂等同步喵~
		t.Fatalf("恢复后的节点元数据缺失：%#v", reloadedProfile.Metas)
	}
	// 核对可读备注映射也能从注释头恢复喵~
	reloadedDisplayNames := ManagedTunnelDisplayNames(reloadedProfile)
	if reloadedDisplayNames[firstTunnelName] != "SSH" || reloadedDisplayNames[secondTunnelName] != "DNS" {
		// 备注映射未恢复会让重载后的配置页又显示原始代理名喵~
		t.Fatalf("恢复后的隧道备注映射 = %#v", reloadedDisplayNames)
	}
}

// TestBuildNodeProfileRejectsIncompatibleTunnels 验证连接参数或代理名冲突时拒绝合并喵~
func TestBuildNodeProfileRejectsIncompatibleTunnels(t *testing.T) {
	// 先构造一个与样例同节点、同认证参数的正常来源喵~
	validSource := TunnelSource{TunnelName: "first-tunnel", StandardTOML: sampleStandardTOML}
	// 构造认证令牌不同的标准配置，模拟被误选的其他节点或账号喵~
	differentTokenTOML := strings.Replace(sampleStandardTOML, "tunnel-token-for-test", "other-node-token", 1)
	// 构造服务器端口不同的标准配置喵~
	differentPortTOML := strings.Replace(sampleStandardTOML, "serverPort = 7000", "serverPort = 7001", 1)
	// 构造与首条代理重名的第二条配置喵~
	duplicateProxyTOML := strings.Replace(secondStandardTOML, "fedcba9876543210fedcba9876543210", "0123456789abcdef0123456789abcdef", 1)
	// 构造带 start 白名单的标准配置，字段必须位于 [[proxies]] 之前才是顶层配置喵~
	startWhitelistTOML := strings.Replace(sampleStandardTOML, "[[proxies]]", "start = [\"0123456789abcdef0123456789abcdef\"]\n\n[[proxies]]", 1)
	// 准备覆盖各类不兼容或非法输入喵~
	testCases := []struct {
		// caseName 是便于定位失败项的用例名喵~
		caseName string
		// nodeID 是待导入的节点 ID 喵~
		nodeID int
		// tunnels 是待合并的隧道来源喵~
		tunnels []TunnelSource
	}{
		{caseName: "节点 ID 为零", nodeID: 0, tunnels: []TunnelSource{validSource}},
		{caseName: "没有隧道", nodeID: 12, tunnels: nil},
		{caseName: "空隧道名", nodeID: 12, tunnels: []TunnelSource{{TunnelName: "   ", StandardTOML: sampleStandardTOML}}},
		{caseName: "重复选择隧道", nodeID: 12, tunnels: []TunnelSource{validSource, validSource}},
		{caseName: "空标准配置", nodeID: 12, tunnels: []TunnelSource{{TunnelName: "first-tunnel", StandardTOML: "  "}}},
		{caseName: "认证令牌不一致", nodeID: 12, tunnels: []TunnelSource{validSource, {TunnelName: "second-tunnel", StandardTOML: differentTokenTOML}}},
		{caseName: "服务器端口不一致", nodeID: 12, tunnels: []TunnelSource{validSource, {TunnelName: "second-tunnel", StandardTOML: differentPortTOML}}},
		{caseName: "跨配置代理重名", nodeID: 12, tunnels: []TunnelSource{validSource, {TunnelName: "second-tunnel", StandardTOML: duplicateProxyTOML}}},
		{caseName: "带 start 白名单", nodeID: 12, tunnels: []TunnelSource{{TunnelName: "first-tunnel", StandardTOML: startWhitelistTOML}}},
	}
	// 逐个检查不安全组合必须被拒绝喵~
	for _, testCase := range testCases {
		// 使用子测试隔离边界场景喵~
		t.Run(testCase.caseName, func(t *testing.T) {
			// 调用节点级合并入口喵~
			profile, err := BuildNodeProfile(testCase.nodeID, "测试节点", testCase.tunnels, "")
			// 喵~防御：不兼容配置不能被合并成一条服务喵~
			if err == nil {
				// 成功返回会让用户误以为不同节点或冲突代理可以共用服务喵~
				t.Fatalf("期望返回错误，实际 profile=%#v", profile)
			}
			// 喵~防御：失败时不应返回半成品配置喵~
			if profile != nil {
				// 半成品可能被调用方误保存喵~
				t.Fatalf("错误路径不应返回配置")
			}
		})
	}
	// 核对无效节点 ID 也无法生成文件名喵~
	for _, invalidNodeID := range []int{0, -1} {
		// 调用文件名生成函数喵~
		fileName, err := NodeProfileFileName(invalidNodeID)
		// 喵~防御：无效节点 ID 不应映射到共享文件名喵~
		if err == nil || fileName != "" {
			// 返回结果不符合安全约定喵~
			t.Fatalf("NodeProfileFileName(%d) = %q，错误=%v", invalidNodeID, fileName, err)
		}
	}
	// 核对节点展示名在缺少名称时使用 ID 回退喵~
	if got := NodeDisplayName(12, "  "); got != "Lolia · 节点 12" {
		// 展示名回退规则应保持稳定喵~
		t.Fatalf("NodeDisplayName = %q", got)
	}
}

// TestProfileFileNameSafety 验证文件名安全、稳定且无路径注入喵~
func TestProfileFileNameSafety(t *testing.T) {
	// 安全的小写名称应直接映射到可读文件名喵~
	safeName, err := ProfileFileName("abc_123-x")
	// 喵~防御：安全名称不应返回错误喵~
	if err != nil {
		// 报告文件名生成错误喵~
		t.Fatalf("ProfileFileName 返回错误：%v", err)
	}
	// 核对安全名称的文件名格式喵~
	if safeName != "lolia-abc_123-x.conf" {
		// 格式变化会破坏文档和重复同步约定喵~
		t.Fatalf("安全文件名 = %q", safeName)
	}
	// 准备包含路径穿越、斜杠、大小写混合和超长名称的危险输入喵~
	dangerousNames := []string{"../../evil.conf", `..\..\evil`, "ABC", strings.Repeat("a", 65), "name with spaces", "隧道名"}
	// 摘要文件名格式用于确认危险输入不会直接进入路径喵~
	digestPattern := regexp.MustCompile(`^lolia-[0-9a-f]{32}\.conf$`)
	// 逐个检查危险输入都被映射为安全摘要名喵~
	for _, dangerousName := range dangerousNames {
		// 生成文件名并检查结果喵~
		generatedName, generateErr := ProfileFileName(dangerousName)
		// 喵~防御：合法非空名称应能生成安全摘要名喵~
		if generateErr != nil {
			// 报告意外错误喵~
			t.Fatalf("ProfileFileName(%q) 返回错误：%v", dangerousName, generateErr)
		}
		// 核对文件名只包含固定前缀、十六进制摘要和扩展名喵~
		if !digestPattern.MatchString(generatedName) {
			// 危险字符若进入文件名会造成路径注入风险喵~
			t.Fatalf("危险名称 %q 生成了不安全文件名 %q", dangerousName, generatedName)
		}
		// 再次生成以验证摘要稳定，不随进程变化喵~
		repeatedName, repeatedErr := ProfileFileName(dangerousName)
		// 喵~防御：相同输入不应产生不同文件名喵~
		if repeatedErr != nil || repeatedName != generatedName {
			// 不稳定文件名会破坏重复同步的幂等性喵~
			t.Fatalf("摘要文件名不稳定：%q -> %q，错误=%v", generatedName, repeatedName, repeatedErr)
		}
	}
	// 核对空名称和空白名称被拒绝喵~
	for _, emptyName := range []string{"", "   ", "\t\n"} {
		// 生成文件名应返回错误喵~
		generatedName, generateErr := ProfileFileName(emptyName)
		// 喵~防御：空名称不应映射到 lolia-.conf 之类的共享文件喵~
		if generateErr == nil || generatedName != "" {
			// 空名称路径可能导致不同记录互相覆盖喵~
			t.Fatalf("空名称 %q 应被拒绝，实际 filename=%q err=%v", emptyName, generatedName, generateErr)
		}
	}
}

// TestIsManagedProfile 验证只有来源元数据完全匹配的配置才允许同步更新喵~
func TestIsManagedProfile(t *testing.T) {
	// 核对 nil 配置被安全判定为未托管喵~
	if IsManagedProfile(nil, "tunnel") {
		// nil 配置不能被覆盖喵~
		t.Fatalf("nil 配置不应被判定为托管")
	}
	// 核对 nil 元数据映射不会 panic 且判定为未托管喵~
	if IsManagedProfile(&config.ClientConfig{}, "tunnel") {
		// 没有来源信息的配置不能被自动覆盖喵~
		t.Fatalf("空元数据不应被判定为托管")
	}
	// 构造带有来源信息的配置喵~
	managedProfile := &config.ClientConfig{}
	// 初始化元数据映射喵~
	managedProfile.Metas = map[string]string{TunnelMetadataKey: " tunnel "}
	// 核对两侧空白被清理后仍匹配同一隧道喵~
	if !IsManagedProfile(managedProfile, "tunnel") {
		// 空白差异不应破坏重复同步识别喵~
		t.Fatalf("相同隧道名应判定为托管")
	}
	// 核对不同隧道不会误覆盖他人配置喵~
	if IsManagedProfile(managedProfile, "other-tunnel") {
		// 来源不一致必须拒绝覆盖喵~
		t.Fatalf("不同隧道不应判定为托管")
	}
}

// TestManagedTunnelMetadataHelpers 验证隧道名列表和可读备注映射的边界处理喵~
func TestManagedTunnelMetadataHelpers(t *testing.T) {
	// 核对 nil 配置不会 panic 且返回空结果喵~
	if names := ManagedTunnelNames(nil); len(names) != 0 {
		// nil 配置不应产生隧道名喵~
		t.Fatalf("nil 配置的隧道名 = %#v", names)
	}
	// 核对 nil 配置的备注映射为空喵~
	if displayNames := ManagedTunnelDisplayNames(nil); len(displayNames) != 0 {
		// nil 配置不应产生备注映射喵~
		t.Fatalf("nil 配置的备注映射 = %#v", displayNames)
	}
	// 构造只有旧单隧道来源字段的配置喵~
	legacyProfile := &config.ClientConfig{}
	// 初始化旧字段元数据喵~
	legacyProfile.Metas = map[string]string{TunnelMetadataKey: "  legacy-tunnel  "}
	// 核对旧字段回退逻辑能返回清理后的隧道名喵~
	if names := ManagedTunnelNames(legacyProfile); len(names) != 1 || names[0] != "legacy-tunnel" {
		// 旧配置升级后仍应能计算本地状态喵~
		t.Fatalf("旧配置隧道名 = %#v", names)
	}
	// 构造包含空白和重复名称的列表元数据喵~
	legacyProfile.Metas[TunnelsMetadataKey] = " first-tunnel, ,first-tunnel,second-tunnel "
	// 核对列表会去空、去重并保持顺序喵~
	if names := ManagedTunnelNames(legacyProfile); len(names) != 2 || names[0] != "first-tunnel" || names[1] != "second-tunnel" {
		// 重复或空名称会导致状态计数和映射不稳定喵~
		t.Fatalf("去重后的隧道名 = %#v", names)
	}
	// 写入损坏的备注 JSON，确认不会 panic 或返回不可信名称喵~
	legacyProfile.Metas[TunnelDisplayNamesMetadataKey] = "{broken-json"
	if displayNames := ManagedTunnelDisplayNames(legacyProfile); len(displayNames) != 0 {
		// 损坏的映射必须回退到原始隧道名喵~
		t.Fatalf("损坏备注映射 = %#v", displayNames)
	}
	// 写入包含空键和空白备注的映射，确认会被清理喵~
	SetManagedTunnelDisplayNames(legacyProfile, map[string]string{"": "空键", "first-tunnel": "   ", "second-tunnel": " 第二隧道 "})
	displayNames := ManagedTunnelDisplayNames(legacyProfile)
	if len(displayNames) != 1 || displayNames["second-tunnel"] != "第二隧道" {
		// 无效项不应污染显示名称喵~
		t.Fatalf("清理后的备注映射 = %#v", displayNames)
	}
	// 写入空映射，确认旧备注映射会被清除喵~
	SetManagedTunnelDisplayNames(legacyProfile, nil)
	if _, exists := legacyProfile.Metas[TunnelDisplayNamesMetadataKey]; exists {
		// 清除旧映射可避免备注改名后继续显示过期名称喵~
		t.Fatalf("空映射应删除旧备注元数据")
	}
}
