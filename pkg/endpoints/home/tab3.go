package home

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

func HandleTab3(c echo.Context) error {
	page := 1
	if p := c.QueryParam("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	pageSize := 10
	if p := c.QueryParam("page_size"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	totalItems := 53
	totalPages := (totalItems + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize
	pageRange := generatePageRange(page, totalPages)

	tableData := getData(offset, pageSize, totalItems)

	data := &Data{
		CurrentPage: "tab3",
		TableData:   tableData,
		Pagination: Pagination{
			CurrentPage: page,
			PageSize:    pageSize,
			TotalPages:  totalPages,
			TotalItems:  totalItems,
			HasPrev:     page > 1,
			HasNext:     page < totalPages,
			PageRange:   pageRange,
		},
	}
	if c.Request().Header.Get("HX-Request") == "true" && (c.QueryParam("page") != "" || c.QueryParam("page_size") != "") {
		return c.Render(http.StatusOK, "tab3-table", data)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "tab3", data)
	}
	return c.Render(http.StatusOK, "tab3-full", data)
}
