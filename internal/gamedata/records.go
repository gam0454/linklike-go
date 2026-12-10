// Ported from the Java *Record classes (originally generated, now maintained by hand).
//
// IMPORTANT: the masterdata loader maps binary columns to struct fields purely
// by declaration order (like Java's Class.getDeclaredFields()). Do NOT reorder
// the fields below. Fields tagged `master:"-"` are skipped by the loader.

package gamedata

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// AdvDatasRecord mirrors AdvDatasRecord.java.
type AdvDatasRecord struct {
	ID                      int
	AdvSeriesID             int
	Name                    string
	Description             string
	ScriptID                int
	OpenSeasonFanLevel      int
	RewardType              string
	WatchRewardID           []int
	WatchRewardNum          []int
	RewardTextID            []int
	OrderID                 int
	SubTitleName            string
	StartTime               time.Time
	EndTime                 time.Time
	IsPeriod                enums.IsPeriod
	AdvScreenMode           enums.AdvScreenMode
	AdvUnlockItemID         int
	AdvUnlockItemNum        int
	AdvUnlockConditionValue int
	IsPersistentReward      enums.IsPersistentReward
}

// AdvSeriesRecord mirrors AdvSeriesRecord.java.
type AdvSeriesRecord struct {
	ID                 int
	SeasonsID          int
	Name               string
	Description        string
	StartTime          time.Time
	EndTime            time.Time
	FiscalYearDisplay  int
	AdvAlbumID         int64
	IsBadgeDisplayType enums.IsBadgeDisplayType
	MonthText          string
	YearText           string
	StorySegment       enums.StorySegment
	// Advs is filled by the loader (transient in Java, never read from the file).
	Advs *OrderedMap[int, *AdvDatasRecord] `master:"-"`
}

// CardDatasRecord mirrors CardDatasRecord.java.
type CardDatasRecord struct {
	ID                        int
	CardSeriesID              int
	Name                      string
	Description               string
	CharactersID              int
	Rarity                    int
	EvolveTimes               int
	CardLevelLimitAddition    int
	Style                     int
	Mood                      int
	ExperienceType            int
	InitialSmile              int
	InitialPure               int
	InitialCool               int
	InitialMental             int
	MaxSmile                  int
	MaxPure                   int
	MaxCool                   int
	MaxMental                 int
	BeatPoint                 int
	SpecialAppealSeriesID     int
	SkillSeriesID             int
	AttributeID               int
	SpineID                   int
	OrderID                   int
	CenterSkillSeriesID       int
	CenterAttributeSeriesID   int
	RhythmGameSkillSeriesID   int
	CenterSkillLvUpItemID     int
	RhythmGameSkillLvUpItemID int
	IsParallelCard            int
}

// CardSeriesRecord mirrors CardSeriesRecord.java.
type CardSeriesRecord struct {
	ID                          int
	Evolution0ID                int
	Evolution1ID                int
	Evolution2ID                int
	ObtainFanLvPt               int
	Evolution1FanLvPt           int
	Evolution2FanLvPt           int
	LimitBreak1FanLvPt          int
	LimitBreak2FanLvPt          int
	LimitBreak3FanLvPt          int
	LimitBreak4FanLvPt          int
	LimitedType                 enums.LimitedType
	SideStyleSettingCharacterID string
	Evolution3ID                int
	Evolution4ID                int
	Evolution3FanLvPt           int
	Evolution4FanLvPt           int
	Evolution3RequiredFanLv     int
	Evolution4RequiredFanLv     int
	StyleSettingType            enums.StyleSettingType
}

// StyleMoviesRecord mirrors StyleMoviesRecord.java.
type StyleMoviesRecord struct {
	ID                   int
	CardSeriesID         int
	MovieType            int
	Name                 string
	ReleaseConditionText string
	OverrideBgm          int
}

// StyleVoicesRecord mirrors StyleVoicesRecord.java.
type StyleVoicesRecord struct {
	ID                   int
	CardSeriesID         int
	Name                 string
	Priority             int
	VoiceName            string
	ReleaseConditionText string
}

// CharactersRecord mirrors CharactersRecord.java.
type CharactersRecord struct {
	ID                             int
	NameLast                       string
	NameFirst                      string
	LatinAlphabetNameLast          string
	LatinAlphabetNameFirst         string
	GenerationsID                  int
	SeriesType                     int
	IconOrderID                    int
	CharacterVoice                 string
	ThemeColor                     string
	Introduction                   string
	ShowSeasonFanLvStartTime       time.Time
	ShowSeasonFanLvEndTime         time.Time
	IsExistFanLv                   enums.IsExistFanLv
	StyleType                      enums.StyleType
	PrintFilterType                enums.PrintFilterType
	DisplayFullName                string
	LatinAlpabetFullName           string
	NameDisplayType                enums.NameDisplayType
	DisplayGeneration              string
	GraduateIntroduction           string
	ContainedCharacters            string
	MemberProfileCategoryID        int
	MemberProfileOrder             int
	IsShowOnlyCardList             int
	CreateContainedCharactersArray []int `master:"-"`
}

// ComicsRecord mirrors ComicsRecord.java.
type ComicsRecord struct {
	ID                     int
	Name                   string
	ViewType               int
	StartTime              time.Time
	EndTime                time.Time
	TabListID              int
	AppearanceCharacterIDs []int
}

// MusicsRecord mirrors MusicsRecord.java.
type MusicsRecord struct {
	ID                     int
	OrderID                int
	Title                  string
	TitleFurigana          string
	JacketID               int
	SoundID                int
	Description            string
	GenerationsID          int
	UnitID                 int
	CenterCharacterID      int
	SingerCharacterID      string
	SupportCharacterID     string
	MusicType              int
	ExperienceType         int
	BeatPointCoefficient   int
	ApIncrement            int
	SongTime               int
	PlayTime               int
	FeverSectionNo         int
	PreviewStartTime       int
	PreviewEndTime         int
	PreviewFadeInTime      int
	PreviewFadeOutTime     int
	ReleaseConditionType   int
	ReleaseConditionDetail int
	ReleaseConditionText   string
	StartTime              time.Time
	EndTime                time.Time
	MaxAp                  int
	IsVideoMode            enums.IsVideoMode
	VideoBgID              int
	SongType               enums.SongType
	MusicScoreReleaseTime  time.Time
}

// MusicScoresRecord mirrors MusicScoresRecord.java.
type MusicScoresRecord struct {
	ID                       int
	NormalLevel              int
	HardLevel                int
	ExpertLevel              int
	MasterLevel              int
	NormalMaxCombo           int
	HardMaxCombo             int
	ExpertMaxCombo           int
	MasterMaxCombo           int
	ShouldVerifyNotesCount   int
	ScoreRewardSeriesID      int
	NormalGainMusicExp       int
	HardGainMusicExp         int
	ExpertGainMusicExp       int
	MasterGainMusicExp       int
	NormalDropRewardSeriesID int
	HardDropRewardSeriesID   int
	ExpertDropRewardSeriesID int
	MasterDropRewardSeriesID int
}

// StickersRecord mirrors StickersRecord.java.
type StickersRecord struct {
	ID                    int
	Name                  string
	Text                  string
	CategoryType          int
	CategoryName          enums.StickerCategoryName
	SeasonID              int
	CharactersID          int
	Priority              int
	IsVariant             int
	RequirementType       int
	RequirementDetail     string
	RequirementValue      int
	RequirementText       string
	EditRequirementType   int
	EditRequirementDetail string
	EditRequirementValue  int
	EditRequirementText   string
	IsVisibleOnlyPossess  int
	StartTime             time.Time
	EndTime               time.Time
	AvailableStartTime    time.Time
	AvailableEndTime      time.Time
	VariantStartTime      time.Time
	VariantEndTime        time.Time
}

// SeasonsRecord is seasons.tsv. Columns are decoded from the binary table
// (there is no Java record for it): id, name, start, end. The fifth column
// (0/1, meaning unknown) is not read.
type SeasonsRecord struct {
	ID        int
	Name      string
	StartTime time.Time
	EndTime   time.Time
}

// MemberFanLevelsRecord is memberfanlevels.tsv (decoded from the binary
// table): the experience needed for each member fan level. TotalExp is the
// cumulative experience at which Level is reached (level 1 is 0 and has no
// row).
type MemberFanLevelsRecord struct {
	ID       int
	Level    int
	Exp      int
	TotalExp int
}

// SeasonFanLevelsRecord is seasonfanlevels.tsv (decoded from the binary
// table): like MemberFanLevelsRecord, per season; SeasonID 0 is the default
// table for seasons without their own rows.
type SeasonFanLevelsRecord struct {
	ID       int
	SeasonID int
	Level    int
	Exp      int
	TotalExp int
}

// CardRaritiesRecord is cardrarities.tsv (decoded from the binary table):
// a rarity and its max style level after each evolution (0-4; the
// client's Evolution0_MaxLevel..Evolution4_MaxLevel). The last two columns
// (sort orders) are not read.
type CardRaritiesRecord struct {
	ID                 int
	Name               string
	Evolution0MaxLevel int
	Evolution1MaxLevel int
	Evolution2MaxLevel int
	Evolution3MaxLevel int
	Evolution4MaxLevel int
}

// EvolutionMaxLevel is the max style level after evolutions evolutions
// (clamped to 0-4).
func (r *CardRaritiesRecord) EvolutionMaxLevel(evolutions int) int {
	levels := [...]int{r.Evolution0MaxLevel, r.Evolution1MaxLevel, r.Evolution2MaxLevel, r.Evolution3MaxLevel, r.Evolution4MaxLevel}
	return levels[max(0, min(evolutions, len(levels)-1))]
}

// ItemsRecord is items.tsv (decoded from the binary table; columns as the
// client's ItemsRecord).
type ItemsRecord struct {
	ID             int
	Name           string
	NameFurigana   string
	ItemType       int
	ItemCategory   int
	Rarity         int
	EffectValue    int
	LimitNum       int
	RequestableNum int
	Description    string
	StartTime      time.Time
	EndTime        time.Time
}

// CardLevelsRecord is cardlevels.tsv (decoded from the binary table): the
// Style Pt. needed to reach a style level. Rarity is the level table (3, 4,
// 5 or 8), Exp the cost of this level, TotalExp the cost from level 1.
type CardLevelsRecord struct {
	ID       int
	Rarity   int
	Level    int
	Exp      int64
	TotalExp int64
}

// MissionsRecord is missions.tsv (decoded from the binary table; columns as
// the client's MissionsRecord).
type MissionsRecord struct {
	ID                     int
	Name                   string
	Description            string
	MissionType            int
	MissionConditionType   int
	MissionConditionNum    int64
	MissionConditionDetail int
	OpenType               int
	NextMissionsID         int
	SortOrder              int
	TransitionContentsID   int
	StartTime              time.Time
	EndTime                time.Time
	Hint                   int
}

// MusicScoreRewardsRecord is musicscorerewards.tsv (decoded from the binary
// table): for a score reward series, the thresholds of the C/B/A/S grades
// and the reward (musicscorerewarddatas.tsv id) of each. ScoreRewardType 0
// grades the high score; 1-4 grade the max combo on that difficulty, as a
// percentage of the chart's notes.
type MusicScoreRewardsRecord struct {
	ID                  int
	ScoreRewardSeriesID int
	ScoreRewardType     int
	Threshold1          int64
	Threshold2          int64
	Threshold3          int64
	Threshold4          int64
	Reward1             int
	Reward2             int
	Reward3             int
	Reward4             int
}

// Grade is how many thresholds v reaches (0 = none, 4 = S).
func (r *MusicScoreRewardsRecord) Grade(v int64) int {
	g := 0
	for _, t := range []int64{r.Threshold1, r.Threshold2, r.Threshold3, r.Threshold4} {
		if v >= t {
			g++
		}
	}
	return g
}

// RewardID is the musicscorerewarddatas.tsv id for reaching grade (1-4).
func (r *MusicScoreRewardsRecord) RewardID(grade int) int {
	switch grade {
	case 1:
		return r.Reward1
	case 2:
		return r.Reward2
	case 3:
		return r.Reward3
	case 4:
		return r.Reward4
	}
	return 0
}

// MusicScoreRewardDatasRecord is musicscorerewarddatas.tsv: one reward.
// RewardType is the enums.ItemType code.
type MusicScoreRewardDatasRecord struct {
	ID           int
	MissionStars int
	RewardType   int
	RewardItemID int
	RewardNum    int
}

// MusicLevelsRecord is musiclevels.tsv: the music mastery experience needed
// for each mastery level. TotalExp is the experience from level 1.
// ChaptersRecord is chapters.tsv: one chapter (a limited period with its own
// chapter point missions).
type ChaptersRecord struct {
	ID           int
	ChapterName  string
	StartTime    time.Time
	EndTime      time.Time
	MissionGroup int
}

// ChapterMissionCategorysRecord is chaptermissioncategorys.tsv. LimitPoint
// is the most chapter points the category can give (0 = no limit).
type ChapterMissionCategorysRecord struct {
	ID                         int
	CategoryID                 int
	ChapterMissionCategoryName string
	LimitPoint                 int64
}

// ChapterRanksRecord is chapterranks.tsv: the rank reached at RequirePoint
// chapter points.
type ChapterRanksRecord struct {
	ID              int
	ChapterRankName string
	RequirePoint    int64
	RewardIconFrame int
}

// TutorialsRecord is one tutorial (tutorials.tsv); only the id is used.
type TutorialsRecord struct {
	ID int
}

type MusicLevelsRecord struct {
	ID       int
	Type     int
	Level    int
	Exp      int64
	TotalExp int64
}

// MissionRewardsRecord is missionrewards.tsv: one reward of a mission.
type MissionRewardsRecord struct {
	ID             int
	MissionsID     int
	RewardCategory int
	RewardType     int
	ItemsID        int
	RewardNum      int64
	RewardTextID   int
}

// BeginnerMissionBannerRewardsRecord is beginnermissionbannerrewards.tsv:
// the reward of the banner of beginner mission tab MissionType, Num of
// ItemID (an enums.ItemType ItemType).
type BeginnerMissionBannerRewardsRecord struct {
	ID          int
	MissionType int
	ItemType    int
	ItemID      int
	Num         int
}

// MissionAchieveRewardsRecord is missionachieverewards.tsv: the reward of a
// mission tab for reaching AchieveMarkNum achieved missions.
type MissionAchieveRewardsRecord struct {
	ID             int
	MissionType    int
	AchieveMarkNum int64
	RewardType     int
	ItemsID        int
	RewardNum      int64
	RewardTextID   int
	SortOrder      int
}

// CommonMissionsRecord is commonmissions.tsv: the common mission rewards,
// received in OrderID order once ClearConditionNum stars are collected.
type CommonMissionsRecord struct {
	ID                int
	ClearConditionNum int
	RewardType        int
	ItemsID           int
	RewardNum         int64
	OrderID           int
	StartTime         time.Time
	EndTime           time.Time
}

// RhythmGameSkillLvUpItemsRecord is rhythmgameskilllvupitems.tsv: for a
// level up item series (carddatas center_skill_lv_up_item_id or
// rhythm_game_skill_lv_up_item_id), the cost series of raising a skill from
// SkillLevel to the next level.
type RhythmGameSkillLvUpItemsRecord struct {
	ID                 int
	ItemSeriesID       int
	SkillLevel         int
	ItemDetailSeriesID int
}

// RhythmGameSkillLvUpItemDetailsRecord is
// rhythmgameskilllvupitemdetails.tsv: one item of a cost series.
type RhythmGameSkillLvUpItemDetailsRecord struct {
	ID                 int
	ItemDetailSeriesID int
	CostItemsID        int
	CostNum            int64
}

// CardEvolutionMaterialsRecord is cardevolutionmaterials.tsv: the items an
// evolution into card ID (carddatas id of the new stage) costs.
type CardEvolutionMaterialsRecord struct {
	ID           int
	CostItemsID1 int
	CostNum1     int64
	CostItemsID2 int
	CostNum2     int64
	CostItemsID3 int
	CostNum3     int64
}

// Costs is the record's items, item id to count.
func (r *CardEvolutionMaterialsRecord) Costs() map[int]int64 {
	out := map[int]int64{}
	for _, c := range [...]struct {
		id  int
		num int64
	}{{r.CostItemsID1, r.CostNum1}, {r.CostItemsID2, r.CostNum2}, {r.CostItemsID3, r.CostNum3}} {
		if c.id != 0 && c.num > 0 {
			out[c.id] += c.num
		}
	}
	return out
}

// RhythmGameClassDatasRecord is rhythmgameclassdatas.tsv: one class (D1,
// D2, ...) of a class mission. The class is reached once the progress of
// its condition type (enums.RhythmGameConditionType) is GoalCount.
type RhythmGameClassDatasRecord struct {
	ID                      int
	Name                    string
	RhythmGameConditionType int
	RhythmGameClassesID     int
	ClassTier               int
	GoalCount               int64
	OrderID                 int
	ReleaseStartTime        time.Time
	ReleaseEndTime          time.Time
}

// RhythmGameClassMissionRewardsRecord is rhythmgameclassmissionrewards.tsv:
// one reward of reaching a class. RewardType is the enums.ItemType code.
type RhythmGameClassMissionRewardsRecord struct {
	ID                     int
	RhythmGameClassDatasID int
	RewardType             int
	RewardItemID           int
	RewardNum              int
	OrderID                int
}

// RhythmGameTotalMissionsRecord is rhythmgametotalmissions.tsv: reached
// once every class mission's class is at order
// ConditionRhythmGameClassDatasOrderID.
type RhythmGameTotalMissionsRecord struct {
	ID                                   int
	Description                          string
	ConditionRhythmGameClassDatasOrderID int
	OrderID                              int
	ReleaseStartTime                     time.Time
	ReleaseEndTime                       time.Time
}

// RhythmGameTotalMissionRewardsRecord is rhythmgametotalmissionrewards.tsv:
// one reward of a total mission. RewardType is the enums.ItemType code.
type RhythmGameTotalMissionRewardsRecord struct {
	ID                        int
	RhythmGameTotalMissionsID int
	RewardType                int
	RewardItemID              int
	RewardNum                 int
	OrderID                   int
}

// GrandPrixRecord is grandprix.tsv: one Live Grand Prix. It is shown from
// InfoStartTime to InfoEndTime and played from StartTime to EndTime.
type GrandPrixRecord struct {
	ID                       int
	Name                     string
	Description              string
	GrandPrixType            int // 1 = personal, 2 = circle
	GuildRankingTabs         string
	PersonalRankingTabs      string
	GuildPresentCommentID    int
	PersonalPresentCommentID int
	InfoStartTime            time.Time
	InfoEndTime              time.Time
	StartTime                time.Time
	EndTime                  time.Time
}

// GrandPrixRhythmGameSeriesRecord is grandprixrhythmgameseries.tsv: one
// rhythm game stage of a grand prix. QuestMusicsType is a
// GameDefine.eQuestMusicsType: 1 and 2 play the song QuestMusicsDetail (1
// only once learned).
type GrandPrixRhythmGameSeriesRecord struct {
	ID                int
	GrandPrixesID     int
	Name              string
	Description       string
	OrderID           int
	QuestMusicsType   int
	QuestMusicsDetail int
}

// GrandPrixPointBonusesRecord is grandprixpointbonuses.tsv: one point
// bonus of a grand prix (enums GrandPrixPointBonusType TargetType).
// BonusValue is in 1/10000 (10000 = x1).
type GrandPrixPointBonusesRecord struct {
	ID            int64
	GrandPrixesID int
	TargetType    int
	TargetDetail  int
	TargetNum     int
	BonusValue    int
}

// GachaSeriesRecord is gachaseries.tsv: one gacha. GachaTimeLimitType 1
// makes it playable for AvailableTime hours from the player's start.
type GachaSeriesRecord struct {
	ID                           int
	GachaSeriesName              string
	Description                  string
	GachaType                    int
	LimitedGachaCount            int
	LimitedGachaResetType        int
	GachaExchangePointID         int
	ExchangePointNoticeNum       int
	ExchangePointLockFlag        int
	OrderID                      int
	FilterType                   int
	PickUpCardSeriesID1          int
	PickUpCardBonusItemQuantity1 int
	PickUpCardSeriesID2          int
	PickUpCardBonusItemQuantity2 int
	PickUpCardSeriesID3          int
	PickUpCardBonusItemQuantity3 int
	PickUpCardSeriesID4          int
	PickUpCardBonusItemQuantity4 int
	PickUpCardSeriesID5          int
	PickUpCardBonusItemQuantity5 int
	PickUpCardSeriesID6          int
	PickUpCardBonusItemQuantity6 int
	BgType                       int
	StartTime                    time.Time
	EndTime                      time.Time
	NoticeText                   string
	GachaTimeLimitType           int
	AvailableTime                int
	GachaStartBgm                int
	IsGachaPrize                 int
}

// GachaPriceRecord is giftbonusgachas.tsv or giftlessgachas.tsv: what a
// gacha costs in SIsCa.
type GachaPriceRecord struct {
	ID                          int
	SingleGachaPrice            int
	SingleGachaPopID            int
	ConsectiveGachaPrice        int
	ConsectiveGachaTimes        int
	ConsectiveGachaPopID        int
	PaidSIsCaOnlyGachaFlag      int
	PaidSIsCaOnlyGachaPrice     int
	PaidSIsCaOnlyGachaTimes     int
	PaidSIsCaOnlyGachaPointFlag int
	PaidSIsCaOnlyGachaaPopID    int
	LimitedPaidGachaCount       int
	LimitedPaidGachaResetType   int
	LimitedPaidButtonDesignType int
	MiniBannerPopID             int
	GiftBonus                   bool `master:"-"` // from giftbonusgachas.tsv
}

// TicketOnlyGachasRecord is ticketonlygachas.tsv: a gacha played with
// TicketNum of item GachaTicketID per ConsectiveGachaTimes cards.
type TicketOnlyGachasRecord struct {
	ID                      int
	GachaTicketID           int
	TicketNum               int
	ConsectiveGachaTimes    int
	GachaButtonType         int
	ButtonPopID             int
	MiniBannerPopID         int
	MiniBannerDispCondition int
}

// ExchangePointRateRecord is exchangepointrate.tsv: what ExchangePrice
// exchange points (引き換えPt.) of ExchangePointID buy; LimitedCount 0 is
// unlimited.
type ExchangePointRateRecord struct {
	ID                   int
	ExchangePointID      int
	ExchangeItemType     int
	ExchangeItemID       int
	ExchangeItemQuantity int
	ExchangePrice        int
	LimitedCount         int
	StartTime            time.Time
	EndTime              time.Time
	GachaSeriesID        int
	BonusItemQuantity    int
}

// GachaPrizesRecord is gachaprizes.tsv: a prize for playing a gacha
// GachaPlayCount times.
type GachaPrizesRecord struct {
	ID             int64
	GachaSeriesID  int
	GachaPlayCount int
	OrderID        int
}

// GachaPrizeDatasRecord is gachaprizedatas.tsv: one item of a gacha prize.
type GachaPrizeDatasRecord struct {
	ID           int64
	GachaPrizeID int64
	ItemType     int
	ItemID       int
	ItemNum      int
	OrderID      int
}

// LimitBreakMaterialRateRecord is limitbreakmaterialrate.tsv: how many of
// a card series' limit break material a duplicate gacha card gives.
type LimitBreakMaterialRateRecord struct {
	ID                         int
	CardSeriesID               int
	LimitBreakMaterialID       int
	LimitBreakMaterialQuantity int
}

// CharacterFavoriteGiftsRecord is characterfavoritegifts.tsv: a gift a
// character likes (FavoriteRank 1 or 2).
type CharacterFavoriteGiftsRecord struct {
	ID           int
	ItemsID      int
	CharactersID int
	FavoriteRank int
}

// SelectTicketSeriesRecord is selectticketseries.tsv: a select ticket (item
// ExchangeTicketID) that exchanges for one card of its exchange list.
type SelectTicketSeriesRecord struct {
	ID                  int
	ExchangeTicketName  string
	Description         string
	ExchangeTicketID    int
	OrderID             int
	PickUpCardSeriesID1 int
	PickUpCardSeriesID2 int
	PickUpCardSeriesID3 int
	PickUpCardSeriesID4 int
	PickUpCardSeriesID5 int
	PickUpCardSeriesID6 int
	BgType              int
	StartTime           time.Time
	EndTime             time.Time
	IsVisibleEndTime    int
}

// SelectTicketExchangeRateRecord is selectticketexchangerate.tsv: what one
// select ticket of SelectTicketSeriesID exchanges for.
type SelectTicketExchangeRateRecord struct {
	ID                   int64
	SelectTicketSeriesID int
	ExchangeItemType     int
	ExchangeItemID       int
	ExchangeItemQuantity int
	StartTime            time.Time
	EndTime              time.Time
}

// GachaCampaignsRecord is gachacampaigns.tsv: free plays (CampaignType 1)
// of gachas GachaSeriesID1-5, single (ConsectiveTimesType 1) or 10-card
// (2), PerDayCampaignTimes a day (ResetType 1) or in all.
type GachaCampaignsRecord struct {
	ID                  int
	CampaignName        string
	CampaignType        int
	ConsectiveTimesType int
	ResetType           int
	PerDayCampaignTimes int
	GachaSeriesID1      int64
	GachaSeriesID2      int64
	GachaSeriesID3      int64
	GachaSeriesID4      int64
	GachaSeriesID5      int64
	StartTime           time.Time
	EndTime             time.Time
	MiniBannerPopID     int
}

// ExchangePointConvertRecord is exchangepointconvert.tsv: from ConvertTime
// on, each exchange point ID left becomes ConvertItemQuantity of
// ConvertItemID (an enums.ItemType ConvertItemType).
type ExchangePointConvertRecord struct {
	ID                  int
	ConvertItemType     int
	ConvertItemID       int
	ConvertItemQuantity int
	ConvertTime         time.Time
}

// GenerationsRecord is generations.tsv: a school idol stage deck
// formation (a class, or a class with guests), open from StartTime.
type GenerationsRecord struct {
	ID              int
	Name            string
	StartTime       time.Time
	EndTime         time.Time
	EditOnlyDisplay int
	OrderID         int
}

// DeckMemberPositionsRecord is deckmemberpositions.tsv: the member at
// position (slot) OrderID of generation GenerationsID's decks.
type DeckMemberPositionsRecord struct {
	ID            int
	GenerationsID int
	CharactersID  int
	OrderID       int
	StartTime     time.Time
	EndTime       time.Time
}

// RentalDecksRecord is rentaldecks.tsv: a ready-made deck lent to every
// player.
type RentalDecksRecord struct {
	ID                          int
	DeckName                    string
	GenerationsID               int
	DeckNumber                  int
	AceCardID                   int64
	ReleaseConditionsType       int
	ConditionsValue             int
	ReleaseConditonsDescription string
	ReleaseDeckStartTime        time.Time
	ReleaseDeckEndTime          time.Time
}

// RentalDeckCardsRecord is rentaldeckcards.tsv: a member of a rental deck
// and its main and side style rental cards (rentalcarddatas.tsv ids).
type RentalDeckCardsRecord struct {
	ID            int
	RentalDecksID int
	CharactersID  int
	MainCardID    int64
	Side1CardID   int64
	Side2CardID   int64
}

// RentalCardDatasRecord is rentalcarddatas.tsv: a rental card's card and
// levels.
type RentalCardDatasRecord struct {
	ID                 int64
	CardDatasID        int
	StyleLevel         int
	LimitBreakLevel    int
	SpecialAppealLevel int
	SkillLevel         int
}
