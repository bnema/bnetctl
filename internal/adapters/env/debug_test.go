package env

import (
	"maps"
	"os"
	"testing"

	"github.com/bnema/bnetctl/internal/domain"
)

func TestApplyDebugEnv(t *testing.T) {
	// unset marks a user variable that is absent from the environment.
	const unset = "\x00unset"
	for _, tt := range []struct {
		name string
		user map[string]string // BNETCTL_WINEDEBUG, VKD3D_DEBUG, VKD3D_CONFIG
		in   map[string]string
		want map[string]string
	}{
		{
			name: "defaults",
			user: map[string]string{"BNETCTL_WINEDEBUG": unset, "VKD3D_DEBUG": unset, "VKD3D_CONFIG": unset},
			in:   map[string]string{"WINEDEBUG": domain.DefaultWineDebug},
			want: map[string]string{"WINEDEBUG": domain.DebugWineDebug, "VKD3D_DEBUG": "warn", "VKD3D_CONFIG": "breadcrumbs"},
		},
		{
			name: "user values win",
			user: map[string]string{"BNETCTL_WINEDEBUG": "+relay", "VKD3D_DEBUG": "info", "VKD3D_CONFIG": "dxr"},
			in:   map[string]string{"WINEDEBUG": "+relay"},
			want: map[string]string{"WINEDEBUG": "+relay", "VKD3D_CONFIG": "dxr,breadcrumbs"},
		},
		{
			name: "mixed precedence",
			user: map[string]string{"BNETCTL_WINEDEBUG": "-all", "VKD3D_DEBUG": unset, "VKD3D_CONFIG": ""},
			in:   map[string]string{"WINEDEBUG": "-all"},
			want: map[string]string{"WINEDEBUG": "-all", "VKD3D_DEBUG": "warn", "VKD3D_CONFIG": "breadcrumbs"},
		},
		{
			name: "existing breadcrumbs with spaces",
			user: map[string]string{"BNETCTL_WINEDEBUG": unset, "VKD3D_DEBUG": unset, "VKD3D_CONFIG": "dxr, breadcrumbs"},
			in:   map[string]string{},
			want: map[string]string{"WINEDEBUG": domain.DebugWineDebug, "VKD3D_DEBUG": "warn"},
		},
		{
			name: "trailing comma",
			user: map[string]string{"BNETCTL_WINEDEBUG": unset, "VKD3D_DEBUG": unset, "VKD3D_CONFIG": "dxr, "},
			in:   map[string]string{},
			want: map[string]string{"WINEDEBUG": domain.DebugWineDebug, "VKD3D_DEBUG": "warn", "VKD3D_CONFIG": "dxr,breadcrumbs"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.user {
				if value != unset {
					t.Setenv(key, value)
					continue
				}
				t.Setenv(key, "") // restores the original value after the test
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			env := &domain.WineEnv{Vars: maps.Clone(tt.in)}

			ApplyDebugEnv(env)

			if !maps.Equal(env.Vars, tt.want) {
				t.Fatalf("got %v, want %v", env.Vars, tt.want)
			}
		})
	}
}
