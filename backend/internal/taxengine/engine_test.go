package taxengine

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

func TestCalcExpenseDeduction_Salary(t *testing.T) {
	rule := CategoryRule{Code: "40_1", DeductionType: "flat", DeductionFlatRate: 50, DeductionFlatCap: 100000}
	res := CalcExpenseDeduction(rule, 500000)
	if !almostEqual(res.DeductionAmount, 100000) {
		t.Errorf("expected deduction capped at 100000, got %v", res.DeductionAmount)
	}
	if !almostEqual(res.NetAfterExpense, 400000) {
		t.Errorf("expected net 400000, got %v", res.NetAfterExpense)
	}
}

func TestCalcExpenseDeduction_BelowCap(t *testing.T) {
	rule := CategoryRule{Code: "40_1", DeductionType: "flat", DeductionFlatRate: 50, DeductionFlatCap: 100000}
	res := CalcExpenseDeduction(rule, 100000)
	if !almostEqual(res.DeductionAmount, 50000) {
		t.Errorf("expected deduction 50000, got %v", res.DeductionAmount)
	}
}

func TestCalcProgressiveTax_KnownBrackets(t *testing.T) {
	brackets := []Bracket{
		{MinIncome: 0, MaxIncome: 150000, Rate: 0},
		{MinIncome: 150000, MaxIncome: 300000, Rate: 5},
		{MinIncome: 300000, MaxIncome: 500000, Rate: 10},
		{MinIncome: 500000, MaxIncome: 750000, Rate: 15},
		{MinIncome: 750000, MaxIncome: 1000000, Rate: 20},
		{MinIncome: 1000000, MaxIncome: 2000000, Rate: 25},
		{MinIncome: 2000000, MaxIncome: 5000000, Rate: 30},
		{MinIncome: 5000000, MaxIncome: 0, Rate: 35},
	}

	// Net income of 400,000: 0 on first 150k, 5% on next 150k (7,500), 10% on next 100k (10,000) = 17,500
	res := CalcProgressiveTax(400000, brackets)
	if !almostEqual(res.TaxDue, 17500) {
		t.Errorf("expected tax due 17500, got %v", res.TaxDue)
	}
	if res.MarginalRate != 10 {
		t.Errorf("expected marginal rate 10, got %v", res.MarginalRate)
	}
	if !almostEqual(res.NextBracketGap, 100000) {
		t.Errorf("expected next bracket gap 100000, got %v", res.NextBracketGap)
	}
}

func TestValidateDeductionLimits_CombinedGroup(t *testing.T) {
	rules := []DeductionRule{
		{Code: "ssf", MaxAmount: 200000, MaxPercentIncome: 30, CombinedGroup: "ssf_rmf_pvd_group"},
		{Code: "rmf", MaxAmount: 500000, MaxPercentIncome: 30, CombinedGroup: "ssf_rmf_pvd_group"},
	}
	claimed := map[string]float64{"ssf": 200000, "rmf": 400000}
	violations := ValidateDeductionLimits(claimed, rules, 2000000, nil)
	found := false
	for _, v := range violations {
		if v.TypeCode == "ssf_rmf_pvd_group" {
			found = true
			if !almostEqual(v.Excess, 100000) {
				t.Errorf("expected excess 100000, got %v", v.Excess)
			}
		}
	}
	if !found {
		t.Errorf("expected combined group violation, got none: %+v", violations)
	}
}

func TestValidateDeductionLimits_SSFPercentCap(t *testing.T) {
	rules := []DeductionRule{
		{Code: "ssf", MaxAmount: 200000, MaxPercentIncome: 30, CombinedGroup: "ssf_rmf_pvd_group"},
	}
	// income 300,000 -> 30% cap = 90,000, claimed 150,000 should violate at 90,000 not 200,000
	claimed := map[string]float64{"ssf": 150000}
	violations := ValidateDeductionLimits(claimed, rules, 300000, nil)
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(violations))
	}
	if !almostEqual(violations[0].AllowedMax, 90000) {
		t.Errorf("expected allowed max 90000 (30%% of income), got %v", violations[0].AllowedMax)
	}
}

func TestValidateDeductionLimits_PerChildCapScalesWithQuantity(t *testing.T) {
	rules := []DeductionRule{
		{Code: "child", MaxAmount: 30000},
	}
	// 2 children claimed at 30,000 each = 60,000 total, which is within the
	// per-child cap (30,000 x 2 = 60,000), so this must NOT be a violation.
	claimed := map[string]float64{"child": 60000}
	quantities := map[string]float64{"child": 2}
	violations := ValidateDeductionLimits(claimed, rules, 1000000, quantities)
	if len(violations) != 0 {
		t.Errorf("expected no violation for 2 children within per-child cap, got %+v", violations)
	}

	// 2 children claiming 80,000 total exceeds 2 x 30,000 = 60,000 cap.
	claimedOver := map[string]float64{"child": 80000}
	violationsOver := ValidateDeductionLimits(claimedOver, rules, 1000000, quantities)
	if len(violationsOver) != 1 {
		t.Fatalf("expected 1 violation for over-claimed child allowance, got %d", len(violationsOver))
	}
	if !almostEqual(violationsOver[0].AllowedMax, 60000) {
		t.Errorf("expected allowed max 60000 (30000 x 2 children), got %v", violationsOver[0].AllowedMax)
	}
}

func TestClampDeductionsToLimits_PerChildCapScalesWithQuantity(t *testing.T) {
	rules := []DeductionRule{
		{Code: "child", MaxAmount: 30000},
	}
	claimed := map[string]float64{"child": 80000}
	quantities := map[string]float64{"child": 2}
	clamped := ClampDeductionsToLimits(claimed, rules, 1000000, quantities)
	if !almostEqual(clamped["child"], 60000) {
		t.Errorf("expected clamped child deduction of 60000 (30000 x 2), got %v", clamped["child"])
	}
}
