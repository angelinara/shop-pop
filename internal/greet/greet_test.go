package greet

import "testing"

func TestHello(t *testing.T) {
	got := Hello("shop-pop")
	want := "hello from shop-pop"
	if got != want {
		t.Errorf("Hello() = %q, want %q", got, want)
	}
}
