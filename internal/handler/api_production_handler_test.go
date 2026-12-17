package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-web/internal/middleware"
	"golang-web/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type stubPlanProvider struct {
	plan    *model.ProductionPlan
	err     error
	gotDate time.Time
	gotNow  time.Time
}

func (s *stubPlanProvider) GetPlan(ctx context.Context, date, now time.Time) (*model.ProductionPlan, error) {
	s.gotDate = date
	s.gotNow = now
	return s.plan, s.err
}

func productionFixedNow() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) }

func productionTestPlan() *model.ProductionPlan {
	date := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	return &model.ProductionPlan{
		Date: date,
		Orders: []model.OrderSummary{{
			ID: 4, CustomerName: "Pak Budi (Syukuran)", EventDate: date,
			ProductionDate: date, TotalPortions: 120,
		}},
		Menus:             []model.ProductionMenu{{MenuID: 4, MenuName: "Nasi Box Ayam Bakar", Portions: 120}},
		TotalPortions:     120,
		HasEditableOrders: true,
		Requirements: []model.ProductionRequirement{{
			Name: "Beras", Unit: "g", Required: "18000", Stock: "12500", Short: true,
		}},
		Shopping: model.ShoppingList{
			Items: []model.ShoppingItem{{
				Name: "Beras", Unit: "g", Shortage: "5500", BuyQty: 2,
				PurchaseUnit: "karung 5 kg", HasPrice: true,
				PricePerPurchaseUnit: "72000", Subtotal: "144000",
			}},
			TotalCost: "144000",
		},
	}
}

func newProductionTestRouter(h *APIProductionHandler, withAuth bool) chi.Router {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		if withAuth {
			r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthenticateAPI)
		}
		r.Get("/production/{date}", h.Show)
	})
	return r
}

func TestAPIProductionShowSuccess(t *testing.T) {
	stub := &stubPlanProvider{plan: productionTestPlan()}
	h := &APIProductionHandler{Log: logrus.New(), ProductionService: stub, Now: productionFixedNow}

	rec := httptest.NewRecorder()
	newProductionTestRouter(h, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production/2026-12-24", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got apiProductionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Date != "2026-12-24" || got.Label != "24 Des 2026" || got.OrderCount != 1 || got.TotalPortions != 120 || !got.HasEditableOrders {
		t.Fatalf("header = %+v", got)
	}
	if len(got.Orders) != 1 || got.Orders[0].ID != 4 || got.Orders[0].EventDate != "24 Des 2026" || got.Orders[0].Locked {
		t.Fatalf("orders = %+v", got.Orders)
	}
	if len(got.Menus) != 1 || got.Menus[0].MenuID != 4 || got.Menus[0].Portions != 120 {
		t.Fatalf("menus = %+v", got.Menus)
	}
	if len(got.Requirements) != 1 || got.Requirements[0].Required != "18000" || got.Requirements[0].Stock != "12500" || !got.Requirements[0].Short {
		t.Fatalf("requirements = %+v", got.Requirements)
	}
	if len(got.Shopping.Items) != 1 {
		t.Fatalf("shopping items = %+v", got.Shopping.Items)
	}
	item := got.Shopping.Items[0]
	if item.BuyQty != 2 || item.Shortage != "5500" || item.PricePerPurchaseUnit != "Rp72.000" || item.Subtotal != "Rp144.000" {
		t.Fatalf("shopping item = %+v", item)
	}
	if got.Shopping.TotalCost != "Rp144.000" || got.Shopping.PriceIncomplete {
		t.Fatalf("shopping = %+v", got.Shopping)
	}
	if !stub.gotDate.Equal(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)) || !stub.gotNow.Equal(productionFixedNow()) {
		t.Fatalf("service menerima date=%v now=%v", stub.gotDate, stub.gotNow)
	}
}

func TestAPIProductionShowInvalidDate(t *testing.T) {
	stub := &stubPlanProvider{plan: productionTestPlan()}
	h := &APIProductionHandler{Log: logrus.New(), ProductionService: stub, Now: productionFixedNow}

	rec := httptest.NewRecorder()
	newProductionTestRouter(h, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production/24-12-2026", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "format tanggal harus YYYY-MM-DD" {
		t.Fatalf("error = %q", got["error"])
	}
}

func TestAPIProductionShowServiceError(t *testing.T) {
	stub := &stubPlanProvider{err: errors.New("db down")}
	h := &APIProductionHandler{Log: logrus.New(), ProductionService: stub, Now: productionFixedNow}

	rec := httptest.NewRecorder()
	newProductionTestRouter(h, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production/2026-12-24", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
}

func TestAPIProductionShowUnauthorized(t *testing.T) {
	stub := &stubPlanProvider{plan: productionTestPlan()}
	h := &APIProductionHandler{Log: logrus.New(), ProductionService: stub, Now: productionFixedNow}

	rec := httptest.NewRecorder()
	newProductionTestRouter(h, true).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production/2026-12-24", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "belum login" {
		t.Fatalf("error = %q", got["error"])
	}
	if !stub.gotDate.IsZero() {
		t.Fatal("handler tidak boleh dipanggil tanpa sesi")
	}
}
