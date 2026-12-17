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
	"golang-web/internal/validator"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type stubOrderSearcher struct {
	rows   []model.OrderSummary
	errs   validator.ValidatorErrors
	err    error
	gotReq *model.SearchOrderRequest
	gotNow time.Time
}

func (s *stubOrderSearcher) Search(ctx context.Context, req *model.SearchOrderRequest, now time.Time) ([]model.OrderSummary, validator.ValidatorErrors, error) {
	s.gotReq = req
	s.gotNow = now
	return s.rows, s.errs, s.err
}

func orderFixedNow() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) }

func TestAPIOrderListSuccess(t *testing.T) {
	stub := &stubOrderSearcher{rows: []model.OrderSummary{{
		ID:             4,
		CustomerName:   "Pak Budi (Syukuran)",
		EventDate:      time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		ProductionDate: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		MenuCount:      2,
		TotalPortions:  120,
		Locked:         false,
	}}}
	h := &APIOrderHandler{Log: logrus.New(), OrderService: stub, Now: orderFixedNow}

	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/orders?event_date=2026-12-24", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got apiOrdersResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || len(got.Items) != 1 {
		t.Fatalf("count/items = %d/%d, want 1/1", got.Count, len(got.Items))
	}
	item := got.Items[0]
	if item.ID != 4 || item.CustomerName != "Pak Budi (Syukuran)" || item.MenuCount != 2 || item.TotalPortions != 120 || item.Locked {
		t.Fatalf("unexpected item: %+v", item)
	}
	if item.EventDate != "24 Des 2026" || item.ProductionDate != "24 Des 2026" {
		t.Fatalf("tanggal tidak diformat oleh view: %+v", item)
	}
	if stub.gotReq == nil || stub.gotReq.EventDate != "2026-12-24" {
		t.Fatalf("service menerima req = %+v", stub.gotReq)
	}
	if !stub.gotNow.Equal(orderFixedNow()) {
		t.Fatalf("now = %v, want %v", stub.gotNow, orderFixedNow())
	}
}

func TestAPIOrderListInvalidDate(t *testing.T) {
	stub := &stubOrderSearcher{errs: validator.ValidatorErrors{"EventDate": "Format tanggal tidak valid"}}
	h := &APIOrderHandler{Log: logrus.New(), OrderService: stub, Now: orderFixedNow}

	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/orders?event_date=24-12-2026", nil))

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

func TestAPIOrderListServiceError(t *testing.T) {
	stub := &stubOrderSearcher{err: errors.New("db down")}
	h := &APIOrderHandler{Log: logrus.New(), OrderService: stub, Now: orderFixedNow}

	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
}

func TestAPIOrderListUnauthorized(t *testing.T) {
	stub := &stubOrderSearcher{}
	h := &APIOrderHandler{Log: logrus.New(), OrderService: stub, Now: orderFixedNow}
	authMiddleware := middleware.NewAuthMiddleware(logrus.New(), nil, nil)

	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(authMiddleware.AuthenticateAPI)
		r.Get("/orders", h.List)
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil))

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
	if stub.gotReq != nil {
		t.Fatal("handler tidak boleh dipanggil tanpa sesi")
	}
}
