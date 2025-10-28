package glim

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestInsertAndSearch(t *testing.T) {
	r := NewRouter()
	r.Insert(http.MethodGet, "/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h, params := r.Search(http.MethodGet, "/api")
	if h == nil {
		t.Errorf("Search(GET, /api) returned nil handler, want non-nil")
	}
	want := map[string]string{}
	if diff := cmp.Diff(params, want); diff != "" {
		t.Errorf("Search(GET, /api) params mismatch (-got +want):\n%s", diff)
	}

	if h, _ := r.Search(http.MethodGet, "/apis"); h != nil {
		t.Errorf("Search(GET, /apis) returned non-nil handler, want nil")
	}

	if h, _ := r.Search(http.MethodPost, "/api"); h != nil {
		t.Errorf("Search(POST, /api) returned non-nil handler, want nil")
	}
}

func TestParamRoute(t *testing.T) {
	r := NewRouter()
	r.Insert(http.MethodGet, "/api/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h, params := r.Search(http.MethodGet, "/api/users/1")
	if h == nil {
		t.Errorf("Search(GET, /api/users/1) returned nil handler, want non-nil")
	}
	want := map[string]string{"id": "1"}
	if diff := cmp.Diff(params, want); diff != "" {
		t.Errorf("Search(GET, /api/users/1) params mismatch (-got +want):\n%s", diff)
	}
}

func TestRegexpRoute(t *testing.T) {
	r := NewRouter()
	r.Insert(http.MethodGet, "/api/users/{id:\\d+}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h, params := r.Search(http.MethodGet, "/api/users/1")
	if h == nil {
		t.Errorf("Search(GET, /api/users/1) returned nil handler, want non-nil")
	}
	want := map[string]string{"id": "1"}
	if diff := cmp.Diff(params, want); diff != "" {
		t.Errorf("Search(GET, /api/users/1) params mismatch (-got +want):\n%s", diff)
	}

	if h, _ := r.Search(http.MethodGet, "/api/users/a"); h != nil {
		t.Errorf("Search(GET, /api/users/a) returned non-nil handler, want nil")
	}
}

func TestWildcardRoute(t *testing.T) {
	r := NewRouter()
	r.Insert(http.MethodGet, "/static/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h, params := r.Search(http.MethodGet, "/static/js/app.js")
	if h == nil {
		t.Errorf("Search(GET, /static/js/app.js) returned nil handler, want non-nil")
	}
	want := map[string]string{"*": "js/app.js"}
	if diff := cmp.Diff(params, want); diff != "" {
		t.Errorf("Search(GET, /static/js/app.js) params mismatch (-got +want):\n%s", diff)
	}
}

func ExampleRouter() {
	r := NewRouter()
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	r.Insert(http.MethodGet, "/api/users", h)
	r.Insert(http.MethodPost, "/api/users", h)
	r.Insert(http.MethodGet, "/api/users/{id:[0-9]+}", h)
	r.Insert(http.MethodGet, "/api/users/{id:[a-z]+}", h)
	r.Insert(http.MethodPut, "/api/users/{id:[0-9]+}", h)
	r.Insert(http.MethodDelete, "/api/users/{id:[0-9]+}", h)
	r.Insert(http.MethodGet, "/api/users/{id:[0-9]+}/follow", h)
	r.Insert(http.MethodPost, "/api/users/{id:[0-9]+}/follow", h)
	r.Insert(http.MethodGet, "/api/orders", h)
	r.Insert(http.MethodPost, "/api/orders", h)
	r.Insert(http.MethodGet, "/api/orders/{id:[0-9]+}", h)
	r.Insert(http.MethodPut, "/api/orders/{id:[0-9]+}", h)
	r.Insert(http.MethodDelete, "/api/orders/{id:[0-9]+}", h)
	r.Insert(http.MethodGet, "/api/users/{id:[0-9]+}/orders", h)
	r.Insert(http.MethodGet, "/api/orders/{id:[0-9]+}/users", h)

	fmt.Print(r.root)
	// Output:
	// /
	// └── api
	//     ├── users [GET] [POST]
	//     │   ├── {id:[0-9]+} [GET] [PUT] [DELETE]
	//     │   │   ├── follow [GET] [POST]
	//     │   │   └── orders [GET]
	//     │   └── {id:[a-z]+} [GET]
	//     └── orders [GET] [POST]
	//         └── {id:[0-9]+} [GET] [PUT] [DELETE]
	//             └── users [GET]
}

func BenchmarkRouter(b *testing.B) {
	r := NewRouter()
	r.Insert(http.MethodGet, "/api/users", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	r.Insert(http.MethodGet, "/api/users/{id:[0-9]+}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	r.Insert(http.MethodGet, "/api/users/{id:[0-9]+}/{opt}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	b.ResetTimer()
	for b.Loop() {
		_, _ = r.Search(http.MethodGet, "/api/users/1/follow")
	}
}
