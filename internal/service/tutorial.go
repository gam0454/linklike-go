package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/userdata"
)

type TutorialService struct{ users userdata.Store }

func NewTutorialService(users userdata.Store) *TutorialService {
	return &TutorialService{users: users}
}

// SetStep records the tutorial step as completed. It is only stored: login
// still answers an empty tutorials_status_list (see UserService.Login).
func (s *TutorialService) SetStep(u *userdata.User, req *dto.TutorialSetStepRequest) (dto.TutorialSetStepResponse, error) {
	if err := s.users.CompleteTutorial(u.ID, int(req.TutorialID)); err != nil {
		return dto.TutorialSetStepResponse{}, err
	}
	return dto.TutorialSetStepResponse{Result: true}, nil
}
