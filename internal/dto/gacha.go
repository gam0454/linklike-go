package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type GachaGetSeriesListResponse struct {
	GachaSeriesList                        []GachaSeries          `json:"gacha_series_list"`
	ConvertExchangePointList               []ConvertExchangePoint `json:"convert_exchange_point_list"`
	SelectTicketSeriesList                 []SelectTicketSeries   `json:"select_ticket_series_list"`
	ExpiredLimitedGachaTicketIDConfirmList []int                  `json:"expired_limited_gacha_ticket_id_confirm_list"`
}

type GachaSeries struct {
	GachaSeriesID                        int        `json:"gacha_series_id"`
	UserExchangePointNum                 int        `json:"user_exchange_point_num"`
	UserSeriesExecCount                  int        `json:"user_series_exec_count"`
	ReceivedGachaPrizeList               []int64    `json:"received_gacha_prize_list"`
	UserSingleTicketNum                  int        `json:"user_single_ticket_num"`
	UserConsectiveTicketNum              int        `json:"user_consective_ticket_num"`
	IsSingleEnable                       bool       `json:"is_single_enable"`
	IsConsectiveEnable                   bool       `json:"is_consective_enable"`
	IsPaidEnable                         bool       `json:"is_paid_enable"`
	SingleCampaignID                     int        `json:"single_campaign_id"`
	ConsectiveCampaignID                 int        `json:"consective_campaign_id"`
	RemainingSingleCampaignCount         int        `json:"remaining_single_campaign_count"`
	RemainingConsectiveCampaignCount     int        `json:"remaining_consective_campaign_count"`
	RemainingLimitedGachaCount           int        `json:"remaining_limited_gacha_count"`
	RemainingLimitedConsectiveGachaCount int        `json:"remaining_limited_consective_gacha_count"`
	RemainingLimitedPaidGachaCount       int        `json:"remaining_limited_paid_gacha_count"`
	CardList                             []int      `json:"card_list"`
	TimeLimitGachaEndTime                *time.Time `json:"time_limit_gacha_end_time"`
	RemainingRotationCount               int        `json:"remaining_rotation_count"`
}

type ConvertExchangePoint struct {
	ExchangePointID      int            `json:"exchange_point_id"`
	UserExchangePointNum int            `json:"user_exchange_point_num"`
	ConvertItemType      enums.ItemType `json:"convert_item_type"`
	ConvertItemID        int            `json:"convert_item_id"`
	ConvertItemNumBefore int            `json:"convert_item_num_before"`
	ConvertItemNumAfter  int            `json:"convert_item_num_after"`
}

type SelectTicketSeries struct {
	SelectTicketSeriesID  int  `json:"select_ticket_series_id"`
	UserExchangeTicketNum int  `json:"user_exchange_ticket_num"`
	IsSaleSelectTicket    bool `json:"is_sale_select_ticket"`
}

type GachaGetHistoryResponse struct {
	GachaResultHistoryList []GachaResultHistory `json:"gacha_result_history_list"`
}

type GachaResultHistory struct {
	GachaSeriesID              int                      `json:"gacha_series_id"`
	GachaDateTime              time.Time                `json:"gacha_date_time"`
	GachaPriceType             enums.GachaPriceType     `json:"gacha_price_type"`
	GachaPriceNum              int64                    `json:"gacha_price_num"`
	GachaResultHistoryInfoList []GachaResultHistoryInfo `json:"gacha_result_history_info_list"`
}

type GachaResultHistoryInfo struct {
	OrderID                     int64                     `json:"order_id"`
	CardDatasID                 int                       `json:"card_datas_id"`
	GachaBonusResultHistoryList []GachaBonusResultHistory `json:"gacha_bonus_result_history_list"`
}

type GachaBonusResultHistory struct {
	ItemType enums.ItemType `json:"item_type"`
	ItemID   int            `json:"item_id"`
	ItemNum  int            `json:"item_num"`
}

type GachaGetGuaranteePointListRequest struct {
	ExchangePointID int `json:"exchange_point_id"`
	GachaSeriesID   int `json:"gacha_series_id"`
}

type GachaGetGuaranteePointListResponse struct {
	ExchangeItemList []GachaGuaranteePointExchangeItem `json:"exchange_item_list"`
}

type GachaGuaranteePointExchangeItem struct {
	ExchangePointRateID  int  `json:"exchange_point_rate_id"`
	RemainingExchangeNum int  `json:"remaining_exchange_num"`
	IsHaving             bool `json:"is_having"`
}

type GachaSetGuaranteePointExchangeRequest struct {
	ExchangePointRateID int `json:"exchange_point_rate_id"`
}

// GachaReceiptResponse is the response of set_guarantee_point_exchange and
// set_select_ticket_exchange.
type GachaReceiptResponse struct {
	ReceiptItems []GachaReceiptItem `json:"receipt_items"`
}

type GachaReceiptItem struct {
	GetItemType enums.ItemType `json:"get_item_type"`
	GetID       int            `json:"get_id"`
	GetNum      int64          `json:"get_num"`
	IsNew       bool           `json:"is_new"`
}

type GachaSetSelectTicketExchangeRequest struct {
	SelectTicketExchangeRateID int64 `json:"select_ticket_exchange_rate_id"`
}

type GachaSetPrizeReceiveRequest struct {
	GachaSeriesID int   `json:"gacha_series_id"`
	GachaPrizeID  int64 `json:"gacha_prize_id"`
}

type GachaSetPrizeReceiveResponse struct {
	Result bool `json:"result"`
}

type GachaGetExchangeCardListRequest struct {
	ExchangeType enums.GachaExchangeType `json:"exchange_type"`
	ExchangeID   int                     `json:"exchange_id"`
}

type GachaGetExchangeCardListResponse struct {
	ExchangeCardList []GachaExchangeCard `json:"exchange_card_list"`
}

type GachaExchangeCard struct {
	CardDatasID int    `json:"card_datas_id"`
	CardRarity  string `json:"card_rarity"`
	CardName    string `json:"card_name"`
}

type GachaGetExchangeCardHavingListResponse struct {
	ExchangeCardList []GachaExchangeCardHavingInfo `json:"exchange_card_list"`
}

type GachaExchangeCardHavingInfo struct {
	CardDatasID int    `json:"card_datas_id"`
	CardRarity  string `json:"card_rarity"`
	CardName    string `json:"card_name"`
	IsHaving    bool   `json:"is_having"`
}

type GachaConfirmTicketExpiredTimeRequest struct {
	GachaTicketID     int   `json:"gacha_ticket_id"`
	IsConfirmDisabled *bool `json:"is_confirm_disabled"`
}

type GetSelectCardListResponse struct {
	Cards            []SelectCard   `json:"cards"`
	SelectTicketList []SelectTicket `json:"select_ticket_list"`
}

type SelectCard struct {
	Rarity      string `json:"rarity"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Limited     string `json:"limited"`
	Quantity    int    `json:"quantity"`
}

type SelectTicket struct {
	ExchangeTicketName string       `json:"exchange_ticket_name"`
	Cards              []SelectCard `json:"cards"`
}

type GachaSetPurchaseRequest struct {
	GachaSeriesID        int                        `json:"gacha_series_id"`
	GachaSetPurchaseType enums.GachaSetPurchaseType `json:"gacha_set_purchase_type"`
	CampaignID           int                        `json:"campaign_id,omitempty"`
}

type GachaSetPurchaseResponse struct {
	GachaResultList         []GachaResult       `json:"gacha_result_list"`
	GachaGuaranteePoint     GachaGuaranteePoint `json:"gacha_guarantee_point"`
	GachaBonusResultList    []GachaBonusResult  `json:"gacha_bonus_result_list"`
	UserSingleTicketNum     int                 `json:"user_single_ticket_num"`
	UserConsectiveTicketNum int                 `json:"user_consective_ticket_num"`
	GachaCampaignInfoList   []GachaCampaignInfo `json:"gacha_campaign_info_list"`
	GachaSeriesList         []GachaSeries       `json:"gacha_series_list"`
}

type GachaResult struct {
	OrderID                  int   `json:"order_id"`
	CardDatasID              int   `json:"card_datas_id"`
	IsNew                    bool  `json:"is_new"`
	CoinNum                  int64 `json:"coin_num"`
	MaterialLimitbreakItemID int   `json:"material_limitbreak_item_id"`
	MaterialLimitbreakNum    int   `json:"material_limitbreak_num"`
}

type GachaGuaranteePoint struct {
	ExchangePointID             int   `json:"exchange_point_id"`
	UserGuaranteePointNumBefore int64 `json:"user_guarantee_point_num_before"`
	UserGuaranteePointNumAfter  int64 `json:"user_guarantee_point_num_after"`
}

type GachaBonusResult struct {
	OrderID                  int                    `json:"order_id"`
	Grade                    int                    `json:"grade"`
	GachaBonusItemResultList []GachaBonusItemResult `json:"gacha_bonus_item_result_list"`
}

type GachaBonusItemResult struct {
	ItemType enums.ItemType `json:"item_type"`
	ItemID   int            `json:"item_id"`
	ItemNum  int            `json:"item_num"`
}

type GachaCampaignInfo struct {
	GachaSeriesID                    int `json:"gacha_series_id"`
	SingleCampaignID                 int `json:"single_campaign_id"`
	ConsectiveCampaignID             int `json:"consective_campaign_id"`
	RemainingSingleCampaignCount     int `json:"remaining_single_campaign_count"`
	RemainingConsectiveCampaignCount int `json:"remaining_consective_campaign_count"`
}

type GachaGetLotteryChanceRequest struct {
	GachaSeriesID int `json:"gacha_series_id"`
}

type GachaGetLotteryChanceResponse struct {
	GachaProbList      []GachaProb      `json:"gacha_prob_list"`
	GachaBonusProbList []GachaBonusProb `json:"gacha_bonus_prob_list"`
}

type GachaProb struct {
	Title               string            `json:"title"`
	GachaProbRarityList []GachaProbRarity `json:"gacha_prob_rarity_list"`
	GachaProbCardList   []GachaProbCard   `json:"gacha_prob_card_list"`
}

type GachaProbRarity struct {
	Rarity string `json:"rarity"`
	Prob   int    `json:"prob"`
}

type GachaProbCard struct {
	CardDatasID int    `json:"card_datas_id"`
	CardRarity  string `json:"card_rarity"`
	CardName    string `json:"card_name"`
	Prob        int    `json:"prob"`
	OrderID     int    `json:"order_id"`
}

type GachaBonusProb struct {
	Title          string       `json:"title"`
	GachaBonusList []GachaBonus `json:"gacha_bonus_list"`
}

type GachaBonus struct {
	Grade              int              `json:"grade"`
	Prob               int              `json:"prob"`
	GachaBonusItemList []GachaBonusItem `json:"gacha_bonus_item_list"`
}

type GachaBonusItem struct {
	ItemType enums.ItemType `json:"item_type"`
	ItemID   int            `json:"item_id"`
	ItemName string         `json:"item_name"`
	ItemNum  int            `json:"item_num"`
}

// GetGachaDetailResponse is the gacha detail page (webview).
type GetGachaDetailResponse struct {
	Title       string `json:"title"`
	Giftless    *bool  `json:"giftless"`
	Paidlimited *bool  `json:"paidlimited"`
	Notice      string `json:"notice"`
	Rates       []Rate `json:"rates"`
}

// Rate is the odds of draws min to max of a play.
type Rate struct {
	Min      int          `json:"min"`
	Max      int          `json:"max"`
	Rarities []RarityOdds `json:"rarities"`
	Cards    []CardOdds   `json:"cards"`
	Items    []ItemOdds   `json:"items"`
}

type RarityOdds struct {
	Name string `json:"name"`
	Odds int    `json:"odds"`
}

type CardOdds struct {
	Rarity      string `json:"rarity"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Pickup      *bool  `json:"pickup"`
	Limited     string `json:"limited"`
	Odds        int    `json:"odds"`
}

type ItemOdds struct {
	Rank     int    `json:"rank"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Odds     int    `json:"odds"`
}
