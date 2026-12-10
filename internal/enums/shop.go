package enums

// ShopType is a shop of the shop menu (shops.tsv ShopType).
type ShopType int

const (
	ShopTypeJewel                ShopType = 1
	ShopTypeGift                 ShopType = 2
	ShopTypeItemExchange         ShopType = 3
	ShopTypeGachaExchange        ShopType = 4
	ShopTypeMembership           ShopType = 5
	ShopTypeItemStore            ShopType = 6
	ShopTypeGpPrizeExchange      ShopType = 7
	ShopTypeSelectTicketExchange ShopType = 8
	ShopTypeStickerExchange      ShopType = 9
	ShopTypeSiscaStore           ShopType = 10
)

// MembershipStatus is what a membership purchase did.
type MembershipStatus int

const (
	MembershipStatusJoin     MembershipStatus = 1
	MembershipStatusContinue MembershipStatus = 2
)

// ContractState is the state of a membership subscription.
type ContractState int

const (
	ContractStateNull        ContractState = -1
	ContractStateCancelling  ContractState = 0
	ContractStateContracting ContractState = 1
	ContractStatePending     ContractState = 2
	ContractStatePausing     ContractState = 3
)

// ItemStoreViewType is how an item store product shows an item.
type ItemStoreViewType int

const (
	ItemStoreViewTypeNoView             ItemStoreViewType = 0
	ItemStoreViewTypeSelectTicket       ItemStoreViewType = 1
	ItemStoreViewTypeLimitedGachaTicket ItemStoreViewType = 2
)
