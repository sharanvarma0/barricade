package tokenBucket

import (
	"testing"
	"time"
	"log"
)

func initTokenBucket() *TokenBucket {
	return Init(3, 3)
}

func TestTokenBucket(t *testing.T) {
	testtb := initTokenBucket()
	fail, success := 0, 0
	for i := range(20) {
		_, allow := testtb.Limit(i)
		if allow {
			success += 1
		} else {
			fail += 1
		}
	}
	if success != 3 {
		t.Errorf("Fail: %d\n Success: %d\n Wanted Success: %d\n", fail, success, 3)
	}
	log.Printf("Success: %d\n Failed: %d\n", success, fail)
}


func TestTokenBucketSleep(t *testing.T) {
	testtb := initTokenBucket()
	fail, success := 0, 0
	for i := range(20) {
		_, allow := testtb.Limit(i)
		if allow {
			success += 1
			time.Sleep(100 * time.Millisecond)
		} else {
			fail += 1
		}
	}
	if success != 3 {
		t.Errorf("Fail: %d\n Success: %d\n Wanted Success: %d\n", fail, success, 3)
	}
	log.Printf("Success: %d\n Failed: %d\n", success, fail)
}
