package glim

import (
	"net/http"
)

type Engine struct {
	middlewares []Middleware
	handler     http.Handler
}

func New() (e *Engine) {
	e = &Engine{}

	return
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO: router

	e.handler.ServeHTTP(w, r)
}

func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e)
}

type Middleware func(http.Handler) http.Handler

func (e *Engine) Use(mws ...Middleware) {
	e.middlewares = append(e.middlewares, mws...)
}

func (e *Engine) Handler(h http.HandlerFunc) {
	e.handler = compose(e.middlewares, h)
}

func compose(mws []Middleware, h http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	return h
}
