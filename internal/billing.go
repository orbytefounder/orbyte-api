package internal

import (
 "errors"
 "math"
)

type PlanTier string

const (
 TierStartup PlanTier = "startup" // Yr 1: $499 | Yr 2: $799 | Yr 3: $879
 TierGrowth PlanTier = "growth" // Yr 1: $5,500 | Yr 2: $7,500 | Yr 3: $8,250
 TierEnterprise PlanTier = "enterprise" // Yr 1: $30,000 | Yr 2: $35,000 | Yr 3: $38,500
 TierScale PlanTier = "scale" // Yr 1: $45,000 | Yr 2: $50,000 | Yr 3: $55,000
)

type PlanFeatures struct {
 Tier PlanTier
 FirstYearCents int64
 ListPriceCents int64
 MonthlyReqLimit int64 // -1 = Unlimited
 MaxRPS int // Strict rate limit per second
 AllowMultiCloud bool // Growth+ only
 AllowDedicatedVPC bool // Scale only
 DedicatedEngineer bool // Scale only
}

var OrbytePlans = map[PlanTier]PlanFeatures{
 TierStartup: {
  Tier: TierStartup, FirstYearCents: 49900, ListPriceCents: 79900,
  MonthlyReqLimit: 10_000_000, MaxRPS: 50,
  AllowMultiCloud: false, AllowDedicatedVPC: false, DedicatedEngineer: false,
 },
 TierGrowth: {
  Tier: TierGrowth, FirstYearCents: 550000, ListPriceCents: 750000,
  MonthlyReqLimit: 100_000_000, MaxRPS: 500,
  AllowMultiCloud: true, AllowDedicatedVPC: false, DedicatedEngineer: false,
 },
 TierEnterprise: {
  Tier: TierEnterprise, FirstYearCents: 3000000, ListPriceCents: 3500000,
  MonthlyReqLimit: 1_000_000_000, MaxRPS: 5000,
  AllowMultiCloud: true, AllowDedicatedVPC: false, DedicatedEngineer: false,
 },
 TierScale: {
  Tier: TierScale, FirstYearCents: 4500000, ListPriceCents: 5000000,
  MonthlyReqLimit: -1, MaxRPS: -1, // Unlimited
  AllowMultiCloud: true, AllowDedicatedVPC: true, DedicatedEngineer: true,
 },
}

// GetMonthlyPriceCents calculates Year 1 discount, Year 2 list price, and Year 3+ annual 10% uplift
func GetMonthlyPriceCents(tier PlanTier, contractYear int) int64 {
 plan, ok := OrbytePlans[tier]
 if !ok {
  return 0
 }
 if contractYear <= 1 {
  return plan.FirstYearCents
 }
 if contractYear == 2 {
  return plan.ListPriceCents
 }
 yearsAfterTwo := float64(contractYear - 2)
 adjusted := float64(plan.ListPriceCents) * math.Pow(1.10, yearsAfterTwo)
 return int64(math.Round(adjusted))
}

// ValidateUsageAndUpgrade strictly blocks lower tiers from exceeding limits or using enterprise features
func ValidateUsageAndUpgrade(tier PlanTier, monthReqs int64, currentRPS int, multiCloud, dedicatedVPC, dedicatedSupport bool) error {
 plan, ok := OrbytePlans[tier]
 if !ok {
  return errors.New("invalid plan tier")
 }
 if plan.MonthlyReqLimit != -1 && monthReqs >= plan.MonthlyReqLimit {
  return errors.New("monthly request quota exceeded: upgrade required")
 }
 if plan.MaxRPS != -1 && currentRPS > plan.MaxRPS {
  return errors.New("RPS burst limit exceeded for your tier: upgrade required")
 }
 if multiCloud && !plan.AllowMultiCloud {
  return errors.New("multi-cloud routing requires Growth tier or higher")
 }
 if dedicatedVPC && !plan.AllowDedicatedVPC {
  return errors.New("dedicated single-tenant VPC requires Scale tier")
 }
 if dedicatedSupport && !plan.DedicatedEngineer {
  return errors.New("dedicated solutions engineer requires Scale tier")
 }
 return nil
}
