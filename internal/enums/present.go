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

// ReceiptStatus is the result of receiving presents
// (PresentBoxSceneController.RECEIPTSTATUS).
type ReceiptStatus int

const (
	ReceiptStatusFailed  ReceiptStatus = 0
	ReceiptStatusSuccess ReceiptStatus = 1
)

// Valid reports whether e is one of the defined values.
func (e ReceiptStatus) Valid() bool { return oneOf(int(e), 0, 1) }
