package bootstrap

import "net/http"

func serverTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server-Timing", `edge;desc="helpdesk"`)
		next.ServeHTTP(w, r)
	})
}
