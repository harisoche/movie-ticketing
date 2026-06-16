package request

type ListEventsQuery struct {
	Page       int    `query:"page"`
	PerPage    int    `query:"per_page"`
	Search     string `query:"search"`
	CategoryID int64  `query:"category_id"`
	City       string `query:"city"`
	Sort       string `query:"sort"`
}
