package service

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type CollectionService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewCollectionService(store *gamedata.Store, users userdata.Store) *CollectionService {
	return &CollectionService{store: store, users: users}
}

// GetMusicList lists every song of musics.tsv (masterdata order) with u's
// play count and latest play time from the collection music player; songs
// never played have 0 and the zero time. Mastery is not tracked yet.
func (s *CollectionService) GetMusicList(u *userdata.User) (dto.GetMusicListResponse, error) {
	plays, err := s.users.MusicPlays(u.ID)
	if err != nil {
		return dto.GetMusicListResponse{}, err
	}
	musics := s.store.Musics.Values()
	out := make([]dto.GetMusicListResponseMusicInfoListInner, 0, len(musics))
	for _, m := range musics {
		p := plays[m.ID]
		out = append(out, dto.GetMusicListResponseMusicInfoListInner{
			MusicsID:       m.ID,
			PlayCount:      p.PlayCount,
			LatestPlayTime: p.LatestPlayAt,
		})
	}
	return dto.GetMusicListResponse{MusicInfoList: out}, nil
}

// SetMusicPlay counts one play of a song in the collection music player.
func (s *CollectionService) SetMusicPlay(u *userdata.User, req *dto.SetMusicPlayRequest) (dto.SetMusicPlayResponse, error) {
	if _, ok := s.store.Musics.Get(req.MusicsID); !ok {
		return dto.SetMusicPlayResponse{}, fmt.Errorf("unknown musics_id %d: %w", req.MusicsID, ErrBadRequest)
	}
	if err := s.users.AddMusicPlay(u.ID, req.MusicsID); err != nil {
		return dto.SetMusicPlayResponse{}, err
	}
	return dto.SetMusicPlayResponse{Result: true}, nil
}

// GetStickerList lists every sticker shown before it is owned plus those
// u owns, by priority then id like the official server, with u's progress
// toward each.
func (s *CollectionService) GetStickerList(u *userdata.User) (dto.GetStickerListResponse, error) {
	now := time.Now()
	progress, err := stickerProgressOf(s.store, s.users, u)
	if err != nil {
		return dto.GetStickerListResponse{}, err
	}
	if err := grantEarnedStickers(s.store, s.users, u, progress, now); err != nil {
		return dto.GetStickerListResponse{}, err
	}
	owned, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.GetStickerListResponse{}, err
	}
	var list []*gamedata.StickersRecord
	for _, st := range s.store.Stickers.Values() {
		if _, ok := owned[st.ID]; ok || st.IsVisibleOnlyPossess == 0 {
			list = append(list, st)
		}
	}
	slices.SortStableFunc(list, func(a, b *gamedata.StickersRecord) int {
		return cmp.Or(cmp.Compare(a.Priority, b.Priority), cmp.Compare(a.ID, b.ID))
	})
	out := make([]dto.StickerInfo, 0, len(list))
	for _, st := range list {
		o, isOwned := owned[st.ID]
		num := stickerRequirementNum(st)
		info := dto.StickerInfo{
			StickersID: st.ID,
			// CategoryType/CategoryName use the lenient fromInt(): unknown => null.
			// The sticker master enum value is re-interpreted as the API CategoryName
			// by value, exactly like the Java code did.
			CategoryType:        enums.CategoryTypeFromInt(st.CategoryType),
			CategoryName:        enums.CategoryNameFromInt(int(st.CategoryName)),
			Name:                st.Name,
			Text:                st.Text,
			CharacterID:         st.CharactersID,
			IsVariant:           st.IsVariant,
			SeasonID:            st.SeasonID,
			RequirementText:     st.RequirementText,
			RequirementNum:      num,
			RequirementProgress: min(progress(st), num),
			IsOwned:             isOwned,
		}
		if isOwned {
			info.RequirementProgress = num // owned => requirement met
			t := util.FormatUTC(o.CreatedAt)
			info.CreateTime = &t
		}
		out = append(out, info)
	}
	return dto.GetStickerListResponse{StickerInfoList: out}, nil
}

func (s *CollectionService) GetGallaryList() (dto.GetGallaryListResponse, error) {
	comics := s.store.Comics.Values()
	out := make([]dto.GetGallaryListResponseGallaryInfoListInner, 0, len(comics))
	for _, c := range comics {
		out = append(out, dto.GetGallaryListResponseGallaryInfoListInner{ComicsID: c.ID, Name: c.Name})
	}
	return dto.GetGallaryListResponse{GallaryInfoList: out}, nil
}

// unitCardMembers are the characters whose collections also list the cards
// of a unit character: the official collections of 1054 錦上マイカ and 1055
// 令沢葵 both listed B.G.P. 撮影係 (character 1053 マイカ＆葵), which no
// masterdata table ties to them.
var unitCardMembers = map[int][]int{1053: {1054, 1055}}

// GetCharacterInfo lists the character's collection, as officially: the
// cards u owns (at their current stage, by card id) that are the
// character's, that the character can wear as a side style (cardseries.tsv
// SideStyleSettingCharacterID) or, for a unit character's card, whose unit
// the character is in (unitCardMembers). Voices are all open; movies open
// with the card's trainings. No card gives a null list.
func (s *CollectionService) GetCharacterInfo(u *userdata.User, req *dto.GetCharacterInfoRequest) (dto.GetCharacterInfoResponse, error) {
	character := s.store.Character(req.CharacterID)
	if character == nil {
		return dto.GetCharacterInfoResponse{}, fmt.Errorf("unknown character_id %d: %w", req.CharacterID, ErrBadRequest)
	}
	owned, err := s.users.Cards(u.ID)
	if err != nil {
		return dto.GetCharacterInfoResponse{}, err
	}
	seen := map[int]bool{}
	var cards []*gamedata.CardDatasRecord
	for _, c := range owned {
		card := s.store.CardData(c.CardDatasID)
		if card == nil || seen[card.ID] || !s.inCollection(card, character.ID) {
			continue
		}
		seen[card.ID] = true
		cards = append(cards, card)
	}
	slices.SortFunc(cards, func(a, b *gamedata.CardDatasRecord) int { return cmp.Compare(a.ID, b.ID) })
	var list []dto.CardInfo
	for _, card := range cards {
		list = append(list, dto.CardInfo{
			CardDatasID: card.ID,
			VoiceList:   voiceDataToRows(s.store.StyleVoices[card.CardSeriesID]),
			MovieList:   movieDataToRows(s.store.StyleMovies[card.CardSeriesID], s.trainings(card)),
		})
	}
	return dto.GetCharacterInfoResponse{
		CollectionCharacterInfo: dto.CollectionCharacterInfo{
			CharacterID:            character.ID,
			NameLast:               character.NameLast,
			NameFirst:              character.NameFirst,
			LatinAlphabetNameLast:  character.LatinAlphabetNameLast,
			LatinAlphabetNameFirst: character.LatinAlphabetNameFirst,
			CharacterVoice:         character.CharacterVoice,
			ThemeColor:             character.ThemeColor,
			CardList:               list,
		},
	}, nil
}

// inCollection tells whether card is listed in characterID's collection.
func (s *CollectionService) inCollection(card *gamedata.CardDatasRecord, characterID int) bool {
	if card.CharactersID == characterID || slices.Contains(unitCardMembers[card.CharactersID], characterID) {
		return true
	}
	se, ok := s.store.CardSeries.Get(card.CardSeriesID)
	if !ok || se.SideStyleSettingCharacterID == "" {
		return false
	}
	for _, id := range strings.Split(se.SideStyleSettingCharacterID, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(id)); err == nil && n == characterID {
			return true
		}
	}
	return false
}

// trainings is how many times card was trained: its evolution counted
// from its series' first stage (rarity 8 cards, for one, start at the
// first evolution).
func (s *CollectionService) trainings(card *gamedata.CardDatasRecord) int {
	se, ok := s.store.CardSeries.Get(card.CardSeriesID)
	if !ok {
		return card.EvolveTimes
	}
	for _, id := range []int{se.Evolution0ID, se.Evolution1ID, se.Evolution2ID, se.Evolution3ID, se.Evolution4ID} {
		if first := s.store.CardData(id); id != 0 && first != nil {
			return card.EvolveTimes - first.EvolveTimes
		}
	}
	return card.EvolveTimes
}

// voiceDataToRows lists a card's voices, all open (officially even on an
// untrained card); none is an empty list.
func voiceDataToRows(voices []*gamedata.StyleVoicesRecord) []dto.VoiceData {
	out := make([]dto.VoiceData, 0, len(voices))
	for _, v := range voices {
		out = append(out, dto.VoiceData{VoicesID: v.ID, Priority: int64(v.Priority), IsOpened: true})
	}
	return out
}

// movieDataToRows lists a card's movies: on obtaining it (type 1) always
// open, the first and second training's (types 2 and 3) open once trained
// that often, as in every official collection captured.
func movieDataToRows(movies []*gamedata.StyleMoviesRecord, trainings int) []dto.MovieData {
	if movies == nil {
		return nil
	}
	out := make([]dto.MovieData, 0, len(movies))
	for _, m := range movies {
		out = append(out, dto.MovieData{MoviesID: m.ID, Priority: 1, IsOpened: m.MovieType <= trainings+1})
	}
	return out
}
