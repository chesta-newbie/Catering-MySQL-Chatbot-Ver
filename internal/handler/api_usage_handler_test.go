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

type stubUsageProvider struct {
	report  *model.UsageReport
	err     error
	gotDate time.Time
	gotNow  time.Time
}

func (s *stubUsageProvider) GetUsageReport(ctx context.Context, date, now time.Time) (*model.UsageReport, error) {
	s.gotDate = date
	s.gotNow = now
	return s.report, s.err
}

func usageTestRouter(h *APIUsageHandler, role string, withAuth bool) chi.Router {
	return apiTestRouter(role, withAuth, func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(logrus.New(), nil, nil).AuthorizeAPI(auth.RoleOwner))
		r.Get("/reports/usage/{date}", h.Show)
	})
}

func usageTestReport() *model.UsageReport {
	return &model.UsageReport{
		Date:          time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		OrderCount:    1,
		TotalPortions: 120,
		Lines: []model.UsageLine{{
			IngredientName: "Beras", Unit: "g", Status: "match",
			Planned: big.NewRat(18000, 1), Actual: big.NewRat(18200, 1),
			Variance: big.NewRat(200, 1), Pct: big.NewRat(11, 1000),
			Value: big.NewRat(2880, 1),
		}},
		Summary: model.UsageSummary{
			UnderCount: 1, TotalValue: big.NewRat(-12000, 1), HasValue: true,
		},
	}
}

func TestAPIUsageOwnerSuccess(t *testing.T) {
	stub := &stubUsageProvider{report: usageTestReport()}
	h := &APIUsageHandler{Log: logrus.New(), UsageReportService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	usageTestRouter(h, auth.RoleOwner, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/reports/usage/2026-12-24", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got apiUsageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Date != "2026-12-24" || got.Label != "24 Des 2026" || got.OrderCount != 1 || got.TotalPortions != 120 {
		t.Fatalf("header = %+v", got)
	}
	if len(got.Lines) != 1 {
		t.Fatalf("lines = %+v", got.Lines)
	}
	line := got.Lines[0]
	if line.Planned != "18000" || line.Actual != "18200" || line.Variance != "+200" || line.VariancePct != "+1.1%" || line.VarianceValue != "+Rp2.880" || line.Status != "match" || !line.HasPrice {
		t.Fatalf("line = %+v", line)
	}
	if got.Summary.TotalVarianceValue != "-Rp12.000" || got.Summary.UnderCount != 1 || !got.Summary.HasValue {
		t.Fatalf("summary = %+v", got.Summary)
	}
	if !stub.gotDate.Equal(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)) || !stub.gotNow.Equal(cogsFixedNow()) {
		t.Fatalf("service menerima date=%v now=%v", stub.gotDate, stub.gotNow)
	}
}

func TestAPIUsageStaffForbidden(t *testing.T) {
	stub := &stubUsageProvider{report: usageTestReport()}
	h := &APIUsageHandler{Log: logrus.New(), UsageReportService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	usageTestRouter(h, auth.RoleStaff, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/reports/usage/2026-12-24", nil))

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
	if !stub.gotDate.IsZero() {
		t.Fatal("handler tidak boleh dipanggil untuk STAFF")
	}
}

func TestAPIUsageUnauthorized(t *testing.T) {
	stub := &stubUsageProvider{report: usageTestReport()}
	h := &APIUsageHandler{Log: logrus.New(), UsageReportService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	usageTestRouter(h, "", true).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/reports/usage/2026-12-24", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
}

func TestAPIUsageInvalidDate(t *testing.T) {
	stub := &stubUsageProvider{report: usageTestReport()}
	h := &APIUsageHandler{Log: logrus.New(), UsageReportService: stub, Now: cogsFixedNow}

	rec := httptest.NewRecorder()
	usageTestRouter(h, auth.RoleOwner, false).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/reports/usage/24-12-2026", nil))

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
