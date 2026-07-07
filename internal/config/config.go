package config

import "time"

// 冲呀！饼干人王国 自动化脚本配置
// 用户需要根据实际情况修改 GamePackage、BaseResolution、模板文件名与坐标。

type Point struct {
	X int
	Y int
}

type Rect struct {
	X1 int
	Y1 int
	X2 int
	Y2 int
}

// GlobalConfig 是脚本运行时的全局配置实例
var GlobalConfig = Config{
	// 调试
	DryRun:             false,
	DebugScreenshotDir: "/sdcard/cookie_autogo/debug/",

	// 显示与缩放
	DisplayID:      0,
	BaseResolution: Resolution{Width: 1920, Height: 1080},

	// 游戏包名（请按实际版本修改）
	// 中国版示例：com.tencent.tmgp.ck
	// 国际版示例：com.devsisters.ck
	GamePackage:  "com.tencent.tmgp.ck",
	GameActivity: "",

	// 识别阈值
	ColorSim:  0.9,
	ImageSim:  0.8,
	SwipeDur:  500,
	ClickDur:  100,
	LongPress: 1000,

	// OCR 文字颜色（白底黑字等，按实际调整）
	OCRTextColor: "FFFFFF-101010",

	// 超时
	WatchdogTimeoutSec: 60,
	StateTimeoutSec:    120,
	MaxRestartPerHour:  3,

	// 模板资源路径（运行时优先从 SDCard 加载，找不到则回退到 embed 占位图）
	AssetSdcardDir:   "/sdcard/cookie_autogo/assets/",
	AssetEmbedDir:    "assets/templates",
	UseSdcardAssets:  true,
	UseEmbedAssets:   true,

	// 任务默认配置
	Tasks: []TaskConfig{
		{
			ID:            "production",
			Name:          "王国生产",
			Priority:      100,
			Interval:      5 * time.Minute,
			WindowStart:   "00:00",
			WindowEnd:     "23:59",
			MaxRunsPerDay: 288,
		},
		{
			ID:            "arena",
			Name:          "王国竞技场",
			Priority:      70,
			Interval:      30 * time.Minute,
			WindowStart:   "08:00",
			WindowEnd:     "23:55",
			MaxRunsPerDay: 50,
		},
		{
			ID:            "mine_mining",
			Name:          "矿山开采",
			Priority:      50,
			Interval:      20 * time.Minute,
			WindowStart:   "00:00",
			WindowEnd:     "23:59",
			MaxRunsPerDay: 200,
		},
		{
			ID:            "mine_explore",
			Name:          "矿山勘察",
			Priority:      40,
			Interval:      4 * time.Hour,
			WindowStart:   "00:00",
			WindowEnd:     "23:59",
			MaxRunsPerDay: 10,
		},
		{
			ID:            "daily_reset",
			Name:          "每日重置",
			Priority:      200,
			Interval:      24 * time.Hour,
			WindowStart:   "05:00",
			WindowEnd:     "05:30",
			MaxRunsPerDay: 1,
		},
	},

	// 页面识别锚点（示例，请按真实 UI 修改）
	Pages: PageConfig{
		Home: PagePattern{
			Name:     "home",
			ColorStr: "100,100,FFFFFF-101010|200,200,FFAA00-101010|300,300,00AAFF-101010",
			Sim:      0.9,
		},
		Arena: PagePattern{
			Name:     "arena",
			ColorStr: "150,80,FF0000-101010|400,80,FFFFFF-101010|900,500,00FF00-101010",
			Sim:      0.9,
		},
		Production: PagePattern{
			Name:     "production",
			ColorStr: "500,200,FFCC00-101010|600,200,FFFFFF-101010|700,200,FF0000-101010",
			Sim:      0.9,
		},
		Mine: PagePattern{
			Name:     "mine",
			ColorStr: "800,100,888888-101010|850,100,AAAAAA-101010|900,100,CCCCCC-101010",
			Sim:      0.9,
		},
		Battle: PagePattern{
			Name:     "battle",
			ColorStr: "960,540,FF0000-101010|100,100,FFFFFF-101010|1820,980,00FF00-101010",
			Sim:      0.85,
		},
		Victory: PagePattern{
			Name:     "victory",
			ColorStr: "960,200,FFD700-101010|900,540,FFFFFF-101010|1020,540,FFFFFF-101010",
			Sim:      0.85,
		},
		Defeat: PagePattern{
			Name:     "defeat",
			ColorStr: "960,200,AAAAAA-101010|900,540,FFFFFF-101010|1020,540,FFFFFF-101010",
			Sim:      0.85,
		},
		Loading: PagePattern{
			Name:     "loading",
			ColorStr: "960,540,FFFFFF-101010|950,540,FFFFFF-101010|970,540,FFFFFF-101010",
			Sim:      0.9,
		},
	},

	// 模板文件清单（用户需替换为真实截图）
	Templates: TemplateConfig{
		HomeCastle:        "home_castle.png",
		ArenaIcon:         "arena_icon.png",
		ArenaFight:        "arena_fight.png",
		ArenaVictory:      "arena_victory.png",
		ArenaDefeat:       "arena_defeat.png",
		ArenaClaim:        "arena_claim.png",
		ProductionBubble:  "production_bubble.png",
		ProductionCollect: "production_collect.png",
		ProductionDispatch:"production_dispatch.png",
		MineIcon:          "mine_icon.png",
		MineExploreTab:    "mine_explore_tab.png",
		MineExploreDispatch:"mine_explore_dispatch.png",
		MineExploreClaim:  "mine_explore_claim.png",
		MineMiningTab:     "mine_mining_tab.png",
		MineMiningRock:    "mine_mining_rock.png",
		MineMiningCollect: "mine_mining_collect.png",
		CloseX:            "close_x.png",
		OkButton:          "ok_button.png",
		BackButton:        "back_button.png",
		LoadingSpinner:    "loading_spinner.png",
		RewardPopup:       "reward_popup.png",
	},

	// 坐标（基于 BaseResolution，会被自动缩放）
	Coords: CoordsConfig{
		Home: HomeCoords{
			ArenaEntry:      Point{1500, 200},
			ProductionEntry: Point{1600, 500},
			MineEntry:       Point{1700, 800},
			CloseX:          Point{1850, 60},
		},
		Arena: ArenaCoords{
			FightButton:    Point{1500, 900},
			SkipButton:     Point{1700, 80},
			ConfirmButton:  Point{960, 900},
			VictoryClaim:   Point{960, 960},
		},
		Production: ProductionCoords{
			CollectAll:     Point{1700, 80},
			DispatchAll:    Point{1500, 80},
		},
		Mine: MineCoords{
			ExploreTab:     Point{300, 100},
			MiningTab:      Point{600, 100},
			DispatchTeam1:  Point{500, 600},
			ClaimTeam1:     Point{500, 600},
			MineRock1:      Point{800, 500},
			CollectMine:    Point{960, 900},
		},
	},
}

type Resolution struct {
	Width  int
	Height int
}

type Config struct {
	DryRun             bool
	DebugScreenshotDir string

	DisplayID      int
	BaseResolution Resolution
	ActualResolution Resolution

	GamePackage  string
	GameActivity string

	ColorSim float64
	ImageSim float64
	SwipeDur int
	ClickDur int
	LongPress int

	OCRTextColor string

	WatchdogTimeoutSec int
	StateTimeoutSec    int
	MaxRestartPerHour  int

	AssetSdcardDir  string
	AssetEmbedDir   string
	UseSdcardAssets bool
	UseEmbedAssets  bool

	Tasks     []TaskConfig
	Pages     PageConfig
	Templates TemplateConfig
	Coords    CoordsConfig
}

type TaskConfig struct {
	ID            string
	Name          string
	Priority      int
	Interval      time.Duration
	WindowStart   string
	WindowEnd     string
	MaxRunsPerDay int
}

type PageConfig struct {
	Home       PagePattern
	Arena      PagePattern
	Production PagePattern
	Mine       PagePattern
	Battle     PagePattern
	Victory    PagePattern
	Defeat     PagePattern
	Loading    PagePattern
}

type PagePattern struct {
	Name     string
	ColorStr string
	Sim      float64
}

type TemplateConfig struct {
	HomeCastle         string
	ArenaIcon          string
	ArenaFight         string
	ArenaVictory       string
	ArenaDefeat        string
	ArenaClaim         string
	ProductionBubble   string
	ProductionCollect  string
	ProductionDispatch string
	MineIcon           string
	MineExploreTab     string
	MineExploreDispatch string
	MineExploreClaim   string
	MineMiningTab      string
	MineMiningRock     string
	MineMiningCollect  string
	CloseX             string
	OkButton           string
	BackButton         string
	LoadingSpinner     string
	RewardPopup        string
}

type CoordsConfig struct {
	Home       HomeCoords
	Arena      ArenaCoords
	Production ProductionCoords
	Mine       MineCoords
}

type HomeCoords struct {
	ArenaEntry      Point
	ProductionEntry Point
	MineEntry       Point
	CloseX          Point
}

type ArenaCoords struct {
	FightButton   Point
	SkipButton    Point
	ConfirmButton Point
	VictoryClaim  Point
}

type ProductionCoords struct {
	CollectAll  Point
	DispatchAll Point
}

type MineCoords struct {
	ExploreTab     Point
	MiningTab      Point
	DispatchTeam1  Point
	ClaimTeam1     Point
	MineRock1      Point
	CollectMine    Point
}
