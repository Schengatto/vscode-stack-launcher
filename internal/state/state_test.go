package state

import "testing"

func TestSafeName(t *testing.T) {
	if got := SafeName("C# / .NET-8_x"); got != "C____.NET-8_x" {
		t.Errorf("SafeName = %q", got)
	}
}
