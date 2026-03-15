package utils

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaginationQuery struct {
	Page     int
	PageSize int
	Offset   int
}

func GetPagination(c *gin.Context) PaginationQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	return PaginationQuery{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	}
}

func BuildPaginationMeta(pq PaginationQuery, total int64) *Pagination {
	totalPages := int(math.Ceil(float64(total) / float64(pq.PageSize)))
	return &Pagination{
		Page:       pq.Page,
		PageSize:   pq.PageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}
}
