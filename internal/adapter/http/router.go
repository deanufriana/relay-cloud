// Package http builds the gin router and wires the middleware chain.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// Deps are everything the router needs. Explicit wiring, no container (§3.1).
type Deps struct {
	Config config.Config

	Auth  usecase.AuthUsecase
	Store usecase.StoreUsecase
	User  usecase.UserUsecase

	// Phase 2: master data.
	Catalogue usecase.CatalogueUsecase
	Product   usecase.ProductUsecase
	Stock     usecase.StockUsecase
	Txn       usecase.TxnUsecase
	Settings  usecase.SettingsUsecase
	License   usecase.LicenseUsecase
	Report    usecase.ReportUsecase
	// Admin is the Super Admin surface. It is separate from Store/License because it crosses
	// tenant boundaries on purpose, and a route wired to it must never resolve scope from the
	// caller's current store.
	Admin usecase.AdminUsecase
	Idem  *usecase.IdempotencyGuard

	// Member is the narrow membership lookup the tenancy middleware uses.
	Member MemberLookup

	Health   *handler.HealthHandler
	Metrics  *handler.MetricsHandler
	Media    *handler.MediaHandler
	Images   *handler.ImageHandler
	MetricsR *httpx.Metrics

	// OpenAPISpec is served verbatim at /openapi.yaml.
	OpenAPISpec []byte
}

// MemberLookup is implemented by the member repository adapter.
type MemberLookup interface {
	ActiveMembership(ctx context.Context, storeID, userID uuid.UUID) (domain.Role, error)
}

// New builds the engine with the middleware order mandated by §11.2:
//
//	RequestID → Logger → Recovery → CORS → RateLimit → Authenticate → RequireStore →
//	RequireRole → handler
func New(d Deps) *gin.Engine {
	if !d.Config.IsProduction() {
		gin.SetMode(gin.DebugMode)
	}
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true

	// maxBody caps JSON bodies. Uploads use their own per-route limit (§8.3).
	const maxBody = 1 << 20

	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	// snake_case request keys are accepted alongside camelCase (§8). This must sit AFTER the
	// recovery middleware so a malformed body cannot escape it, and BEFORE any handler binds.
	r.Use(NormalizeRequestBody(12))

	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		// The panic value is deliberately not echoed to the client; it goes to the log
		// with the requestId that the error body carries. It MUST be logged: without it a
		// panic is indistinguishable from any other 500, and the stack is the only evidence.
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
	// Spending money on a licence is narrower than running the shop. An admin runs a store
	// day to day; the owner decides what the business pays for.
	ownerOnly := middleware.RequireRole(domain.RoleOwner)
	// §9.5 product creation, update and stock adjustment are open to kasir and above.
	kasirOrAbove := middleware.RequireRole(domain.RoleKasir)

	// ------------------------------------------------------------ operational --
	// Served at the root as well as under the versioned prefix, because orchestrators
	// and container probes expect unprefixed paths.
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

	// ------------------------------------------------------------- updater --
	// Public by design: the desktop updater runs in the native process and has no API
	// token. Signature verification of the artefact, not authentication, is the trust
	// boundary. Registered outside v1 and before Authenticate/RateLimit, like /media.
	//
	// The manifest is no-store because it is the release commit point: a cached copy would
	// keep a whole fleet pinned to an old version. Artefacts are versioned in their
	// filenames, so they are immutable and may be cached forever.
	if dir := d.Config.Updates.Dir; dir != "" {
		manifest := func(c *gin.Context) {
			// Set the type explicitly: ServeFile otherwise consults the host's mime.types,
			// which differs between the dev machine and the distroless image.
			c.Header("Content-Type", "application/json")
			c.Header("Cache-Control", "no-store")
			c.File(filepath.Join(dir, "latest.json"))
		}

		// One flat file per release, named <app>_<version>_<arch>.<ext>. No subdirectories:
		// the name check rejects separators, so it cannot escape the files directory.
		artefact := func(c *gin.Context) {
			name := c.Param("name")
			if !validUpdateName(name) {
				httpx.Fail(c, domain.ErrNotFound)
				return
			}
			// An updater downloads bytes, never renders them. Pinning octet-stream also
			// keeps the answer identical on macOS (x-msdownload), Linux and distroless.
			c.Header("Content-Type", "application/octet-stream")
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
			c.File(filepath.Join(dir, "files", name))
		}

		// HEAD as well as GET: `curl -I` is the documented health check, and a HEAD that
		// fell through to NoRoute would report a healthy release as missing.
		r.GET("/updates/latest.json", manifest)
		r.HEAD("/updates/latest.json", manifest)
		r.GET("/updates/files/:name", artefact)
		r.HEAD("/updates/files/:name", artefact)
	}

	v1 := r.Group(d.Config.Server.BasePath)

	// ------------------------------------------------------------------ auth --
	// Unauthenticated, and login is the one place with an IP limit (§9.1).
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

	// ---------------------------------------------------- development helpers --
	if d.Config.Auth.DevResetTokenLogging && !d.Config.IsProduction() {
		// v1 ships no mail transport, so without this the reset flow cannot be completed
		// locally. Never registered in production.
		v1.POST("/dev/reset-link", maxBodyMiddleware(maxBody), hs.auth.IssueResetLink)
	}

	// --------------------------------------------------------------- stores --
	stores := v1.Group("/stores", auth)
	stores.GET("", hs.store.List)
	stores.GET("/:id", requireStore, hs.store.Get)
	stores.PATCH("/:id", requireStore, adminOnly, maxBodyMiddleware(maxBody), hs.store.Update)
	stores.POST("/:id/invoice-format/preview", requireStore, adminOnly,
		maxBodyMiddleware(maxBody), hs.store.PreviewInvoiceFormat)

	// POST /stores is super-admin only. There is no group middleware for that: the check
	// reads users.is_super_admin through the actor, which the usecase performs, and
	// duplicating it here would be a second source of truth.
	v1.POST("/stores", auth, maxBodyMiddleware(maxBody), hs.store.Create)

	// ---------------------------------------------------------------- users --
	users := v1.Group("/users", auth, requireStore)
	users.GET("", adminOnly, hs.user.List)
	// These MUST reach UserHandler, not StoreHandler. Sharing a handler looks like harmless
	// reuse until a user has no store name to send, which then fails a required-field check.
	users.POST("", adminOnly, maxBodyMiddleware(maxBody), hs.user.Create)
	users.GET("/:id", hs.user.Get)
	users.PATCH("/:id", maxBodyMiddleware(maxBody), hs.user.Update)
	users.DELETE("/:id", adminOnly, hs.user.Delete)
	// The admin reset takes {newPassword} alone; the self-service handler on
	// /auth/reset-password also demands a reset token this route cannot have, so pointing
	// there made every admin reset answer 400 on a missing "token" field.
	users.POST("/:id/reset-password", adminOnly, maxBodyMiddleware(maxBody), hs.user.ResetPassword)
	users.POST("/:id/memberships", adminOnly, maxBodyMiddleware(maxBody), hs.user.AddMembership)
	users.PATCH("/:id/memberships/:storeId", adminOnly, maxBodyMiddleware(maxBody), hs.user.UpdateMembership)
	users.DELETE("/:id/memberships/:storeId", adminOnly, hs.user.RemoveMembership)

	// ------------------------------------------------- categories & units --
	// Reads are open to every role; writes are admin (§9.4). Static segments are registered
	// before the :id wildcard so they win the match.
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

	// ------------------------------------------------------------ products --
	// Registration order matters: the static paths must be declared before /products/:id,
	// otherwise a request for /products/export is matched as a product id.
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

	// -------------------------------------------------------- transactions --
	// §9.7. checkout is declared before /transactions/:id so "checkout" is never parsed as
	// a transaction id.
	txns := v1.Group("/transactions", auth, requireStore)
	txns.POST("/checkout", kasirOrAbove, maxBodyMiddleware(maxBody), hs.txn.Checkout)
	txns.GET("", hs.txn.List)
	// "export" must be declared before "/:id" or gin parses it as a uuid.
	txns.GET("/export", adminOnly, hs.txn.Export)
	txns.GET("/:id", hs.txn.Get)
	txns.POST("/:id/void", maxBodyMiddleware(maxBody), hs.txn.Void)
	txns.POST("/:id/refund", adminOnly, maxBodyMiddleware(maxBody), hs.txn.Refund)
	txns.GET("/:id/receipt", hs.txn.Receipt)

	// -------------------------------------------------------------- settings --
	// GET is open to any member because the till needs the tax rate and the printer needs the
	// paper size; PATCH is owner/admin because these are business decisions (§9.9).
	settings := v1.Group("/settings", auth, requireStore)
	settings.GET("", hs.settings.Get)
	settings.PATCH("", adminOnly, maxBodyMiddleware(maxBody), hs.settings.Update)

	// --------------------------------------------------------------- license --
	// GET is open to any member: a till has to know whether management features are open
	// before a manager walks over, and the answer reveals nothing a member cannot already
	// read. Activating is owner-only, buying a licence is not an admin's decision.
	//
	// Note what this group does NOT do: it never blocks a sale. An expired licence closes
	// management features and the register keeps working, because a till that stops taking
	// money costs a shop a customer and earns nothing back.
	license := v1.Group("/license", auth, requireStore)
	license.GET("/status", hs.license.Status)
	// Activate has no payment check, so it is super-admin only; owners upgrade via /redeem.
	license.POST("/activate", middleware.RequireSuperAdmin(), maxBodyMiddleware(maxBody), hs.license.Activate)
	license.POST("/redeem", ownerOnly, maxBodyMiddleware(maxBody), hs.license.Redeem)
	license.POST("/revoke", ownerOnly, hs.license.Revoke)

	// Minting keys is the vendor's, not a store's, so it sits outside the store-scoped group. The
	// super-admin check lives in the usecase, the same shape POST /stores uses.
	v1.POST("/license/keys", auth, maxBodyMiddleware(maxBody), hs.license.CreateKey)

	// ---------------------------------------------------------- reports (§9.10) --
	//
	// Store-scoped like everything else: the tenant is the caller's current store, and every
	// report reads through it. cashier-performance and device-performance rank people and tills
	// by money taken, so they are owner-and-above; the rest is open to every role, because a
	// cashier asking "how much did I sell today" is a legitimate question.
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

	// ------------------------------------------------- super admin (BR-002+) --
	//
	// Deliberately NOT under requireStore: these routes cross tenant boundaries by design, and
	// a caller has no "current store" that would mean anything here. Authorization is
	// RequireSuperAdmin, which reads the token claim rather than a store membership.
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

// handlerSet avoids constructing handlers on every route registration.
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

// validUpdateName scopes /updates/files/:name to one flat filename. Anything containing a
// path separator (or Windows' backslash) would let the request name a file outside the
// published directory, so those are refused before any filesystem call.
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

// NormalizeRequestBody rewrites snake_case JSON keys to lowerCamelCase so a client may
// send either form (§8). It runs only on requests with a JSON body and never touches
// values, so a product name containing "user_id" is unaffected.
//
// maxDepth is how many levels of nesting are rewritten. A body nested deeper than that is
// passed through unnormalised rather than recursed into: the API's own payloads are one or
// two levels deep, and an unbounded walk is a stack-overflow vector on hostile input.
func NormalizeRequestBody(maxDepth int) gin.HandlerFunc {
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
		// Bound the read before buffering: per-route maxBodyMiddleware runs after this global
		// middleware, so an uncapped ReadAll lets an unauthenticated caller exhaust memory.
		const maxJSONBytes = 1 << 20
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBytes)
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if strings.Contains(err.Error(), "http: request body too large") || errors.As(err, &maxErr) {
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
		normalised := normalizeKeys(generic, 0, maxDepth)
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

func normalizeKeys(v any, depth, maxDepth int) any {
	if depth >= maxDepth {
		return v
	}
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[snakeToCamel(k)] = normalizeKeys(val, depth+1, maxDepth)
		}
		return out
	case []any:
		for i := range t {
			t[i] = normalizeKeys(t[i], depth+1, maxDepth)
		}
		return t
	default:
		return v
	}
}

// snakeToCamel converts sell_price to sellPrice, leaving already-camelCase keys alone.
func snakeToCamel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	parts := strings.Split(s, "_")
	var b strings.Builder
	b.WriteString(strings.ToLower(parts[0]))
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

// Server starts the HTTP listener with a graceful 30s drain (§11.4).
func Server(ctx context.Context, addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// LocalSpecFile loads api/openapi.yaml for serving. A missing file is not fatal: the API
// still runs, it just cannot serve its own contract.
func LocalSpecFile(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
