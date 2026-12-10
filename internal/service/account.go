package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"strconv"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Password hashing parameters (PBKDF2-HMAC-SHA256, OWASP 2023 iteration
// count). The iteration count is stored with each hash, so it can be raised
// later without breaking existing passwords.
const (
	passwordIterations = 600_000
	passwordSaltLen    = 16
	passwordKeyLen     = 32
)

// AccountService handles account transfer: a player who set a transfer
// password can take the account over to another device with player id +
// password (account/connect). Everyone else just plays on the account their
// device id created.
type AccountService struct {
	users userdata.Store
	fan   *FanLevelService
}

func NewAccountService(store *gamedata.Store, users userdata.Store) *AccountService {
	return &AccountService{users: users, fan: NewFanLevelService(store, users)}
}

// SetConnectData is account/set_connect_data: the player sets (or replaces)
// the transfer password. Only the Authcode provider is supported.
func (s *AccountService) SetConnectData(u *userdata.User, req *dto.SetConnectDataRequest) (dto.SetConnectDataResponse, error) {
	if req.Provider == nil || *req.Provider != enums.ProviderAuthcode {
		return dto.SetConnectDataResponse{}, fmt.Errorf("set_connect_data: provider %s not supported: %w", providerName(req.Provider), ErrBadRequest)
	}
	if req.IDToken == "" {
		return dto.SetConnectDataResponse{}, fmt.Errorf("set_connect_data: empty password: %w", ErrBadRequest)
	}
	if err := s.SetTransferPassword(u, req.IDToken); err != nil {
		return dto.SetConnectDataResponse{}, err
	}
	log.Printf("transfer password set for player %s", u.PlayerID)
	return dto.SetConnectDataResponse{Result: true}, nil
}

// SetTransferPassword sets (or replaces) u's transfer password.
func (s *AccountService) SetTransferPassword(u *userdata.User, password string) error {
	if password == "" {
		return errors.New("empty transfer password")
	}
	salt := make([]byte, passwordSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := hashPassword(password, salt, passwordIterations)
	if err != nil {
		return err
	}
	return s.users.SaveCredential(u.ID, &userdata.Credential{
		Provider:   int(enums.ProviderAuthcode),
		Salt:       salt,
		Hash:       hash,
		Iterations: passwordIterations,
	})
}

// Connect checks player_id + id_token (the transfer password) and moves the
// account to this device: a new device_specific_id is issued and returned,
// and the old device's id stops working. The calling device's own account
// (the one a title-screen tap created) is not needed and left alone.
//
// Only the Authcode provider is supported; Google/Apple/Twitter tokens cannot
// be verified by an offline server. Every failure answers 400 with the game's
// 02008_300201 error (errConnectUserInfo), whatever the actual reason.
func (s *AccountService) Connect(_ *userdata.User, req *dto.ConnectRequest) (dto.ConnectResponse, error) {
	if req.Provider == nil || *req.Provider != enums.ProviderAuthcode {
		return dto.ConnectResponse{}, errConnectUserInfo(fmt.Errorf("connect: provider %v not supported", providerName(req.Provider)))
	}
	if req.PlayerID == "" || req.IDToken == "" {
		return dto.ConnectResponse{}, errConnectUserInfo(errors.New("connect: missing player_id or password"))
	}

	u, err := s.checkPassword("connect", req.PlayerID, req.IDToken)
	if err != nil {
		return dto.ConnectResponse{}, err
	}

	newDeviceID := util.NewUUID()
	if err := s.users.ChangeDeviceID(u.ID, newDeviceID); err != nil {
		return dto.ConnectResponse{}, err
	}
	log.Printf("account %s transferred to device %s", u.PlayerID, newDeviceID)
	level, err := s.fan.TotalLevel(u)
	if err != nil {
		return dto.ConnectResponse{}, err
	}
	return dto.ConnectResponse{
		PlayerID:         u.PlayerID,
		DeviceSpecificID: newDeviceID,
		SessionToken:     util.NewUUID(),
		PlayerName:       u.Name,
		PlayerLevel:      int64(level),
	}, nil
}

func hashPassword(password string, salt []byte, iterations int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iterations, passwordKeyLen)
}

func providerName(p *enums.Provider) string {
	if p == nil {
		return "<none>"
	}
	return strconv.Itoa(int(*p))
}

// checkPassword finds player playerID and checks their transfer password.
// Every failure but a storage error is errConnectUserInfo.
func (s *AccountService) checkPassword(api, playerID, password string) (*userdata.User, error) {
	u, err := s.users.UserByPlayerID(playerID)
	if err != nil && !errors.Is(err, userdata.ErrNotFound) {
		return nil, err
	}
	var cred *userdata.Credential
	if u != nil {
		cred, err = s.users.Credential(u.ID, int(enums.ProviderAuthcode))
		if err != nil && !errors.Is(err, userdata.ErrNotFound) {
			return nil, err
		}
	}
	if cred == nil {
		// Unknown player or no password set: still spend the hashing time so
		// the response time does not tell which player ids exist.
		_, _ = hashPassword(password, make([]byte, passwordSaltLen), passwordIterations)
		return nil, errConnectUserInfo(fmt.Errorf("%s: player %s unknown or has no transfer password", api, playerID))
	}
	got, err := hashPassword(password, cred.Salt, cred.Iterations)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare(got, cred.Hash) != 1 {
		return nil, errConnectUserInfo(fmt.Errorf("%s: wrong transfer password for player %s", api, playerID))
	}
	return u, nil
}

// GetConnectUser is account/get_connect_user: who player_id + id_token (the
// transfer password) would take over, without taking it over. Authcode
// only, as connect.
func (s *AccountService) GetConnectUser(_ *userdata.User, req *dto.GetConnectUserRequest) (dto.GetConnectUserResponse, error) {
	if req.Provider != enums.ProviderAuthcode {
		return dto.GetConnectUserResponse{}, errConnectUserInfo(fmt.Errorf("get_connect_user: provider %d not supported", req.Provider))
	}
	if req.PlayerID == "" || req.IDToken == "" {
		return dto.GetConnectUserResponse{}, errConnectUserInfo(errors.New("get_connect_user: missing player_id or password"))
	}
	u, err := s.checkPassword("get_connect_user", req.PlayerID, req.IDToken)
	if err != nil {
		return dto.GetConnectUserResponse{}, err
	}
	level, err := s.fan.TotalLevel(u)
	if err != nil {
		return dto.GetConnectUserResponse{}, err
	}
	return dto.GetConnectUserResponse{PlayerID: u.PlayerID, PlayerName: u.Name, PlayerLevel: int64(level)}, nil
}

// GetConnectData is account/get_connect_data: the takeover methods u has
// set (only the transfer password exists here).
func (s *AccountService) GetConnectData(u *userdata.User) (dto.GetConnectDataResponse, error) {
	out := dto.GetConnectDataResponse{AccountConnectDataList: []dto.AccountConnectData{}}
	cred, err := s.users.Credential(u.ID, int(enums.ProviderAuthcode))
	if errors.Is(err, userdata.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return dto.GetConnectDataResponse{}, err
	}
	at := cred.UpdatedAt
	out.AccountConnectDataList = append(out.AccountConnectDataList, dto.AccountConnectData{
		DAccountConnectDatasID: fmt.Sprintf("%s-%d", u.PlayerID, enums.ProviderAuthcode),
		Provider:               enums.ProviderAuthcode,
		UpdateTime:             &at,
	})
	return out, nil
}

// DeleteConnectData is account/delete_connect_data: removes u's takeover
// method for req.Provider.
func (s *AccountService) DeleteConnectData(u *userdata.User, req *dto.DeleteConnectDataRequest) (dto.DeleteConnectDataResponse, error) {
	if err := s.users.DeleteCredential(u.ID, int(req.Provider)); err != nil {
		return dto.DeleteConnectDataResponse{}, err
	}
	return dto.DeleteConnectDataResponse{Result: true}, nil
}

// Delete is account/delete. The account's data is kept, but it is cut off
// from the device (and from its transfer password), so the device starts
// over as a new player and nobody can take the old account over again.
func (s *AccountService) Delete(u *userdata.User) (*dto.Empty, error) {
	if err := s.users.DeleteCredential(u.ID, int(enums.ProviderAuthcode)); err != nil {
		return nil, err
	}
	if err := s.users.ChangeDeviceID(u.ID, "deleted-"+util.NewUUID()); err != nil {
		return nil, err
	}
	log.Printf("account %s deleted (detached from its device)", u.PlayerID)
	return nil, nil
}
