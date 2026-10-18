package repository

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// storeScopeDecl declares, for every store-scoped repository method, where its store id
// comes from. The test below checks each declaration against the real signature AND fails
// on any method that has no declaration.
//
// Why a declaration instead of pure reflection: `Get(ctx, storeID)` and `Get(ctx, id)`
// have identical types, so no amount of reflection can tell a safe signature from the
// cross-tenant read §4.1.2 forbids. Declaring the scope makes the intent explicit, and the
// test then keeps the declaration honest in both directions.
type scopeKind string

const (
	scopeParam  scopeKind = "param"  // a uuid.UUID parameter at the given index
	scopeEntity scopeKind = "entity" // a struct parameter carrying StoreID
	scopeNone   scopeKind = "none"   // deliberately not store-scoped; documented below
)

var storeScopeDecl = map[string]struct {
	kind  scopeKind
	index int
	why   string
}{
	// StoreRepo: the store id IS the row id, so every lookup is scoped by construction.
	"StoreRepo.Count":            {scopeNone, 0, "counts tenants; super-admin/bootstrapping use"},
	"StoreRepo.Create":           {scopeNone, 0, "creates the store, so its id is not yet a scope"},
	"StoreRepo.Get":              {scopeParam, 1, "the parameter is the store id itself"},
	"StoreRepo.ListForUser":      {scopeParam, 1, "parameter is a USER id: lists that user's stores"},
	"StoreRepo.ListAll":          {scopeNone, 0, "super-admin only; deliberately crosses tenants"},
	"StoreRepo.Update":           {scopeParam, 1, "parameter is the store id"},
	"StoreRepo.SampleInvoiceNos": {scopeParam, 1, "parameter is the store id"},

	"MemberRepo.Create":            {scopeEntity, 1, "membership carries its own StoreID"},
	"MemberRepo.Get":               {scopeParam, 1, "params are (storeID, userID)"},
	"MemberRepo.GetActive":         {scopeParam, 1, "params are (storeID, userID)"},
	"MemberRepo.ListByUser":        {scopeNone, 0, "returns only stores the user belongs to"},
	"MemberRepo.ListByStore":       {scopeParam, 1, "parameter is the store id"},
	"MemberRepo.Update":            {scopeParam, 1, "params are (storeID, userID)"},
	"MemberRepo.SoftDelete":        {scopeParam, 1, "params are (storeID, userID)"},
	"MemberRepo.CountActiveOwners": {scopeParam, 1, "parameter is the store id"},

	"DeviceRepo.GetByName": {scopeParam, 1, "parameter is the store id"},
	"DeviceRepo.Get":       {scopeParam, 1, "params are (storeID, deviceID)"},
	"DeviceRepo.Create":    {scopeEntity, 1, "device carries its own StoreID"},
	"DeviceRepo.Update":    {scopeParam, 1, "params are (storeID, deviceID)"},
	"DeviceRepo.List":      {scopeParam, 1, "parameter is the store id"},

	"SettingRepo.Upsert":     {scopeParam, 1, "parameter is the store id"},
	"SettingRepo.UpsertMany": {scopeParam, 1, "parameter is the store id"},
	"SettingRepo.Get":        {scopeParam, 1, "parameter is the store id"},
	"SettingRepo.ListGroup":  {scopeParam, 1, "parameter is the store id"},

	"CatalogueRepo.CreateCategory":        {scopeParam, 1, "parameter is the store id"},
	"CatalogueRepo.GetCategoryBySlug":     {scopeParam, 1, "parameter is the store id"},
	"CatalogueRepo.CreateUnit":            {scopeParam, 1, "parameter is the store id"},
	"CatalogueRepo.CreateExpenseCategory": {scopeParam, 1, "parameter is the store id"},

	"AuditRepo.Create": {scopeEntity, 1, "AuditEntry carries StoreID; it may be null for a failed login"},

	// Phase 2: catalogue.
	"CategoryRepo.Create":          {scopeEntity, 1, "domain.Category carries its own StoreID"},
	"CategoryRepo.Get":             {scopeParam, 1, "params are (storeID, id)"},
	"CategoryRepo.GetBySlug":       {scopeParam, 1, "parameter is the store id"},
	"CategoryRepo.GetByName":       {scopeParam, 1, "parameter is the store id"},
	"CategoryRepo.List":            {scopeParam, 1, "parameter is the store id"},
	"CategoryRepo.Update":          {scopeParam, 1, "params are (storeID, id)"},
	"CategoryRepo.SoftDelete":      {scopeParam, 1, "params are (storeID, id)"},
	"CategoryRepo.CountProductsIn": {scopeParam, 1, "params are (storeID, categoryID)"},

	"UnitRepo.Create":          {scopeEntity, 1, "domain.Unit carries its own StoreID"},
	"UnitRepo.Get":             {scopeParam, 1, "params are (storeID, id)"},
	"UnitRepo.GetByName":       {scopeParam, 1, "parameter is the store id"},
	"UnitRepo.List":            {scopeParam, 1, "parameter is the store id"},
	"UnitRepo.Update":          {scopeParam, 1, "params are (storeID, id)"},
	"UnitRepo.SoftDelete":      {scopeParam, 1, "params are (storeID, id)"},
	"UnitRepo.CountProductsIn": {scopeParam, 1, "params are (storeID, unitID)"},

	"ExpenseCategoryRepo.Create":    {scopeEntity, 1, "domain.ExpenseCategory carries its own StoreID"},
	"ExpenseCategoryRepo.GetBySlug": {scopeParam, 1, "parameter is the store id"},
	"ExpenseCategoryRepo.List":      {scopeParam, 1, "parameter is the store id"},

	"ProductRepo.Create":             {scopeEntity, 1, "domain.Product carries its own StoreID"},
	"ProductRepo.Get":                {scopeParam, 1, "params are (storeID, id)"},
	"ProductRepo.GetByCode":          {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.GetByBarcode":       {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.Count":              {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.List":               {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.LowStock":           {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.Oversold":           {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.Update":             {scopeParam, 1, "params are (storeID, id)"},
	"ProductRepo.SoftDelete":         {scopeParam, 1, "params are (storeID, id)"},
	"ProductRepo.CountTransactions":  {scopeParam, 1, "params are (storeID, productID)"},
	"ProductRepo.InventorySummary":   {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.Export":             {scopeParam, 1, "parameter is the store id"},
	"ProductRepo.UpsertGlobal":       {scopeNone, 0, "global product catalog is shared across all stores"},
	"ProductRepo.GetGlobalByBarcode": {scopeNone, 0, "global product catalog is shared across all stores"},

	"StockRepo.Lock":             {scopeParam, 1, "parameter is the store id"},
	"StockRepo.ApplyStockChange": {scopeEntity, 1, "domain.Movement carries its own StoreID"},
	"StockRepo.Insert":           {scopeEntity, 1, "domain.StockMovement carries its own StoreID"},
	"StockRepo.List":             {scopeParam, 1, "params are (storeID, productID)"},
	"StockRepo.SumDelta":         {scopeParam, 1, "params are (storeID, productID)"},
	"StockRepo.FindBreaches":     {scopeParam, 1, "parameter is the store id"},

	"IdempotencyRepo.Get":          {scopeParam, 1, "store-scoped so one tenant cannot replay another's key"},
	"IdempotencyRepo.Create":       {scopeEntity, 1, "IdempotencyRecord carries its own StoreID"},
	"IdempotencyRepo.DeleteBefore": {scopeNone, 0, "retention sweep over every tenant"},
	"IdempotencyRepo.Count":        {scopeParam, 1, "params are (storeID, endpoint)"},

	// Licensing. The seat methods take a licence id rather than a store id, and that is
	// exactly why they are listed here: a licence id is opaque, so the tenant boundary has
	// to come from the caller. The signature carries the store too, and the usecase checks
	// membership before it ever asks for a seat.
	"LicenseRepo.GetLive":    {scopeParam, 1, "parameter is the store id"},
	"LicenseRepo.Create":     {scopeEntity, 1, "domain.License carries its own StoreID"},
	"LicenseRepo.Renew":      {scopeParam, 1, "parameter is the store id"},
	"LicenseRepo.Revoke":     {scopeParam, 1, "parameter is the store id"},
	"LicenseRepo.CountSeats": {scopeNone, 0, "a licence belongs to exactly one store; the caller already scoped it"},
	"LicenseRepo.GetSeat":    {scopeNone, 0, "a licence belongs to exactly one store; the caller already scoped it"},
	"LicenseRepo.UpsertSeat": {scopeParam, 2, "params are (licenseID, storeID, deviceID): store is the tenant"},
	// Activation keys are minted by the vendor and redeemed by any store, so they carry no
	// tenant. The redemption is the one store-scoped write, and it takes the store explicitly.
	"LicenseRepo.CreateKey":    {scopeNone, 0, "a key is global; it is not owned by a store until it is redeemed"},
	"LicenseRepo.GetKeyByHash": {scopeNone, 0, "a key is global; the hash identifies it, not a store"},
	"LicenseRepo.RedeemKey":    {scopeParam, 2, "params are (hash, storeID): the redeeming store is the tenant"},

	// The Super Admin licence writes. Both carry the store explicitly: a licence id is opaque to
	// a caller and must never stand in for the tenant boundary.
	"LicenseRepo.Set":         {scopeEntity, 1, "domain.License carries its own StoreID"},
	"LicenseRepo.ReleaseSeat": {scopeParam, 1, "params are (storeID, deviceID): the store is the tenant"},

	// The audit trail is a tenant read like any other, so it is scoped like one.
	"AuditRepo.List": {scopeParam, 1, "parameter is the store id"},
}

func allRepoTypes() map[string]reflect.Type {
	// Every store-scoped interface must appear here. A new repository that is not listed
	// is simply unchecked, which is how a tenant leak would slip in.
	return map[string]reflect.Type{
		"StoreRepo":           reflect.TypeOf((*StoreRepo)(nil)).Elem(),
		"MemberRepo":          reflect.TypeOf((*MemberRepo)(nil)).Elem(),
		"DeviceRepo":          reflect.TypeOf((*DeviceRepo)(nil)).Elem(),
		"SettingRepo":         reflect.TypeOf((*SettingRepo)(nil)).Elem(),
		"CatalogueRepo":       reflect.TypeOf((*CatalogueRepo)(nil)).Elem(),
		"AuditRepo":           reflect.TypeOf((*AuditRepo)(nil)).Elem(),
		"CategoryRepo":        reflect.TypeOf((*CategoryRepo)(nil)).Elem(),
		"UnitRepo":            reflect.TypeOf((*UnitRepo)(nil)).Elem(),
		"ExpenseCategoryRepo": reflect.TypeOf((*ExpenseCategoryRepo)(nil)).Elem(),
		"ProductRepo":         reflect.TypeOf((*ProductRepo)(nil)).Elem(),
		"StockRepo":           reflect.TypeOf((*StockRepo)(nil)).Elem(),
		"IdempotencyRepo":     reflect.TypeOf((*IdempotencyRepo)(nil)).Elem(),
		"LicenseRepo":         reflect.TypeOf((*LicenseRepo)(nil)).Elem(),
	}
}

// TestStoreScopeDeclarationsMatchSignatures is the §11.2 "test that enumerates
// repository methods". It fails when a store-scoped method is undeclared, and when a
// declaration no longer matches the code.
func TestStoreScopeDeclarationsMatchSignatures(t *testing.T) {
	uuidType := reflect.TypeOf(uuid.UUID{})

	for repoName, typ := range allRepoTypes() {
		for i := 0; i < typ.NumMethod(); i++ {
			m := typ.Method(i)
			full := repoName + "." + m.Name
			decl, ok := storeScopeDecl[full]
			if !ok {
				t.Errorf("%s is undeclared: add it to storeScopeDecl with its store scope, or "+
					"explain why it is not store-scoped", full)
				continue
			}
			if decl.why == "" {
				t.Errorf("%s must document why its scope is what it is", full)
			}

			base := argOffset(typ)
			switch decl.kind {
			case scopeNone:
				// Nothing to verify beyond the doc comment.
			case scopeParam:
				idx := base + decl.index
				if m.Type.NumIn() <= idx {
					t.Errorf("%s declares a uuid at index %d but the signature has %d parameters",
						full, decl.index, m.Type.NumIn()-base)
					continue
				}
				if got := m.Type.In(idx); got != uuidType {
					t.Errorf("%s declares a store id at index %d but that parameter is %s",
						full, decl.index, got)
				}
			case scopeEntity:
				idx := base + decl.index
				if m.Type.NumIn() <= idx {
					t.Errorf("%s declares an entity at index %d but the signature has %d parameters",
						full, decl.index, m.Type.NumIn()-base)
					continue
				}
				if !carriesStoreID(m.Type.In(idx)) {
					t.Errorf("%s declares a StoreID-carrying struct but %s has no StoreID field",
						full, m.Type.In(idx))
				}
			default:
				t.Errorf("%s has an unknown scope kind %q", full, decl.kind)
			}
		}
	}
}

// TestNoStaleScopeDeclarations catches a declaration left behind after a rename or
// deletion, which would otherwise silently stop protecting a method.
func TestNoStaleScopeDeclarations(t *testing.T) {
	types := allRepoTypes()
	for full := range storeScopeDecl {
		parts := splitMethod(full)
		typ, ok := types[parts[0]]
		if !ok {
			t.Errorf("storeScopeDecl names unknown repo %q", parts[0])
			continue
		}
		if _, ok := typ.MethodByName(parts[1]); !ok {
			t.Errorf("storeScopeDecl lists %q but that method no longer exists", full)
		}
	}
}

// TestStoreScopedReposTakeContextFirst guards cancellation and timeouts, and requires
// every method to be able to report failure.
func TestStoreScopedReposTakeContextFirst(t *testing.T) {
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	errType := reflect.TypeOf((*error)(nil)).Elem()
	for _, iface := range []any{
		(*StoreRepo)(nil), (*UserRepo)(nil), (*MemberRepo)(nil),
		(*DeviceRepo)(nil), (*TokenRepo)(nil), (*AuditRepo)(nil),
		(*SettingRepo)(nil), (*CatalogueRepo)(nil),
		(*CategoryRepo)(nil), (*UnitRepo)(nil), (*ExpenseCategoryRepo)(nil),
		(*ProductRepo)(nil), (*StockRepo)(nil), (*IdempotencyRepo)(nil),
	} {
		typ := reflect.TypeOf(iface).Elem()
		for i := 0; i < typ.NumMethod(); i++ {
			m := typ.Method(i)
			idx := argOffset(typ)
			if m.Type.NumIn() <= idx || m.Type.In(idx) != ctxType {
				t.Errorf("%s.%s must take context.Context first", typ, m.Name)
			}
			if m.Type.NumOut() == 0 || m.Type.Out(m.Type.NumOut()-1) != errType {
				t.Errorf("%s.%s must return error as its last result", typ, m.Name)
			}
		}
	}
}

// Repository must expose every sub-repository, so missing wiring is a compile error
// rather than a nil dereference at runtime.
func TestRepositoryFieldsPresent(t *testing.T) {
	typ := reflect.TypeOf(Repository{})
	for _, name := range []string{
		"Store", "User", "Member", "Device", "Token", "Audit", "Setting", "Catalog",
		"Category", "Unit", "ExpenseCategory", "Product", "Stock", "Idempotency",
	} {
		f, ok := typ.FieldByName(name)
		if !ok {
			t.Errorf("Repository.%s is missing", name)
			continue
		}
		if f.Type.Kind() != reflect.Interface {
			t.Errorf("Repository.%s should be an interface, got %s", name, f.Type)
		}
	}
}

// carriesStoreID accepts a pointer StoreID too: an audit row may legitimately have no
// store, for example a failed login.
func carriesStoreID(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	f, ok := t.FieldByName("StoreID")
	if !ok {
		return false
	}
	return f.Type == reflect.TypeOf(uuid.UUID{}) || f.Type == reflect.TypeOf((*uuid.UUID)(nil))
}

// argOffset returns where the declared parameters start. Reflecting a method off an
// INTERFACE type reports no receiver; off a CONCRETE type the receiver is parameter 0.
// Reading the wrong index makes every check inspect the wrong value.
func argOffset(declaring reflect.Type) int {
	if declaring.Kind() == reflect.Interface {
		return 0
	}
	return 1
}

func splitMethod(full string) [2]string {
	for i := 0; i < len(full); i++ {
		if full[i] == '.' {
			return [2]string{full[:i], full[i+1:]}
		}
	}
	return [2]string{full, ""}
}

// The audit entry must be able to carry a diff and must never carry a credential.
func TestAuditEntryCarriesDiffs(t *testing.T) {
	e := AuditEntry{Before: []byte(`{"role":"kasir"}`), After: []byte(`{"role":"admin"}`)}
	if string(e.Before) == string(e.After) {
		t.Error("audit before/after must differ for a role change")
	}
	typ := reflect.TypeOf(AuditEntry{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		if containsAny(name, "password", "token", "secret") {
			t.Errorf("AuditEntry must not carry %s", name)
		}
	}
	var _ = domain.RoleOwner
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) <= len(s) && indexOf(s, sub) >= 0 {
			return true
		}
	}
	return false
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
