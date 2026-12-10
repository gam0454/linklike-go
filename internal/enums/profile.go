package enums

// ProfileFriendRequestStatus mirrors the client enum of the same name.
type ProfileFriendRequestStatus int

const (
	FriendRequestStatusNotRequested        ProfileFriendRequestStatus = 0
	FriendRequestStatusRequestable         ProfileFriendRequestStatus = 1
	FriendRequestStatusRequestedInProgress ProfileFriendRequestStatus = 2
	FriendRequestStatusApprovalWaiting     ProfileFriendRequestStatus = 3
	FriendRequestStatusAlreadyFriend       ProfileFriendRequestStatus = 4
)

func (e ProfileFriendRequestStatus) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// ProfileCircleInviteStatus mirrors the client enum of the same name.
type ProfileCircleInviteStatus int

const (
	CircleInviteStatusNotInvited        ProfileCircleInviteStatus = 0
	CircleInviteStatusInvitable         ProfileCircleInviteStatus = 1
	CircleInviteStatusInvitedInProgress ProfileCircleInviteStatus = 2
	CircleInviteStatusApprovalWaiting   ProfileCircleInviteStatus = 3
	CircleInviteStatusAlreadyJoined     ProfileCircleInviteStatus = 4
)

func (e ProfileCircleInviteStatus) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// ProfileFollowStatus mirrors the client enum of the same name.
type ProfileFollowStatus int

const (
	FollowStatusNotFollowing ProfileFollowStatus = 0
	FollowStatusFollowing    ProfileFollowStatus = 1
)

func (e ProfileFollowStatus) Valid() bool { return oneOf(int(e), 0, 1) }

// FollowCardType is the client's ProfileInfoFriendCardInfoInner.CardTypeEnum.
type FollowCardType int

const (
	FollowCardTypeSchoolIdolStage FollowCardType = 1
	FollowCardTypeRhythmGame      FollowCardType = 2
)

func (e FollowCardType) Valid() bool { return oneOf(int(e), 1, 2) }

// MyDesignType mirrors the client enum of the same name.
type MyDesignType int

const (
	DesignTypeCard MyDesignType = 1
	DesignTypeIcon MyDesignType = 2
)

func (e MyDesignType) Valid() bool { return oneOf(int(e), 1, 2) }

// FanLevelPointEarnType mirrors the client enum of the same name.
type FanLevelPointEarnType int

const (
	FanlevelPointEarnTypeWithMeets  FanLevelPointEarnType = 1
	FanlevelPointEarnTypeFesLive    FanLevelPointEarnType = 2
	FanlevelPointEarnTypeNewCard    FanLevelPointEarnType = 3
	FanlevelPointEarnTypeEvolution  FanLevelPointEarnType = 4
	FanlevelPointEarnTypeLimitBreak FanLevelPointEarnType = 5
	FanlevelPointEarnTypePointStock FanLevelPointEarnType = 6
)

func (e FanLevelPointEarnType) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5, 6) }

// ReportType mirrors the client enum of the same name.
type ReportType int

const (
	ReportTypeInappropriate ReportType = 1
	ReportTypeCheating      ReportType = 2
)

func (e ReportType) Valid() bool { return oneOf(int(e), 1, 2) }
