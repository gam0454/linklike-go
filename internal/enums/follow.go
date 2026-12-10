package enums

// ProfileFollowerStatus mirrors the client enum of the same name.
type ProfileFollowerStatus int

const (
	FollowerStatusNotFollower ProfileFollowerStatus = 0
	FollowerStatusFollower    ProfileFollowerStatus = 1
)

func (e ProfileFollowerStatus) Valid() bool { return oneOf(int(e), 0, 1) }

// FollowOrderType mirrors the client enum of the same name.
type FollowOrderType int

const (
	FollowOrderTypeFanLevel   FollowOrderType = 1
	FollowOrderTypeLastLogin  FollowOrderType = 2
	FollowOrderTypeStyleLevel FollowOrderType = 3
	FollowOrderTypeSkillLevel FollowOrderType = 4
)

func (e FollowOrderType) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }

// FollowType is the client's FollowSetFollowRequest.FollowTypeEnum.
type FollowType int

const (
	FollowTypeFollow           FollowType = 1
	FollowTypeUnfollow         FollowType = 2
	FollowTypeUnfollowFollower FollowType = 3
)

func (e FollowType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

// FollowSearchIDResult is the client's FollowSearchIdResponse.ResultCodeEnum.
type FollowSearchIDResult int

const (
	FollowSearchIDResultSuccess   FollowSearchIDResult = 0
	FollowSearchIDResultNotExists FollowSearchIDResult = 1
)

// FollowSetFollowResult is the client's FollowSetFollowResponse.ResultCodeEnum.
type FollowSetFollowResult int

const (
	FollowSetFollowResultSuccess                     FollowSetFollowResult = 0
	FollowSetFollowResultTargetFollowerLimitExceeded FollowSetFollowResult = 1
	FollowSetFollowResultMyFollowLimitExceeded       FollowSetFollowResult = 2
	FollowSetFollowResultMute                        FollowSetFollowResult = 3
	FollowSetFollowResultTargetMute                  FollowSetFollowResult = 4
	FollowSetFollowResultUnfollowFollower            FollowSetFollowResult = 5
)

// FriendOrderType mirrors the client enum of the same name.
type FriendOrderType int

const (
	FriendOrderTypeRegist     FriendOrderType = 1
	FriendOrderTypeLogin      FriendOrderType = 2
	FriendOrderTypePlayerLank FriendOrderType = 3
)

func (e FriendOrderType) Valid() bool { return oneOf(int(e), 1, 2, 3) }
