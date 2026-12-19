// 本文件验证 Lolia 界面使用的纯格式化、节点筛选和本机会话保护逻辑喵~
package ui

import (
	// errors 用于判断清除会话后是否返回文件不存在喵~
	"errors"
	// os 用于切换测试工作目录并读取加密文件内容喵~
	"os"
	// strings 用于确认加密文件中没有明文令牌喵~
	"strings"
	// testing 提供 Go 单元测试框架喵~
	"testing"
	// time 用于验证会话到期时间的往返喵~
	"time"

	// walk 提供排序方向常量喵~
	"github.com/lxn/walk"

	// lolia 提供节点与令牌模型喵~
	"github.com/koho/frpmgr/pkg/lolia"
	// res 提供项目已有状态图标常量喵~
	"github.com/koho/frpmgr/pkg/res"
)

// TestLoliaNodeEligibility 验证只有在线且支持目标协议的节点可用于创建隧道喵~
func TestLoliaNodeEligibility(t *testing.T) {
	// 构造支持 TCP 与 UDP 的在线节点喵~
	onlineNode := lolia.Node{ID: 1, Status: "online", SupportedProtocols: []string{"TCP", "udp"}}
	// 核对 online 状态被识别为在线喵~
	if !loliaNodeIsOnline(onlineNode) {
		// 在线状态识别失败会隐藏可用节点喵~
		t.Fatalf("online 节点应被视为在线")
	}
	// 核对 authenticated 状态同样被视为在线，与 LoliaFrpClient 语义一致喵~
	if !loliaNodeIsOnline(lolia.Node{Status: "authenticated"}) {
		// authenticated 节点被错误排除会减少可选节点喵~
		t.Fatalf("authenticated 节点应被视为在线")
	}
	// 准备空状态、离线与未知状态，三者都必须被视为不可用喵~
	for _, unavailableStatus := range []string{"offline", "", "unknown"} {
		// 核对不可用状态不会被误判为在线喵~
		if loliaNodeIsOnline(lolia.Node{Status: unavailableStatus}) {
			// 不可用节点被允许创建隧道会导致服务端失败喵~
			t.Fatalf("状态 %q 不应被视为在线", unavailableStatus)
		}
	}
	// 核对协议匹配忽略大小写和两侧空白喵~
	if !loliaNodeSupports(onlineNode, " tcp ") {
		// 协议匹配失败会错误隐藏可用节点喵~
		t.Fatalf("节点应支持 TCP 协议")
	}
	// 核对节点未声明的协议被拒绝喵~
	if loliaNodeSupports(onlineNode, "https") {
		// 未声明协议被误判为支持会导致创建请求失败喵~
		t.Fatalf("节点不应支持 HTTPS 协议")
	}
	// 核对空协议与 nil 协议列表被安全拒绝喵~
	if loliaNodeSupports(lolia.Node{SupportedProtocols: nil}, "") {
		// 空协议不应匹配任何节点喵~
		t.Fatalf("空协议不应匹配节点")
	}
}

// TestLoliaFormattingHelpers 验证界面文本格式化在缺失值与正常值下稳定喵~
func TestLoliaFormattingHelpers(t *testing.T) {
	// 核对空节点状态显示破折号而不是猜测在线喵~
	if got := loliaNodeStatusText(""); got != "—" {
		// 空状态展示错误会误导用户喵~
		t.Fatalf("空节点状态 = %q", got)
	}
	// 核对 authenticated 状态展示中性中文喵~
	if got := loliaNodeStatusText("authenticated"); got != "在线（已认证）" {
		// 状态文案应与节点在线语义一致喵~
		t.Fatalf("authenticated 状态文本 = %q", got)
	}
	// 核对 active 与 inactive 状态转换喵~
	if loliaTunnelStatusText("active") != "在线" || loliaTunnelStatusText("inactive") != "离线" {
		// 隧道状态文案错误会影响用户判断喵~
		t.Fatalf("隧道状态转换不符合预期")
	}
	// 核对 nil 协议列表和空协议项显示破折号喵~
	if got := loliaProtocolsText(nil); got != "—" {
		// nil 列表应显示占位符而不是空字符串喵~
		t.Fatalf("nil 协议列表 = %q", got)
	}
	// 核对协议展示使用大写斜杠分隔喵~
	if got := loliaProtocolsText([]string{"tcp", " udp ", ""}); got != "TCP / UDP" {
		// 协议格式错误会影响用户选择节点喵~
		t.Fatalf("协议展示 = %q", got)
	}
	// 核对 nil 浮点指标显示破折号喵~
	if got := loliaOptionalFloatText(nil, "%"); got != "—" {
		// 缺失指标不能伪装为 0% 喵~
		t.Fatalf("nil 浮点指标 = %q", got)
	}
	// 核对非空浮点指标带单位展示喵~
	loadValue := 12.5
	// 格式化负载指标喵~
	if got := loliaOptionalFloatText(&loadValue, "%"); got != "12.5%" {
		// 浮点格式化错误会影响负载展示喵~
		t.Fatalf("负载展示 = %q", got)
	}
	// 核对缺少主机时地址显示破折号喵~
	if got := loliaEndpointText("  ", 22); got != "—" {
		// 缺少主机时不应显示孤立端口喵~
		t.Fatalf("空主机地址 = %q", got)
	}
	// 核对域名优先于节点地址与远程端口喵~
	tunnelSummary := lolia.TunnelSummary{CustomDomain: "ssh.example.com", NodeAddress: "node.example.com", RemotePort: 22}
	// 检查远程入口展示喵~
	if got := loliaTunnelRemoteText(tunnelSummary); got != "ssh.example.com" {
		// 域名入口被覆盖会误导用户喵~
		t.Fatalf("远程入口展示 = %q", got)
	}
	// 核对无域名时使用节点地址和端口喵~
	tunnelSummary.CustomDomain = ""
	// 检查节点入口展示喵~
	if got := loliaTunnelRemoteText(tunnelSummary); got != "node.example.com:22" {
		// 节点入口拼接错误会影响用户访问喵~
		t.Fatalf("节点入口展示 = %q", got)
	}
}

// TestParseLoliaPort 验证端口解析覆盖正常值、边界值和非法输入喵~
func TestParseLoliaPort(t *testing.T) {
	// 准备正常、边界与非法端口输入喵~
	testCases := []struct {
		// input 是用户输入文本喵~
		input string
		// expectedPort 是期望端口值喵~
		expectedPort int
		// expectedValid 是期望校验结果喵~
		expectedValid bool
	}{
		{input: "1", expectedPort: 1, expectedValid: true},
		{input: " 65535 ", expectedPort: 65535, expectedValid: true},
		{input: "0", expectedValid: false},
		{input: "-1", expectedValid: false},
		{input: "65536", expectedValid: false},
		{input: "", expectedValid: false},
		{input: "abc", expectedValid: false},
	}
	// 逐个检查端口解析结果喵~
	for _, testCase := range testCases {
		// 调用被测解析函数喵~
		port, valid := parseLoliaPort(testCase.input)
		// 核对有效性和端口值喵~
		if valid != testCase.expectedValid || (valid && port != testCase.expectedPort) {
			// 端口解析错误会导致非法请求或错误提示喵~
			t.Fatalf("parseLoliaPort(%q) = (%d,%v)，期望 (%d,%v)", testCase.input, port, valid, testCase.expectedPort, testCase.expectedValid)
		}
	}
}

// TestLoliaSessionDPAPIRoundTrip 验证会话加密保存、读取和清除喵~
func TestLoliaSessionDPAPIRoundTrip(t *testing.T) {
	// 保存测试前工作目录，避免污染真实会话文件喵~
	originalWorkingDir, err := os.Getwd()
	// 喵~防御：无法取得当前目录时不能安全切换工作目录喵~
	if err != nil {
		// 报告测试环境错误喵~
		t.Fatalf("获取当前目录失败：%v", err)
	}
	// 使用独立临时目录隔离会话文件喵~
	testWorkingDir := t.TempDir()
	// 切换到临时目录喵~
	if err = os.Chdir(testWorkingDir); err != nil {
		// 报告目录切换错误喵~
		t.Fatalf("切换测试目录失败：%v", err)
	}
	// 注册清理函数，确保测试结束恢复原工作目录喵~
	t.Cleanup(func() {
		// 忽略恢复错误，避免掩盖测试断言喵~
		_ = os.Chdir(originalWorkingDir)
	})
	// 构造包含令牌和 OAuth 元数据的测试会话喵~
	expectedSession := loliaSession{
		// 使用明显可搜索的假令牌检查密文不泄漏明文喵~
		AccessToken: "access-token-secret-for-dpapi-test",
		// 指定旧版 JWT 来源喵~
		Kind: string(lolia.TokenKindLegacyJWT),
		// 保存测试 OAuth 客户端标识喵~
		OAuthClientID: "test-client-id",
		// 保存测试刷新令牌喵~
		RefreshToken: "refresh-token-secret",
		// 保存带时区的到期时间喵~
		OAuthExpiresAt: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	}
	// 保存会话到临时目录喵~
	if err = saveLoliaSession(expectedSession); err != nil {
		// 报告保存错误喵~
		t.Fatalf("saveLoliaSession 返回错误：%v", err)
	}
	// 读取加密文件原始字节以确认没有明文令牌喵~
	protectedBytes, err := os.ReadFile(loliaSessionPath)
	// 喵~防御：保存后文件必须可读喵~
	if err != nil {
		// 报告读取错误喵~
		t.Fatalf("读取加密会话失败：%v", err)
	}
	// 喵~防御：加密文件中绝不能出现访问令牌明文喵~
	if strings.Contains(string(protectedBytes), expectedSession.AccessToken) {
		// 明文令牌泄漏属于严重安全问题喵~
		t.Fatalf("加密会话文件中出现了明文访问令牌")
	}
	// 从磁盘读取并解密会话喵~
	loadedSession, err := loadLoliaSession()
	// 喵~防御：保存的会话必须能够正常读取喵~
	if err != nil {
		// 报告读取错误喵~
		t.Fatalf("loadLoliaSession 返回错误：%v", err)
	}
	// 核对访问令牌往返一致喵~
	if loadedSession.AccessToken != expectedSession.AccessToken || loadedSession.Kind != expectedSession.Kind {
		// 令牌或来源丢失会导致登录态不可用喵~
		t.Fatalf("读取的访问令牌或来源不一致")
	}
	// 核对刷新令牌往返一致喵~
	if loadedSession.RefreshToken != expectedSession.RefreshToken || loadedSession.OAuthClientID != expectedSession.OAuthClientID {
		// OAuth 元数据丢失会导致无法刷新令牌喵~
		t.Fatalf("读取的 OAuth 元数据不一致")
	}
	// 核对到期时间往返一致喵~
	if !loadedSession.OAuthExpiresAt.Equal(expectedSession.OAuthExpiresAt) {
		// 到期时间错误会导致过早或过晚刷新喵~
		t.Fatalf("读取的到期时间 = %v，期望 %v", loadedSession.OAuthExpiresAt, expectedSession.OAuthExpiresAt)
	}
	// 清除临时会话文件喵~
	if err = clearLoliaSession(); err != nil {
		// 报告清除错误喵~
		t.Fatalf("clearLoliaSession 返回错误：%v", err)
	}
	// 清除后再次读取应返回文件不存在喵~
	_, err = loadLoliaSession()
	// 喵~防御：清除会话后不应还能恢复登录态喵~
	if !errors.Is(err, os.ErrNotExist) {
		// 清除逻辑失败会导致退出登录不彻底喵~
		t.Fatalf("清除后读取错误 = %v，期望文件不存在", err)
	}
	// 喵~防御：空访问令牌不能被保存为空会话喵~
	if err = saveLoliaSession(loliaSession{Kind: string(lolia.TokenKindOAuth2)}); err == nil {
		// 空令牌会话会破坏登录态校验喵~
		t.Fatalf("空访问令牌应被拒绝")
	}
}

// TestShouldRefreshOAuth 验证 OAuth2 令牌续期只在具备刷新条件且临近过期时触发喵~
func TestShouldRefreshOAuth(t *testing.T) {
	// 以当前时间构造临近过期的 OAuth2 会话喵~
	now := time.Now()
	// 构造一个可刷新的测试页面状态喵~
	page := &LoliaPage{
		tokenKind: lolia.TokenKindOAuth2,
		session: loliaSession{
			RefreshToken:   "refresh-token",
			OAuthClientID:  "client-id",
			OAuthExpiresAt: now.Add(time.Minute),
		},
	}
	// 核对到期前一分钟会触发刷新喵~
	if !page.shouldRefreshOAuth() {
		// 临近过期未刷新会导致后续 API 请求失败喵~
		t.Fatalf("临近过期的 OAuth2 会话应触发刷新")
	}
	// 核对刚尝试过刷新时短时间内不重复触发喵~
	page.oauthRefreshAttemptedAt = now
	// 当前时间距离尝试时间不足三十秒应被抑制喵~
	if page.shouldRefreshOAuth() {
		// 重复刷新可能造成服务端返回短有效期时的循环喵~
		t.Fatalf("刷新尝试后三十秒内不应重复刷新")
	}
	// 恢复为较早的刷新尝试时间喵~
	page.oauthRefreshAttemptedAt = now.Add(-time.Minute)
	// 核对到期时间还远时不提前刷新喵~
	page.session.OAuthExpiresAt = now.Add(10 * time.Minute)
	// 远未过期应返回 false 喵~
	if page.shouldRefreshOAuth() {
		// 过早刷新会浪费刷新令牌并增加服务端压力喵~
		t.Fatalf("远未过期的 OAuth2 会话不应刷新")
	}
	// 恢复临近过期时间以继续验证缺失字段喵~
	page.session.OAuthExpiresAt = now.Add(time.Minute)
	// 旧版 JWT 会话永远不应触发 OAuth2 刷新喵~
	page.tokenKind = lolia.TokenKindLegacyJWT
	// 核对旧版 JWT 返回 false 喵~
	if page.shouldRefreshOAuth() {
		// 旧版 JWT 没有 OAuth2 刷新流程喵~
		t.Fatalf("旧版 JWT 会话不应触发 OAuth2 刷新")
	}
	// 恢复 OAuth2 类型以验证刷新令牌缺失喵~
	page.tokenKind = lolia.TokenKindOAuth2
	// 清空刷新令牌喵~
	page.session.RefreshToken = ""
	// 缺少刷新令牌时不应触发刷新喵~
	if page.shouldRefreshOAuth() {
		// 没有刷新令牌无法完成刷新喵~
		t.Fatalf("缺少刷新令牌时不应触发刷新")
	}
	// 恢复刷新令牌但清空客户端 ID 喵~
	page.session.RefreshToken = "refresh-token"
	// 清空 OAuth2 公共客户端 ID 喵~
	page.session.OAuthClientID = ""
	// 缺少客户端 ID 时不应触发刷新喵~
	if page.shouldRefreshOAuth() {
		// 没有客户端 ID 无法完成设备授权刷新喵~
		t.Fatalf("缺少 OAuth2 客户端 ID 时不应触发刷新")
	}
	// 恢复客户端 ID 但清空到期时间喵~
	page.session.OAuthClientID = "client-id"
	// 设置到期时间为零值喵~
	page.session.OAuthExpiresAt = time.Time{}
	// 到期时间未知时不应提前刷新喵~
	if page.shouldRefreshOAuth() {
		// 未知到期时间没有可靠刷新依据喵~
		t.Fatalf("到期时间未知时不应触发刷新")
	}
	// 核对服务端未返回有效期时不会产生伪造到期时间喵~
	if !oauthSessionExpiresAt(0).IsZero() {
		// 伪造到期时间会导致后续刷新判断错误喵~
		t.Fatalf("零秒有效期应返回零值到期时间")
	}
}

// TestLoliaNodeModelFilterAndSort 验证节点表搜索、标签筛选和列头排序喵~
func TestLoliaNodeModelFilterAndSort(t *testing.T) {
	// 创建空节点模型喵~
	model := newLoliaNodeModel()
	// 准备包含在线、离线和已认证状态的测试节点喵~
	model.SetNodes([]lolia.Node{
		{ID: 2, Name: "beta", Status: "online", RegionCode: "HK", SupportedProtocols: []string{"tcp"}, Bandwidth: 100, Load: testLoliaFloatPointer(20), HighTraffic: true},
		{ID: 1, Name: "alpha", Status: "offline", RegionCode: "CN", SupportedProtocols: []string{"udp"}, Bandwidth: 300},
		{ID: 3, Name: "gamma", Status: "authenticated", RegionCode: "JP", SupportedProtocols: []string{"tcp", "udp"}, Bandwidth: 50, NeedKYC: true},
	})
	// 未筛选时显示全部节点喵~
	if model.RowCount() != 3 {
		// 行数错误会影响界面展示喵~
		t.Fatalf("未筛选节点行数 = %d，期望 3", model.RowCount())
	}
	// 按协议搜索 tcp 应只留下两个节点喵~
	model.SetFilter(loliaNodeFilter{Query: "tcp"})
	// 核对筛选结果数量喵~
	if model.RowCount() != 2 {
		// 协议筛选未生效会影响用户选择节点喵~
		t.Fatalf("tcp 筛选节点行数 = %d，期望 2", model.RowCount())
	}
	// 开启在线标签后应排除离线节点喵~
	model.SetFilter(loliaNodeFilter{OnlineOnly: true})
	// 核对在线与已认证节点都被保留喵~
	if model.RowCount() != 2 {
		// 在线标签过滤数量错误喵~
		t.Fatalf("仅在线节点行数 = %d，期望 2", model.RowCount())
	}
	// 按地区 HK 搜索应只留下一个节点喵~
	model.SetFilter(loliaNodeFilter{Query: "hk"})
	// 核对地区搜索区分大小写不敏感喵~
	if model.RowCount() != 1 {
		// 地区筛选未生效喵~
		t.Fatalf("地区筛选节点行数 = %d，期望 1", model.RowCount())
	}
	// 清除筛选以验证排序喵~
	model.SetFilter(loliaNodeFilter{})
	// 勾选无需实名筛选后只应留下不要求实名认证的节点喵~
	model.SetFilter(loliaNodeFilter{WithoutKYC: true})
	// 核对无需实名筛选过滤结果喵~
	if model.RowCount() != 2 {
		// 无需实名筛选数量错误喵~
		t.Fatalf("无需实名节点行数 = %d，期望 2", model.RowCount())
	}
	// 勾选大流量标签后只应留下大流量节点喵~
	model.SetFilter(loliaNodeFilter{HighTraffic: true})
	// 核对大流量标签过滤结果喵~
	if model.RowCount() != 1 {
		// 大流量标签过滤数量错误喵~
		t.Fatalf("大流量节点行数 = %d，期望 1", model.RowCount())
	}
	// 选择 JP 地区标签后只应留下日本节点喵~
	model.SetFilter(loliaNodeFilter{RegionCode: "jp"})
	// 核对地区标签过滤结果喵~
	if model.RowCount() != 1 {
		// 地区标签过滤数量错误喵~
		t.Fatalf("JP 地区节点行数 = %d，期望 1", model.RowCount())
	}
	// 组合在线标签与 HK 地区标签时只保留同时满足条件的节点喵~
	model.SetFilter(loliaNodeFilter{OnlineOnly: true, RegionCode: "HK"})
	// 核对组合标签过滤结果喵~
	if model.RowCount() != 1 {
		// 组合标签过滤数量错误喵~
		t.Fatalf("在线且 HK 地区节点行数 = %d，期望 1", model.RowCount())
	}
	// 清除筛选以验证排序喵~
	model.SetFilter(loliaNodeFilter{})
	// 按 ID 升序排列喵~
	if err := model.Sort(0, walk.SortAscending); err != nil {
		// 排序不应返回错误喵~
		t.Fatalf("节点 ID 升序失败：%v", err)
	}
	// 核对首行 ID 为 1 喵~
	if firstNode, ok := model.NodeAt(0); !ok || firstNode.ID != 1 {
		// 排序结果错误喵~
		t.Fatalf("节点 ID 升序首行 = %+v，ok=%v", firstNode, ok)
	}
	// 按 ID 降序排列喵~
	if err := model.Sort(0, walk.SortDescending); err != nil {
		// 排序不应返回错误喵~
		t.Fatalf("节点 ID 降序失败：%v", err)
	}
	// 核对首行 ID 为 3 喵~
	if firstNode, ok := model.NodeAt(0); !ok || firstNode.ID != 3 {
		// 排序结果错误喵~
		t.Fatalf("节点 ID 降序首行 = %+v，ok=%v", firstNode, ok)
	}
	// 按带宽升序排列，应优先显示 50 Mbps 节点喵~
	if err := model.Sort(5, walk.SortAscending); err != nil {
		// 数值列排序不应返回错误喵~
		t.Fatalf("节点带宽升序失败：%v", err)
	}
	// 核对数值排序没有按字符串比较喵~
	if firstNode, ok := model.NodeAt(0); !ok || firstNode.Bandwidth != 50 {
		// 数值排序错误喵~
		t.Fatalf("节点带宽升序首行 = %+v，ok=%v", firstNode, ok)
	}
	// 取消排序后应恢复接口返回顺序喵~
	if err := model.Sort(-1, walk.SortAscending); err != nil {
		// 取消排序不应返回错误喵~
		t.Fatalf("取消节点排序失败：%v", err)
	}
	// 核对原始首行 ID 为 2 喵~
	if firstNode, ok := model.NodeAt(0); !ok || firstNode.ID != 2 {
		// 取消排序未恢复原始顺序喵~
		t.Fatalf("取消节点排序后首行 = %+v，ok=%v", firstNode, ok)
	}
	// 核对有效列可排序、越界列不可排序喵~
	if !model.ColumnSortable(0) || model.ColumnSortable(loliaNodeColumnCount) {
		// 列可排序判断错误喵~
		t.Fatalf("节点列可排序判断错误")
	}
	// 喵~防御：越界列排序应返回错误喵~
	if model.Sort(loliaNodeColumnCount, walk.SortAscending) == nil {
		// 越界列不应被接受喵~
		t.Fatalf("越界节点排序列应返回错误")
	}
}

// TestLoliaTunnelModelFilterAndSort 验证隧道表搜索、标签筛选和列头排序喵~
func TestLoliaTunnelModelFilterAndSort(t *testing.T) {
	// 创建空隧道模型喵~
	model := newLoliaTunnelModel()
	// 准备在线、离线以及不同带宽的测试隧道喵~
	model.SetTunnels([]lolia.TunnelSummary{
		{Name: "b", Remark: "ssh", Type: "tcp", Status: "active", LocalIP: "127.0.0.1", LocalPort: 22, NodeName: "A", BandwidthLimit: 100},
		{Name: "a", Remark: "web", Type: "http", Status: "inactive", CustomDomain: "example.com", NodeName: "B", BandwidthLimit: 50},
		{Name: "c", Remark: "ssh2", Type: "tcp", Status: "active", LocalIP: "127.0.0.1", LocalPort: 2222, NodeName: "A", BandwidthLimit: 200},
	})
	// 按备注搜索 ssh 应只留下两个隧道喵~
	model.SetFilter(loliaTunnelFilter{Query: "ssh"})
	// 核对筛选结果数量喵~
	if model.RowCount() != 2 {
		// 备注筛选未生效会影响用户定位隧道喵~
		t.Fatalf("ssh 筛选隧道行数 = %d，期望 2", model.RowCount())
	}
	// 开启在线标签后应排除 inactive 隧道喵~
	model.SetFilter(loliaTunnelFilter{OnlineOnly: true})
	// 核对在线隧道数量喵~
	if model.RowCount() != 2 {
		// 在线标签过滤数量错误喵~
		t.Fatalf("仅在线隧道行数 = %d，期望 2", model.RowCount())
	}
	// 按自定义域名搜索应只留下 web 隧道喵~
	model.SetFilter(loliaTunnelFilter{Query: "example.com"})
	// 核对域名搜索命中喵~
	if model.RowCount() != 1 {
		// 域名筛选未生效喵~
		t.Fatalf("域名筛选隧道行数 = %d，期望 1", model.RowCount())
	}
	// 清除筛选以验证排序喵~
	// 选择 HTTP 类型标签后只应留下 HTTP 隧道喵~
	model.SetFilter(loliaTunnelFilter{TunnelType: "http"})
	// 核对协议类型标签过滤结果喵~
	if model.RowCount() != 1 {
		// 协议类型标签过滤数量错误喵~
		t.Fatalf("HTTP 类型隧道行数 = %d，期望 1", model.RowCount())
	}
	// 清除筛选以验证排序喵~
	model.SetFilter(loliaTunnelFilter{})
	// 按带宽限制升序排列喵~
	if err := model.Sort(8, walk.SortAscending); err != nil {
		// 数值列排序不应返回错误喵~
		t.Fatalf("隧道带宽升序失败：%v", err)
	}
	// 核对首行带宽限制为 50 喵~
	if firstTunnel, ok := model.TunnelAt(0); !ok || firstTunnel.BandwidthLimit != 50 {
		// 数值排序错误喵~
		t.Fatalf("隧道带宽升序首行 = %+v，ok=%v", firstTunnel, ok)
	}
	// 按隧道名降序排列喵~
	if err := model.Sort(2, walk.SortDescending); err != nil {
		// 文本列排序不应返回错误喵~
		t.Fatalf("隧道名降序失败：%v", err)
	}
	// 核对首行隧道名为 c 喵~
	if firstTunnel, ok := model.TunnelAt(0); !ok || firstTunnel.Name != "c" {
		// 文本排序错误喵~
		t.Fatalf("隧道名降序首行 = %+v，ok=%v", firstTunnel, ok)
	}
	// 核对有效列可排序、越界列不可排序喵~
	if !model.ColumnSortable(0) || model.ColumnSortable(loliaTunnelColumnCount) {
		// 列可排序判断错误喵~
		t.Fatalf("隧道列可排序判断错误")
	}
	// 喵~防御：越界列排序应返回错误喵~
	if model.Sort(loliaTunnelColumnCount, walk.SortAscending) == nil {
		// 越界列不应被接受喵~
		t.Fatalf("越界隧道排序列应返回错误")
	}
}

// testLoliaFloatPointer 返回测试用浮点数指针喵~
func testLoliaFloatPointer(value float64) *float64 {
	// 返回局部变量地址供可空指标测试使用喵~
	return &value
}

// TestLoliaTunnelBadgesAndGrouping 验证综合状态徽标、节点离线优先级和三种分组维度喵~
func TestLoliaTunnelBadgesAndGrouping(t *testing.T) {
	// 创建空隧道模型喵~
	model := newLoliaTunnelModel()
	// 准备覆盖五种徽标和未知节点的测试隧道喵~
	model.SetTunnels([]lolia.TunnelSummary{
		{Name: "local-running", Remark: "本地运行", Type: "tcp", Status: "active", NodeID: 1, NodeName: "上海移动-1"},
		{Name: "local-stopped", Remark: "本地已导入", Type: "udp", Status: "active", NodeID: 1, NodeName: "上海移动-1"},
		{Name: "remote-online", Remark: "远端在线", Type: "http", Status: "active", NodeID: 2, NodeName: "日本-1"},
		{Name: "remote-offline", Remark: "远端离线", Type: "tcp", Status: "inactive", NodeID: 2, NodeName: "日本-1"},
		{Name: "node-offline", Remark: "节点离线", Type: "tcp", Status: "active", NodeID: 3, NodeName: "离线节点"},
		{Name: "unknown-node", Remark: "未知节点", Type: "https", Status: "inactive", NodeID: 99, NodeName: "未知节点"},
	})
	// 设置本机受管状态和节点在线快照；节点离线优先于本机运行喵~
	model.SetTunnelContext(map[string]loliaLocalTunnelState{
		"local-running": loliaLocalTunnelRunning,
		"local-stopped": loliaLocalTunnelStopped,
		"node-offline":  loliaLocalTunnelRunning,
	}, []lolia.Node{
		{ID: 1, Status: "online"},
		{ID: 2, Status: "online"},
		{ID: 3, Status: "offline"},
	})
	// 准备每条隧道应显示的徽标文本喵~
	expectedBadges := map[string]string{
		"local-running":  "本机正在跑",
		"local-stopped":  "本机已导入 · 未启动",
		"remote-online":  "非本机 · 在线",
		"remote-offline": "非本机 · 离线",
		"node-offline":   "frp 节点离线",
		"unknown-node":   "非本机 · 离线",
	}
	// 逐行核对徽标和后续列是否仍然对齐喵~
	for rowIndex := 0; rowIndex < model.RowCount(); rowIndex++ {
		// 取得当前展示行喵~
		row := model.RowAt(rowIndex)
		// 喵~防御：初始不分组时不应出现分组标题行喵~
		if row == nil || row.isGroup {
			// 初始行必须是真实隧道喵~
			t.Fatalf("初始第 %d 行不是真实隧道：%#v", rowIndex, row)
		}
		// 核对第一列徽标文本喵~
		if got := model.Value(rowIndex, 0); got != expectedBadges[row.Summary.Name] {
			// 徽标判定错误会影响用户判断本机和远端状态喵~
			t.Fatalf("隧道 %q 徽标 = %v，期望 %q", row.Summary.Name, got, expectedBadges[row.Summary.Name])
		}
		// 核对徽标列之后的第一条数据仍是备注喵~
		if got := model.Value(rowIndex, 1); got != row.Summary.Remark {
			// 列索引错位会让徽标后面的字段全部显示错误喵~
			t.Fatalf("隧道 %q 备注列 = %v，期望 %q", row.Summary.Name, got, row.Summary.Remark)
		}
	}
	// 搜索徽标文本应能命中对应隧道喵~
	model.SetFilter(loliaTunnelFilter{Query: "本机正在跑"})
	// 只有一个本机正在跑的隧道（节点离线那条应归为节点离线）喵~
	if model.RowCount() != 1 {
		// 徽标文本未进入搜索会降低筛选能力喵~
		t.Fatalf("搜索本机正在跑的行数 = %d，期望 1", model.RowCount())
	}
	// 清除搜索后继续验证分组喵~
	model.SetFilter(loliaTunnelFilter{})
	// 按状态分组，应得到五个状态分组和六条真实隧道喵~
	model.SetGroupBy("status")
	// 核对总行数包含五条分组标题行喵~
	if model.RowCount() != 11 {
		// 分组标题行数量错误会影响后续选择和操作喵~
		t.Fatalf("按状态分组总行数 = %d，期望 11", model.RowCount())
	}
	// 准备五个状态分组的预期顺序和数量文本喵~
	expectedStatusGroups := []string{
		"▾ 状态：本机正在跑（1）",
		"▾ 状态：本机已导入 · 未启动（1）",
		"▾ 状态：非本机 · 在线（1）",
		"▾ 状态：非本机 · 离线（2）",
		"▾ 状态：frp 节点离线（1）",
	}
	// 收集实际分组标题喵~
	actualStatusGroups := make([]string, 0)
	// 逐行寻找分组标题行喵~
	for rowIndex := 0; rowIndex < model.RowCount(); rowIndex++ {
		// 取得当前展示行喵~
		row := model.RowAt(rowIndex)
		// 只收集分组标题行喵~
		if row != nil && row.isGroup {
			// 记录分组标题文本喵~
			actualStatusGroups = append(actualStatusGroups, row.groupTitle)
		}
	}
	// 核对状态分组顺序和数量喵~
	if strings.Join(actualStatusGroups, "|") != strings.Join(expectedStatusGroups, "|") {
		// 状态分组顺序应和用户列出的状态顺序一致喵~
		t.Fatalf("状态分组 = %#v，期望 %#v", actualStatusGroups, expectedStatusGroups)
	}
	// 分组标题行不能被当作真实隧道喵~
	if _, ok := model.TunnelAt(0); ok {
		// 允许分组标题行参与编辑删除会造成误操作喵~
		t.Fatalf("分组标题行不应返回真实隧道")
	}
	// 按协议分组，应得到 TCP、UDP、HTTP、HTTPS 四个分组喵~
	model.SetGroupBy("protocol")
	// 核对协议分组总行数喵~
	if model.RowCount() != 10 {
		// 协议分组标题行数量错误喵~
		t.Fatalf("按协议分组总行数 = %d，期望 10", model.RowCount())
	}
	// 收集协议分组标题喵~
	actualProtocolGroups := make([]string, 0)
	// 逐行寻找协议分组标题行喵~
	for rowIndex := 0; rowIndex < model.RowCount(); rowIndex++ {
		// 取得当前展示行喵~
		row := model.RowAt(rowIndex)
		// 只收集分组标题行喵~
		if row != nil && row.isGroup {
			// 记录分组标题文本喵~
			actualProtocolGroups = append(actualProtocolGroups, row.groupTitle)
		}
	}
	// 准备协议分组按筛选顺序排列的预期文本喵~
	expectedProtocolGroups := []string{"▾ 协议：TCP（3）", "▾ 协议：UDP（1）", "▾ 协议：HTTP（1）", "▾ 协议：HTTPS（1）"}
	// 核对协议分组顺序和数量喵~
	if strings.Join(actualProtocolGroups, "|") != strings.Join(expectedProtocolGroups, "|") {
		// 协议分组应按常用协议顺序展示喵~
		t.Fatalf("协议分组 = %#v，期望 %#v", actualProtocolGroups, expectedProtocolGroups)
	}
	// 按节点分组，应得到四个节点分组喵~
	model.SetGroupBy("node")
	// 核对节点分组总行数喵~
	if model.RowCount() != 10 {
		// 节点分组标题行数量错误喵~
		t.Fatalf("按节点分组总行数 = %d，期望 10", model.RowCount())
	}
	// 清空分组后应恢复六条真实隧道喵~
	model.SetGroupBy("")
	// 核对不分组行数喵~
	if model.RowCount() != 6 {
		// 清空分组后不应残留标题行喵~
		t.Fatalf("清空分组后行数 = %d，期望 6", model.RowCount())
	}
}

// TestLoliaTunnelProtocolFilters 验证 TCP、UDP、HTTP、HTTPS 协议筛选都能生效喵~
func TestLoliaTunnelProtocolFilters(t *testing.T) {
	// 创建空隧道模型喵~
	model := newLoliaTunnelModel()
	// 准备四种协议的测试隧道喵~
	model.SetTunnels([]lolia.TunnelSummary{
		{Name: "tcp-tunnel", Type: "tcp"},
		{Name: "udp-tunnel", Type: "udp"},
		{Name: "http-tunnel", Type: "http"},
		{Name: "https-tunnel", Type: "https"},
	})
	// 逐个检查四种协议的筛选结果喵~
	for _, protocol := range []string{"tcp", "udp", "http", "https"} {
		// 设置当前协议筛选条件喵~
		model.SetFilter(loliaTunnelFilter{TunnelType: protocol})
		// 每种协议应只留下对应隧道喵~
		if model.RowCount() != 1 {
			// 协议筛选数量错误喵~
			t.Fatalf("协议 %q 筛选行数 = %d，期望 1", protocol, model.RowCount())
		}
		// 取得唯一结果喵~
		tunnel, ok := model.TunnelAt(0)
		// 核对结果协议匹配且类型正确喵~
		if !ok || !strings.EqualFold(tunnel.Type, protocol) {
			// 协议筛选返回了错误隧道喵~
			t.Fatalf("协议 %q 筛选结果 = %+v，ok=%v", protocol, tunnel, ok)
		}
	}
	// 清除筛选后应恢复全部四条隧道喵~
	model.SetFilter(loliaTunnelFilter{})
	// 核对清除筛选后的行数喵~
	if model.RowCount() != 4 {
		// 清除筛选不应丢失隧道喵~
		t.Fatalf("清除协议筛选后行数 = %d，期望 4", model.RowCount())
	}
}

// TestLoliaTunnelBadgeIcons 验证五种综合状态徽标分别使用项目已有且互不重复的图标喵~
func TestLoliaTunnelBadgeIcons(t *testing.T) {
	// 准备每种徽标应使用的已有图标喵~
	expectedIcons := map[loliaTunnelBadge]res.Icon{
		loliaTunnelBadgeLocalRunning:    res.IconStateRunning,
		loliaTunnelBadgeLocalStopped:    res.IconStateStopped,
		loliaTunnelBadgeNonLocalOnline:  res.IconRemote,
		loliaTunnelBadgeNonLocalOffline: res.IconDisable,
		loliaTunnelBadgeNodeOffline:     res.IconProxyError,
	}
	// 逐个核对徽标图标映射喵~
	for badge, expectedIcon := range expectedIcons {
		// 取得当前徽标对应的图标喵~
		if got := loliaTunnelBadgeIcon(badge); got != expectedIcon {
			// 图标映射错误会让用户混淆不同状态喵~
			t.Fatalf("徽标 %q 图标 = %+v，期望 %+v", badge.Title(), got, expectedIcon)
		}
	}
	// 喵~防御：未知徽标应回退到信息图标而不是空图标喵~
	if got := loliaTunnelBadgeIcon(loliaTunnelBadge(99)); got != res.IconInfo {
		// 未知徽标缺少图标会导致单元格空白喵~
		t.Fatalf("未知徽标图标 = %+v，期望 %+v", got, res.IconInfo)
	}
}

// TestLoliaNodeStatusBadgeText 验证节点状态列的 √/× 徽标文字和未知状态回退喵~
func TestLoliaNodeStatusBadgeText(t *testing.T) {
	// 准备覆盖在线、已认证、离线、空值与未知状态的用例喵~
	testCases := []struct {
		status string
		want   string
	}{
		{"online", "√ 在线"},
		{"authenticated", "√ 在线（已认证）"},
		{"ONLINE", "√ 在线"},
		{"offline", "× 离线"},
		{"", "—"},
		{"maintenance", "maintenance"},
	}
	// 逐个核对徽标文字喵~
	for _, testCase := range testCases {
		// 取得当前状态对应的节点徽标文字喵~
		if got := loliaNodeStatusBadgeText(testCase.status); got != testCase.want {
			// 徽标文字不对会影响用户快速识别节点状态喵~
			t.Fatalf("节点状态 %q 徽标文字 = %q，期望 %q", testCase.status, got, testCase.want)
		}
	}
	// 纯状态文本保持原样，供排序与搜索使用喵~
	if got := loliaNodeStatusText("online"); got != "在线" {
		// 排序文本不应带入徽标符号喵~
		t.Fatalf("节点状态纯文本 = %q，期望 %q", got, "在线")
	}
	// 创建节点模型并放入一条离线节点验证 Value 集成喵~
	model := newLoliaNodeModel()
	// 设置离线节点，确认状态列确实返回 × 徽标喵~
	model.SetNodes([]lolia.Node{{ID: 1, Name: "alpha", Status: "offline"}})
	// 取得唯一一行的状态单元格文本喵~
	if got := model.Value(0, 2); got != "× 离线" {
		// 状态列没有走徽标文字会导致界面与单元测试不一致喵~
		t.Fatalf("节点状态列 Value = %v，期望 %q", got, "× 离线")
	}
	// 喵~防御：越界行应返回空字符串而不是 panic 喵~
	if got := model.Value(99, 2); got != "" {
		// 越界行返回非空值会误导表格绘制喵~
		t.Fatalf("越界节点行 Value = %v，期望空字符串", got)
	}
}

// TestLoliaNodeProtocolFilter 验证节点协议筛选的归一化、匹配与清空恢复喵~
func TestLoliaNodeProtocolFilter(t *testing.T) {
	// 创建节点模型并准备支持不同协议的测试节点喵~
	model := newLoliaNodeModel()
	// 设置五种协议能力的节点供筛选验证喵~
	model.SetNodes([]lolia.Node{
		{ID: 1, Name: "tcp-only", Status: "online", SupportedProtocols: []string{"TCP"}},
		{ID: 2, Name: "udp-only", Status: "online", SupportedProtocols: []string{"udp"}},
		{ID: 3, Name: "both", Status: "online", SupportedProtocols: []string{"tcp", "UDP"}},
		{ID: 4, Name: "http-only", Status: "online", SupportedProtocols: []string{"http"}},
		{ID: 5, Name: "https-only", Status: "online", SupportedProtocols: []string{"HTTPS"}},
	})
	// 准备大小写、空白、HTTP/HTTPS 合并、未知协议与全部协议的用例喵~
	testCases := []struct {
		protocol string
		want     int
	}{
		{"tcp", 2},
		{" UDP ", 2},
		{"http", 2},
		{"https", 2},
		{"smtp", 0},
		{"", 5},
	}
	// 逐个核对协议筛选后的节点数量喵~
	for _, testCase := range testCases {
		// 设置当前协议筛选条件喵~
		model.SetFilter(loliaNodeFilter{Protocol: testCase.protocol})
		// 核对筛选结果数量喵~
		if model.RowCount() != testCase.want {
			// 协议筛选数量错误会让用户找不到可用节点喵~
			t.Fatalf("协议 %q 筛选节点行数 = %d，期望 %d", testCase.protocol, model.RowCount(), testCase.want)
		}
	}
	// 协议和关键字组合筛选时应只留下匹配的节点喵~
	model.SetFilter(loliaNodeFilter{Protocol: "tcp", Query: "only"})
	// 核对组合筛选只剩 tcp-only 节点喵~
	if model.RowCount() != 1 {
		// 组合筛选没有同时生效喵~
		t.Fatalf("协议与关键字组合筛选节点行数 = %d，期望 1", model.RowCount())
	}
	// 取得唯一节点并核对组合筛选结果确实是 tcp-only 节点喵~
	if node, ok := model.NodeAt(0); !ok || node.Name != "tcp-only" {
		// 组合筛选结果与预期节点不一致喵~
		t.Fatalf("协议与关键字组合筛选结果 = %+v，ok=%v", node, ok)
	}
	// 清空协议和关键字后应恢复全部节点喵~
	model.SetFilter(loliaNodeFilter{})
	// 核对清空筛选后的行数喵~
	if model.RowCount() != 5 {
		// 清空协议筛选后不应丢失节点喵~
		t.Fatalf("清空协议筛选后节点行数 = %d，期望 5", model.RowCount())
	}
}

// TestLoliaTunnelGroupCollapse 验证隧道分组折叠、筛选保留与切换维度重置喵~
func TestLoliaTunnelGroupCollapse(t *testing.T) {
	// 创建隧道模型并准备两种协议的测试隧道喵~
	model := newLoliaTunnelModel()
	// 设置 TCP 和 UDP 各一条隧道喵~
	model.SetTunnels([]lolia.TunnelSummary{
		{Name: "tcp-selected", Type: "tcp"},
		{Name: "udp-selected", Type: "udp"},
	})
	// 按协议分组应得到两个分组标题和两条隧道喵~
	model.SetGroupBy("protocol")
	// 核对分组初始为展开状态喵~
	if model.RowCount() != 4 {
		// 初始行数错误会影响折叠验证喵~
		t.Fatalf("按协议分组初始行数 = %d，期望 4", model.RowCount())
	}
	// 取得第一行 TCP 分组标题喵~
	firstHeader := model.RowAt(0)
	// 核对初始标题带展开指示符喵~
	if firstHeader == nil || !firstHeader.isGroup || !strings.HasPrefix(firstHeader.groupTitle, "▾ ") {
		// 展开指示符缺失会降低分组可发现性喵~
		t.Fatalf("初始分组标题 = %+v", firstHeader)
	}
	// 切换第一行 TCP 分组为折叠状态喵~
	if !model.ToggleTunnelGroup(0) {
		// 合法分组标题行应能切换折叠喵~
		t.Fatalf("切换 TCP 分组折叠失败")
	}
	// 折叠后 TCP 组内隧道行被隐藏，总行数应减少一条喵~
	if model.RowCount() != 3 {
		// 折叠后行数不符合预期喵~
		t.Fatalf("折叠 TCP 分组后行数 = %d，期望 3", model.RowCount())
	}
	// 取得折叠后的 TCP 分组标题喵~
	collapsedHeader := model.RowAt(0)
	// 核对折叠标题带向右指示符喵~
	if collapsedHeader == nil || collapsedHeader.groupTitle != "▸ 协议：TCP（1）" {
		// 折叠指示符不正确会让用户困惑喵~
		t.Fatalf("折叠分组标题 = %+v", collapsedHeader)
	}
	// 筛选只剩 UDP 可见时，TCP 标题暂时消失但折叠状态应保存喵~
	model.SetFilter(loliaTunnelFilter{Query: "udp"})
	// UDP 分组含标题和一条隧道共两行喵~
	if model.RowCount() != 2 {
		// 筛选 UDP 后行数错误喵~
		t.Fatalf("筛选 UDP 后行数 = %d，期望 2", model.RowCount())
	}
	// 清空筛选后应恢复两个分组标题，且 TCP 标题仍处于折叠状态喵~
	model.SetFilter(loliaTunnelFilter{})
	// 核对筛选切换后保留了折叠状态喵~
	if model.RowCount() != 3 {
		// 筛选后折叠状态丢失喵~
		t.Fatalf("清空筛选后行数 = %d，期望 3", model.RowCount())
	}
	// 喵~防御：非分组标题行与越界索引不应切换折叠喵~
	if model.ToggleTunnelGroup(2) || model.ToggleTunnelGroup(999) || model.ToggleTunnelGroup(-1) {
		// 非法行不应改变任何分组状态喵~
		t.Fatalf("非分组标题行或越界行不应切换折叠")
	}
	// 再次切换 TCP 分组标题应恢复展开喵~
	if !model.ToggleTunnelGroup(0) {
		// 折叠中的标题行应能再次切换喵~
		t.Fatalf("再次切换 TCP 分组展开失败")
	}
	// 展开后应恢复两条分组标题和两条隧道共四行喵~
	if model.RowCount() != 4 {
		// 展开后行数错误喵~
		t.Fatalf("展开 TCP 分组后行数 = %d，期望 4", model.RowCount())
	}
	// 再次折叠 TCP 分组并切换分组维度，验证折叠状态会重置喵~
	if !model.ToggleTunnelGroup(0) {
		// 验证重置前需要先折叠成功喵~
		t.Fatalf("切换重置前折叠 TCP 分组失败")
	}
	// 切换到按节点分组喵~
	model.SetGroupBy("node")
	// 再切回按协议分组喵~
	model.SetGroupBy("protocol")
	// 切换分组维度后新维度应默认展开为四行喵~
	if model.RowCount() != 4 {
		// 旧折叠状态串到新分组维度会影响展示喵~
		t.Fatalf("切换分组维度后行数 = %d，期望 4", model.RowCount())
	}
}
