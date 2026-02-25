package easylink

import "testing"

func TestEnvironment_BaseURL(t *testing.T) {
	tests := []struct {
		env  Environment
		want string
	}{
		{Sandbox, "http://sandbox.easylink.id:9080"},
		{Production, "https://openapi.easylink.id"},
		{"", "https://openapi.easylink.id"},
		{"unknown", "https://openapi.easylink.id"},
	}
	for _, tt := range tests {
		t.Run(string(tt.env), func(t *testing.T) {
			if got := tt.env.BaseURL(); got != tt.want {
				t.Errorf("BaseURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEnvironment_TokenPath(t *testing.T) {
	tests := []struct {
		env  Environment
		want string
	}{
		{Sandbox, "/get-access-token"},
		{Production, "/get-access-token"},
	}
	for _, tt := range tests {
		t.Run(string(tt.env), func(t *testing.T) {
			if got := tt.env.TokenPath(); got != tt.want {
				t.Errorf("TokenPath() = %q, want %q", got, tt.want)
			}
		})
	}
}
