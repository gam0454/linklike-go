package enums

// GuildRank mirrors the client enum of the same name.
type GuildRank int

const (
	GuildRankE GuildRank = 1
	GuildRankD GuildRank = 2
	GuildRankC GuildRank = 3
	GuildRankB GuildRank = 4
	GuildRankA GuildRank = 5
	GuildRankS GuildRank = 6
)

// GuildPolicyAction mirrors the client enum of the same name.
type GuildPolicyAction int

const (
	GuildPolicyActionFreelyPlay  GuildPolicyAction = 1
	GuildPolicyActionChillinPlay GuildPolicyAction = 2
	GuildPolicyActionSolidlyPlay GuildPolicyAction = 3
	GuildPolicyActionNoisilyPlay GuildPolicyAction = 4
	GuildPolicyActionBeginnerOK  GuildPolicyAction = 5
)

func (e GuildPolicyAction) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5) }

// GuildPolicyRecruiting mirrors the client enum of the same name.
type GuildPolicyRecruiting int

const (
	GuildPolicyRecruitingAutomaticApproval GuildPolicyRecruiting = 1
	GuildPolicyRecruitingApprovalSystem    GuildPolicyRecruiting = 2
	GuildPolicyRecruitingSolicitationOnly  GuildPolicyRecruiting = 3
)

func (e GuildPolicyRecruiting) Valid() bool { return oneOf(int(e), 1, 2, 3) }

// PositionType mirrors the client enum of the same name: a circle
// member's position.
type PositionType int

const (
	PositionTypeMember    PositionType = 0
	PositionTypeLeader    PositionType = 1
	PositionTypeSubLeader PositionType = 2
)

func (e PositionType) Valid() bool { return oneOf(int(e), 0, 1, 2) }

// ChatType mirrors the client enum of the same name: the kind of a circle
// chat.
type ChatType int

const (
	ChatTypeMessage              ChatType = 1
	ChatTypeEmoji                ChatType = 2
	ChatTypeItemRequest          ChatType = 3
	ChatTypeCircleCreate         ChatType = 11
	ChatTypeCircleSetSetting     ChatType = 12
	ChatTypeCircleMemberJoin     ChatType = 13
	ChatTypeCircleMemberOut      ChatType = 14
	ChatTypeCircleTransferLeader ChatType = 15
	ChatTypeCircleSetPosition    ChatType = 16
)
