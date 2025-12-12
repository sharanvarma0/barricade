package leakyBucket


import (
	"log/slog"
	"os"
	"fmt"
)


type LeakyBucket struct {
	queueSize int
	queue []int
	logger *Logger
}

func Init(queueSize int) *LeakyBucket {
	localLogger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	localLogger.Info("Initialized New Logger for Leaky Bucket")
	localLogger.Info("Queue Size: ", queueSize)
	newQueue := make([]int, queueSize)
	newLeakyBucket := &leakyBucket{queueSize: queueSize, queue: newQueue, logger: localLogger}
	return newLeakyBucket
}

func (l *LeakyBucket) Enqueue(o interface{}) (bool, error) {
	if len(l.queue) == cap(l.queue) {
		l.logger.Info("Queue full. Failed Enqueue")
		return false, fmt.Errorf("Queue full. Drop Request")
	}
	l.queue = append(l.queue, o)
	l.logger.Info("Appended request to queue")
	return true, nil
}

func (l *LeakyBucket) Dequeue() (interface{}, bool) {
	if len(l.queue) > 0 {
		slog.Info("Dequeuing next request")
		o := l.queue[0]
		l.queue = l.queue[1:]
		return o, true
	}
	slog.Info("Queue empty. Nothing to return")
	return nil, false
}
