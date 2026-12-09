package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/yincongcyincong/mcp-client-go/clients"
	"github.com/yincongcyincong/mcp-client-go/clients/floo"
	"github.com/yincongcyincong/mcp-client-go/clients/param"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// Set FLOO_KEY to your Floo API key before running this demo.
	apiKey := os.Getenv("FLOO_KEY")
	if apiKey == "" {
		return fmt.Errorf("FLOO_KEY environment variable is not set")
	}

	// Keep this example's clients separate from any other registered services.
	cs := &clients.Clients{}
	defer cs.ClearAllMCPClient()
	conf := floo.InitFlooMCPClient(&floo.FlooParam{
		FlooApiKey: apiKey,
	})
	if errs := cs.RegisterMCPClient(ctx, []*param.MCPClientConf{conf}); len(errs) > 0 {
		return fmt.Errorf("register Floo: %v", errs)
	}
	c, err := cs.GetMCPClient(floo.FlooMCPServer)
	if err != nil {
		return err
	}

	// List the organizations the API key can access.
	orgs, err := c.ExecTools(ctx, "list_orgs", map[string]interface{}{})
	if err != nil {
		return fmt.Errorf("list_orgs: %w", err)
	}
	fmt.Println(orgs)
	return nil
}
