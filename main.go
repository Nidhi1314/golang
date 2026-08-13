// main.go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Nidhi1314/edgegate/config"
	"github.com/Nidhi1314/edgegate/proxy"
)

func main() {
	// Step 1: Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("[EDGEGATE] Failed to load config: %v", err)
	}

	// Step 2: Build the router (one reverse proxy per service)
	routes, err := proxy.NewRouter(cfg.Services)
	if err != nil {
		log.Fatalf("[EDGEGATE] Failed to create router: %v", err)
	}

	// Step 3: Create the handler
	handler := proxy.Handler(routes)

	// Step 4: Start the server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("[EDGEGATE] 🚀 Gateway running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("[EDGEGATE] Server failed: %v", err)
	}
}
