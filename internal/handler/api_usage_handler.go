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

type usageReportProvider interface {
	GetUsageReport(ctx context.Context, date, now time.Time) (*model.UsageReport, error)
}

type APIUsageHandler struct {
	Log                *logrus.Logger
	UsageReportService usageReportProvider
	Now                func() time.Time
}

func NewAPIUsageHandler(logger *logrus.Logger, s *service.UsageReportService) *APIUsageHandler {
	return &APIUsageHandler{Log: logger, UsageReportService: s, Now: time.Now}
}

type apiUsageLine struct {
	IngredientName string `json:"ingredient_name"`
	Unit           string `json:"unit"`
	Planned        string `json:"planned"`
	Actual         string `json:"actual"`
	Variance       string `json:"variance"`
	VariancePct    string `json:"variance_pct"`
	VarianceValue  string `json:"variance_value"`
	Status         string `json:"status"`
	HasPrice       bool   `json:"has_price"`
}

type apiUsageSummary struct {
	OverCount          int    `json:"over_count"`
	UnderCount         int    `json:"under_count"`
	UnrecordedCount    int    `json:"unrecorded_count"`
	TotalVarianceValue string `json:"total_variance_value"`
	HasValue           bool   `json:"has_value"`
	PriceIncomplete    bool   `json:"price_incomplete"`
}

type apiUsageResponse struct {
	Date          string          `json:"date"`
	Label         string          `json:"label"`
	OrderCount    int             `json:"order_count"`
	TotalPortions int             `json:"total_portions"`
	Lines         []apiUsageLine  `json:"lines"`
	Summary       apiUsageSummary `json:"summary"`
}

func (h *APIUsageHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Show mengembalikan laporan pemakaian. Angka diformat oleh view.UsageReport,
// fungsi yang sama dengan halaman /reports/usage/{date}.
func (h *APIUsageHandler) Show(w http.ResponseWriter, r *http.Request) {
	date, err := timeutil.ParseDateISO(r.PathValue("date"))
	if err != nil {
		apiWriteError(w, http.StatusBadRequest, "format tanggal harus YYYY-MM-DD")
		return
	}

	report, err := h.UsageReportService.GetUsageReport(r.Context(), date, h.now())
	if err != nil {
		h.Log.WithError(err).Error("api usage report failed")
		apiWriteError(w, http.StatusInternalServerError, "gagal mengambil laporan pemakaian")
		return
	}

	production, viewRows, summaryView := view.UsageReport(report)
	lines := make([]apiUsageLine, 0, len(viewRows))
	for _, v := range viewRows {
		lines = append(lines, apiUsageLine{
			IngredientName: v.IngredientName,
			Unit:           v.Unit,
			Planned:        v.Planned,
			Actual:         v.Actual,
			Variance:       v.Variance,
			VariancePct:    v.VariancePct,
			VarianceValue:  v.VarianceValue,
			Status:         v.Status,
			HasPrice:       v.HasPrice,
		})
	}

	apiWriteJSON(w, http.StatusOK, apiUsageResponse{
		Date:          production.Date,
		Label:         production.Label,
		OrderCount:    production.OrderCount,
		TotalPortions: production.TotalPortions,
		Lines:         lines,
		Summary: apiUsageSummary{
			OverCount:          summaryView.OverCount,
			UnderCount:         summaryView.UnderCount,
			UnrecordedCount:    summaryView.UnrecordedCount,
			TotalVarianceValue: summaryView.TotalVarianceValue,
			HasValue:           summaryView.HasValue,
			PriceIncomplete:    summaryView.PriceIncomplete,
		},
	})
}
