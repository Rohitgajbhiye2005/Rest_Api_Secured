package middlewares

import (
	"compress/gzip"
	"fmt"

	// "fmt"
	"net/http"
	"strings"
)

func Compression(next http.Handler) http.Handler {
	fmt.Println("This is the compression middleware")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// check if client accept gzip coding
		fmt.Println("This is compression middleware returned...")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
		}

		// else we set the response header
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		// wrap the response writer
		w = &gzipresponsewriter{ResponseWriter: w, Writer: gz}
		// fmt.Println("sent response from  compression middleware")
		next.ServeHTTP(w, r)
	})
}

// gzipresponsewriter wraps http.Responsewritter to write gzipped responses
type gzipresponsewriter struct {
	http.ResponseWriter
	Writer *gzip.Writer
}

func (g *gzipresponsewriter) Write(b []byte) (int, error) {
	return g.Writer.Write(b)
}
