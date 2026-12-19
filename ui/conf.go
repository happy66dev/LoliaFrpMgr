package ui

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/lxn/walk"
	"github.com/samber/lo"

	"github.com/koho/frpmgr/i18n"
	"github.com/koho/frpmgr/pkg/config"
	"github.com/koho/frpmgr/pkg/consts"
	"github.com/koho/frpmgr/pkg/loliaimport"
	"github.com/koho/frpmgr/pkg/util"
	"github.com/koho/frpmgr/services"
)

// The flag controls the running state of service.
type runFlag int

const (
	runFlagAuto runFlag = iota
	runFlagForceStart
	runFlagReload
)

// Conf contains all data of a config
type Conf struct {
	// Path of the config file
	Path string
	// State of service
	State consts.ConfigState
	Data  *config.ClientConfig
}

// PathOfConf returns the file path of a config with given base file name
func PathOfConf(base string) string {
	return filepath.Join("profiles", base)
}

func NewConf(path string, data *config.ClientConfig) *Conf {
	if path == "" {
		filename, err := util.RandToken(16)
		if err != nil {
			panic(err)
		}
		path = PathOfConf(filename + ".conf")
	}
	return &Conf{
		Path:  path,
		State: consts.ConfigStateStopped,
		Data:  data,
	}
}

func (conf *Conf) Name() string {
	return conf.Data.Name()
}

// Delete config will remove service, logs, config file in disk
func (conf *Conf) Delete() error {
	// Delete service
	running := conf.State == consts.ConfigStateStarted
	if err := services.UninstallService(conf.Path, true); err != nil && running {
		return err
	}
	// Delete logs
	if logs, _, err := util.FindLogFiles(conf.Data.LogFile); err == nil {
		util.DeleteFiles(logs)
	}
	// Delete config file
	if err := os.Remove(conf.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Save config to the disk. The config will be completed before saving
func (conf *Conf) Save() error {
	logPath, err := filepath.Abs(filepath.Join("logs", util.FileNameWithoutExt(conf.Path)+".log"))
	if err != nil {
		return err
	}
	conf.Data.Complete(false)
	conf.Data.LogFile = filepath.ToSlash(logPath)
	storePath, err := filepath.Abs(filepath.Join("stores", util.FileNameWithoutExt(conf.Path)+".json"))
	if err != nil {
		return err
	}
	conf.Data.Store.Path = filepath.ToSlash(storePath)
	// 喵~防御：Lolia 受管配置写出纯标准 frpc TOML，避免原版 frpc 严格模式拒绝 frpmgr 私有字段喵~
	if loliaimport.IsManagedLoliaProfile(conf.Data) {
		// 使用纯标准写出器保留原版 frpc 兼容性喵~
		return loliaimport.WriteStandardTOML(conf.Data, conf.Path)
	}
	// 普通 frp 配置继续使用 frpmgr 原有保存逻辑，保持完全兼容喵~
	return conf.Data.Save(conf.Path)
}

var (
	appConf = config.App{
		CheckUpdate: true,
		Defaults: config.DefaultValue{
			LogLevel:   consts.LogLevelInfo,
			LogMaxDays: consts.DefaultLogMaxDays,
			TCPMux:     true,
			TLSEnable:  true,
		},
	}
	confDB *walk.DataBinder
)

func loadAllConfs() ([]*Conf, error) {
	// Load and migrate application configuration.
	if lang, _ := config.UnmarshalAppConf(config.DefaultAppFile, &appConf); lang != nil {
		if _, ok := i18n.IDToName[*lang]; ok {
			appConf.Lang = *lang
			if saveAppConfig() == nil {
				os.Remove(config.LangFile)
			}
		} else {
			os.Remove(config.LangFile)
		}
	}
	// Find all config files in `profiles` directory.
	files, err := filepath.Glob(PathOfConf("*.conf"))
	if err != nil {
		return nil, err
	}
	cfgList := make([]*Conf, 0)
	for _, f := range files {
		if conf, err := config.UnmarshalClientConf(f); err == nil {
			c := NewConf(f, conf)
			// 喵~防御：Lolia 纯标准配置用注释头恢复展示名与来源元数据喵~
			loliaimport.ApplyManagedMetadata(conf, f)
			if c.Name() == "" {
				conf.ClientCommon.Name = util.FileNameWithoutExt(f)
			}
			cfgList = append(cfgList, c)
		}
	}
	slices.SortStableFunc(cfgList, func(a, b *Conf) int {
		i := slices.Index(appConf.Sort, util.FileNameWithoutExt(a.Path))
		j := slices.Index(appConf.Sort, util.FileNameWithoutExt(b.Path))
		if i < 0 && j >= 0 {
			return 1
		} else if j < 0 && i >= 0 {
			return -1
		}
		return i - j
	})
	return cfgList, nil
}

// ConfBinder is the view model of configs
type ConfBinder struct {
	// Current selected config
	Current *Conf
	// List of configs
	List func() []*Conf
	// Set Config state
	SetState func(conf *Conf, state consts.ConfigState) bool
	// Commit will save the given config and try to reload service
	Commit func(conf *Conf, flag runFlag)
}

// getCurrentConf returns the current selected config
func getCurrentConf() *Conf {
	if confDB != nil {
		if ds, ok := confDB.DataSource().(*ConfBinder); ok {
			return ds.Current
		}
	}
	return nil
}

// isLoliaManagedConf 判断配置是否由 Lolia 节点同步生成喵~
func isLoliaManagedConf(conf *Conf) bool {
	// 喵~防御：nil 配置或数据不是受管 Lolia 配置喵~
	return conf != nil && conf.Data != nil && loliaimport.IsManagedLoliaProfile(conf.Data)
}

// shouldBlockDisablingAllProxies 判断是否沿用原版“不能禁用全部映射”的保护喵~
func shouldBlockDisablingAllProxies(conf *Conf) bool {
	// Lolia 受管配置允许用户禁用所有映射，普通 frp 配置保留原版保护喵~
	return !isLoliaManagedConf(conf)
}

// loliaManagedConfigNotice 说明 Lolia 受管配置在配置页仅允许的原版映射操作喵~
const loliaManagedConfigNotice = "该配置由 Lolia 隧道页同步生成，只支持删除映射或禁用/启用映射。"

// showLoliaManagedNotice 向用户说明 Lolia 受管配置的限制喵~
func showLoliaManagedNotice(owner walk.Form) {
	// 用中性提示说明可用入口，避免用户误以为按钮失效喵~
	showInfoMessage(owner, "Lolia 受管配置", loliaManagedConfigNotice)
}

// setCurrentConf set the current selected config, the views will get notified
func setCurrentConf(conf *Conf) {
	if confDB != nil {
		if ds, ok := confDB.DataSource().(*ConfBinder); ok {
			ds.Current = conf
			confDB.Reset()
		}
	}
}

// commitConf will save the given config and try to reload service
func commitConf(conf *Conf, flag runFlag) {
	if confDB != nil {
		if ds, ok := confDB.DataSource().(*ConfBinder); ok {
			ds.Commit(conf, flag)
		}
	}
}

// getConfList returns a list of all configs.
func getConfList() []*Conf {
	if confDB != nil {
		if ds, ok := confDB.DataSource().(*ConfBinder); ok {
			return ds.List()
		}
	}
	return nil
}

func setConfState(conf *Conf, state consts.ConfigState) bool {
	if confDB != nil {
		if ds, ok := confDB.DataSource().(*ConfBinder); ok {
			return ds.SetState(conf, state)
		}
	}
	return false
}

func newDefaultClientConfig() *config.ClientConfig {
	return &config.ClientConfig{
		ClientCommon: appConf.Defaults.AsClientConfig(),
	}
}

func saveAppConfig() error {
	return appConf.Save(config.DefaultAppFile)
}

func setConfOrder(cfgList []*Conf) {
	appConf.Sort = lo.Map(cfgList, func(item *Conf, index int) string {
		return util.FileNameWithoutExt(item.Path)
	})
	saveAppConfig()
}
