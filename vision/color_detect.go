package vision

import (
	"image"

	"sunch/superbin-cookie-autogo/internal/config"
)

// ColorDetect 提供颜色检测的高层封装
type ColorDetect struct {
	det *Detector
}

func NewColorDetect(det *Detector) *ColorDetect {
	return &ColorDetect{det: det}
}

// Match 单点比色
func (cd *ColorDetect) Match(img *image.NRGBA, p config.Point, colorStr string, sim float32) bool {
	px, py := cd.det.Screen.ScalePoint(p)
	actual := pixelAt(img, px, py)
	target := parseColor(colorStr)
	offset := "000000"
	if idx := len(target); idx < len(colorStr) {
		// 简易解析，完整解析交给 detector 的 colorMatch
	}
	return colorMatch(actual, target, offset, sim)
}

// FindColor 在区域内查找颜色
func (cd *ColorDetect) FindColor(img *image.NRGBA, region config.Rect, colorStr string, sim float32, dir int) (int, int) {
	return cd.det.FindColorOnImage(img, region, colorStr, sim, dir)
}

// MultiColor 多点比色
func (cd *ColorDetect) MultiColor(img *image.NRGBA, colorStr string, sim float32) bool {
	return cd.det.MultiColor(img, colorStr, sim)
}

// HasColorCount 判断区域内匹配颜色的像素数量是否超过阈值
func (cd *ColorDetect) HasColorCount(img *image.NRGBA, region config.Rect, colorStr string, sim float32, minCount int) bool {
	r := cd.det.Screen.ScaleRect(region)
	count := 0
	for y := r.Y1; y < r.Y2 && y < img.Bounds().Dy(); y += 4 {
		for x := r.X1; x < r.X2 && x < img.Bounds().Dx(); x += 4 {
			actual := pixelAt(img, x, y)
			if colorMatch(actual, parseColor(colorStr), "000000", sim) {
				count++
			}
		}
	}
	return count >= minCount
}
