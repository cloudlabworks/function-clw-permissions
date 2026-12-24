package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/crossplane/function-sdk-go"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/response"
)

type lookup struct {
	fnv1.UnimplementedFunctionRunnerServiceServer
	client   *http.Client
	endpoint string
}

func (f lookup) RunFunction(ctx context.Context, req *fnv1.RunFunctionRequest) (*fnv1.RunFunctionResponse, error) {
	rsp := response.To(req, 5*time.Minute)
	fail := func(err error) (*fnv1.RunFunctionResponse, error) {
		response.Fatal(rsp, err)
		return rsp, nil
	}
	xr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return fail(err)
	}
	cloud, err := xr.Resource.GetString("spec.cloud")
	if err != nil {
		return fail(err)
	}
	role, err := xr.Resource.GetString("spec.role")
	if err != nil {
		return fail(err)
	}
	switch cloud + "/" + role {
	case "aws/onboarding-user", "azure/nc2-app", "gcp/console-sa", "gcp/nodes-sa":
	default:
		return fail(fmt.Errorf("unsupported cloud and role: %q / %q", cloud, role))
	}
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint+"/v1/nc2/permissions/"+cloud+"/"+role, nil)
	if err != nil {
		return fail(err)
	}
	q.Header.Set("Accept", "application/json")
	q.Header.Set("User-Agent", "function-clw-permissions/0.1")
	r, err := f.client.Do(q)
	if err != nil {
		return fail(err)
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("CloudLab Works API returned HTTP %d", r.StatusCode))
	}
	const max = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return fail(err)
	}
	if len(raw) > max {
		return fail(fmt.Errorf("CloudLab Works response exceeds %d bytes", max))
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fail(err)
	}
	source, ok := payload["source"].(map[string]any)
	sourceURL, _ := source["url"].(string)
	fetched, _ := source["fetched"].(string)
	_, hasLists := payload["lists"].(map[string]any)
	if payload["cloud"] != cloud || payload["role"] != role || !ok || sourceURL == "" || fetched == "" || !hasLists {
		return fail(fmt.Errorf("CloudLab Works returned incomplete or wrong-target evidence"))
	}
	desired, err := request.GetDesiredCompositeResource(req)
	if err != nil {
		return fail(err)
	}
	if err := desired.Resource.SetValue("status.permissionLookup", payload); err != nil {
		return fail(err)
	}
	if err := response.SetDesiredCompositeResource(rsp, desired); err != nil {
		return fail(err)
	}
	return rsp, nil
}

func main() {
	f := lookup{
		endpoint: "https://api.cloudlabworks.dev",
		client:   &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
	dir := os.Getenv("TLS_SERVER_CERTS_DIR")
	if dir == "" {
		log.Fatal("TLS_SERVER_CERTS_DIR is required")
	}
	if err := function.Serve(f, function.Listen("tcp", ":9443"), function.MTLSCertificates(dir)); err != nil {
		log.Fatal(err)
	}
}
