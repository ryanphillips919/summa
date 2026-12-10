package security

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

// oidcParameter is a SecureString in AWS Parameter Store: a JSON object
// holding the four OIDC_ keys. The name itself is not sensitive.
const oidcParameter = "/summa/oidc/settings"

var oidcKeys = []string{"OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_REDIRECT_URL"}

type OIDC struct {
	Config   oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

func OIDCInit(ctx context.Context) (*OIDC, error) {
	_ = godotenv.Load()
	s, err := loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	provider, err := oidc.NewProvider(ctx, s["OIDC_ISSUER"])
	if err != nil {
		return nil, err
	}
	config := oauth2.Config{
		ClientID:     s["OIDC_CLIENT_ID"],
		ClientSecret: s["OIDC_CLIENT_SECRET"],
		RedirectURL:  s["OIDC_REDIRECT_URL"],
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
	return &OIDC{Config: config, Verifier: provider.Verifier(&oidc.Config{ClientID: config.ClientID})}, nil
}

// loadSettings uses environment variables when OIDC_CLIENT_SECRET is set
// (a local .env). Otherwise it reads the settings from AWS Parameter Store
// using whatever AWS identity the process has (on EC2, the instance role).
func loadSettings(ctx context.Context) (map[string]string, error) {
	s := map[string]string{}
	if os.Getenv("OIDC_CLIENT_SECRET") != "" {
		for _, k := range oidcKeys {
			s[k] = os.Getenv(k)
		}
	} else {
		cfg, err := awsconfig.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, fmt.Errorf("aws config: %w", err)
		}
		if cfg.Region == "" {
			return nil, fmt.Errorf("AWS region is required to read %s; set AWS_REGION or configure region in the selected AWS profile", oidcParameter)
		}
		out, err := ssm.NewFromConfig(cfg).GetParameter(ctx, &ssm.GetParameterInput{
			Name:           aws.String(oidcParameter),
			WithDecryption: aws.Bool(true),
		})
		if err != nil {
			return nil, fmt.Errorf("read parameter %s (if using AWS SSO, check the profile's sso_region and login): %w", oidcParameter, err)
		}
		if err := json.Unmarshal([]byte(aws.ToString(out.Parameter.Value)), &s); err != nil {
			return nil, fmt.Errorf("parameter is not JSON: %w", err)
		}
	}
	for _, k := range oidcKeys {
		if s[k] == "" {
			return nil, fmt.Errorf("missing setting %s", k)
		}
	}
	return s, nil
}
