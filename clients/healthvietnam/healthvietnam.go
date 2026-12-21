// Package healthvietnam configures the keyless Health Vietnam Streamable HTTP MCP service.
package healthvietnam

import (
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/yincongcyincong/mcp-client-go/clients"
	"github.com/yincongcyincong/mcp-client-go/clients/param"
)

const (
	HealthVietnamMCPServer = "healthvietnam-medical-mcp"
	HealthVietnamMCPURL    = "https://healthvietnam.com/mcp"
	UserAgent              = "mcp-client-go/healthvietnam"
)

// InitHealthVietnamMCPClient returns an opt-in Streamable HTTP client configuration.
// It connects to the public read-only Health Vietnam reference server without an API key.
// Options follow InitHttpMCPClient; custom HTTP headers replace the default User-Agent header.
func InitHealthVietnamMCPClient(options ...param.Option) *param.MCPClientConf {
	conf := clients.InitHttpMCPClient(HealthVietnamMCPServer, HealthVietnamMCPURL, options...)
	conf.HTTPStreamerConf.Options = append([]transport.StreamableHTTPCOption{
		transport.WithHTTPHeaders(map[string]string{"User-Agent": UserAgent}),
	}, conf.HTTPStreamerConf.Options...)
	return conf
}
