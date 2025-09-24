package shared

// ProviderConfig is shared with resources and data sources to surface provider-level secrets.
type ProviderConfig struct {
	B2BLiveSecret string
	B2BTestSecret string
}
