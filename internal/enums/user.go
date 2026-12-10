package enums

type ServiceEnum int

const (
	UserPushDeviceServiceApNs    ServiceEnum = 1
	UserPushDeviceServiceFcm     ServiceEnum = 2
	UserPushDeviceServiceWebPush ServiceEnum = 4
	UserPushDeviceServiceAdm     ServiceEnum = 5
)

// Valid reports whether e is one of the defined values.
func (e ServiceEnum) Valid() bool { return oneOf(int(e), 1, 2, 4, 5) }

// ServiceEnumFromInt mirrors the Java fromInt(): nil when the code is unknown.
func ServiceEnumFromInt(v int) *ServiceEnum {
	e := ServiceEnum(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type UserType int

const (
	UserTypeTemporary UserType = 0
	UserTypeGuest     UserType = 1
	UserTypeRegisterd UserType = 2
	UserTypeBanned    UserType = 3
	UserTypeDelete    UserType = 9
)

// Valid reports whether e is one of the defined values.
func (e UserType) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 9) }

// UserTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func UserTypeFromInt(v int) *UserType {
	e := UserType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

// ContentsReleaseEffectType mirrors the client enum of the same name.
type ContentsReleaseEffectType int

const (
	ContentsReleaseEffectTypeUnreleased ContentsReleaseEffectType = 0
	ContentsReleaseEffectTypeReleased   ContentsReleaseEffectType = 1
)

// CommonHeaderAnnounsType mirrors the client enum of the same name.
type CommonHeaderAnnounsType int

const (
	CommonHeaderAnnounceTypeInfo CommonHeaderAnnounsType = 1
	CommonHeaderAnnounceTypeLive CommonHeaderAnnounsType = 2
)
