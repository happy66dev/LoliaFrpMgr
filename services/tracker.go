package services

import (
	// fmt 用于给服务通知错误补充调用阶段喵~
	"fmt"
	// sync 用于保护全局服务跟踪表喵~
	"sync"
	// sync/atomic 用于服务跟踪状态的原子切换喵~
	"sync/atomic"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/koho/frpmgr/pkg/consts"
)

type ConfigStateCallback func(path string, state consts.ConfigState)

type tracker struct {
	service *mgr.Service
	done    sync.WaitGroup
	once    atomic.Uint32
}

var (
	trackedConfigs     = make(map[string]*tracker)
	trackedConfigsLock = sync.Mutex{}
)

func trackExistingConfigs(paths func() []string, cb ConfigStateCallback) error {
	m, err := serviceManager()
	if err != nil {
		return err
	}
	for _, path := range paths() {
		trackedConfigsLock.Lock()
		if ctx := trackedConfigs[path]; ctx != nil {
			cfg, err := ctx.service.Config()
			trackedConfigsLock.Unlock()
			if (err != nil || cfg.StartType == windows.SERVICE_DISABLED) && ctx.once.CompareAndSwap(0, 1) {
				ctx.done.Done()
				cb(path, consts.ConfigStateStopped)
			}
			continue
		}
		trackedConfigsLock.Unlock()
		serviceName := ServiceNameOfClient(path)
		service, err := m.OpenService(serviceName)
		if err != nil {
			continue
		}
		go trackService(service, path, cb)
	}
	return nil
}

func WatchConfigServices(paths func() []string, cb ConfigStateCallback) (func() error, error) {
	m, err := serviceManager()
	if err != nil {
		// 喵~防御：连接 SCM 失败时补充阶段，便于区分权限与服务订阅问题喵~
		return nil, fmt.Errorf("连接 Windows 服务管理器失败: %w", err)
	}
	var subscription uintptr
	err = windows.SubscribeServiceChangeNotifications(m.Handle, windows.SC_EVENT_DATABASE_CHANGE,
		windows.NewCallback(func(notification uint32, context uintptr) uintptr {
			trackExistingConfigs(paths, cb)
			return 0
		}), 0, &subscription)
	if err == nil {
		if err = trackExistingConfigs(paths, cb); err != nil {
			windows.UnsubscribeServiceChangeNotifications(subscription)
			// 喵~防御：跟踪已有服务失败时保留原始错误并补充阶段喵~
			return nil, fmt.Errorf("跟踪已有服务失败: %w", err)
		}
		return func() error {
			err := windows.UnsubscribeServiceChangeNotifications(subscription)
			trackedConfigsLock.Lock()
			for _, tc := range trackedConfigs {
				tc.done.Done()
			}
			trackedConfigsLock.Unlock()
			return err
		}, nil
	}
	// 喵~防御：订阅 SCM 变更通知失败时补充阶段，便于定位权限来源喵~
	return nil, fmt.Errorf("订阅 Windows 服务变更通知失败: %w", err)
}

func trackService(service *mgr.Service, path string, cb ConfigStateCallback) {
	trackedConfigsLock.Lock()
	if _, found := trackedConfigs[path]; found {
		trackedConfigsLock.Unlock()
		service.Close()
		return
	}

	defer func() {
		service.Close()
	}()
	ctx := &tracker{service: service}
	ctx.done.Add(1)
	trackedConfigs[path] = ctx
	trackedConfigsLock.Unlock()
	defer func() {
		trackedConfigsLock.Lock()
		delete(trackedConfigs, path)
		trackedConfigsLock.Unlock()
	}()

	var subscription uintptr
	lastState := consts.ConfigStateUnknown
	var updateState = func(state consts.ConfigState) {
		if state != lastState {
			cb(path, state)
			lastState = state
		}
	}
	err := windows.SubscribeServiceChangeNotifications(service.Handle, windows.SC_EVENT_STATUS_CHANGE,
		windows.NewCallback(func(notification uint32, context uintptr) uintptr {
			if ctx.once.Load() != 0 {
				return 0
			}
			configState := consts.ConfigStateUnknown
			if notification == 0 {
				status, err := service.Query()
				if err == nil {
					configState = svcStateToConfigState(uint32(status.State))
				}
			} else {
				configState = notifyStateToConfigState(notification)
			}
			updateState(configState)
			return 0
		}), 0, &subscription)
	if err == nil {
		defer windows.UnsubscribeServiceChangeNotifications(subscription)
		status, err := service.Query()
		if err == nil {
			updateState(svcStateToConfigState(uint32(status.State)))
		}
		ctx.done.Wait()
	} else {
		cb(path, consts.ConfigStateStopped)
		service.Control(svc.Stop)
	}
}

func svcStateToConfigState(s uint32) consts.ConfigState {
	switch s {
	case windows.SERVICE_STOPPED:
		return consts.ConfigStateStopped
	case windows.SERVICE_START_PENDING:
		return consts.ConfigStateStarting
	case windows.SERVICE_STOP_PENDING:
		return consts.ConfigStateStopping
	case windows.SERVICE_RUNNING:
		return consts.ConfigStateStarted
	case windows.SERVICE_NO_CHANGE:
		return 0
	default:
		return 0
	}
}

func notifyStateToConfigState(s uint32) consts.ConfigState {
	if s&(windows.SERVICE_NOTIFY_STOPPED|windows.SERVICE_NOTIFY_DELETED|windows.SERVICE_NOTIFY_DELETE_PENDING) != 0 {
		return consts.ConfigStateStopped
	} else if s&windows.SERVICE_NOTIFY_STOP_PENDING != 0 {
		return consts.ConfigStateStopping
	} else if s&windows.SERVICE_NOTIFY_RUNNING != 0 {
		return consts.ConfigStateStarted
	} else if s&windows.SERVICE_NOTIFY_START_PENDING != 0 {
		return consts.ConfigStateStarting
	} else {
		return consts.ConfigStateUnknown
	}
}
