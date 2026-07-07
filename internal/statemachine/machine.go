package statemachine

import (
	"time"

	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/input"
	"sunch/superbin-cookie-autogo/internal/recovery"
	"sunch/superbin-cookie-autogo/internal/scheduler"
	"sunch/superbin-cookie-autogo/internal/utils"
	"sunch/superbin-cookie-autogo/vision"
)

// StateType 状态类型
type StateType string

const (
	StateBoot        StateType = "boot"
	StateHome        StateType = "home"
	StateArena       StateType = "arena"
	StateProduction  StateType = "production"
	StateMineExplore StateType = "mine_explore"
	StateMineMining  StateType = "mine_mining"
	StateRecovery    StateType = "recovery"
	StateIdle        StateType = "idle"
)

// State 状态接口
type State interface {
	Name() StateType
	Enter(ctx *core.Context)
	Execute(ctx *core.Context) (StateType, error)
	Exit(ctx *core.Context)
}

// Machine 状态机
type Machine struct {
	Cfg       *config.Config
	Current   State
	States    map[StateType]State
	Rec       *recovery.Manager
	PageDet   *vision.PageDetector
	Scheduler *scheduler.Scheduler
	stateType StateType
}

func NewMachine(cfg *config.Config, rec *recovery.Manager, pageDet *vision.PageDetector, sch *scheduler.Scheduler) *Machine {
	m := &Machine{
		Cfg:       cfg,
		States:    make(map[StateType]State),
		Rec:       rec,
		PageDet:   pageDet,
		Scheduler: sch,
	}
	m.States[StateBoot] = &BootState{baseState{name: StateBoot}}
	m.States[StateHome] = &HomeState{baseState{name: StateHome}, sch}
	m.States[StateArena] = &ArenaState{baseState{name: StateArena}}
	m.States[StateProduction] = &ProductionState{baseState{name: StateProduction}}
	m.States[StateMineExplore] = &MineExploreState{baseState{name: StateMineExplore}}
	m.States[StateMineMining] = &MineMiningState{baseState{name: StateMineMining}}
	m.States[StateRecovery] = &RecoveryState{baseState{name: StateRecovery}, rec}
	m.States[StateIdle] = &IdleState{baseState{name: StateIdle}}
	return m
}

// Start 初始化并进入 Boot 状态
func (m *Machine) Start(ctx *core.Context) {
	m.Transition(ctx, StateBoot)
}

// Transition 切换到指定状态
func (m *Machine) Transition(ctx *core.Context, to StateType) {
	if m.Current != nil {
		m.Current.Exit(ctx)
	}
	next, ok := m.States[to]
	if !ok {
		utils.Errorf(utils.TagState, "unknown state: %s", to)
		next = m.States[StateRecovery]
	}
	m.Current = next
	m.stateType = to
	ctx.CurrentState = string(to)
	ctx.StateEntered = time.Now()
	utils.Infof(utils.TagState, "transition to %s", to)
	m.Current.Enter(ctx)
}

// Tick 执行一次状态机 tick
func (m *Machine) Tick(ctx *core.Context) {
	if ctx.StopRequested {
		return
	}
	ctx.RefreshHeartbeat()

	// 截图
	img := ctx.Screen.Capture()
	ctx.SetImage(img)

	// 异常检测
	if level, handled := m.Rec.CheckAnomaly(ctx, img); handled {
		if level >= recovery.LevelSoftReset {
			m.Transition(ctx, StateRecovery)
			return
		}
	}

	// 状态超时
	if time.Since(ctx.StateEntered) > time.Duration(ctx.Cfg.StateTimeoutSec)*time.Second {
		utils.Errorf(utils.TagState, "state %s timeout", m.stateType)
		m.Transition(ctx, StateRecovery)
		return
	}

	// 执行当前状态
	next, err := m.Current.Execute(ctx)
	if err != nil {
		utils.Errorf(utils.TagState, "state %s error: %v", m.stateType, err)
		m.Transition(ctx, StateRecovery)
		return
	}
	if next != m.stateType {
		m.Transition(ctx, next)
	}
}

// Run 主循环
func (m *Machine) Run(ctx *core.Context) {
	m.Start(ctx)
	for !ctx.StopRequested {
		m.Tick(ctx)
		input.Sleep(500, 800)
	}
	utils.Info(utils.TagState, "state machine stopped")
}

type baseState struct {
	name StateType
}

func (b *baseState) Name() StateType { return b.name }
func (b *baseState) Enter(ctx *core.Context) {
	ctx.StateData[string(b.name)+"_step"] = 0
}
func (b *baseState) Exit(ctx *core.Context) {}

func stepKey(name StateType) string {
	return string(name) + "_step"
}

func getStep(ctx *core.Context, name StateType) int {
	v, ok := ctx.StateData[stepKey(name)]
	if !ok {
		return 0
	}
	if i, ok := v.(int); ok {
		return i
	}
	return 0
}

func setStep(ctx *core.Context, name StateType, step int) {
	ctx.StateData[stepKey(name)] = step
}

func incStep(ctx *core.Context, name StateType) {
	setStep(ctx, name, getStep(ctx, name)+1)
}
