package enums

type CategoryName int

const (
	CategoryNameCommon          CategoryName = 1
	CategoryNameSchoolIdolStage CategoryName = 2
	CategoryNameSpecial         CategoryName = 3
	CategoryNameEtc             CategoryName = 4
	CategoryNameLiveGrandPrix   CategoryName = 5
)

// Valid reports whether e is one of the defined values.
func (e CategoryName) Valid() bool { return oneOf(int(e), 1, 2, 3, 4, 5) }

// CategoryNameFromInt mirrors the Java fromInt(): nil when the code is unknown.
func CategoryNameFromInt(v int) *CategoryName {
	e := CategoryName(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type CategoryType int

const (
	CategoryTypeUndefined CategoryType = 0
	CategoryTypeLogin     CategoryType = 1
	CategoryTypeCard      CategoryType = 2
	CategoryTypeLive      CategoryType = 3
	CategoryTypeActivity  CategoryType = 4
)

// Valid reports whether e is one of the defined values.
func (e CategoryType) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// CategoryTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func CategoryTypeFromInt(v int) *CategoryType {
	e := CategoryType(v)
	if e.Valid() {
		return &e
	}
	return nil
}
