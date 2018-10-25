package req

import "time"

type (
	TransactionHistoriesFilter struct {
		StartDate *time.Time `json:"start_date"`
		EndDate   *time.Time `json:"end_date"`
	}

	// Use for params func
	FilterParams struct {
		Page       int        `json:"page" structs:"page"`
		PageSize   int        `json:"page_size" structs:"page_size"`
		SortBy     string     `json:"sort_by" structs:"sort_by"`
		SortType   string     `json:"sort_type" structs:"sort_type"`
		SearchText string     `json:"search_text" structs:"search_text"`
		StartDate  *time.Time `json:"start_date" structs:"start_date"`
		EndDate    *time.Time `json:"end_date" structs:"end_date"`
	}
)
