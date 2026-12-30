package version

import "testing"

func TestCompare(t *testing.T) {
	if Compare("1.3.2", "1.3.2") != 0 {
		t.Fatal("equal")
	}
	if Compare("1.3.1", "1.3.2") >= 0 {
		t.Fatal("older")
	}
	if !IsOlderThan("1.3.2", "9.9.8") {
		t.Fatal("should detect update")
	}
	if IsOlderThan("1.3.2", "1.3.2") {
		t.Fatal("same not older")
	}
}