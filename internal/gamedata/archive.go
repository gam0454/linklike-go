package gamedata

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/util"
)

type ArchiveChapter struct {
	Name           string
	PlayTimeSecond int
	IsExtra        bool
	IsAvailable    bool
}

type ArchiveCharacter struct {
	CharacterID int
	IsGuest     bool
}

// Archive mirrors gamedata/archive/Archive.java. Nullable text columns are
// *string so that SQL NULL still serialises as JSON null like it did in Java.
type Archive struct {
	Chapters      []ArchiveChapter
	Costumes      []int
	CharacterList []ArchiveCharacter
	Timelines     []int64

	ArchivesID                          string
	LiveType                            *enums.LiveType // nil when the code is unknown (Java: null)
	LiveID                              *string
	Name                                *string
	Description                         *string
	LiveLocationID                      int
	TicketList                          []dto.TicketInfo
	TrailerStartTime                    time.Time
	TrailerEndTime                      time.Time
	LiveStartTime                       time.Time
	LiveEndTime                         time.Time
	StartTime                           time.Time
	EndTime                             time.Time
	OpenTime                            time.Time
	CloseTime                           time.Time
	ExternalLink                        *string
	ThumbnailImageURL                   *string
	TicketRank                          *enums.LiveTicketRank // nil when unknown (Java: null)
	TotalPlayingTimeSecond              int
	IsPublishVideoURL                   bool
	IsExtraStarted                      bool
	HasExtra                            bool
	HasExtraAdmission                   bool
	EarnedStarCount                     int
	GiftStarsThresholdForExtraAdmission int
	VideoURL                            *string
	ArchiveVideoSizeInByte              int64
	IsScheduledStartTimeVisible         bool
}

// ArchiveStore holds everything ArchiveFactory used to cache.
type ArchiveStore struct {
	byID    *OrderedMap[string, *Archive]
	List    []*Archive
	Filters []dto.FilterableCharacter
	Fields  []dto.SortableField
}

// NewArchiveStore is a store of archives (for tests; the server loads it).
func NewArchiveStore(list ...*Archive) *ArchiveStore {
	st := &ArchiveStore{byID: NewOrderedMap[string, *Archive](), List: list}
	for _, a := range list {
		st.byID.Put(a.ArchivesID, a)
	}
	return st
}

// Get returns the archive or nil.
func (a *ArchiveStore) Get(archivesID string) *Archive {
	v, _ := a.byID.Get(archivesID)
	return v
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}

// lfOnly turns the CRLF line breaks of s into LF: serverdata.db holds the
// descriptions with CRLF, the official server sends LF.
func lfOnly(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.ReplaceAll(*s, "\r\n", "\n")
	return &v
}

func queryRows(db *sql.DB, q string, fn func(*sql.Rows) error) error {
	rows, err := db.Query(q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Numeric columns are wrapped in COALESCE(...,0) because JDBC's getInt/getLong
// returned 0 for SQL NULL.
const archivesQuery = `SELECT
	archives_id, COALESCE(live_type,0), live_id, name, description, COALESCE(live_location_id,0),
	external_link, thumbnail_image_url, COALESCE(ticket_rank,0), COALESCE(total_playing_time_second,0),
	video_url, COALESCE(archive_video_size_in_byte,0),
	COALESCE(is_publish_video_url,0), COALESCE(is_extra_started,0), COALESCE(has_extra,0),
	COALESCE(has_extra_admission,0), COALESCE(is_scheduled_start_time_visible,0),
	COALESCE(earned_star_count,0), COALESCE(gift_stars_threshold_for_extra_admission,0),
	COALESCE(trailer_start_time,0), COALESCE(trailer_end_time,0), COALESCE(live_start_time,0),
	COALESCE(live_end_time,0), COALESCE(start_time,0), COALESCE(end_time,0),
	COALESCE(open_time,0), COALESCE(close_time,0)
FROM archives`

// loadArchives reads serverdata.db (SQLite). The "sqlite" driver must be
// registered by the caller (main.go imports modernc.org/sqlite).
func loadArchives(dbPath string) (*ArchiveStore, error) {
	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("server data db: %w", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	st := &ArchiveStore{
		byID:    NewOrderedMap[string, *Archive](),
		List:    []*Archive{},
		Filters: []dto.FilterableCharacter{},
		Fields:  []dto.SortableField{},
	}

	err = queryRows(db, archivesQuery, func(rs *sql.Rows) error {
		var (
			archivesID, liveID, name, description, externalLink, thumbnailURL, videoURL sql.NullString
			liveType, liveLocationID, ticketRank, totalPlaying, videoSize               int64
			isPublish, isExtraStarted, hasExtra, hasExtraAdm, isSchedVisible            int64
			earnedStar, giftThreshold                                                   int64
			trailerStart, trailerEnd, liveStart, liveEnd, start, end, open, closeT      int64
		)
		if err := rs.Scan(&archivesID, &liveType, &liveID, &name, &description, &liveLocationID,
			&externalLink, &thumbnailURL, &ticketRank, &totalPlaying, &videoURL, &videoSize,
			&isPublish, &isExtraStarted, &hasExtra, &hasExtraAdm, &isSchedVisible,
			&earnedStar, &giftThreshold,
			&trailerStart, &trailerEnd, &liveStart, &liveEnd, &start, &end, &open, &closeT); err != nil {
			return err
		}
		a := &Archive{
			Chapters:                            []ArchiveChapter{},
			Costumes:                            []int{},
			CharacterList:                       []ArchiveCharacter{},
			Timelines:                           []int64{},
			ArchivesID:                          archivesID.String,
			LiveType:                            enums.LiveTypeFromInt(int(liveType)),
			LiveID:                              nullStr(liveID),
			Name:                                nullStr(name),
			Description:                         lfOnly(nullStr(description)),
			LiveLocationID:                      int(liveLocationID),
			TicketList:                          []dto.TicketInfo{},
			TrailerStartTime:                    util.UnixToUTC(trailerStart),
			TrailerEndTime:                      util.UnixToUTC(trailerEnd),
			LiveStartTime:                       util.UnixToUTC(liveStart),
			LiveEndTime:                         util.UnixToUTC(liveEnd),
			StartTime:                           util.UnixToUTC(start),
			EndTime:                             util.UnixToUTC(end),
			OpenTime:                            util.UnixToUTC(open),
			CloseTime:                           util.UnixToUTC(closeT),
			ExternalLink:                        nullStr(externalLink),
			ThumbnailImageURL:                   nullStr(thumbnailURL),
			TicketRank:                          enums.LiveTicketRankFromInt(int(ticketRank)),
			TotalPlayingTimeSecond:              int(totalPlaying),
			IsPublishVideoURL:                   isPublish == 1,
			IsExtraStarted:                      isExtraStarted == 1,
			HasExtra:                            hasExtra == 1,
			HasExtraAdmission:                   hasExtraAdm == 1,
			EarnedStarCount:                     int(earnedStar),
			GiftStarsThresholdForExtraAdmission: int(giftThreshold),
			VideoURL:                            nullStr(videoURL),
			ArchiveVideoSizeInByte:              videoSize,
			IsScheduledStartTimeVisible:         isSchedVisible == 1,
		}
		st.byID.Put(a.ArchivesID, a)
		st.List = append(st.List, a)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("archives: %w", err)
	}
	log.Println("archives Loading Completed.")

	need := func(id string, table string) (*Archive, error) {
		a := st.Get(id)
		if a == nil {
			return nil, fmt.Errorf("%s: unknown archives_id %q", table, id)
		}
		return a, nil
	}

	err = queryRows(db, `SELECT archives_id, COALESCE(character_id,0), COALESCE(is_guest,0) FROM archive_characters`,
		func(rs *sql.Rows) error {
			var id sql.NullString
			var characterID, isGuest int64
			if err := rs.Scan(&id, &characterID, &isGuest); err != nil {
				return err
			}
			a, err := need(id.String, "archive_characters")
			if err != nil {
				return err
			}
			a.CharacterList = append(a.CharacterList, ArchiveCharacter{CharacterID: int(characterID), IsGuest: isGuest != 0})
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_characters: %w", err)
	}
	log.Println("archive_characters Loading Completed.")

	err = queryRows(db, `SELECT archives_id, name, COALESCE(play_time_second,0), COALESCE(is_extra,0), COALESCE(is_available,0) FROM archive_fes_live_chapters`,
		func(rs *sql.Rows) error {
			var id, name sql.NullString
			var playTime, isExtra, isAvailable int64
			if err := rs.Scan(&id, &name, &playTime, &isExtra, &isAvailable); err != nil {
				return err
			}
			a, err := need(id.String, "archive_fes_live_chapters")
			if err != nil {
				return err
			}
			a.Chapters = append(a.Chapters, ArchiveChapter{
				Name: name.String, PlayTimeSecond: int(playTime), IsExtra: isExtra != 0, IsAvailable: isAvailable != 0,
			})
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_fes_live_chapters: %w", err)
	}
	log.Println("archive_fes_live_chapters Loading Completed.")

	err = queryRows(db, `SELECT archives_id, COALESCE(costume_id,0) FROM archive_fes_live_costumes`,
		func(rs *sql.Rows) error {
			var id sql.NullString
			var costumeID int64
			if err := rs.Scan(&id, &costumeID); err != nil {
				return err
			}
			a, err := need(id.String, "archive_fes_live_costumes")
			if err != nil {
				return err
			}
			a.Costumes = append(a.Costumes, int(costumeID))
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_fes_live_costumes: %w", err)
	}
	log.Println("archive_fes_live_costumes Loading Completed.")

	err = queryRows(db, `SELECT archives_id, COALESCE(timeline_id,0) FROM archive_fes_live_timelines`,
		func(rs *sql.Rows) error {
			var id sql.NullString
			var timelineID int64
			if err := rs.Scan(&id, &timelineID); err != nil {
				return err
			}
			a, err := need(id.String, "archive_fes_live_timelines")
			if err != nil {
				return err
			}
			a.Timelines = append(a.Timelines, timelineID)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_fes_live_timelines: %w", err)
	}
	log.Println("archive_fes_live_timelines Loading Completed.")

	err = queryRows(db, `SELECT COALESCE(character_id,0), label FROM archive_filterable_characters`,
		func(rs *sql.Rows) error {
			var characterID int64
			var label sql.NullString
			if err := rs.Scan(&characterID, &label); err != nil {
				return err
			}
			st.Filters = append(st.Filters, dto.FilterableCharacter{CharacterID: int(characterID), Label: label.String})
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_filterable_characters: %w", err)
	}
	log.Println("archive_filterable_characters Loading Completed.")

	// "key" is quoted because KEY is an SQL keyword.
	err = queryRows(db, `SELECT "key", label FROM archive_sortable_fields`,
		func(rs *sql.Rows) error {
			var key, label sql.NullString
			if err := rs.Scan(&key, &label); err != nil {
				return err
			}
			st.Fields = append(st.Fields, dto.SortableField{Key: key.String, Label: label.String})
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("archive_sortable_fields: %w", err)
	}
	log.Println("archive_sortable_fields Loading Completed.")

	return st, nil
}
