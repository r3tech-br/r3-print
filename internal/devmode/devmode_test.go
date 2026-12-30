package devmode

import "testing"

func TestDryRun_env(t *testing.T) {
	t.Setenv("R3_PRINT_DRY_RUN", "")
	if DryRun() {
		t.Fatal("vazio deveria ser false")
	}
	for _, v := range []string{"1", "true", "yes"} {
		t.Setenv("R3_PRINT_DRY_RUN", v)
		if !DryRun() {
			t.Fatalf("R3_PRINT_DRY_RUN=%q deveria ativar dry-run", v)
		}
	}
	t.Setenv("R3_PRINT_DRY_RUN", "0")
	if DryRun() {
		t.Fatal("0 deveria ser false")
	}
}