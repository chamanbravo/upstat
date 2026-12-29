package alerts

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type wxPusherTransport func(*http.Request) (*http.Response, error)

func (f wxPusherTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestWxPusherStatus(t *testing.T) {
	t.Setenv("UPSTAT_WXPUSHER_SPT_OPS2", "SPT_example")
	t.Setenv("OPS2", "SPT_unrelated")
	for _, tc := range []struct{ status, want string }{
		{"green", "Upstat: a monitor is UP."},
		{"red", "Upstat: a monitor is DOWN."},
		{"unknown private detail", "Upstat: monitor status changed."},
	} {
		transport := wxPusherTransport(func(r *http.Request) (*http.Response, error) {
			defer r.Body.Close()
			if r.Method != "POST" || r.URL.String() != "https://wxpusher.zjiecode.com/api/send/message/simple-push" ||
				r.Header.Get("Content-Type") != "application/json" {
				t.Fatal("unexpected request")
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 3 ||
				body["spt"] != "SPT_example" || body["contentType"] != float64(1) || body["content"] != tc.want {
				t.Fatal("expected the selected token, text format and fixed status only")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"code":1000,"success":true,"data":[{"code":1000,"success":true}]}`))}, nil
		})
		if err := sendWxPusherAlert("OPS2", tc.status, transport); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWxPusherRejectsInvalidConfiguration(t *testing.T) {
	transport := wxPusherTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid configuration must not send a request")
		return nil, nil
	})
	t.Setenv("OPS", "SPT_unrelated")
	for _, token := range []string{"", "other", "SPT_a;SPT_b"} {
		t.Setenv("UPSTAT_WXPUSHER_SPT_OPS", token)
		if sendWxPusherAlert("OPS", "red", transport) == nil {
			t.Error("expected a configuration error")
		}
	}
	for _, alias := range []string{"", "SPT_example", "9OPS", "ops", "OPS\n", strings.Repeat("A", 33)} {
		if ValidWxPusherAlias(alias) || sendWxPusherAlert(alias, "red", transport) == nil {
			t.Error("invalid alias was accepted")
		}
	}
}

func TestWxPusherResponse(t *testing.T) {
	t.Setenv("UPSTAT_WXPUSHER_SPT_OPS", "SPT_example")
	const ok = `{"code":1000,"data":[{"code":1000}]}`
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"ok", 200, ok},
		{"redirect", 307, ok},
		{"http", 500, ok},
		{"network", 0, ""},
		{"invalid", 200, "SPT_example"},
		{"oversize", 200, ok + strings.Repeat(" ", 16<<10)},
		{"api", 200, `{"code":1001,"msg":"SPT_example","data":[{"code":1000}]}`},
		{"api flag", 200, `{"code":1000,"success":false,"data":[{"code":1000}]}`},
		{"empty", 200, `{"code":1000,"data":[]}`},
		{"multiple", 200, `{"code":1000,"data":[{"code":1000},{"code":1001}]}`},
		{"recipient", 200, `{"code":1000,"data":[{"code":1001,"success":true}]}`},
		{"recipient flag", 200, `{"code":1000,"data":[{"code":1000,"success":false}]}`},
		{"null flag", 200, `{"code":1000,"data":[{"code":1000,"success":null}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			transport := wxPusherTransport(func(r *http.Request) (*http.Response, error) {
				defer r.Body.Close()
				calls++
				if tc.status == 0 {
					return nil, errors.New("SPT_example")
				}
				return &http.Response{
					StatusCode: tc.status,
					Header:     http.Header{"Location": {"https://example.invalid/"}},
					Body:       io.NopCloser(strings.NewReader(tc.body)),
				}, nil
			})
			err := sendWxPusherAlert("OPS", "green", transport)
			if calls != 1 || (err == nil) != (tc.name == "ok") {
				t.Fatalf("wrong result or request count (%d)", calls)
			}
			if err != nil && strings.Contains(err.Error(), "SPT_example") {
				t.Fatal("error exposed sensitive data")
			}
		})
	}
}
