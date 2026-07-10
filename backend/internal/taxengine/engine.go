// Package taxengine implements Thai personal income tax (PIT) calculations:
// flat/actual expense deductions per มาตรา 40(1)-40(8), progressive tax
// brackets, allowance/deduction limit validation, and What-If simulation.
//
// All functions here are pure (no DB/IO) so they are easy to unit test and
// safe to reuse for both the real calculation and the "What-If" sandbox.
package taxengine

import "sort"

// IncomeInput represents one aggregated income source for a tax year.
type IncomeInput struct {
	CategoryCode string  // "40_1".."40_8"
	Amount       float64 // total gross amount earned under this category this year
}

// DeductionInput represents one deduction/allowance line item claimed by the user.
type DeductionInput struct {
	TypeCode string
	Amount   float64
	Quantity int // e.g. number of children/parents claimed under this type
}

// CategoryRule mirrors income_categories table rows needed for calculation.
type CategoryRule struct {
	Code              string
	DeductionType     string // flat | actual | choice_40_or_actual | none
	DeductionFlatRate float64
	DeductionFlatCap  float64 // 0 = no cap
}

// DeductionRule mirrors deduction_types table rows needed for limit validation.
type DeductionRule struct {
	Code             string
	MaxAmount        float64 // 0 = no fixed cap
	MaxPercentIncome float64 // 0 = no percent-of-income cap
	CombinedGroup    string  // deductions sharing this group share one combined cap
}

// Bracket is one row of the progressive tax table.
type Bracket struct {
	MinIncome float64
	MaxIncome float64 // 0 (and IsTopBracket=true) means unbounded
	Rate      float64 // percent, e.g. 5 for 5%
}

// ExpenseDeductionResult explains how much of one income category's expense
// deduction was allowed, for UI transparency.
type ExpenseDeductionResult struct {
	CategoryCode    string  `json:"category_code"`
	GrossIncome     float64 `json:"gross_income"`
	DeductionAmount float64 `json:"deduction_amount"`
	Method          string  `json:"method"` // "flat_50_100k" etc, human-readable
	NetAfterExpense float64 `json:"net_after_expense"`
}

// CalcExpenseDeduction computes the allowed expense deduction for a single
// income category following มาตรา 40 rules. actualExpense is only used when
// the category allows "choice_40_or_actual" and the caller wants to compare;
// this function always returns the flat-rate result for choice categories
// since we don't track itemized business expenses in this MVP — the API
// layer may extend this later to accept actual bookkeeping data.
func CalcExpenseDeduction(rule CategoryRule, grossIncome float64) ExpenseDeductionResult {
	res := ExpenseDeductionResult{
		CategoryCode: rule.Code,
		GrossIncome:  grossIncome,
	}

	switch rule.DeductionType {
	case "none":
		res.DeductionAmount = 0
		res.Method = "no_deduction"

	case "flat", "choice_40_or_actual":
		deduction := grossIncome * (rule.DeductionFlatRate / 100)
		if rule.DeductionFlatCap > 0 && deduction > rule.DeductionFlatCap {
			deduction = rule.DeductionFlatCap
		}
		res.DeductionAmount = deduction
		res.Method = "flat_rate"

	case "actual":
		res.DeductionAmount = 0
		res.Method = "actual_required"

	default:
		res.DeductionAmount = 0
		res.Method = "unknown"
	}

	res.NetAfterExpense = grossIncome - res.DeductionAmount
	if res.NetAfterExpense < 0 {
		res.NetAfterExpense = 0
	}
	return res
}

// DeductionLimitViolation flags a claimed deduction that exceeds its legal cap.
type DeductionLimitViolation struct {
	TypeCode     string  `json:"type_code"`
	ClaimedTotal float64 `json:"claimed_total"`
	AllowedMax   float64 `json:"allowed_max"`
	Excess       float64 `json:"excess"`
	Reason       string  `json:"reason"`
}

// ValidateDeductionLimits checks claimed deduction totals (already summed per
// type_code by the caller, with quantity already multiplied into the amount)
// against their rules, including combined-group caps (e.g. SSF+RMF+PVD <=
// 500,000 baht together) and per-person caps (e.g. child allowance is
// 30,000 baht *per child*, so quantityByType scales the fixed-amount cap
// accordingly; percent-of-income caps are never scaled by quantity since
// they already scale with income). quantityByType may be nil or omit a
// code, in which case a quantity of 1 is assumed.
func ValidateDeductionLimits(claimedByType map[string]float64, rules []DeductionRule, totalIncome float64, quantityByType map[string]float64) []DeductionLimitViolation {
	var violations []DeductionLimitViolation
	ruleByCode := map[string]DeductionRule{}
	for _, r := range rules {
		ruleByCode[r.Code] = r
	}

	quantityFor := func(code string) float64 {
		if q, ok := quantityByType[code]; ok && q > 0 {
			return q
		}
		return 1
	}

	// Per-type caps (fixed amount and/or percent of income)
	for code, claimed := range claimedByType {
		rule, ok := ruleByCode[code]
		if !ok {
			continue
		}
		max := rule.MaxAmount * quantityFor(code)
		if rule.MaxPercentIncome > 0 {
			pctCap := totalIncome * (rule.MaxPercentIncome / 100)
			if max == 0 || pctCap < max {
				max = pctCap
			}
		}
		if max > 0 && claimed > max {
			violations = append(violations, DeductionLimitViolation{
				TypeCode:     code,
				ClaimedTotal: claimed,
				AllowedMax:   max,
				Excess:       claimed - max,
				Reason:       "exceeds individual limit for " + code,
			})
		}
	}

	// Combined-group caps (e.g. SSF + RMF + PVD <= 500,000)
	groupTotals := map[string]float64{}
	groupCap := map[string]float64{
		"ssf_rmf_pvd_group":         500000,
		"health_life_combined_100k": 100000,
	}
	for code, claimed := range claimedByType {
		rule, ok := ruleByCode[code]
		if !ok || rule.CombinedGroup == "" {
			continue
		}
		groupTotals[rule.CombinedGroup] += claimed
	}
	for group, total := range groupTotals {
		cap, ok := groupCap[group]
		if ok && total > cap {
			violations = append(violations, DeductionLimitViolation{
				TypeCode:     group,
				ClaimedTotal: total,
				AllowedMax:   cap,
				Excess:       total - cap,
				Reason:       "combined group limit exceeded: " + group,
			})
		}
	}

	return violations
}

// ClampDeductionsToLimits returns the allowable amount per type after
// applying individual and combined-group caps (used to compute the actual
// tax due even if the UI also separately warns about violations).
// quantityByType scales fixed-amount caps for per-person allowances (e.g.
// child allowance is 30,000 baht *per child*); a missing/zero entry defaults
// to a quantity of 1.
func ClampDeductionsToLimits(claimedByType map[string]float64, rules []DeductionRule, totalIncome float64, quantityByType map[string]float64) map[string]float64 {
	ruleByCode := map[string]DeductionRule{}
	for _, r := range rules {
		ruleByCode[r.Code] = r
	}

	quantityFor := func(code string) float64 {
		if q, ok := quantityByType[code]; ok && q > 0 {
			return q
		}
		return 1
	}

	clamped := map[string]float64{}
	for code, claimed := range claimedByType {
		rule, ok := ruleByCode[code]
		if !ok {
			clamped[code] = claimed
			continue
		}
		max := rule.MaxAmount * quantityFor(code)
		if rule.MaxPercentIncome > 0 {
			pctCap := totalIncome * (rule.MaxPercentIncome / 100)
			if max == 0 || pctCap < max {
				max = pctCap
			}
		}
		if max > 0 && claimed > max {
			clamped[code] = max
		} else {
			clamped[code] = claimed
		}
	}

	// Apply combined-group caps proportionally if exceeded.
	groupCap := map[string]float64{
		"ssf_rmf_pvd_group":         500000,
		"health_life_combined_100k": 100000,
	}
	groupMembers := map[string][]string{}
	for code, rule := range ruleByCode {
		if rule.CombinedGroup != "" {
			groupMembers[rule.CombinedGroup] = append(groupMembers[rule.CombinedGroup], code)
		}
	}
	for group, members := range groupMembers {
		cap, ok := groupCap[group]
		if !ok {
			continue
		}
		var sum float64
		for _, code := range members {
			sum += clamped[code]
		}
		if sum > cap && sum > 0 {
			scale := cap / sum
			for _, code := range members {
				clamped[code] = clamped[code] * scale
			}
		}
	}

	return clamped
}

// BracketBreakdownRow explains tax owed within one bracket, for UI display.
type BracketBreakdownRow struct {
	MinIncome   float64 `json:"min_income"`
	MaxIncome   float64 `json:"max_income,omitempty"`
	Rate        float64 `json:"rate"`
	TaxableBase float64 `json:"taxable_base"` // amount of net income falling in this bracket
	TaxInBand   float64 `json:"tax_in_band"`
}

// ProgressiveTaxResult is the full output of the progressive tax calculation.
type ProgressiveTaxResult struct {
	NetIncome       float64               `json:"net_income"`
	TaxDue          float64               `json:"tax_due"`
	EffectiveRate   float64               `json:"effective_rate"` // tax_due / net_income * 100
	MarginalRate    float64               `json:"marginal_rate"`  // rate of the bracket net_income currently falls in
	Breakdown       []BracketBreakdownRow `json:"breakdown"`
	NextBracketGap  float64               `json:"next_bracket_gap"` // baht of net income remaining before jumping to a higher bracket (0 if already at top)
	NextBracketRate float64               `json:"next_bracket_rate,omitempty"`
}

// CalcProgressiveTax computes tax owed on netIncome using Thai PIT brackets.
func CalcProgressiveTax(netIncome float64, brackets []Bracket) ProgressiveTaxResult {
	sorted := make([]Bracket, len(brackets))
	copy(sorted, brackets)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].MinIncome < sorted[j].MinIncome })

	result := ProgressiveTaxResult{NetIncome: netIncome}
	var totalTax float64

	for i, b := range sorted {
		if netIncome <= b.MinIncome {
			continue
		}
		upper := b.MaxIncome
		isTop := upper == 0
		var band float64
		if isTop {
			band = netIncome - b.MinIncome
		} else {
			top := upper
			if netIncome < top {
				top = netIncome
			}
			band = top - b.MinIncome
		}
		if band <= 0 {
			continue
		}
		taxInBand := band * (b.Rate / 100)
		totalTax += taxInBand

		row := BracketBreakdownRow{
			MinIncome:   b.MinIncome,
			Rate:        b.Rate,
			TaxableBase: band,
			TaxInBand:   taxInBand,
		}
		if !isTop {
			row.MaxIncome = upper
		}
		result.Breakdown = append(result.Breakdown, row)

		if netIncome > b.MinIncome && (isTop || netIncome <= upper) {
			result.MarginalRate = b.Rate
			if !isTop && i+1 < len(sorted) {
				result.NextBracketGap = upper - netIncome
				result.NextBracketRate = sorted[i+1].Rate
			}
		}
	}

	result.TaxDue = totalTax
	if netIncome > 0 {
		result.EffectiveRate = (totalTax / netIncome) * 100
	}
	return result
}
