package clients

import (
	"context"
	"reflect"
	"testing"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"

	"github.com/crossplane-contrib/provider-tencentcloud/apis/v1beta1"
)

func TestProviderConfigurationInjectedIdentity(t *testing.T) {
	t.Setenv("TKE_REGION", "ap-singapore")
	t.Setenv("TKE_WEB_IDENTITY_TOKEN_FILE", "/var/run/secrets/tke/token")
	config, err := providerConfiguration(context.Background(), nil, v1beta1.ProviderCredentials{
		Source: xpv1.CredentialsSourceInjectedIdentity,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"enable_pod_oidc": true, "region": "ap-singapore"}
	if !reflect.DeepEqual(config, want) {
		t.Fatal("injected identity must configure only pod OIDC and the TKE region")
	}
}

func TestProviderConfigurationInjectedIdentityRequiresRegion(t *testing.T) {
	t.Setenv("TKE_REGION", "")
	if _, err := providerConfiguration(context.Background(), nil, v1beta1.ProviderCredentials{
		Source: xpv1.CredentialsSourceInjectedIdentity,
	}); err == nil {
		t.Fatal("expected an error when TKE_REGION is missing")
	}
}

func TestProviderConfigurationLegacyCredentials(t *testing.T) {
	t.Setenv("TKE_REGION", "ap-singapore")
	t.Setenv("TEST_TENCENT_CREDENTIALS", `{"secret_id":"test-id","secret_key":"test-key","region":"ap-hongkong"}`)
	config, err := providerConfiguration(context.Background(), nil, v1beta1.ProviderCredentials{
		Source: xpv1.CredentialsSourceEnvironment,
		CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
			Env: &xpv1.EnvSelector{Name: "TEST_TENCENT_CREDENTIALS"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"secret_id": "test-id", "secret_key": "test-key", "region": "ap-hongkong"}
	if !reflect.DeepEqual(config, want) {
		t.Fatal("legacy credentials must still configure the original provider fields")
	}
}
