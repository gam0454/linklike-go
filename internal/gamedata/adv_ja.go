package gamedata

import (
	"os"
	"path/filepath"
)

// advJaDir is the folder under the masterdata folder that holds the
// untouched Japanese advseries.tsv and advdatas.tsv, for when the server's
// own copies are translated.
const advJaDir = "ja"

// loadAdvJa reads the Japanese activity record texts from masterDir/ja, if
// that folder has them; without it AdvSeriesJa and AdvDatasJa stay nil.
func (s *Store) loadAdvJa(masterDir string) error {
	dir := filepath.Join(masterDir, advJaDir)
	if _, err := os.Stat(filepath.Join(dir, "advseries.tsv")); err != nil {
		return nil
	}
	series, err := loadOrdered(dir, "advseries.tsv", func(r *AdvSeriesRecord) int { return r.ID })
	if err != nil {
		return err
	}
	advs, err := loadOrdered(dir, "advdatas.tsv", func(r *AdvDatasRecord) int { return r.ID })
	if err != nil {
		return err
	}
	s.AdvSeriesJa, s.AdvDatasJa = series, advs
	return nil
}

// AdvSeriesText is the title and synopsis of a month of stories: the
// Japanese ones when ja is set and the ja folder has them, else r's own.
func (s *Store) AdvSeriesText(r *AdvSeriesRecord, ja bool) (name, description string) {
	if ja && s.AdvSeriesJa != nil {
		if o, ok := s.AdvSeriesJa.Get(r.ID); ok {
			return o.Name, o.Description
		}
	}
	return r.Name, r.Description
}

// AdvText is the title, subtitle and synopsis of a story, chosen like
// AdvSeriesText.
func (s *Store) AdvText(r *AdvDatasRecord, ja bool) (name, subtitle, description string) {
	if ja && s.AdvDatasJa != nil {
		if o, ok := s.AdvDatasJa.Get(r.ID); ok {
			return o.Name, o.SubTitleName, o.Description
		}
	}
	return r.Name, r.SubTitleName, r.Description
}
