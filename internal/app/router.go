package app

import "strings"

type route struct {
	method string
	path   string
	handler Handler
}

type Router struct {
	routes []route
}

func NewRouter() *Router {
	return &Router{}
}

func (r *Router) Add(method, path string, handler Handler) {
	r.routes = append(r.routes, route{method, path, handler})
}

func (r *Router) Match(method, path string) (Handler, map[string]string) {
	for _, rt := range r.routes {
		if rt.method != method {
			continue
		}

		params, ok := matchPath(rt.path, path)
		if ok {
			return rt.handler, params
		}
	}
	return nil, nil
}

func matchPath(pattern, actual string) (map[string]string, bool) {
	p1 := strings.Split(strings.Trim(pattern, "/"), "/")
	p2 := strings.Split(strings.Trim(actual, "/"), "/")

	if len(p1) != len(p2) {
		return nil, false
	}

	params := map[string]string{}
	for i := range p1 {
		if strings.HasPrefix(p1[i], ":") {
			params[p1[i][1:]] = p2[i]
		} else if p1[i] != p2[i] {
			return nil, false
		}
	}

	return params, true
}
