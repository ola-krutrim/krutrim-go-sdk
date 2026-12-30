package krutrim_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	krutrim "github.com/ola-krutrim/krutrim-go-sdk"
	"github.com/ola-krutrim/krutrim-go-sdk/option"
)

func TestVolumeNewAvailabilityZone(t *testing.T) {
	for _, tc := range []struct{ name, zone, want string }{
		{"explicit", "zone-b", "zone-b"},
		{"default", "", "nova"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			service := krutrim.NewKBV1VolumeService(
				option.WithBaseURL("https://example.test"), option.WithMaxRetries(0),
				option.WithHTTPClient(kksTestHTTPClient(func(req *http.Request) (*http.Response, error) {
					called = true
					if req.Method != http.MethodPost || req.URL.Path != "/kbs/v1/volumes" {
						t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
					}
					var body map[string]any
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if got := body["availability_zone"]; got != tc.want {
						t.Errorf("availability_zone = %v, want %s", got, tc.want)
					}
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
				})),
			)
			_, err := service.New(context.Background(), krutrim.KBV1VolumeNewParams{AvailabilityZone: tc.zone, Name: "test-volume", Size: 1})
			if err != nil {
				t.Fatal(err)
			}
			if !called {
				t.Fatal("no request sent")
			}
		})
	}
}
