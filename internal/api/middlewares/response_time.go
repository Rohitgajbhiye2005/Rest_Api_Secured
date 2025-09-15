package middlewares

import (
	"fmt"
	"net/http"
	"time"
)

func Response_time_middleware(next http.Handler) http.Handler {
	fmt.Println("This is the response time middleware  ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("This is the response time middleware returned ...")
		start := time.Now()
		// create a custom resoonse writer to capture the status code
		wrappedWriter := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		// calculate the duration
		duration := time.Since(start)
		w.Header().Set("X-Response-Time", duration.String())
		next.ServeHTTP(wrappedWriter, r)
		// //log the request details
		// fmt.Printf("Method: %s,URL: %s,Status: %d,Duration: %v\n", r.Method, r.URL, wrappedWriter.status, duration.String())
		// fmt.Println("Sent response in response time middleware")

	})

}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
