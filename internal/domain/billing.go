package domain

import (
	"fmt"
	"time"
	"uuid"
)

type BillingPlanCode string

const (
	BillingPlanStarter BillingPlanCode = "starter"
	BillingPlanBranch  BillingPlanCode = "branch"
)

type BillingCycle string

const (
	BillingCycleMonthly BillingCycle = "monthly"
	BillingCycleAnnual  BillingCycle = "annual"
)

type BillingOrderStatus string

const (
	BillingStatusPending  BillingOrderStatus = "pending"
	BillingStatusPaid     BillingOrderStatus = "paid"
	BillingStatusExpired  BillingOrderStatus = "expired"
	BillingStatusFailed   BillingOrderStatus = "failed"
	BillingStatusRefunded BillingOrderStatus = "refunded"
)

// Server-side IDR pricing catalog matching web marketing.ts.
// Never trust prices sent by the client.
const (
	StarterBaseSeats       = 2
	StarterMonthlyIDR      = 99_000
	StarterAnnualIDR       = 990_000
	StarterExtraSeatMonth  = 59_000
	StarterExtraSeatAnnual = 590_000

	BranchBaseSeats  = 5
	BranchMonthlyIDR = 249_000
	BranchAnnualIDR  = 2_490_000
)

type BillingOrder struct {
	ID              uuid.UUID
	OrderCode       string
	StoreID         uuid.UUID
	CreatedByUserID uuid.UUID
	PlanCode        BillingPlanCode
	Cycle           BillingCycle
	Months          int
	DeviceSeats     int
	AmountIDR       int64
	Status          BillingOrderStatus
	Provider        string
	ProviderRef     string
	PaymentType     string
	SnapToken       string
	PaymentURL      string
	PaidAt          *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type BillingQuote struct {
	PlanCode    BillingPlanCode
	Cycle       BillingCycle
	Months      int
	DeviceSeats int
	AmountIDR   int64
}

// QuoteBilling validates plan/cycle/extra seats and computes the authoritative IDR total.
func QuoteBilling(planCode BillingPlanCode, cycle BillingCycle, extraSeats int) (BillingQuote, error) {
	if extraSeats < 0 || extraSeats > 50 {
		return BillingQuote{}, NewValidation("extraSeats out of range",
			FieldError{Field: "extraSeats", Message: "must be between 0 and 50"})
	}

	var months int
	switch cycle {
	case BillingCycleMonthly:
		months = 1
	case BillingCycleAnnual:
		months = 12
	default:
		return BillingQuote{}, NewValidation("invalid billing cycle",
			FieldError{Field: "cycle", Message: "must be monthly or annual"})
	}

	switch planCode {
	case BillingPlanStarter:
		base := int64(StarterMonthlyIDR)
		extraUnit := int64(StarterExtraSeatMonth)
		if cycle == BillingCycleAnnual {
			base = StarterAnnualIDR
			extraUnit = StarterExtraSeatAnnual
		}
		return BillingQuote{
			PlanCode:    planCode,
			Cycle:       cycle,
			Months:      months,
			DeviceSeats: StarterBaseSeats + extraSeats,
			AmountIDR:   base + int64(extraSeats)*extraUnit,
		}, nil
	case BillingPlanBranch:
		base := int64(BranchMonthlyIDR)
		extraUnit := int64(StarterExtraSeatMonth)
		if cycle == BillingCycleAnnual {
			base = BranchAnnualIDR
			extraUnit = StarterExtraSeatAnnual
		}
		return BillingQuote{
			PlanCode:    planCode,
			Cycle:       cycle,
			Months:      months,
			DeviceSeats: BranchBaseSeats + extraSeats,
			AmountIDR:   base + int64(extraSeats)*extraUnit,
		}, nil
	default:
		return BillingQuote{}, NewValidation("invalid plan code",
			FieldError{Field: "planCode", Message: fmt.Sprintf("must be %s or %s", BillingPlanStarter, BillingPlanBranch)})
	}
}
