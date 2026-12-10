package enums

type FilterCharacterAppearance int

const (
	FilterCharacterAppearanceUnspecified FilterCharacterAppearance = 0
	FilterCharacterAppearanceTrue        FilterCharacterAppearance = 1
	FilterCharacterAppearanceFalse       FilterCharacterAppearance = 2
)

// Valid reports whether e is one of the defined values.
func (e FilterCharacterAppearance) Valid() bool { return oneOf(int(e), 0, 1, 2) }

// FilterCharacterAppearanceFromInt mirrors the Java fromInt(): nil when the code is unknown.
func FilterCharacterAppearanceFromInt(v int) *FilterCharacterAppearance {
	e := FilterCharacterAppearance(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type FilterHasWithliveExtra int

const (
	FilterHasWithliveExtraUnspecified FilterHasWithliveExtra = 0
	FilterHasWithliveExtraTrue        FilterHasWithliveExtra = 1
	FilterHasWithliveExtraFalse       FilterHasWithliveExtra = 2
)

// Valid reports whether e is one of the defined values.
func (e FilterHasWithliveExtra) Valid() bool { return oneOf(int(e), 0, 1, 2) }

// FilterHasWithliveExtraFromInt mirrors the Java fromInt(): nil when the code is unknown.
func FilterHasWithliveExtraFromInt(v int) *FilterHasWithliveExtra {
	e := FilterHasWithliveExtra(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type FilterHasWithliveExtraAdmission int

const (
	FilterHasWithliveExtraAdmissionUnspecified FilterHasWithliveExtraAdmission = 0
	FilterHasWithliveExtraAdmissionTrue        FilterHasWithliveExtraAdmission = 1
	FilterHasWithliveExtraAdmissionFalse       FilterHasWithliveExtraAdmission = 2
)

// Valid reports whether e is one of the defined values.
func (e FilterHasWithliveExtraAdmission) Valid() bool { return oneOf(int(e), 0, 1, 2) }

// FilterHasWithliveExtraAdmissionFromInt mirrors the Java fromInt(): nil when the code is unknown.
func FilterHasWithliveExtraAdmissionFromInt(v int) *FilterHasWithliveExtraAdmission {
	e := FilterHasWithliveExtraAdmission(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type FilterLiveType int

const (
	FilterLiveTypeUnspecified FilterLiveType = 0
	FilterLiveTypeFesLive     FilterLiveType = 1
	FilterLiveTypeWithMeets   FilterLiveType = 2
)

// Valid reports whether e is one of the defined values.
func (e FilterLiveType) Valid() bool { return oneOf(int(e), 0, 1, 2) }

// FilterLiveTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func FilterLiveTypeFromInt(v int) *FilterLiveType {
	e := FilterLiveType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type LiveCameraType int

const (
	LiveCameraTypeUndefined   LiveCameraType = 0
	LiveCameraTypeDynamicView LiveCameraType = 1
	LiveCameraTypeArenaView   LiveCameraType = 2
	LiveCameraTypeStandView   LiveCameraType = 3
	LiveCameraTypeSchoolIdle  LiveCameraType = 4
)

// Valid reports whether e is one of the defined values.
func (e LiveCameraType) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// LiveCameraTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func LiveCameraTypeFromInt(v int) *LiveCameraType {
	e := LiveCameraType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type LiveTicketRank int

const (
	TicketRankNull  LiveTicketRank = 0
	TicketRankGuest LiveTicketRank = 1
	TicketRankD     LiveTicketRank = 2
	TicketRankC     LiveTicketRank = 3
	TicketRankB     LiveTicketRank = 4
	TicketRankA     LiveTicketRank = 5
	TicketRankS     LiveTicketRank = 6
	TicketRankE     LiveTicketRank = 7
)

// Valid reports whether e is one of the defined values.
func (e LiveTicketRank) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4, 5, 6, 7) }

// LiveTicketRankFromInt mirrors the Java fromInt(): nil when the code is unknown.
func LiveTicketRankFromInt(v int) *LiveTicketRank {
	e := LiveTicketRank(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type LiveType int

const (
	LiveTypeFesLive     LiveType = 1
	LiveTypeWithMeets   LiveType = 2
	LiveTypeWithStation LiveType = 3
	LiveTypeMusicVideo  LiveType = 4
)

// Valid reports whether e is one of the defined values.
func (e LiveType) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }

// LiveTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func LiveTypeFromInt(v int) *LiveType {
	e := LiveType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type WithliveEnqueteStatus int

const (
	WithliveEnqueteStatusWaiting     WithliveEnqueteStatus = 0
	WithliveEnqueteStatusInProgress  WithliveEnqueteStatus = 1
	WithliveEnqueteStatusEnd         WithliveEnqueteStatus = 2
	WithliveEnqueteStatusResultReady WithliveEnqueteStatus = 3
	WithliveEnqueteStatusResultOpen  WithliveEnqueteStatus = 4
)

// Valid reports whether e is one of the defined values.
func (e WithliveEnqueteStatus) Valid() bool { return oneOf(int(e), 0, 1, 2, 3, 4) }

// WithliveEnqueteStatusFromInt mirrors the Java fromInt(): nil when the code is unknown.
func WithliveEnqueteStatusFromInt(v int) *WithliveEnqueteStatus {
	e := WithliveEnqueteStatus(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type WithstationStatus int

const (
	Trailer   WithstationStatus = 0
	Watchable WithstationStatus = 1
)

// Valid reports whether e is one of the defined values.
func (e WithstationStatus) Valid() bool { return oneOf(int(e), 0, 1) }

// WithstationStatusFromInt mirrors the Java fromInt(): nil when the code is unknown.
func WithstationStatusFromInt(v int) *WithstationStatus {
	e := WithstationStatus(v)
	if e.Valid() {
		return &e
	}
	return nil
}

// LiveTimelineSenderType is serialised as its string value (@JsonValue on getStringValue).
type LiveTimelineSenderType string

const (
	LiveTimelineSenderTypePlayer    LiveTimelineSenderType = "player"
	LiveTimelineSenderTypeCharacter LiveTimelineSenderType = "character"
	LiveTimelineSenderTypeSystem    LiveTimelineSenderType = "system"
)

func (e LiveTimelineSenderType) Valid() bool {
	switch e {
	case LiveTimelineSenderTypePlayer, LiveTimelineSenderTypeCharacter, LiveTimelineSenderTypeSystem:
		return true
	}
	return false
}

// LiveTimelineType is serialised as its string value (@JsonValue on getStringValue).
type LiveTimelineType string

const (
	LiveTimelineTypeComment     LiveTimelineType = "comment"
	LiveTimelineTypeGift        LiveTimelineType = "gift"
	LiveTimelineTypeMessageCard LiveTimelineType = "message_card"
)

func (e LiveTimelineType) Valid() bool {
	switch e {
	case LiveTimelineTypeComment, LiveTimelineTypeGift, LiveTimelineTypeMessageCard:
		return true
	}
	return false
}

// LiveHoldType is a withlive broadcast's state.
type LiveHoldType int

const (
	LiveHoldTypeBeforeHold   LiveHoldType = 1
	LiveHoldTypeHolding      LiveHoldType = 2
	LiveHoldTypeExtraHolding LiveHoldType = 3
	LiveHoldTypeEnded        LiveHoldType = 4
)

// FesliveStreamingType is how a Fes×LIVE is streamed.
type FesliveStreamingType int

const (
	FesliveStreamingTypeNone        FesliveStreamingType = 0
	FesliveStreamingTypeHybrid      FesliveStreamingType = 1
	FesliveStreamingTypeAlstromeria FesliveStreamingType = 2
	FesliveStreamingTypeHlsOnly     FesliveStreamingType = 3
)
