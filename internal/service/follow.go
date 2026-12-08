package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type FollowService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewFollowService(store *gamedata.Store, users userdata.Store) *FollowService {
	return &FollowService{store: store, users: users}
}

// SetFriendCard sets the cards other players borrow from u: one for the
// school idol stage, one for the rhythm game. An empty id unsets that one;
// any other id must be a card u owns.
func (s *FollowService) SetFriendCard(u *userdata.User, req *dto.FollowSetFriendCardRequest) (dto.FollowSetFriendCardResponse, error) {
	cards := make(map[int]int, 2)
	for t, id := range map[enums.FollowCardType]string{
		enums.FollowCardTypeSchoolIdolStage: req.SchoolIdolStageCardID,
		enums.FollowCardTypeRhythmGame:      req.RhythmGameCardID,
	} {
		if id == "" {
			cards[int(t)] = 0
			continue
		}
		c, _, err := findOwnedCard(s.store, s.users, u, id)
		if err != nil {
			return dto.FollowSetFriendCardResponse{}, err
		}
		cards[int(t)] = c.CardDatasID
	}
	if err := s.users.SetFriendCards(u.ID, cards); err != nil {
		return dto.FollowSetFriendCardResponse{}, err
	}
	return dto.FollowSetFriendCardResponse{Result: true}, nil
}

func (s *FollowService) LiveChatGroupList() (dto.FollowLiveChatGroupListResponse, error) {
	return dto.FollowLiveChatGroupListResponse{GroupX: []string{}, GroupY: []string{}}, nil
}
