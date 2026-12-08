package enums

// ItemCategory is the tab an item is listed under (items.tsv item_category).
type ItemCategory int

const (
	ItemCategoryNotMentioned    ItemCategory = 0
	ItemCategorySchoolIdolStage ItemCategory = 1
	ItemCategoryGift            ItemCategory = 2
	ItemCategoryEtc             ItemCategory = 3
)

// AllItemCategories lists every value in declaration order.
var AllItemCategories = []ItemCategory{ItemCategoryNotMentioned, ItemCategorySchoolIdolStage, ItemCategoryGift, ItemCategoryEtc}

// Valid reports whether e is one of the defined values.
func (e ItemCategory) Valid() bool { return oneOf(int(e), 0, 1, 2, 3) }

// Rarity is an item or card rarity.
type Rarity int

const (
	RarityC   Rarity = 1
	RarityUC  Rarity = 2
	RarityR   Rarity = 3
	RaritySR  Rarity = 4
	RarityUR  Rarity = 5
	RarityLR  Rarity = 7
	RarityDR  Rarity = 8
	RarityBR  Rarity = 9
	RarityMR  Rarity = 93
	RarityMSR Rarity = 94
	RarityMUR Rarity = 95
	RarityMBR Rarity = 99
)

// Valid reports whether e is one of the defined values.
func (e Rarity) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5, 7, 8, 9, 93, 94, 95, 99) }
