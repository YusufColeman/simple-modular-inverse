package simplemodularinverse

import (
	"errors"
	"math/big"
)

// ErrNoInverse is returned when the modular inverse does not exist.
var ErrNoInverse = errors.New("simplemodularinverse: no modular inverse exists")

// Inverse returns the modular multiplicative inverse of a modulo m.
//
// The inverse x satisfies (a * x) mod m == 1, with 0 <= x < m.
// It returns ErrNoInverse if gcd(a, m) != 1.
//
// The implementation uses the extended Euclidean algorithm. The result is
// always normalized to the range [0, m), which is the canonical representative
// of the inverse class.
func Inverse(a, m *big.Int) (*big.Int, error) {
	if m == nil || m.Sign() <= 0 {
		return nil, ErrNoInverse
	}
	if a == nil {
		a = new(big.Int)
	}

	// Work on copies so the caller's values are not mutated.
	g := new(big.Int).GCD(nil, nil, a, m)
	if g.Cmp(big.NewInt(1)) != 0 {
		return nil, ErrNoInverse
	}

	// big.Int.ModInverse panics if the inverse does not exist, but we already
	// checked gcd == 1. It returns a value in [0, m).
	inv := new(big.Int).ModInverse(a, m)
	if inv == nil {
		return nil, ErrNoInverse
	}
	return inv, nil
}

// CRT solves the system of congruences x ≡ residues[i] (mod moduli[i]).
//
// All moduli must be positive and pairwise coprime. The returned solution is
// the unique x in [0, M) where M is the product of the moduli. If the moduli
// are not pairwise coprime, or if any modulus is not positive, CRT returns
// an error.
//
// This implementation uses the incremental Garner algorithm: it builds the
// solution one congruence at a time, which avoids computing the full product
// up front and keeps intermediate values small.
func CRT(residues, moduli []*big.Int) (*big.Int, error) {
	if len(residues) != len(moduli) {
		return nil, errors.New("simplemodularinverse: residues and moduli must have the same length")
	}
	if len(residues) == 0 {
		return nil, errors.New("simplemodularinverse: need at least one congruence")
	}

	// Validate moduli and start with the first congruence.
	x := new(big.Int).Set(residues[0])
	m := new(big.Int).Set(moduli[0])
	if m.Sign() <= 0 {
		return nil, errors.New("simplemodularinverse: moduli must be positive")
	}
	x.Mod(x, m)

	for i := 1; i < len(moduli); i++ {
		mi := moduli[i]
		if mi == nil || mi.Sign() <= 0 {
			return nil, errors.New("simplemodularinverse: moduli must be positive")
		}

		// Check coprimality with the accumulated modulus.
		g := new(big.Int).GCD(nil, nil, m, mi)
		if g.Cmp(big.NewInt(1)) != 0 {
			return nil, errors.New("simplemodularinverse: moduli must be pairwise coprime")
		}

		// Solve x + m*t ≡ residues[i] (mod mi) for t.
		// t ≡ (residues[i] - x) * m^{-1} (mod mi)
		diff := new(big.Int).Sub(residues[i], x)
		diff.Mod(diff, mi)

		inv := new(big.Int).ModInverse(m, mi)
		if inv == nil {
			// Should not happen because we checked coprimality, but guard anyway.
			return nil, errors.New("simplemodularinverse: moduli must be pairwise coprime")
		}

		t := new(big.Int).Mul(diff, inv)
		t.Mod(t, mi)

		// x += m * t; m *= mi
		x.Add(x, new(big.Int).Mul(m, t))
		m.Mul(m, mi)
		x.Mod(x, m)
	}

	return x, nil
}
