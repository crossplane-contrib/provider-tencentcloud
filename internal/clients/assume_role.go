package clients

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	sdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	sts "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sts/v20180813"

	"github.com/crossplane-contrib/provider-tencentcloud/apis/v1beta1"
)

const targetRoleDuration = time.Hour
const targetRoleRefreshBefore = 5 * time.Minute

type targetRoleSession struct {
	credentials *sts.Credentials
	expiresAt   time.Time
}

type targetRoleCredentials struct {
	mu       sync.Mutex
	sessions map[string]targetRoleSession
}

func assumedRoleConfiguration(ctx context.Context, spec v1beta1.ProviderConfigSpec, get func(context.Context, string, string) (*sts.Credentials, error)) (map[string]interface{}, error) {
	if spec.Credentials.Source != xpv1.CredentialsSourceInjectedIdentity {
		return nil, fmt.Errorf("assumeRole requires credentials.source InjectedIdentity")
	}
	if spec.AssumeRole.RoleARN == "" {
		return nil, fmt.Errorf("assumeRole.roleARN is required")
	}
	region := os.Getenv("TKE_REGION")
	if region == "" {
		return nil, fmt.Errorf("TKE_REGION is missing from the provider pod's injected identity")
	}
	creds, err := get(ctx, region, spec.AssumeRole.RoleARN)
	if err != nil {
		return nil, err
	}
	// Supplying the complete target session keeps Terraform from using pod OIDC
	// and replacing these credentials with those of the base role.
	return map[string]interface{}{
		keyRegion:        region,
		keySecretID:      *creds.TmpSecretId,
		keySecretKey:     *creds.TmpSecretKey,
		keySecurityToken: *creds.Token,
	}, nil
}

func (cache *targetRoleCredentials) get(ctx context.Context, region, roleARN string) (*sts.Credentials, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	refreshAt := time.Now().Add(targetRoleRefreshBefore)
	for role, session := range cache.sessions {
		if !session.expiresAt.After(refreshAt) {
			delete(cache.sessions, role)
		}
	}
	if session, ok := cache.sessions[roleARN]; ok {
		return session.credentials, nil
	}

	session, err := assumeRoleWithPodIdentity(ctx, region, roleARN)
	if err != nil {
		return nil, err
	}
	cache.sessions[roleARN] = session
	return session.credentials, nil
}

func assumeRoleWithPodIdentity(ctx context.Context, region, roleARN string) (targetRoleSession, error) {
	base, err := sdk.DefaultTkeOIDCRoleArnProvider()
	if err != nil {
		return targetRoleSession{}, fmt.Errorf("configure TKE pod identity: %w", err)
	}
	baseCredentials, err := base.GetCredential()
	if err != nil {
		return targetRoleSession{}, fmt.Errorf("get TKE pod identity credentials: %w", err)
	}
	client, err := sts.NewClient(baseCredentials, region, profile.NewClientProfile())
	if err != nil {
		return targetRoleSession{}, fmt.Errorf("create Tencent STS client: %w", err)
	}

	request := sts.NewAssumeRoleRequest()
	request.RoleArn = sdk.StringPtr(roleARN)
	request.RoleSessionName = sdk.StringPtr("crossplane-provider-tencentcloud")
	request.DurationSeconds = sdk.Uint64Ptr(uint64(targetRoleDuration / time.Second))
	result, err := client.AssumeRoleWithContext(ctx, request)
	if err != nil {
		return targetRoleSession{}, fmt.Errorf("assume target CAM role %q: %w", roleARN, err)
	}
	if result == nil || result.Response == nil || result.Response.ExpiredTime == nil {
		return targetRoleSession{}, fmt.Errorf("STS did not return an expiry for the target CAM role")
	}
	creds := result.Response.Credentials
	if creds == nil || creds.TmpSecretId == nil || *creds.TmpSecretId == "" ||
		creds.TmpSecretKey == nil || *creds.TmpSecretKey == "" || creds.Token == nil || *creds.Token == "" {
		return targetRoleSession{}, fmt.Errorf("STS did not return complete credentials for the target CAM role")
	}
	expiresAt := time.Unix(int64(*result.Response.ExpiredTime), 0)
	if !expiresAt.After(time.Now().Add(targetRoleRefreshBefore)) {
		return targetRoleSession{}, fmt.Errorf("STS returned credentials that expire too soon for the target CAM role")
	}
	return targetRoleSession{credentials: creds, expiresAt: expiresAt}, nil
}
