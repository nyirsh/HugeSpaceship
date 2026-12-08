package lbp_xml

import (
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"net/http"
	"strconv"
	"strings"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

type PaginationData struct {
	Size   uint      `form:"pageSize"`
	Start  uint      `form:"pageStart"`
	Page   uint      `form:"page"`
	Domain uint      `form:"-"`
	Viewer uuid.UUID `form:"-"` // the player asking, for the fields about them such as yourDPadRating
	Labels []string  `form:"-"` // only levels with any of these labels, from LabelFilters
}

// LabelFilters reads the labels a level list is filtered by, labelFilter0 to labelFilter4, as
// Refresh does
func LabelFilters(r *http.Request) []string {
	var sent []string
	for i := 0; i < 5; i++ {
		sent = append(sent, r.URL.Query().Get("labelFilter"+strconv.Itoa(i)))
	}
	return slot.ParseLabels(strings.Join(sent, ","))
}

func GetPaginationData(r *http.Request) (PaginationData, error) {
	page := r.URL.Query().Get("page")
	var pageNumber int
	var err error

	var pageSize, pageStart int
	if page != "" {
		pageNumber, err = strconv.Atoi(page)
		if err != nil {
			return PaginationData{}, err
		}
		goto pastPageStart // If anyone want to rewrite this function to be less hellish that's just fine by me
		// For now though we're using the goto
	}

	pageSize, err = strconv.Atoi(r.URL.Query().Get("pageSize"))
	if err != nil {
		return PaginationData{}, err
	}
	pageStart, err = strconv.Atoi(r.URL.Query().Get("pageStart"))
	if err != nil {
		return PaginationData{}, err
	}

pastPageStart:

	pageData := PaginationData{
		Domain: utils.GetContextValue[uint](r.Context(), "domain"),
		Size:   uint(pageSize),
		Start:  uint(pageStart),
		Page:   uint(pageNumber),
		Labels: LabelFilters(r),
	}
	// Lists outside the game (the website's) have no session
	if session, ok := r.Context().Value("session").(auth.Session); ok {
		pageData.Viewer = session.UserID
	}

	if pageData.Page != 0 {
		pageData.Size = 50
		pageData.Start = 1 * pageData.Page
	}
	return pageData, err
}

func (p PaginationData) GetData() (uint, uint) {
	return p.Size, p.Start
}

// GetPage reads pageStart (from 1) and pageSize from a request, falling back to the first page of
// defaultSize, and never more than maxSize at a time
func GetPage(r *http.Request, defaultSize, maxSize uint64) (start, size uint64) {
	start, err := strconv.ParseUint(r.URL.Query().Get("pageStart"), 10, 64)
	if err != nil || start == 0 {
		start = 1
	}
	size, err = strconv.ParseUint(r.URL.Query().Get("pageSize"), 10, 64)
	if err != nil || size == 0 {
		size = defaultSize
	}
	return start, min(size, maxSize)
}
