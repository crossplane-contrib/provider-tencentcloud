package clients

import (
	"context"
	"errors"
	"reflect"
	"testing"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	sdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	sts "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sts/v20180813"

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

func TestAssumedRoleConfiguration(t *testing.T) {
	t.Setenv("TKE_REGION", "ap-singapore")
	credentials := &sts.Credentials{
		TmpSecretId:  sdk.StringPtr("temporary-id"),
		TmpSecretKey: sdk.StringPtr("temporary-key"),
		Token:        sdk.StringPtr("temporary-token"),
	}

	for _, name := range []string{"ci", "poc"} {
		t.Run(name, func(t *testing.T) {
			roleARN := "qcs::cam::uin/123456789:roleName/" + name
			spec := v1beta1.ProviderConfigSpec{
				Credentials: v1beta1.ProviderCredentials{Source: xpv1.CredentialsSourceInjectedIdentity},
				AssumeRole:  &v1beta1.AssumeRole{RoleARN: roleARN},
			}
			config, err := assumedRoleConfiguration(context.Background(), spec, func(_ context.Context, region, arn string) (*sts.Credentials, error) {
				if region != "ap-singapore" || arn != roleARN {
					t.Fatalf("unexpected STS role or region: %s in %s", arn, region)
				}
				return credentials, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]interface{}{
				"region": "ap-singapore", "secret_id": "temporary-id",
				"secret_key": "temporary-key", "security_token": "temporary-token",
			}
			if !reflect.DeepEqual(config, want) {
				t.Fatal("expected only the selected target role's session and region")
			}
		})
	}
}

func TestAssumedRoleConfigurationRejectsLegacySource(t *testing.T) {
	spec := v1beta1.ProviderConfigSpec{
		Credentials: v1beta1.ProviderCredentials{Source: xpv1.CredentialsSourceSecret},
		AssumeRole:  &v1beta1.AssumeRole{RoleARN: "qcs::cam::uin/123456789:roleName/ci"},
	}
	config, err := assumedRoleConfiguration(context.Background(), spec, nil)
	if err == nil || config != nil {
		t.Fatal("expected assumeRole to require injected identity")
	}
}

func TestAssumedRoleConfigurationPropagatesSTSFailure(t *testing.T) {
	t.Setenv("TKE_REGION", "ap-singapore")
	spec := v1beta1.ProviderConfigSpec{
		Credentials: v1beta1.ProviderCredentials{Source: xpv1.CredentialsSourceInjectedIdentity},
		AssumeRole:  &v1beta1.AssumeRole{RoleARN: "qcs::cam::uin/123456789:roleName/ci"},
	}
	denied := errors.New("permission denied")
	config, err := assumedRoleConfiguration(context.Background(), spec, func(context.Context, string, string) (*sts.Credentials, error) {
		return nil, denied
	})
	if !errors.Is(err, denied) || config != nil {
		t.Fatal("expected the target role failure without fallback to the pod role")
	}
}
