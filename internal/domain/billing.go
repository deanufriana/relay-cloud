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

// Default server-side IDR pricing catalog matching web marketing.ts.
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

type BillingPricing struct {
	StarterMonthlyIDR int64
	StarterAnnualIDR  int64
	ExtraSeatMonthIDR int64
	ExtraSeatYearIDR  int64
	BranchMonthlyIDR  int64
	BranchAnnualIDR   int64
}

func DefaultBillingPricing() BillingPricing {
	return BillingPricing{
		StarterMonthlyIDR: StarterMonthlyIDR,
		StarterAnnualIDR:  StarterAnnualIDR,
		ExtraSeatMonthIDR: StarterExtraSeatMonth,
		ExtraSeatYearIDR:  StarterExtraSeatAnnual,
		BranchMonthlyIDR:  BranchMonthlyIDR,
		BranchAnnualIDR:   BranchAnnualIDR,
	}
}

func (p BillingPricing) WithDefaults() BillingPricing {
	def := DefaultBillingPricing()
	if p.StarterMonthlyIDR <= 0 {
		p.StarterMonthlyIDR = def.StarterMonthlyIDR
	}
	if p.StarterAnnualIDR <= 0 {
		p.StarterAnnualIDR = def.StarterAnnualIDR
	}
	if p.ExtraSeatMonthIDR <= 0 {
		p.ExtraSeatMonthIDR = def.ExtraSeatMonthIDR
	}
	if p.ExtraSeatYearIDR <= 0 {
		p.ExtraSeatYearIDR = def.ExtraSeatYearIDR
	}
	if p.BranchMonthlyIDR <= 0 {
		p.BranchMonthlyIDR = def.BranchMonthlyIDR
	}
	if p.BranchAnnualIDR <= 0 {
		p.BranchAnnualIDR = def.BranchAnnualIDR
	}
	return p
}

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

// QuoteBilling validates plan/cycle/extra seats and computes the authoritative IDR total
// using the default pricing catalog.
func QuoteBilling(planCode BillingPlanCode, cycle BillingCycle, extraSeats int) (BillingQuote, error) {
	return QuoteBillingWithPricing(DefaultBillingPricing(), planCode, cycle, extraSeats)
}

// QuoteBillingWithPricing validates plan/cycle/extra seats and computes the authoritative IDR total.
func QuoteBillingWithPricing(pricing BillingPricing, planCode BillingPlanCode, cycle BillingCycle, extraSeats int) (BillingQuote, error) {
	p := pricing.WithDefaults()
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
		base := p.StarterMonthlyIDR
		extraUnit := p.ExtraSeatMonthIDR
		if cycle == BillingCycleAnnual {
			base = p.StarterAnnualIDR
			extraUnit = p.ExtraSeatYearIDR
		}
		return BillingQuote{
			PlanCode:    planCode,
			Cycle:       cycle,
			Months:      months,
			DeviceSeats: StarterBaseSeats + extraSeats,
			AmountIDR:   base + int64(extraSeats)*extraUnit,
		}, nil
	case BillingPlanBranch:
		base := p.BranchMonthlyIDR
		extraUnit := p.ExtraSeatMonthIDR
		if cycle == BillingCycleAnnual {
			base = p.BranchAnnualIDR
			extraUnit = p.ExtraSeatYearIDR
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
