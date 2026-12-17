package router

import (
	"net/http"

	"golang-web/internal/auth"
	"golang-web/internal/handler"
	"golang-web/internal/middleware"

	"github.com/go-chi/chi/v5"
)

type RouteConfig struct {
	App                  chi.Router
	PageHandler          *handler.PageHandler
	AuthHandler          *handler.AuthHandler
	IngredientHandler    *handler.IngredientHandler
	RecipeHandler        *handler.RecipeHandler
	OrderHandler         *handler.OrderHandler
	ProductionHandler    *handler.ProductionHandler
	StockHandler         *handler.StockHandler
	CogsHandler          *handler.CogsHandler
	UsageReportHandler   *handler.UsageReportHandler
	UserHandler          *handler.UserHandler
	APIStockHandler      *handler.APIStockHandler
	APIOrderHandler      *handler.APIOrderHandler
	APIProductionHandler *handler.APIProductionHandler
	APICogsHandler       *handler.APICogsHandler
	APICogsDetailHandler *handler.APICogsDetailHandler
	APIUsageHandler      *handler.APIUsageHandler
	AuthMiddleware       *middleware.AuthMiddleware
}

func (c *RouteConfig) Setup() {
	fs := http.FileServer(http.Dir("web/static"))
	c.App.Handle("/web/static/*", http.StripPrefix("/web/static/", fs))

	c.App.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	c.SetupAuthRoutes()
	c.SetupAPIRoutes()
	c.SetupGuestRoutes()
}

func (c *RouteConfig) SetupGuestRoutes() {
	c.App.Get("/auth/login", c.AuthHandler.LoginForm)
	c.App.Post("/auth/login", c.AuthHandler.Login)
	c.App.Post("/auth/logout", c.AuthHandler.Logout)
}

func (c *RouteConfig) SetupAuthRoutes() {
	c.App.Group(func(r chi.Router) {
		r.Use(c.AuthMiddleware.Authenticate)

		r.Get("/", c.PageHandler.HomePage)

		// Ingredient
		r.Route("/ingredients", func(r chi.Router) {
			r.Get("/", c.IngredientHandler.GetAllIngredient)
			r.Post("/", c.IngredientHandler.CreateIngredient)
			r.Get("/create", c.IngredientHandler.CreateIngredientForm)
			r.Get("/{id}/edit", c.IngredientHandler.EditIngredientForm)
			r.Post("/{id}/edit", c.IngredientHandler.EditIngredient)
			r.Post("/{id}/delete", c.IngredientHandler.DeleteIngredient)
			r.Get("/{id}/prices", c.IngredientHandler.IngredientPricePage)
			r.Post("/{id}/prices", c.IngredientHandler.AddIngredientPrice)
		})

		// Recipe
		r.Route("/recipes", func(r chi.Router) {
			r.Get("/", c.RecipeHandler.Search)
			r.Post("/", c.RecipeHandler.CreateRecipe)
			r.Get("/create", c.RecipeHandler.CreateRecipeForm)
			r.Post("/{id}/delete", c.RecipeHandler.DeleteRecipe)
			r.Get("/{id}/edit", c.RecipeHandler.EditRecipeForm)
			r.Post("/{id}/edit", c.RecipeHandler.EditRecipe)
			r.Get("/{id}", c.RecipeHandler.GetRecipeDetail)
			r.Post("/{id}/items", c.RecipeHandler.AddRecipeItem)
			r.Post("/{id}/items/{itemID}", c.RecipeHandler.UpdateRecipeItem)
			r.Post("/{id}/items/{itemID}/delete", c.RecipeHandler.DeleteRecipeItem)
		})

		// Order
		r.Route("/orders", func(r chi.Router) {
			r.Get("/", c.OrderHandler.Search)
			r.Get("/new", c.OrderHandler.NewOrderPage)
			r.Post("/", c.OrderHandler.CreateOrder)
			r.Get("/{id}/edit", c.OrderHandler.EditOrderPage)
			r.Post("/{id}/delete", c.OrderHandler.DeleteOrder)
			r.Post("/{id}/items", c.OrderHandler.AddOrderItem)
			r.With(c.AuthMiddleware.Authorize(auth.RoleOwner)).Post("/{id}/items/{menuID}/delete", c.OrderHandler.DeleteOrderItem)
			r.Post("/{id}/items/{menuID}", c.OrderHandler.UpdateOrderItem)
			r.Get("/{id}", c.OrderHandler.GetOrderDetail)
			r.Post("/{id}", c.OrderHandler.UpdateOrder)
		})

		// HPP production and report
		r.Get("/production", c.ProductionHandler.Index)
		r.Get("/production/{date}", c.ProductionHandler.Show)
		r.Group(func(r chi.Router) {
			r.Use(c.AuthMiddleware.Authorize(auth.RoleOwner))

			r.Get("/cogs", c.CogsHandler.Index)
			r.Get("/cogs/{menuID}", c.CogsHandler.Show)
			r.Get("/reports/usage", c.UsageReportHandler.Index)
			r.Get("/reports/usage/{date}", c.UsageReportHandler.Show)
		})

		// User
		r.Group(func(r chi.Router) {
			r.Use(c.AuthMiddleware.Authorize(auth.RoleOwner))

			r.Route("/users", func(r chi.Router) {
				r.Get("/", c.UserHandler.GetAllUsers)
				r.Post("/", c.UserHandler.CreateUser)
				r.Get("/create", c.UserHandler.CreateUserForm)
				r.Get("/{id}/edit", c.UserHandler.EditUserForm)
				r.Post("/{id}/edit", c.UserHandler.EditUser)
				r.Get("/{id}/password", c.UserHandler.ChangePasswordForm)
				r.Post("/{id}/password", c.UserHandler.ChangePassword)
				r.Post("/{id}/delete", c.UserHandler.DeleteUser)
			})
		})

		// Stock
		r.Route("/stock", func(r chi.Router) {
			r.Get("/", c.StockHandler.Index)
			r.Get("/movements", c.StockHandler.Movements)
			r.Get("/purchases/new", c.StockHandler.NewPurchasePage)
			r.Post("/purchases", c.StockHandler.CreatePurchase)
			r.Get("/usages/new", c.StockHandler.NewUsagePage)
			r.Post("/usages", c.StockHandler.CreateUsage)
			r.Get("/adjustments/new", c.StockHandler.NewAdjustmentPage)
			r.Post("/adjustments", c.StockHandler.CreateAdjustment)
		})
	})
}

func (c *RouteConfig) SetupAPIRoutes() {
	c.App.Route("/api/v1", func(r chi.Router) {
		r.Use(c.AuthMiddleware.AuthenticateAPI)

		r.Get("/stock", c.APIStockHandler.List)
		r.Get("/orders", c.APIOrderHandler.List)
		r.Get("/production/{date}", c.APIProductionHandler.Show)

		r.Group(func(r chi.Router) {
			r.Use(c.AuthMiddleware.AuthorizeAPI(auth.RoleOwner))

			r.Get("/cogs", c.APICogsHandler.List)
			r.Get("/cogs/{menuID}", c.APICogsDetailHandler.Show)
			r.Get("/reports/usage/{date}", c.APIUsageHandler.Show)
		})

		r.NotFound(middleware.APINotFound)
	})
}
