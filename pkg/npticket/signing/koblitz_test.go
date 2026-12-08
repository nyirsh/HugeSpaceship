package signing

import (
	"crypto/rand"
	"math/big"
	"testing"
)

// The reference functions below do the same arithmetic in plain affine coordinates, straight from
// the textbook formulas for y² = x³ + b, so they can check the Jacobian code. nil stands for the
// point at infinity.

type refPoint struct{ x, y *big.Int }

func refAdd(c *Curve, p, q *refPoint) *refPoint {
	if p == nil {
		return q
	}
	if q == nil {
		return p
	}
	var lambda *big.Int
	if p.x.Cmp(q.x) == 0 {
		if new(big.Int).Add(p.y, q.y).Mod(new(big.Int).Add(p.y, q.y), c.P).Sign() == 0 {
			return nil // p + (-p)
		}
		// λ = 3x² / 2y
		num := new(big.Int).Mul(p.x, p.x)
		num.Mul(num, big.NewInt(3))
		den := new(big.Int).Lsh(p.y, 1)
		lambda = num.Mul(num, den.ModInverse(den, c.P))
	} else {
		// λ = (y2 - y1) / (x2 - x1)
		num := new(big.Int).Sub(q.y, p.y)
		den := new(big.Int).Sub(q.x, p.x)
		den.Mod(den, c.P)
		lambda = num.Mul(num, den.ModInverse(den, c.P))
	}
	lambda.Mod(lambda, c.P)
	x := new(big.Int).Mul(lambda, lambda)
	x.Sub(x, p.x)
	x.Sub(x, q.x)
	x.Mod(x, c.P)
	y := new(big.Int).Sub(p.x, x)
	y.Mul(y, lambda)
	y.Sub(y, p.y)
	y.Mod(y, c.P)
	return &refPoint{x, y}
}

func refScalarMult(c *Curve, p *refPoint, k *big.Int) *refPoint {
	var result *refPoint
	for i := k.BitLen() - 1; i >= 0; i-- {
		result = refAdd(c, result, result)
		if k.Bit(i) == 1 {
			result = refAdd(c, result, p)
		}
	}
	return result
}

// isInfinity is how crypto/elliptic curves write the point at infinity
func isInfinity(x, y *big.Int) bool {
	return x != nil && y != nil && x.Sign() == 0 && y.Sign() == 0
}

func samePoint(t *testing.T, what string, x, y *big.Int, want *refPoint) {
	t.Helper()
	if want == nil {
		if !isInfinity(x, y) {
			t.Errorf("%s: got (%v, %v), want the point at infinity (0, 0)", what, x, y)
		}
		return
	}
	if x == nil || y == nil || x.Cmp(want.x) != 0 || y.Cmp(want.y) != 0 {
		t.Errorf("%s: got (%v, %v), want (%v, %v)", what, x, y, want.x, want.y)
	}
}

func koblitzCurves() map[string]*Curve {
	return map[string]*Curve{"secp160k1": S160(), "secp192k1": S192(), "secp224k1": S224(), "secp256k1": S256()}
}

func TestKoblitzScalarMult(t *testing.T) {
	for name, c := range koblitzCurves() {
		g := &refPoint{c.Gx, c.Gy}
		if !c.IsOnCurve(c.Gx, c.Gy) {
			t.Fatalf("%s: base point is not on the curve", name)
		}

		scalars := []*big.Int{
			big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(255), big.NewInt(256),
			new(big.Int).Sub(c.N, big.NewInt(1)), // -G
			new(big.Int).Sub(c.N, big.NewInt(2)),
		}
		for i := 0; i < 20; i++ {
			k, _ := rand.Int(rand.Reader, c.N)
			scalars = append(scalars, k)
		}
		for _, k := range scalars {
			x, y := c.ScalarBaseMult(k.Bytes())
			samePoint(t, name+" "+k.Text(16)+"·G", x, y, refScalarMult(c, g, k))
			if x != nil && y != nil && !isInfinity(x, y) && !c.IsOnCurve(x, y) {
				t.Errorf("%s: %s·G is not on the curve", name, k.Text(16))
			}
		}
	}
}

func TestKoblitzAddAndDouble(t *testing.T) {
	for name, c := range koblitzCurves() {
		g := &refPoint{c.Gx, c.Gy}
		k1, _ := rand.Int(rand.Reader, c.N)
		k2, _ := rand.Int(rand.Reader, c.N)
		p := refScalarMult(c, g, k1)
		q := refScalarMult(c, g, k2)
		negP := &refPoint{p.x, new(big.Int).Sub(c.P, p.y)}

		x, y := c.Add(p.x, p.y, q.x, q.y)
		samePoint(t, name+" P+Q", x, y, refAdd(c, p, q))

		x, y = c.Double(p.x, p.y)
		samePoint(t, name+" 2P", x, y, refAdd(c, p, p))

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s P+P: panicked: %v", name, r)
				}
			}()
			x, y = c.Add(p.x, p.y, p.x, p.y)
			samePoint(t, name+" P+P", x, y, refAdd(c, p, p))
		}()

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s P+(-P): panicked: %v", name, r)
				}
			}()
			x, y = c.Add(p.x, p.y, negP.x, negP.y)
			samePoint(t, name+" P+(-P)", x, y, nil)
		}()

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s P+infinity: panicked: %v", name, r)
				}
			}()
			x, y = c.Add(p.x, p.y, new(big.Int), new(big.Int))
			samePoint(t, name+" P+infinity", x, y, p)
		}()

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s N·G: panicked: %v", name, r)
				}
			}()
			x, y = c.ScalarBaseMult(c.N.Bytes())
			samePoint(t, name+" N·G", x, y, nil)
		}()

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s 0·G: panicked: %v", name, r)
				}
			}()
			x, y = c.ScalarBaseMult([]byte{0})
			samePoint(t, name+" 0·G", x, y, nil)
		}()
	}
}
