// Package proxy forwards verified requests from the gateway to the downstream
// service that owns the route.
package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"go.uber.org/zap"

	"github.com/eskapdk/spseicb-modern/pkg/response"
)

// Route binds a public path prefix to the downstream service serving it.
type Route struct {
	Prefix string
	Target string
}

// New builds a reverse proxy to target. A downstream that is unreachable is
// reported as 502 in the standard envelope — stack traces never reach clients.
func New(target string, log *zap.Logger) (*httputil.ReverseProxy, error) {
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	rp := httputil.NewSingleHostReverseProxy(parsed)
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Error("downstream unreachable",
			zap.String("target", target),
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = writeJSON(w, response.Response{
			Success: false,
			Error: &response.ErrorPayload{
				Code:    "BAD_GATEWAY",
				Message: "Downstream service is unavailable",
			},
		})
	}

	return rp, nil
}
