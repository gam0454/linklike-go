package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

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
	profileStandardLiveMaxNum = 900
)

// learnedMusicNum is how many songs u has: those released from the start
// and those learned with Music Pt. (185 for an official new account).
func (s *ProfileService) learnedMusicNum(u *userdata.User) (int64, error) {
	saved, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return 0, err
	}
	var n int64
	for _, m := range s.store.Musics.Values() {
		if musicLearned(m, saved) {
			n++
		}
	}
	return n, nil
}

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
	out := dto.ProfileGetInfoResponse{
		ProfileInfo:         info,
		IsOwn:               u != nil && u.ID == target.ID,
		FriendRequestStatus: enums.FriendRequestStatusNotRequested,
		CircleInviteStatus:  enums.CircleInviteStatusNotInvited,
		FollowStatus:        enums.FollowStatusNotFollowing,
	}
	if u == nil || out.IsOwn {
		return out, nil
	}
	if out.IsMute, out.IsReport, err = s.users.MuteAndReport(u.ID, target.ID); err != nil {
		return dto.ProfileGetInfoResponse{}, err
	}
	if out.FriendRequestStatus, err = friendRequestStatus(s.users, u, target); err != nil {
		return dto.ProfileGetInfoResponse{}, err
	}
	if out.CircleInviteStatus, err = circleInviteStatus(s.users, u, target); err != nil {
		return dto.ProfileGetInfoResponse{}, err
	}
	following, _, err := s.users.FollowState(u.ID, target.ID)
	if following {
		out.FollowStatus = enums.FollowStatusFollowing
	}
	return out, err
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
	cardParts, iconParts, err := s.profileParts(u)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	guildKey, guildName, err := circleOf(s.users, u)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	var birthday time.Time // the zero time, 0001-01-01T00:00:00Z, when unset
	if b, err := s.users.Birthday(u.ID); err != nil {
		return dto.ProfileInfo{}, err
	} else if b != nil {
		birthday = *b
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
	musicNum, err := s.learnedMusicNum(u)
	if err != nil {
		return dto.ProfileInfo{}, err
	}
	return dto.ProfileInfo{
		PlayerName:                      u.Name,
		UserType:                        enums.UserTypeRegisterd,
		ProfileIconPartsInfo:            iconParts,
		ProfileCardPartsInfo:            cardParts,
		FanLevel:                        fanLevel,
		Birthday:                        birthday,
		IsBirthdayChangeable:            false,
		EntryTime:                       u.CreatedAt,
		PlayerID:                        u.PlayerID,
		Comment:                         u.Comment,
		LastLoginDate:                   u.LastLoginAt,
		SearchGuildKey:                  guildKey,
		GuildName:                       guildName,
		StickerNum:                      int64(len(stickers)),
		CardNum:                         int64(len(cards)),
		FriendMaxNum:                    profileFriendMaxNum,
		MusicNum:                        musicNum,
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
			UserCardInfo: withoutMasteryLists([]dto.UserCardData{userCardData(s.store, card, c, fanOf(fans, card.CharactersID))})[0],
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

// playerSummary is what lists of other players show of one.
type playerSummary struct {
	FanLevel    int64
	IconParts   string
	FriendCards []dto.ProfileInfoFriendCardInfoInner // only when asked for
}

// summary sums up u for a player list, with u's friend cards if withCards.
func (s *ProfileService) summary(u *userdata.User, withCards bool) (playerSummary, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return playerSummary{}, err
	}
	var out playerSummary
	for _, id := range s.fan.Characters() {
		out.FanLevel += int64(fans[id].MemberLevel)
	}
	if out.IconParts, err = s.chosenParts(u, enums.DesignTypeIcon); err != nil {
		return playerSummary{}, err
	}
	if withCards {
		cards, err := memberCards(s.store, s.users, u)
		if err != nil {
			return playerSummary{}, err
		}
		if out.FriendCards, err = s.friendCardInfo(u, cards, fans); err != nil {
			return playerSummary{}, err
		}
	}
	return out, nil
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

// earnProgressTypes is the earn types get_fan_level_info always lists (the
// official server lists 1-5, an empty one with total 0 and a null history).
var earnProgressTypes = []enums.FanLevelPointEarnType{
	enums.FanlevelPointEarnTypeWithMeets,
	enums.FanlevelPointEarnTypeFesLive,
	enums.FanlevelPointEarnTypeNewCard,
	enums.FanlevelPointEarnTypeEvolution,
	enums.FanlevelPointEarnTypeLimitBreak,
}

// earnProgress groups one character's fan point grants by earn type (the
// listed ones first, in order, then any other ascending) and, inside each,
// by season (ascending), newest grant first as the official server.
func earnProgress(points []userdata.FanPoint) []dto.ProfileEarnProgressInfo {
	byType := map[int][]userdata.FanPoint{}
	for _, p := range points {
		byType[p.EarnType] = append(byType[p.EarnType], p)
	}
	types := make([]int, 0, len(earnProgressTypes))
	for _, t := range earnProgressTypes {
		types = append(types, int(t))
	}
	for _, t := range slices.Sorted(maps.Keys(byType)) {
		if !slices.Contains(types, t) {
			types = append(types, t)
		}
	}
	out := make([]dto.ProfileEarnProgressInfo, 0, len(types))
	for _, t := range types {
		info := dto.ProfileEarnProgressInfo{EarnType: enums.FanLevelPointEarnType(t)}
		bySeason := map[int][]dto.ProfilePointHistory{}
		for _, p := range byType[t] {
			info.TotalPoint += p.Point
			bySeason[p.SeasonID] = append(bySeason[p.SeasonID], dto.ProfilePointHistory{Date: p.CreatedAt, Message: p.Message, Point: p.Point})
		}
		for _, season := range slices.Sorted(maps.Keys(bySeason)) {
			h := bySeason[season]
			slices.Reverse(h) // stored oldest first
			info.SeasonPointHistoryList = append(info.SeasonPointHistoryList, dto.ProfileSeasonPointHistory{
				SeasonID:         season,
				PointHistoryList: h,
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
// marks one design as in use (the profile edit screen hangs without one):
// the one set with set_profile_card / set_profile_icon, else the oldest.
func (s *ProfileService) myDesignList(u *userdata.User, t enums.MyDesignType) ([]dto.MyDesignInfo, error) {
	designs, err := s.users.MyDesigns(u.ID, int(t))
	if err != nil {
		return nil, err
	}
	chosen, err := s.chosenDesign(u, t)
	if err != nil {
		return nil, err
	}
	setting := slices.IndexFunc(designs, func(d userdata.MyDesign) bool { return d.ID == chosen })
	if setting < 0 {
		setting = 0
	}
	list := make([]dto.MyDesignInfo, 0, len(designs))
	for i, d := range designs {
		list = append(list, dto.MyDesignInfo{
			DProfileMyDesignsID: d.ID,
			MyDesignType:        enums.MyDesignType(d.Type),
			MyDesignPartsInfo:   unquoteParts(d.PartsInfo),
			MyDesignName:        d.Name,
			IsSetting:           i == setting,
		})
	}
	return list, nil
}

// chosenDesign is the id of u's profile card or icon design (” if none).
func (s *ProfileService) chosenDesign(u *userdata.User, t enums.MyDesignType) (string, error) {
	card, icon, err := s.users.ProfileDesigns(u.ID)
	if t == enums.DesignTypeCard {
		return card, err
	}
	return icon, err
}

// profileParts returns the parts info of u's profile card and icon: those
// of the chosen designs, else emptyPartsInfo.
func (s *ProfileService) profileParts(u *userdata.User) (card, icon string, err error) {
	if card, err = s.chosenParts(u, enums.DesignTypeCard); err != nil {
		return "", "", err
	}
	icon, err = s.chosenParts(u, enums.DesignTypeIcon)
	return card, icon, err
}

func (s *ProfileService) chosenParts(u *userdata.User, t enums.MyDesignType) (string, error) {
	id, err := s.chosenDesign(u, t)
	if err != nil || id == "" {
		return emptyPartsInfo, err
	}
	d, err := s.myDesign(u, t, id)
	if errors.Is(err, ErrBadRequest) {
		return emptyPartsInfo, nil
	}
	if err != nil {
		return "", err
	}
	return unquoteParts(d.PartsInfo), nil
}

// myDesign finds u's design id of type t (ErrBadRequest if there is none).
func (s *ProfileService) myDesign(u *userdata.User, t enums.MyDesignType, id string) (*userdata.MyDesign, error) {
	designs, err := s.users.MyDesigns(u.ID, int(t))
	if err != nil {
		return nil, err
	}
	for i := range designs {
		if designs[i].ID == id {
			return &designs[i], nil
		}
	}
	return nil, fmt.Errorf("player %s has no design %q of type %d: %w", u.PlayerID, id, t, ErrBadRequest)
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
	if err := checkNGWords(s.store, "profile/set_name", name); err != nil {
		return dto.ProfileSetNameResponse{}, err
	}
	u.Name = name
	if err := s.users.UpdateUser(u); err != nil {
		return dto.ProfileSetNameResponse{}, err
	}
	return dto.ProfileSetNameResponse{Result: true}, nil
}

// SetComment sets u's profile comment; an empty comment clears it. The
// client checks the length; a comment with an NG word is refused.
func (s *ProfileService) SetComment(u *userdata.User, req *dto.ProfileSetCommentRequest) (dto.ProfileSetCommentResponse, error) {
	if err := checkNGWords(s.store, "profile/set_comment", req.Comment); err != nil {
		return dto.ProfileSetCommentResponse{}, err
	}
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

// GetProfileCard is profile/get_profile_card: the parts of u's profile card.
func (s *ProfileService) GetProfileCard(u *userdata.User) (dto.ProfileGetProfileCardResponse, error) {
	parts, err := s.chosenParts(u, enums.DesignTypeCard)
	return dto.ProfileGetProfileCardResponse{ProfileCardPartsInfo: parts}, err
}

// GetProfileIcon is profile/get_profile_icon: the parts of u's profile icon.
func (s *ProfileService) GetProfileIcon(u *userdata.User) (dto.ProfileGetProfileIconResponse, error) {
	parts, err := s.chosenParts(u, enums.DesignTypeIcon)
	return dto.ProfileGetProfileIconResponse{ProfileIconPartsInfo: parts}, err
}

// GetMyDesignIcon is profile/get_my_design_icon: the parts of one of u's
// icon designs.
func (s *ProfileService) GetMyDesignIcon(u *userdata.User, req *dto.ProfileGetMyDesignIconRequest) (dto.ProfileGetMyDesignIconResponse, error) {
	d, err := s.myDesign(u, enums.DesignTypeIcon, req.DProfileMyDesignsID)
	if err != nil {
		return dto.ProfileGetMyDesignIconResponse{}, err
	}
	return dto.ProfileGetMyDesignIconResponse{ProfileIconPartsInfo: unquoteParts(d.PartsInfo)}, nil
}

// SetProfileCard is profile/set_profile_card: u's card design becomes their
// profile card.
func (s *ProfileService) SetProfileCard(u *userdata.User, req *dto.ProfileSetProfileCardRequest) (dto.ProfileSetProfileCardResponse, error) {
	if err := s.setProfileDesign(u, enums.DesignTypeCard, req.DProfileMyDesignsID); err != nil {
		return dto.ProfileSetProfileCardResponse{}, err
	}
	if err := countMission(s.store, s.users, u, enums.MissionConditionChangeProfileCard); err != nil {
		return dto.ProfileSetProfileCardResponse{}, err
	}
	return dto.ProfileSetProfileCardResponse{Result: true}, nil
}

// SetProfileIcon is profile/set_profile_icon: u's icon design becomes their
// profile icon.
func (s *ProfileService) SetProfileIcon(u *userdata.User, req *dto.ProfileSetProfileIconRequest) (dto.ProfileSetProfileIconResponse, error) {
	if err := s.setProfileDesign(u, enums.DesignTypeIcon, req.DProfileMyDesignsID); err != nil {
		return dto.ProfileSetProfileIconResponse{}, err
	}
	return dto.ProfileSetProfileIconResponse{Result: true}, nil
}

func (s *ProfileService) setProfileDesign(u *userdata.User, t enums.MyDesignType, id string) error {
	err := s.users.SetProfileDesign(u.ID, int(t), id)
	if errors.Is(err, userdata.ErrNotFound) {
		return fmt.Errorf("player %s has no design %q of type %d: %w", u.PlayerID, id, t, ErrBadRequest)
	}
	return err
}

// SetMyDesignName is profile/set_my_design_name: renames one of u's designs.
func (s *ProfileService) SetMyDesignName(u *userdata.User, req *dto.ProfileSetMyDesignNameRequest) (dto.ProfileSetMyDesignNameResponse, error) {
	err := s.users.RenameMyDesign(u.ID, req.DProfileMyDesignsID, req.MyDesignName)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.ProfileSetMyDesignNameResponse{}, fmt.Errorf("player %s has no design %q: %w", u.PlayerID, req.DProfileMyDesignsID, ErrBadRequest)
	}
	return dto.ProfileSetMyDesignNameResponse{Result: err == nil}, err
}

// DeleteMyDesign is profile/delete_my_design: deletes one of u's designs. A
// deleted profile card or icon falls back to the oldest design.
func (s *ProfileService) DeleteMyDesign(u *userdata.User, req *dto.ProfileDeleteMyDesignRequest) (dto.ProfileDeleteMyDesignResponse, error) {
	err := s.users.DeleteMyDesign(u.ID, req.DProfileMyDesignsID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.ProfileDeleteMyDesignResponse{}, fmt.Errorf("player %s has no design %q: %w", u.PlayerID, req.DProfileMyDesignsID, ErrBadRequest)
	}
	return dto.ProfileDeleteMyDesignResponse{Result: err == nil}, err
}

// SetBirthday is profile/set_birthday: saves u's birthday (the date only).
func (s *ProfileService) SetBirthday(u *userdata.User, req *dto.ProfileSetBirthdayRequest) (dto.ProfileSetBirthdayResponse, error) {
	b := req.Birthday.Time
	if b.IsZero() || b.After(time.Now()) {
		return dto.ProfileSetBirthdayResponse{}, fmt.Errorf("profile/set_birthday: birthday %v: %w", b, ErrBadRequest)
	}
	if err := s.users.SetBirthday(u.ID, time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)); err != nil {
		return dto.ProfileSetBirthdayResponse{}, err
	}
	return dto.ProfileSetBirthdayResponse{Result: true}, nil
}

// otherPlayer finds the player a mute or report is about; nobody can mute or
// report themselves.
func (s *ProfileService) otherPlayer(api string, u *userdata.User, playerID string) (*userdata.User, error) {
	target, err := s.userByPlayerID(api, playerID)
	if err != nil {
		return nil, err
	}
	if target.ID == u.ID {
		return nil, fmt.Errorf("%s: player %s is the caller: %w", api, playerID, ErrBadRequest)
	}
	return target, nil
}

// GetMuteList is profile/get_mute_list: the players u muted, in the order
// they were muted.
func (s *ProfileService) GetMuteList(u *userdata.User) (dto.ProfileGetMuteListResponse, error) {
	users, err := s.users.Mutes(u.ID)
	if err != nil {
		return dto.ProfileGetMuteListResponse{}, err
	}
	list := make([]dto.Mute, 0, len(users))
	for _, m := range users {
		list = append(list, dto.Mute{PlayerID: m.PlayerID, PlayerName: m.Name})
	}
	return dto.ProfileGetMuteListResponse{MuteList: list}, nil
}

// SetMute is profile/set_mute: u mutes another player.
func (s *ProfileService) SetMute(u *userdata.User, req *dto.ProfileSetMuteRequest) (dto.ProfileSetMuteResponse, error) {
	target, err := s.otherPlayer("profile/set_mute", u, req.PlayerID)
	if err == nil {
		err = s.users.SetMute(u.ID, target.ID, true)
	}
	return dto.ProfileSetMuteResponse{Result: err == nil}, err
}

// SetMuteCancel is profile/set_mute_cancel: u unmutes another player.
func (s *ProfileService) SetMuteCancel(u *userdata.User, req *dto.ProfileSetMuteCancelRequest) (dto.ProfileSetMuteCancelResponse, error) {
	target, err := s.otherPlayer("profile/set_mute_cancel", u, req.PlayerID)
	if err == nil {
		err = s.users.SetMute(u.ID, target.ID, false)
	}
	return dto.ProfileSetMuteCancelResponse{Result: err == nil}, err
}

// SetReport is profile/set_report: u reports another player. The report is
// only recorded (get_info shows is_report).
func (s *ProfileService) SetReport(u *userdata.User, req *dto.ProfileSetReportRequest) (dto.ProfileSetReportResponse, error) {
	if !req.ReportType.Valid() {
		return dto.ProfileSetReportResponse{}, fmt.Errorf("profile/set_report: report type %d: %w", req.ReportType, ErrBadRequest)
	}
	target, err := s.otherPlayer("profile/set_report", u, req.PlayerID)
	if err == nil {
		err = s.users.Report(u.ID, target.ID, int(req.ReportType))
	}
	return dto.ProfileSetReportResponse{Result: err == nil}, err
}

// UseFanLevelPointStocks is profile/use_fanlevel_point_stocks. The fan
// level point stock is not implemented and always empty (0 / 0, as
// get_fan_level_info says), so any use is refused; using nothing returns the
// season fan levels.
func (s *ProfileService) UseFanLevelPointStocks(u *userdata.User, req *dto.ProfileUseFanLevelPointStocksRequest) (dto.ProfileUseFanLevelPointStocksResponse, error) {
	ids := s.fan.Characters()
	for _, use := range req.UseStockList {
		if use.UseStock < 0 || !slices.Contains(ids, use.CharactersID) {
			return dto.ProfileUseFanLevelPointStocksResponse{}, fmt.Errorf("use_fanlevel_point_stocks: %+v: %w", use, ErrBadRequest)
		}
		if use.UseStock > 0 {
			return dto.ProfileUseFanLevelPointStocksResponse{}, fmt.Errorf("use_fanlevel_point_stocks: %d points for character %d, the stock is empty: %w", use.UseStock, use.CharactersID, ErrBadRequest)
		}
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.ProfileUseFanLevelPointStocksResponse{}, err
	}
	list := make([]dto.SeasonFanLevelInfoList, 0, len(ids))
	for _, id := range ids {
		f := fans[id]
		list = append(list, dto.SeasonFanLevelInfoList{
			CharactersID:         id,
			DSeasonFanLevel:      int64(f.SeasonLevel),
			DSeasonFanExperience: f.SeasonExp,
		})
	}
	return dto.ProfileUseFanLevelPointStocksResponse{SeasonFanLevelInfoList: list}, nil
}
