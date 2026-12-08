package enums

type MusicMasteryBonusId int

const (
	MusicMasteryBonusIdVoltage MusicMasteryBonusId = 1
	MusicMasteryBonusIdMental  MusicMasteryBonusId = 2
	MusicMasteryBonusIdHeart   MusicMasteryBonusId = 3
	MusicMasteryBonusIdLove    MusicMasteryBonusId = 4
)

// Valid reports whether e is one of the defined values.
func (e MusicMasteryBonusId) Valid() bool { return oneOf(int(e), 1, 2, 3, 4) }

// MusicMasteryBonusIdFromInt mirrors the Java fromInt(): nil when the code is unknown.
func MusicMasteryBonusIdFromInt(v int) *MusicMasteryBonusId {
	e := MusicMasteryBonusId(v)
	if e.Valid() {
		return &e
	}
	return nil
}

// LevelUpTargetRhythmGameSkillType is the rhythm game skill a skill level
// up raises.
type LevelUpTargetRhythmGameSkillType int

const (
	LevelUpTargetRhythmGameSkillTypeCenterSkill     LevelUpTargetRhythmGameSkillType = 1
	LevelUpTargetRhythmGameSkillTypeRhythmGameSkill LevelUpTargetRhythmGameSkillType = 2
)

// Valid reports whether e is one of the defined values.
func (e LevelUpTargetRhythmGameSkillType) Valid() bool { return oneOf(int(e), 1, 2) }

type RhythmGameSkillType int

const (
	RhythmGameSkillTypeCenterSkill   RhythmGameSkillType = 1
	RhythmGameSkillTypeNormalSkill   RhythmGameSkillType = 2
	RhythmGameSkillTypeCenterAbility RhythmGameSkillType = 3
)

// Valid reports whether e is one of the defined values.
func (e RhythmGameSkillType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

// RhythmGameSkillTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func RhythmGameSkillTypeFromInt(v int) *RhythmGameSkillType {
	e := RhythmGameSkillType(v)
	if e.Valid() {
		return &e
	}
	return nil
}

type SkillType int

const (
	SkillTypeSpecialAppeal SkillType = 1
	SkillTypeSkill         SkillType = 2
	SkillTypeAbility       SkillType = 3
)

// Valid reports whether e is one of the defined values.
func (e SkillType) Valid() bool { return oneOf(int(e), 1, 2, 3) }

// SkillTypeFromInt mirrors the Java fromInt(): nil when the code is unknown.
func SkillTypeFromInt(v int) *SkillType {
	e := SkillType(v)
	if e.Valid() {
		return &e
	}
	return nil
}
