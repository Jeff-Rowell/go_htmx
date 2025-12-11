package home

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

func HandleTab1(c echo.Context) error {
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
		CurrentPage: "tab1",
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
		return c.Render(http.StatusOK, "tab1-table", data)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "tab1", data)
	}
	return c.Render(http.StatusOK, "tab1-full", data)
}

type Tab1ModalData struct {
	ModalType       MODAL
	Title           string
	ItemId          string
	ItemName        string
	ItemDescription string
}

func HandleTab1DownloadModal(c echo.Context) error {
	itemId := c.Param("id")
	return c.Render(http.StatusOK, "download-modal", Tab1ModalData{
		ModalType:       DOWNLOAD_MODAL,
		Title:           "LOL DOWNLOAD WUT",
		ItemId:          itemId,
		ItemName:        fmt.Sprintf("Item %s's name", itemId),
		ItemDescription: fmt.Sprintf("Item %s's description", itemId),
	})
}

func HandleTab1UpdateModal(c echo.Context) error {
	itemId := c.Param("id")
	return c.Render(http.StatusOK, "update-modal", Tab1ModalData{
		ModalType:       UPDATE_MODAL,
		Title:           "LOL UPDATE WUT",
		ItemId:          itemId,
		ItemName:        fmt.Sprintf("Item %s's name", itemId),
		ItemDescription: fmt.Sprintf("Item %s's description", itemId),
	})
}

func HandleTab1DeleteModal(c echo.Context) error {
	itemId := c.Param("id")
	return c.Render(http.StatusOK, "delete-modal", Tab1ModalData{
		ModalType:       DELETE_MODAL,
		Title:           "LOL DELETE WUT",
		ItemId:          itemId,
		ItemName:        fmt.Sprintf("Item %s's name", itemId),
		ItemDescription: fmt.Sprintf("Item %s's description", itemId),
	})
}

func HandleTab1Download(c echo.Context) error {
	page := 1
	pageSize := 10
	totalItems := 53
	totalPages := (totalItems + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize
	pageRange := generatePageRange(page, totalPages)
	tableData := getData(offset, pageSize, totalItems)
	data := &Data{
		CurrentPage: "tab1",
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
	return c.Render(http.StatusOK, "tab1-table", data)
}

func HandleTab1Update(c echo.Context) error {
	page := 1
	pageSize := 10
	totalItems := 53
	totalPages := (totalItems + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize
	pageRange := generatePageRange(page, totalPages)
	tableData := getData(offset, pageSize, totalItems)
	data := &Data{
		CurrentPage: "tab1",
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
	return c.Render(http.StatusOK, "tab1-table", data)
}

func HandleTab1Delete(c echo.Context) error {
	page := 1
	pageSize := 10
	totalItems := 53
	totalPages := (totalItems + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize
	pageRange := generatePageRange(page, totalPages)
	tableData := getData(offset, pageSize, totalItems)
	data := &Data{
		CurrentPage: "tab1",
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
	return c.Render(http.StatusOK, "tab1-table", data)
}
