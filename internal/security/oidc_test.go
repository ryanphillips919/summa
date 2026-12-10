package security

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSettingsRequiresAWSRegion(t *testing.T) {
	t.Setenv("OIDC_CLIENT_SECRET", "")
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")

	_, err := loadSettings(context.Background())
	if err == nil || !strings.Contains(err.Error(), "set AWS_REGION") {
		t.Fatalf("expected an actionable missing-region error, got %v", err)
	}
}

func TestLoadSettingsFromEnvironment(t *testing.T) {
	for _, key := range oidcKeys {
		t.Setenv(key, "test-"+key)
	}

	settings, err := loadSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range oidcKeys {
		if settings[key] != "test-"+key {
			t.Errorf("%s = %q", key, settings[key])
		}
	}
}
