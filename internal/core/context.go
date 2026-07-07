package core

import (
	"image"
	"sync"
	"time"

	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/vision"
)

// Context 是跨状态共享的上下文
type Context struct {
	Cfg *config.Config

	App      *AppManager
	Screen   *Screen
	Detector *vision.Detector
	PageDet  *vision.PageDetector

	// 当前 tick 的截图，由状态机主循环统一更新
	Image   *image.NRGBA
	ImageMu sync.RWMutex

	// 状态机数据
	CurrentState string
	StateData    map[string]any
	StateEntered time.Time

	// 任务重试计数
	TaskRetries map[string]int

	// 心跳与恢复
	LastHeartbeat  time.Time
	RestartHistory []time.Time

	// 是否请求停止
	StopRequested bool
}

func NewContext(cfg *config.Config, app *AppManager, scr *Screen, det *vision.Detector, pageDet *vision.PageDetector) *Context {
	return &Context{
		Cfg:            cfg,
		App:            app,
		Screen:         scr,
		Detector:       det,
		PageDet:        pageDet,
		StateData:      make(map[string]any),
		TaskRetries:    make(map[string]int),
		LastHeartbeat:  time.Now(),
		RestartHistory: make([]time.Time, 0),
	}
}

// RefreshHeartbeat 刷新看门狗心跳
func (c *Context) RefreshHeartbeat() {
	c.LastHeartbeat = time.Now()
}

// SetImage 更新当前 tick 截图
func (c *Context) SetImage(img *image.NRGBA) {
	c.ImageMu.Lock()
	c.Image = img
	c.ImageMu.Unlock()
}

// GetImage 读取当前 tick 截图
func (c *Context) GetImage() *image.NRGBA {
	c.ImageMu.RLock()
	defer c.ImageMu.RUnlock()
	return c.Image
}

// IncTaskRetry 增加任务重试计数
func (c *Context) IncTaskRetry(taskID string) int {
	c.TaskRetries[taskID]++
	return c.TaskRetries[taskID]
}

// ResetTaskRetry 重置任务重试计数
func (c *Context) ResetTaskRetry(taskID string) {
	c.TaskRetries[taskID] = 0
}

// RecordRestart 记录一次重启，并清理超过1小时的记录
func (c *Context) RecordRestart() int {
	now := time.Now()
	cutoff := now.Add(-time.Hour)
	kept := make([]time.Time, 0, len(c.RestartHistory)+1)
	for _, t := range c.RestartHistory {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	kept = append(kept, now)
	c.RestartHistory = kept
	return len(c.RestartHistory)
}
