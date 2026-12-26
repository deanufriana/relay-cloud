package usecase

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/netip"
	"time"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

func (s *authService) issue(ctx context.Context, userID uuid.UUID, auth AuthInput) (*AuthResult, error) {
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	memberships, err := s.repos.Member.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	var storeID uuid.UUID
	var role domain.Role
	if len(memberships) == 1 {
		storeID, role = memberships[0].StoreID, memberships[0].Role
	} else {
		for _, m := range memberships {
			if m.Status == "active" {
				storeID, role = m.StoreID, m.Role
				break
			}
		}
	}

	access, exp, err := s.tokens.IssueAccessToken(userID, storeID, role, user.IsSuperAdmin)
	if err != nil {
		return nil, err
	}
	rawRefresh, refreshHash, err := NewOpaqueToken()
	if err != nil {
		return nil, err
	}
	rt := repository.RefreshToken{
		ID: uuid.NewV7(), UserID: userID, TokenHash: refreshHash,
		ExpiresAt: time.Now().UTC().Add(s.cfg.RefreshTTL),
	}
	if storeID != uuid.Nil() {
		rt.StoreID = &storeID
	}
	if auth.Actor.DeviceID != nil {
		rt.DeviceID = auth.Actor.DeviceID
	}
	if err := s.repos.Token.CreateRefreshToken(ctx, rt); err != nil {
		return nil, err
	}

	stores := make([]AuthStore, 0, len(memberships))
	for _, m := range memberships {
		stores = append(stores, AuthStore{
			ID: m.StoreID, Name: m.StoreName, Role: m.Role,
			Timezone: m.Timezone, Currency: m.Currency,
		})
	}

	next := NextStepOpenConsole
	if activeStores(memberships) > 1 {
		next = NextStepSelectStore
	}

	return &AuthResult{
		AccessToken:  access,
		RefreshToken: rawRefresh,
		ExpiresIn:    int(time.Until(exp).Seconds()),
		RefreshTTL:   int(s.cfg.RefreshTTL.Seconds()),
		User:         authUserFrom(user),
		Stores:       stores,
		NextStep:     next,
	}, nil
}

func activeStores(memberships []domain.Membership) int {
	n := 0
	for _, m := range memberships {
		if m.Status == "active" {
			n++
		}
	}
	return n
}

func (s *authService) ensureDeviceForUser(ctx context.Context, userID, deviceID uuid.UUID, auth AuthInput) error {
	memberships, err := s.repos.Member.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	var defaultStoreID uuid.UUID
	for _, m := range memberships {
		if m.Status != "active" {
			continue
		}
		if defaultStoreID == uuid.Nil() {
			defaultStoreID = m.StoreID
		}
		if _, err := s.repos.Device.Get(ctx, m.StoreID, deviceID); err == nil {
			return nil
		} else if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
	}
	if defaultStoreID == uuid.Nil() {
		return domain.ErrStoreAccessDenied
	}

	dev := domain.Device{
		ID:       deviceID,
		StoreID:  defaultStoreID,
		Name:     "Device " + deviceID.String()[:8],
		Platform: "web",
	}
	if _, err := s.repos.Device.Create(ctx, dev); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			// Concurrent login race on the same store: re-check before denying.
			if _, getErr := s.repos.Device.Get(ctx, defaultStoreID, deviceID); getErr == nil {
				return nil
			}
			// Device ID belongs to another store or was soft-deleted.
			return domain.ErrStoreAccessDenied
		}
		return err
	}
	if s.repos.Audit != nil {
		_ = audit(ctx, s.repos, auth, repository.AuditEntry{
			ID:         uuid.NewV7(),
			StoreID:    &defaultStoreID,
			ActorID:    &userID,
			Action:     "device.register",
			EntityType: "device",
			EntityID:   &deviceID,
			After:      jsonRaw(map[string]string{"name": dev.Name, "platform": dev.Platform, "source": "login"}),
		})
	}
	return nil
}

func authUserFrom(u domain.User) AuthUser {
	return AuthUser{
		ID: u.ID, Username: u.Username, Email: u.Email, FullName: u.FullName,
		Phone: u.Phone, AvatarURL: u.AvatarURL, IsSuperAdmin: u.IsSuperAdmin,
		Status: u.Status, LastLoginAt: u.LastLoginAt,
	}
}

func seedStore(ctx context.Context, repos repository.Repository, storeID uuid.UUID) error {
	for _, c := range domain.SeedCategories {
		if err := repos.Catalog.CreateCategory(ctx, storeID, uuid.NewV7(), c.Name, c.Slug); err != nil {
			return fmt.Errorf("seed category %s: %w", c.Slug, err)
		}
	}
	for _, u := range domain.SeedUnits {
		if err := repos.Catalog.CreateUnit(ctx, storeID, uuid.NewV7(), u); err != nil {
			return fmt.Errorf("seed unit %s: %w", u, err)
		}
	}
	for _, e := range domain.SeedExpenseCategories {
		if err := repos.Catalog.CreateExpenseCategory(ctx, storeID, uuid.NewV7(), e.Name, e.Slug); err != nil {
			return fmt.Errorf("seed expense category %s: %w", e.Slug, err)
		}
	}
	rows := make([]repository.SettingRow, 0, len(domain.SettingDefaults))
	for _, d := range domain.SettingDefaults {
		rows = append(rows, repository.SettingRow{
			ID: uuid.NewV7(), StoreID: storeID,
			GroupName: d.Group, Key: d.Key, Value: []byte(d.Default),
		})
	}
	return repos.Setting.UpsertMany(ctx, storeID, rows)
}

func audit(ctx context.Context, repos repository.Repository, auth AuthInput, e repository.AuditEntry) error {
	e.IPAddress = ipString(auth.IP)
	e.UserAgent = auth.UserAgent
	if e.StoreID == nil && auth.Actor.StoreID != uuid.Nil() {
		id := auth.Actor.StoreID
		e.StoreID = &id
	}
	if e.ActorID == nil && auth.Actor.UserID != uuid.Nil() {
		id := auth.Actor.UserID
		e.ActorID = &id
	}
	return repos.Audit.Create(ctx, e)
}

func ipString(ip netip.Addr) *string {
	if !ip.IsValid() {
		return nil
	}
	s := ip.String()
	return &s
}

func jsonRaw(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}
