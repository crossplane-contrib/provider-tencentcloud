/*
Copyright 2021 Upbound Inc.
*/

package clients

import (
	"context"
	"encoding/json"
	"os"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/pkg/terraform"

	"github.com/crossplane-contrib/provider-tencentcloud/apis/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal tencentcloud credentials as JSON"
	keySecretID             = "secret_id"
	keySecretKey            = "secret_key"
	keySecurityToken        = "security_token"
	keyRegion               = "region"
)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	targetRoles := &targetRoleCredentials{sessions: make(map[string]targetRoleSession)}
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		configRef := mg.GetProviderConfigReference()
		if configRef == nil {
			return ps, errors.New(errNoProviderConfig)
		}
		pc := &v1beta1.ProviderConfig{}
		if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
			return ps, errors.Wrap(err, errGetProviderConfig)
		}

		t := resource.NewProviderConfigUsageTracker(client, &v1beta1.ProviderConfigUsage{})
		if err := t.Track(ctx, mg); err != nil {
			return ps, errors.Wrap(err, errTrackUsage)
		}

		if pc.Spec.AssumeRole != nil {
			configuration, err := assumedRoleConfiguration(ctx, pc.Spec, targetRoles.get)
			ps.Configuration = configuration
			return ps, err
		}

		configuration, err := providerConfiguration(ctx, client, pc.Spec.Credentials)
		ps.Configuration = configuration
		return ps, err
	}
}

func providerConfiguration(ctx context.Context, client client.Client, credentials v1beta1.ProviderCredentials) (map[string]interface{}, error) {
	if credentials.Source == xpv1.CredentialsSourceInjectedIdentity {
		region := os.Getenv("TKE_REGION")
		if region == "" {
			return nil, errors.New("TKE_REGION is missing from the provider pod's injected identity")
		}
		// The Terraform provider's native TKE mode reads the projected token and
		// exchanges it for CAM credentials. Keep tokens out of Terraform configuration.
		return map[string]interface{}{
			"enable_pod_oidc": true,
			keyRegion:         region,
		}, nil
	}

	data, err := resource.CommonCredentialExtractor(ctx, credentials.Source, client, credentials.CommonCredentialSelectors)
	if err != nil {
		return nil, errors.Wrap(err, errExtractCredentials)
	}
	creds := map[string]string{}
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, errors.Wrap(err, errUnmarshalCredentials)
	}

	config := map[string]interface{}{}
	for _, key := range []string{keySecretID, keySecretKey, keyRegion} {
		if value, ok := creds[key]; ok {
			config[key] = value
		}
	}
	return config, nil
}
