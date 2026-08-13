// proxy/proxy.go
package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/Nidhi1314/edgegate/config"
)

// Route pairs a URL prefix with its reverse proxy handler.
type Route struct {
	Prefix string
	Proxy  *httputil.ReverseProxy
}

// NewRouter creates a list of routes from the config.
// For each service in config.yaml, it creates a ReverseProxy
// that knows how to forward requests to that service's target URL.
func NewRouter(services []config.ServiceConfig) ([]Route, error) {
	var routes []Route

	for _, svc := range services {
		// Parse the target URL string into a *url.URL
		targetURL, err := url.Parse(svc.Target)
		if err != nil {
			return nil, err
		}

		// httputil.NewSingleHostReverseProxy is Go's built-in reverse proxy.
		// It handles copying the request, forwarding it, and streaming
		// the response back — all in one line.
		proxy := httputil.NewSingleHostReverseProxy(targetURL)

		// Customize the Director function.
		// The Director modifies the incoming request before it's sent to the backend.
		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			originalDirector(req)

			// Strip the service prefix from the path.
			// e.g., /users/123 → /123 (the backend doesn't know about /users)
			req.URL.Path = strings.TrimPrefix(req.URL.Path, svc.Prefix)
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}

			// Set the Host header to the target's host
			req.Host = targetURL.Host
		}

		routes = append(routes, Route{
			Prefix: svc.Prefix,
			Proxy:  proxy,
		})

		log.Printf("[PROXY] Route: %s → %s", svc.Prefix, svc.Target)
	}

	return routes, nil
}

// Handler returns an http.Handler that matches incoming requests
// to the correct backend service based on URL prefix.
func Handler(routes []Route) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Loop through all routes and find the one whose prefix matches
		for _, route := range routes {
			if strings.HasPrefix(r.URL.Path, route.Prefix) {
				log.Printf("[PROXY] %s %s → forwarding to %s", r.Method, r.URL.Path, route.Prefix)
				route.Proxy.ServeHTTP(w, r)
				return
			}
		}

		// No route matched — return 502 Bad Gateway
		http.Error(w, `{"error": "no matching service found"}`, http.StatusBadGateway)
	})
}
