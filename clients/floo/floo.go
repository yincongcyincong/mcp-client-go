// Package floo configures the remote Floo MCP service.
package floo

import (
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/yincongcyincong/mcp-client-go/clients"
	"github.com/yincongcyincong/mcp-client-go/clients/param"
)

const (
	FlooMCPServer = "floo"
	MCPURL        = "https://api.getfloo.com/mcp"
)

type FlooParam struct {
	FlooApiKey string
}

// InitFlooMCPClient returns a Streamable HTTP client configuration for Floo,
// the platform that runs agents' web apps in production (hosting, Postgres,
// auth, scheduled jobs and storage). The Floo API key is sent as an
// Authorization: Bearer header. Options follow InitHttpMCPClient.
func InitFlooMCPClient(p *FlooParam, options ...param.Option) *param.MCPClientConf {
	conf := clients.InitHttpMCPClient(FlooMCPServer, MCPURL, options...)
	conf.HTTPStreamerConf.Options = append([]transport.StreamableHTTPCOption{
		transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + p.FlooApiKey}),
	}, conf.HTTPStreamerConf.Options...)
	return conf
}
