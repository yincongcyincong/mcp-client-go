package nano

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/yincongcyincong/mcp-client-go/clients/param"
)

const (
	NodeNanoMcpServer = "node-nano-mcp-server"

	// DefaultNanoRPCURL is a public, keyless Nano node RPC endpoint.
	DefaultNanoRPCURL = "https://node.somenano.com/proxy"
)

// NanoParam configures the Nano (XNO) MCP server
// (https://github.com/kilkelly/nano-currency-mcp-server).
//
// IndexJsPath is the path to nano-currency.js in a local checkout of that
// server (after `npm install`). RPCURL is the Nano node RPC to query; when
// empty, DefaultNanoRPCURL is used.
//
// No private key is passed, so the server runs read-only: the account and
// block lookup tools work, and the send tools have no key to sign with.
type NanoParam struct {
	IndexJsPath string
	RPCURL      string
}

func InitNanoMCPClient(p *NanoParam, options ...param.Option) *param.MCPClientConf {

	rpcURL := p.RPCURL
	if rpcURL == "" {
		rpcURL = DefaultNanoRPCURL
	}

	nanoMCPClient := &param.MCPClientConf{
		Name: NodeNanoMcpServer,
		StdioClientConf: &param.StdioClientConfig{
			Command: "node",
			Env: []string{
				"NANO_RPC_URL=" + rpcURL,
			},
			Args: []string{
				p.IndexJsPath,
			},
			InitReq: mcp.InitializeRequest{},
		},
	}

	for _, o := range options {
		o(nanoMCPClient)
	}

	if nanoMCPClient.StdioClientConf.InitReq.Params.ProtocolVersion == "" {
		nanoMCPClient.StdioClientConf.InitReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	}

	if nanoMCPClient.StdioClientConf.InitReq.Params.ClientInfo.Name == "" {
		nanoMCPClient.StdioClientConf.InitReq.Params.ClientInfo = mcp.Implementation{
			Name:    "mcp-server/nano",
			Version: "0.1.0",
		}
	}

	return nanoMCPClient
}
