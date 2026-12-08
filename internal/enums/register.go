package enums

type ApproveTermsType int

const (
	ApproveTermsTypeApprovalUpdate            ApproveTermsType = 1
	ApproveTermsTypeCertificationRegistration ApproveTermsType = 2
)

// Valid reports whether e is one of the defined values.
func (e ApproveTermsType) Valid() bool { return oneOf(int(e), 1, 2) }

// ApproveTermsTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func ApproveTermsTypeFromInt(v int) *ApproveTermsType {
	e := ApproveTermsType(v)
	if e.Valid() {
		return &e
	}
	return nil
}
