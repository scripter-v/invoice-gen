package invoice

import (
	"strings"
	"testing"
)

func TestTotalsUseFixedPointDecimals(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-001",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "A", "quantity": 1, "rate": 0.1},
			{"description": "B", "quantity": 1, "rate": 0.2}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(30) || totals.Total != Money(30) {
		t.Fatalf("totals = %+v, want subtotal and total 30 minor units", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.TotalText != "0,30 $" {
		t.Fatalf("TotalText = %q, want %q", view.TotalText, "0,30 $")
	}
}

func TestSubtotalTaxAndTotalUseFixedPoint(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-007",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "A", "quantity": 1, "rate": 0.1},
			{"description": "B", "quantity": 1, "rate": 0.2}
		],
		"tax_rate": 10,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(30) || totals.Tax != Money(3) || totals.Total != Money(33) {
		t.Fatalf("totals = %+v, want subtotal 30, tax 3, total 33", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.SubtotalText != "0,30 $" || view.TaxText != "0,03 $" || view.TotalText != "0,33 $" {
		t.Fatalf("formatted totals = %q, %q, %q", view.SubtotalText, view.TaxText, view.TotalText)
	}
}

func TestMoneyPrecisionThreeDecimalPlaces(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-002",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Fractional amount", "quantity": 1, "rate": 1.2345}
		],
		"tax_rate": 12.5,
		"money": {
			"symbol": "KWD",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": ",",
			"decimal_separator": ".",
			"precision": 3
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(1235) || totals.Tax != Money(154) || totals.Total != Money(1389) {
		t.Fatalf("totals = %+v, want subtotal 1235, tax 154, total 1389", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.SubtotalText != "1.235 KWD" || view.TaxText != "0.154 KWD" || view.TotalText != "1.389 KWD" {
		t.Fatalf("formatted totals = %q, %q, %q", view.SubtotalText, view.TaxText, view.TotalText)
	}
	if view.TaxLabel != "Tax (12.5%):" {
		t.Fatalf("TaxLabel = %q, want %q", view.TaxLabel, "Tax (12.5%):")
	}
}

func TestRateIsRoundedBeforeLineAmountWhenTooPrecise(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-005",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Rounded rate", "quantity": 3, "rate": 1.239}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(372) {
		t.Fatalf("total = %d, want 372", totals.Total)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.Items[0].Rate != "1,24 $" || view.Items[0].Amount != "3,72 $" {
		t.Fatalf("rate/amount = %q/%q, want %q/%q", view.Items[0].Rate, view.Items[0].Amount, "1,24 $", "3,72 $")
	}

	warnings := doc.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one warning", warnings)
	}
	if !strings.Contains(warnings[0], "using rounded rate 1,24 $ for calculation and display") {
		t.Fatalf("warning = %q, want rounded calculation warning", warnings[0])
	}
}

func TestRateRoundingBoundaries(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-014",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Round down", "quantity": 1, "rate": 1.234},
			{"description": "Round up", "quantity": 1, "rate": 1.235}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(247) || totals.Total != Money(247) {
		t.Fatalf("totals = %+v, want subtotal and total 247", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.Items[0].Rate != "1,23 $" || view.Items[0].Amount != "1,23 $" {
		t.Fatalf("first item = %+v, want rate and amount 1,23 $", view.Items[0])
	}
	if view.Items[1].Rate != "1,24 $" || view.Items[1].Amount != "1,24 $" {
		t.Fatalf("second item = %+v, want rate and amount 1,24 $", view.Items[1])
	}
}

func TestRateWarningWithExplicitAmountDoesNotClaimCalculation(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-006",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Explicit amount", "quantity": 3, "rate": 1.239, "amount": 10}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	warnings := doc.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one warning", warnings)
	}
	if !strings.Contains(warnings[0], "displaying rounded rate 1,24 $; explicit amount is unchanged") {
		t.Fatalf("warning = %q, want explicit amount warning", warnings[0])
	}
}

func TestDecimalTaxRateUsesFixedPointSubtotal(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-015",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Taxable", "quantity": 1, "rate": 100}
		],
		"tax_rate": 8.875,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(10000) || totals.Tax != Money(888) || totals.Total != Money(10888) {
		t.Fatalf("totals = %+v, want subtotal 10000, tax 888, total 10888", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.TaxLabel != "Tax (8.875%):" {
		t.Fatalf("TaxLabel = %q, want %q", view.TaxLabel, "Tax (8.875%):")
	}
}

func TestFractionalQuantityUsesRoundedRate(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-008",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Fractional quantity", "quantity": 1.5, "rate": 10.005}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(1502) || totals.Total != Money(1502) {
		t.Fatalf("totals = %+v, want subtotal and total 1502", totals)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.Items[0].Quantity != "1.5" || view.Items[0].Rate != "10,01 $" || view.Items[0].Amount != "15,02 $" {
		t.Fatalf("item = %+v, want quantity 1.5, rate 10,01 $, amount 15,02 $", view.Items[0])
	}
}

func TestMoneyPrecisionDoesNotRoundQuantityDisplay(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-016",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Precise quantity", "quantity": 1.2345, "rate": 10}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.Items[0].Quantity != "1.2345" {
		t.Fatalf("quantity = %q, want %q", view.Items[0].Quantity, "1.2345")
	}
}

func TestMoneySymbolPositionIsValidated(t *testing.T) {
	_, err := LoadJSON(strings.NewReader(`{
		"invoice_number": "T-018",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Service", "quantity": 1, "rate": 10}
		],
		"money": {
			"symbol_position": "middle"
		}
	}`))
	if err == nil {
		t.Fatal("LoadJSON succeeded with invalid money.symbol_position")
	}
	if !strings.Contains(err.Error(), `money.symbol_position must be "prefix" or "suffix"`) {
		t.Fatalf("error = %v, want symbol_position validation error", err)
	}
}

func TestMoneySymbolPositionIsCaseInsensitive(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-019",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Service", "quantity": 1, "rate": 10}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "PREFIX",
			"symbol_separator": "",
			"thousands_separator": ",",
			"decimal_separator": ".",
			"precision": 2
		}
	}`)

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.TotalText != "$10.00" {
		t.Fatalf("TotalText = %q, want %q", view.TotalText, "$10.00")
	}
}

func TestFractionalQuantityRoundsLineAmountHalfUp(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-009",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Partial units", "quantity": 2.25, "rate": 19.99}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(4498) {
		t.Fatalf("total = %d, want 4498", totals.Total)
	}
}

func TestSubtotalSumsRoundedLineAmounts(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-010",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "A", "quantity": 0.333, "rate": 1},
			{"description": "B", "quantity": 0.333, "rate": 1},
			{"description": "C", "quantity": 0.333, "rate": 1}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(99) || totals.Total != Money(99) {
		t.Fatalf("totals = %+v, want subtotal and total 99", totals)
	}
}

func TestTaxRoundsFromFixedPointSubtotal(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-011",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Small amount", "quantity": 1, "rate": 0.05}
		],
		"tax_rate": 10,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Subtotal != Money(5) || totals.Tax != Money(1) || totals.Total != Money(6) {
		t.Fatalf("totals = %+v, want subtotal 5, tax 1, total 6", totals)
	}
}

func TestExponentNotationDecimalsCalculateExactly(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-012",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Exponent notation", "quantity": 2.5e0, "rate": 4e-1}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(100) {
		t.Fatalf("total = %d, want 100", totals.Total)
	}
}

func TestPrecisionZeroWithFractionalQuantity(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-013",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Whole currency partial units", "quantity": 1.5, "rate": 11.5}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "JPY",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": ",",
			"decimal_separator": ".",
			"precision": 0
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(18) {
		t.Fatalf("total = %d, want 18", totals.Total)
	}
}

func TestMoneyPrecisionZeroIsSupported(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-003",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Zero precision", "quantity": 1, "rate": 12.5}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "JPY",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": ",",
			"decimal_separator": ".",
			"precision": 0
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(13) {
		t.Fatalf("total = %d, want 13", totals.Total)
	}

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	if view.TotalText != "13 JPY" {
		t.Fatalf("TotalText = %q, want %q", view.TotalText, "13 JPY")
	}
}

func TestExplicitAmountUsesMoneyPrecision(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-004",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Explicit amount", "quantity": 99, "rate": 99, "amount": 10.005}
		],
		"tax_rate": 0,
		"money": {
			"symbol": "$",
			"symbol_position": "suffix",
			"symbol_separator": " ",
			"thousands_separator": " ",
			"decimal_separator": ",",
			"precision": 2
		}
	}`)

	totals, err := doc.Totals()
	if err != nil {
		t.Fatal(err)
	}
	if totals.Total != Money(1001) {
		t.Fatalf("total = %d, want 1001", totals.Total)
	}
}

func TestPartiesUseTitleAndArbitraryLines(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-017",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {
			"title": "Seller Title",
			"lines": ["Tax ID: 123", "  ", "custom seller line"]
		},
		"bill_to": {
			"title": "Buyer Title",
			"lines": ["buyer@example.com", "custom buyer line"]
		},
		"items": [
			{"description": "Service", "quantity": 1, "rate": 10}
		],
		"tax_rate": 0
	}`)

	view, err := doc.MakeView()
	if err != nil {
		t.Fatal(err)
	}
	assertStringSlice(t, view.SellerLines, []string{"Seller Title", "Tax ID: 123", "custom seller line"})
	assertStringSlice(t, view.BillToLines, []string{"Buyer Title", "buyer@example.com", "custom buyer line"})
}

func loadTestDocument(t *testing.T, input string) *Document {
	t.Helper()
	doc, err := LoadJSON(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func assertStringSlice(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slice = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slice = %#v, want %#v", got, want)
		}
	}
}
