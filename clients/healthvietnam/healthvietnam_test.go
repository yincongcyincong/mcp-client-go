package healthvietnam_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/yincongcyincong/mcp-client-go/clients"
	"github.com/yincongcyincong/mcp-client-go/clients/healthvietnam"
	"github.com/yincongcyincong/mcp-client-go/clients/param"
)

type routeTransport struct {
	t      *testing.T
	target *url.URL
	base   http.RoundTripper
}

func (r routeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != healthvietnam.HealthVietnamMCPURL {
		r.t.Errorf("unexpected endpoint: %s", req.URL)
	}
	if req.Header.Get("User-Agent") != healthvietnam.UserAgent {
		r.t.Errorf("unexpected User-Agent: %q", req.Header.Get("User-Agent"))
	}
	if req.Header.Get("Authorization") != "" || req.Header.Get("x-api-key") != "" {
		r.t.Error("anonymous client sent credentials")
	}
	clone := req.Clone(req.Context())
	clone.URL = r.target
	return r.base.RoundTrip(clone)
}

func TestRegisteredHealthVietnamTools(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Name      string                 `json:"name"`
				Arguments map[string]interface{} `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		seen[req.Method+":"+req.Params.Name]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		var result interface{}
		switch req.Method {
		case "initialize":
			result = map[string]interface{}{"protocolVersion": "2025-03-26", "capabilities": map[string]interface{}{"tools": map[string]interface{}{}}, "serverInfo": map[string]string{"name": "healthvietnam-fixture", "version": "1"}}
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
			return
		case "tools/list":
			result = json.RawMessage(`{"tools":[{"name":"search_medical_guides","inputSchema":{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}},{"name":"calculate_health_metric","inputSchema":{"type":"object","properties":{"calculator":{"type":"string"},"weight_kg":{"type":"number"},"height_cm":{"type":"number"}},"required":["calculator"]}}]}`)
		case "tools/call":
			if req.Params.Name == "search_medical_guides" {
				if req.Params.Arguments["query"] != "hypertension" {
					t.Errorf("unexpected search arguments: %v", req.Params.Arguments)
				}
			} else if req.Params.Name == "calculate_health_metric" {
				if req.Params.Arguments["calculator"] != "bmi" {
					t.Errorf("unexpected calculator arguments: %v", req.Params.Arguments)
				}
			} else {
				t.Errorf("unexpected tool: %s", req.Params.Name)
			}
			result = json.RawMessage(`{"content":[{"type":"text","text":"{"status":"ok","non_diagnostic":true}"}]}`)
		default:
			t.Errorf("unexpected method: %s", req.Method)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer srv.Close()
	endpoint, _ := url.Parse(srv.URL)
	previous := http.DefaultTransport
	http.DefaultTransport = routeTransport{t, endpoint, previous}
	defer func() { http.DefaultTransport = previous }()

	// Supplying a timeout must retain the helper's anonymous endpoint and headers.
	conf := healthvietnam.InitHealthVietnamMCPClient(
		param.WithDescription("optional medical reference"),
		param.WithHttpOptions(transport.WithHTTPTimeout(time.Second)),
	)
	cs := &clients.Clients{}
	defer cs.ClearAllMCPClient()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if errs := cs.RegisterMCPClient(ctx, []*param.MCPClientConf{conf}); len(errs) != 0 {
		t.Fatalf("registration: %v", errs)
	}
	c, err := cs.GetMCPClient(healthvietnam.HealthVietnamMCPServer)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := cs.GetMCPClientByToolName("search_medical_guides")
	if err != nil || selected != c {
		t.Fatalf("tool selection: %v", err)
	}
	for name, args := range map[string]map[string]interface{}{
		"search_medical_guides":   {"query": "hypertension"},
		"calculate_health_metric": {"calculator": "bmi", "weight_kg": 65, "height_cm": 170},
	} {
		output, err := c.ExecTools(ctx, name, args)
		if err != nil || !strings.Contains(output, "non_diagnostic") {
			t.Fatalf("%s output %q, error %v", name, output, err)
		}
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	_, err = c.ExecTools(cancelled, "search_medical_guides", map[string]interface{}{"query": "hypertension"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled call returned: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, key := range []string{"initialize:", "tools/list:", "tools/call:search_medical_guides", "tools/call:calculate_health_metric"} {
		if seen[key] != 1 {
			t.Errorf("%s requests: %d", key, seen[key])
		}
	}
}
