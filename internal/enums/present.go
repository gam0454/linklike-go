package enums

// LifeTimeType is how long a present box item lasts once received.
type LifeTimeType int

const (
	LifeTimeTypeIndefinite      LifeTimeType = 0
	LifeTimeTypeFixedTerm       LifeTimeType = 1
	LifeTimeTypeSpecifyDateTime LifeTimeType = 2
)

// Valid reports whether e is one of the defined values.
func (e LifeTimeType) Valid() bool { return oneOf(int(e), 0, 1, 2) }
