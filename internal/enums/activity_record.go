package enums

type AdvWatchableStatus int

const (
	AdvWatchableStatusAble             AdvWatchableStatus = 1
	AdvWatchableStatusDisableLowLevel  AdvWatchableStatus = 2
	AdvWatchableStatusDisableLastPart  AdvWatchableStatus = 3
	AdvWatchableStatusUndisclosed      AdvWatchableStatus = 4
	AdvWatchableStatusFinished         AdvWatchableStatus = 5
	AdvWatchableStatusLocked           AdvWatchableStatus = 6
	AdvWatchableStatusTargetPartLocked AdvWatchableStatus = 7
)

// Valid reports whether e is one of the defined values.
func (e AdvWatchableStatus) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5, 6, 7) }

// AdvWatchableStatusFromInt mirrors the Java fromInt(): nil when the code is unknown.
func AdvWatchableStatusFromInt(v int) *AdvWatchableStatus {
	e := AdvWatchableStatus(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type ItemType int

const (
	ItemTypeUndefined   ItemType = 0
	ItemTypeItem        ItemType = 1
	ItemTypeCard        ItemType = 2
	ItemTypeAppResource ItemType = 3
	ItemTypeLimitBreak  ItemType = 4
	ItemTypeMusic       ItemType = 5
	ItemTypeSticker     ItemType = 6
	ItemTypeEmoji       ItemType = 7
	ItemTypeGradePt     ItemType = 8
	ItemTypeMessageCard ItemType = 9
)

// Valid reports whether e is one of the defined values.
func (e ItemType) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4, 5, 6, 7, 8, 9) }

// ItemTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func ItemTypeFromInt(v int) *ItemType {
	e := ItemType(v)
	if e.Valid() {
		return &e
	}
	return nil
}
