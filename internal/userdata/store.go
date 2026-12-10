// Package userdata persists per-player state (profile, currencies, tutorial
// progress, owned cards, decks).
//
// Store is the storage interface the services use; OpenSQLite returns the
// SQLite implementation, which is what the embedded (APK) build ships with.
// Another backend (e.g. MySQL for a hosted server) only has to implement
// Store.
package userdata

import (
	"errors"
	"time"
)

// ErrNotFound is returned when a user does not exist.
var ErrNotFound = errors.New("userdata: not found")

// ErrNotEnough is returned when the user lacks the items an action costs, or
// the data changed since it was read.
var ErrNotEnough = errors.New("userdata: not enough items")

// ErrConflict is returned when a record exists already (a player in a
// circle joining another, an invitation sent twice).
var ErrConflict = errors.New("userdata: conflict")

// ErrFull is returned when a circle has no room for another member.
var ErrFull = errors.New("userdata: full")

// User is one player account. A user is identified by the
// x-device-specific-id header the client sends on every request.
type User struct {
	ID               int64
	PlayerID         string
	DeviceSpecificID string
	Name             string
	Comment          string
	FanLevel         int
	JewelFree        int64
	JewelPaidApple   int64
	JewelPaidGoogle  int64
	TermsApproved    bool
	CreatedAt        time.Time
	LastLoginAt      time.Time
}

// Card is one owned card. ID is its d_card_datas_id (a UUID; CreateUser
// makes one when empty). A player owns at most one card per CardDatasID.
type Card struct {
	ID              string
	CardDatasID     int
	StyleLevel      int
	LimitBreakTimes int
	CreatedAt       time.Time
	// Rhythm game skill levels; 0 in a NewUser means 1.
	CenterSkillLevel     int
	RhythmGameSkillLevel int
	// School idol stage skill levels; 0 in a NewUser means 1.
	SpecialAppealLevel int
	SkillLevel         int
}

// Deck is one rhythm game deck. Cards are ordered by SlotNo.
type Deck struct {
	DeckNo int
	DeckID string
	Name   string
	Cards  []DeckCard
}

type DeckCard struct {
	SlotNo      int
	DeckCardID  string
	CardDatasID int
}

// Credential is a hashed secret that lets a player take the account over to
// another device (account/connect). Provider is the enums.Provider code; for
// Authcode the secret is the transfer password the player chose. Hashing is
// done by the service layer; the store keeps the bytes as they are.
type Credential struct {
	Provider   int
	Salt       []byte
	Hash       []byte
	Iterations int
	UpdatedAt  time.Time // set by Credential
}

// MyDesign is a saved profile card/icon design ("マイデザイン"). Type is the
// enums.MyDesignType code; PartsInfo is the client's opaque parts string,
// stored and returned verbatim.
type MyDesign struct {
	ID        string
	Type      int
	PartsInfo string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// FanPoint is one grant of fan points ("ファンレベルポイント") to a character:
// it adds Point experience to the member fan level, and to the season fan
// level of SeasonID. EarnType is the enums.FanLevelPointEarnType code.
// Levels are not stored; they are computed from the summed experience with
// the masterdata tables.
type FanPoint struct {
	CharacterID int
	SeasonID    int
	EarnType    int
	Point       int64
	Message     string
	CreatedAt   time.Time // zero = now
}

// FanExp is a character's summed fan experience.
type FanExp struct {
	Member int64 // all seasons
	Season int64 // the requested season only
}

// RankedUser is a user with their member fan experience for one character.
type RankedUser struct {
	User
	MemberExp int64
}

// MusicPlay is how often a player has played a song in the collection's
// music player (collection/set_music_play).
type MusicPlay struct {
	MusicsID     int
	PlayCount    int64
	LatestPlayAt time.Time
}

// Sticker is an owned sticker (stickers.tsv id) and when it was obtained.
type Sticker struct {
	StickerID int
	CreatedAt time.Time
}

// RhythmGameState is the player's rhythm game totals. AutoPlayUsed counts
// the auto play tickets used on AutoPlayDay (YYYY-MM-DD game day, which
// starts at 04:00 JST);
// on any other day none are used.
type RhythmGameState struct {
	StarTotalCount            int
	ReceivedTotalMissionOrder int
	AutoPlayUsed              int
	AutoPlayDay               string
}

// RhythmGameMusic is the player's record of one rhythm game song. A row
// exists once the song is learned with Music Pt. (rhythm_game/set_music) or
// played; songs learned from the start have no row until played. Learned is
// false for a song only played as a grand prix theme song; SaveLiveResult
// keeps it as saved once the row exists.
type RhythmGameMusic struct {
	MusicID         int
	Learned         bool
	MasteryLevel    int
	MasteryExp      int64
	HighScore       int64
	HighScoreStatus int // enums.RhythmGameAchievementStatus
	LearnedAt       time.Time
	Scores          []MusicScore // played difficulties, ascending
}

// MusicScore is the best result on one difficulty (enums.MusicScoreDifficulty).
type MusicScore struct {
	Difficulty     int
	TechnicalScore int
	BestCombo      int
	ComboStatus    int // enums.RhythmGameAchievementStatus
	ClearLamp      int // enums.MusicScoreClearLamp
}

// ClassMission is the progress of one rhythm game class mission
// (enums.RhythmGameConditionType).
type ClassMission struct {
	ConditionType int
	Progress      int64
	ReceivedOrder int
}

// Item is a stack of one owned item (items.tsv id). Items without a
// deadline are kept in one stack per item; each grant with a deadline
// (LimitDateTime) is a stack of its own. ID is the user_item_id the client
// sees.
type Item struct {
	ID            string
	ItemID        int
	Num           int
	LimitDateTime *time.Time
}

// Grant is rewards given at once: new cards (style and skill levels 0 mean
// 1; an empty ID gets a new one), item stacks (as AddItem), free SIsCa and
// musics' new mastery levels and experience.
type Grant struct {
	Cards        []Card
	Items        []Item
	JewelFree    int64
	MusicMastery []MusicMastery
	Stickers     []int // sticker ids; one owned already is skipped
	FanPoints    []FanPoint
}

// LoginBonus is how many days of a login bonus the user received and the
// game day of the last one.
type LoginBonus struct {
	Days    int
	LastDay string
}

// HomeSettings is the user's home screen settings kept on the server.
type HomeSettings struct {
	CurrentWallpaperID string
	Clock              string // the clock setting as JSON ('' if never set)
	Wallpapers         []Wallpaper
}

// Wallpaper is a saved wallpaper setting (the client's JSON).
type Wallpaper struct {
	ID   string
	Info string
}

// ShopExchangeKey is an exchange of an exchange shop in a reset period
// (” for all time).
type ShopExchangeKey struct {
	ExchangeID int
	Period     string
}

// ShopPurchase is a purchase in an exchange shop or store: Spend (item id
// to count) and Jewel and PaidJewel SIsCa are taken, Num is added to the
// times exchange ExchangeID of Shop was bought in Period (none when Shop
// is 0), which may not pass Limit (0 has none), and Grant is given.
type ShopPurchase struct {
	Shop       int
	ExchangeID int
	Period     string
	Num        int64
	Limit      int64
	Spend      map[int]int64
	Jewel      int64 // SIsCa, free first
	PaidJewel  int64 // paid SIsCa only
	Grant      *Grant
}

// MusicMastery is a music's mastery level and all its mastery experience.
// A music without a record yet is saved as learned.
type MusicMastery struct {
	MusicID int
	Level   int
	Exp     int64
}

// Stamina is the user's stored school idol stage stamina: Now as of
// UpdatedAt (the time its recovery counts from), and how many times it was
// recovered with SIsCa on game day JewelRecoveryDay.
type Stamina struct {
	Now                int64
	UpdatedAt          time.Time
	JewelRecoveryDay   string
	JewelRecoveryCount int
}

// DailyTicket is the user's daily live tickets: Num left as of game day
// Day, and RecoveryCount bought that day.
type DailyTicket struct {
	Day           string
	Num           int64
	RecoveryCount int
}

// Grade is the user's Grade: their total Grade Pt., their Grade Quest run
// in progress (JSON kept by the service; "" when none) and their Grade
// records by kind (see GradeRecord).
type Grade struct {
	TotalPoint int64
	Run        string
	Records    map[int]map[int]int // kind -> record id -> value
}

// GradeRecord is one of the user's Grade records: Kind says what ID is
// (the service's grade record kinds) and Value what it holds.
type GradeRecord struct {
	Kind  int
	ID    int
	Value int
}

// QuestCost is what a school idol stage live spends: Stamina and Daily
// are the user's stamina and daily tickets after it (unchanged when nil),
// Items the items it uses up.
type QuestCost struct {
	Stamina *Stamina
	Daily   *DailyTicket
	Items   map[int]int64
}

// QuestStage is the user's record of a school idol stage of quest type
// QuestType: its stars (0-3), its best love with the music and play
// report of that live, and how many times it was played.
type QuestStage struct {
	QuestType       int
	StageID         int
	ClearStatus     int
	BestLove        int64
	BestLoveMusicID int
	BestPlayReport  string
	PlayCount       int
}

// QuestLive is the user's school idol stage live: set up by
// set_live_setting, started by set_start and, once finished, holding the
// get_result response (Result, JSON) and the play report.
type QuestLive struct {
	ID                 string
	QuestType          int
	StageID            int
	MusicID            int
	IsChallenge        bool
	DeckID             string
	RentalDeckID       int
	FriendCardPlayerID string
	FriendCardID       string
	StartedAt          *time.Time
	Finished           bool
	Result             string
	PlayReport         string
	IsRehearsal        bool // a grand prix rehearsal: no points, no play count
}

// GrandPrixQuestDay is a player's record of one school idol stage grand
// prix stage series (A, B, C) on one game day: how many lives counted and
// the best one. PlayerID and Name are the player's, for rankings.
type GrandPrixQuestDay struct {
	UserID         int64
	PlayerID       string
	Name           string
	SeriesID       int
	Day            string
	PlayCount      int
	BestPoint      int64
	BestScore      int64
	BestStageID    int
	BestMusicID    int
	BestPlayReport string
	BestAt         time.Time
}

// GrandPrixQuestStage is a player's best stars on a grand prix stage and
// the game day it was first cleared.
type GrandPrixQuestStage struct {
	StageID     int
	ClearStatus int
	ClearDay    string
}

// GrandPrixQuestPlay is a counted grand prix live: on stage StageID of
// series SeriesID, on game day Day, with Stars and Point.
type GrandPrixQuestPlay struct {
	SeriesID   int
	StageID    int
	Day        string
	Stars      int
	Point      int64
	Score      int64
	MusicID    int
	PlayReport string
	At         time.Time
}

// RaidEventUser is a player's own state in a raid event: the plays used,
// those bought with SIsCa (in all, and on game day RecoveryDay) and the
// join message.
type RaidEventUser struct {
	Used          int
	Recovered     int
	RecoveryDay   string
	RecoveryCount int
	Joined        bool
	JoinMessage   string
}

// RaidPoint is the points a player gave raid series SeriesID.
type RaidPoint struct {
	UserID   int64
	SeriesID int
	Point    int64
}

// RaidPlay is what a cleared raid live (or skip) adds: Point to series
// SeriesID of event EventID, Used plays and the personal rewards Rewards
// reached.
type RaidPlay struct {
	EventID  int
	SeriesID int
	Point    int64
	Used     int
	Rewards  []int
}

// RaidDream is a player's dream message in a raid event.
type RaidDream struct {
	UserID     int64
	PlayerID   string
	PlayerName string
	Message    string
	At         time.Time
}

// StageDeck is a school idol stage deck of generation GenerationsID.
// Cards are its slots (slot_no is the member position), by slot.
type StageDeck struct {
	ID            string
	GenerationsID int
	DeckNo        int
	Name          string
	AceCard       string
	Cards         []StageDeckCard
}

// StageDeckCard is a deck slot: its main and side style cards (card
// uids; "" is none). An empty ID gets a new one when saved.
type StageDeckCard struct {
	ID      string
	SlotNo  int
	CardID  string
	Side1ID string
	Side2ID string
}

// GachaUser is the player's gacha state.
type GachaUser struct {
	Series         map[int]GachaSeriesState   // by gacha series id
	ExchangePoints map[int]int64              // 引き換えPt. by exchange point id
	ExchangedRates map[int]int                // exchanges made, by exchangepointrate id
	ReceivedPrizes map[int64]bool             // gacha prizes taken, by gachaprizes id
	Campaigns      map[int]GachaCampaignState // free plays, by gachacampaigns id
}

// GachaCampaignState is the player's free plays of one gacha campaign:
// Count on Day (a game day, or "" for a campaign that does not reset).
type GachaCampaignState struct {
	Day   string
	Count int
}

// GachaSeriesState is the player's plays of one gacha: ExecCount cards
// drawn in all, PaidCount discounted paid-SIsCa plays on game day PaidDay,
// LimitedCount plays counted against the gacha's play limit.
type GachaSeriesState struct {
	ExecCount    int
	PaidDay      string
	PaidCount    int
	LimitedCount int
}

// GachaHistory is one gacha play: its price (enums.GachaPriceType) and the
// cards drawn.
type GachaHistory struct {
	GachaSeriesID int
	PlayedAt      time.Time
	PriceType     int
	PriceNum      int64
	Results       []GachaHistoryCard
}

// GachaPurchase is one gacha play, recorded at once by PurchaseGacha: its
// price (Jewel SIsCa, free first, or PaidJewel paid SIsCa only, or
// TicketNum of item TicketItemID), Points exchange points of
// ExchangePointID earned, Draws cards drawn, the daily paid play limit
// (PaidDay non-empty: at most PaidLimit on that game day) and the gacha's
// play limit (Limited, at most LimitedMax; 0 is none), the free campaign
// play it uses (CampaignID, at most CampaignLimit on CampaignDay), what it
// gives and its history entry.
type GachaPurchase struct {
	GachaSeriesID   int
	Jewel           int64
	PaidJewel       int64
	TicketItemID    int
	TicketNum       int64
	ExchangePointID int
	Points          int64
	Draws           int
	PaidDay         string
	PaidLimit       int
	LimitedMax      int
	CampaignID      int
	CampaignDay     string
	CampaignLimit   int
	Grant           *Grant
	History         GachaHistory
}

// GachaHistoryCard is a card drawn and the gift bonus with it.
type GachaHistoryCard struct {
	CardDatasID int              `json:"card"`
	Bonus       []GachaBonusItem `json:"bonus,omitempty"`
}

// GachaBonusItem is an item of a gacha gift bonus (Type: enums.ItemType).
type GachaBonusItem struct {
	Type   int `json:"type"`
	ItemID int `json:"item"`
	Num    int `json:"num"`
}

// MissionGrant is mission rewards paid out together: missions and
// achievement mark rewards (missionachieverewards.tsv ids), each with the
// period it is taken in, and the presents they give.
type MissionGrant struct {
	Missions       map[int]string
	AchieveRewards map[int]string
	Presents       []Present
}

// Present is an item waiting in the player's present box. LifeTimeType is
// enums.LifeTimeType: how long the item lasts once received (LifeTimeDays,
// or until LifeTimeDate).
type Present struct {
	ID               string
	ItemType         int
	ItemID           int
	Num              int
	Comment          string
	CreatedAt        time.Time  // zero = now
	ReceiptLimitTime *time.Time // must be received before; nil = no limit
	LifeTimeType     int
	LifeTimeDays     *int
	LifeTimeDate     *time.Time
	ReceivedAt       *time.Time // nil while in the box
	LiveID           string     // the live of a With×STATION prize
	Name             string     // shown instead of the item's name when set
}

// Mission is the player's progress on one mission (missions.tsv id).
type Mission struct {
	MissionID   int
	AchievedNum int64
	Received    bool   // reward taken
	Period      string // the daily/weekly period the progress belongs to; "" for the others
}

// Live is the rhythm game live a player has started (rhythm_game_live/
// set_start) and not yet finished or retired. Difficulty is the
// enums.MusicScoreDifficulty code, DeckNo the deck used.
type Live struct {
	MusicID              int
	Difficulty           int
	DeckNo               int
	StaminaMagnification int
	FriendCardPlayerID   string
	FriendCardID         string
	StartedAt            time.Time
	GrandPrixSeriesID    int // grand prix stage played; 0 = a normal live
}

// GrandPrixDeckCard is a card in a grand prix stage's deck. ID is its
// series_deck_card_datas_id.
type GrandPrixDeckCard struct {
	ID          string
	SlotNo      int
	CardDatasID int
	IsCenter    bool
}

// GrandPrixResult is the player's record on one grand prix stage.
type GrandPrixResult struct {
	BestScore  int64
	TotalPoint int64
}

// LiveResult is everything a finished live changes, saved at once by
// SaveLiveResult: the song's record (Music; its Scores are ignored), the
// best result on the played difficulty (Score), class mission progress
// (ReceivedOrder is kept as saved), the rhythm game totals (State;
// ReceivedTotalMissionOrder is kept as saved), mission progress (Received
// is kept as saved) and items earned.
type LiveResult struct {
	Music         RhythmGameMusic
	Score         MusicScore
	ClassMissions []ClassMission
	State         RhythmGameState
	Missions      []Mission
	Items         []Item
	// Stamina is the stamina after the live's play points, or nil.
	Stamina *Stamina
}

// IconFrame is an owned profile icon frame (iconframe.tsv id).
type IconFrame struct {
	FrameID  int
	PickupAt time.Time
}

// NewUser is everything a freshly created account starts with.
type NewUser struct {
	User      User // ID, CreatedAt and LastLoginAt are filled in by CreateUser
	Cards     []Card
	Decks     []Deck
	FanPoints []FanPoint
}

// Store is the user data storage. Implementations must be safe for
// concurrent use.
type Store interface {
	// UserByDeviceID returns ErrNotFound when no user has this device id.
	UserByDeviceID(deviceID string) (*User, error)
	// UserByPlayerID returns ErrNotFound when no user has this player id.
	UserByPlayerID(playerID string) (*User, error)
	// CreateUser inserts the user with its initial cards and decks in one
	// transaction. It fails if the player id or device id is already taken.
	CreateUser(nu *NewUser) (*User, error)
	// UpdateUser saves the mutable profile/currency fields of u.
	UpdateUser(u *User) error
	// ChangeDeviceID moves the account to another device id; the old id no
	// longer finds it.
	ChangeDeviceID(userID int64, newDeviceID string) error

	// SaveCredential sets (or replaces) the user's credential for c.Provider.
	SaveCredential(userID int64, c *Credential) error
	// Credential returns ErrNotFound when the user has none for provider.
	Credential(userID int64, provider int) (*Credential, error)
	// DeleteCredential removes the user's credential for provider (if any).
	DeleteCredential(userID int64, provider int) error

	// MyDesigns returns the user's designs of designType, oldest first.
	MyDesigns(userID int64, designType int) ([]MyDesign, error)
	// CreateMyDesign inserts d (d.ID must be set and unique).
	CreateMyDesign(userID int64, d *MyDesign) error
	// UpdateMyDesign overwrites the parts and name of the user's design d.ID
	// of type d.Type; ErrNotFound if the user has no such design.
	UpdateMyDesign(userID int64, d *MyDesign) error

	// AddFanPoint records a fan point grant.
	AddFanPoint(userID int64, p *FanPoint) error
	// FanExperience sums the user's fan points per character: all-time and
	// for seasonID. Characters without points are absent.
	FanExperience(userID int64, seasonID int) (map[int]FanExp, error)
	// FanPoints returns the user's grants for one character, oldest first.
	FanPoints(userID int64, characterID int) ([]FanPoint, error)
	// MemberFanRanking returns up to limit users ordered by their all-time
	// fan experience for characterID (highest first, then oldest account).
	MemberFanRanking(characterID, limit int) ([]RankedUser, error)

	// AddMusicPlay counts one play of musicsID and sets its latest play time
	// to now.
	AddMusicPlay(userID int64, musicsID int) error
	// MusicPlays returns the user's play records by music id; unplayed songs
	// are absent.
	MusicPlays(userID int64) (map[int]MusicPlay, error)

	// AddSticker gives the user a sticker; owning it already is not an error
	// and keeps the first obtained time.
	AddSticker(userID int64, stickerID int) error
	// Stickers returns the user's stickers by id.
	Stickers(userID int64) (map[int]Sticker, error)

	// RhythmGameState returns the user's rhythm game totals (zero values if
	// none are saved yet).
	RhythmGameState(userID int64) (*RhythmGameState, error)
	// RhythmGameMusics returns the user's song records by music id.
	RhythmGameMusics(userID int64) (map[int]*RhythmGameMusic, error)
	// LearnMusic records a song as learned, spending cost of itemID (as
	// SetStyleLevel), in one transaction. ErrNotEnough if the song is
	// already learned or the user holds less.
	LearnMusic(userID int64, musicID, itemID int, cost int64) error
	// ReceiveClassMission raises the received order of the user's class
	// mission conditionType from `from` to `to` and grants g, in one
	// transaction. ErrNotEnough if the received order is no longer `from`.
	ReceiveClassMission(userID int64, conditionType, from, to int, g *Grant) error
	// ReceiveTotalMission raises the user's received total mission order
	// from `from` to `to` and grants g, in one transaction. ErrNotEnough if
	// it is no longer `from`.
	ReceiveTotalMission(userID int64, from, to int, g *Grant) error
	// ClassMissions returns the user's class mission progress by condition
	// type; missions without progress are absent.
	ClassMissions(userID int64) (map[int]ClassMission, error)

	// Items returns the user's item stacks with a positive count, by item id.
	Items(userID int64) ([]Item, error)
	// AddItem grants it.Num of it.ItemID. Without a deadline it is added to
	// the user's existing stack of that item if there is one (it.ID is then
	// unused); otherwise a stack with id it.ID is created.
	AddItem(userID int64, it *Item) error
	// SetStyleLevel raises the style level of the user's card cardDatasID
	// from `from` to `to`, spending cost of itemID, in one transaction.
	// Stacks with the nearest deadline are spent first; expired ones are
	// not spent. ErrNotEnough if the user holds less, or the card's style
	// level is no longer `from`; ErrNotFound if the user lacks the card.
	SetStyleLevel(userID int64, cardDatasID, from, to, itemID int, cost int64) error
	// SetSkillLevel raises a rhythm game skill level (skillType: 1 center
	// skill, 2 skill) of the user's card cardDatasID from `from` to `to`,
	// spending costs (item id to count) like SetStyleLevel, in one
	// transaction. Errors as SetStyleLevel.
	SetSkillLevel(userID int64, cardDatasID, skillType, from, to int, costs map[int]int64) error
	// EvolveCard replaces the user's card `from` with its next stage `to`
	// (in decks and friend cards too), spending costs like SetStyleLevel,
	// in one transaction. ErrNotFound if the user lacks `from`;
	// ErrNotEnough if they hold too few items or already own `to`.
	EvolveCard(userID int64, from, to int, costs map[int]int64) error

	// Missions returns the user's mission progress by mission id; missions
	// without progress are absent.
	Missions(userID int64) (map[int]Mission, error)

	// FriendCards returns the user's friend cards (card_datas id) by
	// enums.FollowCardType; unset types are absent.
	FriendCards(userID int64) (map[int]int, error)
	// SetFriendCards sets the friend card of each type in cards, in one
	// transaction; card id 0 unsets that type.
	SetFriendCards(userID int64, cards map[int]int) error

	// IconFrames returns the user's profile icon frames, oldest first.
	IconFrames(userID int64) ([]IconFrame, error)
	// AddIconFrame gives the user a frame (iconframe.tsv id); owning it
	// already is not an error and keeps the first pickup time.
	AddIconFrame(userID int64, frameID int) error

	// MissionBanners returns the mission types (enums.MissionType) whose
	// beginner mission banner reward the user has received.
	MissionBanners(userID int64) (map[int]bool, error)
	// ReceiveMissionBanner records the banner reward of missionType as
	// received and grants g, in one transaction; ErrNotEnough if it was
	// received already.
	ReceiveMissionBanner(userID int64, missionType int, g *Grant) error

	// ChapterPoints returns the user's chapter points in chapterID by
	// mission category id; categories without points are absent.
	ChapterPoints(userID int64, chapterID int) (map[int]int64, error)
	// AddChapterPoint adds point to the user's points in one category of a
	// chapter (the caller applies the category's limit).
	AddChapterPoint(userID int64, chapterID, categoryID int, point int64) error

	// AddPresent puts p in the user's present box.
	AddPresent(userID int64, p *Present) error
	// PresentCount is how many presents the user can still receive.
	PresentCount(userID int64) (int, error)
	// Presents returns the presents the user can still receive, newest
	// first, skipping offset and returning at most limit.
	Presents(userID int64, offset, limit int) ([]Present, error)
	// PresentHistoryCount is how many presents the user has received.
	PresentHistoryCount(userID int64) (int, error)
	// PresentHistory returns the presents the user has received, latest
	// first, skipping offset and returning at most limit.
	PresentHistory(userID int64, offset, limit int) ([]Present, error)
	// FindPresent returns one of the user's presents, in the box or
	// received; ErrNotFound if they have none with that id.
	FindPresent(userID int64, id string) (*Present, error)
	// Present returns one present the user can still receive; ErrNotFound
	// if it is not in their box (unknown, received or past its limit).
	Present(userID int64, id string) (*Present, error)
	// ReceivePresent marks present id received at `at` and grants g, in
	// one transaction.
	// ErrNotFound if the present can no longer be received.
	ReceivePresent(userID int64, id string, at time.Time, g *Grant) error

	// ReceiveMissions marks the user's rewards of missionIDs as taken and
	// grants g, in one transaction. ErrNotEnough (and nothing changed) if
	// one was already taken or the user has no progress on it.
	ReceiveMissions(userID int64, missionIDs []int, g *Grant) error
	// AddMissionProgress adds delta to the user's progress on missionID in
	// period. Progress saved for another period is replaced (achieved_num
	// becomes delta, the reward is no longer taken).
	AddMissionProgress(userID int64, missionID int, delta int64, period string) error
	// MissionAchieveRewards returns, by missionachieverewards.tsv id, the
	// period each achievement mark reward was last granted in.
	MissionAchieveRewards(userID int64) (map[int]string, error)
	// GrantMissionRewards marks the rewards of g taken and puts g.Presents
	// in the user's present box, in one transaction. ErrNotEnough (and
	// nothing changed) if any of them was already taken in its period.
	GrantMissionRewards(userID int64, g *MissionGrant) error

	// StartLive records l as the user's live in progress, replacing any
	// unfinished one.
	StartLive(userID int64, l *Live) error
	// CurrentLive returns the live in progress; ErrNotFound if there is none.
	CurrentLive(userID int64) (*Live, error)
	// EndLive forgets the live in progress.
	EndLive(userID int64) error
	// SaveLiveResult saves r and ends the live in progress, in one
	// transaction.
	SaveLiveResult(userID int64, r *LiveResult) error

	CompleteTutorial(userID int64, tutorialID int) error
	CompletedTutorials(userID int64) ([]int, error)

	Cards(userID int64) ([]Card, error)
	Decks(userID int64) ([]Deck, error)
	// SetDeckCards replaces the cards of each deck in decks (by DeckNo), in
	// one transaction. A deck the user does not have yet is created with
	// d.DeckID and d.Name; an existing deck keeps its id and name. A slot that
	// stays filled keeps its deck card id; a newly filled one gets
	// c.DeckCardID.
	SetDeckCards(userID int64, decks []Deck) error
	// SetDeckName renames the user's deck deckNo; ErrNotFound if there is
	// no such deck.
	SetDeckName(userID int64, deckNo int, name string) error

	// GrandPrixDecks returns the user's grand prix stage decks by
	// grandprixrhythmgameseries id, cards in slot order.
	GrandPrixDecks(userID int64) (map[int][]GrandPrixDeckCard, error)
	// SetGrandPrixDecks replaces the cards of each stage deck in decks (an
	// empty list empties it), in one transaction.
	SetGrandPrixDecks(userID int64, decks map[int][]GrandPrixDeckCard) error
	// GrandPrixResults returns the user's grand prix stage records by
	// grandprixrhythmgameseries id.
	GrandPrixResults(userID int64) (map[int]GrandPrixResult, error)
	// AddGrandPrixResult records a play on stage seriesID: the best score
	// only goes up, the points add up.
	AddGrandPrixResult(userID int64, seriesID int, score, point int64) error

	// StageDecks returns the user's school idol stage decks, oldest first.
	StageDecks(userID int64) ([]StageDeck, error)
	// SaveStageDecks creates or replaces (by ID; an empty ID is set to a new
	// one) each of decks with its cards, in one transaction.
	SaveStageDecks(userID int64, decks []StageDeck) error
	// DeleteStageDeck deletes the user's stage deck deckID; ErrNotFound if
	// there is none.
	DeleteStageDeck(userID int64, deckID string) error
	// QuestStages returns the user's records of the stages of questType,
	// by stage id.
	QuestStages(userID int64, questType int) (map[int]QuestStage, error)
	// QuestLive returns the user's school idol stage live; ErrNotFound if
	// there is none.
	QuestLive(userID int64) (*QuestLive, error)
	// SetQuestLive replaces the user's school idol stage live with l.
	SetQuestLive(userID int64, l *QuestLive) error
	// StartQuestLive marks the user's live id started at at; ErrNotFound
	// if the user's live is not id.
	StartQuestLive(userID int64, id string, at time.Time) error
	// DeleteQuestLive drops the user's school idol stage live.
	DeleteQuestLive(userID int64) error
	// FinishQuest saves stage and grants g, in one transaction; with live,
	// also marks the user's live finished with live's Result and
	// PlayReport (ErrNotFound if the user's live is not live.ID or is
	// already finished).
	// cost is applied too: stamina and daily tickets set when not nil,
	// items spent (ErrNotEnough if the user has too few).
	FinishQuest(userID int64, live *QuestLive, stage QuestStage, cost QuestCost, g *Grant) error
	// Stamina returns the user's stored stamina; nil if it was never
	// changed.
	Stamina(userID int64) (*Stamina, error)
	// RecoverStamina spends jewel SIsCa (free first) and items, and sets the
	// user's stamina to st (and daily tickets to daily when not nil), in one
	// transaction. ErrNotEnough if the user has too few.
	RecoverStamina(userID int64, st Stamina, jewel int64, items map[int]int64, daily *DailyTicket) error
	// DailyTicket returns the user's stored daily live tickets; nil if
	// they were never changed.
	DailyTicket(userID int64) (*DailyTicket, error)
	// SetDailyTicket spends jewel SIsCa (free first) and sets the user's
	// daily live tickets to t, in one transaction. ErrNotEnough if the
	// user has too few SIsCa.
	SetDailyTicket(userID int64, t DailyTicket, jewel int64) error
	// Grade returns the user's Grade (zero values if never changed).
	Grade(userID int64) (*Grade, error)
	// SaveGrade adds addPoint Grade Pt., sets the run when run is not nil,
	// saves records and grants g, in one transaction; with live, also marks
	// the user's live finished as FinishQuest does (ErrNotFound if it is
	// not the user's live or is already finished).
	SaveGrade(userID int64, live *QuestLive, addPoint int64, run *string, records []GradeRecord, g *Grant) error
	// DreamCards returns the dream live stages whose card the user got.
	DreamCards(userID int64) (map[int]bool, error)
	// ReceiveDreamCard marks the card of dream stage stageID got and gives
	// it, in one transaction: g's cards are added, and the user's card
	// limitBreakCard is raised to at least limitBreak limit breaks.
	// ErrNotFound if it was already got.
	ReceiveDreamCard(userID int64, stageID int, g *Grant, limitBreakCard, limitBreak int) error
	// GachaUser returns the user's gacha state.
	GachaUser(userID int64) (*GachaUser, error)
	// ExchangeGachaPoint spends price exchange points of pointID on
	// exchange rateID (at most limit times; 0 = no limit) and grants g, in
	// one transaction. ErrNotEnough if the user has fewer points or the
	// limit is reached.
	ExchangeGachaPoint(userID int64, pointID int, price int64, rateID, limit int, g *Grant) error
	// ReceiveGachaPrize marks gacha prize prizeID taken and grants g, in one
	// transaction. ErrNotEnough if it was already taken.
	ReceiveGachaPrize(userID int64, prizeID int64, g *Grant) error
	// SpendAndGrant takes n of itemID (as SetStyleLevel spends) and grants
	// g, in one transaction. ErrNotEnough if the user holds less.
	SpendAndGrant(userID int64, itemID int, n int64, g *Grant) error
	// PurchaseGacha pays for and records gacha play p in one transaction
	// and returns the exchange points of p.ExchangePointID before it;
	// ErrNotEnough if the price cannot be paid or a limit is reached.
	PurchaseGacha(userID int64, p *GachaPurchase) (int64, error)
	// ConvertExchangePoints empties the user's exchange points of pointID
	// and grants convert(points) for them, in one transaction, and returns
	// the points (0: none, nothing granted).
	ConvertExchangePoints(userID int64, pointID int, convert func(points int64) *Grant) (int64, error)
	// GachaHistory returns the user's gacha plays since `since`, newest first.
	GachaHistory(userID int64, since time.Time) ([]GachaHistory, error)
	// GrandPrixTotals returns every user's total points over the stages
	// seriesIDs, by user id; users without points are absent.
	GrandPrixTotals(seriesIDs []int) (map[int64]int64, error)

	// GrandPrixQuestDays returns every player's daily records of the school
	// idol stage grand prix series seriesIDs.
	GrandPrixQuestDays(seriesIDs []int) ([]GrandPrixQuestDay, error)
	// GrandPrixQuestStages returns the user's grand prix stage records by
	// stage id.
	GrandPrixQuestStages(userID int64) (map[int]GrandPrixQuestStage, error)
	// FinishGrandPrixQuest ends the user's grand prix live as FinishQuest
	// does, records play (nil for a rehearsal) on its day and stage and
	// grants g.
	FinishGrandPrixQuest(userID int64, live *QuestLive, play *GrandPrixQuestPlay, g *Grant) error
	// GrandPrixRewarded tells whether the user got grand prix gpID's
	// ranking rewards.
	GrandPrixRewarded(userID int64, gpID int) (bool, error)
	// GrantGrandPrixRewards marks grand prix gpID's ranking rewards given
	// and puts presents in the user's present box; ErrNotEnough (and
	// nothing changed) if they were given already.
	GrantGrandPrixRewards(userID int64, gpID int, presents []Present) error
	// SetCardSkillLevel raises the school idol stage skill skillType (1
	// special appeal, 2 skill) of the user's card cardDatasID from from to
	// to, spending costs; ErrNotEnough if the level is not from or the items
	// are too few, ErrNotFound without the card.
	SetCardSkillLevel(userID int64, cardDatasID, skillType, from, to int, costs map[int]int64) error
	// LimitBreakCard raises the limit breaks of the user's card cardDatasID
	// from from to to, spending costs, as SetCardSkillLevel does.
	LimitBreakCard(userID int64, cardDatasID, from, to int, costs map[int]int64) error
	// RaidEventUser returns the user's state in raid event eventID (zero if
	// they have none).
	RaidEventUser(userID int64, eventID int) (RaidEventUser, error)
	// RaidPoints returns every player's points in raid event eventID.
	RaidPoints(eventID int) ([]RaidPoint, error)
	// RaidRewardsReceived returns the raid rewards the user got.
	RaidRewardsReceived(userID int64) (map[int]bool, error)
	// FinishRaidQuest ends the user's raid live (nil for a skip) as
	// FinishQuest does, saves stage, adds play and grants g.
	FinishRaidQuest(userID int64, live *QuestLive, stage QuestStage, play RaidPlay, g *Grant) error
	// RecoverRaidStamina buys n plays of raid event eventID on game day day
	// for jewel SIsCa; ErrNotEnough if the user has too little.
	RecoverRaidStamina(userID int64, eventID int, day string, n int, jewel int64) error
	// ShopExchangeCounts returns how many times the user bought each
	// exchange of exchange shop shop, by exchange and period.
	ShopExchangeCounts(userID int64, shop int) (map[ShopExchangeKey]int64, error)
	// ShopPurchase makes purchase p at once; ErrNotEnough (and nothing
	// changed) if the user has too few items or it passes its limit.
	ShopPurchase(userID int64, p *ShopPurchase) error
	// LoginBonuses returns the user's login bonuses by login bonus id.
	LoginBonuses(userID int64) (map[int]LoginBonus, error)
	// ReceiveLoginBonuses counts game day day as received for login
	// bonuses ids and puts presents in the user's present box, in one
	// transaction; ErrNotEnough (and nothing changed) if one was received
	// that day already.
	ReceiveLoginBonuses(userID int64, day string, ids []int, presents []Present) error
	// HomeSettings returns the user's saved wallpapers (in the order they
	// were first saved), the current one and the clock.
	HomeSettings(userID int64) (*HomeSettings, error)
	// SaveWallpaper saves (adds or replaces) wallpaper w.
	SaveWallpaper(userID int64, w Wallpaper) error
	// SetCurrentWallpaper makes wallpaper id the current one.
	SetCurrentWallpaper(userID int64, id string) error
	// SetClock saves the clock setting (JSON).
	SetClock(userID int64, clock string) error
	// ProfileDesigns returns the ids of the profile card and icon designs
	// the user chose ('' if none).
	ProfileDesigns(userID int64) (card, icon string, err error)
	// SetProfileDesign makes the user's design id (of designType, 1 card
	// or 2 icon) their profile card or icon; ErrNotFound if they have no
	// such design.
	SetProfileDesign(userID int64, designType int, id string) error
	// RenameMyDesign renames the user's design id; ErrNotFound if they have
	// none.
	RenameMyDesign(userID int64, id, name string) error
	// DeleteMyDesign deletes the user's design id (no longer their profile
	// card or icon); ErrNotFound if they have none.
	DeleteMyDesign(userID int64, id string) error
	// Mutes returns the players the user muted, in the order they were
	// muted.
	Mutes(userID int64) ([]User, error)
	// SetMute mutes (or unmutes) player targetID for the user.
	SetMute(userID, targetID int64, mute bool) error
	// Report records that the user reported player targetID for
	// reportType.
	Report(userID, targetID int64, reportType int) error
	// MuteAndReport tells whether the user muted and reported targetID.
	MuteAndReport(userID, targetID int64) (muted, reported bool, err error)
	// SimpleTutorials returns the simple tutorials (contents ids) the user
	// finished, ascending.
	SimpleTutorials(userID int64) ([]int, error)
	// FinishSimpleTutorial records that the user finished a simple
	// tutorial.
	FinishSimpleTutorial(userID int64, contentsID int) error
	// ContentsReleaseEffects returns the contents whose release effect the
	// user saw, ascending.
	ContentsReleaseEffects(userID int64) ([]int, error)
	// SetContentsReleaseEffect records that the user saw a contents'
	// release effect.
	SetContentsReleaseEffect(userID int64, contentsID int) error
	// CardDisplay returns the card the user shows for card series seriesID
	// (0 if none chosen).
	CardDisplay(userID int64, seriesID int) (int, error)
	// SetCardDisplay chooses the card the user shows for seriesID.
	SetCardDisplay(userID int64, seriesID, cardDatasID int) error
	// CommonMissionOrder returns the order of the last common mission
	// reward the user received (0 if none).
	CommonMissionOrder(userID int64) (int, error)
	// ReceiveCommonMissions moves the received order from from to to and
	// grants g; ErrNotEnough if the order is no longer from.
	ReceiveCommonMissions(userID int64, from, to int, g *Grant) error
	// ChapterMissions returns the user's progress on the missions of
	// chapterID, by mission id.
	ChapterMissions(userID int64, chapterID int) (map[int]ChapterMission, error)
	// AddChapterMissionProgress adds delta to the user's progress on a
	// mission of chapterID.
	AddChapterMissionProgress(userID int64, chapterID, missionID int, delta int64) error
	// AddChapterDay records that day counted for the day-count missions of
	// kind in chapterID; false when it was already.
	AddChapterDay(userID int64, chapterID, kind int, day string) (bool, error)
	// ReceiveChapterMission marks a mission of chapterID received and adds
	// its point to categoryID; ErrNotEnough if it was received already.
	ReceiveChapterMission(userID int64, chapterID, missionID, categoryID int, point int64) error
	// ChapterRewards returns the chapter point rewards the user received.
	ChapterRewards(userID int64) (map[int]bool, error)
	// ReceiveChapterRewards marks the rewards ids received and puts
	// presents in the box; ErrNotEnough (and nothing done) if one was
	// received already.
	ReceiveChapterRewards(userID int64, ids []int, presents []Present) error
	// Follows returns the players the user follows (At: since when), oldest
	// first.
	Follows(userID int64) ([]Link, error)
	// Followers returns the players following the user, oldest first.
	Followers(userID int64) ([]Link, error)
	// FollowCounts counts the players the user follows and those following
	// them.
	FollowCounts(userID int64) (follows, followers int, err error)
	// FollowState tells whether the user follows targetID and whether
	// targetID follows the user.
	FollowState(userID, targetID int64) (following, follower bool, err error)
	// SetFollow makes the user follow (or stop following) targetID.
	SetFollow(userID, targetID int64, follow bool) error
	// RecentUsers returns up to limit players other than excludeID, the
	// latest login first.
	RecentUsers(excludeID int64, limit int) ([]User, error)
	// UsersByName returns up to limit players other than excludeID whose
	// name contains name, the latest login first.
	UsersByName(name string, excludeID int64, limit int) ([]User, error)
	// Friends returns the user's friends (ID: the friendship, At: since
	// when), oldest first.
	Friends(userID int64) ([]Link, error)
	// FriendCount counts the user's friends.
	FriendCount(userID int64) (int, error)
	// FriendRequests returns the friend requests to the user (waiting) and
	// from the user (requesting), oldest first; ID is the request's.
	FriendRequests(userID int64) (waiting, requesting []Link, err error)
	// FriendState is how the user stands with targetID.
	FriendState(userID, targetID int64) (FriendState, error)
	// AddFriendRequest records friend request id from fromID to toID.
	AddFriendRequest(id string, fromID, toID int64) error
	// FriendRequest returns who sent friend request id to whom
	// (ErrNotFound if there is none).
	FriendRequest(id string) (fromID, toID int64, err error)
	// ApproveFriendRequest makes the two players of request id friends
	// (friendship friendID) and drops their requests to each other.
	ApproveFriendRequest(id, friendID string) error
	// DeleteFriendRequest drops friend request id.
	DeleteFriendRequest(id string) error
	// BreakOffFriend ends the user's friendship with friendID (ErrNotFound
	// if they are not friends).
	BreakOffFriend(userID, friendID int64) error
	// Birthday returns the birthday the user set (nil if none).
	Birthday(userID int64) (*time.Time, error)
	// SetBirthday saves the user's birthday.
	SetBirthday(userID int64, birthday time.Time) error
	// GrantRaidRewards marks raid rewards ids received and grants g;
	// ErrNotEnough (and nothing changed) if one was received already.
	GrantRaidRewards(userID int64, ids []int, g *Grant) error
	// SetRaidJoinMessage marks the user joined raid event eventID with
	// message.
	SetRaidJoinMessage(userID int64, eventID int, message string) error
	// SetRaidDream saves the user's dream message in raid event eventID.
	SetRaidDream(userID int64, eventID int, name, message string) error
	// RaidDreams returns every player's dream messages in raid event
	// eventID, latest first.
	RaidDreams(eventID int) ([]RaidDream, error)

	// CreateCircle saves new circle c (MemberNum and CreatedAt are
	// ignored) with leaderID as its leader, drops the leader's circle
	// invitations and join requests, and posts chat. ErrConflict if the
	// leader is in a circle already.
	CreateCircle(c *Circle, leaderID int64, chat *CircleChat) error
	// Circle returns circle id (ErrNotFound if there is none).
	Circle(id string) (*Circle, error)
	// CircleByKey returns the circle whose search key is key (ErrNotFound
	// if there is none).
	CircleByKey(key string) (*Circle, error)
	// Circles returns the circles matching f, the newest first, skipping
	// offset and at most limit, and how many match in all.
	Circles(f CircleFilter, offset, limit int) ([]Circle, int, error)
	// UpdateCircle saves the name, comment, policies and icon of c and
	// posts chat.
	UpdateCircle(c *Circle, chat *CircleChat) error
	// DissolveCircle deletes circle id with its members, invitations and
	// chats, and records now as when user by (0: nobody) left a circle.
	DissolveCircle(id string, by int64) error
	// UserCircle returns the user's circle membership (ErrNotFound if the
	// user is in none).
	UserCircle(userID int64) (*CircleMember, error)
	// CircleMembers returns the members of circle id, the leader first,
	// then sub leaders, each in the order they joined.
	CircleMembers(id string) ([]CircleMember, error)
	// JoinCircle makes the user a member of circle id, drops the user's
	// invitations and join requests, and posts chat; ErrConflict if the
	// user is in a circle already, ErrFull if the circle has max members.
	JoinCircle(id string, userID int64, max int, chat *CircleChat) error
	// LeaveCircle takes the user out of their circle and posts chat
	// (ErrNotFound if the user is in none). record keeps now as when the
	// user left a circle.
	LeaveCircle(userID int64, chat *CircleChat, record bool) error
	// CircleLeftAt is when the user last left or dissolved a circle (zero
	// if never).
	CircleLeftAt(userID int64) (time.Time, error)
	// SetCirclePositions sets the position of each user (all members of
	// one circle) and posts chat.
	SetCirclePositions(positions map[int64]int, chat *CircleChat) error
	// AddCircleInvitation records invitation or join request id (kind) of
	// the user to circle circleID; ErrConflict if one exists already.
	AddCircleInvitation(id, circleID string, userID int64, kind int) error
	// CircleInvitation returns invitation or join request id (ErrNotFound
	// if there is none).
	CircleInvitation(id string) (*CircleInvitation, error)
	// CircleInvitationOf returns the invitation or join request between
	// circle circleID and the user (ErrNotFound if there is none).
	CircleInvitationOf(circleID string, userID int64) (*CircleInvitation, error)
	// CircleInvitations returns the invitations or join requests (kind) to
	// circle circleID, oldest first.
	CircleInvitations(circleID string, kind int) ([]CircleInvitation, error)
	// UserCircleInvitations returns the invitations or join requests
	// (kind) of the user, oldest first.
	UserCircleInvitations(userID int64, kind int) ([]CircleInvitation, error)
	// DeleteCircleInvitation drops invitation or join request id.
	DeleteCircleInvitation(id string) error
	// AddCircleChat posts c, setting its OrderID.
	AddCircleChat(c *CircleChat) error
	// CircleChats returns the chats of circle circleID after order
	// afterOrder, the newest limit of them, in order; only item requests
	// if itemRequests.
	CircleChats(circleID string, afterOrder int64, itemRequests bool, limit int) ([]CircleChat, error)
	// CircleChat returns chat id (ErrNotFound if there is none).
	CircleChat(id string) (*CircleChat, error)
	// LatestCircleChat is the order of the last chat of circle circleID
	// (0 if none).
	LatestCircleChat(circleID string) (int64, error)
	// SetCircleReadOrder records the last chat the user read.
	SetCircleReadOrder(userID int64, order int64) error
	// DonateCircleItem moves num items of item request chatID's item from
	// donorID to the requester (adding them to the requester's donations
	// to show), counting them on the request; ErrNotEnough if the donor
	// lacks them.
	DonateCircleItem(chatID string, donorID int64, num int, now time.Time) error
	// TakeCircleItemResult returns and clears the donations the user
	// received since last asked (0, 0 if none).
	TakeCircleItemResult(userID int64) (itemID, num int, err error)

	// OpenedWithstations returns the live ids of the With×STATIONs the user
	// has opened.
	OpenedWithstations(userID int64) (map[string]bool, error)
	// OpenWithstation records that the user opened With×STATION liveID and,
	// the first time only, puts prize in the user's present box. It reports
	// whether this was the first time.
	OpenWithstation(userID int64, liveID string, prize *Present) (bool, error)

	// WatchedAdvs returns the activity record stories the user has watched.
	WatchedAdvs(userID int64) (map[int]bool, error)
	// WatchAdv records that the user watched story advDataID and, the first
	// time only, puts presents in the user's present box. It reports
	// whether this was the first time.
	WatchAdv(userID int64, advDataID int, presents []Present) (bool, error)
	// UnlockedAdvs returns the activity record stories the user unlocked.
	UnlockedAdvs(userID int64) (map[int]bool, error)
	// UnlockAdv unlocks story advDataID for num of item itemID, in one
	// transaction; ErrNotEnough if the user holds less. It reports false
	// (and takes nothing) if the story was unlocked already.
	UnlockAdv(userID int64, advDataID, itemID int, num int64) (bool, error)

	// LoginDays returns on how many game days the user has logged in.
	LoginDays(userID int64) (int, error)
	// AddLoginDay counts game day day once; it reports whether it was new.
	AddLoginDay(userID int64, day string) (bool, error)

	// BoxEvent returns the user's state in box event eventID (zero if
	// never played).
	BoxEvent(userID int64, eventID int) (*BoxEventState, error)
	// AddBoxDropChance gives the user one more box draw in box event
	// eventID.
	AddBoxDropChance(userID int64, eventID int) error
	// SaveBoxDraw uses chances draws of box event eventID (ErrNotEnough,
	// and nothing changed, if fewer are left), saves st's progress and
	// day count, counts the box items drawn and grants g.
	SaveBoxDraw(userID int64, eventID, chances int, st *BoxEventState, drawn []int, g *Grant) error
	// ReceiveBoxSpecialRewards records special rewards ids received (in
	// order) after the received ones before and grants g; ErrConflict (and
	// nothing changed) if other rewards were received meanwhile.
	ReceiveBoxSpecialRewards(userID int64, eventID int, received int, ids []int, g *Grant) error
	// QuestStageBests returns every player's record of the stages
	// stageIDs of questType, for rankings.
	QuestStageBests(questType int, stageIDs []int) ([]StageBest, error)

	Close() error
}

// StageBest is a player's record of one stage.
type StageBest struct {
	User       User
	StageID    int
	BestLove   int64
	PlayReport string
}

// BoxEventState is a player's progress in a box event.
type BoxEventState struct {
	Chances          int // lives played whose box is not drawn yet
	AdditionalPoint  int // toward the bonus box
	SpecialPoint     int // boxes counted toward the special rewards
	Day              string
	DayCount         int         // boxes drawn on Day
	ItemCounts       map[int]int // by box item, how often drawn (every box item)
	ReceivedSpecials []int       // special rewards received, in order
}

// Circle is a circle (guild); MemberNum counts its members.
type Circle struct {
	ID               string
	SearchKey        string
	Name             string
	Comment          string
	PolicyAction     int
	PolicyRecruiting int
	IconParts        string
	ChatRoomID       string
	Rank             int
	CreatedAt        time.Time
	MemberNum        int
}

// CircleFilter picks circles: by name (part of it), member count (at
// most), and policies (each 0 for any).
type CircleFilter struct {
	Name             string
	MaxMembers       int
	PolicyAction     int
	PolicyRecruiting int
}

// CircleMember is a player in a circle.
type CircleMember struct {
	CircleID  string
	User      User
	Position  int
	JoinedAt  time.Time
	ReadOrder int64
}

// CircleInvitation is a circle's invitation of a player (kind 1) or a
// player's request to join it (kind 2).
type CircleInvitation struct {
	ID       string
	CircleID string
	User     User
	Kind     int
	At       time.Time
}

// Circle invitation kinds.
const (
	CircleInvite      = 1
	CircleJoinRequest = 2
)

// CircleChat is a chat in a circle. UserID is the player it is by or
// about (PlayerID theirs); item requests ask for ItemNum of ItemID and
// have been given DonatedNum.
type CircleChat struct {
	OrderID    int64
	ID         string
	CircleID   string
	Type       int
	UserID     int64
	PlayerID   string
	Comment    string
	ItemID     int
	ItemNum    int
	DonatedNum int
	At         time.Time
}

// Link is another player tied to the user (a follow, friend or friend
// request): ID names the tie where it has one, At is when it was made.
type Link struct {
	ID   string
	User User
	At   time.Time
}

// FriendState is how one player stands with another.
type FriendState int

const (
	FriendStateNone      FriendState = iota
	FriendStateRequested             // the user sent a request
	FriendStateWaiting               // the other player sent a request
	FriendStateFriend
)

// ChapterMission is the user's progress on one chapter mission.
type ChapterMission struct {
	Progress int64
	Received bool
}
