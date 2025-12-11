package home

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type MODAL int

const (
	UPDATE_MODAL MODAL = iota
	DELETE_MODAL
	DOWNLOAD_MODAL
)

type Data struct {
	CurrentPage   string
	Chart1        ChartData
	Chart2        ChartData
	Chart3        ChartData
	CalendarMenu1 CalendarMenu
	CalendarMenu2 CalendarMenu
	CalendarMenu3 CalendarMenu
	Pagination    Pagination
	TableData     []TableRow
}

type TableRow struct {
	Id   int
	Col1 string
	Col2 string
	Col3 string
	Col4 string
}

type ChartData struct {
	Labels []string `json:"labels"`
	Data   []int    `json:"data"`
}

type CalendarMenu struct {
	MenuId   string
	Endpoint string
	Target   string
	Years    []string
}

type Pagination struct {
	CurrentPage int
	PageSize    int
	TotalPages  int
	TotalItems  int
	HasPrev     bool
	HasNext     bool
	PageRange   []int
}

func HandleHomePage(c echo.Context) error {
	years := []string{"2024", "2025"}
	data := &Data{
		CurrentPage: "home",
		Chart1: ChartData{
			Labels: []string{"label1", "label2", "label3", "label4"},
			Data:   []int{16, 22, 3, 9},
		},
		Chart2: ChartData{
			Labels: []string{"label1", "label2", "label3", "label4"},
			Data:   []int{16, 22, 3, 9},
		},
		Chart3: ChartData{
			Labels: []string{"label1", "label2", "label3", "label4"},
			Data:   []int{16, 22, 3, 9},
		},
		CalendarMenu1: CalendarMenu{
			MenuId:   "calendar-menu-1",
			Endpoint: "/api/v1/chart1/data",
			Target:   "chart1-data",
			Years:    years,
		},
		CalendarMenu2: CalendarMenu{
			MenuId:   "calendar-menu-2",
			Endpoint: "/api/v1/chart2/data",
			Target:   "chart2-data",
			Years:    years,
		},
		CalendarMenu3: CalendarMenu{
			MenuId:   "calendar-menu-3",
			Endpoint: "/api/v1/chart3/data",
			Target:   "chart3-data",
			Years:    years,
		},
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "home", data)
	}
	return c.Render(http.StatusOK, "authenticated", data)
}

func getData(offset, pageSize, totalItems int) []TableRow {
	data := []TableRow{}

	for i := offset; i < offset+pageSize && i < totalItems; i++ {
		data = append(data, TableRow{
			Id:   i,
			Col1: "lol",
			Col2: "wut",
			Col3: "fizz",
			Col4: "buzz",
		})
	}
	return data
}

func generatePageRange(page, totalPages int) []int {
	const maxVisible = 5

	if totalPages <= maxVisible {
		pages := make([]int, totalPages)
		for i := range pages {
			pages[i] = i + 1
		}
		return pages
	}

	start := page - 2
	end := page + 2

	if start < 1 {
		start = 1
		end = maxVisible
	}

	if end > totalPages {
		end = totalPages
		start = totalPages - maxVisible + 1
	}

	pages := make([]int, 0, maxVisible)
	for i := start; i <= end; i++ {
		pages = append(pages, i)
	}
	return pages
}

func HandleChart1Data(c echo.Context) error {
	year := c.FormValue("year")
	data := &Data{}
	switch year {
	case "2024":
		data = &Data{
			CurrentPage: "home",
			Chart1: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{1, 202, 30, 90},
			},
		}
	default:
		data = &Data{
			CurrentPage: "home",
			Chart1: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{16, 22, 3, 9},
			},
		}
	}
	return c.Render(http.StatusOK, "chart1", data)
}

func HandleChart2Data(c echo.Context) error {
	year := c.FormValue("year")
	data := &Data{}
	switch year {
	case "2024":
		data = &Data{
			CurrentPage: "home",
			Chart2: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{1, 202, 30, 90},
			},
		}
	default:
		data = &Data{
			CurrentPage: "home",
			Chart2: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{16, 22, 3, 9},
			},
		}
	}
	return c.Render(http.StatusOK, "chart2", data)

}

func HandleChart3Data(c echo.Context) error {
	year := c.FormValue("year")
	data := &Data{}
	switch year {
	case "2024":
		data = &Data{
			CurrentPage: "home",
			Chart1: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{1, 202, 30, 90},
			},
		}
	default:
		data = &Data{
			CurrentPage: "home",
			Chart3: ChartData{
				Labels: []string{"label1", "label2", "label3", "label4"},
				Data:   []int{16, 22, 3, 9},
			},
		}
	}
	return c.Render(http.StatusOK, "chart3", data)
}
