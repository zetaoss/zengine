package providers

import (
	"context"
	"net/url"
)

type Provider interface {
	Name() string
	BuildAuthorizeURL(clientID, redirectURL, state string, selectAccount bool) string
	BuildTokenForm(clientID, clientSecret, redirectURL, code string) url.Values
	TokenURL() string
	BuildUserRequest(accessToken string) (endpoint string, authHeader string)
	ExtractSocialID(body []byte) (string, error)
	// ExtractLabel returns text that lets a person recognize the account, or "". E-mail
	// addresses are masked. It is only for display and must not be stored in the database.
	ExtractLabel(body []byte) string
	SupportsDeauthorize() bool
}

type ctxKey struct{}

func WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, true)
}
