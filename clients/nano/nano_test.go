package nano_test

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/yincongcyincong/mcp-client-go/clients/nano"
)

func TestInitNanoMCPClientDefaults(t *testing.T) {
	conf := nano.InitNanoMCPClient(&nano.NanoParam{IndexJsPath: "/opt/nano-currency-mcp-server/nano-currency.js"})

	if conf.Name != nano.NodeNanoMcpServer {
		t.Fatalf("name = %q", conf.Name)
	}
	s := conf.StdioClientConf
	if s == nil || s.Command != "node" {
		t.Fatalf("expected a node stdio server, got %+v", s)
	}
	if len(s.Args) != 1 || s.Args[0] != "/opt/nano-currency-mcp-server/nano-currency.js" {
		t.Fatalf("args = %v", s.Args)
	}
	if len(s.Env) != 1 || s.Env[0] != "NANO_RPC_URL="+nano.DefaultNanoRPCURL {
		t.Fatalf("env = %v", s.Env)
	}
	for _, e := range s.Env {
		if strings.HasPrefix(e, "NANO_PRIVATE_KEY") {
			t.Fatal("client must not pass a private key")
		}
	}
	if s.InitReq.Params.ProtocolVersion != mcp.LATEST_PROTOCOL_VERSION {
		t.Fatalf("protocol version = %q", s.InitReq.Params.ProtocolVersion)
	}
	if s.InitReq.Params.ClientInfo.Name != "mcp-server/nano" {
		t.Fatalf("client info = %+v", s.InitReq.Params.ClientInfo)
	}
}

func TestInitNanoMCPClientCustomRPC(t *testing.T) {
	conf := nano.InitNanoMCPClient(&nano.NanoParam{IndexJsPath: "nano-currency.js", RPCURL: "http://127.0.0.1:7076"})
	if got := conf.StdioClientConf.Env[0]; got != "NANO_RPC_URL=http://127.0.0.1:7076" {
		t.Fatalf("env = %q", got)
	}
}
