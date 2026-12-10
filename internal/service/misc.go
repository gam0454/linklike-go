package service

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// --- user ---

// SetSimpleTutorialFinish is user/set_simple_tutorial_finish: u finished a
// simple tutorial (home's finished_simple_tutorial_list then lists it).
func (s *UserService) SetSimpleTutorialFinish(u *userdata.User, req *dto.UserSetSimpleTutorialFinishRequest) (*dto.Empty, error) {
	if req.ContentsID <= 0 {
		return nil, fmt.Errorf("set_simple_tutorial_finish: contents %d: %w", req.ContentsID, ErrBadRequest)
	}
	return nil, s.users.FinishSimpleTutorial(u.ID, int(req.ContentsID))
}

// SetContentsReleaseEffectHistory is
// user/set_contents_release_effect_history: u saw a contents' release
// effect.
func (s *UserService) SetContentsReleaseEffectHistory(u *userdata.User, req *dto.UserSetContentsReleaseEffectHistoryRequest) (dto.UserSetContentsReleaseEffectHistoryResponse, error) {
	if req.ContentsID <= 0 {
		return dto.UserSetContentsReleaseEffectHistoryResponse{}, fmt.Errorf("set_contents_release_effect_history: contents %d: %w", req.ContentsID, ErrBadRequest)
	}
	if err := s.users.SetContentsReleaseEffect(u.ID, req.ContentsID); err != nil {
		return dto.UserSetContentsReleaseEffectHistoryResponse{}, err
	}
	return dto.UserSetContentsReleaseEffectHistoryResponse{ContentsID: req.ContentsID, Status: enums.ContentsReleaseEffectTypeReleased}, nil
}

// JewelGetHistory is user/jewel/get_history: u's SIsCa. SIsCa spending is
// not recorded, so the history is empty.
func (s *UserService) JewelGetHistory(u *userdata.User) (dto.UserJewelGetHistoryResponse, error) {
	return dto.UserJewelGetHistoryResponse{
		JewelFree:      u.JewelFree,
		JewelPaid:      u.JewelPaidApple + u.JewelPaidGoogle,
		JewelHistories: []dto.JewelHistory{},
	}, nil
}

// GetDetail is user/item/get_detail: one of u's item stacks with the
// item's name and description. Where to get it (quest_list) is not filled
// in.
func (s *ItemService) GetDetail(u *userdata.User, req *dto.UserItemGetDetailRequest) (dto.UserItemGetDetailResponse, error) {
	items, err := s.users.Items(u.ID)
	if err != nil {
		return dto.UserItemGetDetailResponse{}, err
	}
	i := slices.IndexFunc(items, func(it userdata.Item) bool { return it.ID == req.DItemDatasID })
	if i < 0 {
		return dto.UserItemGetDetailResponse{}, fmt.Errorf("player %s has no item stack %q: %w", u.PlayerID, req.DItemDatasID, ErrBadRequest)
	}
	it := items[i]
	m, ok := s.store.Items.Get(it.ItemID)
	if !ok {
		return dto.UserItemGetDetailResponse{}, fmt.Errorf("item %d is not in masterdata: %w", it.ItemID, ErrBadRequest)
	}
	return dto.UserItemGetDetailResponse{
		DItemDatasID:  it.ID,
		ItemType:      enums.ItemType(m.ItemType),
		Name:          m.Name,
		Description:   m.Description,
		ItemNum:       it.Num,
		QuestList:     []dto.ItemGetQuest{},
		LimitDateTime: it.LimitDateTime,
	}, nil
}

// --- card display ---

// ownedOfSeries is u's card of card series seriesID (nil if none).
func ownedOfSeries(store *gamedata.Store, users userdata.Store, u *userdata.User, seriesID int) (*gamedata.CardDatasRecord, error) {
	cards, err := users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	var best *gamedata.CardDatasRecord
	for _, c := range cards {
		if d := store.CardData(c.CardDatasID); d != nil && d.CardSeriesID == seriesID && (best == nil || d.EvolveTimes > best.EvolveTimes) {
			best = d
		}
	}
	return best, nil
}

// displayCard is the card u shows for seriesID: the one chosen, else the
// owned one.
func (s *CardService) displayCard(u *userdata.User, seriesID int) (int, *gamedata.CardDatasRecord, error) {
	owned, err := ownedOfSeries(s.store, s.users, u, seriesID)
	if err != nil {
		return 0, nil, err
	}
	if owned == nil {
		return 0, nil, fmt.Errorf("player %s owns no card of series %d: %w", u.PlayerID, seriesID, ErrBadRequest)
	}
	id, err := s.users.CardDisplay(u.ID, seriesID)
	if err != nil {
		return 0, nil, err
	}
	if id == 0 {
		id = owned.ID
	}
	return id, owned, nil
}

// GetDisplayData is card/get_display_data: which evolution u shows for a
// card series.
func (s *CardService) GetDisplayData(u *userdata.User, req *dto.CardGetInfoRequest) (dto.CardGetInfoResponse, error) {
	id, _, err := s.displayCard(u, req.BaseCardSeriesID)
	return dto.CardGetInfoResponse{BaseCardSeriesID: req.BaseCardSeriesID, DisplayCardID: id}, err
}

// SetDisplayData is card/set_display_data: u shows another evolution of a
// card series, one u's card has reached.
func (s *CardService) SetDisplayData(u *userdata.User, req *dto.CardSetInfoRequest) (dto.CardSetInfoResponse, error) {
	before, owned, err := s.displayCard(u, req.BaseCardSeriesID)
	if err != nil {
		return dto.CardSetInfoResponse{}, err
	}
	d := s.store.CardData(req.DisplayCardID)
	if d == nil || d.CardSeriesID != req.BaseCardSeriesID || d.EvolveTimes > owned.EvolveTimes {
		return dto.CardSetInfoResponse{}, fmt.Errorf("card %d cannot be shown for series %d: %w", req.DisplayCardID, req.BaseCardSeriesID, ErrBadRequest)
	}
	if err := s.users.SetCardDisplay(u.ID, req.BaseCardSeriesID, req.DisplayCardID); err != nil {
		return dto.CardSetInfoResponse{}, err
	}
	return dto.CardSetInfoResponse{BaseCardSeriesID: req.BaseCardSeriesID, BeforeDisplayCardID: before, AfterDisplayCardID: req.DisplayCardID}, nil
}

// --- collection ---

// emojiJoinMembership is emojis.tsv's requirement type of membership
// emojis.
const emojiJoinMembership = 8

// GetEmojiList is collection/get_emoji_list: every open emoji category, the
// membership ones locked (memberships do not exist here), with their emojis.
func (s *CollectionService) GetEmojiList(u *userdata.User) (dto.GetEmojiListResponse, error) {
	now := time.Now()
	out := dto.GetEmojiListResponse{EmojiInfoList: []dto.EmojiInfoList{}, EmojiList: []int{}, MembershipList: []int{}}
	for _, c := range s.store.EmojiCategories {
		if !released(c.StartTime, c.EndTime, now) {
			continue
		}
		info := dto.EmojiInfoList{MEmojiCategoriesID: fmt.Sprint(c.ID), IsRelease: true, EmojiList: []dto.EmojiList{}}
		for _, e := range s.store.Emojis {
			if e.Category != c.ID {
				continue
			}
			info.EmojiList = append(info.EmojiList, dto.EmojiList{MEmojisID: fmt.Sprint(e.ID)})
			if e.RequirementType == emojiJoinMembership {
				info.IsRelease = false
				continue
			}
			out.EmojiList = append(out.EmojiList, e.ID)
		}
		out.EmojiInfoList = append(out.EmojiInfoList, info)
	}
	return out, nil
}

// SetGallaryData is collection/set_gallary_data: u read a comic. Nothing
// depends on it, so only the comic is checked.
func (s *CollectionService) SetGallaryData(u *userdata.User, req *dto.SetGallaryDataRequest) (dto.SetGallaryDataResponse, error) {
	if _, ok := s.store.Comics.Get(req.ComicsID); !ok {
		return dto.SetGallaryDataResponse{}, fmt.Errorf("no comic %d: %w", req.ComicsID, ErrBadRequest)
	}
	return dto.SetGallaryDataResponse{Result: true}, nil
}

// --- common missions ---

// schoolStageStars is u's stars over the standard school idol stage
// stages.
func schoolStageStars(users userdata.Store, u *userdata.User) (int, error) {
	stages, err := users.QuestStages(u.ID, questTypeStandard)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, st := range stages {
		n += st.ClearStatus
	}
	return n, nil
}

// commonMissionStars is the stars the common missions count: school idol
// stage plus rhythm game.
func (s *MissionService) commonMissionStars(u *userdata.User) (school, rhythm int, err error) {
	if school, err = schoolStageStars(s.users, u); err != nil {
		return 0, 0, err
	}
	state, err := s.users.RhythmGameState(u.ID)
	if err != nil {
		return 0, 0, err
	}
	return school, state.StarTotalCount, nil
}

// ReceiveCommonMissionReward is mission/receive_common_mission_reward: u
// receives, in order, every common mission reward their stars reach.
func (s *MissionService) ReceiveCommonMissionReward(u *userdata.User) (dto.ReceiveCommonMissionRewardResponse, error) {
	school, rhythm, err := s.commonMissionStars(u)
	if err != nil {
		return dto.ReceiveCommonMissionRewardResponse{}, err
	}
	from, err := s.users.CommonMissionOrder(u.ID)
	if err != nil {
		return dto.ReceiveCommonMissionRewardResponse{}, err
	}
	now := time.Now()
	to := from
	ids := []int{}
	g := &userdata.Grant{}
	for _, m := range s.store.CommonMissions {
		if m.OrderID <= from {
			continue
		}
		if int64(school+rhythm) < int64(m.ClearConditionNum) || !released(m.StartTime, m.EndTime, now) {
			break
		}
		ids = append(ids, m.ID)
		to = m.OrderID
		addReward(s.store, g, m.RewardType, m.ItemsID, int(m.RewardNum), fmt.Sprintf("common mission %d", m.ID))
	}
	if len(ids) > 0 {
		err = s.users.ReceiveCommonMissions(u.ID, from, to, g)
		if errors.Is(err, userdata.ErrNotEnough) {
			return dto.ReceiveCommonMissionRewardResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
		}
		if err != nil {
			return dto.ReceiveCommonMissionRewardResponse{}, err
		}
	}
	return dto.ReceiveCommonMissionRewardResponse{ReceivedCommonMissionIDs: ids}, nil
}

// --- register ---

// SetApproveTerms is register/set_approve_terms: u approved the (updated)
// terms.
func (s *RegisterService) SetApproveTerms(u *userdata.User) (*dto.Empty, error) {
	if u.TermsApproved {
		return nil, nil
	}
	u.TermsApproved = true
	return nil, s.users.UpdateUser(u)
}

// --- activity record ---

// NotifyMonthDisplayed is activity_record/notify_month_displayed: u opened a
// month of the activity record. New parts are not tracked, so nothing
// changes.
func (s *ActivityRecordService) NotifyMonthDisplayed(u *userdata.User, req *dto.NotifyMonthDisplayedRequest) (*dto.Empty, error) {
	if _, ok := s.store.AdvSeries.Get(req.AdvSeriesID); !ok {
		return nil, fmt.Errorf("no adv series %d: %w", req.AdvSeriesID, ErrBadRequest)
	}
	return nil, nil
}

// SetWatchableStatus is activity_record/set_watchable_status: u unlocks a
// Locked story for AdvUnlockItemNum of its key item. A story that is
// watchable already stays so and takes nothing; one whose previous part is
// still locked cannot be unlocked. It answers the story's status and how
// many keys u holds after.
func (s *ActivityRecordService) SetWatchableStatus(u *userdata.User, req *dto.SetWatchableStatusRequest) (dto.SetWatchableStatusResponse, error) {
	adv, ok := s.store.AdvDatas.Get(req.AdvDataID)
	if !ok {
		return dto.SetWatchableStatusResponse{}, fmt.Errorf("no adv %d: %w", req.AdvDataID, ErrBadRequest)
	}
	st, err := s.advState(u)
	if err != nil {
		return dto.SetWatchableStatusResponse{}, err
	}
	switch s.watchableStatus(adv, st) {
	case enums.AdvWatchableStatusTargetPartLocked:
		return dto.SetWatchableStatusResponse{}, fmt.Errorf("adv %d: part %d is locked: %w", adv.ID, adv.AdvUnlockConditionValue, ErrBadRequest)
	case enums.AdvWatchableStatusLocked:
		_, err := s.users.UnlockAdv(u.ID, adv.ID, adv.AdvUnlockItemID, int64(adv.AdvUnlockItemNum))
		if errors.Is(err, userdata.ErrNotEnough) {
			return dto.SetWatchableStatusResponse{}, fmt.Errorf("adv %d: %d of item %d needed: %w", adv.ID, adv.AdvUnlockItemNum, adv.AdvUnlockItemID, ErrBadRequest)
		}
		if err != nil {
			return dto.SetWatchableStatusResponse{}, err
		}
		if st, err = s.advState(u); err != nil {
			return dto.SetWatchableStatusResponse{}, err
		}
	}
	return dto.SetWatchableStatusResponse{WatchableStatus: s.watchableStatus(adv, st), AdvUnlockItemNum: advUnlockItemNum(adv, st)}, nil
}

// --- announcements and serial codes ---

// AnnounceService answers the announcement APIs. There are no
// announcements on this server.
type AnnounceService struct{}

// List is announce/list: no announcements.
func (AnnounceService) List(req *dto.AnnounceListRequest) (dto.AnnounceListResponse, error) {
	return dto.AnnounceListResponse{AnnounceList: []dto.AnnounceListItem{}}, nil
}

// Detail is announce/detail: no announcement exists.
func (AnnounceService) Detail(req *dto.AnnounceDetailRequest) (dto.AnnounceDetailResponse, error) {
	return dto.AnnounceDetailResponse{}, fmt.Errorf("no announcement %q: %w", req.AnnounceID, ErrBadRequest)
}

// HeaderAnnouns is common/get_header_announs: an empty header ticker.
func (AnnounceService) HeaderAnnouns() (dto.CommonGetHeaderAnnounsResponse, error) {
	return dto.CommonGetHeaderAnnounsResponse{AnnounceType: enums.CommonHeaderAnnounceTypeInfo}, nil
}

// SerialCodeSetExchange is serial_code/set_exchange. No serial code exists,
// so every code fails (result false).
func (AnnounceService) SerialCodeSetExchange(u *userdata.User, req *dto.SerialCodeSetExchangeRequest) (dto.SerialCodeSetExchangeResponse, error) {
	return dto.SerialCodeSetExchangeResponse{Result: false}, nil
}
