package loliaimport

import "testing"

// mergeCompatTOML 生成同一节点下用于验证连接默认项差异的一条标准隧道配置喵~
func mergeCompatTOML(tunnelName string, loginFailExit string) string {
	// 使用相同服务器、端口与令牌，只改变本地运行策略字段喵~
	return `serverAddr = "node.example.com"
serverPort = 7000
auth.method = "token"
auth.token = "token-for-test"
loginFailExit = ` + loginFailExit + `

[[proxies]]
name = "` + tunnelName + `"
type = "tcp"
localIP = "127.0.0.1"
localPort = 8080
remotePort = 6000
`
}

// TestBuildNodeProfileMergesSameNodeConnectionVariants 验证同节点隧道的本地默认项不同时仍可合并喵~
func TestBuildNodeProfileMergesSameNodeConnectionVariants(t *testing.T) {
	// 构造同一节点两条仅在 loginFailExit 上不同的隧道配置喵~
	profile, err := BuildNodeProfile(7, "测试节点", []TunnelSource{
		// 第一条隧道要求登录失败时退出喵~
		{TunnelName: "tcp-one", StandardTOML: mergeCompatTOML("tcp-one", "true")},
		// 第二条隧道设置不同的登录失败策略喵~
		{TunnelName: "tcp-two", StandardTOML: mergeCompatTOML("tcp-two", "false")},
	}, "")
	// 喵~防御：误报不一致会让同节点增量启动失败，测试必须发现该回归喵~
	if err != nil {
		// 报告合并错误喵~
		t.Fatalf("同节点隧道应可合并，但返回错误：%v", err)
	}
	// 核对两条代理都进入同一个节点配置喵~
	if len(profile.Proxies) != 2 {
		// 缺少代理说明增量合并丢失了隧道喵~
		t.Fatalf("合并后的代理数量 = %d，期望 2", len(profile.Proxies))
	}
	// 核对合并后的本地策略统一为长驻服务设置喵~
	if profile.LoginFailExit {
		// 长驻节点服务不应在登录失败后直接退出喵~
		t.Fatalf("合并后 LoginFailExit = true，期望 false")
	}
}
