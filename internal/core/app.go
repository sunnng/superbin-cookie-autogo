package core

import (
	"time"

	"github.com/Dasongzi1366/AutoGo/app"
	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/utils"
	"sunch/superbin-cookie-autogo/internal/config"
	autoutils "sunch/superbin-cookie-autogo/internal/utils"
)

// AppManager 封装应用启动、前台检测、重启等操作
type AppManager struct {
	Cfg *config.Config
}

func NewAppManager(cfg *config.Config) *AppManager {
	return &AppManager{Cfg: cfg}
}

// IsForeground 判断游戏是否在前台
func (a *AppManager) IsForeground() bool {
	pkg := app.CurrentPackage()
	return pkg == a.Cfg.GamePackage
}

// EnsureForeground 确保游戏在前台，否则启动
func (a *AppManager) EnsureForeground() bool {
	if a.IsForeground() {
		return true
	}
	autoutils.Infof(autoutils.TagApp, "game not foreground, launching %s", a.Cfg.GamePackage)
	if !app.IsInstalled(a.Cfg.GamePackage) {
		autoutils.Errorf(autoutils.TagApp, "game not installed: %s", a.Cfg.GamePackage)
		return false
	}
	app.Launch(a.Cfg.GamePackage, a.Cfg.DisplayID)
	return true
}

// ForceRestart 强制停止并重新启动游戏
func (a *AppManager) ForceRestart() {
	autoutils.Info(autoutils.TagApp, "force restarting game")
	app.ForceStop(a.Cfg.GamePackage)
	time.Sleep(2 * time.Second)
	app.Launch(a.Cfg.GamePackage, a.Cfg.DisplayID)
}

// WakeAndKeepOn 唤醒屏幕并保持常亮
func (a *AppManager) WakeAndKeepOn() {
	if !device.IsScreenOn() {
		device.WakeUp()
		time.Sleep(500 * time.Millisecond)
	}
	device.KeepScreenOn()
}

// CurrentPackage 获取当前前台包名
func (a *AppManager) CurrentPackage() string {
	return app.CurrentPackage()
}

// ShowToast 显示提示
func (a *AppManager) ShowToast(msg string) {
	utils.Toast(msg, -1, -1, 2000)
}
