// 本文件验证配置页代理表只替换显示名而保留原始 frpc 代理名喵~
package ui

import (
	// testing 提供 Go 单元测试框架喵~
	"testing"

	// config 提供 frpmgr 配置模型喵~
	"github.com/koho/frpmgr/pkg/config"
	// loliaimport 提供受管 Lolia 配置的备注元数据读写喵~
	"github.com/koho/frpmgr/pkg/loliaimport"
)

// TestProxyModelUsesLoliaDisplayName 验证配置页显示隧道备注但底层代理名不变喵~
func TestProxyModelUsesLoliaDisplayName(t *testing.T) {
	// 构造包含两条 Lolia 代理的配置喵~
	profile := &config.ClientConfig{
		Proxies: []*config.Proxy{
			{BaseProxyConf: config.BaseProxyConf{Name: "hex-first", Type: "tcp"}},
			{BaseProxyConf: config.BaseProxyConf{Name: "hex-second", Type: "udp"}},
		},
	}
	// 写入受管节点和隧道来源元数据喵~
	profile.Metas = map[string]string{
		loliaimport.NodeMetadataKey:    "49",
		loliaimport.TunnelsMetadataKey: "hex-first,hex-second",
	}
	// 只给第一条隧道写入可读备注，第二条用于验证回退原始名喵~
	loliaimport.SetManagedTunnelDisplayNames(profile, map[string]string{"hex-first": "I3-RDP"})
	// 创建配置对象并加载代理模型喵~
	model := NewProxyModel(&Conf{Data: profile})
	// 喵~防御：两条代理都应生成展示行喵~
	if len(model.items) != 2 {
		// 代理行数量错误会影响配置页展示喵~
		t.Fatalf("代理行数量 = %d，期望 2", len(model.items))
	}
	// 第一条代理的展示名应为 Lolia 备注喵~
	if model.items[0].DisplayName != "I3-RDP" {
		// 备注映射未生效会让用户继续看到服务器下发的代理名喵~
		t.Fatalf("第一条代理展示名 = %q，期望 %q", model.items[0].DisplayName, "I3-RDP")
	}
	// 第一条代理的原始 frpc 名必须保持不变喵~
	if model.items[0].Name != "hex-first" {
		// 改动原始代理名会破坏 frpc 隧道注册喵~
		t.Fatalf("第一条代理原始名 = %q，期望 %q", model.items[0].Name, "hex-first")
	}
	// 第二条没有备注的代理应回退到原始隧道名喵~
	if model.items[1].DisplayName != "hex-second" {
		// 空备注不应显示为空白或错误名称喵~
		t.Fatalf("第二条代理展示名 = %q，期望 %q", model.items[1].DisplayName, "hex-second")
	}
	// 模拟编辑后刷新行，展示名不应被原始名覆盖喵~
	model.Reset(0)
	// 核对刷新后仍显示 Lolia 备注喵~
	if model.items[0].DisplayName != "I3-RDP" {
		// 刷新行后丢失备注会让编辑后的配置页回退为原始名喵~
		t.Fatalf("刷新后第一条代理展示名 = %q，期望 %q", model.items[0].DisplayName, "I3-RDP")
	}
	// 核对重名检查仍然基于原始 frpc 代理名喵~
	if !model.HasName("hex-first") || model.HasName("I3-RDP") {
		// 显示名不应进入真实代理名校验喵~
		t.Fatalf("代理名检查结果异常：HasName(hex-first)=%v，HasName(I3-RDP)=%v", model.HasName("hex-first"), model.HasName("I3-RDP"))
	}
}
