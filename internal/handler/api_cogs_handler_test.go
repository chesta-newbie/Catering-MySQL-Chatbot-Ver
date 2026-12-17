package handler

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-web/internal/auth"
	"golang-web/internal/middleware"
	"golang-web/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

func apiTestRouter(role string, withAuth bool, register func(chi.Router)) chi.Router {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		if withAuth {
			r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthenticateAPI)
		}
		if role != "" {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					next.ServeHTTP(w, r.WithContext(auth.WithRole(r.Context(), role)))
				})
			})
		}
		register(r)
	})
	return r
}

func cogsFixedNow() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) }

type stubCogsLister struct {
	items  []model.MenuCogs
	err    error
	gotNow time.Time
}

func (s *stubCogsLister) ListMenuCogs(ctx context.Context, now time.Time) ([]model.MenuCogs, error) {
	s.gotNow = now
	return s.items, s.err
}

func TestAPICogsListOwnerSuccess(t *testing.T) {
	stub := &stubCogsLister{items: []model.MenuCogs{{
		Menu:  model.MenuRef{ID: 4, Name: "Nasi Box Ayam Bakar"},
		Lines: []model.CostLine{{}, {}}, Total: big.NewRat(25300, 1),
		Missing: 1, Status: "incomplete",
	}}}
	h := &APICogsHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	apiTestRouter(auth.RoleOwner, false, func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthorizeAPI(auth.RoleOwner))
		r.Get("/cogs", h.List)
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got apiCogsListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || len(got.Items) != 1 {
		t.Fatalf("count/items = %d/%d", got.Count, len(got.Items))
	}
	item := got.Items[0]
	if item.MenuID != 4 || item.CogsPerPortion != "Rp25.300" || item.Status != "incomplete" || item.ItemCount != 2 || item.MissingCount != 1 {
		t.Fatalf("item = %+v", item)
	}
	if !stub.gotNow.Equal(cogsFixedNow()) {
		t.Fatalf("now = %v", stub.gotNow)
	}
}

func TestAPICogsListStaffForbidden(t *testing.T) {
	stub := &stubCogsLister{}
	h := &APICogsHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	apiTestRouter(auth.RoleStaff, false, func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthorizeAPI(auth.RoleOwner))
		r.Get("/cogs", h.List)
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs", nil))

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
}

func TestAPICogsListUnauthorized(t *testing.T) {
	stub := &stubCogsLister{}
	h := &APICogsHandler{Log: logrus.New(), CogsService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	apiTestRouter("", true, func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthorizeAPI(auth.RoleOwner))
		r.Get("/cogs", h.List)
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cogs", nil))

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
}
