package domain

// Settings holds user preferences persisted across sessions.
type Settings struct {
	Theme            string `json:"theme"`            // "dark" | "light"; light until the user chooses
	FontSize         int    `json:"fontSize"`         // monospace font size in px (10–20)
	DefaultTimeoutMs int    `json:"defaultTimeoutMs"` // per-request timeout; 0 = 30s
	ProxyURL         string `json:"proxyUrl"`         // http/https proxy; empty = none
	TLSSkipVerify    bool   `json:"tlsSkipVerify"`    // skip TLS certificate verification
	TelemetryEnabled bool   `json:"telemetryEnabled"` // opt-in anonymous usage telemetry
	// Mutual TLS: paths only (a ${NAME} reference is expanded when a run starts); the key and
	// certificate contents are never stored in settings or project files.
	ClientCertFile string `json:"clientCertFile,omitempty"`
	ClientKeyFile  string `json:"clientKeyFile,omitempty"`
	CAFile         string `json:"caFile,omitempty"` // extra CA certificates to trust

	// Ports of the built-in Dev Servers. 0 = automatic: the first free port from the server's
	// usual starting port. A port that is set and already in use is an error, never silently
	// replaced.
	DemoServerPort        int `json:"demoServerPort,omitempty"`
	ConformanceServerPort int `json:"conformanceServerPort,omitempty"`

	// HiddenSections are the left bar's sections the user chose not to list (see
	// CleanHiddenSections). It changes what the bar draws, never what the app can do.
	HiddenSections []string `json:"hiddenSections,omitempty"`
}

// LeftBarSections are the sections of the left bar a user may hide, in the bar's order. Workspace,
// Settings and Help are not among them: they cannot be hidden, so nobody can lock themselves out.
var LeftBarSections = []string{"explorer", "scenarios", "conformance", "specreport", "coverage", "cli"}

// CleanHiddenSections keeps the names of known sections, once each, in the bar's order, and drops
// everything else (a name from a newer version, a typo, a section that cannot be hidden).
func CleanHiddenSections(names []string) []string {
	var out []string
	for _, section := range LeftBarSections {
		for _, name := range names {
			if name == section {
				out = append(out, section)
				break
			}
		}
	}
	return out
}

// DefaultSettings returns the out-of-the-box defaults.
func DefaultSettings() Settings {
	return Settings{
		Theme:            "light",
		FontSize:         13,
		DefaultTimeoutMs: 30000,
	}
}
