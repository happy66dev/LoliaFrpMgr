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

	// lolia 提供节点与令牌模型喵~
	"github.com/koho/frpmgr/pkg/lolia"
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
