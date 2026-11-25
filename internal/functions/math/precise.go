package math

import "math"

// The elementary functions of the standard library may be off by one unit in
// the last place, where BigQuery's are the nearest FLOAT64 in all but rare
// cases. The functions below work with pairs of FLOAT64s, the second of which
// holds what the first lacks.
type pair struct{ hi, lo float64 }

var (
	ln2  = pair{0.6931471805599453, 2.319046813846299616e-17}
	ln10 = pair{2.302585092994046, -2.170756223382249351e-16}
)

func (a pair) value() float64 { return a.hi + a.lo }

func quickSum(hi, lo float64) pair {
	s := hi + lo
	return pair{s, lo - (s - hi)}
}

func (a pair) add(b pair) pair {
	s := a.hi + b.hi
	v := s - a.hi
	e := (a.hi - (s - v)) + (b.hi - v)
	return quickSum(s, e+a.lo+b.lo)
}

func (a pair) mul(b pair) pair {
	p := a.hi * b.hi
	e := math.FMA(a.hi, b.hi, -p)
	return quickSum(p, e+(a.hi*b.lo+a.lo*b.hi))
}

func (a pair) div(b pair) pair {
	q := a.hi / b.hi
	r := a.add(b.mul(pair{-q, 0}))
	return quickSum(q, r.value()/b.hi)
}

func (a pair) scale(exponent int) pair {
	return pair{math.Ldexp(a.hi, exponent), math.Ldexp(a.lo, exponent)}
}

// expPair returns e^a as a fraction and the power of two to scale it by.
func expPair(a pair) (pair, int) {
	const halvings = 9
	k := math.Round(a.hi / math.Ln2)
	r := a.add(ln2.mul(pair{-k, 0})).scale(-halvings)
	// Taylor series of e^r - 1
	term, sum := r, r
	for i := 2.0; i <= 8; i++ {
		term = term.mul(r).div(pair{i, 0})
		sum = sum.add(term)
	}
	for range halvings {
		sum = sum.scale(1).add(sum.mul(sum))
	}
	return sum.add(pair{1, 0}), int(k)
}

// lnPair returns the natural logarithm of a positive finite number.
func lnPair(x float64) pair {
	fraction, exponent := math.Frexp(x)
	if fraction < math.Sqrt2/2 {
		fraction, exponent = 2*fraction, exponent-1
	}
	y := pair{math.Log(fraction), 0}
	// one step of Newton's method
	inverse, k := expPair(pair{-y.hi, 0})
	y = y.add(inverse.scale(k).mul(pair{fraction, 0}).add(pair{-1, 0}))
	return ln2.mul(pair{float64(exponent), 0}).add(y)
}

func isPositiveFinite(x float64) bool { return x > 0 && !math.IsInf(x, 1) }

// nearExtreme reports results that a pair cannot hold: subnormal or infinite
// ones, or those that come close.
func nearExtreme(result float64) bool {
	m := math.Abs(result)
	return !(m > 1e-290 && m < 1e300)
}

func exp(x float64) float64 {
	rough := math.Exp(x)
	if nearExtreme(rough) {
		return rough
	}
	e, k := expPair(pair{x, 0})
	return math.Ldexp(e.value(), k)
}

func ln(x float64) float64 {
	if !isPositiveFinite(x) {
		return math.Log(x)
	}
	return lnPair(x).value()
}

func log10(x float64) float64 {
	if !isPositiveFinite(x) {
		return math.Log10(x)
	}
	return lnPair(x).div(ln10).value()
}

func pow(x, y float64) float64 {
	rough := math.Pow(x, y)
	if nearExtreme(rough) || x == 0 || math.IsInf(x, 0) || math.IsInf(y, 0) || rough == 1 && y == 0 {
		return rough
	}
	e, k := expPair(lnPair(math.Abs(x)).mul(pair{y, 0}))
	return math.Copysign(math.Ldexp(e.value(), k), rough)
}
