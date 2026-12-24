package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestRunFunction(t *testing.T) {
	for _, tt := range []struct {
		name, role, responseRole string
		status                   int
		success                  bool
	}{
		{"lookup", "onboarding-user", "onboarding-user", 200, true},
		{"wrong destination", "onboarding-user", "wrong", 200, false},
		{"rate limit", "onboarding-user", "onboarding-user", 429, false},
		{"unsupported", "nodes-sa", "nodes-sa", 200, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hits := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				if r.Method != "GET" || r.URL.Path != "/v1/nc2/permissions/aws/onboarding-user" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tt.status)
				fmt.Fprintf(w, `{"cloud":"aws","role":%q,"source":{"url":"https://example.org/","fetched":"2026-12-23"},"lists":{"permissions":["example"]}}`, tt.responseRole)
			}))
			defer s.Close()
			obs, err := structpb.NewStruct(map[string]any{"spec": map[string]any{"cloud": "aws", "role": tt.role}})
			if err != nil {
				t.Fatal(err)
			}
			prior, err := structpb.NewStruct(map[string]any{"status": map[string]any{"keepMe": "still here"}})
			if err != nil {
				t.Fatal(err)
			}
			f := lookup{client: s.Client(), endpoint: s.URL}
			res, err := f.RunFunction(context.Background(), &fnv1.RunFunctionRequest{
				Observed: &fnv1.State{Composite: &fnv1.Resource{Resource: obs}},
				Desired:  &fnv1.State{Composite: &fnv1.Resource{Resource: prior}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(res.GetDesired().GetResources()) != 0 {
				t.Fatal("function should not compose managed resources")
			}
			status := res.GetDesired().GetComposite().GetResource().GetFields()["status"].GetStructValue().GetFields()
			if status["keepMe"].GetStringValue() != "still here" {
				t.Fatal("earlier status lost")
			}
			got := status["permissionLookup"].GetStructValue()
			if (got != nil) != tt.success {
				t.Fatalf("unexpected response: %v", res)
			}
			if tt.role == "nodes-sa" && hits != 0 {
				t.Fatal("unsupported pair reached API")
			}
		})
	}
}
