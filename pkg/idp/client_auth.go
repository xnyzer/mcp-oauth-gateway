package idp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ory/fosite"
)

// -- Client authentication --------------------------------------------

// The form parameters of assertion-based client authentication (RFC 7521
// §4.2), which the gateway does not offer (SPEC §1.6).
const (
	clientAssertionParam     = "client_assertion"
	clientAssertionTypeParam = "client_assertion_type"
)

// clientAssertionNotOfferedHint explains the refusal of any request that
// tries assertion-based client authentication.
const clientAssertionNotOfferedHint = "Assertion-based client authentication is not offered; " +
	"use client_secret_basic, client_secret_post or none."

// installClientAuthentication puts refuseClientAssertion in front of fosite's
// default client authentication, which the token and revocation endpoints
// both go through. It fails if the provider is not fosite's own type, so the
// gateway refuses to start rather than run without the guard.
func installClientAuthentication(config *fosite.Config, provider fosite.OAuth2Provider) error {
	fositeProvider, ok := provider.(*fosite.Fosite)
	if !ok {
		return fmt.Errorf("install client authentication: unexpected OAuth2 provider type %T", provider)
	}
	config.ClientAuthenticationStrategy = refuseClientAssertion(fositeProvider.DefaultClientAuthenticationStrategy)
	return nil
}

// refuseClientAssertion refuses a request that carries an assertion
// parameter, even an empty one, before next sees it, and hands every other
// request to next unchanged. fosite's default strategy would parse the
// assertion with go-jose v3, which spends unbounded CPU on a crafted key in
// the JWS header before any client is known (F-037).
func refuseClientAssertion(next fosite.ClientAuthenticationStrategy) fosite.ClientAuthenticationStrategy {
	return func(ctx context.Context, r *http.Request, form url.Values) (fosite.Client, error) {
		if form.Has(clientAssertionParam) || form.Has(clientAssertionTypeParam) {
			// A fresh error per request: fosite mutates the one it renders.
			return nil, fosite.ErrInvalidClient.WithHint(clientAssertionNotOfferedHint)
		}
		return next(ctx, r, form)
	}
}
