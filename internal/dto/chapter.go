package dto

type ChapterRankInfo struct {
	CurrentRank  int64 `json:"current_rank"`
	CurrentPoint int64 `json:"current_point"`
	IsMaxRank    bool  `json:"is_max_rank"`
}

type ChapterCategoryInfo struct {
	CategoryID   int   `json:"category_id"`
	CurrentPoint int64 `json:"current_point"`
	MaxPoint     int64 `json:"max_point"`
	IsCapped     bool  `json:"is_capped"`
}

type ChapterHomeResponse struct {
	ChapterID    int                   `json:"chapter_id"`
	RankInfo     ChapterRankInfo       `json:"rank_info"`
	CategoryList []ChapterCategoryInfo `json:"category_list"`
}
