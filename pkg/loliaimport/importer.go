// Package loliaimport 把 Lolia 返回的标准 frpc 配置安全地转换为 frpmgr 配置喵~
package loliaimport

import (
	// crypto/sha256 用于给不适合直接放进文件名的隧道名生成稳定摘要喵~
	"crypto/sha256"
	// encoding/hex 用于把摘要转换成安全的文件名片段喵~
	"encoding/hex"
	// encoding/json 用于把隧道备注映射编码到受管配置元数据喵~
	"encoding/json"
	// fmt 用于构造包含上下文的错误消息喵~
	"fmt"
	// reflect 用于比较同一节点多条配置的连接参数是否一致喵~
	"reflect"
	// regexp 用于限定可安全作为 Windows 文件名一部分的隧道名喵~
	"regexp"
	// strconv 用于把节点 ID 转换成元数据和文件名片段喵~
	"strconv"
	// strings 用于清理输入并检查空值喵~
	"strings"

	// v1 提供 StoreConfig 等字段类型，供连接参数快照清空非连接字段喵~
	v1 "github.com/fatedier/frp/pkg/config/v1"

	// 这里引用 frpmgr 现有的配置模型，确保导入结果仍由原有服务层运行喵~
	"github.com/koho/frpmgr/pkg/config"
)

const (
	// TunnelMetadataKey 是配置中保存来源隧道名的元数据键喵~
	TunnelMetadataKey = "lolia_tunnel"
	// NodeMetadataKey 是配置中保存来源节点数字 ID 的元数据键喵~
	NodeMetadataKey = "lolia_node_id"
	// NodeNameMetadataKey 是配置中保存来源节点名称的元数据键喵~
	NodeNameMetadataKey = "lolia_node_name"
	// TunnelsMetadataKey 是配置中保存同节点隧道名列表的元数据键喵~
	TunnelsMetadataKey = "lolia_tunnels"
	// TunnelDisplayNamesMetadataKey 是配置中保存隧道名到可读备注映射的元数据键喵~
	TunnelDisplayNamesMetadataKey = "lolia_tunnel_display_names"
	// profilePrefix 是 Lolia 生成的 frpmgr 配置统一前缀喵~
	profilePrefix = "lolia-"
	// safeTunnelNamePattern 只允许小写字母、数字、下划线和连字符，避免路径歧义喵~
	safeTunnelNamePattern = `^[a-z0-9_-]{1,64}$`
)

// safeTunnelNameRegexp 是已编译的安全隧道名匹配器，避免每次导入重复编译喵~
var safeTunnelNameRegexp = regexp.MustCompile(safeTunnelNamePattern)

// BuildProfile 把标准 frpc TOML 转成 frpmgr 配置，并写入来源元数据喵~
func BuildProfile(standardTOML string, tunnelName string, displayName string) (*config.ClientConfig, error) {
	// 喵~防御：空隧道名无法稳定映射到本地配置，也不能安全地重复同步喵~
	normalizedTunnelName := strings.TrimSpace(tunnelName)
	if normalizedTunnelName == "" {
		// 返回明确错误而不是生成不可追踪的配置喵~
		return nil, fmt.Errorf("导入 Lolia 隧道失败：隧道名不能为空")
	}
	// 喵~防御：没有标准配置时不能凭空猜测服务器或认证参数喵~
	if strings.TrimSpace(standardTOML) == "" {
		// 拒绝空配置，避免生成无法启动的 profile 喵~
		return nil, fmt.Errorf("导入 Lolia 隧道失败：标准 frpc 配置为空")
	}
	// 复用 frpmgr 已依赖的 frp 配置解析器，保持字段兼容性喵~
	profile, err := unmarshalStandardConfig(standardTOML)
	// 喵~防御：解析失败时返回带隧道名的上下文，便于用户定位喵~
	if err != nil {
		// 不把可能包含令牌的原始 TOML 拼入错误喵~
		return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：无法解析标准 frpc 配置：%w", normalizedTunnelName, err)
	}
	// 喵~防御：第三方解析器异常时可能返回空结果，这里再做一次检查喵~
	if profile == nil {
		// 返回明确的空结果错误喵~
		return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：配置解析结果为空", normalizedTunnelName)
	}
	// 喵~防御：缺少服务器地址时现有 frpmgr 无法建立连接，必须拒绝导入喵~
	if strings.TrimSpace(profile.ServerAddress) == "" {
		// 提示用户重新从 Lolia 获取标准配置喵~
		return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置缺少 serverAddr", normalizedTunnelName)
	}
	// 喵~防御：端口必须在 TCP 端口范围内，避免保存后启动时才失败喵~
	if profile.ServerPort <= 0 || profile.ServerPort > 65535 {
		// 返回清晰的范围错误喵~
		return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：serverPort 必须在 1 到 65535 之间", normalizedTunnelName)
	}
	// 喵~防御：没有代理的配置无法承载 Lolia 隧道，拒绝把它当作成功导入喵~
	if len(profile.Proxies) == 0 {
		// 提示标准配置缺少 [[proxies]] 喵~
		return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置没有代理条目", normalizedTunnelName)
	}
	// 记录本配置内已出现的代理名，用于拒绝重名喵~
	proxyNames := make(map[string]struct{}, len(profile.Proxies))
	// 逐个检查代理的必要字段，避免把明显损坏的配置加入列表喵~
	for _, proxy := range profile.Proxies {
		// 喵~防御：nil 代理会让后续校验和保存发生空指针访问喵~
		if proxy == nil {
			// 返回配置损坏错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置包含空代理", normalizedTunnelName)
		}
		// 清理代理名两侧空白，保持和 frpmgr 的展示规则一致喵~
		proxy.Name = strings.TrimSpace(proxy.Name)
		// 喵~防御：frpmgr 的代理列表需要非空且唯一的名称喵~
		if proxy.Name == "" {
			// 拒绝缺少 name 的代理条目喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置中的代理缺少 name", normalizedTunnelName)
		}
		// 喵~防御：同名代理在 frp 中会冲突，提前给出明确错误喵~
		if _, exists := proxyNames[proxy.Name]; exists {
			// 返回重复代理名错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：代理名 %q 重复", normalizedTunnelName, proxy.Name)
		}
		// 记录已使用的代理名喵~
		proxyNames[proxy.Name] = struct{}{}
	}
	// 清理展示名两侧空白，避免配置列表出现难以辨认的空格喵~
	normalizedDisplayName := strings.TrimSpace(displayName)
	// 喵~防御：调用方没有给展示名时使用稳定的默认名称，保证配置列表可识别喵~
	if normalizedDisplayName == "" {
		// 使用隧道名生成默认展示名喵~
		normalizedDisplayName = DisplayName(normalizedTunnelName, "")
	}
	// 使用 frpmgr 原生配置名称字段，保持配置页展示方式不变喵~
	profile.ClientCommon.Name = normalizedDisplayName
	// 新导入的 Lolia 配置使用现代 TOML 格式，不改动普通配置的格式逻辑喵~
	profile.LegacyFormat = false
	// 默认允许现有 frpmgr 服务随开机自动启动，与普通新配置行为一致喵~
	profile.ManualStart = false
	// 喵~防御：清空自动删除策略，避免长期运行的 Lolia 配置被定时清理喵~
	profile.AutoDelete = config.AutoDelete{}
	// 长驻服务首次连接失败后应继续重试，而不是直接退出喵~
	profile.LoginFailExit = false
	// 喵~防御：nil map 无法写入来源元数据，先按需初始化喵~
	if profile.Metas == nil {
		// 创建只包含本配置元数据的新映射喵~
		profile.Metas = make(map[string]string)
	}
	// 写入来源隧道名，使重复同步能够识别并更新同一份配置喵~
	profile.Metas[TunnelMetadataKey] = normalizedTunnelName
	// 让 frpmgr 按当前规则补齐默认值，再返回给调用方保存喵~
	profile.Complete(false)
	// 返回可直接交给 frpmgr 配置列表的完整配置喵~
	return profile, nil
}

// TunnelSource 描述同一个 Lolia 节点下一条待合并隧道及其标准 frpc 配置喵~
type TunnelSource struct {
	// TunnelName 是 Lolia 隧道名称，也是幂等同步的业务键喵~
	TunnelName string
	// Remark 是用户可读的隧道备注，可为空喵~
	Remark string
	// StandardTOML 是 Lolia 配置接口返回的标准 frpc TOML 文本喵~
	StandardTOML string
}

// BuildNodeProfile 把同一节点的多条标准 frpc 配置合并成一个多代理 frpmgr 配置喵~
func BuildNodeProfile(nodeID int, nodeName string, tunnels []TunnelSource, displayName string) (*config.ClientConfig, error) {
	// 喵~防御：节点 ID 无效时无法稳定标识本地配置，也无法安全重复同步喵~
	if nodeID <= 0 {
		// 拒绝零值或负值，避免覆盖 lolia-node-0.conf 之类的共享文件喵~
		return nil, fmt.Errorf("导入 Lolia 节点失败：节点 ID 必须大于 0")
	}
	// 喵~防御：没有任何隧道时不能生成空 frpc 配置喵~
	if len(tunnels) == 0 {
		// 返回明确错误供界面提示用户选择隧道喵~
		return nil, fmt.Errorf("导入 Lolia 节点 %d 失败：没有选中任何隧道", nodeID)
	}
	// mergedProfile 保存第一条解析成功的配置，后续隧道把代理追加到其中喵~
	var mergedProfile *config.ClientConfig
	// seenTunnelNames 防止同一隧道被重复选中后生成重复代理喵~
	seenTunnelNames := make(map[string]struct{}, len(tunnels))
	// seenProxyNames 防止不同隧道配置中的代理重名喵~
	seenProxyNames := make(map[string]struct{})
	// tunnelNames 按用户选择顺序记录合并来源，供元数据展示与排查喵~
	tunnelNames := make([]string, 0, len(tunnels))
	// tunnelDisplayNames 保存隧道名到可读备注的映射，配置页只用于显示喵~
	tunnelDisplayNames := make(map[string]string, len(tunnels))
	// 逐条解析标准 frpc 配置，验证后再合并喵~
	for _, tunnelSource := range tunnels {
		// 清理隧道名两侧空白，保持与 Lolia 列表和元数据一致喵~
		normalizedTunnelName := strings.TrimSpace(tunnelSource.TunnelName)
		// 喵~防御：缺少隧道名时无法判断重复或追溯来源喵~
		if normalizedTunnelName == "" {
			// 返回带节点 ID 的错误，避免保存无来源配置喵~
			return nil, fmt.Errorf("导入 Lolia 节点 %d 失败：隧道名不能为空", nodeID)
		}
		// 喵~防御：同一条隧道重复提交会把代理重复写入同一服务喵~
		if _, exists := seenTunnelNames[normalizedTunnelName]; exists {
			// 返回重复隧道错误喵~
			return nil, fmt.Errorf("导入 Lolia 节点 %d 失败：隧道 %q 被重复选择", nodeID, normalizedTunnelName)
		}
		// 记录已处理的隧道名喵~
		seenTunnelNames[normalizedTunnelName] = struct{}{}
		// 记录用户为隧道填写的备注，供配置页显示可读名称喵~
		if remark := strings.TrimSpace(tunnelSource.Remark); remark != "" {
			// 空备注不写入映射，显示层会自动回退到原始隧道名喵~
			tunnelDisplayNames[normalizedTunnelName] = remark
		}
		// 喵~防御：空标准配置无法提供服务器或代理信息喵~
		if strings.TrimSpace(tunnelSource.StandardTOML) == "" {
			// 返回明确错误而不是继续合并空配置喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置为空", normalizedTunnelName)
		}
		// 复用 frpmgr 现有 frp 解析器读取该隧道的标准配置喵~
		profile, err := unmarshalStandardConfig(tunnelSource.StandardTOML)
		// 喵~防御：任意一条配置解析失败都会让整个节点合并失败，避免部分导入喵~
		if err != nil {
			// 不把原始 TOML 拼入错误，避免泄漏认证令牌喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：无法解析标准 frpc 配置：%w", normalizedTunnelName, err)
		}
		// 喵~防御：解析器异常可能返回空配置喵~
		if profile == nil {
			// 返回明确的空结果错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：配置解析结果为空", normalizedTunnelName)
		}
		// 喵~防御：没有 serverAddr 的配置无法连接 Lolia 节点喵~
		if strings.TrimSpace(profile.ServerAddress) == "" {
			// 返回缺少服务器地址错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置缺少 serverAddr", normalizedTunnelName)
		}
		// 喵~防御：serverPort 必须位于合法 TCP 端口范围喵~
		if profile.ServerPort <= 0 || profile.ServerPort > 65535 {
			// 返回端口范围错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：serverPort 必须在 1 到 65535 之间", normalizedTunnelName)
		}
		// 喵~防御：没有代理的配置无法承载所选隧道喵~
		if len(profile.Proxies) == 0 {
			// 返回缺少代理错误喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置没有代理条目", normalizedTunnelName)
		}
		// 喵~防御：带 start 白名单的配置合并后会意外禁用其他隧道，拒绝该情况喵~
		if len(profile.Start) > 0 {
			// 提示用户该配置无法安全合并喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准配置包含 start 白名单，无法安全合并", normalizedTunnelName)
		}
		// 逐个验证代理名称并收集到合并结果中喵~
		for _, proxy := range profile.Proxies {
			// 喵~防御：nil 代理会在后续保存或校验时触发空指针错误喵~
			if proxy == nil {
				// 返回损坏配置错误喵~
				return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置包含空代理", normalizedTunnelName)
			}
			// 清理代理名两侧空白，保持与 frpmgr 展示规则一致喵~
			proxy.Name = strings.TrimSpace(proxy.Name)
			// 喵~防御：缺少代理名时 frp 无法注册该隧道喵~
			if proxy.Name == "" {
				// 返回缺少代理名错误喵~
				return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：标准 frpc 配置中的代理缺少 name", normalizedTunnelName)
			}
			// 喵~防御：frp 不允许同一配置内代理重名，提前返回明确错误喵~
			if _, exists := seenProxyNames[proxy.Name]; exists {
				// 返回代理重名错误喵~
				return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：代理名 %q 重复", normalizedTunnelName, proxy.Name)
			}
			// 记录已使用的代理名喵~
			seenProxyNames[proxy.Name] = struct{}{}
		}
		// 第一条配置作为共享连接参数与日志设置的基准喵~
		if mergedProfile == nil {
			// 保存第一条配置，后续隧道只追加代理喵~
			mergedProfile = profile
			// 记录该隧道的名称喵~
			tunnelNames = append(tunnelNames, normalizedTunnelName)
			// 继续处理下一条隧道喵~
			continue
		}
		// 喵~防御：只有连接参数完全一致才能复用同一条 frpc 服务连接喵~
		if !connectionCompatible(mergedProfile.ClientCommon, profile.ClientCommon) {
			// 指出不兼容的隧道名，方便用户改选同一节点下的隧道喵~
			return nil, fmt.Errorf("导入 Lolia 隧道 %q 失败：节点连接参数与首条隧道不一致，不能合并到同一 frpc 服务", normalizedTunnelName)
		}
		// 追加该隧道的代理，使一条 frpc 服务承载多条隧道喵~
		mergedProfile.Proxies = append(mergedProfile.Proxies, profile.Proxies...)
		// 记录该隧道的名称喵~
		tunnelNames = append(tunnelNames, normalizedTunnelName)
	}
	// 喵~防御：循环未产生配置说明输入在异常状态下为空，返回错误喵~
	if mergedProfile == nil {
		// 防止后续 nil 访问喵~
		return nil, fmt.Errorf("导入 Lolia 节点 %d 失败：没有可合并的隧道配置", nodeID)
	}
	// 清理节点名两侧空白，便于生成稳定展示名与元数据喵~
	normalizedNodeName := strings.TrimSpace(nodeName)
	// 清理调用方传入的展示名喵~
	normalizedDisplayName := strings.TrimSpace(displayName)
	// 喵~防御：没有显式展示名时使用节点名或节点 ID 生成可读名称喵~
	if normalizedDisplayName == "" {
		// 调用统一的节点展示名规则喵~
		normalizedDisplayName = NodeDisplayName(nodeID, normalizedNodeName)
	}
	// 使用 frpmgr 原生配置名称字段，保持配置页展示方式不变喵~
	mergedProfile.ClientCommon.Name = normalizedDisplayName
	// 合并后的配置固定为现代 TOML，避免转换回旧 INI 丢字段喵~
	mergedProfile.LegacyFormat = false
	// 默认允许现有 frpmgr 服务随开机自动启动，与普通新配置行为一致喵~
	mergedProfile.ManualStart = false
	// 喵~防御：清空自动删除策略，避免长期运行的节点配置被定时清理喵~
	mergedProfile.AutoDelete = config.AutoDelete{}
	// 长驻服务首次连接失败后应继续重试，而不是直接退出喵~
	mergedProfile.LoginFailExit = false
	// 喵~防御：nil map 无法写入来源元数据，先按需初始化喵~
	if mergedProfile.Metas == nil {
		// 创建只包含本配置元数据的新映射喵~
		mergedProfile.Metas = make(map[string]string)
	}
	// 记录来源节点 ID，供重复同步识别同一份节点配置喵~
	mergedProfile.Metas[NodeMetadataKey] = strconv.Itoa(nodeID)
	// 喵~防御：节点名可能为空，只有非空时才写入元数据喵~
	if normalizedNodeName != "" {
		// 保存节点名，便于后续诊断配置来源喵~
		mergedProfile.Metas[NodeNameMetadataKey] = normalizedNodeName
	} else {
		// 清除旧节点名，避免留下与当前选择不一致的信息喵~
		delete(mergedProfile.Metas, NodeNameMetadataKey)
	}
	// 保存同节点隧道名列表，便于用户查看这份配置包含哪些隧道喵~
	mergedProfile.Metas[TunnelsMetadataKey] = strings.Join(tunnelNames, ",")
	// 保留旧单隧道字段的兼容标记，单隧道时写入来源隧道名喵~
	if len(tunnelNames) == 1 {
		// 让旧版检测逻辑也能识别单隧道导入结果喵~
		mergedProfile.Metas[TunnelMetadataKey] = tunnelNames[0]
	} else {
		// 多隧道配置不应把来源误报为单条隧道喵~
		delete(mergedProfile.Metas, TunnelMetadataKey)
	}
	// 把隧道名到可读备注的映射写入元数据，供配置页仅修改显示名喵~
	SetManagedTunnelDisplayNames(mergedProfile, tunnelDisplayNames)
	// 让 frpmgr 按当前规则补齐默认值，再返回给调用方保存喵~
	mergedProfile.Complete(false)
	// 返回可由 frpmgr 服务层直接运行的多代理配置喵~
	return mergedProfile, nil
}

// connectionCompatible 比较两条配置中真正影响 frpc 服务连接与代理身份的参数喵~
func connectionCompatible(first config.ClientCommon, second config.ClientCommon) bool {
	// 忽略日志、界面名称、自动删除等本地字段后比较完整连接设置喵~
	return reflect.DeepEqual(connectionSnapshot(first), connectionSnapshot(second))
}

// connectionSnapshot 复制连接相关公共字段并清空仅属于本地管理的字段喵~
func connectionSnapshot(common config.ClientCommon) config.ClientCommon {
	// 清空配置名称，它不影响 frpc 连接喵~
	common.Name = ""
	// 清空日志文件，它由 frpmgr 每个服务独立设置喵~
	common.LogFile = ""
	// 清空日志级别，避免日志偏好阻止同一节点合并喵~
	common.LogLevel = ""
	// 清空日志保留天数，避免日志偏好阻止同一节点合并喵~
	common.LogMaxDays = 0
	// 清空本地 Store 配置，它由 frpmgr 每个配置独立设置喵~
	common.Store = v1.StoreConfig{}
	// 清空客户端元数据，它不影响 frpc 的连接身份喵~
	common.Metas = nil
	// 清空手动启动标志，它只是 frpmgr 的本地服务策略喵~
	common.ManualStart = false
	// 清空自动删除策略，它只是 frpmgr 的本地服务策略喵~
	common.AutoDelete = config.AutoDelete{}
	// 清空旧格式标志，它只影响文件序列化方式喵~
	common.LegacyFormat = false
	// 清空启动白名单；调用方已在上层拒绝非空白名单喵~
	common.Start = nil
	// 返回仅保留连接相关字段的快照喵~
	return common
}

// NodeProfileFileName 为同一 Lolia 节点生成稳定且安全的本地配置文件名喵~
func NodeProfileFileName(nodeID int) (string, error) {
	// 喵~防御：无效节点 ID 不能生成会互相冲突的文件名喵~
	if nodeID <= 0 {
		// 返回参数错误喵~
		return "", fmt.Errorf("生成 Lolia 节点配置文件名失败：节点 ID 必须大于 0")
	}
	// 使用数字节点 ID 生成跨重启稳定的配置文件名喵~
	return profilePrefix + "node-" + strconv.Itoa(nodeID) + ".conf", nil
}

// NodeDisplayName 根据节点 ID 和节点名生成配置页可读名称喵~
func NodeDisplayName(nodeID int, nodeName string) string {
	// 清理节点名两侧空白，避免展示名出现无意义空格喵~
	normalizedNodeName := strings.TrimSpace(nodeName)
	// 优先使用用户可识别的节点名喵~
	if normalizedNodeName != "" {
		// 使用统一品牌前缀和节点名喵~
		return "Lolia · " + normalizedNodeName
	}
	// 没有节点名时退回节点 ID，保持配置可识别喵~
	return "Lolia · 节点 " + strconv.Itoa(nodeID)
}

// IsManagedNodeProfile 判断已有配置是否由指定 Lolia 节点同步而来喵~
func IsManagedNodeProfile(profile *config.ClientConfig, nodeID int) bool {
	// 喵~防御：nil 配置或空映射不能被视为已托管喵~
	if profile == nil || profile.Metas == nil {
		// 返回 false 让调用方走安全的新建或冲突检查流程喵~
		return false
	}
	// 只有来源节点 ID 完全匹配时才允许覆盖更新喵~
	return strings.TrimSpace(profile.Metas[NodeMetadataKey]) == strconv.Itoa(nodeID)
}

// unmarshalStandardConfig 调用 frp 解析器，并把第三方代码的 panic 转成普通错误喵~
func unmarshalStandardConfig(standardTOML string) (profile *config.ClientConfig, err error) {
	// 喵~防御：第三方解析器遇到异常输入可能 panic，导入入口必须恢复并转成错误喵~
	defer func() {
		// recover 只在发生 panic 时有值，正常返回时为 nil 喵~
		if recovered := recover(); recovered != nil {
			// 丢弃可能只完成一半的配置喵~
			profile = nil
			// 返回不包含原始配置内容的解析错误喵~
			err = fmt.Errorf("frp 配置解析器异常：%v", recovered)
		}
	}()
	// 复用 frpmgr 当前使用的解析与转换逻辑，避免维护另一套字段映射喵~
	profile, err = config.UnmarshalClientConf([]byte(standardTOML))
	// 返回解析结果与错误喵~
	return profile, err
}

// ProfileFileName 为一条 Lolia 隧道生成稳定且安全的本地配置文件名喵~
func ProfileFileName(tunnelName string) (string, error) {
	// 喵~防御：空隧道名无法生成稳定标识喵~
	normalizedTunnelName := strings.TrimSpace(tunnelName)
	if normalizedTunnelName == "" {
		// 返回参数错误喵~
		return "", fmt.Errorf("生成 Lolia 配置文件名失败：隧道名不能为空")
	}
	// 安全名称直接使用可读的隧道名，便于用户对照喵~
	if safeTunnelNameRegexp.MatchString(normalizedTunnelName) {
		// 加上统一前缀和 frpmgr 使用的 .conf 扩展名喵~
		return profilePrefix + normalizedTunnelName + ".conf", nil
	}
	// 喵~防御：含路径分隔符、大小写混合或过长名称不适合直接作为文件名，改用摘要喵~
	digest := sha256.Sum256([]byte(normalizedTunnelName))
	// 取前 16 个字节形成 32 位十六进制片段，既稳定又避免路径注入喵~
	digestSuffix := hex.EncodeToString(digest[:16])
	// 返回带统一前缀的摘要文件名喵~
	return profilePrefix + digestSuffix + ".conf", nil
}

// DisplayName 根据备注和隧道名生成配置页可读名称喵~
func DisplayName(tunnelName string, remark string) string {
	// 清理备注两侧空白，避免展示名出现无意义空格喵~
	normalizedRemark := strings.TrimSpace(remark)
	// 优先使用用户能识别的备注喵~
	if normalizedRemark != "" {
		// 使用统一品牌前缀和备注喵~
		return "Lolia · " + normalizedRemark
	}
	// 没有备注时退回隧道名，便于和 Lolia 面板对照喵~
	return "Lolia · " + strings.TrimSpace(tunnelName)
}

// IsManagedProfile 判断已有配置是否由指定 Lolia 隧道同步而来喵~
func IsManagedProfile(profile *config.ClientConfig, tunnelName string) bool {
	// 喵~防御：nil 配置或空映射不能被视为已托管喵~
	if profile == nil || profile.Metas == nil {
		// 返回 false 让调用方走安全的新建或冲突检查流程喵~
		return false
	}
	// 只有来源元数据与目标隧道名完全一致时才允许覆盖更新喵~
	return strings.TrimSpace(profile.Metas[TunnelMetadataKey]) == strings.TrimSpace(tunnelName)
}

// ManagedTunnelNames 返回受管 Lolia 配置包含的隧道名列表喵~
func ManagedTunnelNames(profile *config.ClientConfig) []string {
	// 喵~防御：nil 配置或空元数据没有可恢复的隧道名喵~
	if profile == nil || profile.Metas == nil {
		// 返回空列表让调用方安全跳过喵~
		return nil
	}
	// 优先读取多隧道列表字段喵~
	rawTunnelNames := strings.TrimSpace(profile.Metas[TunnelsMetadataKey])
	// 兼容旧配置只写入单隧道来源字段的情况喵~
	if rawTunnelNames == "" {
		// 回退到旧单隧道元数据喵~
		rawTunnelNames = strings.TrimSpace(profile.Metas[TunnelMetadataKey])
	}
	// 喵~防御：没有可解析的隧道名时返回空列表喵~
	if rawTunnelNames == "" {
		// 返回空列表而不是包含空字符串的切片喵~
		return nil
	}
	// 准备去重后的隧道名列表喵~
	tunnelNames := make([]string, 0)
	// 记录已经加入的名称，避免重复展示或重复计算状态喵~
	seenTunnelNames := make(map[string]struct{})
	// 逐个清理逗号分隔的隧道名喵~
	for _, rawTunnelName := range strings.Split(rawTunnelNames, ",") {
		// 清理两侧空白，兼容手工编辑过的注释头喵~
		tunnelName := strings.TrimSpace(rawTunnelName)
		// 喵~防御：空名称不加入结果喵~
		if tunnelName == "" {
			// 跳过空项喵~
			continue
		}
		// 喵~防御：重复名称只保留一次喵~
		if _, exists := seenTunnelNames[tunnelName]; exists {
			// 跳过重复项喵~
			continue
		}
		// 标记该名称已处理喵~
		seenTunnelNames[tunnelName] = struct{}{}
		// 追加清理后的隧道名喵~
		tunnelNames = append(tunnelNames, tunnelName)
	}
	// 返回清理后的隧道名列表喵~
	return tunnelNames
}

// ManagedTunnelDisplayNames 返回隧道名到可读备注的映射副本喵~
func ManagedTunnelDisplayNames(profile *config.ClientConfig) map[string]string {
	// 准备始终返回可安全读写的空映射喵~
	displayNames := make(map[string]string)
	// 喵~防御：nil 配置或空元数据没有备注映射喵~
	if profile == nil || profile.Metas == nil {
		// 返回空映射让调用方直接查询喵~
		return displayNames
	}
	// 读取 JSON 形式的隧道备注映射喵~
	rawDisplayNames := strings.TrimSpace(profile.Metas[TunnelDisplayNamesMetadataKey])
	// 喵~防御：没有映射数据时直接返回空映射喵~
	if rawDisplayNames == "" {
		// 返回空映射让显示层回退原始名称喵~
		return displayNames
	}
	// 准备接收 JSON 解码结果喵~
	var decodedDisplayNames map[string]string
	// 喵~防御：损坏的备注映射不影响其他元数据，解码失败时回退原始名称喵~
	if err := json.Unmarshal([]byte(rawDisplayNames), &decodedDisplayNames); err != nil {
		// 返回空映射而不是把损坏内容当成显示名喵~
		return displayNames
	}
	// 逐个清理映射的键和值，避免空白污染显示结果喵~
	for rawTunnelName, rawDisplayName := range decodedDisplayNames {
		// 清理隧道名两侧空白喵~
		tunnelName := strings.TrimSpace(rawTunnelName)
		// 清理备注两侧空白喵~
		displayName := strings.TrimSpace(rawDisplayName)
		// 喵~防御：空名称或空备注不能覆盖原始隧道名喵~
		if tunnelName == "" || displayName == "" {
			// 跳过无效项喵~
			continue
		}
		// 保存清理后的可读备注喵~
		displayNames[tunnelName] = displayName
	}
	// 返回清理后的映射副本喵~
	return displayNames
}

// SetManagedTunnelDisplayNames 把隧道名到可读备注的映射编码进配置元数据喵~
func SetManagedTunnelDisplayNames(profile *config.ClientConfig, displayNames map[string]string) {
	// 喵~防御：nil 配置不能写入元数据喵~
	if profile == nil {
		// 直接返回避免空指针访问喵~
		return
	}
	// 清理空键空值，避免把无效内容写入注释头喵~
	cleanedDisplayNames := make(map[string]string, len(displayNames))
	// 逐个检查调用方传入的备注映射喵~
	for rawTunnelName, rawDisplayName := range displayNames {
		// 清理隧道名两侧空白喵~
		tunnelName := strings.TrimSpace(rawTunnelName)
		// 清理备注两侧空白喵~
		displayName := strings.TrimSpace(rawDisplayName)
		// 喵~防御：空名称或空备注不写入映射喵~
		if tunnelName == "" || displayName == "" {
			// 跳过无效项喵~
			continue
		}
		// 保存清理后的映射项喵~
		cleanedDisplayNames[tunnelName] = displayName
	}
	// 喵~防御：元数据映射可能尚未初始化喵~
	if profile.Metas == nil {
		// 需要写入时再初始化，避免对普通配置产生副作用喵~
		profile.Metas = make(map[string]string)
	}
	// 喵~防御：没有有效备注时删除旧映射，避免显示过期名称喵~
	if len(cleanedDisplayNames) == 0 {
		// 清除旧的备注映射喵~
		delete(profile.Metas, TunnelDisplayNamesMetadataKey)
		// 返回等待后续同步写入新映射喵~
		return
	}
	// 把备注映射编码为单行 JSON 以便写入注释头喵~
	encodedDisplayNames, err := json.Marshal(cleanedDisplayNames)
	// 喵~防御：编码失败时删除旧映射，回退到原始隧道名喵~
	if err != nil {
		// 清除旧的备注映射喵~
		delete(profile.Metas, TunnelDisplayNamesMetadataKey)
		// 返回避免写入不可解析内容喵~
		return
	}
	// 保存 JSON 映射字符串供标准配置注释头持久化喵~
	profile.Metas[TunnelDisplayNamesMetadataKey] = string(encodedDisplayNames)
}
