package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/timeutil"
	"golang-web/internal/view"

	"github.com/sirupsen/logrus"
)

type cogsDetailProvider interface {
	GetMenuCogs(ctx context.Context, id int64, now time.Time) (*model.MenuCogs, error)
}

type APICogsDetailHandler struct {
	Log         *logrus.Logger
	CogsService cogsDetailProvider
	Now         func() time.Time
}

func NewAPICogsDetailHandler(logger *logrus.Logger, s *service.CogsService) *APICogsDetailHandler {
	return &APICogsDetailHandler{Log: logger, CogsService: s, Now: time.Now}
}

type apiCogsDetailLine struct {
	IngredientName   string `json:"ingredient_name"`
	Quantity         string `json:"quantity"`
	Unit             string `json:"unit"`
	PricePerBaseUnit string `json:"price_per_base_unit"`
	PriceSince       string `json:"price_since"`
	Cost             string `json:"cost"`
	Share            string `json:"share"`
	HasPrice         bool   `json:"has_price"`
}

type apiCogsDetailResponse struct {
	MenuID         int64               `json:"menu_id"`
	Name           string              `json:"name"`
	Status         string              `json:"status"`
	CogsPerPortion string              `json:"cogs_per_portion"`
	ItemCount      int                 `json:"item_count"`
	MissingCount   int                 `json:"missing_count"`
	AsOf           string              `json:"as_of"`
	Lines          []apiCogsDetailLine `json:"lines"`
}

func (h *APICogsDetailHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Show mengembalikan rincian HPP per porsi. Field harga bernilai string kosong
// bila bahan belum punya harga, mengikuti keluaran view.CogsDetail.
func (h *APICogsDetailHandler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("menuID"), 10, 64)
	if err != nil || id <= 0 {
		apiWriteError(w, http.StatusBadRequest, "menu_id tidak valid")
		return
	}

	now := h.now()
	item, err := h.CogsService.GetMenuCogs(r.Context(), id, now)
	if errors.Is(err, service.ErrMenuNotFound) {
		apiWriteError(w, http.StatusNotFound, "data tidak ditemukan")
		return
	}
	if err != nil {
		h.Log.WithError(err).Error("api cogs detail failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil data HPP")
		return
	}

	menu, viewRows := view.CogsDetail(item)
	lines := make([]apiCogsDetailLine, 0, len(viewRows))
	for _, v := range viewRows {
		lines = append(lines, apiCogsDetailLine{
			IngredientName:   v.IngredientName,
			Quantity:         v.Quantity,
			Unit:             v.Unit,
			PricePerBaseUnit: v.PricePerBaseUnit,
			PriceSince:       v.PriceSince,
			Cost:             v.Cost,
			Share:            v.Share,
			HasPrice:         v.HasPrice,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiCogsDetailResponse{
		MenuID:         menu.ID,
		Name:           menu.Name,
		Status:         menu.Status,
		CogsPerPortion: menu.Cogs,
		ItemCount:      menu.ItemCount,
		MissingCount:   menu.MissingCount,
		AsOf:           timeutil.FormatDateID(timeutil.Today(now)),
		Lines:          lines,
	})
}
