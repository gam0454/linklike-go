package enums

type FollowFriendStatus int

const (
	FollowFriendStatusNone                  FollowFriendStatus = 0
	FollowFriendStatusFollowAndCircleFriend FollowFriendStatus = 1
	FollowFriendStatusFollow                FollowFriendStatus = 2
	FollowFriendStatusCircleFriend          FollowFriendStatus = 3
)

// Valid reports whether e is one of the defined values.
func (e FollowFriendStatus) Valid() bool { return oneOf(int(e), 0, 1, 2, 3) }

// FollowFriendStatusFromInt mirrors the Java fromInt(): nil when the code is unknown.
func FollowFriendStatusFromInt(v int) *FollowFriendStatus {
	e := FollowFriendStatus(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type MusicScoreClearLamp int

const (
	MusicScoreClearLampNone       MusicScoreClearLamp = 0
	MusicScoreClearLampClear      MusicScoreClearLamp = 1
	MusicScoreClearLampFullCombo  MusicScoreClearLamp = 2
	MusicScoreClearLampAllPerfect MusicScoreClearLamp = 3
)

// Valid reports whether e is one of the defined values.
func (e MusicScoreClearLamp) Valid() bool { return oneOf(int(e), 0, 1, 2, 3) }

// MusicScoreClearLampFromInt mirrors the Java fromInt(): nil when the code is unknown.
func MusicScoreClearLampFromInt(v int) *MusicScoreClearLamp {
	e := MusicScoreClearLamp(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type MusicScoreDifficulty int

const (
	MusicScoreDifficultyNormal MusicScoreDifficulty = 1
	MusicScoreDifficultyHard   MusicScoreDifficulty = 2
	MusicScoreDifficultyExpert MusicScoreDifficulty = 3
	MusicScoreDifficultyMaster MusicScoreDifficulty = 4
)

// Valid reports whether e is one of the defined values.
func (e MusicScoreDifficulty) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }

// MusicScoreDifficultyFromInt mirrors the Java fromInt(): nil when the code is unknown.
func MusicScoreDifficultyFromInt(v int) *MusicScoreDifficulty {
	e := MusicScoreDifficulty(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type RhythmGameAchievementStatus int

const (
	RhythmGameAchievementStatusNone RhythmGameAchievementStatus = 0
	RhythmGameAchievementStatusC    RhythmGameAchievementStatus = 1
	RhythmGameAchievementStatusB    RhythmGameAchievementStatus = 2
	RhythmGameAchievementStatusA    RhythmGameAchievementStatus = 3
	RhythmGameAchievementStatusS    RhythmGameAchievementStatus = 4
)

// Valid reports whether e is one of the defined values.
func (e RhythmGameAchievementStatus) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// RhythmGameAchievementStatusFromInt mirrors the Java fromInt(): nil when the code is unknown.
func RhythmGameAchievementStatusFromInt(v int) *RhythmGameAchievementStatus {
	e := RhythmGameAchievementStatus(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type RhythmGameConditionType int

const (
	RhythmGameConditionTypeTotalClear     RhythmGameConditionType = 1
	RhythmGameConditionTypeTotalScore     RhythmGameConditionType = 2
	RhythmGameConditionTypeTotalHighScore RhythmGameConditionType = 3
)

// Valid reports whether e is one of the defined values.
func (e RhythmGameConditionType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

// RhythmGameConditionTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func RhythmGameConditionTypeFromInt(v int) *RhythmGameConditionType {
	e := RhythmGameConditionType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

// AllRhythmGameConditionTypes lists every value in declaration order (Java's RhythmGameConditionType.values()).
var AllRhythmGameConditionTypes = []RhythmGameConditionType{RhythmGameConditionTypeTotalClear, RhythmGameConditionTypeTotalScore, RhythmGameConditionTypeTotalHighScore}

// NotesJudgementType is the judgement of one note.
type NotesJudgementType int

const (
	NotesJudgementTypeMiss        NotesJudgementType = 0
	NotesJudgementTypeBad         NotesJudgementType = 1
	NotesJudgementTypeGood        NotesJudgementType = 2
	NotesJudgementTypeGreat       NotesJudgementType = 3
	NotesJudgementTypePerfect     NotesJudgementType = 4
	NotesJudgementTypePerfectPlus NotesJudgementType = 5
)

// RhythmGameLiveClearStatus is the result of a live.
type RhythmGameLiveClearStatus int

const (
	RhythmGameLiveClearStatusNotClear   RhythmGameLiveClearStatus = 0
	RhythmGameLiveClearStatusClear      RhythmGameLiveClearStatus = 1
	RhythmGameLiveClearStatusFullCombo  RhythmGameLiveClearStatus = 2
	RhythmGameLiveClearStatusAllPerfect RhythmGameLiveClearStatus = 3
)

// MusicOwnStatus tells whether the player owns the played song.
type MusicOwnStatus int

const (
	MusicOwnStatusNotOwned      MusicOwnStatus = 0
	MusicOwnStatusOwnedThisTime MusicOwnStatus = 1
	MusicOwnStatusOwned         MusicOwnStatus = 2
)

// CampaignType is a campaign applied to a live's rewards.
type CampaignType int

const (
	CampaignTypeDailyLiveAllRelease CampaignType = 1
	CampaignTypeItemDropNumAdd      CampaignType = 2
	CampaignTypeItemDropNumMultiply CampaignType = 3
	CampaignTypeItemDropTableAdd    CampaignType = 4
	CampaignTypeStylePointAdd       CampaignType = 5
	CampaignTypeLearningLiveExpUp   CampaignType = 6
)
