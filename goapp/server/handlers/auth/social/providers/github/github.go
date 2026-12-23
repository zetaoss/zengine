package github

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/zetaoss/zengine/goapp/server/handlers/auth/social/providers/label"
)

type Provider struct{}

func (Provider) Name() string { return "github" }

func (Provider) BuildAuthorizeURL(clientID, redirectURL, state string, selectAccount bool) string {
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURL)
	q.Set("state", state)
	q.Set("scope", "read:user user:email")
	if selectAccount {
		q.Set("prompt", "select_account")
	}
	return "https://github.com/login/oauth/authorize?" + q.Encode()
}

func (Provider) BuildTokenForm(clientID, clientSecret, redirectURL, code string) url.Values {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", redirectURL)
	form.Set("code", code)
	return form
}

func (Provider) TokenURL() string { return "https://github.com/login/oauth/access_token" }

func (Provider) BuildUserRequest(accessToken string) (string, string) {
	return "https://api.github.com/user", "Bearer " + accessToken
}

func (Provider) ExtractSocialID(body []byte) (string, error) {
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	if out.ID < 1 {
		return "", nil
	}
	return fmt.Sprintf("%d", out.ID), nil
}

func (Provider) ExtractLabel(body []byte) string {
	var out struct {
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return ""
	}
	if out.Login != "" {
		return label.First("@" + out.Login)
	}
	return label.First(out.Name)
}

func (Provider) SupportsDeauthorize() bool { return false }
