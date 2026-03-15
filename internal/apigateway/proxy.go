package apigateway

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// ServiceRegistry maps service names to their backend URLs.
type ServiceRegistry map[string]string

// ReverseProxy forwards incoming requests to registered backend services.
type ReverseProxy struct {
	registry ServiceRegistry
	proxies  map[string]*httputil.ReverseProxy
}

// NewReverseProxy creates a ReverseProxy from the given service registry.
// Each entry in the registry maps a service name to a backend URL string.
func NewReverseProxy(registry ServiceRegistry) *ReverseProxy {
	rp := &ReverseProxy{
		registry: registry,
		proxies:  make(map[string]*httputil.ReverseProxy),
	}

	for name, rawURL := range registry {
		target, err := url.Parse(rawURL)
		if err != nil {
			slog.Error("invalid backend URL", "service", name, "url", rawURL, "error", err)
			continue
		}
		proxy := &httputil.ReverseProxy{
			Director: makeDirector(target),
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				slog.Error("proxy error", "error", err, "url", r.URL.String())
				http.Error(w, `{"error":"service unavailable"}`, http.StatusBadGateway)
			},
		}
		rp.proxies[name] = proxy
	}

	return rp
}

// makeDirector returns a Director function that rewrites the request to target
// the given backend URL while preserving the request path.
func makeDirector(target *url.URL) func(*http.Request) {
	return func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host

		// Preserve the path as-is; stripping is done in ProxyHandler.
		if target.Path != "" && target.Path != "/" {
			req.URL.Path = singleJoiningSlash(target.Path, req.URL.Path)
		}
	}
}

// ProxyHandler returns an http.HandlerFunc that forwards requests to the named
// backend service. It strips the given prefix from the request path before
// forwarding (e.g., /api/agents/foo becomes /foo).
func (rp *ReverseProxy) ProxyHandler(serviceName, stripPrefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		proxy, ok := rp.proxies[serviceName]
		if !ok {
			slog.Error("unknown service", "service", serviceName)
			http.Error(w, `{"error":"unknown service"}`, http.StatusBadGateway)
			return
		}

		// Strip the path prefix before forwarding.
		if stripPrefix != "" {
			r.URL.Path = strings.TrimPrefix(r.URL.Path, stripPrefix)
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
			if r.URL.RawPath != "" {
				r.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, stripPrefix)
				if r.URL.RawPath == "" {
					r.URL.RawPath = "/"
				}
			}
		}

		proxy.ServeHTTP(w, r)
	}
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}
