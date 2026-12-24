# Provider Tencentcloud

`provider-tencentcloud` is a [Crossplane](https://crossplane.io/) provider that
is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the
Tencentcloud API.

<div>
  <p>
    <a href="https://cloud.tencent.com">
        <img src=".github/01_Tcloud_logo_Eng.png" alt="logo" title="Terraform" height="69">
    </a>
    <br>
    <i>Tencent Infrastructure Automation for Crossplane.</i>
    <br>
  </p>
</div>

* Wechat Group:

    <img src=".github/02_Tcloud_wechat.jpg" width="200"/>

## Getting Started

Install the provider by using the following command after changing the image tag
to the [latest release](https://marketplace.upbound.io/providers/crossplane-contrib/provider-tencentcloud):
```
up ctp provider install crossplane-contrib/provider-tencentcloud:latest
```

Alternatively, you can use declarative installation:
```
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-tencentcloud
spec:
  package: crossplane-contrib/provider-tencentcloud:latest
EOF
```

Notice that in this example Provider resource is referencing ControllerConfig with debug enabled.

You can see the API reference [here](https://doc.crds.dev/github.com/crossplane-contrib/provider-tencentcloud).

### Authenticate on TKE with a CAM role

Enable Pod Identity on TKE and configure a Kubernetes ServiceAccount for the
provider with the intended CAM role. The CAM role's OIDC trust must allow the
provider ServiceAccount. Configure the Crossplane Provider's
`DeploymentRuntimeConfig` to use that ServiceAccount. Verify that TKE injects
`TKE_REGION`, `TKE_PROVIDER_ID`, `TKE_ROLE_ARN` and
`TKE_WEB_IDENTITY_TOKEN_FILE` into the provider container.

Apply [the injected-identity ProviderConfig](examples/providerconfig/tke-pod-identity.yaml)
and set `spec.providerConfigRef.name: tke-pod-identity` on a managed resource in
the same Tencent Cloud region as the TKE cluster. The provider exchanges the
projected token for temporary CAM credentials and uses the pod's role directly
when `spec.assumeRole` is omitted.

To manage resources in another account, set `spec.assumeRole.roleARN` as in the
[cross-account ProviderConfig](examples/providerconfig/tke-pod-identity-assume-role.yaml).
Authorize the pod's base CAM role to call `sts:AssumeRole` for that target ARN,
and configure the target role's trust policy to authorize the base role.
Each ProviderConfig can select a different target. The provider uses temporary
target credentials in the local, permission-restricted Terraform workspace.
Restrict who may create ProviderConfigs and reference them in managed resources
to protect access to the target accounts.

## Developing

Run code-generation pipeline:
```console
go run cmd/generator/main.go "$PWD"
```

Run against a Kubernetes cluster:

```console
make run
```

Build, push, and install:

```console
make all
```

Build binary:

```console
make build
```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/provider-tencentcloud/issues).
