package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Profile numbers that are not tracked yet; the values the home screen used
// to hard-code.
const (
	profileFriendMaxNum       = 30
	profileMusicNum           = 185
	profileStandardLiveMaxNum = 900
)

type ProfileService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
}

func NewProfileService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *ProfileService {
	return &ProfileService{store: store, users: users, fan: fan}
}

// GetInfo is profile/get_info: the profile of req.PlayerID, which may be the
// caller's own or another player's.
func (s *ProfileService) GetInfo(u *userdata.User, req *dto.ProfileGetInfoRequest) (dto.ProfileGetInfoResponse, error) {
	target, err := s.userByPlayerID("profile/get_info", req.PlayerID)
	if err != nil {
		return dto.ProfileGetInfoResponse{}, err
	}
	info, err := s.profileInfo(target)
	if err != nil {
		return dto.ProfileGetInfoResponse{}, err
	}
	// No friends/circles/follows/mutes yet: everything is in its initial state.
	return dto.ProfileGetInfoResponse{
		ProfileInfo:         info,
		IsOwn:               u != nil && u.ID == target.ID,
		IsMute:              false,
		IsReport:            false,
		FriendRequestStatus: enums.FriendRequestStatusNotRequested,
		CircleInviteStatus:  enums.CircleInviteStatusNotInvited,
		FollowStatus:        enums.FollowStatusNotFollowing,
	}, nil
}

// userByPlayerID finds the player a profile request is about.
func (s *ProfileService) userByPlayerID(api, playerID string) (*userdata.User, error) {
	u, err := s.users.UserByPlayerID(playerID)
	if errors.Is(err, userdata.ErrNotFound) {
		// TODO: the game's error code for an unknown player id is not known yet.
		return nil, fmt.Errorf("%s: unknown player %q: %w", api, playerID, ErrBadRequest)
	}
	return u, err
}

// profileInfo builds u's ProfileInfo (also used for home/get_home).
func (s *ProfileService) profileInfo(u *userdata.User) (dto.ProfileInfo, error) {
	cards, err := memberCards(s.store, s.users, u)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	stickers, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	friendCards, err := s.friendCardInfo(u, cards, fans)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	// The player's fan level is the sum of the member fan levels (as on the
	// official server: 43 for members at 2+6+2+7+2+3+2+6+6+3+4). The stored
	// users.fan_level (1111 from the old server) made the profile screen hang.
	var fanLevel int64
	fanLevels := []dto.FanLevelInfo{}
	for _, id := range s.fan.Characters() {
		f := fans[id]
		fanLevel += int64(f.MemberLevel)
		fanLevels = append(fanLevels, dto.FanLevelInfo{
			CharacterID:     id,
			DSeasonFanLevel: int64(f.SeasonLevel),
			MemberFanLevel:  int64(f.MemberLevel),
		})
	}
	return dto.ProfileInfo{
		PlayerName:                      u.Name,
		UserType:                        enums.UserTypeRegisterd,
		ProfileIconPartsInfo:            emptyPartsInfo,
		ProfileCardPartsInfo:            emptyPartsInfo,
		FanLevel:                        fanLevel,
		IsBirthdayChangeable:            false, // Birthday stays the zero time, 0001-01-01T00:00:00Z
		EntryTime:                       u.CreatedAt,
		PlayerID:                        u.PlayerID,
		Comment:                         u.Comment,
		LastLoginDate:                   u.LastLoginAt,
		StickerNum:                      int64(len(stickers)),
		CardNum:                         int64(len(cards)),
		FriendMaxNum:                    profileFriendMaxNum,
		MusicNum:                        profileMusicNum,
		MusicMaxNum:                     int64(s.store.Musics.Len()),
		StandardLiveMaxNum:              profileStandardLiveMaxNum,
		GradeLiveSeriesTopClearRankList: []dto.GradeLiveSeriesTopClearRank{},
		FanLevelList:                    fanLevels,
		FriendCardInfo:                  friendCards,
	}, nil
}

// friendCardInfo lists u's friend cards, school idol stage first. The
// official server always sends both (the friend card screen hangs without
// them), so a type that is unset, or set to a card no longer owned, shows
// the default card.
func (s *ProfileService) friendCardInfo(u *userdata.User, cards []userdata.Card, fans map[int]CharacterFan) ([]dto.ProfileInfoFriendCardInfoInner, error) {
	set, err := s.users.FriendCards(u.ID)
	if err != nil {
		return nil, err
	}
	byID := make(map[int]userdata.Card, len(cards))
	for _, c := range cards {
		if s.store.CardData(c.CardDatasID) != nil {
			byID[c.CardDatasID] = c
		}
	}
	def, err := s.defaultFriendCard(u, byID)
	if err != nil {
		return nil, err
	}
	out := []dto.ProfileInfoFriendCardInfoInner{}
	for _, t := range []enums.FollowCardType{enums.FollowCardTypeSchoolIdolStage, enums.FollowCardTypeRhythmGame} {
		c, ok := byID[set[int(t)]]
		if !ok {
			if c, ok = byID[def]; !ok {
				continue // owns no card at all
			}
		}
		card := s.store.CardData(c.CardDatasID)
		out = append(out, dto.ProfileInfoFriendCardInfoInner{
			CardType:     &t,
			UserCardInfo: userCardData(s.store, card, c, fanOf(fans, card.CharactersID)),
		})
	}
	return out, nil
}

// defaultFriendCard is the friend card shown when none is set: the first
// card of the lowest-numbered deck, else the owned card with the lowest id
// (0 if u owns none).
func (s *ProfileService) defaultFriendCard(u *userdata.User, owned map[int]userdata.Card) (int, error) {
	decks, err := s.users.Decks(u.ID)
	if err != nil {
		return 0, err
	}
	slices.SortFunc(decks, func(a, b userdata.Deck) int { return a.DeckNo - b.DeckNo })
	for _, d := range decks {
		for _, c := range d.Cards {
			if _, ok := owned[c.CardDatasID]; ok {
				return c.CardDatasID, nil
			}
		}
	}
	best := 0
	for id := range owned {
		if best == 0 || id < best {
			best = id
		}
	}
	return best, nil
}

// GetFanLevelInfo is profile/get_fan_level_info for req.PlayerID: per
// character the season and member fan level and experience, and the fan
// point history grouped by earn type and season. The point stock is not
// implemented (0 / 0).
func (s *ProfileService) GetFanLevelInfo(u *userdata.User, req *dto.ProfileGetFanLevelInfoRequest) (dto.ProfileGetFanLevelInfoResponse, error) {
	target, err := s.userByPlayerID("profile/get_fan_level_info", req.PlayerID)
	if err != nil {
		return dto.ProfileGetFanLevelInfoResponse{}, err
	}
	fans, seasonID, err := s.fan.Levels(target)
	if err != nil {
		return dto.ProfileGetFanLevelInfoResponse{}, err
	}
	ids := s.fan.Characters()
	list := make([]dto.ProfileGetFanLevelInfoResponseFanLevelInfoListInner, 0, len(ids))
	for _, id := range ids {
		points, err := s.users.FanPoints(target.ID, id)
		if err != nil {
			return dto.ProfileGetFanLevelInfoResponse{}, err
		}
		f := fans[id]
		list = append(list, dto.ProfileGetFanLevelInfoResponseFanLevelInfoListInner{
			CharacterID:          id,
			DSeasonFanLevel:      int64(f.SeasonLevel),
			DSeasonFanExperience: f.SeasonExp,
			MemberFanLevel:       int64(f.MemberLevel),
			MemberFanExperience:  f.MemberExp,
			EarnProgressList:     earnProgress(points),
		})
	}
	return dto.ProfileGetFanLevelInfoResponse{
		FanLevelInfoList:              list,
		SeasonID:                      seasonID,
		SeasonFanlevelPointStock:      0,
		SeasonFanlevelPointStockLimit: 0,
	}, nil
}

// earnProgress groups one character's fan point grants (oldest first) by earn
// type (ascending) and, inside each, by season (ascending).
func earnProgress(points []userdata.FanPoint) []dto.ProfileEarnProgressInfo {
	byType := map[int][]userdata.FanPoint{}
	for _, p := range points {
		byType[p.EarnType] = append(byType[p.EarnType], p)
	}
	out := []dto.ProfileEarnProgressInfo{}
	for _, t := range slices.Sorted(maps.Keys(byType)) {
		info := dto.ProfileEarnProgressInfo{
			EarnType:               enums.FanLevelPointEarnType(t),
			SeasonPointHistoryList: []dto.ProfileSeasonPointHistory{},
		}
		bySeason := map[int][]dto.ProfilePointHistory{}
		for _, p := range byType[t] {
			info.TotalPoint += p.Point
			bySeason[p.SeasonID] = append(bySeason[p.SeasonID], dto.ProfilePointHistory{Date: p.CreatedAt, Message: p.Message, Point: p.Point})
		}
		for _, season := range slices.Sorted(maps.Keys(bySeason)) {
			info.SeasonPointHistoryList = append(info.SeasonPointHistoryList, dto.ProfileSeasonPointHistory{
				SeasonID:         season,
				PointHistoryList: bySeason[season],
			})
		}
		out = append(out, info)
	}
	return out
}

// fanLevelRankingSize is how many players get_fan_level_ranking lists.
const fanLevelRankingSize = 100

// GetFanLevelRanking is profile/get_fan_level_ranking: the players of this
// server ranked by member fan level of req.CharacterID (more experience
// first; equal levels share a rank, 1, 1, 3, ...), plus the caller's own
// rank and level.
func (s *ProfileService) GetFanLevelRanking(u *userdata.User, req *dto.ProfileGetFanLevelRankingRequest) (dto.ProfileGetFanLevelRankingResponse, error) {
	if !slices.Contains(s.fan.Characters(), req.CharacterID) {
		return dto.ProfileGetFanLevelRankingResponse{}, fmt.Errorf("get_fan_level_ranking: character %d has no fan level: %w", req.CharacterID, ErrBadRequest)
	}
	ranked, err := s.users.MemberFanRanking(req.CharacterID, fanLevelRankingSize)
	if err != nil {
		return dto.ProfileGetFanLevelRankingResponse{}, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.ProfileGetFanLevelRankingResponse{}, err
	}
	myLevel := int64(fanOf(fans, req.CharacterID).MemberLevel)

	rankings := make([]dto.MemberFanLevelRanking, 0, len(ranked))
	myRank := 1
	for i, r := range ranked {
		e := dto.MemberFanLevelRanking{
			Rank:                 i + 1,
			PlayerID:             r.PlayerID,
			PlayerName:           r.Name,
			ProfileIconPartsInfo: emptyPartsInfo,
			MemberFanLevel:       int64(s.store.MemberFanLevel(r.MemberExp)),
		}
		if i > 0 && e.MemberFanLevel == rankings[i-1].MemberFanLevel {
			e.Rank = rankings[i-1].Rank
		}
		if e.MemberFanLevel > myLevel {
			myRank++
		}
		rankings = append(rankings, e)
	}
	return dto.ProfileGetFanLevelRankingResponse{
		MyRank:           myRank,
		MyMemberFanLevel: myLevel,
		Rankings:         rankings,
	}, nil
}

// GetMyDesignCardList is profile/get_my_design_card_list: the player's saved
// profile-card designs, oldest first.
func (s *ProfileService) GetMyDesignCardList(u *userdata.User) (dto.ProfileGetMyDesignCardListResponse, error) {
	list, err := s.myDesignList(u, enums.DesignTypeCard)
	return dto.ProfileGetMyDesignCardListResponse{MyDesignList: list}, err
}

// GetMyDesignIconList is profile/get_my_design_icon_list: the player's saved
// profile-icon designs, oldest first.
func (s *ProfileService) GetMyDesignIconList(u *userdata.User) (dto.ProfileGetMyDesignIconListResponse, error) {
	list, err := s.myDesignList(u, enums.DesignTypeIcon)
	return dto.ProfileGetMyDesignIconListResponse{MyDesignList: list}, err
}

// unquoteParts undoes the extra JSON string quoting the client puts around
// the parts of a new design ("\"{}\"" -> "{}"); the official server returns
// the bare object. Anything else is kept as it is.
func unquoteParts(parts string) string {
	var inner string
	if len(parts) >= 2 && parts[0] == '"' && json.Unmarshal([]byte(parts), &inner) == nil {
		return inner
	}
	return parts
}

// myDesignList returns u's designs of type t. The official server always
// marks one design as in use (the profile edit screen hangs without one);
// until set_profile_card / set_profile_icon exist that is the oldest.
func (s *ProfileService) myDesignList(u *userdata.User, t enums.MyDesignType) ([]dto.MyDesignInfo, error) {
	designs, err := s.users.MyDesigns(u.ID, int(t))
	if err != nil {
		return nil, err
	}
	list := make([]dto.MyDesignInfo, 0, len(designs))
	for i, d := range designs {
		list = append(list, dto.MyDesignInfo{
			DProfileMyDesignsID: d.ID,
			MyDesignType:        enums.MyDesignType(d.Type),
			MyDesignPartsInfo:   unquoteParts(d.PartsInfo),
			MyDesignName:        d.Name,
			IsSetting:           i == 0,
		})
	}
	return list, nil
}

// SetMyDesignCard is profile/set_my_design_card: without an id it saves a new
// profile-card design, with one it overwrites that design.
func (s *ProfileService) SetMyDesignCard(u *userdata.User, req *dto.ProfileSetMyDesignCardRequest) (dto.ProfileSetMyDesignCardResponse, error) {
	err := s.saveMyDesign(u, enums.DesignTypeCard, req.DProfileMyDesignsID, req.ProfileCardPartsInfo, req.MyDesignName)
	return dto.ProfileSetMyDesignCardResponse{Result: err == nil}, err
}

// SetMyDesignIcon is profile/set_my_design_icon: without an id it saves a new
// profile-icon design, with one it overwrites that design.
func (s *ProfileService) SetMyDesignIcon(u *userdata.User, req *dto.ProfileSetMyDesignIconRequest) (dto.ProfileSetMyDesignIconResponse, error) {
	err := s.saveMyDesign(u, enums.DesignTypeIcon, req.DProfileMyDesignsID, req.ProfileIconPartsInfo, req.MyDesignName)
	return dto.ProfileSetMyDesignIconResponse{Result: err == nil}, err
}

// saveMyDesign creates a design of type t when id is empty, otherwise
// overwrites u's design id (which must exist and be of type t).
func (s *ProfileService) saveMyDesign(u *userdata.User, t enums.MyDesignType, id, partsInfo, name string) error {
	d := &userdata.MyDesign{ID: id, Type: int(t), PartsInfo: unquoteParts(partsInfo), Name: name}
	if d.ID == "" {
		d.ID = util.NewUUID()
		return s.users.CreateMyDesign(u.ID, d)
	}
	err := s.users.UpdateMyDesign(u.ID, d)
	if errors.Is(err, userdata.ErrNotFound) {
		return fmt.Errorf("player %s has no design %q of type %d: %w", u.PlayerID, id, t, ErrBadRequest)
	}
	return err
}

// SetName renames u. The client checks the length and wording; the server
// only refuses an empty name.
func (s *ProfileService) SetName(u *userdata.User, req *dto.ProfileSetNameRequest) (dto.ProfileSetNameResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return dto.ProfileSetNameResponse{}, fmt.Errorf("empty name: %w", ErrBadRequest)
	}
	u.Name = name
	if err := s.users.UpdateUser(u); err != nil {
		return dto.ProfileSetNameResponse{}, err
	}
	return dto.ProfileSetNameResponse{Result: true}, nil
}

// SetComment sets u's profile comment. The client checks the length and
// wording; an empty comment clears it.
func (s *ProfileService) SetComment(u *userdata.User, req *dto.ProfileSetCommentRequest) (dto.ProfileSetCommentResponse, error) {
	u.Comment = req.Comment
	if err := s.users.UpdateUser(u); err != nil {
		return dto.ProfileSetCommentResponse{}, err
	}
	return dto.ProfileSetCommentResponse{Result: true}, nil
}

// emptyPartsInfo is the parts info of a player without a chosen design:
// the official server sends an empty JSON string (`""`), not an empty
// value. The client parses parts info as JSON, and the profile screen hangs
// on "".
const emptyPartsInfo = `""`
