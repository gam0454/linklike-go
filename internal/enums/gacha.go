package enums

// GachaSetPurchaseType is how a gacha is played.
type GachaSetPurchaseType int

const (
	GachaSetPurchaseTypeSingle           GachaSetPurchaseType = 1
	GachaSetPurchaseTypeConsective       GachaSetPurchaseType = 2
	GachaSetPurchaseTypePaidSiscaOnly    GachaSetPurchaseType = 3
	GachaSetPurchaseTypeSingleTicket     GachaSetPurchaseType = 4
	GachaSetPurchaseTypeConsectiveTicket GachaSetPurchaseType = 5
)

// GachaPriceType is what a gacha play was paid with.
type GachaPriceType int

const (
	GachaPriceTypePaidJewel     GachaPriceType = 1
	GachaPriceTypeAllJewel      GachaPriceType = 2
	GachaPriceTypeCommonTicket  GachaPriceType = 3
	GachaPriceTypeLimitedTicket GachaPriceType = 4
)

// GachaExchangeType is what a gacha card exchange is paid with.
type GachaExchangeType int

const (
	GachaExchangeTypeGuaranteePoint GachaExchangeType = 1
	GachaExchangeTypeSelectTicket   GachaExchangeType = 2
)
