package types

import "sunch/superbin-cookie-autogo/internal/config"

// Scaler 提供坐标缩放能力，由 core.Screen 实现
type Scaler interface {
	ScalePoint(p config.Point) (int, int)
	ScaleRect(r config.Rect) config.Rect
	ScaleX(x int) int
	ScaleY(y int) int
	Size() (int, int)
}
