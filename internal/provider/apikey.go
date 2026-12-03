// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package provider

import "context"

// KeyDriver is a Driver reached with an API key. It is chat-only in the MVP:
// Request.MCP and AllowedTools are ignored.
type KeyDriver interface {
	Driver
	Mode() Mode      // always ModeAPIKey
	Account() string // keychain account and env var key: "anthropic", "xai"
	// Validate makes a call that spends no tokens to check key. A rejected key
	// is an *Error with CodeInvalidAPIKey and the provider's message.
	Validate(ctx context.Context, key string) error
}
