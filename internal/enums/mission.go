package enums

// MissionType is missions.tsv mission_type.
type MissionType int

const (
	MissionTypeDaily                            MissionType = 1
	MissionTypeWeekly                           MissionType = 2
	MissionTypeMain                             MissionType = 3
	MissionTypeLimited                          MissionType = 4
	MissionTypeLiveGrandPrix                    MissionType = 5
	MissionTypeBeginnerMissionSchoolConectStory MissionType = 91
	MissionTypeBeginnerMissionSchoolStage       MissionType = 92
	MissionTypeBeginnerMissionCustom            MissionType = 93
	MissionTypeStepUpBeginnerMissionRhythmGame  MissionType = 94
)

// Valid reports whether e is one of the defined values.
func (e MissionType) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5, 91, 92, 93, 94) }

// MissionRewardType is what a mission reward gives (missionrewards.tsv
// reward_category): achievement marks of the mission's tab, or an item.
type MissionRewardType int

const (
	MissionRewardTypeMarks MissionRewardType = 1
	MissionRewardTypeItems MissionRewardType = 2
)

// Valid reports whether e is one of the defined values.
func (e MissionRewardType) Valid() bool { return oneOf(int(e), 1, 2) }

// MissionConditionType is missions.tsv mission_condition_type (the client's
// GameDefine.eMissionConditionType); only the ones the server counts.
type MissionConditionType int

const (
	MissionConditionStandardLiveClear        MissionConditionType = 2
	MissionConditionDailyLiveClear           MissionConditionType = 3
	MissionConditionMusicReleaseCount        MissionConditionType = 14
	MissionConditionGetUniqueCardCount       MissionConditionType = 20
	MissionConditionTotalStyleLevel          MissionConditionType = 30
	MissionConditionTotalEvolution           MissionConditionType = 40
	MissionConditionTotalSkillLevelUp        MissionConditionType = 41
	MissionConditionMemberFanLevel           MissionConditionType = 60
	MissionConditionMaxStyleLevel            MissionConditionType = 31
	MissionConditionWatchStoryPart           MissionConditionType = 70
	MissionConditionTotalGachaCount          MissionConditionType = 100
	MissionConditionSelectTicketCount        MissionConditionType = 101
	MissionConditionMemberReleaseScreen      MissionConditionType = 111
	MissionConditionAceCardPreference        MissionConditionType = 112
	MissionConditionUsingAutoOrganization    MissionConditionType = 113
	MissionConditionHomeWallpaperChange      MissionConditionType = 120
	MissionConditionDisplayClockToHomeScreen MissionConditionType = 121
	MissionConditionChangeClockDesign        MissionConditionType = 122
	MissionConditionChangeProfileCard        MissionConditionType = 124
	MissionConditionFollowCount              MissionConditionType = 201
	MissionConditionFollowerCount            MissionConditionType = 202
)

// BeginnerMissionStatus is a beginner mission's state in
// beginner_mission/get_list.
type BeginnerMissionStatus int

const (
	BeginnerMissionStatusNotAchieved BeginnerMissionStatus = 0
	BeginnerMissionStatusNotReceived BeginnerMissionStatus = 1 // achieved, reward not taken
	BeginnerMissionStatusCompleted   BeginnerMissionStatus = 2
)
