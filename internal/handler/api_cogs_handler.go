package handler

import (
	"context"
	"net/http"
	"time"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/view"

	"github.com/sirupsen/logrus"
)

type cogsLister interface {
	ListMenuCogs(ctx context.Context, now time.Time) ([]model.MenuCogs, error)
}

type APICogsHandler struct {
	Log         *logrus.Logger
	CogsService cogsLister
	Now         func() time.Time
}

func NewAPICogsHandler(logger *logrus.Logger, s *service.CogsService) *APICogsHandler {
	return &APICogsHandler{Log: logger, CogsService: s, Now: time.Now}
}

type apiCogsMenuRow struct {
	MenuID         int64  `json:"menu_id"`
	Name           string `json:"name"`
	CogsPerPortion string `json:"cogs_per_portion"`
	Status         string `json:"status"`
	ItemCount      int    `json:"item_count"`
	MissingCount   int    `json:"missing_count"`
}

type apiCogsListResponse struct {
	Items []apiCogsMenuRow `json:"items"`
	Count int              `json:"count"`
}

func (h *APICogsHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// List mengembalikan ringkasan HPP. Angka diformat oleh view.CogsMenus,
// fungsi yang sama dengan halaman /cogs.
func (h *APICogsHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.CogsService.ListMenuCogs(r.Context(), h.now())
	if err != nil {
		h.Log.WithError(err).Error("api cogs list failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil data HPP")
		return
	}

	viewRows := view.CogsMenus(items)
	rows := make([]apiCogsMenuRow, 0, len(viewRows))
	for _, v := range viewRows {
		rows = append(rows, apiCogsMenuRow{
			MenuID:         v.ID,
			Name:           v.Name,
			CogsPerPortion: v.Cogs,
			Status:         v.Status,
			ItemCount:      v.ItemCount,
			MissingCount:   v.MissingCount,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiCogsListResponse{Items: rows, Count: len(rows)})
}
