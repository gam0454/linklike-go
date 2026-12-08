// Ported from the Java master enums (originally generated, now maintained by hand).
//
// These are the enums used by the masterdata record structs. The loader calls
// Valid() after assigning a numeric column and fails the whole file on an
// unknown code, exactly like the Java reflection loader did.

package enums

type AdvScreenMode int

const (
	AdvScreenModeLengthAndWidth   AdvScreenMode = 0
	AdvScreenModeForcedHorizontal AdvScreenMode = 1
	AdvScreenModeForcedWidth      AdvScreenMode = 2
)

func (e AdvScreenMode) Valid() bool { return oneOf(int(e), 0, 1, 2) }

type IsBadgeDisplayType int

const (
	IsBadgeDisplayTypeFalse IsBadgeDisplayType = 0
	IsBadgeDisplayTypeTrue  IsBadgeDisplayType = 1
)

func (e IsBadgeDisplayType) Valid() bool { return oneOf(int(e), 0, 1) }

type IsPeriod int

const (
	IsPeriodFalse IsPeriod = 0
	IsPeriodTrue  IsPeriod = 1
)

func (e IsPeriod) Valid() bool { return oneOf(int(e), 0, 1) }

type IsPersistentReward int

const (
	IsPersistentRewardFalse IsPersistentReward = 0
	IsPersistentRewardTrue  IsPersistentReward = 1
)

func (e IsPersistentReward) Valid() bool { return oneOf(int(e), 0, 1) }

type StorySegment int

const (
	StorySegmentSegment1 StorySegment = 0
	StorySegmentSegment2 StorySegment = 1
)

func (e StorySegment) Valid() bool { return oneOf(int(e), 0, 1) }

type LimitedType int

const (
	LimitedTypeAll              LimitedType = 0
	LimitedTypeSpring           LimitedType = 1
	LimitedTypeSummer           LimitedType = 2
	LimitedTypeAutumn           LimitedType = 3
	LimitedTypeWinter           LimitedType = 4
	LimitedTypeGraduation       LimitedType = 5
	LimitedTypeBirthDay         LimitedType = 9
	LimitedTypeParty            LimitedType = 11
	LimitedTypeGpPrize          LimitedType = 101
	LimitedTypeCollaboration1   LimitedType = 201
	LimitedTypeCollaboration2   LimitedType = 202
	LimitedTypeCollaboration3   LimitedType = 203
	LimitedTypeCollaboration4   LimitedType = 204
	LimitedTypeCollaboration5   LimitedType = 205
	LimitedTypeCollaboration6   LimitedType = 206
	LimitedTypeCollaboration7   LimitedType = 207
	LimitedTypeCollaboration8   LimitedType = 208
	LimitedTypeCollaboration9   LimitedType = 209
	LimitedTypeCollaboration10  LimitedType = 210
	LimitedTypePartyOld         LimitedType = 90
	LimitedTypeCollaborationOld LimitedType = 91
)

func (e LimitedType) Valid() bool {
	return oneOf(int(e), 0, 1, 2, 3, 4, 5, 9, 11, 101, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 90, 91)
}

type StyleSettingType int

const (
	StyleSettingTypeUsually  StyleSettingType = 1
	StyleSettingTypeSideOnly StyleSettingType = 2
	StyleSettingTypeCombined StyleSettingType = 3
)

func (e StyleSettingType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

type IsExistFanLv int

const (
	IsExistFanLvFalse IsExistFanLv = 0
	IsExistFanLvTrue  IsExistFanLv = 1
)

func (e IsExistFanLv) Valid() bool { return oneOf(int(e), 0, 1) }

type NameDisplayType int

const (
	NameDisplayTypeExistingFullName NameDisplayType = 0
	NameDisplayTypeNewFullName      NameDisplayType = 1
)

func (e NameDisplayType) Valid() bool { return oneOf(int(e), 0, 1) }

type PrintFilterType int

const (
	PrintFilterTypeDisplay PrintFilterType = 0
	PrintFilterTypeHidden  PrintFilterType = 1
)

func (e PrintFilterType) Valid() bool { return oneOf(int(e), 0, 1) }

type StyleType int

const (
	StyleTypeNormal        StyleType = 1
	StyleTypeSideStyleOnly StyleType = 2
)

func (e StyleType) Valid() bool { return oneOf(int(e), 1, 2) }

type IsVideoMode int

const (
	IsVideoModeFalse IsVideoMode = 0
	IsVideoModeTrue  IsVideoMode = 1
)

func (e IsVideoMode) Valid() bool { return oneOf(int(e), 0, 1) }

type SongType int

const (
	SongTypeOriginal SongType = 1
	SongTypeOther    SongType = 2
	SongTypeLovelive SongType = 3
)

func (e SongType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

type StickerCategoryName int

const (
	StickerCategoryNameCommon          StickerCategoryName = 1
	StickerCategoryNameSchoolIdolStage StickerCategoryName = 2
	StickerCategoryNameSpecial         StickerCategoryName = 3
	StickerCategoryNameLiveGrandPrix   StickerCategoryName = 4
)

func (e StickerCategoryName) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }
