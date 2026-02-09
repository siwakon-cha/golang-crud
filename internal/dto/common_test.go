package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPaginationQuery_Normalize(t *testing.T) {
	tests := []struct {
		name     string
		input    *PaginationQuery
		expected *PaginationQuery
	}{
		{
			name: "valid pagination",
			input: &PaginationQuery{
				Page:     2,
				PageSize: 20,
				SortBy:   "name",
				SortDir:  "asc",
			},
			expected: &PaginationQuery{
				Page:     2,
				PageSize: 20,
				SortBy:   "name",
				SortDir:  "asc",
			},
		},
		{
			name: "invalid page - set to 1",
			input: &PaginationQuery{
				Page:     0,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
			expected: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
		},
		{
			name: "invalid page size - set to 10",
			input: &PaginationQuery{
				Page:     1,
				PageSize: 0,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
			expected: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
		},
		{
			name: "page size too large - set to 100",
			input: &PaginationQuery{
				Page:     1,
				PageSize: 200,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
			expected: &PaginationQuery{
				Page:     1,
				PageSize: 100,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
		},
		{
			name: "empty sort by - set to created_at",
			input: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "",
				SortDir:  "desc",
			},
			expected: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
		},
		{
			name: "invalid sort dir - set to desc",
			input: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "invalid",
			},
			expected: &PaginationQuery{
				Page:     1,
				PageSize: 10,
				SortBy:   "created_at",
				SortDir:  "desc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.input.Normalize()
			assert.Equal(t, tt.expected.Page, tt.input.Page)
			assert.Equal(t, tt.expected.PageSize, tt.input.PageSize)
			assert.Equal(t, tt.expected.SortBy, tt.input.SortBy)
			assert.Equal(t, tt.expected.SortDir, tt.input.SortDir)
		})
	}
}

func TestPaginationQuery_Offset(t *testing.T) {
	tests := []struct {
		name     string
		query    *PaginationQuery
		expected int
	}{
		{
			name: "page 1 - offset 0",
			query: &PaginationQuery{
				Page:     1,
				PageSize: 10,
			},
			expected: 0,
		},
		{
			name: "page 2 - offset 10",
			query: &PaginationQuery{
				Page:     2,
				PageSize: 10,
			},
			expected: 10,
		},
		{
			name: "page 3 with page size 20 - offset 40",
			query: &PaginationQuery{
				Page:     3,
				PageSize: 20,
			},
			expected: 40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.query.Offset()
			assert.Equal(t, tt.expected, offset)
		})
	}
}
