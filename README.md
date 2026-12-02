# simple-modular-inverse

Computes modular multiplicative inverses and Chinese remainder theorem solutions over big integers.

```go
package main

import (
	"fmt"
	"math/big"

	smi "github.com/example/simple-modular-inverse"
)

func main() {
	// Modular inverse: 3 * 4 ≡ 1 (mod 11)
	inv, err := smi.Inverse(big.NewInt(3), big.NewInt(11))
	if err != nil {
		panic(err)
	}
	fmt.Println(inv) // 4

	// CRT: solve x ≡ 2 (mod 3), x ≡ 3 (mod 5), x ≡ 2 (mod 7)
	x, err := smi.CRT(
		[]*big.Int{big.NewInt(2), big.NewInt(3), big.NewInt(2)},
		[]*big.Int{big.NewInt(3), big.NewInt(5), big.NewInt(7)},
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(x) // 23
}
```

## Why this exists

Go's `math/big` provides `ModInverse` on `*big.Int`, but it panics when the inverse does not exist, and it offers no CRT helper. This library wraps those primitives in functions that return errors instead of panicking, and it adds an incremental CRT solver that checks coprimality as it goes.

The trade-off: `Inverse` and `CRT` return `(*big.Int, error)` rather than panicking, so callers must handle the error path. That is deliberate — modular arithmetic is often used with user-supplied moduli, and a panic is the wrong failure mode there.

## The awkward edge

`CRT` requires the moduli to be pairwise coprime. If they are not, it returns an error rather than attempting a generalized solution. The error message does not tell you which pair failed; you will need to check coprimality yourself if you need that detail.
