package handler

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-web/internal/auth"
	"golang-web/internal/middleware"
	"golang-web/internal/model"
	"golang-web/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type stubCogsDetailProvider struct {
	item   *model.MenuCogs
	err    error
	gotID  int64
	gotNow time.Time
}

func (s *stubCogsDetailProvider) GetMenuCogs(ctx context.Context, id int64, now time.Time) (*model.MenuCogs, error) {
	s.gotID = id
	s.gotNow = now
	return s.item, s.err
}

func cogsDetailTestRouter(h *APICogsDetailHandler, role string, withAuth bool) chi.Router {
	return apiTestRouter(role, withAuth, func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthorizeAPI(auth.RoleOwner))
		r.Get("/cogs/{menuID}", h.Show)
	})
}

func cogsDetailTestItem() *model.MenuCogs {
	since := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	return &model.MenuCogs{
		Menu: model.MenuRef{ID: 4, Name: "Nasi Box Ayam Bakar"},
		Lines: []model.CostLine{{
			IngredientName: "Beras", Unit: "g", Qty: big.NewRat(150, 1),
			PricePerBase: big.NewRat(72, 5), Cost: big.NewRat(2160, 1),
			PriceSince: &since,
		}},
		Total: big.NewRat(25300, 1), Missing: 0, Status: "complete",
	}
}

func TestAPICogsDetailOwnerSuccess(t *testing.T) {
	stub := &stubCogsDetailProvider{item: cogsDetailTestItem()}
	h := &APICogsDetailHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	cogsDetailTestRouter(h, auth.RoleOwner, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs/4", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got apiCogsDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.MenuID != 4 || got.Name != "Nasi Box Ayam Bakar" || got.Status != "complete" || got.CogsPerPortion != "Rp25.300" {
		t.Fatalf("header = %+v", got)
	}
	if got.AsOf != "17 Des 2026" || len(got.Lines) != 1 {
		t.Fatalf("as_of/lines = %q/%d", got.AsOf, len(got.Lines))
	}
	line := got.Lines[0]
	if line.IngredientName != "Beras" || !line.HasPrice || line.Cost != "Rp2.160" || line.PriceSince != "28 Nov 2026" {
		t.Fatalf("line = %+v", line)
	}
	if stub.gotID != 4 || !stub.gotNow.Equal(cogsFixedNow()) {
		t.Fatalf("service menerima id=%d now=%v", stub.gotID, stub.gotNow)
	}
}

func TestAPICogsDetailStaffForbidden(t *testing.T) {
	stub := &stubCogsDetailProvider{item: cogsDetailTestItem()}
	h := &APICogsDetailHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	cogsDetailTestRouter(h, auth.RoleStaff, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs/4", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "akses ditolak" {
		t.Fatalf("error = %q", got["error"])
	}
	if stub.gotID != 0 {
		t.Fatal("handler tidak boleh dipanggil untuk STAFF")
	}
}

func TestAPICogsDetailUnauthorized(t *testing.T) {
	stub := &stubCogsDetailProvider{item: cogsDetailTestItem()}
	h := &APICogsDetailHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	cogsDetailTestRouter(h, "", true).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs/4", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
}

func TestAPICogsDetailNotFound(t *testing.T) {
	stub := &stubCogsDetailProvider{err: service.ErrMenuNotFound}
	h := &APICogsDetailHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	cogsDetailTestRouter(h, auth.RoleOwner, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs/999", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "data tidak ditemukan" {
		t.Fatalf("error = %q", got["error"])
	}
}

func TestAPICogsDetailInvalidID(t *testing.T) {
	stub := &stubCogsDetailProvider{err: errors.New("should not be called")}
	h := &APICogsDetailHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	cogsDetailTestRouter(h, auth.RoleOwner, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs/abc", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "menu_id tidak valid" {
		t.Fatalf("error = %q", got["error"])
	}
}
