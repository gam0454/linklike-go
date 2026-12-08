package gamedata

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/enums"
)

type testRow struct {
	ID     int
	Name   string
	Big    int64
	When   time.Time
	List   []int
	Period enums.IsPeriod
	Skip   []int `master:"-"`
}

func varint(v uint64) []byte {
	var out []byte
	for v >= 0x80 {
		out = append(out, byte(v&0x7f)|0x80)
		v >>= 7
	}
	return append(out, byte(v))
}

func i32(v int32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, uint32(v))
	return b
}

func TestLoadMaster(t *testing.T) {
	var b bytes.Buffer
	b.Write([]byte{0xDA, 0x00, 0, 0})
	b.Write(varint(2)) // rows
	b.Write(varint(7)) // cols (one more than the struct has -> ignored)
	for _, typ := range []int32{colVarint, colString, colInt64, colString, colString, colInt8, colInt16} {
		b.Write(i32(0))
		b.Write(i32(typ))
	}
	// column-major data
	b.Write(varint(300))
	b.Write(varint(7)) // ID column
	b.WriteString("a\x00")
	b.WriteString("b\x00") // Name
	b.Write([]byte{0, 0, 0, 0, 0, 0, 0, 5})
	b.Write([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}) // Big: 5, -1
	b.WriteString("2026-04-01 12:30:00\x00")
	b.WriteString("2026-04-02 00:00:00\x00") // When
	b.WriteString("1,2,3\x00")
	b.WriteString("\x00")       // List
	b.Write([]byte{1, 0})       // Period (INT8): TRUE, FALSE
	b.Write([]byte{0, 9, 0, 9}) // extra column, ignored

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "t.tsv"), b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := LoadMaster[testRow](dir, "t.tsv")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	if rows[0].ID != 300 || rows[1].ID != 7 {
		t.Errorf("ids: %+v", rows)
	}
	if rows[0].Name != "a" || rows[1].Name != "b" {
		t.Errorf("names: %+v", rows)
	}
	if rows[0].Big != 5 || rows[1].Big != -1 {
		t.Errorf("big: %+v", rows)
	}
	want := time.Date(2026, 4, 1, 12, 30, 0, 0, time.UTC)
	if !rows[0].When.Equal(want) {
		t.Errorf("when: %v", rows[0].When)
	}
	if rows[0].Period != enums.IsPeriodTrue || rows[1].Period != enums.IsPeriodFalse {
		t.Errorf("period: %+v", rows)
	}
	if len(rows[0].List) != 3 || rows[0].List[2] != 3 || len(rows[1].List) != 0 {
		t.Errorf("list: %+v", rows)
	}
}

func TestOrderedMapKeepsPosition(t *testing.T) {
	m := NewOrderedMap[int, string]()
	m.Put(2, "b")
	m.Put(1, "a")
	m.Put(2, "B")
	got := m.Values()
	if len(got) != 2 || got[0] != "B" || got[1] != "a" {
		t.Errorf("values = %v", got)
	}
}

func TestBaseCards(t *testing.T) {
	s := &Store{
		CardDatas:  NewOrderedMap[int, *CardDatasRecord](),
		CardSeries: NewOrderedMap[int, *CardSeriesRecord](),
	}
	for _, id := range []int{100, 101, 102, 201, 202} {
		s.CardDatas.Put(id, &CardDatasRecord{ID: id})
	}
	s.CardSeries.Put(10, &CardSeriesRecord{ID: 10, Evolution0ID: 100, Evolution1ID: 101, Evolution2ID: 102})
	s.CardSeries.Put(20, &CardSeriesRecord{ID: 20, Evolution1ID: 201, Evolution2ID: 202}) // LR: no stage 0
	s.CardSeries.Put(30, &CardSeriesRecord{ID: 30})                                       // placeholder
	got := s.BaseCards()
	if len(got) != 2 || got[0].ID != 100 || got[1].ID != 201 {
		t.Fatalf("base cards = %+v", got)
	}
}

func TestStyleLevelTotalExp(t *testing.T) {
	s := &Store{cardLevels: map[[2]int]*CardLevelsRecord{
		{5, 2}: {Rarity: 5, Level: 2, TotalExp: 250},
		{8, 2}: {Rarity: 8, Level: 2, TotalExp: 400},
	}}
	for _, c := range []struct {
		rarity, level int
		want          int64
		ok            bool
	}{
		{5, 1, 0, true},
		{5, 2, 250, true},
		{95, 2, 250, true}, // mUR levels like UR
		{7, 2, 400, true},  // LR levels like DR
		{5, 3, 0, false},
	} {
		got, ok := s.StyleLevelTotalExp(c.rarity, c.level)
		if got != c.want || ok != c.ok {
			t.Errorf("StyleLevelTotalExp(%d, %d) = %d, %v; want %d, %v", c.rarity, c.level, got, ok, c.want, c.ok)
		}
	}
}
