package service

import (
	"fmt"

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

// GetStickerList lists the stickers u owns, in masterdata order.
func (s *CollectionService) GetStickerList(u *userdata.User) (dto.GetStickerListResponse, error) {
	owned, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.GetStickerListResponse{}, err
	}
	out := make([]dto.StickerInfo, 0, len(owned))
	for _, st := range s.store.Stickers.Values() {
		o, ok := owned[st.ID]
		if !ok {
			continue
		}
		out = append(out, dto.StickerInfo{
			StickersID: st.ID,
			// CategoryType/CategoryName use the lenient fromInt(): unknown => null.
			// The sticker master enum value is re-interpreted as the API CategoryName
			// by value, exactly like the Java code did.
			CategoryType:               enums.CategoryTypeFromInt(st.CategoryType),
			CategoryName:               enums.CategoryNameFromInt(int(st.CategoryName)),
			Name:                       st.Name,
			Text:                       st.Text,
			CharacterID:                st.CharactersID,
			IsVariant:                  st.IsVariant,
			SeasonID:                   st.SeasonID,
			RequirementText:            st.RequirementText,
			RequirementNum:             int64(st.RequirementValue),
			RequirementProgress:        int64(st.RequirementValue), // owned => requirement met
			VariantRequirementText:     "",
			VariantRequirementNum:      0,
			VariantRequirementProgress: 0,
			IsOwned:                    true,
			IsAvailableVariant:         false,
			CreateTime:                 util.FormatUTC(o.CreatedAt),
		})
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

func (s *CollectionService) GetCharacterInfo(req *dto.GetCharacterInfoRequest) (dto.GetCharacterInfoResponse, error) {
	character := s.store.Character(req.CharacterID)
	if character == nil {
		return dto.GetCharacterInfoResponse{}, fmt.Errorf("unknown character_id %d", req.CharacterID)
	}

	// distinct center_skill_series_id of this character's cards, in card order
	seen := map[int]bool{}
	ids := []int{}
	for _, card := range s.store.CardDatas.Values() {
		if card.CharactersID != character.ID {
			continue
		}
		if !seen[card.CenterSkillSeriesID] {
			seen[card.CenterSkillSeriesID] = true
			ids = append(ids, card.CenterSkillSeriesID)
		}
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
			CardList:               cardInfoToRows(s.store, ids),
		},
	}, nil
}

func voiceDataToRows(voices []*gamedata.StyleVoicesRecord) []dto.VoiceData {
	if voices == nil {
		return nil // Java returned null => JSON null
	}
	out := make([]dto.VoiceData, 0, len(voices))
	for _, v := range voices {
		out = append(out, dto.VoiceData{VoicesID: v.ID, Priority: int64(v.Priority), IsOpened: true})
	}
	return out
}

func movieDataToRows(movies []*gamedata.StyleMoviesRecord) []dto.MovieData {
	if movies == nil {
		return nil // Java returned null => JSON null
	}
	out := make([]dto.MovieData, 0, len(movies))
	for _, m := range movies {
		out = append(out, dto.MovieData{MoviesID: m.ID, Priority: 1, IsOpened: true})
	}
	return out
}

// cardInfoToRows mirrors CardInfo.toRows(List<Integer>): the style voices and
// movies are looked up with value/10 (as in the Java source).
func cardInfoToRows(store *gamedata.Store, values []int) []dto.CardInfo {
	out := make([]dto.CardInfo, 0, len(values))
	for _, v := range values {
		out = append(out, dto.CardInfo{
			CardDatasID: v,
			VoiceList:   voiceDataToRows(store.StyleVoices[v/10]),
			MovieList:   movieDataToRows(store.StyleMovies[v/10]),
		})
	}
	return out
}
