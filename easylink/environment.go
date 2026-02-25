package easylink

// Environment represents the API environment (sandbox or production).
// Used to select base URL and token endpoint.
type Environment string

const (
	Sandbox    Environment = "sandbox"
	Production Environment = "production"
)

// BaseURL returns the API base URL for the environment.
func (e Environment) BaseURL() string {
	switch e {
	case Sandbox:
		return "http://sandbox.easylink.id:9080"
	case Production:
		return "https://openapi.easylink.id"
	default:
		return "https://openapi.easylink.id"
	}
}

// TokenPath returns the path used to obtain access token.
// Full URL: BaseURL() + TokenPath() (e.g. http://sandbox.easylink.id:9080/get-access-token).
func (e Environment) TokenPath() string {
	return "/get-access-token"
}
