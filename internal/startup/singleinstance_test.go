package startup

import "testing"

func TestAcquireSingleInstance_nonWindowsStub(t *testing.T) {
	already, err := AcquireSingleInstance()
	if err != nil {
		t.Fatal(err)
	}
	if already {
		t.Fatal("expected first call not already running on this platform stub")
	}
}