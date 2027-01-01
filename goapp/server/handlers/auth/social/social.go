package social

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/config"
	appredis "github.com/zetaoss/zengine/goapp/app/redis"
	"github.com/zetaoss/zengine/goapp/server/auth"
	"github.com/zetaoss/zengine/goapp/server/handlers/auth/login"
	"github.com/zetaoss/zengine/goapp/server/handlers/auth/social/providers"
	"github.com/zetaoss/zengine/goapp/server/serverctx"

	"gorm.io/gorm"
)

const (
	socialJoinTTL = 600
	mwBridgeTTL   = 60
	bindCookie    = "social_bind"
	// A separate cookie, so that reauthenticating with a social account does not void a pending link.
	linkBindCookie = "social_link_bind"
)

const maxReturnto = 1024

var (
	returntoRE = regexp.MustCompile(`^[\pL\pN _:\-/().%]+$`)
	// ":/path?query" is a route on this site, such as a page's history.
	returntoRouteRE = regexp.MustCompile(`^:/[\pL\pN _:\-/().%?=&+,~!'*;@$]*$`)
)

type oauthCookie struct {
	Provider string `json:"provider"`
	State    string `json:"state"`
	Returnto string `json:"returnto"`
}

// oauthState is kept in the persist Redis under the OAuth state for every flow, and read
// once by the callback. The browser cookie only proves that this browser started the flow;
// the mode and the user it is for come from here, never from the cookie.
type oauthState struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
	UserID   int    `json:"user_id,omitempty"`
	Level    string `json:"level,omitempty"`
	Returnto string `json:"returnto"`
}

const (
	modeLogin  = "login"
	modeReauth = "reauth"
	modeLink   = "link"
	stateTTL   = 600
)

// reauthLevels are the security levels a social reauthentication may be recorded for:
// ZetaExtension's own, and those MediaWiki sends to the login form with force=.
var reauthLevels = map[string]bool{
	"ZetaLoginMethods":  true,
	"ChangeCredentials": true,
	"RemoveCredentials": true,
	"ChangeEmail":       true,
	"BotPasswords":      true,
	"OATHManage":        true,
}

func Redirect(c *serverctx.Context) {
	provider := strings.TrimSpace(c.R.PathValue("provider"))
	p, ok := providers.Get(provider)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	cfg, ok := providerConfig(c.Cfg, provider)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}

	q := c.R.URL.Query()
	st := oauthState{Provider: provider, Mode: modeLogin, Returnto: sanitizeReturnto(q.Get("returnto"))}
	if q.Get("mode") == modeReauth {
		level := q.Get("level")
		if !reauthLevels[level] {
			redirectLoginError(c, "social_auth_failed", st.Returnto)
			return
		}
		user, ok := auth.FetchUser(c.R, c.Cfg)
		if !ok || user.ID < 1 {
			redirectLoginError(c, "social_auth_failed", st.Returnto)
			return
		}
		st.Mode, st.UserID, st.Level = modeReauth, user.ID, level
	} else if q.Get("mode") == modeLink {
		user, ok := auth.FetchUserFresh(c.R, c.Cfg)
		if !ok || user.ID < 1 {
			redirectLoginError(c, "social_auth_failed", st.Returnto)
			return
		}
		st.Mode, st.UserID = modeLink, user.ID
	}

	state, err := randomHex(16)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	if err := putState(c.Cfg, state, st); err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}

	raw, err := json.Marshal(oauthCookie{Provider: provider, State: state, Returnto: st.Returnto})
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(c.W, &http.Cookie{
		Name:     "social_oauth",
		Value:    base64.RawURLEncoding.EncodeToString(raw),
		Path:     "/",
		HttpOnly: true,
		MaxAge:   stateTTL,
		SameSite: http.SameSiteLaxMode,
	})

	authURL := p.BuildAuthorizeURL(cfg.ClientID, cfg.RedirectURL, state, st.Mode == modeReauth || st.Mode == modeLink)
	http.Redirect(c.W, c.R, authURL, http.StatusFound)
}

func Callback(c *serverctx.Context) {
	provider := strings.TrimSpace(c.R.PathValue("provider"))
	p, ok := providers.Get(provider)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	cfg, ok := providerConfig(c.Cfg, provider)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}

	returnto := ""
	cookie, err := c.R.Cookie("social_oauth")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}
	clearCookie(c.W)

	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}
	var ck oauthCookie
	if err := json.Unmarshal(raw, &ck); err != nil {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}
	returnto = sanitizeReturnto(ck.Returnto)
	if ck.Provider != provider || ck.State == "" || c.R.URL.Query().Get("state") != ck.State {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}
	st, err := popState(c.Cfg, ck.State)
	if err != nil || st.Provider != provider || (st.Mode != modeLogin && st.Mode != modeReauth && st.Mode != modeLink) {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}

	code := strings.TrimSpace(c.R.URL.Query().Get("code"))
	if code == "" {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}

	accessToken, err := exchangeToken(c.R.Context(), p, cfg, code)
	if err != nil || accessToken == "" {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}

	socialID, err := fetchSocialID(c.R.Context(), p, accessToken)
	if err != nil {
		redirectLoginError(c, "social_auth_failed", returnto)
		return
	}
	if socialID == "" {
		redirectLoginError(c, "invalid_social_id", returnto)
		return
	}
	if st.Mode == modeLink {
		user, ok := auth.FetchUserFresh(c.R, c.Cfg)
		if !ok || user.ID != st.UserID {
			redirectLoginError(c, "social_auth_failed", returnto)
			return
		}
	}

	row, err := findUserSocial(c.DB, provider, socialID)
	if err != nil {
		redirectLoginError(c, "social_link_failed", returnto)
		return
	}
	cookieName := bindCookie
	if st.Mode == modeLink {
		cookieName = linkBindCookie
	}
	bind, err := setBindCookie(c.W, cookieName)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	if st.Mode == modeLink {
		token, err := putToken(c.Cfg, "sociallink", app.H{
			"user_id": st.UserID, "provider": provider, "social_id": socialID, "bind": bind,
		}, socialJoinTTL)
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
		http.Redirect(c.W, c.R, "/w/index.php?title=Special%3APreferences&zeta-link="+url.QueryEscape(token), http.StatusFound)
		return
	}

	if st.Mode == modeReauth {
		if !row.UserID.Valid || row.UserID.Int64 != int64(st.UserID) {
			redirectLoginError(c, "social_reauth_mismatch", returnto)
			return
		}
		token, err := putToken(c.Cfg, "mwbridge", app.H{
			"user_id":        row.UserID.Int64,
			"user_social_id": row.ID,
			"reauth":         true,
			"level":          st.Level,
			"returnto":       st.Returnto,
			"bind":           bind,
		}, mwBridgeTTL)
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
		http.Redirect(c.W, c.R, "/w/rest.php/social/bridge?token="+url.QueryEscape(token), http.StatusFound)
		return
	}

	if row.UserID.Valid && row.UserID.Int64 > 0 {
		token, err := putToken(c.Cfg, "mwbridge", app.H{
			"user_id":        row.UserID.Int64,
			"user_social_id": row.ID,
			"returnto":       st.Returnto,
			"bind":           bind,
		}, mwBridgeTTL)
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
		http.Redirect(c.W, c.R, "/w/rest.php/social/bridge?token="+url.QueryEscape(token), http.StatusFound)
		return
	}

	token, err := putToken(c.Cfg, "socialjoin", app.H{
		"provider":  provider,
		"social_id": socialID,
		"returnto":  st.Returnto,
		"bind":      bind,
	}, socialJoinTTL)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(c.W, c.R, "/social-join/"+token, http.StatusFound)
}

func putState(cfg *config.Config, state string, st oauthState) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	client, err := appredis.OpenPersist(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return client.Set(ctx, "oauthstate:"+state, string(raw), stateTTL*time.Second).Err()
}

// popState reads the state once; a missing, expired or reused state, or a Redis error,
// ends the flow for every mode.
func popState(cfg *config.Config, state string) (oauthState, error) {
	client, err := appredis.OpenPersist(cfg)
	if err != nil {
		return oauthState{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := client.GetDel(ctx, "oauthstate:"+state).Result()
	if err != nil {
		return oauthState{}, err
	}
	var st oauthState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return oauthState{}, err
	}
	return st, nil
}

type providerCred struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// providerConfig returns the credentials of a provider that is enabled: one in the registry
// with both a client ID and a secret. ZetaExtension's LoginMethods::PROVIDERS lists the same
// providers; the two lists change together.
func providerConfig(cfg *config.Config, provider string) (providerCred, bool) {
	appURL := strings.TrimRight(strings.TrimSpace(cfg.App.AppURL), "/")
	if appURL == "" {
		appURL = "http://localhost"
	}
	var cred providerCred
	switch provider {
	case "github":
		cred = providerCred{cfg.OAuth.GithubClientID, cfg.OAuth.GithubClientSecret, appURL + "/auth/callback/github"}
	case "google":
		cred = providerCred{cfg.OAuth.GoogleClientID, cfg.OAuth.GoogleClientSecret, appURL + "/auth/callback/google"}
	default:
		return providerCred{}, false
	}
	if strings.TrimSpace(cred.ClientID) == "" || strings.TrimSpace(cred.ClientSecret) == "" {
		return providerCred{}, false
	}
	return cred, true
}

func exchangeToken(ctx any, provider providers.Provider, cfg providerCred, code string) (string, error) {
	contextValue, ok := ctx.(interface{ Done() <-chan struct{} })
	if !ok {
		return "", fmt.Errorf("invalid context")
	}
	_ = contextValue

	form := provider.BuildTokenForm(cfg.ClientID, cfg.ClientSecret, cfg.RedirectURL, code)

	req, err := http.NewRequest(http.MethodPost, provider.TokenURL(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("oauth token status %d", resp.StatusCode)
	}

	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.AccessToken), nil
}

func fetchSocialID(ctx any, provider providers.Provider, accessToken string) (string, error) {
	_ = ctx
	endpoint, authHeader := provider.BuildUserRequest(accessToken)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("social user status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return provider.ExtractSocialID(body)
}

type userSocialRow struct {
	ID     int           `gorm:"column:id"`
	UserID sql.NullInt64 `gorm:"column:user_id"`
}

func findUserSocial(db *gorm.DB, provider, socialID string) (userSocialRow, error) {
	var row userSocialRow
	err := db.Table("zetawiki.user_social").
		Select("id", "user_id").
		Where("provider = ? AND social_id = ?", provider, socialID).
		Limit(1).Find(&row).Error
	return row, err
}

func sanitizeReturnto(returnto string) string {
	returnto = strings.TrimSpace(returnto)
	if returnto == "" || len(returnto) > maxReturnto {
		return ""
	}
	// Only the path decides where the browser goes; a query value may hold "..", as in a title, or a URL.
	path, _, _ := strings.Cut(returnto, "?")
	if strings.Contains(path, "://") || slices.Contains(strings.Split(path, "/"), "..") {
		return ""
	}
	if !returntoRE.MatchString(returnto) && !returntoRouteRE.MatchString(returnto) {
		return ""
	}
	return returnto
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func putToken(cfg *config.Config, prefix string, payload app.H, ttlSeconds int) (string, error) {
	token, err := randomHex(32)
	if err != nil {
		return "", err
	}
	key := prefix + ":" + token
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	client, err := appredis.OpenPersist(cfg)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Set(ctx, key, string(raw), time.Duration(ttlSeconds)*time.Second).Err(); err != nil {
		return "", err
	}
	return token, nil
}

func loginErrorURL(code, returnto string) string {
	q := url.Values{"error": {"zeta-login-error-" + code}, "alwaysShowLogin": {"1"}}
	if returnto != "" {
		q.Set("returnto", returnto)
	}
	return login.URL(q)
}

func redirectLoginError(c *serverctx.Context, code, returnto string) {
	http.Redirect(c.W, c.R, loginErrorURL(code, returnto), http.StatusFound)
}

// setBindCookie ties the tokens of this login to the browser that finished the OAuth flow:
// the browser keeps a random nonce and the token payload keeps its SHA-256, which
// ZetaExtension's RestSocialBridge and RestSocialCreate compare. Without it, anyone who
// obtained a token could make another browser open it and be logged in to their account.
func setBindCookie(w http.ResponseWriter, name string) (string, error) {
	nonce, err := randomHex(32)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    nonce,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return bindHash(nonce), nil
}

func bindHash(nonce string) string {
	sum := sha256.Sum256([]byte(nonce))
	return hex.EncodeToString(sum[:])
}

func clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "social_oauth",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
	})
}
