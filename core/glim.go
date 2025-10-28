package glim

import (
	"context"
	"net/http"
	"sync"
)

type Engine struct {
	Middlewares []Middleware
	Handler     http.Handler

	pool sync.Pool
}

func New() (e *Engine) {
	e = &Engine{}

	e.pool.New = func() any {
		return &Context{}
	}

	return
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO: router

	ctx := e.pool.Get().(*Context)
	ctx.Reset()
	ctx.Engine = e
	ctx.Req = r
	r = r.WithContext(context.WithValue(r.Context(), CtxKey{}, ctx))

	defer e.pool.Put(ctx)

	e.Handler.ServeHTTP(w, r)
}

func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e)
}

type Middleware func(http.Handler) http.Handler

func (e *Engine) Use(mws ...Middleware) {
	e.Middlewares = append(e.Middlewares, mws...)
}

func (e *Engine) Handle(h http.HandlerFunc) {
	e.Handler = compose(e.Middlewares, h)
}

func compose(mws []Middleware, h http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	return h
}

type CtxKey struct{}

type Context struct {
	Engine *Engine

	Req *http.Request
}

func (ctx *Context) Reset() {
	ctx.Engine = nil
	ctx.Req = nil
}
