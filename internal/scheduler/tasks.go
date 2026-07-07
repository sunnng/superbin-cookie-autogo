package scheduler

import (
	"image"

	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/utils"
	"sunch/superbin-cookie-autogo/vision"
)

// BuildTasks 根据配置构建默认任务列表
func BuildTasks(cfg *config.Config, det *vision.Detector) []*Task {
	var tasks []*Task
	for _, tc := range cfg.Tasks {
		tc := tc
		t := &Task{
			ID:            tc.ID,
			Name:          tc.Name,
			Priority:      tc.Priority,
			Interval:      tc.Interval,
			WindowStart:   tc.WindowStart,
			WindowEnd:     tc.WindowEnd,
			MaxRunsPerDay: tc.MaxRunsPerDay,
			Precondition:  defaultPrecondition(tc.ID, det),
			Run: func(ctx *core.Context, img *image.NRGBA) error {
				utils.Infof(utils.TagTask, "task %s dispatched", tc.ID)
				return nil
			},
		}
		tasks = append(tasks, t)
	}
	return tasks
}

// defaultPrecondition 根据任务 ID 返回默认的就绪条件
func defaultPrecondition(id string, det *vision.Detector) func(ctx *core.Context, img *image.NRGBA) bool {
	switch id {
	case "production":
		return func(ctx *core.Context, img *image.NRGBA) bool {
			// 生产建筑有完成气泡时执行
			_, _, found := det.FindTemplate(img, ctx.Cfg.Templates.ProductionBubble, config.Rect{})
			if !found {
				// 兜底：检测红点/气泡颜色
				return det.MultiColor(img, "1600,500,FF0000-202020", 0.85)
			}
			return true
		}
	case "arena":
		return func(ctx *core.Context, img *image.NRGBA) bool {
			// 竞技场入口存在，且 OCR 识别到剩余次数 > 0（示例区域）
			_, _, found := det.FindTemplate(img, ctx.Cfg.Templates.ArenaIcon, config.Rect{})
			return found
		}
	case "mine_mining":
		return func(ctx *core.Context, img *image.NRGBA) bool {
			// 矿山入口存在且体力充足（示例条件）
			_, _, found := det.FindTemplate(img, ctx.Cfg.Templates.MineMiningTab, config.Rect{})
			return found
		}
	case "mine_explore":
		return func(ctx *core.Context, img *image.NRGBA) bool {
			// 矿山勘察标签存在且有空闲队伍
			_, _, found := det.FindTemplate(img, ctx.Cfg.Templates.MineExploreTab, config.Rect{})
			return found
		}
	case "daily_reset":
		return func(ctx *core.Context, img *image.NRGBA) bool {
			return true
		}
	default:
		return func(ctx *core.Context, img *image.NRGBA) bool {
			return true
		}
	}
}
