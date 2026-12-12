package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	virtualwebauthn "github.com/descope/virtualwebauthn"
	"github.com/gin-contrib/sessions"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"

	"github.com/xnyzer/mcp-oauth-gateway/pkg/repository"
)

// Where a login ends without a usable stored target: the default target of
// the session kind it creates (F-034b).

const (
	testOIDCAuthURL     = "/.auth/test"
	testOIDCCallbackURL = "/.auth/test/callback"
	// consentTarget stands for what RequireAuth stores in the consent flow.
	consentTarget = "/.idp/auth/abc"
)

// unsafeTargets fail normalisation: scheme-relative and absolute URLs, and a
// path a browser turns scheme-relative by dropping its tab.
var unsafeTargets = []string{"//evil.example", `/\evil.example`, "https://evil.example", "/\t/evil.example"}

// oidcTestProvider completes every OIDC login it is asked for, as oidcUserID.
func oidcTestProvider(t *testing.T) Provider {
	t.Helper()
	token := &oauth2.Token{AccessToken: "test-token"}
	provider := NewMockProvider(gomock.NewController(t))
	provider.EXPECT().Name().Return("test").AnyTimes()
	provider.EXPECT().Type().Return("test").AnyTimes()
	provider.EXPECT().AuthURL().Return(testOIDCAuthURL).AnyTimes()
	provider.EXPECT().RedirectURL().Return(testOIDCCallbackURL).AnyTimes()
	provider.EXPECT().AuthCodeURL(gomock.Any()).Return("https://example.com/oauth", nil).AnyTimes()
	provider.EXPECT().Exchange(gomock.Any(), gomock.Any()).Return(token, nil).AnyTimes()
	provider.EXPECT().Authorization(gomock.Any(), token).Return(true, oidcUserID, nil, nil).AnyTimes()
	return provider
}

// newTargetServer serves the production shape of the auth surface — password,
// OIDC, user store — to a browser whose session carries storedTarget before
// every request, as RequireAuth would have left it; none when it is empty.
func newTargetServer(t *testing.T, storedTarget string) (*httptest.Server, repository.Repository) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	require.NoError(t, err)
	repo := newRepo(t)
	cfg := storeConfig(repo)
	cfg.PasswordHashes = []string{string(hash)}
	cfg.Providers = []Provider{oidcTestProvider(t)}
	server := newPresetSessionServer(t, cfg, func(session sessions.Session) {
		if storedTarget != "" {
			session.Set(SessionKeyRedirectURL, storedTarget)
		}
	})
	return server, repo
}

// passwordLoginEnd logs in with the password and returns where it ends.
func passwordLoginEnd(t *testing.T, client *http.Client, server *httptest.Server, _ repository.Repository) string {
	t.Helper()
	resp := passwordLogin(t, client, server.URL, testPassword)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return resp.Header.Get("Location")
}

// passkeyLoginEnd enrols a passkey for the operator account and logs in with
// it in client, returning where the login ends.
func passkeyLoginEnd(t *testing.T, client *http.Client, server *httptest.Server, repo repository.Repository) string {
	t.Helper()
	rp := virtualwebauthn.RelyingParty{Name: "mcp-oauth-gateway", ID: "localhost", Origin: testExternalURL}
	authenticator := virtualwebauthn.NewAuthenticator()
	operator := loggedInOperator(t, server)
	user, err := repo.GetUser(t.Context())
	require.NoError(t, err)
	authenticator.Options.UserHandle = []byte(user.ID)
	credential := enrollPasskey(t, operator, server.URL, rp, authenticator, "Test Key")

	resp := passkeyLogin(t, client, server.URL, rp, authenticator, credential)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	return result["redirect"]
}

// oidcLoginEnd runs the OIDC login through the test provider and returns
// where its callback ends.
func oidcLoginEnd(t *testing.T, client *http.Client, server *httptest.Server, _ repository.Repository) string {
	t.Helper()
	resp, _ := getPage(t, client, server.URL+testOIDCAuthURL)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	resp, _ = getPage(t, client, server.URL+testOIDCCallbackURL)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return resp.Header.Get("Location")
}

// loginKinds are the three login consumers with the default target of the
// session each one creates.
var loginKinds = []struct {
	name          string
	loginEnd      func(*testing.T, *http.Client, *httptest.Server, repository.Repository) string
	defaultTarget string
}{
	{"password", passwordLoginEnd, SettingsEndpoint},
	{"passkey", passkeyLoginEnd, SettingsEndpoint},
	{"oidc", oidcLoginEnd, LoginEndpoint},
}

// Without a stored target the operator account lands on the settings page and
// an OIDC login on the signed-in view; neither ends on / (AC-1, AC-2).
func TestLoginWithoutAStoredTargetLandsOnTheDefault(t *testing.T) {
	for _, kind := range loginKinds {
		t.Run(kind.name, func(t *testing.T) {
			server, repo := newTargetServer(t, "")
			client := newTestClient(t)

			require.Equal(t, kind.defaultTarget, kind.loginEnd(t, client, server, repo))
		})
	}
}

// The OIDC login's landing page is the signed-in view, not a second form
// (AC-2).
func TestOIDCLoginLandsOnTheSignedInView(t *testing.T) {
	server, repo := newTargetServer(t, "")
	client := newTestClient(t)
	require.Equal(t, LoginEndpoint, oidcLoginEnd(t, client, server, repo))

	resp, page := getPage(t, client, server.URL+LoginEndpoint)

	requireSignedInView(t, resp, page)
}

// A stored target keeps priority over the default, as in the consent flow
// (AC-1, AC-2).
func TestLoginWithAStoredTargetEndsThere(t *testing.T) {
	for _, kind := range loginKinds {
		t.Run(kind.name, func(t *testing.T) {
			server, repo := newTargetServer(t, consentTarget)
			client := newTestClient(t)

			require.Equal(t, consentTarget, kind.loginEnd(t, client, server, repo))
		})
	}
}

// A stored target that fails normalisation gives way to the default of the
// session kind — never to / and never to the stored value (AC-3).
func TestLoginWithAnUnsafeStoredTargetLandsOnTheDefault(t *testing.T) {
	for _, kind := range loginKinds {
		for _, unsafe := range unsafeTargets {
			t.Run(kind.name+" "+unsafe, func(t *testing.T) {
				server, repo := newTargetServer(t, unsafe)
				client := newTestClient(t)

				require.Equal(t, kind.defaultTarget, kind.loginEnd(t, client, server, repo))
			})
		}
	}
}

// Without the user store a password login is not the operator account and no
// settings page exists: it lands on the signed-in view (R2).
func TestPasswordLoginWithoutAUserStoreLandsOnTheSignedInView(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	require.NoError(t, err)
	server := newPresetSessionServer(t, Config{PasswordHashes: []string{string(hash)}}, func(sessions.Session) {})
	client := newTestClient(t)

	require.Equal(t, LoginEndpoint, passwordLoginEnd(t, client, server, nil))
	resp, page := getPage(t, client, server.URL+LoginEndpoint)
	requireSignedInView(t, resp, page)
}

// The OIDC callback refuses a session state that is missing, empty or not a
// string: an empty one would match a callback without a state, and a value of
// another type must not panic on the request path (§6).
func TestOIDCCallbackRefusesAnUnusableState(t *testing.T) {
	for name, state := range map[string]any{
		"missing":      nil,
		"empty":        "",
		"not a string": 42,
	} {
		t.Run(name, func(t *testing.T) {
			hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
			require.NoError(t, err)
			cfg := storeConfig(newRepo(t))
			cfg.PasswordHashes = []string{string(hash)}
			cfg.Providers = []Provider{oidcTestProvider(t)}
			server := newPresetSessionServer(t, cfg, func(session sessions.Session) {
				session.Delete(SessionKeyOAuthState)
				if state != nil {
					session.Set(SessionKeyOAuthState, state)
				}
			})
			client := newTestClient(t)

			resp, _ := getPage(t, client, server.URL+testOIDCCallbackURL)

			require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
			require.Empty(t, resp.Header.Get("Location"), "no login, no redirect")
			_, page := getPage(t, client, server.URL+LoginEndpoint)
			require.NotContains(t, page, "You are signed in", "the session stays logged out")
		})
	}
}
