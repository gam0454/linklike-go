package service

import (
	"link-like-lovelive/internal/dto"
)

type FollowService struct{}

func NewFollowService() *FollowService { return &FollowService{} }

func (s *FollowService) LiveChatGroupList() (dto.FollowLiveChatGroupListResponse, error) {
	return dto.FollowLiveChatGroupListResponse{GroupX: []string{}, GroupY: []string{}}, nil
}
