package shipping

import "testing"

func TestStandard(t *testing.T) {
	if got, _ := Shipping(2, false, false); got != 9 {
		t.Fatalf("got %d", got)
	}
}

func TestExpressDoubles(t *testing.T) {
	if got, _ := Shipping(2, true, false); got != 18 {
		t.Fatalf("got %d", got)
	}
}

func TestMembersPayStandard(t *testing.T) {
	if got, _ := Shipping(2, false, true); got != 9 {
		t.Fatalf("got %d", got)
	}
}
