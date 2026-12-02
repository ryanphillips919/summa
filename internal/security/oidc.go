package security

import (
	"context"
	"os"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

type OIDC struct {
	Config   oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

func OIDCInit(ctx context.Context) (*OIDC, error) {
	_ = godotenv.Load()
	provider, err := oidc.NewProvider(ctx, os.Getenv("OIDC_ISSUER"))
	if err != nil {
		return nil, err
	}
	config := oauth2.Config{
		ClientID:     os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("OIDC_REDIRECT_URL"),
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
	return &OIDC{Config: config, Verifier: provider.Verifier(&oidc.Config{ClientID: config.ClientID})}, nil
}
