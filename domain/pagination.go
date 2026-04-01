package domain

type PaginationMetadata struct {
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	CurrentPage int   `json:"current_page"`
	PageSize    int   `json:"page_size"`
	HasNext     bool  `json:"has_next"`
	HasPrev     bool  `json:"has_prev"`
}

type PaginatedResponse[T any] struct {
	Data     []T                `json:"data"`
	Metadata PaginationMetadata `json:"metadata"`
}
