// 本文件负责把 Lolia 节点配置安全地加入普通 frpmgr 配置列表喵~
package ui

import (
	// errors 用于判断配置文件是否尚未存在喵~
	"errors"
	// fmt 用于构造冲突和路径错误消息喵~
	"fmt"
	// os 用于检查目标配置文件是否已存在喵~
	"os"

	// config 是 frpmgr 现有配置模型喵~
	"github.com/koho/frpmgr/pkg/config"
	// loliaimport 提供节点文件名与来源元数据判断喵~
	"github.com/koho/frpmgr/pkg/loliaimport"
)

// upsertLoliaProfile 创建或更新由 Lolia 节点同步而来的 frpmgr 配置喵~
func (cv *ConfView) upsertLoliaProfile(profile *config.ClientConfig, nodeID int) (*Conf, bool, error) {
	// 喵~防御：nil 配置不能加入配置列表喵~
	if profile == nil {
		// 返回参数错误喵~
		return nil, false, fmt.Errorf("保存 Lolia 节点配置失败：配置为空")
	}
	// 喵~防御：只有带有正确节点来源元数据的配置才允许通过本入口写入喵~
	if !loliaimport.IsManagedNodeProfile(profile, nodeID) {
		// 返回来源元数据错误，防止误覆盖普通 frp 配置喵~
		return nil, false, fmt.Errorf("保存 Lolia 节点 %d 配置失败：配置缺少正确的节点来源信息", nodeID)
	}
	// 生成稳定节点级配置文件名喵~
	fileName, err := loliaimport.NodeProfileFileName(nodeID)
	// 喵~防御：文件名生成失败时不能继续写入未知路径喵~
	if err != nil {
		// 返回文件名错误喵~
		return nil, false, err
	}
	// 与普通 frpmgr 配置使用同一 profiles 目录和路径规则喵~
	profilePath := PathOfConf(fileName)
	// 在现有配置列表中查找同路径项喵~
	existingIndex := -1
	// 逐项比较路径，避免依赖切片排序或指针地址喵~
	for index, existingConf := range cv.model.items {
		// 找到相同路径的配置时记录索引喵~
		if existingConf.Path == profilePath {
			// 保存索引并停止搜索喵~
			existingIndex = index
			// 结束循环喵~
			break
		}
	}
	// 喵~防御：已有同路径配置时只允许更新由该节点管理的那一份喵~
	if existingIndex >= 0 {
		// 取出已有配置喵~
		existingConf := cv.model.items[existingIndex]
		// 喵~防御：没有正确来源元数据说明这是用户手工配置，禁止覆盖喵~
		if existingConf.Data == nil || !loliaimport.IsManagedNodeProfile(existingConf.Data, nodeID) {
			// 返回冲突错误，保护用户未提交的配置喵~
			return nil, false, fmt.Errorf("配置文件 %q 已存在但不是由 Lolia 节点 %d 同步生成，拒绝覆盖", profilePath, nodeID)
		}
		// 替换内存配置，同时保留原配置路径与运行状态喵~
		existingConf.Data = profile
		// 使用 Conf.Save 统一设置日志和 Store 路径，并写出纯标准 frpc TOML 喵~
		if err = existingConf.Save(); err != nil {
			// 返回保存错误喵~
			return nil, false, err
		}
		// 通知配置列表刷新名称与显示内容喵~
		cv.model.PublishRowChanged(existingIndex)
		// 通知依赖当前配置的界面重新读取数据喵~
		cv.model.PublishRowEdited(existingIndex)
		// 返回更新后的配置和 created=false 喵~
		return existingConf, false, nil
	}
	// 喵~防御：磁盘上已有同路径文件但未加载时，不能悄悄覆盖未知内容喵~
	if _, statErr := os.Stat(profilePath); statErr == nil {
		// 返回冲突错误，保护磁盘上的已有配置喵~
		return nil, false, fmt.Errorf("配置文件 %q 已存在但不在当前配置列表中，拒绝覆盖", profilePath)
	} else if !errors.Is(statErr, os.ErrNotExist) {
		// 喵~防御：无法确认文件是否存在时停止同步喵~
		return nil, false, fmt.Errorf("检查配置文件 %q 失败：%w", profilePath, statErr)
	}
	// 用稳定路径创建停止态的 frpmgr 配置对象喵~
	newConf := NewConf(profilePath, profile)
	// 写入纯标准 frpc TOML 并设置日志与 Store 路径喵~
	if err = newConf.Save(); err != nil {
		// 返回保存错误喵~
		return nil, false, err
	}
	// 把新配置加入普通配置列表模型喵~
	cv.model.Add(newConf)
	// 喵~防御：列表控件尚未初始化时只更新模型，不调用控件喵~
	if cv.listView != nil {
		// 选中刚同步的配置，方便用户在配置页查看喵~
		cv.listView.SetCurrentIndex(cv.model.RowCount() - 1)
	}
	// 返回新配置和 created=true 喵~
	return newConf, true, nil
}

// loliaProfileForNode 按节点 ID 查找本地已有的 Lolia 节点服务配置喵~
func (cv *ConfView) loliaProfileForNode(nodeID int) (*Conf, bool, error) {
	// 喵~防御：配置视图或列表模型尚未初始化时不能查找喵~
	if cv == nil || cv.model == nil {
		// 返回未初始化错误喵~
		return nil, false, fmt.Errorf("配置列表尚未初始化")
	}
	// 喵~防御：节点 ID 非正数无法生成稳定配置文件名喵~
	if nodeID <= 0 {
		// 返回参数错误喵~
		return nil, false, fmt.Errorf("节点 ID 无效：%d", nodeID)
	}
	// 生成节点级稳定配置文件名喵~
	fileName, err := loliaimport.NodeProfileFileName(nodeID)
	// 喵~防御：文件名生成失败时不能继续查找喵~
	if err != nil {
		// 返回文件名错误喵~
		return nil, false, err
	}
	// 计算与普通 frpmgr 配置一致的完整路径喵~
	profilePath := PathOfConf(fileName)
	// 在配置列表中查找同路径的节点配置喵~
	for _, existingConf := range cv.model.items {
		// 找到相同路径时返回该配置喵~
		if existingConf.Path == profilePath {
			// 返回找到的配置和成功标记喵~
			return existingConf, true, nil
		}
	}
	// 喵~防御：尚未启动或尚未同步的节点没有配置，返回未找到喵~
	return nil, false, nil
}
