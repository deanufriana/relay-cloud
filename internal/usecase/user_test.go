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
	extra   []domain.StoreMember
	deleted []uuid.UUID
}

func (s *stubMemberRepo) allMembers() []domain.StoreMember {
	out := make([]domain.StoreMember, 0, len(s.members)+len(s.extra))
	for _, m := range s.members {
		out = append(out, m)
	}
	return append(out, s.extra...)
}

func (s *stubMemberRepo) Create(_ context.Context, m domain.StoreMember) (domain.StoreMember, error) {
	if _, exists := s.members[m.UserID]; exists {
		s.extra = append(s.extra, m)
	} else {
		s.members[m.UserID] = m
	}
	return m, nil
}

func (s *stubMemberRepo) Get(_ context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	for _, m := range s.allMembers() {
		if m.StoreID == storeID && m.UserID == userID {
			return m, nil
		}
	}
	return domain.StoreMember{}, domain.ErrNotFound
}

func (s *stubMemberRepo) GetActive(_ context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	for _, m := range s.allMembers() {
		if m.StoreID == storeID && m.UserID == userID && m.Status == "active" {
			return m, nil
		}
	}
	return domain.StoreMember{}, domain.ErrNotFound
}

func (s *stubMemberRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Membership, error) {
	var out []domain.Membership
	for _, m := range s.allMembers() {
		if m.UserID == userID {
			out = append(out, domain.Membership{StoreID: m.StoreID, Role: m.Role, Status: m.Status})
		}
	}
	return out, nil
}

func (s *stubMemberRepo) ListStoreIDsByUser(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for _, m := range s.allMembers() {
		if m.UserID == userID {
			out = append(out, m.StoreID)
		}
	}
	return out, nil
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

func TestUserCrossStoreGuardsAndMultiBranchAttach(t *testing.T) {
	storeA := uuid.NewV7()
	storeB := uuid.NewV7()
	ownerID := uuid.NewV7()
	otherOwnerID := uuid.NewV7()
	sharedKasirID := uuid.NewV7()
	unattachedID := uuid.NewV7()
	superAdminID := uuid.NewV7()

	users := map[uuid.UUID]domain.User{
		ownerID:       {ID: ownerID, Status: "active"},
		otherOwnerID:  {ID: otherOwnerID, Status: "active"},
		sharedKasirID: {ID: sharedKasirID, Status: "active"},
		unattachedID:  {ID: unattachedID, Status: "active"},
		superAdminID:  {ID: superAdminID, Status: "active", IsSuperAdmin: true},
	}
	members := map[uuid.UUID]domain.StoreMember{
		ownerID:       {StoreID: storeA, UserID: ownerID, Role: domain.RoleOwner, Status: "active"},
		otherOwnerID:  {StoreID: storeB, UserID: otherOwnerID, Role: domain.RoleOwner, Status: "active"},
		sharedKasirID: {StoreID: storeA, UserID: sharedKasirID, Role: domain.RoleKasir, Status: "active"},
	}
	svc, memberRepo := newTestUserService(users, members)
	// ownerID also owns storeB (multi-branch).
	memberRepo.extra = append(memberRepo.extra,
		domain.StoreMember{StoreID: storeB, UserID: ownerID, Role: domain.RoleOwner, Status: "active"},
	)

	// Unrelated owner of storeB cannot attach storeA's kasir, an unattached user, or a super admin.
	otherOwner := domain.Actor{UserID: otherOwnerID, StoreID: storeB, Role: domain.RoleOwner}
	if err := svc.AddMembership(t.Context(), otherOwner, sharedKasirID, MembershipInput{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("unrelated owner AddMembership: got %v, want ErrForbidden", err)
	}
	if err := svc.AddMembership(t.Context(), otherOwner, unattachedID, MembershipInput{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("unattached user AddMembership: got %v, want ErrForbidden", err)
	}
	if err := svc.AddMembership(t.Context(), otherOwner, superAdminID, MembershipInput{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("super-admin AddMembership: got %v, want ErrForbidden", err)
	}

	// Multi-branch owner of both storeA and storeB CAN attach their own kasir to storeB.
	ownerAtB := domain.Actor{UserID: ownerID, StoreID: storeB, Role: domain.RoleOwner}
	if err := svc.AddMembership(t.Context(), ownerAtB, sharedKasirID, MembershipInput{}); err != nil {
		t.Fatalf("multi-branch owner AddMembership failed: %v", err)
	}

	// Once the kasir belongs to two stores, a store owner cannot modify their global profile or password.
	name := "Renamed"
	if _, err := svc.Update(t.Context(), ownerAtB, sharedKasirID, UpdateUserInput{FullName: &name}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("cross-store Update: got %v, want ErrForbidden", err)
	}
	if err := svc.ResetPassword(t.Context(), ownerAtB, sharedKasirID, "newpassword123"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("cross-store ResetPassword: got %v, want ErrForbidden", err)
	}
}
