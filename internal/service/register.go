package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type RegisterService struct {
	sessions *SessionService
	users    userdata.Store
}

func NewRegisterService(sessions *SessionService, users userdata.Store) *RegisterService {
	return &RegisterService{sessions: sessions, users: users}
}

// orCreate returns u, or a brand-new account when the client did not send a
// device id yet (first launch).
func (s *RegisterService) orCreate(u *userdata.User) (*userdata.User, error) {
	if u != nil {
		return u, nil
	}
	return s.sessions.Create("", "")
}

func (s *RegisterService) SetNewUser(u *userdata.User, req *dto.RegisterSetNewUserRequest) (dto.RegisterSetNewUserResponse, error) {
	u, err := s.orCreate(u)
	if err != nil {
		return dto.RegisterSetNewUserResponse{}, err
	}
	if req.Name != "" {
		u.Name = req.Name
		if err := s.users.UpdateUser(u); err != nil {
			return dto.RegisterSetNewUserResponse{}, err
		}
	}
	return dto.RegisterSetNewUserResponse{
		PlayerID:         u.PlayerID,
		DeviceSpecificID: u.DeviceSpecificID,
		SessionToken:     util.NewUUID(),
	}, nil
}

func (s *RegisterService) GetTerms() (dto.RegisterGetTermsResponse, error) {
	return dto.RegisterGetTermsResponse{Terms: "asdasd"}, nil
}

func (s *RegisterService) ApproveTerms(u *userdata.User, req *dto.RegisterApproveTermsRequest) (dto.RegisterApproveTermsResponse, error) {
	u, err := s.orCreate(u)
	if err != nil {
		return dto.RegisterApproveTermsResponse{}, err
	}
	if !u.TermsApproved {
		u.TermsApproved = true
		if err := s.users.UpdateUser(u); err != nil {
			return dto.RegisterApproveTermsResponse{}, err
		}
	}
	return dto.RegisterApproveTermsResponse{
		Type:             enums.ApproveTermsTypeCertificationRegistration,
		PlayerID:         u.PlayerID,
		DeviceSpecificID: u.DeviceSpecificID,
		SessionToken:     util.NewUUID(),
	}, nil
}

func (s *RegisterService) SetUserData(u *userdata.User, req *dto.RegisterSetUserDataRequest) (dto.RegisterSetUserDataResponse, error) {
	if req.Name != "" && req.Name != u.Name {
		u.Name = req.Name
		if err := s.users.UpdateUser(u); err != nil {
			return dto.RegisterSetUserDataResponse{}, err
		}
	}
	return dto.RegisterSetUserDataResponse{Result: true}, nil
}
