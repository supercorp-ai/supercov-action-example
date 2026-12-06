package shipping

import "testing"

func TestStandard(t *testing.T) {
	if got, _ := Shipping(2, false); got != 9 {
		t.Fatalf("got %d", got)
	}
}

func TestExpressDoubles(t *testing.T) {
	if got, _ := Shipping(2, true); got != 18 {
		t.Fatalf("got %d", got)
	}
}
