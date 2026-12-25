// Package http builds the gin router and wires the middleware chain.
package http

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

type Deps struct {
	Config config.Config

	Auth      usecase.AuthUsecase
	Store     usecase.StoreUsecase
	User      usecase.UserUsecase
	Catalogue usecase.CatalogueUsecase
	Product   usecase.ProductUsecase
	Stock     usecase.StockUsecase
	Txn       usecase.TxnUsecase
	Settings  usecase.SettingsUsecase
	License   usecase.LicenseUsecase
	Report    usecase.ReportUsecase
	Admin     usecase.AdminUsecase // cross-tenant; never scope from caller's store
	Idem      *usecase.IdempotencyGuard

	Member MemberLookup

	Health      *handler.HealthHandler
	Metrics     *handler.MetricsHandler
	Media       *handler.MediaHandler
	Images      *handler.ImageHandler
	MetricsR    *httpx.Metrics
	OpenAPISpec []byte
}

type MemberLookup interface {
	ActiveMembership(ctx context.Context, storeID, userID uuid.UUID) (domain.Role, error)
}

// New builds the router with §11.2 middleware order.
func New(d Deps) *gin.Engine {
	if !d.Config.IsProduction() {
		gin.SetMode(gin.DebugMode)
	}
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true

	const maxBody = 1 << 20 // uploads use per-route limits (§8.3)

	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	// Accepts snake_case alongside camelCase (§8). Runs before handler binding.
	r.Use(NormaliseRequestBody(12))

	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		// Log the panic with stack here; never echo it to the client.
		logger.From(c.Request.Context()).Error("panic",
			slog.Any("panic", recovered),
			slog.String("stack", string(debug.Stack())))
		httpx.Fail(c, domain.ErrInternal)
	}))
	r.Use(middleware.CORS(d.Config.CORS.AllowedOrigins))
	r.Use(httpx.MetricsMiddleware(d.MetricsR))

	loginLimiter := httpx.NewRateLimiter(d.Config.Auth.LoginRateLimit, d.Config.Auth.LoginRateWindow)
	userLimiter := httpx.NewRateLimiter(d.Config.Auth.CheckoutRateLimit, d.Config.Auth.RateWindow)

	hs := &handlerSet{
		auth:      handler.NewAuthHandler(d.Auth, d.Idem),
		store:     handler.NewStoreHandler(d.Store),
		user:      handler.NewUserHandler(d.User, d.Config.Limits.MaxPerPage),
		catalogue: handler.NewCatalogueHandler(d.Catalogue, d.Config.Limits.MaxPerPage),
		product: handler.NewProductHandler(
			d.Product, d.Stock, d.Idem, d.Config.Limits.MaxExcelBytes, d.Config.Limits.MaxPerPage,
		),
		txn:      handler.NewTxnHandler(d.Txn, d.Idem),
		settings: handler.NewSettingsHandler(d.Settings),
		license:  handler.NewLicenseHandler(d.License),
		admin:    handler.NewAdminHandler(d.Admin, d.Idem, d.Config.Limits.MaxPerPage),
		report:   handler.NewReportHandler(d.Report, d.Config.Limits.MaxPerPage),
	}

	auth := middleware.Authenticator(d.Auth)
	requireStore := middleware.StoreResolver(d.Member)
	adminOnly := middleware.RequireRole(domain.RoleAdmin)
	ownerOnly := middleware.RequireRole(domain.RoleOwner)
	kasirOrAbove := middleware.RequireRole(domain.RoleKasir) // §9.5

	// operational (unprefixed for probes/orchestrators)
	registerOps := func(group *gin.RouterGroup) {
		group.GET("/healthz", d.Health.Liveness)
		group.GET("/readyz", d.Health.Readiness)
		group.GET("/metrics", d.Metrics.Get)
	}
	registerOps(r.Group(""))
	if d.Config.Server.DualHealthRoutes {
		registerOps(r.Group(d.Config.Server.BasePath))
	}
	r.GET("/", d.Health.Root)
	if spec := d.OpenAPISpec; len(spec) > 0 {
		r.GET("/openapi.yaml", func(c *gin.Context) {
			c.Data(http.StatusOK, "application/yaml; charset=utf-8", spec)
		})
	}
	if d.Media != nil {
		r.GET("/media/*path", d.Media.Get)
	}

	// Public updater endpoints: verified by artefact signature, not auth.
	if dir := d.Config.Updates.Dir; dir != "" {
		serveFromRoot := func(c *gin.Context, rootDir, name string) {
			root, err := os.OpenRoot(rootDir)
			if err != nil {
				httpx.Fail(c, domain.ErrNotFound)
				return
			}
			defer func() { _ = root.Close() }()
			f, err := root.Open(name)
			if err != nil {
				httpx.Fail(c, domain.ErrNotFound)
				return
			}
			defer func() { _ = f.Close() }()
			info, err := f.Stat()
			if err != nil || info.IsDir() {
				httpx.Fail(c, domain.ErrNotFound)
				return
			}
			http.ServeContent(c.Writer, c.Request, name, info.ModTime(), f)
		}

		manifest := func(c *gin.Context) {
			c.Header("Content-Type", "application/json")
			c.Header("Cache-Control", "no-store")
			serveFromRoot(c, dir, "latest.json")
		}

		artefact := func(c *gin.Context) {
			name := c.Param("name")
			if !validUpdateName(name) {
				httpx.Fail(c, domain.ErrNotFound)
				return
			}
			c.Header("Content-Type", "application/octet-stream")
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
			serveFromRoot(c, filepath.Join(dir, "files"), name)
		}

		// HEAD required for `curl -I` health checks.
		r.GET("/updates/latest.json", manifest)
		r.HEAD("/updates/latest.json", manifest)
		r.GET("/updates/files/:name", artefact)
		r.HEAD("/updates/files/:name", artefact)
	}

	v1 := r.Group(d.Config.Server.BasePath)

	// auth (§9.1: IP rate limit on login/register)
	authGroup := v1.Group("/auth")
	authGroup.POST("/register", maxBodyMiddleware(maxBody),
		middleware.RateLimit(loginLimiter, middleware.IPKey), hs.auth.Register)
	authGroup.POST("/login", maxBodyMiddleware(maxBody),
		middleware.RateLimit(loginLimiter, middleware.IPKey), hs.auth.Login)
	authGroup.POST("/refresh", maxBodyMiddleware(maxBody), hs.auth.Refresh)
	authGroup.POST("/forgot-password", maxBodyMiddleware(maxBody), hs.auth.ForgotPassword)
	authGroup.POST("/reset-password", maxBodyMiddleware(maxBody), hs.auth.ResetPassword)

	authed := v1.Group("", auth, middleware.RateLimit(userLimiter, middleware.UserKey))
	authed.POST("/auth/logout", maxBodyMiddleware(maxBody), hs.auth.Logout)
	authed.POST("/auth/change-password", maxBodyMiddleware(maxBody), hs.auth.ChangePassword)
	authed.GET("/auth/me", hs.auth.Me)

	if d.Config.Auth.DevResetTokenLogging && !d.Config.IsProduction() {
		v1.POST("/dev/reset-link", maxBodyMiddleware(maxBody), hs.auth.IssueResetLink)
	}

	// stores
	stores := v1.Group("/stores", auth)
	stores.GET("", hs.store.List)
	stores.GET("/:id", requireStore, hs.store.Get)
	stores.PATCH("/:id", requireStore, adminOnly, maxBodyMiddleware(maxBody), hs.store.Update)
	stores.POST("/:id/invoice-format/preview", requireStore, adminOnly,
		maxBodyMiddleware(maxBody), hs.store.PreviewInvoiceFormat)

	// Super-admin check lives in the usecase.
	v1.POST("/stores", auth, maxBodyMiddleware(maxBody), hs.store.Create)

	// users
	users := v1.Group("/users", auth, requireStore)
	users.GET("", adminOnly, hs.user.List)
	users.POST("", adminOnly, maxBodyMiddleware(maxBody), hs.user.Create)
	users.GET("/:id", hs.user.Get)
	users.PATCH("/:id", maxBodyMiddleware(maxBody), hs.user.Update)
	users.DELETE("/:id", adminOnly, hs.user.Delete)
	users.POST("/:id/reset-password", adminOnly, maxBodyMiddleware(maxBody), hs.user.ResetPassword)
	users.POST("/:id/memberships", adminOnly, maxBodyMiddleware(maxBody), hs.user.AddMembership)
	users.PATCH("/:id/memberships/:storeId", adminOnly, maxBodyMiddleware(maxBody), hs.user.UpdateMembership)
	users.DELETE("/:id/memberships/:storeId", adminOnly, hs.user.RemoveMembership)

	// categories & units (§9.4)
	catalogue := v1.Group("", auth, requireStore)
	catalogue.GET("/categories", hs.catalogue.ListCategories)
	catalogue.POST("/categories", adminOnly, maxBodyMiddleware(maxBody), hs.catalogue.CreateCategory)
	catalogue.PATCH("/categories/:id", adminOnly, maxBodyMiddleware(maxBody), hs.catalogue.UpdateCategory)
	catalogue.DELETE("/categories/:id", adminOnly, hs.catalogue.DeleteCategory)

	catalogue.GET("/units", hs.catalogue.ListUnits)
	catalogue.POST("/units", adminOnly, maxBodyMiddleware(maxBody), hs.catalogue.CreateUnit)
	catalogue.PATCH("/units/:id", adminOnly, maxBodyMiddleware(maxBody), hs.catalogue.UpdateUnit)
	catalogue.DELETE("/units/:id", adminOnly, hs.catalogue.DeleteUnit)

	catalogue.GET("/expense-categories", hs.catalogue.ListExpenseCategories)

	// products: static routes must precede /:id
	products := v1.Group("/products", auth, requireStore)
	products.GET("", hs.product.List)
	products.POST("", kasirOrAbove, maxBodyMiddleware(maxBody), hs.product.Create)
	products.GET("/lookup", hs.product.LookupGlobal)
	products.GET("/low-stock", hs.product.LowStock)

	products.GET("/export", hs.product.Export)
	products.GET("/import-template", hs.product.ImportTemplate)
	products.POST("/import", adminOnly, hs.product.Import)
	products.GET("/:id", hs.product.Get)
	products.PATCH("/:id", kasirOrAbove, maxBodyMiddleware(maxBody), hs.product.Update)
	products.DELETE("/:id", adminOnly, hs.product.Delete)
	products.POST("/:id/stock-adjust", kasirOrAbove, maxBodyMiddleware(maxBody), hs.product.StockAdjust)
	products.GET("/:id/movements", hs.product.Movements)
	if d.Images != nil {
		products.POST("/:id/image", maxBodyMiddleware(d.Config.Limits.MaxImageBytes+(64<<10)), d.Images.Upload)
	}

	// transactions (§9.7): static routes must precede /:id
	txns := v1.Group("/transactions", auth, requireStore)
	txns.POST("/checkout", kasirOrAbove, maxBodyMiddleware(maxBody), hs.txn.Checkout)
	txns.GET("", hs.txn.List)
	txns.GET("/export", adminOnly, hs.txn.Export)
	txns.GET("/:id", hs.txn.Get)
	txns.POST("/:id/void", maxBodyMiddleware(maxBody), hs.txn.Void)
	txns.POST("/:id/refund", adminOnly, maxBodyMiddleware(maxBody), hs.txn.Refund)
	txns.GET("/:id/receipt", hs.txn.Receipt)

	// settings (§9.9)
	settings := v1.Group("/settings", auth, requireStore)
	settings.GET("", hs.settings.Get)
	settings.PATCH("", adminOnly, maxBodyMiddleware(maxBody), hs.settings.Update)

	// license: never blocks sales when expired
	license := v1.Group("/license", auth, requireStore)
	license.GET("/status", hs.license.Status)
	// /activate has no payment check (super-admin only); owners use /redeem.
	license.POST("/activate", middleware.RequireSuperAdmin(), maxBodyMiddleware(maxBody), hs.license.Activate)
	license.POST("/redeem", ownerOnly, maxBodyMiddleware(maxBody), hs.license.Redeem)
	license.POST("/revoke", ownerOnly, hs.license.Revoke)

	// Super-admin check lives in the usecase.
	v1.POST("/license/keys", auth, maxBodyMiddleware(maxBody), hs.license.CreateKey)

	// reports (§9.10)
	reports := v1.Group("/reports", auth, requireStore)
	reports.GET("/dashboard", hs.report.Dashboard)
	reports.GET("/sales-trend", hs.report.SalesTrend)
	reports.GET("/profit", hs.report.Profit)
	reports.GET("/payment-breakdown", hs.report.PaymentBreakdown)
	reports.GET("/expense-breakdown", hs.report.ExpenseBreakdown)
	reports.GET("/top-products", hs.report.TopProducts)
	reports.GET("/cashier-performance", adminOnly, hs.report.CashierPerformance)
	reports.GET("/inventory-value", hs.report.InventoryValue)
	reports.GET("/inventory-alerts", hs.report.InventoryAlerts)
	reports.GET("/device-performance", adminOnly, hs.report.DevicePerformance)
	reports.GET("/multi-store/dashboard", hs.report.MultiStoreDashboard)
	reports.GET("/multi-store/sales-trend", hs.report.MultiStoreTrend)

	// super admin (BR-002+): cross-tenant, deliberately outside requireStore
	superAdmin := middleware.RequireSuperAdmin()
	adminGroup := v1.Group("/admin", auth, superAdmin)
	adminGroup.GET("/stores", hs.admin.ListTenants)
	adminGroup.POST("/stores", maxBodyMiddleware(maxBody), hs.admin.ProvisionTenant)
	adminGroup.GET("/stores/:storeId", hs.admin.GetTenant)
	adminGroup.PATCH("/stores/:storeId", maxBodyMiddleware(maxBody), hs.admin.UpdateTenant)
	adminGroup.GET("/stores/:storeId/license", hs.admin.TenantLicense)
	adminGroup.PUT("/stores/:storeId/license", maxBodyMiddleware(maxBody), hs.admin.SetTenantLicense)
	adminGroup.POST("/stores/:storeId/license/revoke", maxBodyMiddleware(maxBody), hs.admin.RevokeTenantLicense)
	adminGroup.GET("/stores/:storeId/devices", hs.admin.TenantDevices)
	adminGroup.POST("/stores/:storeId/devices/:deviceId/release-seat",
		maxBodyMiddleware(maxBody), hs.admin.ReleaseSeat)
	adminGroup.GET("/stores/:storeId/audit", hs.admin.ListAudit)
	adminGroup.GET("/license-keys", hs.admin.ListLicenseKeys)

	r.NoRoute(func(c *gin.Context) {
		httpx.Fail(c, domain.ErrNotFound)
	})
	r.NoMethod(func(c *gin.Context) {
		httpx.Fail(c, domain.ErrNotFound)
	})
	return r
}

type handlerSet struct {
	auth      *handler.AuthHandler
	store     *handler.StoreHandler
	user      *handler.UserHandler
	catalogue *handler.CatalogueHandler
	product   *handler.ProductHandler
	txn       *handler.TxnHandler
	settings  *handler.SettingsHandler
	license   *handler.LicenseHandler
	admin     *handler.AdminHandler
	report    *handler.ReportHandler
}

// validUpdateName restricts /updates/files/:name to a flat filename (no path traversal).
func validUpdateName(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 255 {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

func maxBodyMiddleware(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

// NormaliseRequestBody rewrites snake_case JSON keys to camelCase (§8) up to maxDepth.
func NormaliseRequestBody(maxDepth int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil || c.Request.Method == http.MethodGet ||
			c.Request.Method == http.MethodDelete || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		ct := c.GetHeader("Content-Type")
		if !strings.HasPrefix(ct, "application/json") {
			c.Next()
			return
		}
		// Bound before ReadAll because per-route maxBodyMiddleware runs after this global middleware.
		const maxJSONBytes = 1 << 20
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBytes)
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok || strings.Contains(err.Error(), "http: request body too large") {
				httpx.Fail(c, domain.ErrPayloadTooLarge)
				return
			}
			httpx.Fail(c, domain.ErrValidation)
			return
		}
		_ = c.Request.Body.Close()
		if len(bytes.TrimSpace(raw)) == 0 {
			c.Request.Body = io.NopCloser(bytes.NewReader(nil))
			c.Next()
			return
		}
		var generic any
		if err := json.Unmarshal(raw, &generic); err != nil {
			// Hand the original bytes back so ShouldBindJSON produces the usual
			// validation error rather than a confusing synthetic one.
			c.Request.Body = io.NopCloser(bytes.NewReader(raw))
			c.Next()
			return
		}
		normalised := normaliseKeys(generic, 0, maxDepth)
		out, err := json.Marshal(normalised)
		if err != nil {
			httpx.Fail(c, domain.ErrValidation)
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(out))
		c.Request.ContentLength = int64(len(out))
		c.Next()
	}
}

func normaliseKeys(v any, depth, maxDepth int) any {
	if depth >= maxDepth {
		return v
	}
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[snakeToCamel(k)] = normaliseKeys(val, depth+1, maxDepth)
		}
		return out
	case []any:
		for i := range t {
			t[i] = normaliseKeys(t[i], depth+1, maxDepth)
		}
		return t
	default:
		return v
	}
}

func snakeToCamel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	var b strings.Builder
	first := true
	for p := range strings.SplitSeq(s, "_") {
		if first {
			b.WriteString(strings.ToLower(p))
			first = false
			continue
		}
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

// Server starts the HTTP listener with graceful shutdown (§11.4).
func Server(ctx context.Context, addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func LocalSpecFile(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
