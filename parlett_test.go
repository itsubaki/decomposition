package decomposition_test

import (
	"fmt"
	"math/cmplx"

	"github.com/itsubaki/decomposition"
	"github.com/itsubaki/decomposition/matrix"
)

func ExampleParlett() {
	pow := func(p complex128) (decomposition.ParlettF, decomposition.ParlettF) {
		return func(z complex128) complex128 {
				return cmplx.Pow(z, p)
			}, func(z complex128) complex128 {
				return p * cmplx.Pow(z, p-1)
			}
	}

	t := matrix.New(
		[]complex128{2, 2, 3},
		[]complex128{0, 2, 5},
		[]complex128{0, 0, 3},
	)

	f, df := pow(2)
	t2 := decomposition.Parlett(t, f, df)
	fmt.Println(t2.Equal(matrix.MatMul(t, t)))

	// Output:
	// true
}
