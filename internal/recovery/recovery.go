package recovery

import (
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/Dasongzi1366/AutoGo/files"
	"github.com/Dasongzi1366/AutoGo/images"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/input"
	"sunch/superbin-cookie-autogo/internal/utils"
	"sunch/superbin-cookie-autogo/vision"
)

// Level 恢复等级
type Level int

const (
	LevelPopup Level = iota // 0：弹窗/阻断页，点掉后继续
	LevelRetry              // 1：任务失败重试
	LevelSoftReset          // 2：回主界面
	LevelHardReset          // 3：强制重启游戏
	LevelFatal              // 4：致命错误，停止脚本
)

// Manager 异常恢复管理器
type Manager struct {
	Cfg *config.Config
	App *core.AppManager
	Det *vision.Detector
}

func NewManager(cfg *config.Config, app *core.AppManager, det *vision.Detector) *Manager {
	return &Manager{Cfg: cfg, App: app, Det: det}
}

// CheckAnomaly 每轮 tick 调用，检测并处理异常页面，返回是否发生了恢复
func (m *Manager) CheckAnomaly(ctx *core.Context, img *image.NRGBA) (Level, bool) {
	// 1. 游戏是否在前台
	if !m.App.IsForeground() {
		utils.Info(utils.TagRecovery, "game not in foreground, will launch")
		m.App.EnsureForeground()
		return LevelSoftReset, true
	}

	// 2. 加载中
	if m.Det.MultiColor(img, ctx.Cfg.Pages.Loading.ColorStr, float32(ctx.Cfg.Pages.Loading.Sim)) {
		utils.Info(utils.TagRecovery, "loading detected, wait")
		input.Sleep(800, 1200)
		return LevelPopup, true
	}

	// 3. 常见弹窗/奖励/关闭按钮
	if m.handleCommonPopups(ctx, img) {
		return LevelPopup, true
	}

	return LevelPopup, false
}

// Recover 根据等级执行恢复动作
func (m *Manager) Recover(ctx *core.Context, level Level) error {
	utils.Infof(utils.TagRecovery, "executing recovery level %d", level)
	m.saveDebugScreenshot(ctx)

	switch level {
	case LevelRetry:
		// 由调用方处理重试计数
		return nil
	case LevelSoftReset:
		// 尝试返回王国主界面
		input.Back(ctx)
		input.Sleep(500, 800)
		input.Back(ctx)
		input.Sleep(500, 800)
		// 如果还在非主界面，尝试点击 Home 图标坐标
		input.SafeClick(ctx, ctx.Cfg.Coords.Home.CloseX)
		return nil
	case LevelHardReset:
		count := ctx.RecordRestart()
		if count > ctx.Cfg.MaxRestartPerHour {
			return fmt.Errorf("restarted %d times in one hour, fatal", count)
		}
		m.App.ForceRestart()
		return nil
	case LevelFatal:
		msg := fmt.Sprintf("致命错误：一小时内重启超过 %d 次", ctx.Cfg.MaxRestartPerHour)
		utils.Error(utils.TagRecovery, msg)
		m.App.ShowToast(msg)
		ctx.StopRequested = true
		return fmt.Errorf("fatal recovery")
	}
	return nil
}

// Watchdog 后台看门狗 goroutine
func (m *Manager) Watchdog(ctx *core.Context) {
	timeout := time.Duration(ctx.Cfg.WatchdogTimeoutSec) * time.Second
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if ctx.StopRequested {
				return
			}
			if time.Since(ctx.LastHeartbeat) > timeout {
				utils.Error(utils.TagRecovery, "watchdog timeout, trigger hard reset")
				ctx.CurrentState = "recovery"
				_ = m.Recover(ctx, LevelHardReset)
			}
		}
	}
}

// handleCommonPopups 处理常见弹窗，返回是否处理
func (m *Manager) handleCommonPopups(ctx *core.Context, img *image.NRGBA) bool {
	// 关闭按钮
	if x, y, ok := m.Det.FindTemplate(img, ctx.Cfg.Templates.CloseX, config.Rect{}); ok {
		utils.Info(utils.TagRecovery, "popup close-x found")
		input.SafeClickXY(ctx, x, y)
		input.Sleep(400, 600)
		return true
	}
	// 确定/OK 按钮
	if x, y, ok := m.Det.FindTemplate(img, ctx.Cfg.Templates.OkButton, config.Rect{}); ok {
		utils.Info(utils.TagRecovery, "popup ok button found")
		input.SafeClickXY(ctx, x, y)
		input.Sleep(400, 600)
		return true
	}
	// 返回按钮
	if x, y, ok := m.Det.FindTemplate(img, ctx.Cfg.Templates.BackButton, config.Rect{}); ok {
		utils.Info(utils.TagRecovery, "back button found")
		input.SafeClickXY(ctx, x, y)
		input.Sleep(400, 600)
		return true
	}
	// OCR 检测网络/重试/维护提示
	results := m.Det.OCR(img, config.Rect{X1: 300, Y1: 300, X2: 1620, Y2: 780})
	for _, r := range results {
		txt := r.Label
		if containsAny(txt, []string{"重试", "网络", "连接", "维护", "更新"}) {
			utils.Infof(utils.TagRecovery, "anomaly text detected: %s", txt)
			// 点击弹窗中心或确定位置
			input.SafeClick(ctx, config.Point{X: 960, Y: 900})
			input.Sleep(1000, 1500)
			return true
		}
	}
	return false
}

// saveDebugScreenshot 保存调试截图
func (m *Manager) saveDebugScreenshot(ctx *core.Context) {
	if ctx.Cfg.DebugScreenshotDir == "" {
		return
	}
	files.EnsureDir(ctx.Cfg.DebugScreenshotDir)
	img := ctx.GetImage()
	if img == nil {
		return
	}
	path := fmt.Sprintf("%s/recovery_%d.png", ctx.Cfg.DebugScreenshotDir, time.Now().Unix())
	images.Save(img, path, 95)
	utils.Infof(utils.TagRecovery, "saved debug screenshot: %s", path)
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
