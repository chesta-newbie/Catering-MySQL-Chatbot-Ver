package handler

import (
	"context"
	"net/http"
	"time"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/validator"
	"golang-web/internal/view"

	"github.com/sirupsen/logrus"
)

type orderSearcher interface {
	Search(ctx context.Context, req *model.SearchOrderRequest, now time.Time) ([]model.OrderSummary, validator.ValidatorErrors, error)
}

type APIOrderHandler struct {
	Log          *logrus.Logger
	OrderService orderSearcher
	Now          func() time.Time
}

func NewAPIOrderHandler(logger *logrus.Logger, s *service.OrdersService) *APIOrderHandler {
	return &APIOrderHandler{Log: logger, OrderService: s, Now: time.Now}
}

type apiOrderItem struct {
	ID             int64  `json:"id"`
	CustomerName   string `json:"customer_name"`
	EventDate      string `json:"event_date"`
	ProductionDate string `json:"production_date"`
	MenuCount      int    `json:"menu_count"`
	TotalPortions  int    `json:"total_portions"`
	Locked         bool   `json:"locked"`
}

type apiOrdersResponse struct {
	Items []apiOrderItem `json:"items"`
	Count int            `json:"count"`
}

func (h *APIOrderHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// List mengembalikan pesanan. Angka dan tanggal diformat oleh view.OrderSummaries,
// fungsi yang sama dengan halaman HTML /orders.
func (h *APIOrderHandler) List(w http.ResponseWriter, r *http.Request) {
	req := &model.SearchOrderRequest{
		EventDate:      r.URL.Query().Get("event_date"),
		ProductionDate: r.URL.Query().Get("production_date"),
	}

	rows, errs, err := h.OrderService.Search(r.Context(), req, h.now())
	if err != nil {
		h.Log.WithError(err).Error("api orders list failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil data pesanan")
		return
	}
	if errs != nil {
		apiWriteError(w, http.StatusBadRequest, "format tanggal harus YYYY-MM-DD")
		return
	}

	viewRows := view.OrderSummaries(rows)
	items := make([]apiOrderItem, 0, len(viewRows))
	for _, v := range viewRows {
		items = append(items, apiOrderItem{
			ID:             v.ID,
			CustomerName:   v.CustomerName,
			EventDate:      v.EventDate,
			ProductionDate: v.ProductionDate,
			MenuCount:      v.MenuCount,
			TotalPortions:  v.TotalPortions,
			Locked:         v.Locked,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiOrdersResponse{Items: items, Count: len(items)})
}
