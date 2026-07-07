package vision

import (
	"image"

	"sunch/superbin-cookie-autogo/internal/config"
)

// Page names
const (
	PageUnknown   = "unknown"
	PageHome      = "home"
	PageArena     = "arena"
	PageProduction= "production"
	PageMine      = "mine"
	PageBattle    = "battle"
	PageVictory   = "victory"
	PageDefeat    = "defeat"
	PageLoading   = "loading"
)

// PageDetector 负责识别当前游戏页面
type PageDetector struct {
	det *Detector
}

func NewPageDetector(det *Detector) *PageDetector {
	return &PageDetector{det: det}
}

// Detect 返回当前页面名称
func (pd *PageDetector) Detect(img *image.NRGBA) string {
	cfg := pd.det.Cfg.Pages
	checks := []struct {
		name    string
		pattern config.PagePattern
	}{
		{PageLoading, cfg.Loading},
		{PageVictory, cfg.Victory},
		{PageDefeat, cfg.Defeat},
		{PageBattle, cfg.Battle},
		{PageArena, cfg.Arena},
		{PageProduction, cfg.Production},
		{PageMine, cfg.Mine},
		{PageHome, cfg.Home},
	}
	for _, c := range checks {
		if pd.det.MultiColor(img, c.pattern.ColorStr, float32(c.pattern.Sim)) {
			return c.name
		}
	}
	return PageUnknown
}

// IsHome 是否在王国主界面
func (pd *PageDetector) IsHome(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Home.ColorStr, float32(pd.det.Cfg.Pages.Home.Sim))
}

// IsArena 是否在竞技场
func (pd *PageDetector) IsArena(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Arena.ColorStr, float32(pd.det.Cfg.Pages.Arena.Sim))
}

// IsProduction 是否在生产界面
func (pd *PageDetector) IsProduction(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Production.ColorStr, float32(pd.det.Cfg.Pages.Production.Sim))
}

// IsMine 是否在矿山界面
func (pd *PageDetector) IsMine(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Mine.ColorStr, float32(pd.det.Cfg.Pages.Mine.Sim))
}

// IsBattle 是否在战斗中
func (pd *PageDetector) IsBattle(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Battle.ColorStr, float32(pd.det.Cfg.Pages.Battle.Sim))
}

// IsVictory 是否胜利结算
func (pd *PageDetector) IsVictory(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Victory.ColorStr, float32(pd.det.Cfg.Pages.Victory.Sim))
}

// IsDefeat 是否失败结算
func (pd *PageDetector) IsDefeat(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Defeat.ColorStr, float32(pd.det.Cfg.Pages.Defeat.Sim))
}

// IsLoading 是否加载中
func (pd *PageDetector) IsLoading(img *image.NRGBA) bool {
	return pd.det.MultiColor(img, pd.det.Cfg.Pages.Loading.ColorStr, float32(pd.det.Cfg.Pages.Loading.Sim))
}
