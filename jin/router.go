package jin

import (
	"net/http"
	"strings"
)

type router struct {
	roots    map[string]*node
	handlers map[string]HandlerFunc
}

func newRouter() *router {
	return &router{
		roots:    make(map[string]*node),
		handlers: make(map[string]HandlerFunc),
	}
}

func parsePattern(pattern string) []string {
	vs := strings.Split(pattern, "/")

	parts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == '*' {
				break
			}
		}
	}
	return parts
}

func (r *router) addRoute(method string, pattern string, handler HandlerFunc) {
	parts := parsePattern(pattern)

	key := method + "-" + pattern
	_, ok := r.roots[method]
	if !ok {
		r.roots[method] = &node{}
	}
	r.roots[method].insert(pattern, parts, 0)
	r.handlers[key] = handler
}

func (r *router) getRoute(method string, path string) (*node, map[string]string) {
	// Split the request path into parts for matching
	searchParts := parsePattern(path)
	// Initialize a map to hold extracted path parameters
	params := make(map[string]string)
	// Get the trie root for the given HTTP method
	root, ok := r.roots[method]

	// If no routes are registered for this method, no match
	if !ok {
		return nil, nil
	}

	// Search the route trie for a matching node
	n := root.search(searchParts, 0)

	// If a matching node is found, build the params map
	if n != nil {
		// Split the matched route pattern into parts
		parts := parsePattern(n.pattern)
		for index, part := range parts {
			// Named parameter: capture the corresponding segment
			if part[0] == ':' {
				params[part[1:]] = searchParts[index]
			}
			// Wildcard parameter: capture the rest of the path
			if part[0] == '*' && len(part) > 1 {
				params[part[1:]] = strings.Join(searchParts[index:], "/")
				break
			}
		}
		// Return the matched node and extracted parameters
		return n, params
	}

	// No matching route found
	return nil, nil
}

func (r *router) handle(c *Context) {
	n, params := r.getRoute(c.Method, c.Path)
	if n != nil {
		key := c.Method + "-" + n.pattern
		c.Params = params
		c.handlers = append(c.handlers, r.handlers[key])
	} else {
		c.handlers = append(c.handlers, func(c *Context) {
			c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
		})
	}
	c.Next()
}
