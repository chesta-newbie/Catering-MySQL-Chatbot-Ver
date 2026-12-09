package handler

import (
	"net/http"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/view"

	"github.com/sirupsen/logrus"
)

type APIStockHandler struct {
	Log          *logrus.Logger
	StockService *service.StockService
}

func NewAPIStockHandler(logger *logrus.Logger, stockService *service.StockService) *APIStockHandler {
	return &APIStockHandler{Log: logger, StockService: stockService}
}

type apiStockItem struct {
	IngredientID       int64  `json:"ingredient_id"`
	Name               string `json:"name"`
	Stock              string `json:"stock"`
	Unit               string `json:"unit"`
	PurchaseEquivalent string `json:"purchase_equivalent"`
	LastMovement       string `json:"last_movement"`
	Negative           bool   `json:"negative"`
}

type apiStockResponse struct {
	Items         []apiStockItem `json:"items"`
	NegativeCount int            `json:"negative_count"`
}

// List mengembalikan stok bahan. Angka diformat oleh view.StockRows,
// fungsi yang sama dengan halaman HTML /stock, sehingga keduanya selalu konsisten.
func (h *APIStockHandler) List(w http.ResponseWriter, r *http.Request) {
	req := model.SearchStockRequest{Q: r.URL.Query().Get("q")}

	rows, negativeCount, err := h.StockService.ListStocks(r.Context(), req)
	if err != nil {
		h.Log.WithError(err).Error("api stock list failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil data stok")
		return
	}

	viewRows := view.StockRows(rows)
	items := make([]apiStockItem, 0, len(viewRows))
	for _, v := range viewRows {
		items = append(items, apiStockItem{
			IngredientID:       v.IngredientID,
			Name:               v.Name,
			Stock:              v.Stock,
			Unit:               v.Unit,
			PurchaseEquivalent: v.PurchaseEquivalent,
			LastMovement:       v.LastMovement,
			Negative:           v.Negative,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiStockResponse{Items: items, NegativeCount: negativeCount})
}