package env

import (
	"os"
	"slices"
	"strings"

	"github.com/bnema/bnetctl/internal/domain"
)

const (
	// DefaultWineDebug keeps errors and Wayland driver warnings at low cost.
	DefaultWineDebug = "err+all,warn+waylanddrv"
	// DebugWineDebug adds Wine tick timestamps and process IDs to every line,
	// so freezes and crashes can be matched to a time and a process.
	DebugWineDebug = "+timestamp,+pid," + DefaultWineDebug
)

// ApplyDebugEnv enables low-overhead diagnostics for --debug: timestamped
// Wine logs, vkd3d-proton warnings, and breadcrumbs that report the GPU
// commands in flight on a device loss. Values set by the user win.
func ApplyDebugEnv(env *domain.WineEnv) {
	if _, set := os.LookupEnv("BNETCTL_WINEDEBUG"); !set {
		env.Vars["WINEDEBUG"] = DebugWineDebug
	}
	if _, set := os.LookupEnv("VKD3D_DEBUG"); !set {
		env.Vars["VKD3D_DEBUG"] = "warn"
	}
	config := os.Getenv("VKD3D_CONFIG")
	if slices.Contains(strings.Split(config, ","), "breadcrumbs") {
		return
	}
	if config != "" {
		config += ","
	}
	env.Vars["VKD3D_CONFIG"] = config + "breadcrumbs"
}
