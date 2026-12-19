// 本文件负责写出不含 frpmgr 私有字段的原版 frpc 标准 TOML 喵~
package loliaimport

import (
	// bufio 用于逐行读取配置文件头部的管理注释喵~
	"bufio"
	// encoding/json 用于把 frp v1 配置转换为 TOML 可编码的通用映射喵~
	"encoding/json"
	// fmt 用于构造清晰的文件读写错误喵~
	"fmt"
	// os 用于读取和写入配置文件喵~
	"os"
	// strconv 用于解析头部中的节点 ID 喵~
	"strconv"
	// strings 用于处理头部前缀和清理换行喵~
	"strings"

	// v1 是原版 frp 的标准客户端配置类型喵~
	v1 "github.com/fatedier/frp/pkg/config/v1"
	// toml 用于把标准 frp 配置编码成原版 frpc 可读取的 TOML 喵~
	"github.com/pelletier/go-toml/v2"

	// frpmgr 配置模型用于接收界面与编辑器产生的配置对象喵~
	"github.com/koho/frpmgr/pkg/config"
)

const (
	// managedHeaderMarker 是 LoliaFrpMgr 管理文件的注释标记喵~
	managedHeaderMarker = "# Managed by LoliaFrpMgr"
	// headerNodeIDPrefix 是保存节点数字 ID 的注释前缀喵~
	headerNodeIDPrefix = "# lolia-node-id: "
	// headerNodeNamePrefix 是保存节点名称的注释前缀喵~
	headerNodeNamePrefix = "# lolia-node-name: "
	// headerDisplayNamePrefix 是保存配置展示名的注释前缀喵~
	headerDisplayNamePrefix = "# lolia-display-name: "
	// headerTunnelsPrefix 是保存隧道名列表的注释前缀喵~
	headerTunnelsPrefix = "# lolia-tunnels: "
	// headerTunnelDisplayNamesPrefix 是保存隧道名到可读备注映射的注释前缀喵~
	headerTunnelDisplayNamesPrefix = "# lolia-tunnel-display-names: "
)

// ManagedMetadata 是从标准 frpc 配置文件头部恢复出的 Lolia 管理信息喵~
type ManagedMetadata struct {
	// NodeID 是 Lolia 节点数字 ID 喵~
	NodeID int
	// NodeName 是 Lolia 节点名称喵~
	NodeName string
	// DisplayName 是 frpmgr 配置页显示的名称喵~
	DisplayName string
	// TunnelNames 是该配置包含的隧道名列表喵~
	TunnelNames []string
	// TunnelDisplayNames 是隧道名到可读备注的映射喵~
	TunnelDisplayNames map[string]string
}

// WriteStandardTOML 把合并后的配置写成原版 frpc 严格模式可读取的纯标准 TOML 喵~
func WriteStandardTOML(profile *config.ClientConfig, path string) error {
	// 喵~防御：nil 配置无法写出有意义的文件喵~
	if profile == nil {
		// 返回参数错误喵~
		return fmt.Errorf("写入标准 frpc 配置失败：配置为空")
	}
	// 喵~防御：空路径不能作为配置落盘位置喵~
	if strings.TrimSpace(path) == "" {
		// 返回参数错误喵~
		return fmt.Errorf("写入标准 frpc 配置失败：路径不能为空")
	}
	// 使用 frp 原版 ClientConfig 作为输出模型，避免写入 frpmgr 私有块喵~
	standardConfig := v1.ClientConfig{ClientCommonConfig: config.ClientCommonToV1(&profile.ClientCommon)}
	// 逐个转换代理，保留原始隧道名称与类型喵~
	for _, proxy := range profile.Proxies {
		// 喵~防御：nil 代理会在转换时触发空指针访问喵~
		if proxy == nil {
			// 返回损坏配置错误喵~
			return fmt.Errorf("写入标准 frpc 配置失败：包含空代理")
		}
		// 喵~防御：Lolia 隧道导入只产生代理，不把 visitor 混入节点服务喵~
		if proxy.IsVisitor() {
			// 返回不支持的 visitor 错误喵~
			return fmt.Errorf("写入标准 frpc 配置失败：不支持 visitor 代理 %q", proxy.Name)
		}
		// 复用 frpmgr 已有的字段转换，保持与普通 frp 配置完全一致喵~
		typedProxies, err := config.ClientProxyToV1(proxy)
		// 喵~防御：代理转换失败时停止写入，避免生成半截配置喵~
		if err != nil {
			// 返回带代理名的转换错误喵~
			return fmt.Errorf("写入标准 frpc 配置失败：代理 %q 转换失败：%w", proxy.Name, err)
		}
		// 逐个去掉 frpmgr 的外层包装，只保留原版 frp 代理字段喵~
		for _, typedProxy := range typedProxies {
			// 追加原版代理配置，确保严格模式不遇到未知 frpmgr 字段喵~
			standardConfig.Proxies = append(standardConfig.Proxies, typedProxy.TypedProxyConfig)
		}
	}
	// 通过 JSON 标签转换为通用映射，确保 TOML 键名与 frp 官方配置一致喵~
	jsonBytes, err := json.Marshal(&standardConfig)
	// 喵~防御：标准配置转换失败时返回明确错误喵~
	if err != nil {
		// 返回序列化错误喵~
		return fmt.Errorf("写入标准 frpc 配置失败：转换为 JSON 失败：%w", err)
	}
	// 准备接收标准配置的通用映射喵~
	var configMap map[string]any
	// 喵~防御：JSON 解码失败时不能继续写入不可控内容喵~
	if err = json.Unmarshal(jsonBytes, &configMap); err != nil {
		// 返回转换错误喵~
		return fmt.Errorf("写入标准 frpc 配置失败：转换为配置映射失败：%w", err)
	}
	// 使用原版 frp 配置所用的 TOML 编码器生成标准文本喵~
	tomlBytes, err := toml.Marshal(configMap)
	// 喵~防御：TOML 编码失败时停止写文件喵~
	if err != nil {
		// 返回编码错误喵~
		return fmt.Errorf("写入标准 frpc 配置失败：编码 TOML 失败：%w", err)
	}
	// 添加纯注释形式的管理信息，原版 frpc 会忽略注释喵~
	content := append([]byte(buildManagedHeader(profile)), tomlBytes...)
	// 将完整标准配置写入目标路径喵~
	if err = os.WriteFile(path, content, 0666); err != nil {
		// 喵~防御：写入失败时返回包含路径的错误喵~
		return fmt.Errorf("写入标准 frpc 配置 %q 失败：%w", path, err)
	}
	// 成功写入后返回 nil 喵~
	return nil
}

// buildManagedHeader 根据内存元数据生成 LoliaFrpMgr 管理注释头喵~
func buildManagedHeader(profile *config.ClientConfig) string {
	// 准备只含注释行的字符串构造器喵~
	var header strings.Builder
	// 写入固定标记，供加载时识别本程序管理的配置文件喵~
	header.WriteString(managedHeaderMarker + "\n")
	// 喵~防御：nil 配置不应调用本函数，但为空时仍安全返回标记行喵~
	if profile == nil {
		// 返回只有标记的头部喵~
		return header.String()
	}
	// 从内存元数据取出节点 ID 和名称喵~
	nodeID := strings.TrimSpace(profile.Metas[NodeMetadataKey])
	// 清理节点名中的换行，避免破坏注释头结构喵~
	nodeName := sanitizeHeaderValue(profile.Metas[NodeNameMetadataKey])
	// 清理展示名中的换行，保留用户可读名称喵~
	displayName := sanitizeHeaderValue(profile.Name())
	// 清理隧道名列表中的换行喵~
	tunnelNames := sanitizeHeaderValue(profile.Metas[TunnelsMetadataKey])
	// 清理隧道备注映射中的换行，保持单行注释喵~
	tunnelDisplayNames := sanitizeHeaderValue(profile.Metas[TunnelDisplayNamesMetadataKey])
	// 喵~防御：只有非空字段才写对应注释，避免写入误导性的空元数据喵~
	if nodeID != "" {
		// 写入节点 ID 喵~
		header.WriteString(headerNodeIDPrefix + nodeID + "\n")
	}
	// 喵~防御：节点名可能为空喵~
	if nodeName != "" {
		// 写入节点名喵~
		header.WriteString(headerNodeNamePrefix + nodeName + "\n")
	}
	// 喵~防御：展示名可能为空喵~
	if displayName != "" {
		// 写入展示名喵~
		header.WriteString(headerDisplayNamePrefix + displayName + "\n")
	}
	// 喵~防御：多隧道列表可能为空喵~
	if tunnelNames != "" {
		// 写入隧道名列表喵~
		header.WriteString(headerTunnelsPrefix + tunnelNames + "\n")
	}
	// 喵~防御：备注映射可能为空喵~
	if tunnelDisplayNames != "" {
		// 写入隧道名到可读备注的映射喵~
		header.WriteString(headerTunnelDisplayNamesPrefix + tunnelDisplayNames + "\n")
	}
	// 返回完整注释头喵~
	return header.String()
}

// sanitizeHeaderValue 清理注释字段中的换行和控制字符喵~
func sanitizeHeaderValue(value string) string {
	// 将回车替换为空格，防止伪造新的注释字段喵~
	value = strings.ReplaceAll(value, "\r", " ")
	// 将换行替换为空格，保持头部一行一个字段喵~
	value = strings.ReplaceAll(value, "\n", " ")
	// 去除两侧空白，返回单行字段值喵~
	return strings.TrimSpace(value)
}

// ReadManagedMetadata 从标准 frpc 配置头部读取 LoliaFrpMgr 管理信息喵~
func ReadManagedMetadata(path string) (ManagedMetadata, bool, error) {
	// 准备返回给调用方的零值元数据喵~
	var metadata ManagedMetadata
	// 喵~防御：空路径不能打开配置文件喵~
	if strings.TrimSpace(path) == "" {
		// 返回参数错误喵~
		return metadata, false, fmt.Errorf("读取 Lolia 配置元数据失败：路径不能为空")
	}
	// 打开文件，只读取开头的注释行喵~
	file, err := os.Open(path)
	// 喵~防御：文件不存在或无权读取时返回明确错误喵~
	if err != nil {
		// 返回打开文件错误喵~
		return metadata, false, fmt.Errorf("读取 Lolia 配置元数据 %q 失败：%w", path, err)
	}
	// 确保函数结束时释放文件句柄喵~
	defer file.Close()
	// 扫描器逐行读取文件头部喵~
	scanner := bufio.NewScanner(file)
	// 是否找到管理标记喵~
	foundMarker := false
	// 循环读取直到遇到第一条非注释配置行喵~
	for scanner.Scan() {
		// 去除每行两侧空白喵~
		line := strings.TrimSpace(scanner.Text())
		// 空行允许出现在注释头中喵~
		if line == "" {
			// 继续读取下一行喵~
			continue
		}
		// 喵~防御：遇到第一条非注释配置行说明头部已经结束喵~
		if !strings.HasPrefix(line, "#") {
			// 停止扫描，避免读取整个大配置文件喵~
			break
		}
		// 检查固定管理标记喵~
		if line == managedHeaderMarker {
			// 标记存在，继续读取可能存在的字段喵~
			foundMarker = true
			// 处理下一行喵~
			continue
		}
		// 解析节点 ID 字段喵~
		if strings.HasPrefix(line, headerNodeIDPrefix) {
			// 提取冒号后的值并转为整数喵~
			parsedNodeID, parseErr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, headerNodeIDPrefix)))
			// 喵~防御：损坏的节点 ID 不能被当成有效管理元数据喵~
			if parseErr != nil || parsedNodeID <= 0 {
				// 返回格式错误喵~
				return metadata, false, fmt.Errorf("读取 Lolia 配置元数据 %q 失败：节点 ID 无效", path)
			}
			// 保存解析成功的节点 ID 喵~
			metadata.NodeID = parsedNodeID
			// 继续处理下一行喵~
			continue
		}
		// 解析节点名称字段喵~
		if strings.HasPrefix(line, headerNodeNamePrefix) {
			// 保存节点名称喵~
			metadata.NodeName = strings.TrimSpace(strings.TrimPrefix(line, headerNodeNamePrefix))
			// 继续处理下一行喵~
			continue
		}
		// 解析配置展示名字段喵~
		if strings.HasPrefix(line, headerDisplayNamePrefix) {
			// 保存展示名称喵~
			metadata.DisplayName = strings.TrimSpace(strings.TrimPrefix(line, headerDisplayNamePrefix))
			// 继续处理下一行喵~
			continue
		}
		// 解析隧道名列表字段喵~
		if strings.HasPrefix(line, headerTunnelsPrefix) {
			// 取出逗号分隔的隧道名列表喵~
			rawTunnelNames := strings.TrimSpace(strings.TrimPrefix(line, headerTunnelsPrefix))
			// 喵~防御：空列表不应生成空字符串元素喵~
			if rawTunnelNames != "" {
				// 拆分并保存隧道名列表喵~
				metadata.TunnelNames = strings.Split(rawTunnelNames, ",")
			}
			// 继续处理下一行喵~
			continue
		}
		// 解析隧道备注映射字段喵~
		if strings.HasPrefix(line, headerTunnelDisplayNamesPrefix) {
			// 取出 JSON 字符串并尝试解码喵~
			rawDisplayNames := strings.TrimSpace(strings.TrimPrefix(line, headerTunnelDisplayNamesPrefix))
			// 喵~防御：无效 JSON 不应阻止其他元数据加载喵~
			if rawDisplayNames != "" {
				// 准备接收解码后的映射喵~
				var decodedDisplayNames map[string]string
				// 喵~防御：解析失败时保持空映射，显示层会回退原始隧道名喵~
				if json.Unmarshal([]byte(rawDisplayNames), &decodedDisplayNames) == nil {
					// 保存解码后的映射喵~
					metadata.TunnelDisplayNames = decodedDisplayNames
				}
			}
			// 继续处理下一行喵~
			continue
		}
	}
	// 喵~防御：扫描过程中发生 I/O 错误时返回错误喵~
	if err = scanner.Err(); err != nil {
		// 返回扫描错误喵~
		return metadata, false, fmt.Errorf("读取 Lolia 配置元数据 %q 失败：%w", path, err)
	}
	// 喵~防御：没有管理标记或缺少有效节点 ID 时不是 LoliaFrpMgr 管理的文件喵~
	if !foundMarker || metadata.NodeID <= 0 {
		// 返回未管理状态喵~
		return ManagedMetadata{}, false, nil
	}
	// 返回完整元数据和已管理状态喵~
	return metadata, true, nil
}

// ApplyManagedMetadata 将文件头部管理信息恢复到内存配置中喵~
func ApplyManagedMetadata(profile *config.ClientConfig, path string) bool {
	// 喵~防御：nil 配置无法写入元数据喵~
	if profile == nil {
		// 返回未应用状态喵~
		return false
	}
	// 读取配置文件头部的管理信息喵~
	metadata, managed, err := ReadManagedMetadata(path)
	// 喵~防御：读取失败或没有管理标记时保持普通 frp 配置原样喵~
	if err != nil || !managed {
		// 返回 false 让调用方沿用原名称喵~
		return false
	}
	// 喵~防御：nil 元数据映射无法赋值喵~
	if profile.Metas == nil {
		// 初始化元数据映射喵~
		profile.Metas = make(map[string]string)
	}
	// 恢复节点 ID 元数据喵~
	profile.Metas[NodeMetadataKey] = strconv.Itoa(metadata.NodeID)
	// 喵~防御：节点名可能没有写在头部喵~
	if metadata.NodeName != "" {
		// 恢复节点名元数据喵~
		profile.Metas[NodeNameMetadataKey] = metadata.NodeName
	}
	// 喵~防御：隧道列表可能没有写在头部喵~
	if len(metadata.TunnelNames) > 0 {
		// 恢复隧道名列表元数据喵~
		profile.Metas[TunnelsMetadataKey] = strings.Join(metadata.TunnelNames, ",")
		// 单隧道时恢复兼容字段喵~
		if len(metadata.TunnelNames) == 1 {
			// 保存单隧道来源字段喵~
			profile.Metas[TunnelMetadataKey] = metadata.TunnelNames[0]
		}
	}
	// 喵~防御：备注映射可能为空，清空旧映射避免显示过期名称喵~
	if len(metadata.TunnelDisplayNames) > 0 {
		// 恢复隧道名到可读备注的映射喵~
		SetManagedTunnelDisplayNames(profile, metadata.TunnelDisplayNames)
	} else {
		// 没有映射时删除旧字段，回退原始隧道名喵~
		delete(profile.Metas, TunnelDisplayNamesMetadataKey)
	}
	// 喵~防御：展示名可能为空，回退到节点展示名喵~
	if metadata.DisplayName != "" {
		// 使用头部展示名恢复配置列表中的名称喵~
		profile.ClientCommon.Name = metadata.DisplayName
	} else {
		// 使用节点 ID 与节点名生成稳定名称喵~
		profile.ClientCommon.Name = NodeDisplayName(metadata.NodeID, metadata.NodeName)
	}
	// 返回已应用状态喵~
	return true
}

// ManagedNodeID 从内存元数据中取得受管 Lolia 配置的节点 ID 喵~
func ManagedNodeID(profile *config.ClientConfig) (int, bool) {
	// 喵~防御：nil 配置或空映射没有节点 ID 喵~
	if profile == nil || profile.Metas == nil {
		// 返回未找到状态喵~
		return 0, false
	}
	// 解析元数据中的节点 ID 喵~
	nodeID, err := strconv.Atoi(strings.TrimSpace(profile.Metas[NodeMetadataKey]))
	// 喵~防御：非数字或非正数不能视为有效受管配置喵~
	if err != nil || nodeID <= 0 {
		// 返回未找到状态喵~
		return 0, false
	}
	// 返回节点 ID 和有效标记喵~
	return nodeID, true
}

// IsManagedLoliaProfile 判断配置是否带有 LoliaFrpMgr 节点来源元数据喵~
func IsManagedLoliaProfile(profile *config.ClientConfig) bool {
	// 使用节点 ID 元数据作为统一受管标记喵~
	_, ok := ManagedNodeID(profile)
	// 返回是否受管喵~
	return ok
}
