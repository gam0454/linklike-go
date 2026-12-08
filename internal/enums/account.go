package enums

type Provider int

const (
	ProviderAuthcode Provider = 1
	ProviderGoogle   Provider = 2
	ProviderApple    Provider = 3
	ProviderTwitter  Provider = 4
)

// Valid reports whether e is one of the defined values.
func (e Provider) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }

// ProviderFromInt mirrors the Java fromInt(): nil when the code is unknown.
func ProviderFromInt(v int) *Provider {
	e := Provider(v)
	if e.Valid() {
		return &e
	}
	return nil
}
