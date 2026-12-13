package service

import (
	"errors"
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

const pushDeviceToken = "cZTwflXiTGCvgB-oRXDBxC:APA91bGxZDnsXgvZ4xCfAQOMFeCqxligWKiGUNoxo0vARHDxwvQPfmvIDh_ROqXCOWL63k04n6AvVjCSECCTzub7eeNT3wiP1NQxoDdRLz4cfV26TkocLyI"

type UserService struct {
	store      *gamedata.Store
	sessions   *SessionService
	users      userdata.Store
	loginBonus *LoginBonusService
}

func NewUserService(store *gamedata.Store, sessions *SessionService, users userdata.Store) *UserService {
	return &UserService{store: store, sessions: sessions, users: users, loginBonus: NewLoginBonusService(store, users)}
}

// Login answers "registered" for a known account and "temporary" (start the
// registration flow) otherwise. u comes from the x-device-specific-id header;
// the body's device_specific_id is used when the header is missing. A login
// that carries a player_id for an unknown device (an install that registered
// against the old stateless server) gets an account with that player id,
// unless another account already has it (a device whose account moved away
// by account/connect): that login is temporary, so no stray account is made.
func (s *UserService) Login(u *userdata.User, req *dto.UserLoginRequest) (dto.UserLoginResponse, error) {
	var err error
	if u == nil && req.DeviceSpecificID != "" {
		if u, err = s.sessions.Lookup(req.DeviceSpecificID); err != nil {
			return dto.UserLoginResponse{}, err
		}
		if u == nil && req.PlayerID != "" {
			taken, err := s.users.UserByPlayerID(req.PlayerID)
			switch {
			case errors.Is(err, userdata.ErrNotFound):
				if u, err = s.sessions.Create(req.DeviceSpecificID, req.PlayerID); err != nil {
					return dto.UserLoginResponse{}, err
				}
			case err != nil:
				return dto.UserLoginResponse{}, err
			default:
				log.Printf("login: device %s is not %s's (the account moved); not creating an account", req.DeviceSpecificID, taken.PlayerID)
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
	if err := countLoginDay(s.store, s.users, u, u.LastLoginAt); err != nil {
		return dto.UserLoginResponse{}, err
	}
	tutorials, inTutorial, err := s.tutorialsStatus(u)
	if err != nil {
		return dto.UserLoginResponse{}, err
	}
	// false sends the client to home/get_login_bonus, which must then list
	// one, so it is false only while there is one to get today (the
	// official server sent false on the day's first login).
	hasBonus, err := s.loginBonus.HasLoginBonus(u)
	if err != nil {
		return dto.UserLoginResponse{}, err
	}
	return dto.UserLoginResponse{
		Type:                    enums.UserTypeRegisterd,
		SessionToken:            util.NewUUID(),
		IsTutorial:              inTutorial,
		IsTermUpdate:            false,
		IsLoginBonusReceive:     !hasBonus,
		PushDeviceToken:         pushDeviceToken,
		SiscaProductIDList:      []string{},
		MembershipProductIDList: []string{},
		ItemStoreProductIDList:  []string{},
		TutorialsStatusList:     tutorials,
	}, nil
}

// openingTutorials are the tutorials the opening tutorial completes
// (ホームメニュー, ランチャー): is_tutorial stays true until both are. The
// client completes them together with スクステトップ (50) when it ends, but
// the official server sent false with 50 still incomplete, as with 規約承認
// (20) and the grade lives.
var openingTutorials = []int{30, 40}

// tutorialsStatus lists every tutorial in tutorials.tsv with whether the user
// completed it (tutorial/set_step), and whether the user is still in the
// opening tutorial (see openingTutorials).
func (s *UserService) tutorialsStatus(u *userdata.User) ([]dto.TutorialsStatusInfo, bool, error) {
	done, err := s.users.CompletedTutorials(u.ID)
	if err != nil {
		return nil, false, err
	}
	completed := make(map[int]bool, len(done))
	for _, id := range done {
		completed[id] = true
	}
	list := make([]dto.TutorialsStatusInfo, 0, len(s.store.Tutorials))
	for _, t := range s.store.Tutorials {
		list = append(list, dto.TutorialsStatusInfo{TutorialID: t.ID, IsComplete: completed[t.ID]})
	}
	inTutorial := false
	for _, id := range openingTutorials {
		if !completed[id] {
			inTutorial = true
		}
	}
	return list, inTutorial, nil
}

// PushDevices returns the literal string "null" (Spring returned String "null").
func (s *UserService) PushDevices(req *dto.UserPushDevicesPostRequest) (string, error) {
	return "null", nil
}
