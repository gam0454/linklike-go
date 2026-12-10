package gamedata

import (
	"os"
	"testing"
	"time"
)

func TestLoadCheerMasterdata(t *testing.T) {
	dir := "../../masterdata"
	if _, err := os.Stat(dir + "/cheerrankings.tsv"); err != nil {
		t.Skip("no masterdata")
	}
	s := &Store{}
	if err := s.loadCheer(dir); err != nil {
		t.Fatal(err)
	}
	r := s.CheerRanking(1021, time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC), false)
	if r == nil || r.ID != 26041021 || r.StartTime.Format(time.RFC3339) != "2026-04-02T03:00:00Z" {
		t.Fatalf("ranking = %+v", r)
	}
	if p := s.CheerRanking(1021, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), true); p == nil || p.ID != r.ID {
		t.Errorf("previous in December = %+v", p)
	}
	rw := s.CheerRewards[r.ID]
	if len(rw) != 6 || rw[0].ID != 260410211 || rw[5].MaxTargetNum != 1000 {
		t.Errorf("rewards = %+v", rw)
	}
	if d := s.CheerRewardDatas[rw[0].ID]; len(d) != 1 || d[0].ID != 2604102111 || d[0].ItemType != 10 || d[0].ItemID != 5021041 {
		t.Errorf("reward datas = %+v", d)
	}
}
