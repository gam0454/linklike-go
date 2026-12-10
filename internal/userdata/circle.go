package userdata

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"link-like-lovelive/internal/util"
)

// userScan holds the scan targets of userColumnsQualified, for queries
// that select more columns after them.
type userScan struct {
	u                  *User
	terms              int
	created, lastLogin int64
}

func newUserScan(u *User) *userScan { return &userScan{u: u} }

func (s *userScan) dests() []any {
	u := s.u
	return []any{&u.ID, &u.PlayerID, &u.DeviceSpecificID, &u.Name, &u.Comment, &u.FanLevel,
		&u.JewelFree, &u.JewelPaidApple, &u.JewelPaidGoogle, &s.terms, &s.created, &s.lastLogin}
}

func (s *userScan) finish() {
	s.u.TermsApproved = s.terms != 0
	s.u.CreatedAt, s.u.LastLoginAt = fromMS(s.created), fromMS(s.lastLogin)
}

const circleColumns = `c.id, c.search_key, c.name, c.comment, c.policy_action, c.policy_recruiting,
	c.icon_parts, c.chat_room_id, c.rank, c.created_at,
	(SELECT COUNT(*) FROM circle_members m WHERE m.circle_id = c.id)`

func scanCircle(row interface{ Scan(...any) error }) (*Circle, error) {
	var c Circle
	var created int64
	if err := row.Scan(&c.ID, &c.SearchKey, &c.Name, &c.Comment, &c.PolicyAction, &c.PolicyRecruiting,
		&c.IconParts, &c.ChatRoomID, &c.Rank, &created, &c.MemberNum); err != nil {
		return nil, err
	}
	c.CreatedAt = fromMS(created)
	return &c, nil
}

func (s *SQLiteStore) circleWhere(cond string, arg any) (*Circle, error) {
	c, err := scanCircle(s.db.QueryRow(`SELECT `+circleColumns+` FROM circles c WHERE `+cond, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (s *SQLiteStore) Circle(id string) (*Circle, error) { return s.circleWhere(`c.id = ?`, id) }

func (s *SQLiteStore) CircleByKey(key string) (*Circle, error) {
	return s.circleWhere(`c.search_key = ?`, key)
}

func (s *SQLiteStore) Circles(f CircleFilter, offset, limit int) ([]Circle, int, error) {
	var conds []string
	var args []any
	if f.Name != "" {
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Name)
		conds = append(conds, `c.name LIKE ? ESCAPE '\'`)
		args = append(args, "%"+esc+"%")
	}
	if f.MaxMembers > 0 {
		conds = append(conds, `(SELECT COUNT(*) FROM circle_members m WHERE m.circle_id = c.id) <= ?`)
		args = append(args, f.MaxMembers)
	}
	if f.PolicyAction != 0 {
		conds = append(conds, `c.policy_action = ?`)
		args = append(args, f.PolicyAction)
	}
	if f.PolicyRecruiting != 0 {
		conds = append(conds, `c.policy_recruiting = ?`)
		args = append(args, f.PolicyRecruiting)
	}
	where := ""
	if len(conds) > 0 {
		where = ` WHERE ` + strings.Join(conds, ` AND `)
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM circles c`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Query(`SELECT `+circleColumns+` FROM circles c`+where+
		` ORDER BY c.created_at DESC, c.id LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Circle{}
	for rows.Next() {
		c, err := scanCircle(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *c)
	}
	return out, total, rows.Err()
}

// addCircleChat inserts c in tx, setting its OrderID.
func addCircleChat(tx execer, c *CircleChat) error {
	if c == nil {
		return nil
	}
	if c.At.IsZero() {
		c.At = time.Now()
	}
	res, err := tx.Exec(`INSERT INTO circle_chats (id, circle_id, chat_type, user_id, comment, item_id, item_num,
		donated_num, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.CircleID, c.Type, c.UserID, c.Comment, c.ItemID, c.ItemNum, c.DonatedNum, ms(c.At))
	if err != nil {
		return err
	}
	c.OrderID, err = res.LastInsertId()
	return err
}

func (s *SQLiteStore) AddCircleChat(c *CircleChat) error { return addCircleChat(s.db, c) }

// inCircle tells whether the user is a member of some circle.
func inCircle(tx *sql.Tx, userID int64) (bool, error) {
	var in bool
	err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM circle_members WHERE user_id = ?)`, userID).Scan(&in)
	return in, err
}

func (s *SQLiteStore) CreateCircle(c *Circle, leaderID int64, chat *CircleChat) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if in, err := inCircle(tx, leaderID); err != nil {
		return err
	} else if in {
		return ErrConflict
	}
	now := time.Now()
	if _, err := tx.Exec(`INSERT INTO circles (id, search_key, name, comment, policy_action, policy_recruiting,
		icon_parts, chat_room_id, rank, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.SearchKey, c.Name, c.Comment, c.PolicyAction, c.PolicyRecruiting, c.IconParts, c.ChatRoomID,
		c.Rank, ms(now)); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrConflict
		}
		return err
	}
	if err := joinCircle(tx, c.ID, leaderID, 1, now); err != nil {
		return err
	}
	if err := addCircleChat(tx, chat); err != nil {
		return err
	}
	return tx.Commit()
}

// joinCircle adds the user to circle id at position and drops their
// invitations and join requests.
func joinCircle(tx *sql.Tx, id string, userID int64, position int, now time.Time) error {
	if _, err := tx.Exec(`INSERT INTO circle_members (user_id, circle_id, position, joined_at) VALUES (?, ?, ?, ?)`,
		userID, id, position, ms(now)); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM circle_invitations WHERE user_id = ?`, userID)
	return err
}

func (s *SQLiteStore) UpdateCircle(c *Circle, chat *CircleChat) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE circles SET name = ?, comment = ?, policy_action = ?, policy_recruiting = ?,
		icon_parts = ? WHERE id = ?`, c.Name, c.Comment, c.PolicyAction, c.PolicyRecruiting, c.IconParts, c.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := addCircleChat(tx, chat); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) DissolveCircle(id string, by int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if by != 0 {
		if err := recordCircleLeave(tx, by); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`DELETE FROM circle_chats WHERE circle_id = ?`,
		`DELETE FROM circle_invitations WHERE circle_id = ?`,
		`DELETE FROM circle_members WHERE circle_id = ?`,
		`DELETE FROM circles WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// circleMembers runs query, which selects userColumnsQualified then
// circle_id, position, joined_at and read_order_id.
func (s *SQLiteStore) circleMembers(query string, args ...any) ([]CircleMember, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CircleMember{}
	for rows.Next() {
		var m CircleMember
		us := newUserScan(&m.User)
		var joined int64
		if err := rows.Scan(append(us.dests(), &m.CircleID, &m.Position, &joined, &m.ReadOrder)...); err != nil {
			return nil, err
		}
		us.finish()
		m.JoinedAt = fromMS(joined)
		out = append(out, m)
	}
	return out, rows.Err()
}

const circleMemberSelect = `SELECT ` + userColumnsQualified + `, m.circle_id, m.position, m.joined_at, m.read_order_id
	FROM circle_members m JOIN users u ON u.id = m.user_id `

func (s *SQLiteStore) UserCircle(userID int64) (*CircleMember, error) {
	list, err := s.circleMembers(circleMemberSelect+`WHERE m.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

func (s *SQLiteStore) CircleMembers(id string) ([]CircleMember, error) {
	// Leader (1), sub leaders (2), then members (0).
	return s.circleMembers(circleMemberSelect+`WHERE m.circle_id = ?
		ORDER BY CASE m.position WHEN 1 THEN 0 WHEN 2 THEN 1 ELSE 2 END, m.joined_at, u.id`, id)
}

func (s *SQLiteStore) JoinCircle(id string, userID int64, max int, chat *CircleChat) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if in, err := inCircle(tx, userID); err != nil {
		return err
	} else if in {
		return ErrConflict
	}
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM circle_members WHERE circle_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n >= max {
		return ErrFull
	}
	if err := joinCircle(tx, id, userID, 0, time.Now()); err != nil {
		return err
	}
	if err := addCircleChat(tx, chat); err != nil {
		return err
	}
	return tx.Commit()
}

// recordCircleLeave keeps now as when the user left a circle.
func recordCircleLeave(tx *sql.Tx, userID int64) error {
	_, err := tx.Exec(`INSERT INTO user_circle_leaves (user_id, left_at) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET left_at = excluded.left_at`, userID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) CircleLeftAt(userID int64) (time.Time, error) {
	var at int64
	err := s.db.QueryRow(`SELECT left_at FROM user_circle_leaves WHERE user_id = ?`, userID).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return fromMS(at), nil
}

func (s *SQLiteStore) LeaveCircle(userID int64, chat *CircleChat, record bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if record {
		if err := recordCircleLeave(tx, userID); err != nil {
			return err
		}
	}
	res, err := tx.Exec(`DELETE FROM circle_members WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := addCircleChat(tx, chat); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) SetCirclePositions(positions map[int64]int, chat *CircleChat) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for userID, p := range positions {
		res, err := tx.Exec(`UPDATE circle_members SET position = ? WHERE user_id = ?`, p, userID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
	}
	if err := addCircleChat(tx, chat); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) AddCircleInvitation(id, circleID string, userID int64, kind int) error {
	_, err := s.db.Exec(`INSERT INTO circle_invitations (id, circle_id, user_id, kind, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, circleID, userID, kind, ms(time.Now()))
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrConflict
	}
	return err
}

// circleInvitations runs query, which selects userColumnsQualified then
// id, circle_id, kind and created_at.
func (s *SQLiteStore) circleInvitations(query string, args ...any) ([]CircleInvitation, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CircleInvitation{}
	for rows.Next() {
		var inv CircleInvitation
		us := newUserScan(&inv.User)
		var at int64
		if err := rows.Scan(append(us.dests(), &inv.ID, &inv.CircleID, &inv.Kind, &at)...); err != nil {
			return nil, err
		}
		us.finish()
		inv.At = fromMS(at)
		out = append(out, inv)
	}
	return out, rows.Err()
}

const circleInvitationSelect = `SELECT ` + userColumnsQualified + `, i.id, i.circle_id, i.kind, i.created_at
	FROM circle_invitations i JOIN users u ON u.id = i.user_id `

func (s *SQLiteStore) oneCircleInvitation(cond string, args ...any) (*CircleInvitation, error) {
	list, err := s.circleInvitations(circleInvitationSelect+`WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

func (s *SQLiteStore) CircleInvitation(id string) (*CircleInvitation, error) {
	return s.oneCircleInvitation(`i.id = ?`, id)
}

func (s *SQLiteStore) CircleInvitationOf(circleID string, userID int64) (*CircleInvitation, error) {
	return s.oneCircleInvitation(`i.circle_id = ? AND i.user_id = ?`, circleID, userID)
}

func (s *SQLiteStore) CircleInvitations(circleID string, kind int) ([]CircleInvitation, error) {
	return s.circleInvitations(circleInvitationSelect+`WHERE i.circle_id = ? AND i.kind = ?
		ORDER BY i.created_at, i.id`, circleID, kind)
}

func (s *SQLiteStore) UserCircleInvitations(userID int64, kind int) ([]CircleInvitation, error) {
	return s.circleInvitations(circleInvitationSelect+`WHERE i.user_id = ? AND i.kind = ?
		ORDER BY i.created_at, i.id`, userID, kind)
}

func (s *SQLiteStore) DeleteCircleInvitation(id string) error {
	_, err := s.db.Exec(`DELETE FROM circle_invitations WHERE id = ?`, id)
	return err
}

const circleChatSelect = `SELECT c.order_id, c.id, c.circle_id, c.chat_type, c.user_id, COALESCE(u.player_id, ''),
	c.comment, c.item_id, c.item_num, c.donated_num, c.created_at
	FROM circle_chats c LEFT JOIN users u ON u.id = c.user_id `

func (s *SQLiteStore) circleChats(query string, args ...any) ([]CircleChat, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CircleChat{}
	for rows.Next() {
		var c CircleChat
		var at int64
		if err := rows.Scan(&c.OrderID, &c.ID, &c.CircleID, &c.Type, &c.UserID, &c.PlayerID,
			&c.Comment, &c.ItemID, &c.ItemNum, &c.DonatedNum, &at); err != nil {
			return nil, err
		}
		c.At = fromMS(at)
		out = append(out, c)
	}
	return out, rows.Err()
}

// circleChatItemRequest is the chat type of item requests.
const circleChatItemRequest = 3

func (s *SQLiteStore) CircleChats(circleID string, afterOrder int64, itemRequests bool, limit int) ([]CircleChat, error) {
	cond := `WHERE c.circle_id = ? AND c.order_id > ?`
	args := []any{circleID, afterOrder}
	if itemRequests {
		cond += ` AND c.chat_type = ?`
		args = append(args, circleChatItemRequest)
	}
	out, err := s.circleChats(`SELECT * FROM (`+circleChatSelect+cond+` ORDER BY c.order_id DESC LIMIT ?)
		ORDER BY order_id`, append(args, limit)...)
	return out, err
}

func (s *SQLiteStore) CircleChat(id string) (*CircleChat, error) {
	list, err := s.circleChats(circleChatSelect+`WHERE c.id = ?`, id)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

func (s *SQLiteStore) LatestCircleChat(circleID string) (int64, error) {
	var order int64
	err := s.db.QueryRow(`SELECT COALESCE(MAX(order_id), 0) FROM circle_chats WHERE circle_id = ?`, circleID).Scan(&order)
	return order, err
}

func (s *SQLiteStore) SetCircleReadOrder(userID int64, order int64) error {
	_, err := s.db.Exec(`UPDATE circle_members SET read_order_id = MAX(read_order_id, ?) WHERE user_id = ?`, order, userID)
	return err
}

func (s *SQLiteStore) DonateCircleItem(chatID string, donorID int64, num int, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var requester int64
	var itemID int
	if err := tx.QueryRow(`SELECT user_id, item_id FROM circle_chats WHERE id = ?`, chatID).Scan(&requester, &itemID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if err := spendItem(tx, donorID, itemID, int64(num), now); err != nil {
		return err
	}
	if err := addItem(tx, requester, &Item{ID: util.NewUUID(), ItemID: itemID, Num: num}); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE circle_chats SET donated_num = donated_num + ? WHERE id = ?`, num, chatID); err != nil {
		return err
	}
	// The donations to show are of the latest item donated.
	if _, err := tx.Exec(`UPDATE circle_members SET
		result_item_num = CASE WHEN result_item_id = ? THEN result_item_num + ? ELSE ? END,
		result_item_id = ? WHERE user_id = ?`, itemID, num, num, itemID, requester); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) TakeCircleItemResult(userID int64) (itemID, num int, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()
	err = tx.QueryRow(`SELECT result_item_id, result_item_num FROM circle_members WHERE user_id = ?`, userID).Scan(&itemID, &num)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	if num == 0 {
		return 0, 0, nil
	}
	if _, err := tx.Exec(`UPDATE circle_members SET result_item_id = 0, result_item_num = 0 WHERE user_id = ?`, userID); err != nil {
		return 0, 0, err
	}
	return itemID, num, tx.Commit()
}
