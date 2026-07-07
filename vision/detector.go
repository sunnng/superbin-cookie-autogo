package vision

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/Dasongzi1366/AutoGo/files"
	"github.com/Dasongzi1366/AutoGo/images"
	"github.com/Dasongzi1366/AutoGo/ppocr"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/types"
	"sunch/superbin-cookie-autogo/internal/utils"
)

// Detector 是统一的图像检测门面
type Detector struct {
	Cfg       *config.Config
	Screen    types.Scaler
	OcrEngine *ppocr.Ppocr
	templates map[string]*[]byte
}

func NewDetector(cfg *config.Config, screen types.Scaler) *Detector {
	return &Detector{
		Cfg:       cfg,
		Screen:    screen,
		OcrEngine: ppocr.New("v5"),
		templates: make(map[string]*[]byte),
	}
}

// Close 释放 OCR 等资源
func (d *Detector) Close() {
	if d.OcrEngine != nil {
		d.OcrEngine.Close()
	}
}

// LoadTemplate 加载模板字节，优先 SDCard，其次 embed 占位图
func (d *Detector) LoadTemplate(name string) *[]byte {
	if data, ok := d.templates[name]; ok {
		return data
	}
	// 1. 优先从 SDCard 加载
	if d.Cfg.UseSdcardAssets {
		path := d.Cfg.AssetSdcardDir + name
		if files.Exists(path) {
			data := files.ReadBytes(path)
			if len(data) > 0 {
				d.templates[name] = &data
				return &data
			}
		}
	}
	// 2. 从 embed 回退
	if d.Cfg.UseEmbedAssets {
		embedPath := "assets/templates/" + name
		data, err := embedFS.ReadFile(embedPath)
		if err == nil && len(data) > 0 {
			d.templates[name] = &data
			return &data
		}
	}
	utils.Errorf(utils.TagVision, "template not found: %s", name)
	return nil
}

// decodeTemplate 解码模板字节为图像
func (d *Detector) decodeTemplate(name string) *image.NRGBA {
	tpl := d.LoadTemplate(name)
	if tpl == nil {
		return nil
	}
	img := images.ReadFromBytes(*tpl)
	if img == nil {
		utils.Errorf(utils.TagVision, "decode template failed: %s", name)
	}
	return img
}

// FindTemplate 在已有截图中查找单个模板，返回左上角坐标
func (d *Detector) FindTemplate(img *image.NRGBA, name string, region config.Rect) (int, int, bool) {
	tpl := d.decodeTemplate(name)
	if tpl == nil {
		return -1, -1, false
	}
	r := d.searchRegion(img, region)
	x, y := matchTemplate(img, tpl, r, float32(d.Cfg.ImageSim))
	return x, y, x != -1
}

// FindTemplateAll 查找所有匹配位置（去重间隔为模板宽高的一半）
func (d *Detector) FindTemplateAll(img *image.NRGBA, name string, region config.Rect) []images.Point {
	tpl := d.decodeTemplate(name)
	if tpl == nil {
		return nil
	}
	r := d.searchRegion(img, region)
	return matchTemplateAll(img, tpl, r, float32(d.Cfg.ImageSim))
}

// searchRegion 确定实际搜索区域
func (d *Detector) searchRegion(img *image.NRGBA, region config.Rect) config.Rect {
	if region.X1 != 0 || region.Y1 != 0 || region.X2 != 0 || region.Y2 != 0 {
		return d.Screen.ScaleRect(region)
	}
	w, h := d.Screen.Size()
	return config.Rect{X1: 0, Y1: 0, X2: w, Y2: h}
}

// matchTemplate 简单模板匹配：采样对比，返回首个匹配位置
func matchTemplate(img, tpl *image.NRGBA, region config.Rect, sim float32) (int, int) {
	pts := matchTemplateAll(img, tpl, region, sim)
	if len(pts) == 0 {
		return -1, -1
	}
	return pts[0].X, pts[0].Y
}

// matchTemplateAll 返回所有匹配位置
func matchTemplateAll(img, tpl *image.NRGBA, region config.Rect, sim float32) []images.Point {
	var matches []images.Point
	iw := img.Bounds().Dx()
	ih := img.Bounds().Dy()
	tw := tpl.Bounds().Dx()
	th := tpl.Bounds().Dy()
	if tw > iw || th > ih {
		return nil
	}
	x1, y1 := max(region.X1, 0), max(region.Y1, 0)
	x2 := min(region.X2, iw-tw)
	y2 := min(region.Y2, ih-th)
	if x2 <= x1 || y2 <= y1 {
		return nil
	}

	step := 2 // 搜索步长，可调整
	sampleStep := 4 // 模板内采样步长
	required := int(float32(sampleCount(tw, th, sampleStep)) * sim)

	for y := y1; y <= y2; y += step {
		for x := x1; x <= x2; x += step {
			if matched := compareTemplate(img, tpl, x, y, sampleStep, required); matched {
				matches = append(matches, images.Point{X: x, Y: y})
				// 跳过邻近区域，避免重复
				x += tw / 2
			}
		}
	}
	return matches
}

// sampleCount 估算采样点数
func sampleCount(w, h, step int) int {
	cw := (w + step - 1) / step
	ch := (h + step - 1) / step
	if cw < 1 {
		cw = 1
	}
	if ch < 1 {
		ch = 1
	}
	return cw * ch
}

// compareTemplate 在 img 的 (x,y) 位置对比模板，采用采样点
func compareTemplate(img, tpl *image.NRGBA, x, y, step, required int) bool {
	matched := 0
	tw := tpl.Bounds().Dx()
	th := tpl.Bounds().Dy()
	for ty := 0; ty < th; ty += step {
		for tx := 0; tx < tw; tx += step {
			// 把模板左上角第一个像素当作透明色跳过（类似 opencv isTransparent）
			if tx == 0 && ty == 0 {
				continue
			}
			tc := pixelAt(tpl, tx, ty)
			ic := pixelAt(img, x+tx, y+ty)
			if colorMatch(ic, tc, "101010", 0.9) {
				matched++
			}
		}
	}
	return matched >= required
}

// MultiColor 在已有截图上执行多点比色
// colorStr 格式: "x,y,color-offset|x,y,color-offset|..."
func (d *Detector) MultiColor(img *image.NRGBA, colorStr string, sim float32) bool {
	checks := parseMultiColorString(colorStr)
	if len(checks) == 0 {
		return false
	}
	for _, c := range checks {
		px, py := d.Screen.ScalePoint(config.Point{X: c.X, Y: c.Y})
		if px >= img.Bounds().Dx() || py >= img.Bounds().Dy() || px < 0 || py < 0 {
			return false
		}
		actual := pixelAt(img, px, py)
		if !colorMatch(actual, c.Color, c.Offset, sim) {
			return false
		}
	}
	return true
}

// FindColorOnImage 在已有截图上查找颜色，返回首个坐标
func (d *Detector) FindColorOnImage(img *image.NRGBA, region config.Rect, colorStr string, sim float32, dir int) (int, int) {
	r := d.Screen.ScaleRect(region)
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if r.X2 == 0 {
		r.X2 = w
	}
	if r.Y2 == 0 {
		r.Y2 = h
	}
	target := parseColor(colorStr)
	xs, xe, xstep := r.X1, r.X2, 1
	ys, ye, ystep := r.Y1, r.Y2, 1
	switch dir {
	case 1: // 从右到左，从上到下
		xs, xe, xstep = r.X2-1, r.X1-1, -1
	case 2: // 从左到右，从下到上
		ys, ye, ystep = r.Y2-1, r.Y1-1, -1
	case 3: // 从右到左，从下到上
		xs, xe, xstep = r.X2-1, r.X1-1, -1
		ys, ye, ystep = r.Y2-1, r.Y1-1, -1
	}
	for y := ys; y != ye; y += ystep {
		for x := xs; x != xe; x += xstep {
			actual := pixelAt(img, x, y)
			if colorMatch(actual, target, "000000", sim) {
				return x, y
			}
		}
	}
	return -1, -1
}

// OCR 在截图指定区域识别文字
func (d *Detector) OCR(img *image.NRGBA, region config.Rect) []ppocr.Result {
	r := d.Screen.ScaleRect(region)
	roi := images.Clip(img, r.X1, r.Y1, r.X2, r.Y2)
	if roi == nil {
		return nil
	}
	return d.OcrEngine.OcrFromImage(roi, d.Cfg.OCRTextColor)
}

// OCRFind 在区域中查找包含指定文字的结果
func (d *Detector) OCRFind(img *image.NRGBA, region config.Rect, text string) *ppocr.Result {
	results := d.OCR(img, region)
	for i := range results {
		if strings.Contains(results[i].Label, text) {
			return &results[i]
		}
	}
	return nil
}

// pixelAt 读取 NRGBA 图像指定坐标的颜色（返回 "RRGGBB"）
func pixelAt(img *image.NRGBA, x, y int) string {
	c := img.NRGBAAt(x, y)
	r, g, b := c.R, c.G, c.B
	return fmt.Sprintf("%02X%02X%02X", r, g, b)
}

// colorMatch 比较两个颜色是否匹配（支持偏色）
func colorMatch(actual, target, offset string, sim float32) bool {
	a, ok1 := hexToRGB(actual)
	t, ok2 := hexToRGB(target)
	o, ok3 := hexToRGB(offset)
	if !ok1 || !ok2 || !ok3 {
		return false
	}
	matches := 0
	for i := 0; i < 3; i++ {
		lo := int(t[i]) - int(o[i])
		hi := int(t[i]) + int(o[i])
		if lo < 0 {
			lo = 0
		}
		if hi > 255 {
			hi = 255
		}
		if int(a[i]) >= lo && int(a[i]) <= hi {
			matches++
		}
	}
	return float32(matches)/3.0 >= sim
}

func hexToRGB(s string) ([3]uint8, bool) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if len(s) < 6 {
		return [3]uint8{}, false
	}
	s = s[:6]
	var out [3]uint8
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(s[i*2:i*2+2], 16, 8)
		if err != nil {
			return [3]uint8{}, false
		}
		out[i] = uint8(v)
	}
	return out, true
}

type colorCheck struct {
	X      int
	Y      int
	Color  string
	Offset string
}

func parseMultiColorString(s string) []colorCheck {
	parts := strings.Split(s, "|")
	out := make([]colorCheck, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fields := strings.Split(part, ",")
		if len(fields) != 3 {
			continue
		}
		x, err1 := strconv.Atoi(strings.TrimSpace(fields[0]))
		y, err2 := strconv.Atoi(strings.TrimSpace(fields[1]))
		if err1 != nil || err2 != nil {
			continue
		}
		colorPart := strings.TrimSpace(fields[2])
		color := colorPart
		offset := "000000"
		if idx := strings.Index(colorPart, "-"); idx >= 0 {
			color = colorPart[:idx]
			offset = colorPart[idx+1:]
		}
		out = append(out, colorCheck{X: x, Y: y, Color: color, Offset: offset})
	}
	return out
}

func parseColor(s string) string {
	s = strings.TrimSpace(strings.ToUpper(s))
	if idx := strings.Index(s, "-"); idx >= 0 {
		return s[:idx]
	}
	return s
}

// NRGBAtoColor 辅助：将 image/color.Color 转为 NRGBA
func NRGBAtoColor(c color.Color) color.NRGBA {
	r, g, b, a := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}
