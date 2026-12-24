# CloudLab Works NC2 permissions for Crossplane

A read-only composition function. It reads the composite's `spec.cloud` and `spec.role`, calls the public CloudLab Works API, and writes the verified result to the composite's `status.permissionLookup`. The function never composes a managed resource or changes somebody's IAM configuration.

The documented role pairs are `aws/onboarding-user`, `azure/nc2-app`, `gcp/console-sa` and `gcp/nodes-sa`. Results describe vendor-documented requirements, not effective permissions in an account. Use the resource's status and observed generation together; a previously returned lookup is not evidence that a newer reconciliation succeeded.

See [the Crossplane v2 example](examples/lookup.yaml). Run `go test ./...` and `go vet ./...` before packaging. The function is not yet published to an OCI registry.
