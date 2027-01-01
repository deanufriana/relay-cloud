package usecase

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type stubUserRepo struct {
	repository.UserRepo
	users map[uuid.UUID]domain.User
}

func (s *stubUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	s.users[u.ID] = u
	return u, nil
}

func (s *stubUserRepo) Get(_ context.Context, id uuid.UUID) (domain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

type stubMemberRepo struct {
	repository.MemberRepo
	members map[uuid.UUID]domain.StoreMember
	deleted []uuid.UUID
}

func (s *stubMemberRepo) Create(_ context.Context, m domain.StoreMember) (domain.StoreMember, error) {
	s.members[m.UserID] = m
	return m, nil
}

func (s *stubMemberRepo) Get(_ context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	m, ok := s.members[userID]
	if !ok || m.StoreID != storeID {
		return domain.StoreMember{}, domain.ErrNotFound
	}
	return m, nil
}

func (s *stubMemberRepo) GetActive(_ context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	m, ok := s.members[userID]
	if !ok || m.StoreID != storeID || m.Status != "active" {
		return domain.StoreMember{}, domain.ErrNotFound
	}
	return m, nil
}

func (s *stubMemberRepo) SoftDelete(_ context.Context, _ uuid.UUID, userID uuid.UUID) error {
	s.deleted = append(s.deleted, userID)
	return nil
}

func (s *stubMemberRepo) CountActiveOwners(_ context.Context, _ uuid.UUID) (int64, error) {
	var n int64
	for _, m := range s.members {
		if m.Role == domain.RoleOwner && m.Status == "active" {
			n++
		}
	}
	return n, nil
}

type stubAuditRepo struct {
	repository.AuditRepo
}

func (stubAuditRepo) Create(_ context.Context, _ repository.AuditEntry) error { return nil }

func newTestUserService(users map[uuid.UUID]domain.User, members map[uuid.UUID]domain.StoreMember) (*userService, *stubMemberRepo) {
	memberRepo := &stubMemberRepo{members: members}
	svc := &userService{
		repos: repository.Repository{
			User:   &stubUserRepo{users: users},
			Member: memberRepo,
			Audit:  stubAuditRepo{},
		},
	}
	return svc, memberRepo
}

func TestUserDeleteAllowsInactiveKasir(t *testing.T) {
	storeID := uuid.NewV7()
	adminID := uuid.NewV7()
	kasirID := uuid.NewV7()

	users := map[uuid.UUID]domain.User{
		adminID: {ID: adminID, Status: "active"},
		kasirID: {ID: kasirID, Status: "inactive"},
	}
	members := map[uuid.UUID]domain.StoreMember{
		adminID: {StoreID: storeID, UserID: adminID, Role: domain.RoleAdmin, Status: "active"},
		kasirID: {StoreID: storeID, UserID: kasirID, Role: domain.RoleKasir, Status: "inactive"},
	}
	svc, memberRepo := newTestUserService(users, members)
	actor := domain.Actor{UserID: adminID, StoreID: storeID, Role: domain.RoleAdmin}

	if err := svc.Delete(t.Context(), actor, kasirID); err != nil {
		t.Fatalf("Delete inactive kasir failed: %v", err)
	}
	if len(memberRepo.deleted) != 1 || memberRepo.deleted[0] != kasirID {
		t.Fatalf("deleted = %v, want [%s]", memberRepo.deleted, kasirID)
	}
}

func TestUserRoleCeilings(t *testing.T) {
	storeID := uuid.NewV7()
	ownerID := uuid.NewV7()
	adminID := uuid.NewV7()
	otherAdminID := uuid.NewV7()
	superAdminID := uuid.NewV7()
	kasirID := uuid.NewV7()

	users := map[uuid.UUID]domain.User{
		ownerID:      {ID: ownerID, Status: "active"},
		adminID:      {ID: adminID, Status: "active"},
		otherAdminID: {ID: otherAdminID, Status: "active"},
		superAdminID: {ID: superAdminID, Status: "active", IsSuperAdmin: true},
		kasirID:      {ID: kasirID, Status: "active"},
	}
	members := map[uuid.UUID]domain.StoreMember{
		ownerID:      {StoreID: storeID, UserID: ownerID, Role: domain.RoleOwner, Status: "active"},
		adminID:      {StoreID: storeID, UserID: adminID, Role: domain.RoleAdmin, Status: "active"},
		otherAdminID: {StoreID: storeID, UserID: otherAdminID, Role: domain.RoleAdmin, Status: "active"},
		superAdminID: {StoreID: storeID, UserID: superAdminID, Role: domain.RoleOwner, Status: "active"},
		kasirID:      {StoreID: storeID, UserID: kasirID, Role: domain.RoleKasir, Status: "active"},
	}
	svc, _ := newTestUserService(users, members)
	svc.tokens = NewTokenIssuer("test-secret-test-secret-test-secret", "tunaique", 24*time.Hour, 30*time.Minute, 10)
	owner := domain.Actor{UserID: ownerID, StoreID: storeID, Role: domain.RoleOwner}
	admin := domain.Actor{UserID: adminID, StoreID: storeID, Role: domain.RoleAdmin}

	if err := svc.Delete(t.Context(), admin, otherAdminID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin deleting admin: got %v, want ErrForbidden", err)
	}

	inactive := "inactive"
	if err := svc.UpdateMembership(t.Context(), owner, superAdminID, storeID, MembershipInput{Status: &inactive}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("owner updating super-admin membership: got %v, want ErrForbidden", err)
	}

	if _, err := svc.assertCanManageUser(t.Context(), admin, otherAdminID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("assertCanManageUser(admin, admin): got %v, want ErrForbidden", err)
	}
	if _, err := svc.assertCanManageUser(t.Context(), admin, superAdminID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("assertCanManageUser(admin, superAdmin): got %v, want ErrForbidden", err)
	}
	if _, err := svc.assertCanManageUser(t.Context(), admin, kasirID); err != nil {
		t.Fatalf("assertCanManageUser(admin, kasir): unexpected error %v", err)
	}
	if _, err := svc.assertCanManageUser(t.Context(), admin, adminID); err != nil {
		t.Fatalf("assertCanManageUser(self): unexpected error %v", err)
	}
}

func TestUserCreateKasirWithoutEmail(t *testing.T) {
	storeID := uuid.NewV7()
	ownerID := uuid.NewV7()
	users := map[uuid.UUID]domain.User{
		ownerID: {ID: ownerID, Status: "active"},
	}
	members := map[uuid.UUID]domain.StoreMember{
		ownerID: {StoreID: storeID, UserID: ownerID, Role: domain.RoleOwner, Status: "active"},
	}
	svc, _ := newTestUserService(users, members)
	svc.tokens = NewTokenIssuer("test-secret-test-secret-test-secret", "tunaique", 24*time.Hour, 30*time.Minute, 10)
	owner := domain.Actor{UserID: ownerID, StoreID: storeID, Role: domain.RoleOwner}

	created, err := svc.Create(t.Context(), owner, CreateUserInput{
		Username: "kasir1",
		Email:    "",
		FullName: "Kasir Satu",
		Password: "password123",
		Role:     domain.RoleKasir,
	})
	if err != nil {
		t.Fatalf("create kasir without email: %v", err)
	}
	if created.Email != "" {
		t.Fatalf("expected empty email, got %q", created.Email)
	}
	if !users[created.UserID].EmailVerified() {
		t.Fatalf("expected created staff user to be auto-verified")
	}
}
