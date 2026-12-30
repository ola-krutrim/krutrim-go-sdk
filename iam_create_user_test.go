package krutrim_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	krutrim "github.com/ola-krutrim/krutrim-go-sdk"
	"github.com/ola-krutrim/krutrim-go-sdk/option"
)

func TestIAMCreateUserAuthentication(t *testing.T) {
	for _, tc := range []struct{ name, token, want string }{
		{"stored token", "session-token", "Bearer session-token"},
		{"configured API key", "", "Bearer configured-key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			client := krutrim.NewIAMClient(option.WithBaseURL("https://example.test"), option.WithAPIKey("configured-key"), option.WithMaxRetries(0),
				option.WithHTTPClient(kksTestHTTPClient(func(req *http.Request) (*http.Response, error) {
					called = true
					if req.Method != http.MethodPost || req.URL.Path != "/iam/v1/user" {
						t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
					}
					if got := req.Header.Get("Authorization"); got != tc.want {
						t.Errorf("Authorization = %q, want %q", got, tc.want)
					}
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
				})))
			client.Token = tc.token
			_, err := client.CreateUser(context.Background(), krutrim.CreateUserParams{})
			if err != nil {
				t.Fatal(err)
			}
			if !called {
				t.Fatal("no request sent")
			}
		})
	}
}
