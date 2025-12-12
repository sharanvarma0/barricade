package tokenBucket

import (
	"log/slog"
	"os"
	"time"
)

/* This file captures all implementation for the token bucket rate limiting
* algorithm. 
* Implementation Data Structure: Stack
*/

type TokenBucket struct {
	restorationRate int
	tokenLimit int
	bucket []int
	TBLogger *slog.Logger
}


//Initialize a new TokenBucket. The restorationRate decides how fast tokens need to be restored
//in the bucket. The restoration rate is per second
//For eg: 3 will put 3 tokens into the bucket every second which basically means 3 requests per second as a rate limit
func Init(restorationRate, limit int) *TokenBucket {
	bucket := make([]int, limit)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	newBucket := &TokenBucket{restorationRate: restorationRate, tokenLimit: limit, bucket: bucket, TBLogger: logger}
	newBucket.TBLogger.Info("Token object initialized", "limit", limit, "rate", restorationRate)
	newBucket.TBLogger.Info("Initialized token restoration goroutine")
	go newBucket.addTokens()
	return newBucket
}

func (t *TokenBucket) addTokens() {
	for len(t.bucket) < cap(t.bucket) {
		for i := range(t.restorationRate) {
			t.bucket = append(t.bucket, i)
		}
		time.Sleep(1 * time.Second)
	}
}


func (t *TokenBucket) Limit(o interface{}) (interface{}, bool) {
	if len(t.bucket) != 0 {
		t.bucket = t.bucket[0:len(t.bucket)-1]
		return o, true
	}
	return nil, false
}
