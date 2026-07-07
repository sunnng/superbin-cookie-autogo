package statemachine

import (
	"fmt"

	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/input"
	"sunch/superbin-cookie-autogo/internal/recovery"
	"sunch/superbin-cookie-autogo/internal/scheduler"
	"sunch/superbin-cookie-autogo/internal/utils"
)

// BootState 启动状态：唤醒、启动游戏、等待进入主界面
type BootState struct {
	baseState
}

func (s *BootState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	utils.Info(utils.TagState, "Boot: wake up and launch game")
}

func (s *BootState) Execute(ctx *core.Context) (StateType, error) {
	step := getStep(ctx, s.name)
	switch step {
	case 0:
		// 唤醒屏幕并启动游戏
		ctx.App.WakeAndKeepOn()
		ctx.App.EnsureForeground()
		setStep(ctx, s.name, 1)
		input.Sleep(2000, 3000)
	case 1:
		// 等待进入主界面
		img := ctx.GetImage()
		if img == nil {
			return s.name, nil
		}
		if ctx.PageDet.IsHome(img) {
			utils.Info(utils.TagState, "Boot: home detected")
			return StateHome, nil
		}
		// 可能还在加载或弹窗，继续等待
		input.Sleep(1500, 2500)
	}
	return s.name, nil
}

// HomeState 主界面：检测弹窗、询问调度器
type HomeState struct {
	baseState
	scheduler *scheduler.Scheduler
}

func (s *HomeState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	utils.Info(utils.TagState, "Home: entering")
}

func (s *HomeState) Execute(ctx *core.Context) (StateType, error) {
	img := ctx.GetImage()
	if img == nil {
		return s.name, nil
	}

	// 如果不在主界面，尝试返回
	if !ctx.PageDet.IsHome(img) {
		utils.Info(utils.TagState, "Home: not on home page, try back")
		input.Back(ctx)
		input.Sleep(500, 800)
		return s.name, nil
	}

	// 每日重置
	if t := s.scheduler.Next(ctx, img); t != nil && t.ID == "daily_reset" {
		s.scheduler.MarkRun(t)
		s.scheduler.ResetDailyCounts()
		utils.Info(utils.TagState, "Home: daily reset done")
	}

	// 获取下一个任务
	task := s.scheduler.Next(ctx, img)
	if task == nil {
		return StateIdle, nil
	}

	s.scheduler.MarkRun(task)
	utils.Infof(utils.TagState, "Home: dispatch task %s", task.ID)
	switch task.ID {
	case "arena":
		return StateArena, nil
	case "production":
		return StateProduction, nil
	case "mine_explore":
		return StateMineExplore, nil
	case "mine_mining":
		return StateMineMining, nil
	}
	return StateIdle, nil
}

// IdleState 空闲等待
type IdleState struct {
	baseState
}

func (s *IdleState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
}

func (s *IdleState) Execute(ctx *core.Context) (StateType, error) {
	input.Sleep(2000, 3000)
	return StateHome, nil
}

// ArenaState 王国竞技场
type ArenaState struct {
	baseState
}

func (s *ArenaState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	ctx.IncTaskRetry("arena")
	utils.Info(utils.TagState, "Arena: entering")
}

func (s *ArenaState) Execute(ctx *core.Context) (StateType, error) {
	img := ctx.GetImage()
	if img == nil {
		return s.name, nil
	}
	step := getStep(ctx, s.name)

	switch step {
	case 0:
		// 点击竞技场入口
		input.SafeClick(ctx, ctx.Cfg.Coords.Home.ArenaEntry)
		incStep(ctx, s.name)
		input.Sleep(1500, 2200)
	case 1:
		// 确认进入竞技场页面
		if !ctx.PageDet.IsArena(img) {
			// 可能还没加载完
			input.Sleep(800, 1200)
			return s.name, nil
		}
		incStep(ctx, s.name)
	case 2:
		// 点击对战/挑战按钮
		if _, _, ok := ctx.Detector.FindTemplate(img, ctx.Cfg.Templates.ArenaFight, config.Rect{}); ok {
			input.SafeClick(ctx, ctx.Cfg.Coords.Arena.FightButton)
			incStep(ctx, s.name)
			input.Sleep(2000, 3000)
		} else {
			// 没有对战按钮，可能次数用完或页面不同
			utils.Info(utils.TagState, "Arena: no fight button, finish")
			return StateHome, nil
		}
	case 3:
		// 战斗中或已结算
		if ctx.PageDet.IsVictory(img) {
			input.SafeClick(ctx, ctx.Cfg.Coords.Arena.VictoryClaim)
			incStep(ctx, s.name)
			input.Sleep(1000, 1500)
		} else if ctx.PageDet.IsDefeat(img) {
			input.SafeClick(ctx, ctx.Cfg.Coords.Arena.ConfirmButton)
			incStep(ctx, s.name)
			input.Sleep(1000, 1500)
		} else if ctx.PageDet.IsBattle(img) {
			// 战斗中，尝试跳过
			input.SafeClick(ctx, ctx.Cfg.Coords.Arena.SkipButton)
			input.Sleep(1500, 2500)
		} else {
			// 还在准备界面，可能已结束
			utils.Info(utils.TagState, "Arena: neither battle nor result, finish")
			return StateHome, nil
		}
	case 4:
		// 领完奖励返回
		input.Back(ctx)
		ctx.ResetTaskRetry("arena")
		return StateHome, nil
	}
	return s.name, nil
}

func (s *ArenaState) Exit(ctx *core.Context) {
	if ctx.TaskRetries["arena"] >= 3 {
		utils.Info(utils.TagState, "Arena: max retries reached")
	}
}

// ProductionState 王国生产
type ProductionState struct {
	baseState
}

func (s *ProductionState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	ctx.IncTaskRetry("production")
	utils.Info(utils.TagState, "Production: entering")
}

func (s *ProductionState) Execute(ctx *core.Context) (StateType, error) {
	img := ctx.GetImage()
	if img == nil {
		return s.name, nil
	}
	step := getStep(ctx, s.name)

	switch step {
	case 0:
		// 进入生产区域/建筑
		input.SafeClick(ctx, ctx.Cfg.Coords.Home.ProductionEntry)
		incStep(ctx, s.name)
		input.Sleep(1500, 2200)
	case 1:
		// 查找完成气泡并收取
		points := ctx.Detector.FindTemplateAll(img, ctx.Cfg.Templates.ProductionBubble, config.Rect{})
		if len(points) > 0 {
			for _, p := range points {
				input.SafeClickXY(ctx, p.X, p.Y)
				input.Sleep(300, 500)
			}
			// 收取后可能弹窗，点关闭
			input.SafeClick(ctx, ctx.Cfg.Coords.Home.CloseX)
			input.Sleep(600, 900)
		}
		// 尝试一键收取/重新派发
		input.SafeClick(ctx, ctx.Cfg.Coords.Production.CollectAll)
		input.Sleep(600, 900)
		input.SafeClick(ctx, ctx.Cfg.Coords.Production.DispatchAll)
		input.Sleep(600, 900)
		incStep(ctx, s.name)
	case 2:
		// 返回主界面
		input.Back(ctx)
		ctx.ResetTaskRetry("production")
		return StateHome, nil
	}
	return s.name, nil
}

// MineExploreState 矿山勘察
type MineExploreState struct {
	baseState
}

func (s *MineExploreState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	ctx.IncTaskRetry("mine_explore")
	utils.Info(utils.TagState, "MineExplore: entering")
}

func (s *MineExploreState) Execute(ctx *core.Context) (StateType, error) {
	img := ctx.GetImage()
	if img == nil {
		return s.name, nil
	}
	step := getStep(ctx, s.name)

	switch step {
	case 0:
		input.SafeClick(ctx, ctx.Cfg.Coords.Home.MineEntry)
		incStep(ctx, s.name)
		input.Sleep(1500, 2200)
	case 1:
		// 切换到勘察标签
		input.SafeClick(ctx, ctx.Cfg.Coords.Mine.ExploreTab)
		incStep(ctx, s.name)
		input.Sleep(1000, 1500)
	case 2:
		// 领取已完成的探索
		if _, _, ok := ctx.Detector.FindTemplate(img, ctx.Cfg.Templates.MineExploreClaim, config.Rect{}); ok {
			input.SafeClick(ctx, ctx.Cfg.Coords.Mine.ClaimTeam1)
			input.Sleep(1000, 1500)
		}
		// 派遣空闲队伍
		if _, _, ok := ctx.Detector.FindTemplate(img, ctx.Cfg.Templates.MineExploreDispatch, config.Rect{}); ok {
			input.SafeClick(ctx, ctx.Cfg.Coords.Mine.DispatchTeam1)
			input.Sleep(1000, 1500)
			input.SafeClick(ctx, ctx.Cfg.Coords.Arena.ConfirmButton) // 确认派遣
			input.Sleep(800, 1200)
		}
		incStep(ctx, s.name)
	case 3:
		input.Back(ctx)
		ctx.ResetTaskRetry("mine_explore")
		return StateHome, nil
	}
	return s.name, nil
}

// MineMiningState 矿山开采
type MineMiningState struct {
	baseState
}

func (s *MineMiningState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	ctx.IncTaskRetry("mine_mining")
	utils.Info(utils.TagState, "MineMining: entering")
}

func (s *MineMiningState) Execute(ctx *core.Context) (StateType, error) {
	img := ctx.GetImage()
	if img == nil {
		return s.name, nil
	}
	step := getStep(ctx, s.name)

	switch step {
	case 0:
		input.SafeClick(ctx, ctx.Cfg.Coords.Home.MineEntry)
		incStep(ctx, s.name)
		input.Sleep(1500, 2200)
	case 1:
		// 切换到开采标签
		input.SafeClick(ctx, ctx.Cfg.Coords.Mine.MiningTab)
		incStep(ctx, s.name)
		input.Sleep(1000, 1500)
	case 2:
		// 收矿
		if _, _, ok := ctx.Detector.FindTemplate(img, ctx.Cfg.Templates.MineMiningCollect, config.Rect{}); ok {
			input.SafeClick(ctx, ctx.Cfg.Coords.Mine.CollectMine)
			input.Sleep(1000, 1500)
		}
		// 继续采矿（点击矿点）
		if _, _, ok := ctx.Detector.FindTemplate(img, ctx.Cfg.Templates.MineMiningRock, config.Rect{}); ok {
			input.SafeClick(ctx, ctx.Cfg.Coords.Mine.MineRock1)
			input.Sleep(800, 1200)
		}
		incStep(ctx, s.name)
	case 3:
		input.Back(ctx)
		ctx.ResetTaskRetry("mine_mining")
		return StateHome, nil
	}
	return s.name, nil
}

// RecoveryState 恢复状态
type RecoveryState struct {
	baseState
	rec *recovery.Manager
}

func (s *RecoveryState) Enter(ctx *core.Context) {
	s.baseState.Enter(ctx)
	ctx.IncTaskRetry("recovery")
	utils.Info(utils.TagState, "Recovery: entering")
}

func (s *RecoveryState) Execute(ctx *core.Context) (StateType, error) {
	retry := ctx.TaskRetries["recovery"]
	var level recovery.Level
	switch {
	case retry <= 1:
		level = recovery.LevelSoftReset
	case retry <= 3:
		level = recovery.LevelHardReset
	default:
		level = recovery.LevelFatal
	}

	err := s.rec.Recover(ctx, level)
	if err != nil {
		return s.name, err
	}

	if level == recovery.LevelFatal {
		ctx.StopRequested = true
		return s.name, fmt.Errorf("fatal recovery")
	}
	if level >= recovery.LevelHardReset {
		return StateBoot, nil
	}
	return StateHome, nil
}

func (s *RecoveryState) Exit(ctx *core.Context) {
	ctx.ResetTaskRetry("recovery")
}
