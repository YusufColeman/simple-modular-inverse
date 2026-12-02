package simplemodularinverse

import (
	"errors"
	"math/big"
	"testing"
)

func bi(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("invalid integer literal: " + s)
	}
	return v
}

func TestInverseBasic(t *testing.T) {
	cases := []struct {
		a, m, want string
	}{
		{"3", "11", "4"},
		{"10", "17", "12"},
		{"1", "7", "1"},
		{"2", "5", "3"},
		{"17", "3120", "2753"},
	}
	for _, tc := range cases {
		got, err := Inverse(bi(tc.a), bi(tc.m))
		if err != nil {
			t.Fatalf("Inverse(%s, %s) error: %v", tc.a, tc.m, err)
		}
		if got.Cmp(bi(tc.want)) != 0 {
			t.Errorf("Inverse(%s, %s) = %s, want %s", tc.a, tc.m, got, tc.want)
		}
	}
}

func TestInverseNegativeA(t *testing.T) {
	// -3 mod 11 is 8, and 8*7 = 56 ≡ 1 mod 11, so inverse is 7.
	got, err := Inverse(bi("-3"), bi("11"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Cmp(bi("7")) != 0 {
		t.Errorf("Inverse(-3, 11) = %s, want 7", got)
	}
}

func TestInverseNoInverse(t *testing.T) {
	// gcd(6, 9) = 3, so no inverse exists.
	_, err := Inverse(bi("6"), bi("9"))
	if !errors.Is(err, ErrNoInverse) {
		t.Fatalf("Inverse(6, 9) error = %v, want ErrNoInverse", err)
	}
}

func TestInverseZeroModulus(t *testing.T) {
	_, err := Inverse(bi("3"), bi("0"))
	if !errors.Is(err, ErrNoInverse) {
		t.Fatalf("Inverse(3, 0) error = %v, want ErrNoInverse", err)
	}
}

func TestInverseNormalizes(t *testing.T) {
	// Inverse of 3 mod 11 is 4, but check a case where the raw extended
	// Euclid result could be negative without normalization.
	got, err := Inverse(bi("5"), bi("13"))
	if err != nil {
		t.Fatal(err)
	}
	// 5*8 = 40 = 3*13 + 1
	if got.Cmp(bi("8")) != 0 {
		t.Errorf("Inverse(5, 13) = %s, want 8", got)
	}
}

func TestCRTBasic(t *testing.T) {
	// x ≡ 2 (mod 3), x ≡ 3 (mod 5), x ≡ 2 (mod 7) -> x = 23
	res, err := CRT([]*big.Int{bi("2"), bi("3"), bi("2")}, []*big.Int{bi("3"), bi("5"), bi("7")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cmp(bi("23")) != 0 {
		t.Errorf("CRT = %s, want 23", res)
	}
}

func TestCRTSingle(t *testing.T) {
	res, err := CRT([]*big.Int{bi("5")}, []*big.Int{bi("7")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cmp(bi("5")) != 0 {
		t.Errorf("CRT single = %s, want 5", res)
	}
}

func TestCRTNonCoprime(t *testing.T) {
	_, err := CRT([]*big.Int{bi("1"), bi("2")}, []*big.Int{bi("4"), bi("6")})
	if err == nil {
		t.Fatal("expected error for non-coprime moduli")
	}
}

func TestCRTLengthMismatch(t *testing.T) {
	_, err := CRT([]*big.Int{bi("1")}, []*big.Int{bi("2"), bi("3")})
	if err == nil {
		t.Fatal("expected error for mismatched lengths")
	}
}

func TestCRTEmpty(t *testing.T) {
	_, err := CRT(nil, nil)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestCRTNormalizesResidues(t *testing.T) {
	// Negative residue should be normalized: -1 mod 5 == 4.
	res, err := CRT([]*big.Int{bi("-1")}, []*big.Int{bi("5")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cmp(bi("4")) != 0 {
		t.Errorf("CRT(-1 mod 5) = %s, want 4", res)
	}
}

func TestCRTLarge(t *testing.T) {
	// A classic example with large pairwise coprime moduli.
	res, err := CRT(
		[]*big.Int{bi("2"), bi("3"), bi("2")},
		[]*big.Int{bi("1000000007"), bi("1000000009"), bi("1000000033")},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Verify the result satisfies each congruence.
	mods := []*big.Int{bi("1000000007"), bi("1000000009"), bi("1000000033")}
	ress := []*big.Int{bi("2"), bi("3"), bi("2")}
	for i, m := range mods {
		check := new(big.Int).Mod(res, m)
		if check.Cmp(ress[i]) != 0 {
			t.Errorf("CRT result %s mod %s = %s, want %s", res, m, check, ress[i])
		}
	}
}
