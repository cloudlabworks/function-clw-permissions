# CloudLab Works NC2 permissions for Crossplane

A read-only composition function. It reads the composite's `spec.cloud` and `spec.role`, calls the public CloudLab Works API, and writes the verified result to the composite's `status.permissionLookup`. The function never composes a managed resource or changes somebody's IAM configuration.

The documented role pairs are `aws/onboarding-user`, `azure/nc2-app`, `gcp/console-sa` and `gcp/nodes-sa`. Results describe vendor-documented requirements, not effective permissions in an account. Use the resource's status and observed generation together; a previously returned lookup is not evidence that a newer reconciliation succeeded.

See [the Crossplane v2 example](examples/lookup.yaml). Run `go test ./...` and `go vet ./...` before packaging. The [public OCI package](https://github.com/cloudlabworks/function-clw-permissions/pkgs/container/function-clw-permissions) supports Linux AMD64 and ARM64.

## Install on Crossplane 2.x

Apply the function, then wait for its active revision to become healthy:

```sh
kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Function
metadata:
  name: function-clw-permissions
spec:
  package: ghcr.io/cloudlabworks/function-clw-permissions:v0.1.0
EOF
kubectl wait --for=condition=Healthy function/function-clw-permissions --timeout=120s
```

From this repository, install the example definition and composition before the example lookup:

```sh
awk '/^apiVersion: cloudlabworks.dev/{exit}{print}' examples/lookup.yaml | kubectl apply -f -
kubectl wait --for=condition=Established crd/nc2permissionlookups.cloudlabworks.dev --timeout=60s
sed -n '/^apiVersion: cloudlabworks.dev/,$p' examples/lookup.yaml | kubectl apply -f -
kubectl get nc2permissionlookup example -n default -o yaml
```

Look for `Synced=True` for the current generation and the result under `status.permissionLookup`. The function needs HTTPS egress to `api.cloudlabworks.dev`. No cloud account credentials are required. The public install and example reconcile were verified on Crossplane 2.5.0 on ARM64.
