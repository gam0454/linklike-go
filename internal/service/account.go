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
type AccountService struct{ users userdata.Store }

func NewAccountService(users userdata.Store) *AccountService {
	return &AccountService{users: users}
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

	u, err := s.users.UserByPlayerID(req.PlayerID)
	if err != nil && !errors.Is(err, userdata.ErrNotFound) {
		return dto.ConnectResponse{}, err
	}
	var cred *userdata.Credential
	if u != nil {
		cred, err = s.users.Credential(u.ID, int(enums.ProviderAuthcode))
		if err != nil && !errors.Is(err, userdata.ErrNotFound) {
			return dto.ConnectResponse{}, err
		}
	}
	if cred == nil {
		// Unknown player or no password set: still spend the hashing time so
		// the response time does not tell which player ids exist.
		_, _ = hashPassword(req.IDToken, make([]byte, passwordSaltLen), passwordIterations)
		return dto.ConnectResponse{}, errConnectUserInfo(fmt.Errorf("connect: player %s unknown or has no transfer password", req.PlayerID))
	}
	got, err := hashPassword(req.IDToken, cred.Salt, cred.Iterations)
	if err != nil {
		return dto.ConnectResponse{}, err
	}
	if subtle.ConstantTimeCompare(got, cred.Hash) != 1 {
		return dto.ConnectResponse{}, errConnectUserInfo(fmt.Errorf("connect: wrong transfer password for player %s", req.PlayerID))
	}

	newDeviceID := util.NewUUID()
	if err := s.users.ChangeDeviceID(u.ID, newDeviceID); err != nil {
		return dto.ConnectResponse{}, err
	}
	log.Printf("account %s transferred to device %s", u.PlayerID, newDeviceID)
	return dto.ConnectResponse{
		PlayerID:         u.PlayerID,
		DeviceSpecificID: newDeviceID,
		SessionToken:     util.NewUUID(),
		PlayerName:       u.Name,
		PlayerLevel:      int64(u.FanLevel),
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
