package env

import (
	"os"
	"testing"

	"github.com/bnema/bnetctl/internal/domain"
)

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestApplyDebugEnvDefaults(t *testing.T) {
	unsetEnv(t, "BNETCTL_WINEDEBUG", "VKD3D_DEBUG", "VKD3D_CONFIG")
	env := &domain.WineEnv{Vars: map[string]string{"WINEDEBUG": DefaultWineDebug}}

	ApplyDebugEnv(env)

	want := map[string]string{
		"WINEDEBUG":    DebugWineDebug,
		"VKD3D_DEBUG":  "warn",
		"VKD3D_CONFIG": "breadcrumbs",
	}
	for key, value := range want {
		if got := env.Vars[key]; got != value {
			t.Fatalf("%s: got %q, want %q", key, got, value)
		}
	}
}

func TestApplyDebugEnvKeepsUserValues(t *testing.T) {
	t.Setenv("BNETCTL_WINEDEBUG", "+relay")
	t.Setenv("VKD3D_DEBUG", "info")
	t.Setenv("VKD3D_CONFIG", "dxr")
	env := &domain.WineEnv{Vars: map[string]string{"WINEDEBUG": "+relay"}}

	ApplyDebugEnv(env)

	if got := env.Vars["WINEDEBUG"]; got != "+relay" {
		t.Fatalf("WINEDEBUG: got %q, want user value", got)
	}
	if _, set := env.Vars["VKD3D_DEBUG"]; set {
		t.Fatalf("VKD3D_DEBUG must inherit the user value, got override %q", env.Vars["VKD3D_DEBUG"])
	}
	if got := env.Vars["VKD3D_CONFIG"]; got != "dxr,breadcrumbs" {
		t.Fatalf("VKD3D_CONFIG: got %q, want %q", got, "dxr,breadcrumbs")
	}
}

func TestApplyDebugEnvKeepsExistingBreadcrumbs(t *testing.T) {
	unsetEnv(t, "BNETCTL_WINEDEBUG", "VKD3D_DEBUG")
	t.Setenv("VKD3D_CONFIG", "breadcrumbs,dxr")
	env := &domain.WineEnv{Vars: map[string]string{}}

	ApplyDebugEnv(env)

	if _, set := env.Vars["VKD3D_CONFIG"]; set {
		t.Fatalf("VKD3D_CONFIG already has breadcrumbs, got override %q", env.Vars["VKD3D_CONFIG"])
	}
}
