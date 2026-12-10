package enums

// RaidEventStatus is the phase of a raid event.
type RaidEventStatus int

const (
	RaidEventStatusNotice RaidEventStatus = 1
	RaidEventStatusOpen   RaidEventStatus = 2
	RaidEventStatusEnd    RaidEventStatus = 3
)

// RaidEventQuestLockStatus tells whether a raid series can be played.
type RaidEventQuestLockStatus int

const (
	RaidEventQuestLockStatusOpen  RaidEventQuestLockStatus = 1
	RaidEventQuestLockStatusClose RaidEventQuestLockStatus = 2
)

// RaidEventRewardStatus is where the player is with a raid point reward.
type RaidEventRewardStatus int

const (
	RaidEventRewardStatusUnachieved          RaidEventRewardStatus = 1
	RaidEventRewardStatusAchievedNotReceived RaidEventRewardStatus = 2
	RaidEventRewardStatusAchievedReceived    RaidEventRewardStatus = 3
)
