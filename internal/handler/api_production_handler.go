package handler

import (
	"context"
	"net/http"
	"time"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/timeutil"
	"golang-web/internal/view"

	"github.com/sirupsen/logrus"
)

type planProvider interface {
	GetPlan(ctx context.Context, date, now time.Time) (*model.ProductionPlan, error)
}

type APIProductionHandler struct {
	Log               *logrus.Logger
	ProductionService planProvider
	Now               func() time.Time
}

func NewAPIProductionHandler(logger *logrus.Logger, s *service.ProductionService) *APIProductionHandler {
	return &APIProductionHandler{Log: logger, ProductionService: s, Now: time.Now}
}

type apiProductionOrder struct {
	ID            int64  `json:"id"`
	CustomerName  string `json:"customer_name"`
	EventDate     string `json:"event_date"`
	TotalPortions int    `json:"total_portions"`
	Locked        bool   `json:"locked"`
}

type apiProductionMenu struct {
	MenuID   int64  `json:"menu_id"`
	MenuName string `json:"menu_name"`
	Portions int    `json:"portions"`
}

type apiProductionRequirement struct {
	Name     string `json:"name"`
	Unit     string `json:"unit"`
	Required string `json:"required"`
	Stock    string `json:"stock"`
	Short    bool   `json:"short"`
}

type apiShoppingItem struct {
	Name                 string `json:"name"`
	Unit                 string `json:"unit"`
	Shortage             string `json:"shortage"`
	BuyQty               int64  `json:"buy_qty"`
	PurchaseUnit         string `json:"purchase_unit"`
	HasPrice             bool   `json:"has_price"`
	PricePerPurchaseUnit string `json:"price_per_purchase_unit"`
	Subtotal             string `json:"subtotal"`
}

type apiShopping struct {
	Items           []apiShoppingItem `json:"items"`
	TotalCost       string            `json:"total_cost"`
	PriceIncomplete bool              `json:"price_incomplete"`
}

type apiProductionResponse struct {
	Date              string                     `json:"date"`
	Label             string                     `json:"label"`
	OrderCount        int                        `json:"order_count"`
	TotalPortions     int                        `json:"total_portions"`
	HasEditableOrders bool                       `json:"has_editable_orders"`
	Orders            []apiProductionOrder       `json:"orders"`
	Menus             []apiProductionMenu        `json:"menus"`
	Requirements      []apiProductionRequirement `json:"requirements"`
	Shopping          apiShopping                `json:"shopping"`
}

func (h *APIProductionHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Show mengembalikan rencana produksi dan daftar belanja. Semua angka sudah
// diformat oleh view.ProductionPlan, sama seperti halaman /production/{date}.
func (h *APIProductionHandler) Show(w http.ResponseWriter, r *http.Request) {
	date, err := timeutil.ParseDateISO(r.PathValue("date"))
	if err != nil {
		apiWriteError(w, http.StatusBadRequest, "format tanggal harus YYYY-MM-DD")
		return
	}

	plan, err := h.ProductionService.GetPlan(r.Context(), date, h.now())
	if err != nil {
		h.Log.WithError(err).Error("api production plan failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil rencana produksi")
		return
	}

	header, orderRows, menuRows, requirementRows, shoppingView := view.ProductionPlan(plan)

	orders := make([]apiProductionOrder, 0, len(orderRows))
	for _, v := range orderRows {
		orders = append(orders, apiProductionOrder{
			ID:            v.ID,
			CustomerName:  v.CustomerName,
			EventDate:     v.EventDate,
			TotalPortions: v.TotalPortions,
			Locked:        v.Locked,
		})
	}

	menus := make([]apiProductionMenu, 0, len(menuRows))
	for _, v := range menuRows {
		menus = append(menus, apiProductionMenu{MenuID: v.MenuID, MenuName: v.MenuName, Portions: v.Portions})
	}

	requirements := make([]apiProductionRequirement, 0, len(requirementRows))
	for _, v := range requirementRows {
		requirements = append(requirements, apiProductionRequirement{
			Name:     v.Name,
			Unit:     v.Unit,
			Required: v.Required,
			Stock:    v.Stock,
			Short:    v.Short,
		})
	}

	items := make([]apiShoppingItem, 0, len(shoppingView.Rows))
	for _, v := range shoppingView.Rows {
		items = append(items, apiShoppingItem{
			Name:                 v.Name,
			Unit:                 v.Unit,
			Shortage:             v.Shortage,
			BuyQty:               v.BuyQty,
			PurchaseUnit:         v.PurchaseUnit,
			HasPrice:             v.HasPrice,
			PricePerPurchaseUnit: v.PricePerPurchaseUnit,
			Subtotal:             v.Subtotal,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiProductionResponse{
		Date:              header.Date,
		Label:             header.Label,
		OrderCount:        header.OrderCount,
		TotalPortions:     header.TotalPortions,
		HasEditableOrders: header.HasEditableOrders,
		Orders:            orders,
		Menus:             menus,
		Requirements:      requirements,
		Shopping: apiShopping{
			Items:           items,
			TotalCost:       shoppingView.TotalCost,
			PriceIncomplete: shoppingView.PriceIncomplete,
		},
	})
}
