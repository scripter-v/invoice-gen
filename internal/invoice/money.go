package invoice

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

const (
	defaultMoneyPrecision = 2
	maxMoneyPrecision     = 9
)

type Money int64

type MoneyFormat struct {
	Symbol             string `json:"symbol,omitempty"`
	SymbolPosition     string `json:"symbol_position,omitempty"`
	SymbolSeparator    string `json:"symbol_separator,omitempty"`
	ThousandsSeparator string `json:"thousands_separator,omitempty"`
	DecimalSeparator   string `json:"decimal_separator,omitempty"`
	Precision          *int   `json:"precision,omitempty"`
}

func MoneyPrecision(v int) *int {
	return &v
}

func (m MoneyFormat) withDefaults() MoneyFormat {
	if m.Symbol == "" {
		m.Symbol = "$"
	}
	if m.SymbolPosition == "" {
		m.SymbolPosition = "suffix"
	}
	m.SymbolPosition = strings.ToLower(strings.TrimSpace(m.SymbolPosition))
	if m.ThousandsSeparator == "" {
		m.ThousandsSeparator = " "
	}
	if m.DecimalSeparator == "" {
		m.DecimalSeparator = ","
	}
	if m.Precision == nil {
		m.Precision = MoneyPrecision(defaultMoneyPrecision)
	}
	if m.SymbolSeparator == "" && m.SymbolPosition == "suffix" {
		m.SymbolSeparator = " "
	}
	return m
}

func (m MoneyFormat) validate() error {
	precision := m.precision()
	if precision < 0 || precision > maxMoneyPrecision {
		return fmt.Errorf("money.precision must be between 0 and %d", maxMoneyPrecision)
	}
	if m.SymbolPosition != "prefix" && m.SymbolPosition != "suffix" {
		return fmt.Errorf(`money.symbol_position must be "prefix" or "suffix"`)
	}
	return nil
}

func (m MoneyFormat) Format(v Money) string {
	m = m.withDefaults()
	units := int64(v)
	sign := ""
	if units < 0 {
		sign = "-"
		units = -units
	}

	precision := m.precision()
	factor := m.minorFactor()
	integer := strconv.FormatInt(units/factor, 10)
	integer = groupThousands(integer, m.ThousandsSeparator)

	decimal := ""
	if precision > 0 {
		decimal = m.DecimalSeparator + fmt.Sprintf("%0*d", precision, units%factor)
	}

	number := sign + integer + decimal
	if m.SymbolPosition == "prefix" {
		return m.Symbol + m.SymbolSeparator + number
	}
	return number + m.SymbolSeparator + m.Symbol
}

func (m MoneyFormat) MoneyFromDecimal(v Decimal) (Money, error) {
	m = m.withDefaults()
	if err := m.validate(); err != nil {
		return 0, err
	}
	return m.moneyFromRat(v.Rat())
}

func (m MoneyFormat) RateMoney(rate Decimal) (Money, error) {
	m = m.withDefaults()
	if err := m.validate(); err != nil {
		return 0, err
	}
	return m.moneyFromRat(m.roundedRate(rate).Rat())
}

func (m MoneyFormat) LineAmount(item Item) (Money, error) {
	m = m.withDefaults()
	if err := m.validate(); err != nil {
		return 0, err
	}
	if item.Amount != nil {
		return m.moneyFromRat(item.Amount.Rat())
	}
	rate, err := m.RateMoney(item.Rate)
	if err != nil {
		return 0, err
	}
	r := item.Quantity.Rat()
	r.Mul(r, big.NewRat(int64(rate), 1))
	units, err := roundRatToInt64(r)
	if err != nil {
		return 0, fmt.Errorf("line amount overflows supported range: %w", err)
	}
	return Money(units), nil
}

func (m MoneyFormat) TaxAmount(subtotal Money, taxRate Decimal) (Money, error) {
	m = m.withDefaults()
	if err := m.validate(); err != nil {
		return 0, err
	}
	r := taxRate.Rat()
	r.Mul(r, big.NewRat(int64(subtotal), 100))
	units, err := roundRatToInt64(r)
	if err != nil {
		return 0, fmt.Errorf("tax amount overflows supported range: %w", err)
	}
	return Money(units), nil
}

func (m MoneyFormat) moneyFromRat(r *big.Rat) (Money, error) {
	r.Mul(r, big.NewRat(m.minorFactor(), 1))
	units, err := roundRatToInt64(r)
	if err != nil {
		return 0, fmt.Errorf("money amount overflows supported range: %w", err)
	}
	return Money(units), nil
}

func (m MoneyFormat) precision() int {
	if m.Precision == nil {
		return defaultMoneyPrecision
	}
	return *m.Precision
}

func (m MoneyFormat) roundedRate(rate Decimal) Decimal {
	return rate.Round(m.precision())
}

func (m MoneyFormat) minorFactor() int64 {
	factor := int64(1)
	for range m.precision() {
		factor *= 10
	}
	return factor
}

func addMoney(a, b Money) (Money, error) {
	if (b > 0 && a > Money(maxInt64-int64(b))) || (b < 0 && a < Money(minInt64-int64(b))) {
		return 0, fmt.Errorf("money total overflows supported range")
	}
	return a + b, nil
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	num := new(big.Int).Set(r.Num())
	den := new(big.Int).Set(r.Denom())
	negative := num.Sign() < 0
	if negative {
		num.Abs(num)
	}

	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if new(big.Int).Mul(rem, big.NewInt(2)).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if negative {
		q.Neg(q)
	}
	if !q.IsInt64() {
		return 0, fmt.Errorf("rounded value does not fit int64")
	}
	return q.Int64(), nil
}

func groupThousands(s, sep string) string {
	if len(s) <= 3 || sep == "" {
		return s
	}
	var b strings.Builder
	prefix := len(s) % 3
	if prefix == 0 {
		prefix = 3
	}
	b.WriteString(s[:prefix])
	for i := prefix; i < len(s); i += 3 {
		b.WriteString(sep)
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

const (
	maxInt64 = int64(^uint64(0) >> 1)
	minInt64 = -maxInt64 - 1
)
