package handler

import (
	"math/big"
	"net/http"
	"time"

	"golang-web/internal/model"
	"golang-web/internal/service"
	"golang-web/internal/timeutil"
	"golang-web/internal/view"
	"golang-web/web"
)

type PageHandler struct {
	Renderer          *web.Renderer
	IngredientService *service.IngredientService
	RecipeService     *service.RecipesService
	OrderService      *service.OrdersService
	ProductionService *service.ProductionService
	StockService      *service.StockService
	CogsService       *service.CogsService
}

func NewPageHandler(
	renderer *web.Renderer,
	ingredientService *service.IngredientService,
	recipeService *service.RecipesService,
	orderService *service.OrdersService,
	productionService *service.ProductionService,
	stockService *service.StockService,
	cogsService *service.CogsService,
) *PageHandler {
	return &PageHandler{
		Renderer:          renderer,
		IngredientService: ingredientService,
		RecipeService:     recipeService,
		OrderService:      orderService,
		ProductionService: productionService,
		StockService:      stockService,
		CogsService:       cogsService,
	}
}

func (h *PageHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	today := timeutil.Today(now)

	ingredients, err := h.IngredientService.GetAllIngredients(ctx)
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	recipes, err := h.RecipeService.Search(ctx, &model.SearchRecipeRequest{})
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	orders, _, err := h.OrderService.Search(ctx, &model.SearchOrderRequest{}, now)
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	upcomingDates, err := h.ProductionService.ListUpcoming(ctx, now)
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	stocks, negativeStockCount, err := h.StockService.ListStocks(ctx, model.SearchStockRequest{})
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	cogsMenus, err := h.CogsService.ListMenuCogs(ctx, now)
	if err != nil {
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	menuCount := 0
	for _, rec := range recipes {
		if rec.Type == "MENU" {
			menuCount++
		}
	}

	activeOrderCount, lockedOrderCount := 0, 0
	for _, o := range orders {
		if !o.EventDate.Before(today) {
			activeOrderCount++
			if o.Locked {
				lockedOrderCount++
			}
		}
	}

	upcomingPortions := 0
	for _, d := range upcomingDates {
		upcomingPortions += d.TotalPortions
	}

	zeroOrNegativeCount := negativeStockCount
	for _, st := range stocks {
		if qty, ok := new(big.Rat).SetString(st.StockQty); ok && qty.Sign() == 0 {
			zeroOrNegativeCount++
		}
	}

	cogsCompleteCount, cogsIncompleteCount := 0, 0
	for _, c := range cogsMenus {
		switch c.Status {
		case "complete":
			cogsCompleteCount++
		case "incomplete":
			cogsIncompleteCount++
		}
	}

	data := map[string]any{
		"title":  "Ringkasan Operasional",
		"active": "home",
		"today":  timeutil.FormatDateID(today),
		"stats": map[string]any{
			"IngredientCount":     len(ingredients),
			"RecipeCount":         len(recipes),
			"MenuCount":           menuCount,
			"ActiveOrderCount":    activeOrderCount,
			"LockedOrderCount":    lockedOrderCount,
			"UpcomingDateCount":   len(upcomingDates),
			"UpcomingPortions":    upcomingPortions,
			"NegativeStockCount":  negativeStockCount,
			"ZeroOrNegativeCount": zeroOrNegativeCount,
			"CogsCompleteCount":   cogsCompleteCount,
			"CogsIncompleteCount": cogsIncompleteCount,
		},
		"dates": view.ProductionDates(upcomingDates),
	}

	h.Renderer.Render(w, "home/index.html", data)
}
