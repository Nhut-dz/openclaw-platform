package apigateway

import (
	"net/http"
	"strings"
	"sync"
)

// route holds a registered handler with its method and pattern.
type route struct {
	method  string // empty string matches all methods
	pattern string
	handler http.HandlerFunc
}

// RouteGroup allows registering routes under a common prefix with shared
// middleware.
type RouteGroup struct {
	prefix      string
	middlewares []Middleware
	router      *Router
}

// Router is a simple HTTP router that supports exact-match and prefix-based
// routing with per-route middleware groups.
type Router struct {
	mu           sync.RWMutex
	routes       []route
	prefixRoutes []route // routes that match by prefix
	notFound     http.HandlerFunc
}

// NewRouter creates an empty Router.
func NewRouter() *Router {
	return &Router{
		notFound: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
		},
	}
}

// Handle registers an exact-match route. An empty method matches any HTTP
// method.
func (rt *Router) Handle(method, pattern string, handler http.HandlerFunc) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.routes = append(rt.routes, route{
		method:  method,
		pattern: pattern,
		handler: handler,
	})
}

// HandlePrefix registers a prefix-match route. The handler will be called for
// any request whose path starts with pattern. An empty method matches any
// HTTP method.
func (rt *Router) HandlePrefix(method, pattern string, handler http.HandlerFunc) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.prefixRoutes = append(rt.prefixRoutes, route{
		method:  method,
		pattern: pattern,
		handler: handler,
	})
}

// Group creates a RouteGroup under the given prefix. All routes registered
// through the group will have the prefix prepended and the group's middleware
// applied.
func (rt *Router) Group(prefix string, middlewares ...Middleware) *RouteGroup {
	return &RouteGroup{
		prefix:      prefix,
		middlewares: middlewares,
		router:      rt,
	}
}

// Handle registers an exact-match route within the group.
func (g *RouteGroup) Handle(method, pattern string, handler http.HandlerFunc) {
	h := g.applyMiddleware(handler)
	g.router.Handle(method, g.prefix+pattern, h)
}

// HandlePrefix registers a prefix-match route within the group.
func (g *RouteGroup) HandlePrefix(method, pattern string, handler http.HandlerFunc) {
	h := g.applyMiddleware(handler)
	g.router.HandlePrefix(method, g.prefix+pattern, h)
}

// applyMiddleware wraps a handler with the group's middleware chain.
func (g *RouteGroup) applyMiddleware(handler http.HandlerFunc) http.HandlerFunc {
	if len(g.middlewares) == 0 {
		return handler
	}
	chain := ChainMiddleware(g.middlewares...)
	return chain(handler).ServeHTTP
}

// ServeHTTP dispatches the request to the matching route. Exact matches take
// precedence over prefix matches. Among prefix matches the longest prefix
// wins.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	path := r.URL.Path

	// Try exact matches first.
	for _, ro := range rt.routes {
		if ro.pattern == path && (ro.method == "" || ro.method == r.Method) {
			ro.handler(w, r)
			return
		}
	}

	// Try prefix matches, longest prefix wins.
	var bestMatch *route
	bestLen := 0
	for i := range rt.prefixRoutes {
		ro := &rt.prefixRoutes[i]
		if strings.HasPrefix(path, ro.pattern) && (ro.method == "" || ro.method == r.Method) {
			if len(ro.pattern) > bestLen {
				bestMatch = ro
				bestLen = len(ro.pattern)
			}
		}
	}
	if bestMatch != nil {
		bestMatch.handler(w, r)
		return
	}

	rt.notFound(w, r)
}
