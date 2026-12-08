package enums

func oneOf(v int, vals ...int) bool {
	for _, x := range vals {
		if v == x {
			return true
		}
	}
	return false
}

type PlatformType int

const (
	PlatformTypeGoogle PlatformType = 1
	PlatformTypeApple  PlatformType = 2
)

// Valid reports whether e is one of the defined values.
func (e PlatformType) Valid() bool { return oneOf(int(e), 1, 2) }

// PlatformTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func PlatformTypeFromInt(v int) *PlatformType {
	e := PlatformType(v)
	if e.Valid() {
		return &e
	}
	return nil
}
