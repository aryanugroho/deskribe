package chi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"

	"github.com/go-chi/chi/v5"
)

// Wrapper is the Deskribe instrumentation wrapper for chi.Router
type Wrapper struct {
	chi.Router
	schemaHints map[string]RouteMeta // key: "METHOD /path"
}

// RouteMeta tracks extracted metadata including optional schema hints
type RouteMeta struct {
	Method         string `json:"method"`
	Path           string `json:"path"`
	RequestSchema  string `json:"request_schema,omitempty"`
	ResponseSchema string `json:"response_schema,omitempty"`
}

// New wraps a chi.Router for Deskribe instrumentation
func New(r chi.Router) *Wrapper {
	return &Wrapper{
		Router:      r,
		schemaHints: make(map[string]RouteMeta),
	}
}

func typeName(v interface{}) string {
	if v == nil {
		return ""
	}
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t.Name()
}

// SchemaRoute registers a route with explicit schema type hints.
// Usage: w.SchemaRoute("POST", "/orders", CreateOrderReq{}, OrderRes{}, handler)
func (w *Wrapper) SchemaRoute(method, path string, reqType, resType interface{}, handler http.HandlerFunc) {
	key := method + " " + path
	w.schemaHints[key] = RouteMeta{
		Method:         method,
		Path:           path,
		RequestSchema:  typeName(reqType),
		ResponseSchema: typeName(resType),
	}

	switch method {
	case "GET":
		w.Router.Get(path, handler)
	case "POST":
		w.Router.Post(path, handler)
	case "PUT":
		w.Router.Put(path, handler)
	case "DELETE":
		w.Router.Delete(path, handler)
	case "PATCH":
		w.Router.Patch(path, handler)
	}
}

// Run starts the server, or in scan mode walks the router and dumps routes
func (w *Wrapper) Run(addr string) error {
	if os.Getenv("DESKRIBE_SCAN") == "true" {
		fmt.Println("[Deskribe] Chi scan mode active — walking route tree...")

		var routes []RouteMeta

		walker := func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
			key := method + " " + route
			if hint, ok := w.schemaHints[key]; ok {
				routes = append(routes, hint)
			} else {
				routes = append(routes, RouteMeta{
					Method: method,
					Path:   route,
				})
			}
			return nil
		}

		if err := chi.Walk(w.Router, walker); err != nil {
			return fmt.Errorf("chi route walk failed: %v", err)
		}

		os.MkdirAll(".deskribe", 0755)

		payload := map[string]interface{}{
			"source": "chi",
			"spec":   "openapi-3.x",
			"routes": routes,
		}

		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}

		return os.WriteFile(".deskribe/api.json", data, 0644)
	}

	return http.ListenAndServe(addr, w.Router)
}
