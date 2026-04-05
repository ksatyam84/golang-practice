package main

import (
    "fmt"
    "time"
    "sync"
)

type RateLimiter struct {
    mu sync.Mutex
    rl map[string][]time.Time
}
var rl *RateLimiter
func Initialize() *RateLimiter {
    if rl!=nil {
        return rl
    }
    return &RateLimiter{
        rl: make(map[string][]time.Time),
    }
}

func (r *RateLimiter) allow(
    maxLimit int,
    duration time.Duration,
    user string,
    reqTime time.Time,
) bool {

    r.mu.Lock()
    defer r.mu.Unlock()

    cutoff := reqTime.Add(-duration)

    for len(r.rl[user]) > 0 && r.rl[user][0].Before(cutoff) {
        r.rl[user] = r.rl[user][1:]
    }

    if len(r.rl[user]) == maxLimit {
        return false
    }

    r.rl[user] = append(r.rl[user], reqTime)
    return true
}

func main() {
    limiter := Initialize()
    now := time.Now()

    fmt.Println(limiter.allow(3, 30*time.Second, "user1", now))
}