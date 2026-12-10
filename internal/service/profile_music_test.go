package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// The profile's music_num counts the songs released from the start and the
// ones learned with Music Pt.
func TestProfileLearnedMusicNum(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Musics.Put(1, &gamedata.MusicsRecord{ID: 1, ReleaseConditionType: musicReleaseFromStart})
	store.Musics.Put(2, &gamedata.MusicsRecord{ID: 2, ReleaseConditionType: musicReleaseFromStart})
	store.Musics.Put(3, &gamedata.MusicsRecord{ID: 3, ReleaseConditionType: 2})
	store.Musics.Put(4, &gamedata.MusicsRecord{ID: 4, ReleaseConditionType: 2})
	s := NewProfileService(store, users, NewFanLevelService(store, users))

	if n, err := s.learnedMusicNum(u); err != nil || n != 2 {
		t.Fatalf("new account: %d, %v; want 2", n, err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "pt", ItemID: musicPtItemID, Num: 1}); err != nil {
		t.Fatal(err)
	}
	if err := users.LearnMusic(u.ID, 3, musicPtItemID, 1); err != nil {
		t.Fatal(err)
	}
	if n, err := s.learnedMusicNum(u); err != nil || n != 3 {
		t.Fatalf("after learning one: %d, %v; want 3", n, err)
	}
}
