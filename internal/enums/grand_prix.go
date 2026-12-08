package enums

// GrandPrixRankDisplayType is how the player's grand prix rank is shown.
type GrandPrixRankDisplayType int

const (
	GrandPrixRankDisplayTypeNotPlay GrandPrixRankDisplayType = 1
	GrandPrixRankDisplayTypeSafety  GrandPrixRankDisplayType = 2
	GrandPrixRankDisplayTypeRank    GrandPrixRankDisplayType = 3
	GrandPrixRankDisplayTypeRatio   GrandPrixRankDisplayType = 4
)

// GrandPrixStatus is the phase of a grand prix.
type GrandPrixStatus int

const (
	GrandPrixStatusNotice GrandPrixStatus = 1
	GrandPrixStatusOpen   GrandPrixStatus = 2
	GrandPrixStatusTally  GrandPrixStatus = 3
	GrandPrixStatusEnd    GrandPrixStatus = 4
)

// GameContentsType is the game a grand prix ranking score comes from.
type GameContentsType int

const (
	GameContentsTypeSchoolStage GameContentsType = 1
	GameContentsTypeRhythmGame  GameContentsType = 2
)

// GrandPrixGetPointType is how grand prix points were earned.
type GrandPrixGetPointType int

const (
	GrandPrixGetPointTypeQuestClear GrandPrixGetPointType = 1
	GrandPrixGetPointTypeGuarantee  GrandPrixGetPointType = 2
)

// GrandPrixPointBonusType is what a grand prix point bonus is for
// (grandprixpointbonuses.tsv target_type).
type GrandPrixPointBonusType int

const (
	GrandPrixPointBonusTypeLimitBreak     GrandPrixPointBonusType = 1
	GrandPrixPointBonusTypeSeasonFanLevel GrandPrixPointBonusType = 2
	GrandPrixPointBonusTypeClearStatus    GrandPrixPointBonusType = 3
	GrandPrixPointBonusTypeSingerCount    GrandPrixPointBonusType = 4
	GrandPrixPointBonusTypePlayCount      GrandPrixPointBonusType = 5
)
