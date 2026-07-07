package core

import (
	"image"
	"math"

	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/images"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/utils"
)

// Screen 封装截图与坐标缩放
type Screen struct {
	Cfg    *config.Config
	width  int
	height int
}

func NewScreen(cfg *config.Config) *Screen {
	return &Screen{Cfg: cfg}
}

// Init 获取实际分辨率并计算缩放比例
func (s *Screen) Init() error {
	w, h, _, _ := device.GetDisplayInfo(s.Cfg.DisplayID)
	s.width = w
	s.height = h
	s.Cfg.ActualResolution = config.Resolution{Width: w, Height: h}
	utils.Infof(utils.TagApp, "screen actual resolution: %dx%d, base: %dx%d",
		w, h, s.Cfg.BaseResolution.Width, s.Cfg.BaseResolution.Height)
	return nil
}

// Size 返回实际屏幕宽高
func (s *Screen) Size() (int, int) {
	if s.width == 0 {
		s.Init()
	}
	return s.width, s.height
}

// Capture 截取全屏
func (s *Screen) Capture() *image.NRGBA {
	img := images.CaptureScreen(0, 0, 0, 0, s.Cfg.DisplayID)
	return img
}

// ScalePoint 将基础分辨率坐标缩放到实际分辨率
func (s *Screen) ScalePoint(p config.Point) (int, int) {
	if s.width == 0 || s.height == 0 {
		s.Init()
	}
	baseW := s.Cfg.BaseResolution.Width
	baseH := s.Cfg.BaseResolution.Height
	if baseW == 0 || baseH == 0 {
		return p.X, p.Y
	}
	scaleX := float64(s.width) / float64(baseW)
	scaleY := float64(s.height) / float64(baseH)
	return int(math.Round(float64(p.X) * scaleX)), int(math.Round(float64(p.Y) * scaleY))
}

// ScaleRect 将基础分辨率矩形缩放到实际分辨率
func (s *Screen) ScaleRect(r config.Rect) config.Rect {
	x1, y1 := s.ScalePoint(config.Point{X: r.X1, Y: r.Y1})
	x2, y2 := s.ScalePoint(config.Point{X: r.X2, Y: r.Y2})
	return config.Rect{X1: x1, Y1: y1, X2: x2, Y2: y2}
}

// ScaleX 仅缩放 X
func (s *Screen) ScaleX(x int) int {
	if s.width == 0 {
		s.Init()
	}
	return int(math.Round(float64(x) * float64(s.width) / float64(s.Cfg.BaseResolution.Width)))
}

// ScaleY 仅缩放 Y
func (s *Screen) ScaleY(y int) int {
	if s.height == 0 {
		s.Init()
	}
	return int(math.Round(float64(y) * float64(s.height) / float64(s.Cfg.BaseResolution.Height)))
}
