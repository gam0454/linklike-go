package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type GetCharacterInfoRequest struct {
	CharacterID int `json:"character_id"`
}

type GetGallaryListResponseGallaryInfoListInner struct {
	ComicsID int    `json:"comics_id"`
	Name     string `json:"name"`
}

type GetGallaryListResponse struct {
	GallaryInfoList []GetGallaryListResponseGallaryInfoListInner `json:"gallary_info_list"`
}

type StickerInfo struct {
	StickersID                 int                 `json:"stickers_id"`
	CategoryType               *enums.CategoryType `json:"category_type"`
	CategoryName               *enums.CategoryName `json:"category_name"`
	Name                       string              `json:"name"`
	Text                       string              `json:"text"`
	CharacterID                int                 `json:"character_id"`
	IsVariant                  int                 `json:"is_variant"`
	SeasonID                   int                 `json:"season_id"`
	RequirementText            string              `json:"requirement_text"`
	RequirementNum             int64               `json:"requirement_num"`
	RequirementProgress        int64               `json:"requirement_progress"`
	VariantRequirementText     string              `json:"variant_requirement_text"`
	VariantRequirementNum      int64               `json:"variant_requirement_num"`
	VariantRequirementProgress int64               `json:"variant_requirement_progress"`
	IsOwned                    bool                `json:"is_owned"`
	IsAvailableVariant         bool                `json:"is_available_variant"`
	// CreateTime is pre-formatted as yyyy-MM-dd'T'HH:mm:ss'Z' (UTC); null
	// for a sticker not owned.
	CreateTime *string `json:"create_time"`
}

type GetStickerListResponse struct {
	StickerInfoList []StickerInfo `json:"sticker_info_list"`
}

type VoiceData struct {
	VoicesID int   `json:"voices_id"`
	Priority int64 `json:"priority"`
	IsOpened bool  `json:"is_opened"`
}

type MovieData struct {
	MoviesID int  `json:"movies_id"`
	Priority int  `json:"priority"`
	IsOpened bool `json:"is_opened"`
}

type CardInfo struct {
	CardDatasID int         `json:"card_datas_id"`
	VoiceList   []VoiceData `json:"voice_list"` // nil => null (no voices for series)
	MovieList   []MovieData `json:"movie_list"` // nil => null (no movies for series)
}

type CollectionCharacterInfo struct {
	CharacterID            int        `json:"character_id"`
	NameLast               string     `json:"name_last"`
	NameFirst              string     `json:"name_first"`
	LatinAlphabetNameLast  string     `json:"latin_alphabet_name_last"`
	LatinAlphabetNameFirst string     `json:"latin_alphabet_name_first"`
	CharacterVoice         string     `json:"character_voice"`
	ThemeColor             string     `json:"theme_color"`
	CardList               []CardInfo `json:"card_list"`
}

type GetCharacterInfoResponse struct {
	CollectionCharacterInfo CollectionCharacterInfo `json:"collection_character_info"`
}

type GetMusicListResponseMusicInfoListInner struct {
	MusicsID       int       `json:"musics_id"`
	IsMastery      bool      `json:"is_mastery"`
	PlayCount      int64     `json:"play_count"`
	LatestPlayTime time.Time `json:"latest_play_time"`
}

type GetMusicListResponse struct {
	MusicInfoList []GetMusicListResponseMusicInfoListInner `json:"music_info_list"`
}

type SetMusicPlayRequest struct {
	MusicsID int `json:"musics_id"`
}

type SetMusicPlayResponse struct {
	Result bool `json:"result"`
}
