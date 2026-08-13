// testserver/main.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Read port from command line args
	port := "8081"
	name := "user-service"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	if len(os.Args) > 2 {
		name = os.Args[2]
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Received: %s %s", name, r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"service": name,
			"path":    r.URL.Path,
			"message": fmt.Sprintf("Hello from %s!", name),
		})
	})

	addr := ":" + port
	log.Printf("[%s] Running on http://localhost%s", name, addr)
	http.ListenAndServe(addr, nil)
}
