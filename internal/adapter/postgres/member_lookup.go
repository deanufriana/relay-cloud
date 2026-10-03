package postgres

import (
	"context"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// ActiveMembership is the narrow lookup the RequireStore middleware needs. It lives on
// the member repository adapter rather than in the usecase layer because middleware must
// not depend on business logic.
func (r *memberRepo) ActiveMembership(ctx context.Context, storeID, userID uuid.UUID) (domain.Role, error) {
	m, err := r.GetActive(ctx, storeID, userID)
	if err != nil {
		return "", err
	}
	return m.Role, nil
}
