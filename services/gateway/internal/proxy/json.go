package proxy

import (
	"encoding/json"
	"io"
)

// writeJSON encodes v to w. It exists because the reverse proxy ErrorHandler
// works with a raw http.ResponseWriter rather than a gin.Context.
func writeJSON(w io.Writer, v interface{}) error {
	return json.NewEncoder(w).Encode(v)
}
