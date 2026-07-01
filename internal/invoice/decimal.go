package invoice

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type Decimal struct {
	coeff *big.Int
	scale int
}

func DecimalFromInt(v int64) Decimal {
	return Decimal{coeff: big.NewInt(v)}
}

func MustParseDecimal(s string) Decimal {
	d, err := ParseDecimal(s)
	if err != nil {
		panic(err)
	}
	return d
}

func ParseDecimal(s string) (Decimal, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Decimal{}, fmt.Errorf("empty decimal")
	}

	sign := 1
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	if s == "" {
		return Decimal{}, fmt.Errorf("invalid decimal")
	}

	exp := 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		parsedExp, err := strconv.Atoi(s[i+1:])
		if err != nil {
			return Decimal{}, fmt.Errorf("invalid decimal exponent")
		}
		exp = parsedExp
		s = s[:i]
		if s == "" {
			return Decimal{}, fmt.Errorf("invalid decimal")
		}
	}

	if strings.Count(s, ".") > 1 {
		return Decimal{}, fmt.Errorf("invalid decimal")
	}

	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	if intPart == "" && fracPart == "" {
		return Decimal{}, fmt.Errorf("invalid decimal")
	}
	if !allDigits(intPart) || !allDigits(fracPart) {
		return Decimal{}, fmt.Errorf("invalid decimal")
	}

	scale := len(fracPart) - exp
	digits := strings.TrimLeft(intPart+fracPart, "0")
	if digits == "" {
		return Decimal{}, nil
	}

	coeff := new(big.Int)
	if _, ok := coeff.SetString(digits, 10); !ok {
		return Decimal{}, fmt.Errorf("invalid decimal")
	}
	if scale < 0 {
		coeff.Mul(coeff, pow10Big(-scale))
		scale = 0
	}
	if sign < 0 {
		coeff.Neg(coeff)
	}
	return Decimal{coeff: coeff, scale: scale}.normalized(), nil
}

func (d Decimal) Sign() int {
	if d.coeff == nil {
		return 0
	}
	return d.coeff.Sign()
}

func (d Decimal) FractionalDigits() int {
	return d.normalized().scale
}

func (d Decimal) Round(maxScale int) Decimal {
	if maxScale < 0 {
		maxScale = 0
	}
	d = d.normalized()
	if d.coeff == nil || d.coeff.Sign() == 0 || d.scale <= maxScale {
		return d
	}

	divisor := pow10Big(d.scale - maxScale)
	coeff := new(big.Int).Set(d.coeff)
	negative := coeff.Sign() < 0
	if negative {
		coeff.Abs(coeff)
	}
	q, rem := new(big.Int).QuoRem(coeff, divisor, new(big.Int))
	if new(big.Int).Mul(rem, big.NewInt(2)).Cmp(divisor) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if negative {
		q.Neg(q)
	}
	return Decimal{coeff: q, scale: maxScale}.normalized()
}

func (d Decimal) Rat() *big.Rat {
	if d.coeff == nil || d.coeff.Sign() == 0 {
		return new(big.Rat)
	}
	return new(big.Rat).SetFrac(new(big.Int).Set(d.coeff), pow10Big(d.scale))
}

func (d Decimal) String() string {
	d = d.normalized()
	if d.coeff == nil || d.coeff.Sign() == 0 {
		return "0"
	}

	sign := ""
	abs := new(big.Int).Set(d.coeff)
	if abs.Sign() < 0 {
		sign = "-"
		abs.Abs(abs)
	}

	digits := abs.String()
	if d.scale == 0 {
		return sign + digits
	}
	if len(digits) <= d.scale {
		return sign + "0." + strings.Repeat("0", d.scale-len(digits)) + digits
	}
	cut := len(digits) - d.scale
	return sign + digits[:cut] + "." + digits[cut:]
}

func (d Decimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *Decimal) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*d = Decimal{}
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var quoted string
		if err := json.Unmarshal(data, &quoted); err != nil {
			return err
		}
		s = quoted
	}
	parsed, err := ParseDecimal(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func (d Decimal) normalized() Decimal {
	if d.coeff == nil || d.coeff.Sign() == 0 {
		return Decimal{}
	}
	coeff := new(big.Int).Set(d.coeff)
	ten := big.NewInt(10)
	zero := new(big.Int)
	for d.scale > 0 {
		q, r := new(big.Int).QuoRem(coeff, ten, new(big.Int))
		if r.Cmp(zero) != 0 {
			break
		}
		coeff = q
		d.scale--
	}
	return Decimal{coeff: coeff, scale: d.scale}
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func pow10Big(exp int) *big.Int {
	if exp <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exp)), nil)
}
