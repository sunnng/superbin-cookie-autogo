package vision

import (
	"embed"
)

//go:embed assets/templates/*.png
var embedFS embed.FS

// Asset template file names
const (
	TplHomeCastle          = "home_castle.png"
	TplArenaIcon           = "arena_icon.png"
	TplArenaFight          = "arena_fight.png"
	TplArenaVictory        = "arena_victory.png"
	TplArenaDefeat         = "arena_defeat.png"
	TplArenaClaim          = "arena_claim.png"
	TplProductionBubble    = "production_bubble.png"
	TplProductionCollect   = "production_collect.png"
	TplProductionDispatch  = "production_dispatch.png"
	TplMineIcon            = "mine_icon.png"
	TplMineExploreTab      = "mine_explore_tab.png"
	TplMineExploreDispatch = "mine_explore_dispatch.png"
	TplMineExploreClaim    = "mine_explore_claim.png"
	TplMineMiningTab       = "mine_mining_tab.png"
	TplMineMiningRock      = "mine_mining_rock.png"
	TplMineMiningCollect   = "mine_mining_collect.png"
	TplCloseX              = "close_x.png"
	TplOkButton            = "ok_button.png"
	TplBackButton          = "back_button.png"
	TplLoadingSpinner      = "loading_spinner.png"
	TplRewardPopup         = "reward_popup.png"
)
