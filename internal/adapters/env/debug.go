package env

import (
	"os"
	"slices"
	"strings"

	"github.com/bnema/bnetctl/internal/domain"
)

// ApplyDebugEnv enables low-overhead diagnostics for --debug: timestamped
// Wine logs, vkd3d-proton warnings, and breadcrumbs that report the GPU
// commands in flight on a device loss. Values set by the user win.
func ApplyDebugEnv(env *domain.WineEnv) {
	if _, set := os.LookupEnv("BNETCTL_WINEDEBUG"); !set {
		env.Vars["WINEDEBUG"] = domain.DebugWineDebug
	}
	if _, set := os.LookupEnv("VKD3D_DEBUG"); !set {
		env.Vars["VKD3D_DEBUG"] = "warn"
	}
	config := strings.TrimRight(strings.TrimSpace(os.Getenv("VKD3D_CONFIG")), ",")
	if slices.ContainsFunc(strings.Split(config, ","), func(option string) bool {
		return strings.TrimSpace(option) == "breadcrumbs"
	}) {
		return
	}
	if config != "" {
		config += ","
	}
	env.Vars["VKD3D_CONFIG"] = config + "breadcrumbs"
}
