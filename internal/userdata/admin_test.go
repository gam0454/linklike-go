package userdata

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// SetItemNum changes only the stack without a time limit: it creates one,
// merges extra ones into the first, and drops them at 0.
func TestSetItemNum(t *testing.T) {
	s, _ := openTemp(t)
	t.Cleanup(func() { s.Close() })
	u, err := s.CreateUser(sampleUser("P1", "dev1"))
	if err != nil {
		t.Fatal(err)
	}
	limit := time.Now().Add(time.Hour)
	for _, it := range []Item{{ID: "a", ItemID: 7, Num: 1}, {ID: "b", ItemID: 7, Num: 2}, {ID: "c", ItemID: 7, Num: 5, LimitDateTime: &limit}} {
		if _, err := s.db.Exec(`INSERT INTO user_items (id, user_id, item_id, item_num, limit_date_time, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			it.ID, u.ID, it.ItemID, it.Num, nullMS(it.LimitDateTime), ms(time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	held := func() (plain, limited int) {
		t.Helper()
		items, err := s.Items(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			if it.ItemID != 7 {
				continue
			}
			if it.LimitDateTime != nil {
				limited += it.Num
			} else {
				plain += it.Num
			}
		}
		return
	}
	if err := s.SetItemNum(u.ID, 7, 9999); err != nil {
		t.Fatal(err)
	}
	if p, l := held(); p != 9999 || l != 5 {
		t.Fatalf("after set = %d plain, %d limited; want 9999, 5", p, l)
	}
	if err := s.SetItemNum(u.ID, 7, 0); err != nil {
		t.Fatal(err)
	}
	if p, l := held(); p != 0 || l != 5 {
		t.Fatalf("after 0 = %d plain, %d limited; want 0, 5", p, l)
	}
	if err := s.SetItemNum(u.ID, 7, 3); err != nil {
		t.Fatal(err)
	}
	if p, _ := held(); p != 3 {
		t.Fatalf("after re-adding = %d, want 3", p)
	}
}

func TestAdminResetDeleteBackup(t *testing.T) {
	s, path := openTemp(t)
	t.Cleanup(func() { s.Close() })
	u, err := s.CreateUser(sampleUser("P1", "dev1"))
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateUser(sampleUser("P2", "dev2"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{20, 30} {
		if err := s.CompleteTutorial(u.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CompleteTutorial(other.ID, 20); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetTables(u.ID, []string{"users"}); err == nil {
		t.Fatal("reset of a table that is not per-player allowed")
	}
	got, err := s.ResetTables(u.ID, []string{"user_tutorials"})
	if err != nil || got["user_tutorials"] != 2 {
		t.Fatalf("reset = %v, %v; want 2 rows", got, err)
	}
	if n, _ := s.AdminCount(other.ID, "user_tutorials"); n != 1 {
		t.Fatalf("other player's tutorials = %d, want 1 kept", n)
	}

	dir := filepath.Join(filepath.Dir(path), "backup")
	b, err := s.Backup(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(b); err != nil || fi.Size() == 0 {
		t.Fatalf("backup %s: %v", b, err)
	}
	if _, err := s.Backup(dir); err == nil {
		t.Fatal("backup over an existing one allowed")
	}

	if err := s.SetJewels(u.ID, 1, 2, 3); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete = %v, want ErrNotFound", err)
	}
	list, err := s.AdminUsers()
	if err != nil || len(list) != 1 || list[0].PlayerID != "P2" {
		t.Fatalf("users after delete = %+v, %v", list, err)
	}
}
