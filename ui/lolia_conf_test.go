// 本文件验证 Lolia 受管配置经过普通 Conf.Save 路径后仍是原版 frpc 可读的标准 TOML 喵~
package ui

import (
	// os 用于在独立临时目录创建 profiles 并读写配置喵~
	"os"
	// strings 用于确认文件中没有 frpmgr 私有块并包含 Lolia 注释头喵~
	"strings"
	// testing 提供 Go 单元测试框架喵~
	"testing"

	// frpconfig 使用原版 frp 配置加载器验证严格模式喵~
	frpconfig "github.com/fatedier/frp/pkg/config"
	// validation 使用原版 frp 校验逻辑确认配置可运行喵~
	"github.com/fatedier/frp/pkg/config/v1/validation"

	// config 是 frpmgr 现有配置加载器喵~
	"github.com/koho/frpmgr/pkg/config"
	// loliaimport 提供节点合并与元数据恢复入口喵~
	"github.com/koho/frpmgr/pkg/loliaimport"
)

// TestConfSaveManagedLoliaProfileWritesStandardTOML 验证受管配置保存不走 frpmgr 私有字段喵~
func TestConfSaveManagedLoliaProfileWritesStandardTOML(t *testing.T) {
	// 保存测试前工作目录，避免污染项目文件喵~
	originalWorkingDir, err := os.Getwd()
	// 喵~防御：无法取得当前目录时不能安全切换工作目录喵~
	if err != nil {
		// 报告测试环境错误喵~
		t.Fatalf("获取当前目录失败：%v", err)
	}
	// 使用独立临时目录隔离 profiles 与配置内容喵~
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
	// 创建 frpmgr 配置目录喵~
	if err = os.MkdirAll("profiles", 0o755); err != nil {
		// 报告目录创建错误喵~
		t.Fatalf("创建 profiles 目录失败：%v", err)
	}
	// 准备一份 Lolia 接口风格的标准 frpc TOML 喵~
	standardTOML := `serverAddr = "node.example.com"
serverPort = 7000
auth.method = "token"
auth.token = "tunnel-token-for-test"

[[proxies]]
name = "tcp-one"
type = "tcp"
localIP = "127.0.0.1"
localPort = 8080
remotePort = 6000
`
	// 构造同节点单隧道配置，验证 Conf.Save 集成链路喵~
	profile, err := loliaimport.BuildNodeProfile(7, "测试节点", []loliaimport.TunnelSource{
		// 使用稳定业务键和标准配置喵~
		{TunnelName: "tcp-one", Remark: "测试隧道", StandardTOML: standardTOML},
	}, "")
	// 喵~防御：节点配置构建失败时不能继续验证保存喵~
	if err != nil {
		// 报告构建错误喵~
		t.Fatalf("BuildNodeProfile 返回错误：%v", err)
	}
	// 使用与同步时一致的节点级文件名喵~
	conf := NewConf(PathOfConf("lolia-node-7.conf"), profile)
	// 走普通 Conf.Save 路径，验证受管配置分支喵~
	if err = conf.Save(); err != nil {
		// 报告保存错误喵~
		t.Fatalf("Conf.Save 返回错误：%v", err)
	}
	// 读取实际写出的文件内容喵~
	writtenBytes, err := os.ReadFile(conf.Path)
	// 喵~防御：保存成功后文件必须可读喵~
	if err != nil {
		// 报告读取错误喵~
		t.Fatalf("读取保存后的配置失败：%v", err)
	}
	// 喵~防御：原版 frpc 严格模式不能接受 frpmgr 私有块喵~
	if strings.Contains(string(writtenBytes), "[frpmgr]") {
		// 私有块泄漏会使原版 frpc 拒绝配置喵~
		t.Fatalf("受管 Lolia 配置中不应出现 [frpmgr] 私有块")
	}
	// 核对注释头恢复了节点来源信息喵~
	if !strings.Contains(string(writtenBytes), "# lolia-node-id: 7") {
		// 缺少注释头会导致重新加载后无法恢复节点来源喵~
		t.Fatalf("受管配置缺少 lolia-node-id 注释头")
	}
	// 核对配置仍包含原版 frpc 的代理表喵~
	if !strings.Contains(string(writtenBytes), "[[proxies]]") {
		// 缺少代理表说明标准配置未正确写入喵~
		t.Fatalf("受管配置缺少 [[proxies]] 表")
	}
	// 用 frpmgr 普通加载器读取纯标准配置喵~
	loaded, err := config.UnmarshalClientConf(writtenBytes)
	// 喵~防御：加载失败说明写出格式与 frpmgr 不兼容喵~
	if err != nil {
		// 报告加载错误喵~
		t.Fatalf("frpmgr 加载纯标准配置失败：%v", err)
	}
	// 纯标准 TOML 不包含 frpmgr 展示名，需要由注释头恢复喵~
	if !loliaimport.ApplyManagedMetadata(loaded, conf.Path) {
		// 注释头无法恢复时界面展示名和元数据会丢失喵~
		t.Fatalf("ApplyManagedMetadata 未恢复受管 Lolia 元数据")
	}
	// 核对恢复后的展示名符合节点命名规则喵~
	if loaded.Name() != "Lolia · 测试节点" {
		// 展示名错误会使用户难以辨认配置来源喵~
		t.Fatalf("恢复后的配置名称 = %q", loaded.Name())
	}
	// 用原版 frp 严格模式加载保存后的文件喵~
	strictCommon, strictProxies, strictVisitors, _, strictErr := frpconfig.LoadClientConfig(conf.Path, true)
	// 喵~防御：原版严格模式加载失败说明配置包含不被原版接受的字段喵~
	if strictErr != nil {
		// 报告严格加载错误喵~
		t.Fatalf("原版 frp 严格模式加载失败：%v", strictErr)
	}
	// 用原版 frp 校验逻辑确认代理配置有效喵~
	if _, validateErr := validation.ValidateAllClientConfig(strictCommon, strictProxies, strictVisitors, nil); validateErr != nil {
		// 报告校验错误喵~
		t.Fatalf("原版 frp 校验失败：%v", validateErr)
	}
	// 核对严格加载后保留服务器地址喵~
	if strictCommon.ServerAddr != "node.example.com" {
		// 服务器地址错误会导致 frpc 连接错误节点喵~
		t.Fatalf("严格加载后的服务器地址 = %q", strictCommon.ServerAddr)
	}
	// 核对只写入一条代理，未意外丢字段喵~
	if len(strictProxies) != 1 {
		// 代理数量错误会影响隧道转发喵~
		t.Fatalf("严格加载后的代理数量 = %d，期望 1", len(strictProxies))
	}
}
