package dto

type FollowLiveChatGroupListResponse struct {
	GroupX []string `json:"group_x"`
	GroupY []string `json:"group_y"`
}

type FollowSetFriendCardRequest struct {
	SchoolIdolStageCardID string `json:"school_idol_stage_card_id"`
	RhythmGameCardID      string `json:"rhythm_game_card_id"`
}

type FollowSetFriendCardResponse struct {
	Result bool `json:"result"`
}
