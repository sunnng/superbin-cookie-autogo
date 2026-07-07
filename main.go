package main

import (
	"github.com/Dasongzi1366/AutoGo/apkctl"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/recovery"
	"sunch/superbin-cookie-autogo/internal/scheduler"
	"sunch/superbin-cookie-autogo/internal/statemachine"
	"sunch/superbin-cookie-autogo/internal/utils"
	"sunch/superbin-cookie-autogo/vision"
)

func main() {
	cfg := &config.GlobalConfig

	utils.Info(utils.TagMain, "==============================")
	utils.Info(utils.TagMain, "CookieRun: Kingdom AutoGo 脚本启动")
	utils.Info(utils.TagMain, "==============================")

	// 初始化屏幕
	screen := core.NewScreen(cfg)
	if err := screen.Init(); err != nil {
		utils.Errorf(utils.TagMain, "screen init failed: %v", err)
		return
	}

	// 初始化应用管理器
	appMgr := core.NewAppManager(cfg)

	// 初始化视觉检测
	detector := vision.NewDetector(cfg, screen)
	defer detector.Close()
	pageDet := vision.NewPageDetector(detector)
	colorDet := vision.NewColorDetect(detector)
	_ = colorDet

	// 初始化调度器并注册任务
	sch := scheduler.NewScheduler(cfg)
	for _, t := range scheduler.BuildTasks(cfg, detector) {
		sch.Register(t)
	}

	// 初始化上下文
	ctx := core.NewContext(cfg, appMgr, screen, detector, pageDet)

	// 初始化恢复管理器
	recMgr := recovery.NewManager(cfg, appMgr, detector)

	// 注册 APK 生命周期事件（暂停/恢复/停止）
	apkctl.RegEvent(apkctl.EventPause, func() {
		utils.Info(utils.TagMain, "APK paused by user")
	})
	apkctl.RegEvent(apkctl.EventResume, func() {
		utils.Info(utils.TagMain, "APK resumed")
		ctx.RefreshHeartbeat()
	})
	apkctl.RegEvent(apkctl.EventStop, func() {
		utils.Info(utils.TagMain, "APK stop requested")
		ctx.StopRequested = true
	})

	// 启动看门狗
	go recMgr.Watchdog(ctx)

	// 启动状态机主循环
	machine := statemachine.NewMachine(cfg, recMgr, pageDet, sch)
	machine.Run(ctx)

	utils.Info(utils.TagMain, "脚本已停止")
}
