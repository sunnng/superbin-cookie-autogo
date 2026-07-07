package input

import (
	"math/rand"
	"time"

	"github.com/Dasongzi1366/AutoGo/motion"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
	"sunch/superbin-cookie-autogo/internal/utils"
)

// SafeClick 对配置中的基础坐标进行缩放后执行点击，并加入随机偏移
func SafeClick(ctx *core.Context, p config.Point) bool {
	return SafeClickXY(ctx, p.X, p.Y)
}

// SafeClickXY 带边界检查的点击
func SafeClickXY(ctx *core.Context, x, y int) bool {
	if ctx.Cfg.DryRun {
		utils.Infof(utils.TagInput, "[DryRun] click (%d,%d)", x, y)
		return true
	}
	sx, sy := ctx.Screen.ScalePoint(config.Point{X: x, Y: y})
	sx += randRange(-5, 5)
	sy += randRange(-5, 5)
	w, h := ctx.Screen.Size()
	if sx < 0 || sy < 0 || sx >= w || sy >= h {
		utils.Errorf(utils.TagInput, "click out of bounds: (%d,%d) screen=%dx%d", sx, sy, w, h)
		return false
	}
	motion.Click(sx, sy, 0, ctx.Cfg.DisplayID)
	Sleep(50, 120)
	return true
}

// SafeLongClick 长按
func SafeLongClick(ctx *core.Context, p config.Point, duration int) bool {
	if ctx.Cfg.DryRun {
		utils.Infof(utils.TagInput, "[DryRun] longClick (%d,%d) %dms", p.X, p.Y, duration)
		return true
	}
	sx, sy := ctx.Screen.ScalePoint(p)
	motion.LongClick(sx, sy, duration, 0, ctx.Cfg.DisplayID)
	Sleep(50, 120)
	return true
}

// SafeSwipe 滑动
func SafeSwipe(ctx *core.Context, from, to config.Point, duration int) bool {
	if ctx.Cfg.DryRun {
		utils.Infof(utils.TagInput, "[DryRun] swipe (%d,%d)->(%d,%d) %dms", from.X, from.Y, to.X, to.Y, duration)
		return true
	}
	x1, y1 := ctx.Screen.ScalePoint(from)
	x2, y2 := ctx.Screen.ScalePoint(to)
	motion.Swipe2(x1, y1, x2, y2, duration, 0, ctx.Cfg.DisplayID)
	Sleep(50, 120)
	return true
}

// Back 模拟返回键
func Back(ctx *core.Context) {
	if ctx.Cfg.DryRun {
		utils.Info(utils.TagInput, "[DryRun] Back")
		return
	}
	motion.Back(ctx.Cfg.DisplayID)
	Sleep(300, 500)
}

// Home 模拟Home键
func Home(ctx *core.Context) {
	if ctx.Cfg.DryRun {
		utils.Info(utils.TagInput, "[DryRun] Home")
		return
	}
	motion.Home(ctx.Cfg.DisplayID)
	Sleep(500, 800)
}

// Sleep 随机睡眠 ms
func Sleep(minMs, maxMs int) {
	if maxMs <= minMs {
		time.Sleep(time.Duration(minMs) * time.Millisecond)
		return
	}
	time.Sleep(time.Duration(rand.Intn(maxMs-minMs)+minMs) * time.Millisecond)
}

func randRange(min, max int) int {
	if min == max {
		return min
	}
	return rand.Intn(max-min) + min
}
