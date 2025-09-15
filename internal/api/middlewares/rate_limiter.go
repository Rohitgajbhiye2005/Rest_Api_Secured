package middlewares

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	mu        sync.Mutex
	Visitors  map[string]int
	limit     int
	resetTime time.Duration
}

func NewRateLimiter(limit int, resetTime time.Duration) *rateLimiter {
	rl := &rateLimiter{
		Visitors:  make(map[string]int),
		limit:     limit,
		resetTime: resetTime,
	}
	//start the reset routine
	go rl.resetVisitorCount()
	return rl
}

func (rl *rateLimiter) resetVisitorCount() {
	for {
		time.Sleep(rl.resetTime)
		rl.mu.Lock()
		rl.Visitors = make(map[string]int)
		rl.mu.Unlock()
	}
}

func (rl *rateLimiter) Middleware(next http.Handler) http.Handler {
	fmt.Println("This is the rate limiter middleware")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("This is the rate limiter middleware returned ....")
		rl.mu.Lock()
		defer rl.mu.Unlock()

		visitorIp := r.RemoteAddr //you might need to extract the IP of the client
		rl.Visitors[visitorIp]++
		// fmt.Printf("Visitor count from %v is %v\n ", visitorIp, rl.Visitors[visitorIp])
		if rl.Visitors[visitorIp] > rl.limit {
			http.Error(w, "To many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
