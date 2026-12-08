package service

import (
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

const pushDeviceToken = "cZTwflXiTGCvgB-oRXDBxC:APA91bGxZDnsXgvZ4xCfAQOMFeCqxligWKiGUNoxo0vARHDxwvQPfmvIDh_ROqXCOWL63k04n6AvVjCSECCTzub7eeNT3wiP1NQxoDdRLz4cfV26TkocLyI"

type UserService struct {
	sessions *SessionService
	users    userdata.Store
}

func NewUserService(sessions *SessionService, users userdata.Store) *UserService {
	return &UserService{sessions: sessions, users: users}
}

// Login answers "registered" for a known account and "temporary" (start the
// registration flow) otherwise. u comes from the x-device-specific-id header;
// the body's device_specific_id is used when the header is missing. A login
// that carries a player_id for an unknown device (an install that registered
// against the old stateless server) gets an account with that player id.
func (s *UserService) Login(u *userdata.User, req *dto.UserLoginRequest) (dto.UserLoginResponse, error) {
	var err error
	if u == nil && req.DeviceSpecificID != "" {
		if u, err = s.sessions.Lookup(req.DeviceSpecificID); err != nil {
			return dto.UserLoginResponse{}, err
		}
		if u == nil && req.PlayerID != "" {
			if u, err = s.sessions.Create(req.DeviceSpecificID, req.PlayerID); err != nil {
				return dto.UserLoginResponse{}, err
			}
		}
	}
	if u == nil {
		return dto.UserLoginResponse{
			Type:                    enums.UserTypeTemporary,
			SessionToken:            "",
			IsTutorial:              true,
			IsTermUpdate:            true,
			IsLoginBonusReceive:     false,
			PushDeviceToken:         "",
			SiscaProductIDList:      []string{},
			MembershipProductIDList: []string{},
			ItemStoreProductIDList:  []string{},
			TutorialsStatusList:     []dto.TutorialsStatusInfo{},
		}, nil
	}

	u.LastLoginAt = time.Now().UTC()
	if err := s.users.UpdateUser(u); err != nil {
		return dto.UserLoginResponse{}, err
	}
	return dto.UserLoginResponse{
		Type:                    enums.UserTypeRegisterd,
		SessionToken:            util.NewUUID(),
		IsTutorial:              true,
		IsTermUpdate:            false,
		IsLoginBonusReceive:     true,
		PushDeviceToken:         pushDeviceToken,
		SiscaProductIDList:      []string{},
		MembershipProductIDList: []string{},
		ItemStoreProductIDList:  []string{},
		// Always empty, as the Java server sent it. Filling it with the steps
		// recorded by tutorial/set_step (while is_tutorial stays true) made the
		// client hang after login; the steps are only stored for now.
		TutorialsStatusList: []dto.TutorialsStatusInfo{},
	}, nil
}

// PushDevices returns the literal string "null" (Spring returned String "null").
func (s *UserService) PushDevices(req *dto.UserPushDevicesPostRequest) (string, error) {
	return "null", nil
}
