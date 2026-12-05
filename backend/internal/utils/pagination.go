package utils

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Pagination holds normalized list query parameters.
type Pagination struct {
	Page   int
	Limit  int
	Offset int
	Search string
}

// PaginatedData wraps paginated list items with metadata.
type PaginatedData[T any] struct {
	Items      []T   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// ParsePagination extracts page, limit, and search query parameters with safe bounds.
func ParsePagination(c *gin.Context) Pagination {
	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}

	limit := 10
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		if l > 100 {
			l = 100
		}
		limit = l
	}

	return Pagination{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
		Search: strings.TrimSpace(c.Query("search")),
	}
}

// NewPaginatedData builds a PaginatedData payload ensuring non-nil slices.
func NewPaginatedData[T any](items []T, total int64, p Pagination) PaginatedData[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(p.Limit) - 1) / int64(p.Limit))
	}
	return PaginatedData[T]{
		Items:      items,
		Total:      total,
		Page:       p.Page,
		Limit:      p.Limit,
		TotalPages: totalPages,
	}
}
