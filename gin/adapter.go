package gin

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"github.com/gin-gonic/gin"
)

// Wrapper is the main extension point over gin.Engine
type Wrapper struct {
	*gin.Engine
	routes []RouteMeta
}

// RouteMeta tracks extracted metadata including optional schema hints
type RouteMeta struct {
	Method         string `json:"method"`
	Path           string `json:"path"`
	RequestSchema  string `json:"request_schema,omitempty"`
	ResponseSchema string `json:"response_schema,omitempty"`
}

// New creates a tracked Deskribe Engine wrapping classic Gin routing
func New(engine *gin.Engine) *Wrapper {
	return &Wrapper{
		Engine: engine,
	}
}

func (w *Wrapper) track(method, path string, reqSchema, resSchema string) {
	w.routes = append(w.routes, RouteMeta{
		Method:         method,
		Path:           path,
		RequestSchema:  reqSchema,
		ResponseSchema: resSchema,
	})
}

// Schema returns a no-op Gin middleware that records request/response type names.
// Usage: r.POST("/orders", deskribe.Schema(CreateOrderReq{}, OrderRes{}), handler)
func Schema(req interface{}, res interface{}) gin.HandlerFunc {
	// Type names are captured at registration time via the adapter's Track call.
	// This middleware itself does nothing at runtime — zero overhead.
	return func(c *gin.Context) {
		c.Next()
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

// GET registers a GET route
func (w *Wrapper) GET(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	req, res := extractSchemaHints(handlers)
	w.track("GET", relativePath, req, res)
	return w.Engine.GET(relativePath, handlers...)
}

// POST registers a POST route
func (w *Wrapper) POST(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	req, res := extractSchemaHints(handlers)
	w.track("POST", relativePath, req, res)
	return w.Engine.POST(relativePath, handlers...)
}

// PUT registers a PUT route
func (w *Wrapper) PUT(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	req, res := extractSchemaHints(handlers)
	w.track("PUT", relativePath, req, res)
	return w.Engine.PUT(relativePath, handlers...)
}

// DELETE registers a DELETE route
func (w *Wrapper) DELETE(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	req, res := extractSchemaHints(handlers)
	w.track("DELETE", relativePath, req, res)
	return w.Engine.DELETE(relativePath, handlers...)
}

// PATCH registers a PATCH route
func (w *Wrapper) PATCH(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	req, res := extractSchemaHints(handlers)
	w.track("PATCH", relativePath, req, res)
	return w.Engine.PATCH(relativePath, handlers...)
}

// extractSchemaHints is a placeholder — in the current design, Schema() is a
// no-op middleware, and SchemaRoute() below is the explicit API for hints.
func extractSchemaHints(handlers []gin.HandlerFunc) (string, string) {
	return "", ""
}

// SchemaRoute registers a route with explicit schema type hints via reflect.
// Usage: w.SchemaRoute("POST", "/orders", CreateOrderReq{}, OrderRes{}, handler)
func (w *Wrapper) SchemaRoute(method, path string, reqType, resType interface{}, handlers ...gin.HandlerFunc) {
	reqName := typeName(reqType)
	resName := typeName(resType)
	w.track(method, path, reqName, resName)

	switch method {
	case "GET":
		w.Engine.GET(path, handlers...)
	case "POST":
		w.Engine.POST(path, handlers...)
	case "PUT":
		w.Engine.PUT(path, handlers...)
	case "DELETE":
		w.Engine.DELETE(path, handlers...)
	case "PATCH":
		w.Engine.PATCH(path, handlers...)
	}
}

// Run starts the server, or in scan mode dumps routes to .deskribe/api.json
func (w *Wrapper) Run(addr ...string) error {
	if os.Getenv("DESKRIBE_SCAN") == "true" {
		fmt.Println("[Deskribe] Scan mode active — dumping routes...")

		os.MkdirAll(".deskribe", 0755)

		payload := map[string]interface{}{
			"source": "gin",
			"spec":   "openapi-3.x",
			"routes": w.routes,
		}

		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}

		return os.WriteFile(".deskribe/api.json", data, 0644)
	}

	return w.Engine.Run(addr...)
}
