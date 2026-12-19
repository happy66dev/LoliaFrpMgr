package ui

import (
	"fmt"
	"testing"

	"github.com/koho/frpmgr/pkg/config"
	"github.com/koho/frpmgr/pkg/consts"
	"github.com/koho/frpmgr/pkg/loliaimport"
)

// loliaLocalStateTestTOML 生成同一测试节点的标准 frpc 代理配置喵~
func loliaLocalStateTestTOML(name string, tunnelType string, localPort int, remotePort int) string {
	// 使用与 Lolia 接口一致的纯标准 frpc TOML 字段喵~
	return fmt.Sprintf(`serverAddr = "node.example.com"
serverPort = 7000
auth.method = "token"
auth.token = "tunnel-token-for-test"

[[proxies]]
name = %q
type = %q
localIP = "127.0.0.1"
localPort = %d
remotePort = %d
`, name, tunnelType, localPort, remotePort)
}

// TestLoliaLocalTunnelStatesByProxy 验证本机隧道状态按当前映射本身而非配置节点级状态计算喵~
func TestLoliaLocalTunnelStatesByProxy(t *testing.T) {
	// 构造同一节点下两条受管隧道喵~
	profile, err := loliaimport.BuildNodeProfile(7, "测试节点", []loliaimport.TunnelSource{
		// 第一条 TCP 隧道喵~
		{TunnelName: "tcp-one", StandardTOML: loliaLocalStateTestTOML("tcp-one", "tcp", 8080, 6000)},
		// 第二条 UDP 隧道喵~
		{TunnelName: "udp-one", StandardTOML: loliaLocalStateTestTOML("udp-one", "udp", 5353, 6001)},
	}, "")
	// 喵~防御：测试夹具构造失败时直接停止喵~
	if err != nil {
		// 报告夹具错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 创建正在运行的受管配置喵~
	conf := &Conf{Path: PathOfConf("lolia-node-7.conf"), State: consts.ConfigStateStarted, Data: profile}
	// 配置服务运行时两条映射都算本机正在跑喵~
	states := buildLocalTunnelStatesFromConfs([]*Conf{conf})
	// 核对初态两条隧道都是本机运行喵~
	if len(states) != 2 || states["tcp-one"] != loliaLocalTunnelRunning || states["udp-one"] != loliaLocalTunnelRunning {
		// 初态错误会让徽标从一开始就误导主人喵~
		t.Fatalf("初始本机状态 = %#v，期望两条隧道均为运行", states)
	}
	// 将配置中的第一条代理移除，模拟配置页删除单个映射喵~
	if len(profile.Proxies) != 2 || profile.Proxies[0].Name != "tcp-one" {
		// 喵~防御：夹具顺序变化时先让测试失败，避免误删喵~
		t.Fatalf("测试代理夹具顺序异常：%+v", profile.Proxies)
	}
	profile.DeleteProxy(0)
	// 删除映射后旧元数据可能仍保留隧道名，但本机状态应以实际代理为准喵~
	states = buildLocalTunnelStatesFromConfs([]*Conf{conf})
	// 核对已删除隧道不再被标记本机运行喵~
	if _, exists := states["tcp-one"]; exists {
		// 已删除映射不应继续覆盖隧道页徽标喵~
		t.Fatalf("删除 tcp-one 代理后仍存在本机状态：%#v", states)
	}
	// 核对未删除的隧道仍保持运行喵~
	if states["udp-one"] != loliaLocalTunnelRunning {
		// 删除其他映射不应影响剩余映射的本机状态喵~
		t.Fatalf("删除 tcp-one 后 udp-one 状态 = %v，期望运行", states["udp-one"])
	}
	// 将剩余代理置为禁用，模拟配置页禁用单个映射喵~
	profile.Proxies[0].Disabled = true
	states = buildLocalTunnelStatesFromConfs([]*Conf{conf})
	// 禁用的映射虽然有本地配置，但未参与运行喵~
	if states["udp-one"] != loliaLocalTunnelStopped {
		// 禁用映射不能继续显示本机正在跑喵~
		t.Fatalf("禁用 udp-one 后状态 = %v，期望已导入未启动", states["udp-one"])
	}
	// 重新启用映射后应恢复本机运行状态喵~
	profile.Proxies[0].Disabled = false
	states = buildLocalTunnelStatesFromConfs([]*Conf{conf})
	// 核对重新启用后的本机状态喵~
	if states["udp-one"] != loliaLocalTunnelRunning {
		// 重新启用映射应恢复本机运行徽标喵~
		t.Fatalf("重新启用 udp-one 后状态 = %v，期望运行", states["udp-one"])
	}
	// 配置服务停止后每条剩余映射都应为已导入未启动喵~
	conf.State = consts.ConfigStateStopped
	states = buildLocalTunnelStatesFromConfs([]*Conf{conf})
	// 核对配置停止后的本机状态喵~
	if states["udp-one"] != loliaLocalTunnelStopped {
		// 配置停止时映射不应显示本机运行喵~
		t.Fatalf("配置停止后 udp-one 状态 = %v，期望已导入未启动", states["udp-one"])
	}
	// 准备验证非 Lolia 普通配置不参与受管状态计算喵~
	normalConf := &Conf{State: consts.ConfigStateStarted, Data: &config.ClientConfig{}}
	// 传入额外普通配置不应影响结果喵~
	states = buildLocalTunnelStatesFromConfs([]*Conf{conf, normalConf})
	// 核对普通配置没有给 Lolia 隧道新增本地状态喵~
	if states["udp-one"] != loliaLocalTunnelStopped || len(states) != 1 {
		// 普通配置不应被当作 Lolia 受管配置喵~
		t.Fatalf("含普通配置时本机状态 = %#v", states)
	}
}

// TestExportableConfsSkipLolia 验证导出配置时会跳过 Lolia 受管配置并保留普通配置喵~
func TestExportableConfsSkipLolia(t *testing.T) {
	// 构造一个合法的 Lolia 受管配置作为导出过滤测试对象喵~
	managedProfile, err := loliaimport.BuildNodeProfile(7, "测试节点", []loliaimport.TunnelSource{
		// 使用一份标准代理配置喵~
		{TunnelName: "tcp-one", StandardTOML: loliaLocalStateTestTOML("tcp-one", "tcp", 8080, 6000)},
	}, "")
	// 喵~防御：测试夹具构造失败时直接停止喵~
	if err != nil {
		// 报告夹具错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 准备受管配置和普通原版配置喵~
	managedConf := &Conf{Path: PathOfConf("lolia-node-7.conf"), Data: managedProfile}
	normalConf := &Conf{Path: PathOfConf("normal.conf"), Data: &config.ClientConfig{}}
	// 过滤 nil、受管配置和普通配置喵~
	exported := exportableConfs([]*Conf{nil, managedConf, normalConf})
	// 核对只剩普通配置喵~
	if len(exported) != 1 || exported[0] != normalConf {
		// 导出列表错误会把 Lolia 受管配置带入 ZIP喵~
		t.Fatalf("可导出配置 = %#v，期望仅普通配置", exported)
	}
	// 只存在 Lolia 受管配置时导出列表应为空喵~
	onlyManaged := exportableConfs([]*Conf{managedConf})
	// 核对没有可导出的普通配置喵~
	if len(onlyManaged) != 0 {
		// 全为 Lolia 配置时应提示没有可导出的普通配置喵~
		t.Fatalf("全为 Lolia 配置时的可导出列表 = %#v，期望空", onlyManaged)
	}
}

// TestCountLoliaActiveProxySelection 验证隧道级停止计划只统计启用的所选映射与其他启用映射喵~
func TestCountLoliaActiveProxySelection(t *testing.T) {
	// 构造同一节点两条启用映射的受管配置喵~
	profile, err := loliaimport.BuildNodeProfile(7, "测试节点", []loliaimport.TunnelSource{
		// 第一条 TCP 隧道喵~
		{TunnelName: "tcp-one", StandardTOML: loliaLocalStateTestTOML("tcp-one", "tcp", 8080, 6000)},
		// 第二条 UDP 隧道喵~
		{TunnelName: "udp-one", StandardTOML: loliaLocalStateTestTOML("udp-one", "udp", 5353, 6001)},
	}, "")
	// 喵~防御：测试夹具构造失败时直接停止喵~
	if err != nil {
		// 报告夹具错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 只选中第一条启用映射时，应有一条未选中启用映射保留喵~
	selectedOne := map[string]struct{}{"tcp-one": {}}
	// 统计选中的启用数和未选中的启用数喵~
	activeSelected, activeRemaining := countLoliaActiveProxySelection(profile.Proxies, selectedOne)
	// 核对部分停止时不会停整个服务喵~
	if activeSelected != 1 || activeRemaining != 1 {
		// 统计错误会误停其他隧道喵~
		t.Fatalf("只选第一条时 activeSelected=%d activeRemaining=%d，期望 1/1", activeSelected, activeRemaining)
	}
	// 同时选中全部启用映射时应没有其他启用映射剩余喵~
	selectedBoth := map[string]struct{}{"tcp-one": {}, "udp-one": {}}
	// 统计全选时的启用数量喵~
	activeSelected, activeRemaining = countLoliaActiveProxySelection(profile.Proxies, selectedBoth)
	// 核对全选只停止服务而非禁用所有映射喵~
	if activeSelected != 2 || activeRemaining != 0 {
		// 全选统计错误会影响最后一条的停止策略喵~
		t.Fatalf("全选时 activeSelected=%d activeRemaining=%d，期望 2/0", activeSelected, activeRemaining)
	}
	// 禁用一个未选中映射后该禁用映射不应再算作启用剩余喵~
	profile.Proxies[1].Disabled = true
	// 再次统计只选第一条时的启用情况喵~
	activeSelected, activeRemaining = countLoliaActiveProxySelection(profile.Proxies, selectedOne)
	// 核对接管禁用映射不会阻止只禁用所选隧道喵~
	if activeSelected != 1 || activeRemaining != 0 {
		// 已禁用映射不应算作其他启用映射喵~
		t.Fatalf("其他代理禁用时 activeSelected=%d activeRemaining=%d，期望 1/0", activeSelected, activeRemaining)
	}
}

// TestLoliaAllowsDisablingAllProxies 验证 Lolia 受管配置允许禁用到没有可用映射，普通配置仍保留保护喵~
func TestLoliaAllowsDisablingAllProxies(t *testing.T) {
	// 构造一个 Lolia 受管配置作为“允许全部禁用”的样例喵~
	profile, err := loliaimport.BuildNodeProfile(7, "测试节点", []loliaimport.TunnelSource{
		// 使用一条标准代理配置喵~
		{TunnelName: "tcp-one", StandardTOML: loliaLocalStateTestTOML("tcp-one", "tcp", 8080, 6000)},
	}, "")
	// 喵~防御：测试夹具构造失败时直接停止喵~
	if err != nil {
		// 报告夹具错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 准备受管配置和普通配置喵~
	managedConf := &Conf{Path: PathOfConf("lolia-node-7.conf"), Data: profile}
	normalConf := &Conf{Data: &config.ClientConfig{}}
	// 核对 Lolia 受管配置不应被原版保护拦截喵~
	if shouldBlockDisablingAllProxies(managedConf) {
		// 受管配置应允许全部禁用喵~
		t.Fatalf("Lolia 受管配置不应被“不能禁用全部映射”保护拦截")
	}
	// 核对普通配置仍保留原版保护喵~
	if !shouldBlockDisablingAllProxies(normalConf) {
		// 普通配置行为不应改变喵~
		t.Fatalf("普通 frp 配置应保留“不能禁用全部映射”保护")
	}
}
