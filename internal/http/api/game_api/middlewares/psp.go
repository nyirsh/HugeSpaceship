package middlewares

import (
	"log/slog"
	"net/http"
	"slices"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
)

// Header names for psp version information

const PSPExeHeader = "X-exe-v"
const PSPDataHeader = "X-data-v"

// PSPVersionMiddleware echoes the PSP game's version headers back to it. When the config lists
// allowed versions, a PSP game whose executable or data version isn't one of them is turned away
// with 403 Forbidden. Requests from other platforms, which send no version, pass straight through.
func PSPVersionMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	allowedExe := cfg.GameAPI.PSPExeVersions
	allowedData := cfg.GameAPI.PSPDataVersions

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			exe := r.Header.Get(PSPExeHeader)
			// If we're not on PSP, then bail
			if exe == "" {
				next.ServeHTTP(w, r)
				return
			}
			data := r.Header.Get(PSPDataHeader)

			if !versionAllowed(allowedExe, exe) || !versionAllowed(allowedData, data) {
				slog.Info("Rejecting PSP game with a version that isn't allowed",
					slog.String("exeVersion", exe), slog.String("dataVersion", data))
				http.Error(w, "This game version is not allowed on this server", http.StatusForbidden)
				return
			}

			// Pass through PSP Data and Exe headers
			w.Header().Set(PSPExeHeader, exe)
			w.Header().Set(PSPDataHeader, data)

			next.ServeHTTP(w, r)
		})
	}
}

// versionAllowed reports whether version is in allowed; an empty list allows every version
func versionAllowed(allowed []string, version string) bool {
	return len(allowed) == 0 || slices.Contains(allowed, version)
}
