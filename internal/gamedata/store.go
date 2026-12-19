package gamedata

import (
	"database/sql"
	"fmt"
	"log"
	"slices"
	"sort"
	"time"

	"link-like-lovelive/internal/enums"
)

// Store replaces the Java *Factory classes and their static maps. It is loaded
// once at startup and then only read, so it is safe for concurrent use.
type Store struct {
	AdvDatas                      *OrderedMap[int, *AdvDatasRecord]
	AdvSeries                     *OrderedMap[int, *AdvSeriesRecord]
	AdvDatasJa                    *OrderedMap[int, *AdvDatasRecord]  // nil without masterdata/ja
	AdvSeriesJa                   *OrderedMap[int, *AdvSeriesRecord] // nil without masterdata/ja
	CardDatas                     *OrderedMap[int, *CardDatasRecord]
	CardSeries                    *OrderedMap[int, *CardSeriesRecord]
	StyleMovies                   map[int][]*StyleMoviesRecord // by card series id
	StyleVoices                   map[int][]*StyleVoicesRecord // by card series id
	Characters                    *OrderedMap[int, *CharactersRecord]
	Comics                        *OrderedMap[int, *ComicsRecord]
	Musics                        *OrderedMap[int, *MusicsRecord]
	Seasons                       *OrderedMap[int, *SeasonsRecord]
	CardRarities                  *OrderedMap[int, *CardRaritiesRecord]
	Items                         *OrderedMap[int, *ItemsRecord]
	Missions                      *OrderedMap[int, *MissionsRecord]
	MissionRewards                map[int][]MissionRewardsRecord               // by missions id, in id order
	MissionAchieveRewards         map[int][]MissionAchieveRewardsRecord        // by mission type, in sort order
	BeginnerBannerRewards         map[int][]BeginnerMissionBannerRewardsRecord // by mission type, in id order
	CommonMissions                []CommonMissionsRecord                       // in order id order
	MusicScoreRewardDatas         *OrderedMap[int, *MusicScoreRewardDatasRecord]
	MusicDropSlots                map[int][]*MusicDropSlot            // by drop reward series
	musicScoreRewards             map[[2]int]*MusicScoreRewardsRecord // by {series, type}
	MusicLevels                   []MusicLevelsRecord                 // by TotalExp
	Tutorials                     []TutorialsRecord                   // file order
	Chapters                      *OrderedMap[int, *ChaptersRecord]
	ChapterCategories             []ChapterMissionCategorysRecord           // by CategoryID
	ChapterRanks                  []ChapterRanksRecord                      // by RequirePoint
	ChapterMissions               []ChapterMissionsRecord                   // in sort order
	ChapterPointRewards           map[int][]ChapterPointRewardsRecord       // by chapter id, by point
	ChapterPointRewardDetails     map[int][]ChapterPointRewardDetailsRecord // by chapter point reward id
	ChapterPortals                []ChapterPortalDatasRecord
	Emojis                        []EmojisRecord        // in order id order
	EmojiCategories               []EmojiCategoryRecord // in order id order
	BoxEventSeries                map[int]*BoxEventSeriesRecord
	CheerMembers                  []CheerMembersRecord
	CheerRankings                 map[int][]CheerRankingsRecord              // by character id, by start time
	CheerRewards                  map[int][]CheerRewardsRecord               // by cheer ranking id, by rank
	CheerRewardDatas              map[int64][]CheerRewardDatasRecord         // by cheer reward id
	BoxDatas                      map[int][]BoxDatasRecord                   // by box event, in id order
	BoxItemDatas                  map[int][]BoxItemDatasRecord               // by box, in id order
	SpecialRewardProgress         map[int][]SpecialRewardProgressDatasRecord // by box event, in order id order
	GradeChalSeasons              map[int]*GradeChalSeasonRecord
	GradeChalStages               map[int]*GradeChalQuestStagesRecord
	GradeChalSeasonStages         map[int][]*GradeChalQuestStagesRecord           // by season, in order id order
	GradeChalStageRewards         map[int][]GradeChalQuestStagesRewardsRecord     // by stage, in order id order
	GradeChalStageRewardData      map[int64][]GradeChalRewardDataRecord           // by stage reward
	GradeChalTotalScoreRewards    map[int][]GradeChalTotalScoreRewardsRecord      // by season, by total score
	GradeChalTotalScoreRewardData map[int64][]GradeChalRewardDataRecord           // by total score reward
	cardLevels                    map[[2]int]*CardLevelsRecord                    // by {level table, level}
	CardSkillLevelUpMaterials     map[[3]int]*CardSkillLevelUpMaterialsRecord     // by {card series, skill type, from level}
	CardLimitBreakMaterials       map[[2]int]*CardLimitBreakMaterialsRecord       // by {card series, limit break times}
	skillLvUpCosts                map[[2]int]map[int]int64                        // by {item series, from level}: item id to count
	CardEvolutionMaterials        *OrderedMap[int, *CardEvolutionMaterialsRecord] // by evolved card id

	// Rhythm game class missions and total missions.
	ClassDatas          map[int][]RhythmGameClassDatasRecord          // by condition type, in order id order
	ClassMissionRewards map[int][]RhythmGameClassMissionRewardsRecord // by class data id, in order id order
	TotalMissions       []RhythmGameTotalMissionsRecord               // in order id order
	TotalMissionRewards map[int][]RhythmGameTotalMissionRewardsRecord // by total mission id, in order id order

	// Live Grand Prix.
	GrandPrix             *OrderedMap[int, *GrandPrixRecord]
	GrandPrixSeries       map[int][]GrandPrixRhythmGameSeriesRecord // by grand prix id, in order id order
	GrandPrixPointBonuses map[int][]GrandPrixPointBonusesRecord     // by grand prix id
	// The school idol stage grand prix.
	GrandPrixQuestSeries       map[int][]GrandPrixQuestSeriesRecord // by grand prix id, in order id order
	GrandPrixQuestStages       *OrderedMap[int, *GrandPrixQuestStagesRecord]
	GrandPrixReleaseConditions map[int][]GrandPrixReleaseConditionRecord // by stage, in id order
	GrandPrixRewards           map[int][]GrandPrixRewardsRecord          // by grand prix id, in id order
	GrandPrixRewardDatas       map[int][]GrandPrixRewardDatasRecord      // by grand prix reward id, in id order
	// GrandPrixShifts is how far ReplayGrandPrix moved a grand prix.
	GrandPrixShifts      map[int]time.Duration
	GrandPrixDailyPoints []GrandPrixDailyPointsRecord // in id order
	PresentTexts         map[int]string

	// Raid events.
	RaidEvents             *OrderedMap[int, *RaidEventsRecord]
	RaidQuestSeries        map[int][]RaidQuestSeriesRecord // by raid event id, in id order
	RaidQuestStages        *OrderedMap[int, *RaidQuestStagesRecord]
	RaidReleaseConditions  map[int][]RaidQuestReleaseConditionRecord // by stage, in id order
	RaidDropRateUps        []RaidQuestDropRateUpRecord               // in id order
	RaidResources          map[int]*RaidResourceRecord               // by raid event id
	RaidResourceAddDates   map[int][]RaidResourceAddDateRecord       // by raid resource id, in time order
	RaidResourceRecoveries map[int][]RaidResourceRecoveryDatasRecord // by raid resource id, in order
	RaidRewards            map[int][]RaidRewardsRecord               // by raid event id, in id order
	RaidRewardDatas        map[int][]RaidRewardDatasRecord           // by raid reward id, in id order

	// Exchange shops (交換所) and shops, each in (order id, id) order but the
	// rates.
	ItemExchanges              []ItemExchangesRecord
	GpPrizeExchanges           []GpPrizeExchangesRecord
	StickerExchanges           []StickerExchangesRecord
	PetalExchangeRates         []PetalExchangeRatesRecord            // file order
	LimitBreakMaterialConverts []LimitBreakMaterialConvertRateRecord // in id order
	Shops                      []ShopsRecord
	SIsCaStore                 []SIsCaStoreDatasRecord

	// Login bonuses.
	LoginBonuses      []LoginBonusesRecord                  // by id
	EventLoginBonuses []EventLoginBonusesRecord             // by id
	LoginBonusRewards map[int][]LoginBonusRewardDatasRecord // by reward series, by day

	// Gacha.
	GachaSeries         *OrderedMap[int, *GachaSeriesRecord]
	GachaPrices         map[int]*GachaPriceRecord            // by gacha series id
	TicketOnlyGachas    map[int]*TicketOnlyGachasRecord      // by gacha series id
	ExchangePointRates  []ExchangePointRateRecord            // in id order
	GachaPrizes         map[int][]GachaPrizesRecord          // by gacha series id, in order id order
	GachaPrizeDatas     map[int64][]GachaPrizeDatasRecord    // by gacha prize id, in order id order
	LimitBreakMaterials map[int]LimitBreakMaterialRateRecord // by card series id
	FavoriteGifts       []CharacterFavoriteGiftsRecord
	GachaPools          map[int][]int // by gacha series id: card_datas ids (serverdata.db gacha_series_cards)
	SelectTickets       *OrderedMap[int, *SelectTicketSeriesRecord]
	SelectTicketRates   []SelectTicketExchangeRateRecord // in id order
	Generations         *OrderedMap[int, *GenerationsRecord]
	DeckPositions       []DeckMemberPositionsRecord     // by generation, then order
	RentalDecks         []RentalDecksRecord             // in id order
	RentalDeckCards     map[int][]RentalDeckCardsRecord // by rental deck, in id order
	RentalCards         map[int64]*RentalCardDatasRecord

	StandardAreas          *OrderedMap[int, *StandardQuestAreasRecord]
	StandardStages         *OrderedMap[int, *StandardQuestStagesRecord]
	AreaReleaseConditions  map[int][]QuestAreaReleaseConditionsRecord // by area
	StageReleaseConditions map[int][]QuestLiveReleaseConditionsRecord // by stage
	QuestSections          map[int][]QuestSectionsRecord              // by stage, in id order

	// Daily and dream lives, and the grades.
	DailySeries            *OrderedMap[int, *DailyQuestSeriesRecord]
	DailyStages            *OrderedMap[int, *DailyQuestStagesRecord]
	DailyReleaseConditions map[int][]DailyLiveReleaseConditionsRecord // by stage
	DreamSeries            *OrderedMap[int, *DreamQuestSeriesRecord]
	DreamStages            *OrderedMap[int, *DreamQuestStagesRecord]
	DreamReleaseConditions map[int][]DreamLiveReleaseConditionsRecord // by stage, in id order
	Grades                 *OrderedMap[int, *GradeRecord]
	GradeSteps             map[int]GradeDatasRecord // by grade num

	// Grade Quest.
	GradeSeasons          *OrderedMap[int, *GradeQuestSeasonRecord]
	GradeSeasonConditions map[int][]GradeQuestSeasonReleaseCondRecord // by season
	GradeSeries           *OrderedMap[int, *GradeQuestSeriesRecord]
	GradeSeriesConditions map[int][]GradeQuestSeriesReleaseCondRecord // by series
	GradeSquares          map[int][]GradeQuestSquareRecord            // by series, in id order
	GradeSquareDatas      *OrderedMap[int, *GradeQuestSquareDatasRecord]
	GradeStages           *OrderedMap[int, *GradeQuestStagesRecord]
	GradeMissions         map[int][]GradeQuestRewardsRecord        // by series, in id order
	GradeMissionRewards   map[int][]GradeQuestRewardsDatasRecord   // by mission, in id order
	GradeLivePointBonuses map[int][]GradeQuestLivePointBonusRecord // by series, in id order
	GradeRewards          *OrderedMap[int, *GradeRewardsRecord]
	GradeRewardDatas      map[int][]GradeRewardDatasRecord // by grade reward, in id order
	GradeAddSkills        map[int64]*GradeAddSkillsRecord

	// Music learning (learning lives) and music mastery.
	LearningSeries            *OrderedMap[int, *MusicLearningQuestSeriesRecord]
	LearningStages            *OrderedMap[int, *MusicLearningQuestStagesRecord]
	LearningReleaseConditions map[int][]LearningLiveReleaseConditionsRecord // by stage, in id order
	MusicMasteryLevels        map[int][]MusicMasteryLevelsRecord            // by music, by level
	Campaigns                 []CampaignRecord                              // in id order

	GachaCampaigns        []GachaCampaignsRecord       // in id order
	ExchangePointConverts []ExchangePointConvertRecord // in id order

	// Fan level experience tables, each sorted by TotalExp ascending.
	MemberFanLevels []MemberFanLevelsRecord
	SeasonFanLevels map[int][]SeasonFanLevelsRecord // by season id; 0 = default
	MusicScores     *OrderedMap[int, *MusicScoresRecord]
	Stickers        *OrderedMap[int, *StickersRecord]
	Archives        *ArchiveStore
	Withstations    *WithstationStore
	ArchiveDetails  map[string]*ArchiveDetail // by archives_id; see cmd/archivedetail
	NGWords         []string                  // words players may not use; see loadNGWords
	ResVersions     map[string]string         // x-res-version by client version; see loadResVersions
}

// loadOrdered loads a masterdata table into an insertion-ordered map keyed by key(row).
func loadOrdered[T any](dir, label string, key func(*T) int) (*OrderedMap[int, *T], error) {
	rows, err := LoadMaster[T](dir, label)
	if err != nil {
		return nil, err
	}
	m := NewOrderedMap[int, *T]()
	for i := range rows {
		m.Put(key(&rows[i]), &rows[i])
	}
	return m, nil
}

// Load reads every masterdata table from masterDir and the archive tables
// from the SQLite file at dbPath.
func Load(masterDir, dbPath string) (*Store, error) {
	s := &Store{
		AdvDatas:    NewOrderedMap[int, *AdvDatasRecord](),
		StyleMovies: map[int][]*StyleMoviesRecord{},
		StyleVoices: map[int][]*StyleVoicesRecord{},
	}
	var err error

	// --- adv ---
	if s.AdvSeries, err = loadOrdered(masterDir, "advseries.tsv", func(r *AdvSeriesRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	for _, series := range s.AdvSeries.Values() {
		series.Advs = NewOrderedMap[int, *AdvDatasRecord]()
	}
	advRows, err := LoadMaster[AdvDatasRecord](masterDir, "advdatas.tsv")
	if err != nil {
		return nil, err
	}
	for i := range advRows {
		d := &advRows[i]
		series, ok := s.AdvSeries.Get(d.AdvSeriesID)
		if !ok {
			return nil, fmt.Errorf("advdatas.tsv: adv %d references unknown adv series %d", d.ID, d.AdvSeriesID)
		}
		series.Advs.Put(d.ID, d)
		s.AdvDatas.Put(d.ID, d)
	}
	if err := s.loadAdvJa(masterDir); err != nil {
		return nil, err
	}

	// --- archive (SQLite) ---
	if s.Archives, err = loadArchives(dbPath); err != nil {
		return nil, err
	}
	if s.Withstations, err = loadWithstations(dbPath); err != nil {
		return nil, err
	}
	if s.NGWords, err = loadNGWords(dbPath); err != nil {
		return nil, err
	}
	if s.ArchiveDetails, err = loadArchiveDetails(dbPath); err != nil {
		return nil, err
	}
	if s.ResVersions, err = loadResVersions(dbPath); err != nil {
		return nil, err
	}

	// --- card ---
	if s.CardDatas, err = loadOrdered(masterDir, "carddatas.tsv", func(r *CardDatasRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.CardSeries, err = loadOrdered(masterDir, "cardseries.tsv", func(r *CardSeriesRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	movies, err := LoadMaster[StyleMoviesRecord](masterDir, "stylemovies.tsv")
	if err != nil {
		return nil, err
	}
	for i := range movies {
		m := &movies[i]
		s.StyleMovies[m.CardSeriesID] = append(s.StyleMovies[m.CardSeriesID], m)
	}
	voices, err := LoadMaster[StyleVoicesRecord](masterDir, "stylevoices.tsv")
	if err != nil {
		return nil, err
	}
	for i := range voices {
		v := &voices[i]
		s.StyleVoices[v.CardSeriesID] = append(s.StyleVoices[v.CardSeriesID], v)
	}

	// --- character / comics / music / sticker ---
	if s.Characters, err = loadOrdered(masterDir, "characters.tsv", func(r *CharactersRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.Comics, err = loadOrdered(masterDir, "comics.tsv", func(r *ComicsRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.Musics, err = loadOrdered(masterDir, "musics.tsv", func(r *MusicsRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.MusicScores, err = loadOrdered(masterDir, "musicscores.tsv", func(r *MusicScoresRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.Stickers, err = loadOrdered(masterDir, "stickers.tsv", func(r *StickersRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.MusicScoreRewardDatas, err = loadOrdered(masterDir, "musicscorerewarddatas.tsv", func(r *MusicScoreRewardDatasRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	rewards, err := LoadMaster[MusicScoreRewardsRecord](masterDir, "musicscorerewards.tsv")
	if err != nil {
		return nil, err
	}
	s.musicScoreRewards = make(map[[2]int]*MusicScoreRewardsRecord, len(rewards))
	for i := range rewards {
		s.musicScoreRewards[[2]int{rewards[i].ScoreRewardSeriesID, rewards[i].ScoreRewardType}] = &rewards[i]
	}
	if s.MusicLevels, err = LoadMaster[MusicLevelsRecord](masterDir, "musiclevels.tsv"); err != nil {
		return nil, err
	}
	sort.Slice(s.MusicLevels, func(i, j int) bool { return s.MusicLevels[i].TotalExp < s.MusicLevels[j].TotalExp })
	if err := s.loadMusicDrops(masterDir); err != nil {
		return nil, err
	}
	if s.Tutorials, err = LoadMaster[TutorialsRecord](masterDir, "tutorials.tsv"); err != nil {
		return nil, err
	}
	if s.Chapters, err = loadOrdered(masterDir, "chapters.tsv", func(r *ChaptersRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.ChapterCategories, err = LoadMaster[ChapterMissionCategorysRecord](masterDir, "chaptermissioncategorys.tsv"); err != nil {
		return nil, err
	}
	sort.Slice(s.ChapterCategories, func(i, j int) bool { return s.ChapterCategories[i].CategoryID < s.ChapterCategories[j].CategoryID })
	if s.ChapterRanks, err = LoadMaster[ChapterRanksRecord](masterDir, "chapterranks.tsv"); err != nil {
		return nil, err
	}
	sort.Slice(s.ChapterRanks, func(i, j int) bool { return s.ChapterRanks[i].RequirePoint < s.ChapterRanks[j].RequirePoint })
	if s.Missions, err = loadOrdered(masterDir, "missions.tsv", func(r *MissionsRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	missionRewards, err := LoadMaster[MissionRewardsRecord](masterDir, "missionrewards.tsv")
	if err != nil {
		return nil, err
	}
	sort.Slice(missionRewards, func(i, j int) bool { return missionRewards[i].ID < missionRewards[j].ID })
	s.MissionRewards = make(map[int][]MissionRewardsRecord)
	for _, r := range missionRewards {
		s.MissionRewards[r.MissionsID] = append(s.MissionRewards[r.MissionsID], r)
	}
	achieveRewards, err := LoadMaster[MissionAchieveRewardsRecord](masterDir, "missionachieverewards.tsv")
	if err != nil {
		return nil, err
	}
	sort.Slice(achieveRewards, func(i, j int) bool { return achieveRewards[i].SortOrder < achieveRewards[j].SortOrder })
	s.MissionAchieveRewards = make(map[int][]MissionAchieveRewardsRecord)
	for _, r := range achieveRewards {
		s.MissionAchieveRewards[r.MissionType] = append(s.MissionAchieveRewards[r.MissionType], r)
	}
	bannerRewards, err := LoadMaster[BeginnerMissionBannerRewardsRecord](masterDir, "beginnermissionbannerrewards.tsv")
	if err != nil {
		return nil, err
	}
	sort.SliceStable(bannerRewards, func(i, j int) bool { return bannerRewards[i].ID < bannerRewards[j].ID })
	s.BeginnerBannerRewards = make(map[int][]BeginnerMissionBannerRewardsRecord)
	for _, r := range bannerRewards {
		s.BeginnerBannerRewards[r.MissionType] = append(s.BeginnerBannerRewards[r.MissionType], r)
	}
	if s.CommonMissions, err = LoadMaster[CommonMissionsRecord](masterDir, "commonmissions.tsv"); err != nil {
		return nil, err
	}
	sort.Slice(s.CommonMissions, func(i, j int) bool { return s.CommonMissions[i].OrderID < s.CommonMissions[j].OrderID })
	levels, err := LoadMaster[CardLevelsRecord](masterDir, "cardlevels.tsv")
	if err != nil {
		return nil, err
	}
	s.SetCardLevels(levels)
	lvUpItems, err := LoadMaster[RhythmGameSkillLvUpItemsRecord](masterDir, "rhythmgameskilllvupitems.tsv")
	if err != nil {
		return nil, err
	}
	lvUpDetails, err := LoadMaster[RhythmGameSkillLvUpItemDetailsRecord](masterDir, "rhythmgameskilllvupitemdetails.tsv")
	if err != nil {
		return nil, err
	}
	s.SetSkillLvUpCosts(lvUpItems, lvUpDetails)
	if err := s.loadCardGrowth(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadClassMissions(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadGrandPrix(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadRaidEvents(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadExchanges(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadShops(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadChapterMissions(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadEmojis(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadBoxEvents(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadCheer(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadGradeChallenge(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadLoginBonuses(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadDecks(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadDailyDream(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadGrade(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadLearning(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadQuests(masterDir); err != nil {
		return nil, err
	}
	if err := s.loadGacha(masterDir, dbPath); err != nil {
		return nil, err
	}
	if s.CardEvolutionMaterials, err = loadOrdered(masterDir, "cardevolutionmaterials.tsv", func(r *CardEvolutionMaterialsRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.Items, err = loadOrdered(masterDir, "items.tsv", func(r *ItemsRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.CardRarities, err = loadOrdered(masterDir, "cardrarities.tsv", func(r *CardRaritiesRecord) int { return r.ID }); err != nil {
		return nil, err
	}
	if s.Seasons, err = loadOrdered(masterDir, "seasons.tsv", func(r *SeasonsRecord) int { return r.ID }); err != nil {
		return nil, err
	}

	// --- fan levels ---
	if s.MemberFanLevels, err = LoadMaster[MemberFanLevelsRecord](masterDir, "memberfanlevels.tsv"); err != nil {
		return nil, err
	}
	sort.Slice(s.MemberFanLevels, func(i, j int) bool { return s.MemberFanLevels[i].TotalExp < s.MemberFanLevels[j].TotalExp })
	seasonRows, err := LoadMaster[SeasonFanLevelsRecord](masterDir, "seasonfanlevels.tsv")
	if err != nil {
		return nil, err
	}
	s.SeasonFanLevels = map[int][]SeasonFanLevelsRecord{}
	for _, r := range seasonRows {
		s.SeasonFanLevels[r.SeasonID] = append(s.SeasonFanLevels[r.SeasonID], r)
	}
	for _, rows := range s.SeasonFanLevels {
		sort.Slice(rows, func(i, j int) bool { return rows[i].TotalExp < rows[j].TotalExp })
	}
	return s, nil
}

// CardData returns the card or nil.
func (s *Store) CardData(id int) *CardDatasRecord {
	v, _ := s.CardDatas.Get(id)
	return v
}

// Character returns the character or nil.
func (s *Store) Character(id int) *CharactersRecord {
	v, _ := s.Characters.Get(id)
	return v
}

// CurrentSeason returns the season whose [StartTime, EndTime] contains t (the
// latest-starting one if several do), or nil.
// CurrentChapter is the chapter running at t; when none is, the latest one
// that has started (the masterdata may be older than the clock), or nil.
func (s *Store) CurrentChapter(t time.Time) *ChaptersRecord {
	var running, latest *ChaptersRecord
	for _, c := range s.Chapters.Values() {
		if t.Before(c.StartTime) {
			continue
		}
		if latest == nil || c.StartTime.After(latest.StartTime) {
			latest = c
		}
		if !t.After(c.EndTime) && (running == nil || c.StartTime.After(running.StartTime)) {
			running = c
		}
	}
	if running != nil {
		return running
	}
	return latest
}

// ChapterRank is the highest rank reached with point chapter points, and
// whether it is the last rank; nil when no rank is reached.
func (s *Store) ChapterRank(point int64) (*ChapterRanksRecord, bool) {
	var rank *ChapterRanksRecord
	for i := range s.ChapterRanks {
		if s.ChapterRanks[i].RequirePoint > point {
			break
		}
		rank = &s.ChapterRanks[i]
	}
	return rank, rank != nil && rank == &s.ChapterRanks[len(s.ChapterRanks)-1]
}

func (s *Store) CurrentSeason(t time.Time) *SeasonsRecord {
	var cur *SeasonsRecord
	for _, se := range s.Seasons.Values() {
		if t.Before(se.StartTime) || t.After(se.EndTime) {
			continue
		}
		if cur == nil || se.StartTime.After(cur.StartTime) {
			cur = se
		}
	}
	return cur
}

// MemberFanLevel is the member fan level reached with exp cumulative
// experience (1 when below every threshold).
func (s *Store) MemberFanLevel(exp int64) int {
	level := 1
	for _, r := range s.MemberFanLevels {
		if int64(r.TotalExp) > exp {
			break
		}
		level = r.Level
	}
	return level
}

// SeasonFanLevel is the season fan level reached with exp experience in
// seasonID, using the default table (season 0) if the season has none.
func (s *Store) SeasonFanLevel(seasonID int, exp int64) int {
	rows, ok := s.SeasonFanLevels[seasonID]
	if !ok {
		rows = s.SeasonFanLevels[0]
	}
	level := 1
	for _, r := range rows {
		if int64(r.TotalExp) > exp {
			break
		}
		level = r.Level
	}
	return level
}

// MemberFanProgress is how far exp cumulative experience is into its
// member fan level, from 0 to 1 (0 at the top level).
func (s *Store) MemberFanProgress(exp int64) float32 {
	for _, r := range s.MemberFanLevels {
		if int64(r.TotalExp) > exp {
			return levelProgress(exp, r.TotalExp, r.Exp)
		}
	}
	return 0
}

// SeasonFanProgress is MemberFanProgress for the season fan level of
// seasonID (the default table if the season has none).
func (s *Store) SeasonFanProgress(seasonID int, exp int64) float32 {
	for _, r := range s.seasonFanRows(seasonID) {
		if int64(r.TotalExp) > exp {
			return levelProgress(exp, r.TotalExp, r.Exp)
		}
	}
	return 0
}

// MaxSeasonFanLevel is the top season fan level of seasonID.
func (s *Store) MaxSeasonFanLevel(seasonID int) int {
	top := 1
	for _, r := range s.seasonFanRows(seasonID) {
		top = max(top, r.Level)
	}
	return top
}

func (s *Store) seasonFanRows(seasonID int) []SeasonFanLevelsRecord {
	if rows, ok := s.SeasonFanLevels[seasonID]; ok {
		return rows
	}
	return s.SeasonFanLevels[0]
}

// levelProgress is how far exp is into the level that ends at total, which
// takes need experience.
func levelProgress(exp int64, total, need int) float32 {
	if need <= 0 {
		return 0
	}
	return float32(exp-int64(total-need)) / float32(need)
}

// IsMemberCard reports whether c is a card of a member with a fan level
// (characters.tsv is_exist_fan_lv). Unit cards (characters such as 1020
// "102期生" or 1044 Edelied) and 1011 大賀美沙知 are not; new accounts start
// with member cards only.
func (s *Store) IsMemberCard(c *CardDatasRecord) bool {
	if s.Characters == nil {
		return true
	}
	ch, ok := s.Characters.Get(c.CharactersID)
	return ok && ch.IsExistFanLv == enums.IsExistFanLvTrue
}

// NextEvolution is the card series stage after card c, and how many
// member fan levels with c's character it needs (0: none); nil when c is
// the last stage.
func (s *Store) NextEvolution(c *CardDatasRecord) (*CardDatasRecord, int) {
	if s.CardSeries == nil {
		return nil, 0
	}
	se, ok := s.CardSeries.Get(c.CardSeriesID)
	if !ok {
		return nil, 0
	}
	stages := [...]int{se.Evolution0ID, se.Evolution1ID, se.Evolution2ID, se.Evolution3ID, se.Evolution4ID}
	required := [...]int{0, 0, 0, se.Evolution3RequiredFanLv, se.Evolution4RequiredFanLv}
	for i := range stages {
		if stages[i] != c.ID {
			continue
		}
		for j := i + 1; j < len(stages); j++ {
			if next := s.CardData(stages[j]); stages[j] != 0 && next != nil {
				return next, required[j]
			}
		}
		return nil, 0
	}
	return nil, 0
}

// EvolutionFanPoint is the fan points the evolution into stage c grants
// (cardseries.tsv evolutionN_fan_lv_pt).
func (s *Store) EvolutionFanPoint(c *CardDatasRecord) int64 {
	if s.CardSeries == nil {
		return 0
	}
	se, ok := s.CardSeries.Get(c.CardSeriesID)
	if !ok {
		return 0
	}
	switch c.ID {
	case se.Evolution1ID:
		return int64(se.Evolution1FanLvPt)
	case se.Evolution2ID:
		return int64(se.Evolution2FanLvPt)
	case se.Evolution3ID:
		return int64(se.Evolution3FanLvPt)
	case se.Evolution4ID:
		return int64(se.Evolution4FanLvPt)
	}
	return 0
}

// BaseCards returns, for every card series (cardseries.tsv order), the card
// a player gets when obtaining it: its first evolution stage that exists in
// carddatas.tsv. LR/DR series have no stage 0 and start at stage 1; series
// with no card at all (placeholders) are skipped. A player owns one card per
// series; evolving it replaces the card id with the next stage.
func (s *Store) BaseCards() []*CardDatasRecord {
	var out []*CardDatasRecord
	for _, se := range s.CardSeries.Values() {
		for _, id := range []int{se.Evolution0ID, se.Evolution1ID, se.Evolution2ID, se.Evolution3ID, se.Evolution4ID} {
			if c := s.CardData(id); id != 0 && c != nil {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// SetCardLevels sets the style level costs (cardlevels.tsv rows).
func (s *Store) SetCardLevels(levels []CardLevelsRecord) {
	s.cardLevels = make(map[[2]int]*CardLevelsRecord, len(levels))
	for i := range levels {
		s.cardLevels[[2]int{levels[i].Rarity, levels[i].Level}] = &levels[i]
	}
}

// SetSkillLvUpCosts sets the rhythm game skill level up costs
// (rhythmgameskilllvupitems.tsv and rhythmgameskilllvupitemdetails.tsv rows).
func (s *Store) SetSkillLvUpCosts(items []RhythmGameSkillLvUpItemsRecord, details []RhythmGameSkillLvUpItemDetailsRecord) {
	bySeries := map[int]map[int]int64{}
	for _, d := range details {
		if bySeries[d.ItemDetailSeriesID] == nil {
			bySeries[d.ItemDetailSeriesID] = map[int]int64{}
		}
		bySeries[d.ItemDetailSeriesID][d.CostItemsID] += d.CostNum
	}
	s.skillLvUpCosts = make(map[[2]int]map[int]int64, len(items))
	for _, it := range items {
		s.skillLvUpCosts[[2]int{it.ItemSeriesID, it.SkillLevel}] = bySeries[it.ItemDetailSeriesID]
	}
}

// SkillLvUpCost is what raising a rhythm game skill of level up item series
// itemSeriesID from level `from` to `to` costs, item id to count; false if
// a step in between has no cost row (the level is past the max).
func (s *Store) SkillLvUpCost(itemSeriesID, from, to int) (map[int]int64, bool) {
	total := map[int]int64{}
	for lv := from; lv < to; lv++ {
		step, ok := s.skillLvUpCosts[[2]int{itemSeriesID, lv}]
		if !ok {
			return nil, false
		}
		for id, n := range step {
			total[id] += n
		}
	}
	return total, true
}

// cardLevelTable maps a card rarity to its cardlevels.tsv table: the m*
// rarities level like their base rarity, BR like UR, LR like DR.
func cardLevelTable(rarity int) int {
	switch rarity {
	case 3, 93:
		return 3
	case 4, 94:
		return 4
	case 5, 9, 95, 99:
		return 5
	case 7, 8:
		return 8
	}
	return rarity
}

// StyleLevelTotalExp is the Style Pt. a card of rarity needs to go from
// style level 1 to level; false if the table has no such level.
func (s *Store) StyleLevelTotalExp(rarity, level int) (int64, bool) {
	if level <= 1 {
		return 0, true
	}
	r, ok := s.cardLevels[[2]int{cardLevelTable(rarity), level}]
	if !ok {
		return 0, false
	}
	return r.TotalExp, true
}

// MissionsOfType returns the missions of missionType ordered by sort order,
// then id.
func (s *Store) MissionsOfType(missionType int) []*MissionsRecord {
	var out []*MissionsRecord
	for _, m := range s.Missions.Values() {
		if m.MissionType == missionType {
			out = append(out, m)
		}
	}
	slices.SortStableFunc(out, func(a, b *MissionsRecord) int {
		if a.SortOrder != b.SortOrder {
			return a.SortOrder - b.SortOrder
		}
		return a.ID - b.ID
	})
	return out
}

// MusicScoreReward returns the grade table of a score reward series for
// rewardType (0 = high score, 1-4 = max combo on that difficulty), or nil.
func (s *Store) MusicScoreReward(seriesID, rewardType int) *MusicScoreRewardsRecord {
	return s.musicScoreRewards[[2]int{seriesID, rewardType}]
}

// MusicMasteryLevel is the music mastery level for exp (1 below every
// threshold).
func (s *Store) MusicMasteryLevel(exp int64) int {
	level := 1
	for _, r := range s.MusicLevels {
		if exp >= r.TotalExp {
			level = max(level, r.Level)
		}
	}
	return level
}

// GainMusicExp is the mastery experience for clearing difficulty (1-4).
func (r *MusicScoresRecord) GainMusicExp(difficulty int) int {
	return pick(difficulty, r.NormalGainMusicExp, r.HardGainMusicExp, r.ExpertGainMusicExp, r.MasterGainMusicExp)
}

// MaxCombo is the note count of the chart for difficulty (1-4).
func (r *MusicScoresRecord) MaxCombo(difficulty int) int {
	return pick(difficulty, r.NormalMaxCombo, r.HardMaxCombo, r.ExpertMaxCombo, r.MasterMaxCombo)
}

func pick(difficulty int, v ...int) int {
	if difficulty < 1 || difficulty > len(v) {
		return 0
	}
	return v[difficulty-1]
}

// loadClassMissions loads the rhythm game class missions, total missions
// and their rewards.
func (s *Store) loadClassMissions(dir string) error {
	classes, err := LoadMaster[RhythmGameClassDatasRecord](dir, "rhythmgameclassdatas.tsv")
	if err != nil {
		return err
	}
	classRewards, err := LoadMaster[RhythmGameClassMissionRewardsRecord](dir, "rhythmgameclassmissionrewards.tsv")
	if err != nil {
		return err
	}
	totals, err := LoadMaster[RhythmGameTotalMissionsRecord](dir, "rhythmgametotalmissions.tsv")
	if err != nil {
		return err
	}
	totalRewards, err := LoadMaster[RhythmGameTotalMissionRewardsRecord](dir, "rhythmgametotalmissionrewards.tsv")
	if err != nil {
		return err
	}
	s.SetClassMissions(classes, classRewards, totals, totalRewards)
	return nil
}

// SetClassMissions indexes the rhythm game class and total mission tables.
func (s *Store) SetClassMissions(classes []RhythmGameClassDatasRecord, classRewards []RhythmGameClassMissionRewardsRecord,
	totals []RhythmGameTotalMissionsRecord, totalRewards []RhythmGameTotalMissionRewardsRecord) {
	s.ClassDatas = map[int][]RhythmGameClassDatasRecord{}
	for _, r := range classes {
		s.ClassDatas[r.RhythmGameConditionType] = append(s.ClassDatas[r.RhythmGameConditionType], r)
	}
	for _, rows := range s.ClassDatas {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	s.ClassMissionRewards = map[int][]RhythmGameClassMissionRewardsRecord{}
	for _, r := range classRewards {
		s.ClassMissionRewards[r.RhythmGameClassDatasID] = append(s.ClassMissionRewards[r.RhythmGameClassDatasID], r)
	}
	for _, rows := range s.ClassMissionRewards {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	s.TotalMissions = slices.Clone(totals)
	sort.SliceStable(s.TotalMissions, func(i, j int) bool { return s.TotalMissions[i].OrderID < s.TotalMissions[j].OrderID })
	s.TotalMissionRewards = map[int][]RhythmGameTotalMissionRewardsRecord{}
	for _, r := range totalRewards {
		s.TotalMissionRewards[r.RhythmGameTotalMissionsID] = append(s.TotalMissionRewards[r.RhythmGameTotalMissionsID], r)
	}
	for _, rows := range s.TotalMissionRewards {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
}

// loadGrandPrix loads the grand prix, their rhythm game stages and point
// bonuses.
func (s *Store) loadGrandPrix(dir string) error {
	var err error
	if s.GrandPrix, err = loadOrdered(dir, "grandprix.tsv", func(r *GrandPrixRecord) int { return r.ID }); err != nil {
		return err
	}
	series, err := LoadMaster[GrandPrixRhythmGameSeriesRecord](dir, "grandprixrhythmgameseries.tsv")
	if err != nil {
		return err
	}
	bonuses, err := LoadMaster[GrandPrixPointBonusesRecord](dir, "grandprixpointbonuses.tsv")
	if err != nil {
		return err
	}
	s.SetGrandPrixSeries(series, bonuses)
	return s.loadGrandPrixQuest(dir)
}

// SetGrandPrixSeries indexes the grand prix stages and point bonuses.
func (s *Store) SetGrandPrixSeries(series []GrandPrixRhythmGameSeriesRecord, bonuses []GrandPrixPointBonusesRecord) {
	s.GrandPrixSeries = map[int][]GrandPrixRhythmGameSeriesRecord{}
	for _, r := range series {
		s.GrandPrixSeries[r.GrandPrixesID] = append(s.GrandPrixSeries[r.GrandPrixesID], r)
	}
	for _, rows := range s.GrandPrixSeries {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	s.GrandPrixPointBonuses = map[int][]GrandPrixPointBonusesRecord{}
	for _, r := range bonuses {
		s.GrandPrixPointBonuses[r.GrandPrixesID] = append(s.GrandPrixPointBonuses[r.GrandPrixesID], r)
	}
}

// GrandPrixStage returns the grand prix stage seriesID and its grand prix,
// or nils.
func (s *Store) GrandPrixStage(seriesID int) (*GrandPrixRhythmGameSeriesRecord, *GrandPrixRecord) {
	if s.GrandPrix == nil {
		return nil, nil
	}
	for gpID, rows := range s.GrandPrixSeries {
		for i := range rows {
			if rows[i].ID == seriesID {
				gp, ok := s.GrandPrix.Get(gpID)
				if !ok {
					return nil, nil
				}
				return &rows[i], gp
			}
		}
	}
	return nil, nil
}

// loadGacha loads the gacha tables, and the gacha pools from the server
// data db (none if it has no gacha_series_cards table).
func (s *Store) loadGacha(dir, dbPath string) error {
	var err error
	if s.GachaSeries, err = loadOrdered(dir, "gachaseries.tsv", func(r *GachaSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	s.GachaPrices = map[int]*GachaPriceRecord{}
	for _, f := range []struct {
		label string
		gift  bool
	}{{"giftbonusgachas.tsv", true}, {"giftlessgachas.tsv", false}} {
		rows, err := LoadMaster[GachaPriceRecord](dir, f.label)
		if err != nil {
			return err
		}
		for i := range rows {
			rows[i].GiftBonus = f.gift
			s.GachaPrices[rows[i].ID] = &rows[i]
		}
	}
	tickets, err := LoadMaster[TicketOnlyGachasRecord](dir, "ticketonlygachas.tsv")
	if err != nil {
		return err
	}
	s.TicketOnlyGachas = map[int]*TicketOnlyGachasRecord{}
	for i := range tickets {
		s.TicketOnlyGachas[tickets[i].ID] = &tickets[i]
	}
	if s.ExchangePointRates, err = LoadMaster[ExchangePointRateRecord](dir, "exchangepointrate.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.ExchangePointRates, func(i, j int) bool { return s.ExchangePointRates[i].ID < s.ExchangePointRates[j].ID })
	prizes, err := LoadMaster[GachaPrizesRecord](dir, "gachaprizes.tsv")
	if err != nil {
		return err
	}
	s.GachaPrizes = map[int][]GachaPrizesRecord{}
	for _, r := range prizes {
		s.GachaPrizes[r.GachaSeriesID] = append(s.GachaPrizes[r.GachaSeriesID], r)
	}
	for _, rows := range s.GachaPrizes {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	prizeDatas, err := LoadMaster[GachaPrizeDatasRecord](dir, "gachaprizedatas.tsv")
	if err != nil {
		return err
	}
	s.GachaPrizeDatas = map[int64][]GachaPrizeDatasRecord{}
	for _, r := range prizeDatas {
		s.GachaPrizeDatas[r.GachaPrizeID] = append(s.GachaPrizeDatas[r.GachaPrizeID], r)
	}
	for _, rows := range s.GachaPrizeDatas {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	materials, err := LoadMaster[LimitBreakMaterialRateRecord](dir, "limitbreakmaterialrate.tsv")
	if err != nil {
		return err
	}
	s.LimitBreakMaterials = map[int]LimitBreakMaterialRateRecord{}
	for _, r := range materials {
		s.LimitBreakMaterials[r.CardSeriesID] = r
	}
	if s.FavoriteGifts, err = LoadMaster[CharacterFavoriteGiftsRecord](dir, "characterfavoritegifts.tsv"); err != nil {
		return err
	}
	if s.SelectTickets, err = loadOrdered(dir, "selectticketseries.tsv", func(r *SelectTicketSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.SelectTicketRates, err = LoadMaster[SelectTicketExchangeRateRecord](dir, "selectticketexchangerate.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.SelectTicketRates, func(i, j int) bool { return s.SelectTicketRates[i].ID < s.SelectTicketRates[j].ID })
	if s.GachaCampaigns, err = LoadMaster[GachaCampaignsRecord](dir, "gachacampaigns.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.GachaCampaigns, func(i, j int) bool { return s.GachaCampaigns[i].ID < s.GachaCampaigns[j].ID })
	if s.ExchangePointConverts, err = LoadMaster[ExchangePointConvertRecord](dir, "exchangepointconvert.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.ExchangePointConverts, func(i, j int) bool { return s.ExchangePointConverts[i].ID < s.ExchangePointConverts[j].ID })
	s.GachaPools, err = loadGachaPools(dbPath)
	return err
}

// loadGachaPools reads the gacha pools (by gacha series id, in order) from
// the server data db; see cmd/gachapool.
func loadGachaPools(dbPath string) (map[int][]int, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	pools := map[int][]int{}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'gacha_series_cards'`).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		log.Printf("serverdata.db has no gacha_series_cards: gacha pools are empty (see cmd/gachapool)")
		return pools, nil
	}
	err = queryRows(db, `SELECT gacha_series_id, card_datas_id FROM gacha_series_cards ORDER BY gacha_series_id, order_no`, func(rs *sql.Rows) error {
		var series, card int
		if err := rs.Scan(&series, &card); err != nil {
			return err
		}
		pools[series] = append(pools[series], card)
		return nil
	})
	return pools, err
}

// loadDecks reads the school idol stage deck tables.
func (s *Store) loadDecks(dir string) error {
	var err error
	if s.Generations, err = loadOrdered(dir, "generations.tsv", func(r *GenerationsRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.DeckPositions, err = LoadMaster[DeckMemberPositionsRecord](dir, "deckmemberpositions.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.DeckPositions, func(i, j int) bool {
		a, b := s.DeckPositions[i], s.DeckPositions[j]
		if a.GenerationsID != b.GenerationsID {
			return a.GenerationsID < b.GenerationsID
		}
		return a.OrderID < b.OrderID
	})
	if s.RentalDecks, err = LoadMaster[RentalDecksRecord](dir, "rentaldecks.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.RentalDecks, func(i, j int) bool { return s.RentalDecks[i].ID < s.RentalDecks[j].ID })
	cards, err := LoadMaster[RentalDeckCardsRecord](dir, "rentaldeckcards.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(cards, func(i, j int) bool { return cards[i].ID < cards[j].ID })
	s.RentalDeckCards = map[int][]RentalDeckCardsRecord{}
	for _, c := range cards {
		s.RentalDeckCards[c.RentalDecksID] = append(s.RentalDeckCards[c.RentalDecksID], c)
	}
	rental, err := LoadMaster[RentalCardDatasRecord](dir, "rentalcarddatas.tsv")
	if err != nil {
		return err
	}
	s.RentalCards = map[int64]*RentalCardDatasRecord{}
	for i := range rental {
		s.RentalCards[rental[i].ID] = &rental[i]
	}
	return nil
}

// DeckPositionsAt is generation gen's deck positions open at t, by order.
func (s *Store) DeckPositionsAt(gen int, t time.Time) []DeckMemberPositionsRecord {
	var out []DeckMemberPositionsRecord
	for _, p := range s.DeckPositions {
		if p.GenerationsID == gen && !t.Before(p.StartTime) && t.Before(p.EndTime) {
			out = append(out, p)
		}
	}
	return out
}
