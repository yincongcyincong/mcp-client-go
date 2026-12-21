package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yincongcyincong/mcp-client-go/clients"
	"github.com/yincongcyincong/mcp-client-go/clients/healthvietnam"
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

	// Keep this example's clients separate from any other registered services.
	cs := &clients.Clients{}
	defer cs.ClearAllMCPClient()
	conf := healthvietnam.InitHealthVietnamMCPClient()
	if errs := cs.RegisterMCPClient(ctx, []*param.MCPClientConf{conf}); len(errs) > 0 {
		return fmt.Errorf("register Health Vietnam: %v", errs)
	}
	c, err := cs.GetMCPClient(healthvietnam.HealthVietnamMCPServer)
	if err != nil {
		return err
	}

	// Non-diagnostic reference query; avoid sending identifiable PHI.
	guides, err := c.ExecTools(ctx, "search_medical_guides", map[string]interface{}{
		"query": "hypertension",
	})
	if err != nil {
		return fmt.Errorf("search_medical_guides: %w", err)
	}
	fmt.Println(guides)

	bmi, err := c.ExecTools(ctx, "calculate_health_metric", map[string]interface{}{
		"calculator": "bmi",
		"weight_kg":  65,
		"height_cm":  170,
	})
	if err != nil {
		return fmt.Errorf("calculate_health_metric: %w", err)
	}
	fmt.Println(bmi)
	return nil
}
