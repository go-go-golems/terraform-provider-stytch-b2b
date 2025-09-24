package shared

import "strings"

// ResolveProjectSecret applies precedence rules for secrets: per-resource override
// first, then provider configuration, then environment variables (already folded
// into ProviderConfig during Configure).
func ResolveProjectSecret(projectID string, override string, cfg *ProviderConfig) string {
	if override != "" {
		return override
	}
	if cfg == nil {
		return ""
	}
	if IsLiveProjectID(projectID) {
		return cfg.B2BLiveSecret
	}
	return cfg.B2BTestSecret
}

// IsLiveProjectID reports whether a project id represents a live environment.
func IsLiveProjectID(projectID string) bool {
	return strings.HasPrefix(projectID, "project-live-")
}
