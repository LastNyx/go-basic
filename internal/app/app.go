package app

import (
	"log"
	"net/http"
)

type App struct {
	router      *Router
	middlewares []Middleware
}

func NewApp() *App {
	return &App{
		router: NewRouter(),
	}
}

// Global middleware
func (a *App) Use(m Middleware) {
	a.middlewares = append(a.middlewares, m)
}

func (a *App) addRoute(method, path string, handler Handler) {
	final := handler

	// Apply middlewares in reverse (like Express)
	for i := len(a.middlewares) - 1; i >= 0; i-- {
		final = a.middlewares[i](final)
	}

	a.router.Add(method, path, final)
}

func (a *App) Get(path string, handler Handler) {
	a.addRoute("GET", path, handler)
}

func (a *App) Post(path string, handler Handler) {
	a.addRoute("POST", path, handler)
}

func (a *App) Listen(addr string) error {
	log.Println("Server listening on", addr)

	return http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, params := a.router.Match(r.Method, r.URL.Path)
		ctx := NewContext(w, r, params)

		if h == nil {
			ctx.JSON(404, map[string]string{"error": "Not Found"})
			return
		}

		if err := h(ctx); err != nil {
			HandleError(ctx, err)
			return
		}
	}))
}
