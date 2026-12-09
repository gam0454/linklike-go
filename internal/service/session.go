package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// What a new account starts with. These reproduce what the server used to
// hard-code for everyone.
const (
	defaultName            = "そよ"
	defaultComment         = "よろしくお願いします！"
	defaultFanLevel        = 1111
	defaultJewel           = 111111111
	defaultLimitBreakTimes = 4
	defaultDeckName        = "デッキ1"
)

// defaultDeckCards fills deck 1 (slot 1..6) of a new account.
var defaultDeckCards = []int{10413030, 10423030, 10433030, 10313050, 10323050, 10333050}

// SessionService finds the user behind a request and creates accounts.
type SessionService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewSessionService(store *gamedata.Store, users userdata.Store) *SessionService {
	return &SessionService{store: store, users: users}
}

// StaminaHeader is u's stamina as the user_stamina header (JSON).
func (s *SessionService) StaminaHeader(u *userdata.User) (string, error) {
	st, err := currentStamina(s.users, u, time.Now())
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(staminaDTO(st))
	return string(b), err
}

// Lookup returns the user with this device id, or nil if there is none.
// PresentCount is how many presents u can still receive (the
// presentbox_count header).
func (s *SessionService) PresentCount(u *userdata.User) (int, error) {
	return s.users.PresentCount(u.ID)
}

func (s *SessionService) Lookup(deviceID string) (*userdata.User, error) {
	if deviceID == "" {
		return nil, nil
	}
	u, err := s.users.UserByDeviceID(deviceID)
	if errors.Is(err, userdata.ErrNotFound) {
		return nil, nil
	}
	return u, err
}

// Resolve returns the user with this device id, creating the account if the
// id is new. Device ids handed out by the old stateless server (or by another
// install) therefore keep working instead of forcing a re-registration.
func (s *SessionService) Resolve(deviceID string) (*userdata.User, error) {
	u, err := s.Lookup(deviceID)
	if err != nil || u != nil {
		return u, err
	}
	return s.Create(deviceID, "")
}

// Create makes a new account. An empty deviceID gets a fresh UUID; an empty
// (or already taken) playerID gets a fresh random one.
func (s *SessionService) Create(deviceID, playerID string) (*userdata.User, error) {
	if deviceID == "" {
		deviceID = util.NewUUID()
	}
	nu := s.newUser(deviceID)
	for attempt := 0; attempt < 5; attempt++ {
		if playerID == "" || attempt > 0 {
			playerID = newPlayerID()
		}
		nu.User.PlayerID = playerID
		u, err := s.users.CreateUser(nu)
		if err == nil {
			log.Printf("created user %d (player %s, device %s)", u.ID, u.PlayerID, u.DeviceSpecificID)
			return u, nil
		}
		// A concurrent request may have created the same device's account.
		if existing, lerr := s.Lookup(deviceID); lerr == nil && existing != nil {
			return existing, nil
		}
		log.Printf("create user (player %s): %v; retrying", playerID, err)
	}
	return nil, fmt.Errorf("could not create user for device %s", deviceID)
}

func (s *SessionService) newUser(deviceID string) *userdata.NewUser {
	base := s.store.BaseCards()
	cards := make([]userdata.Card, 0, len(base))
	for _, c := range base {
		if !s.store.IsMemberCard(c) {
			continue
		}
		cards = append(cards, userdata.Card{
			CardDatasID:     c.ID,
			StyleLevel:      c.Style,
			LimitBreakTimes: defaultLimitBreakTimes,
		})
	}
	deck := userdata.Deck{DeckNo: 1, DeckID: util.NewUUID(), Name: defaultDeckName}
	for i, id := range defaultDeckCards {
		deck.Cards = append(deck.Cards, userdata.DeckCard{SlotNo: i + 1, DeckCardID: util.NewUUID(), CardDatasID: id})
	}
	return &userdata.NewUser{
		User: userdata.User{
			DeviceSpecificID: deviceID,
			Name:             defaultName,
			Comment:          defaultComment,
			FanLevel:         defaultFanLevel,
			JewelFree:        defaultJewel,
			JewelPaidApple:   defaultJewel,
			JewelPaidGoogle:  defaultJewel,
		},
		Cards: cards,
		Decks: []userdata.Deck{deck},
	}
}

// newPlayerID returns 9 random characters from A-Z0-9, the shape of the ids
// the client displays.
func newPlayerID() string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var b [9]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b[:])
}
