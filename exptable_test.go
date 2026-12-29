package exptable

import (
	"math/big"
	"math/rand"
	"os"
	"testing"
)

var (
	rnd *rand.Rand
)

func TestTableComputeRandom(t *testing.T) {
	var b, m, max big.Int
	for i := 2; i < 10; i++ {
		max.SetUint64(1)
		max.Lsh(&max, 1<<uint(i))
		m.Rand(rnd, &max)
		b.Rand(rnd, &m)
		testTableCompute(t, &b, &m, 100)
	}
}

func TestTableCompute1307_4425(t *testing.T) {
	var l, m, b big.Int
	l.SetUint64(4425)
	m.SetUint64(1)
	m.Lsh(&m, 1307)
	m.Sub(&m, &l)
	b.SetUint64(2)
	testTableCompute(t, &b, &m, 100)
}

func TestTableCompute4682_190265(t *testing.T) {
	var l, m, b big.Int
	l.SetUint64(190265)
	m.SetUint64(1)
	m.Lsh(&m, 4682)
	m.Sub(&m, &l)
	b.SetUint64(2)
	testTableCompute(t, &b, &m, 10)
}

// Returns a modulus of the form 2^b-c for small c and one that is not.
func testModuli() (special, generic *big.Int) {
	one := big.NewInt(1)
	special = new(big.Int).Lsh(one, 127)
	special.Sub(special, one)
	generic = new(big.Int).Lsh(one, 200)
	generic.Add(generic, big.NewInt(235))
	return
}

func checkExp(t *testing.T, table *Table, b, s, m *big.Int) {
	t.Helper()
	var r, want big.Int
	want.Exp(b, s, m)
	if ret := table.Exp(&r, s); ret != &r {
		t.Fatalf("%v^%v mod %v: Exp returned %v instead of r", b, s, m, ret)
	}
	if r.Cmp(&want) != 0 {
		t.Fatalf("%v^%v mod %v = %v != %v", b, s, m, &want, &r)
	}
}

func TestExpAliased(t *testing.T) {
	special, generic := testModuli()
	b := big.NewInt(3)
	for _, m := range []*big.Int{special, generic} {
		var table Table
		var want big.Int
		table.Compute(b, m, 4)
		x := big.NewInt(123456789)
		want.Exp(b, x, m)
		table.Exp(x, x)
		if x.Cmp(&want) != 0 {
			t.Fatalf("modulus %v: got %v, want %v", m, x, &want)
		}
	}
}

func TestComputeReusedTable(t *testing.T) {
	special, generic := testModuli()
	s := big.NewInt(123456789)
	var table Table
	for i, m := range []*big.Int{special, generic, special} {
		b := big.NewInt(int64(3 + i))
		table.Compute(b, m, 4)
		checkExp(t, &table, b, s, m)
	}
}

func TestExpExponentRange(t *testing.T) {
	special, generic := testModuli()
	one := big.NewInt(1)
	b := big.NewInt(3)
	for _, m := range []*big.Int{special, generic} {
		for _, w := range []uint{1, 4, 7} {
			var table Table
			table.Compute(b, m, w)

			// Around the point where the table no longer covers the exponent.
			for i := m.BitLen() - 1; i < m.BitLen()+10; i++ {
				s := new(big.Int).Lsh(one, uint(i))
				checkExp(t, &table, b, s, m)
				checkExp(t, &table, b, new(big.Int).Neg(s), m)
				s.Sub(s, one)
				checkExp(t, &table, b, s, m)
				checkExp(t, &table, b, new(big.Int).Neg(s), m)
			}
			for _, s := range []int64{0, -1, -5} {
				checkExp(t, &table, b, big.NewInt(s), m)
			}
		}
	}
}

func TestExpModulusOne(t *testing.T) {
	var table Table
	b, m := big.NewInt(3), big.NewInt(1)
	table.Compute(b, m, 4)
	for _, s := range []int64{-100, -1, 0, 1, 100} {
		checkExp(t, &table, b, big.NewInt(s), m)
	}
}

func TestExpNoInverse(t *testing.T) {
	var table Table
	table.Compute(big.NewInt(2), big.NewInt(100), 4)
	// The second exponent is too wide for the table.
	for _, s := range []int64{-1, -1000000} {
		r := big.NewInt(42)
		if ret := table.Exp(r, big.NewInt(s)); ret != nil {
			t.Fatalf("s=%v: got %v, want nil", s, ret)
		}
		if r.Int64() != 42 {
			t.Fatalf("s=%v: r changed to %v", s, r)
		}
	}
}

func testTableCompute(t *testing.T, b, m *big.Int, nIters int) {
	var table Table
	table.Compute(b, m, 4)

	for i := 0; i < nIters; i++ {
		var s, r1, r2 big.Int
		s.Rand(rnd, m)
		table.Exp(&r1, &s)
		r2.Exp(b, &s, m)
		if r1.Cmp(&r2) != 0 {
			t.Fatalf("%v^%v mod  %v = %v != %v", b, &s, m, &r2, &r1)
		}
	}
}

func BenchmarkTableExp2BmC_w8(b *testing.B) { benchmarkTableExp2BmC(b, 8) }
func BenchmarkTableExp2BmC_w7(b *testing.B) { benchmarkTableExp2BmC(b, 7) }
func BenchmarkTableExp2BmC_w6(b *testing.B) { benchmarkTableExp2BmC(b, 6) }
func BenchmarkTableExp2BmC_w5(b *testing.B) { benchmarkTableExp2BmC(b, 5) }
func BenchmarkTableExp2BmC_w4(b *testing.B) { benchmarkTableExp2BmC(b, 4) }
func BenchmarkTableExp2BmC_w3(b *testing.B) { benchmarkTableExp2BmC(b, 3) }
func BenchmarkTableExp2BmC_w2(b *testing.B) { benchmarkTableExp2BmC(b, 2) }
func BenchmarkTableExp2BmC_w1(b *testing.B) { benchmarkTableExp2BmC(b, 1) }

func BenchmarkTableExp_w8(b *testing.B) { benchmarkTableExp(b, 8) }
func BenchmarkTableExp_w7(b *testing.B) { benchmarkTableExp(b, 7) }
func BenchmarkTableExp_w6(b *testing.B) { benchmarkTableExp(b, 6) }
func BenchmarkTableExp_w5(b *testing.B) { benchmarkTableExp(b, 5) }
func BenchmarkTableExp_w4(b *testing.B) { benchmarkTableExp(b, 4) }
func BenchmarkTableExp_w3(b *testing.B) { benchmarkTableExp(b, 3) }
func BenchmarkTableExp_w2(b *testing.B) { benchmarkTableExp(b, 2) }
func BenchmarkTableExp_w1(b *testing.B) { benchmarkTableExp(b, 1) }

func benchmarkTableExp2BmC(b *testing.B, w uint) {
	var table Table
	var r, s, g, m, l big.Int
	l.SetUint64(190265)
	m.SetUint64(1)
	m.Lsh(&m, 4682)
	m.Sub(&m, &l)
	g.SetUint64(2)
	table.Compute(&g, &m, w)
	s.Rand(rnd, &m)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		table.Exp(&r, &s)
	}
}

func benchmarkTableExp(b *testing.B, w uint) {
	var table Table
	var r, s, g, m, l big.Int
	l.SetUint64(190265)
	m.SetUint64(1)
	m.Lsh(&m, 4682)
	m.Sub(&m, &l)
	g.SetUint64(2)
	table.Compute(&g, &m, w)
	s.Rand(rnd, &m)
	table.mIsTwoBMinusC = false
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		table.Exp(&r, &s)
	}
}

func BenchmarkBigIntExp(b *testing.B) {
	var r, s, g, m, l big.Int
	l.SetUint64(190265)
	m.SetUint64(1)
	m.Lsh(&m, 4682)
	m.Sub(&m, &l)
	g.SetUint64(2)
	s.Rand(rnd, &m)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		r.Exp(&g, &s, &m)
	}
}

func TestMain(m *testing.M) {
	rnd = rand.New(rand.NewSource(37))
	os.Exit(m.Run())
}
