package dto

// StageDeck is a school idol stage deck (Deck in the client).
type StageDeck struct {
	DDeckDatasID      string           `json:"d_deck_datas_id,omitempty"`
	DeckName          string           `json:"deck_name,omitempty"`
	DeckNo            int64            `json:"deck_no,omitempty"`
	GenerationsID     int              `json:"generations_id,omitempty"`
	AceCard           string           `json:"ace_card,omitempty"`
	DeckCardsList     []StageDeckCards `json:"deck_cards_list,omitempty"`
	IsChangeDeckCards *bool            `json:"is_change_deck_cards,omitempty"`
	GradeBonusValue   int              `json:"grade_bonus_value,omitempty"`
}

// StageDeckCards is a deck slot (DeckCards in the client).
type StageDeckCards struct {
	DDeckCardsID                    string `json:"d_deck_cards_id,omitempty"`
	DCardDatasID                    string `json:"d_card_datas_id,omitempty"`
	GradeCardBonusValue             int    `json:"grade_card_bonus_value,omitempty"`
	GradeCardBonusLimitUp           int    `json:"grade_card_bonus_limit_up,omitempty"`
	SlotNo                          int64  `json:"slot_no"`
	SideStyle1DCardDatasID          string `json:"side_style1_d_card_datas_id,omitempty"`
	SideStyle1GradeCardBonusValue   int    `json:"side_style1_grade_card_bonus_value,omitempty"`
	SideStyle1GradeCardBonusLimitUp int    `json:"side_style1_grade_card_bonus_limit_up,omitempty"`
	SideStyle2DCardDatasID          string `json:"side_style2_d_card_datas_id,omitempty"`
	SideStyle2GradeCardBonusValue   int    `json:"side_style2_grade_card_bonus_value,omitempty"`
	SideStyle2GradeCardBonusLimitUp int    `json:"side_style2_grade_card_bonus_limit_up,omitempty"`
}

type RentalDeck struct {
	RentalDeckID        int               `json:"rental_deck_id"`
	RentalDeckCardsList []RentalDeckCards `json:"rental_deck_cards_list"`
	GradeBonusValue     int               `json:"grade_bonus_value"`
	IsReleased          bool              `json:"is_released"`
}

type RentalDeckCards struct {
	RentalDeckCardID                int `json:"rental_deck_card_id"`
	GradeCardBonusValue             int `json:"grade_card_bonus_value"`
	GradeCardBonusLimitUp           int `json:"grade_card_bonus_limit_up"`
	SideStyle1GradeCardBonusValue   int `json:"side_style1_grade_card_bonus_value"`
	SideStyle1GradeCardBonusLimitUp int `json:"side_style1_grade_card_bonus_limit_up"`
	SideStyle2GradeCardBonusValue   int `json:"side_style2_grade_card_bonus_value"`
	SideStyle2GradeCardBonusLimitUp int `json:"side_style2_grade_card_bonus_limit_up"`
}

type RentalCardData struct {
	RentalCardDatasID int64          `json:"rental_card_datas_id"`
	CardParameters    CardParameters `json:"card_parameters"`
	CharacterBonus    CharacterBonus `json:"character_bonus"`
}

type DeckGetListResponse struct {
	DeckList           []StageDeck      `json:"deck_list"`
	UserCardDataList   []UserCardData   `json:"user_card_data_list"`
	RentalDeckList     []RentalDeck     `json:"rental_deck_list"`
	RentalCardDataList []RentalCardData `json:"rental_card_data_list"`
}

type DeckGetCardListRequest struct {
	GenerationsID     int    `json:"generations_id"`
	MainDCardDatasID  string `json:"main_d_card_datas_id"`
	Side1DCardDatasID string `json:"side1_d_card_datas_id"`
	Side2DCardDatasID string `json:"side2_d_card_datas_id"`
	MemberOrder       int64  `json:"member_order"`
}

type DeckGetCardListResponse struct {
	UserCardDataList  []UserCardData `json:"user_card_data_list"`
	MainDCardDatasID  string         `json:"main_d_card_datas_id"`
	Side1DCardDatasID string         `json:"side1_d_card_datas_id"`
	Side2DCardDatasID string         `json:"side2_d_card_datas_id"`
}

type DeckModifyDeckListRequest struct {
	ModifyDeckList []StageDeck `json:"modify_deck_list"`
}

type DeckModifyDeckListResponse struct {
	DeckList []StageDeck `json:"deck_list"`
}

type DeckRemoveSideStyleRequest struct {
	DDeckCardsID string `json:"d_deck_cards_id"`
	SideStyleNo  int64  `json:"side_style_no"`
}

type DeckSetCopyDeckRequest struct {
	DDeckDatasID string `json:"d_deck_datas_id"`
	DeckNo       int64  `json:"deck_no"`
}

type DeckSetCreateRequest struct {
	DeckData StageDeck `json:"deck_data"`
}

type DeckSetDeleteRequest struct {
	DDeckDatasID string `json:"d_deck_datas_id"`
}

type DeckSetPositionRequest struct {
	DDeckDatasID string `json:"d_deck_datas_id"`
	PositionID   int64  `json:"position_id"`
	SlotNo       int64  `json:"slot_no"`
}

type DeckSetSideStyleRequest struct {
	DDeckCardsID string `json:"d_deck_cards_id"`
	DUserCardsID string `json:"d_user_cards_id"`
	SideStyleNo  int64  `json:"side_style_no"`
}

// DeckResultResponse is the {result} body of the deck changes.
type DeckResultResponse struct {
	Result bool `json:"result"`
}
