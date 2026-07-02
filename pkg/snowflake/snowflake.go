package snowflake

import (
	"sync"
	"time"
)

const (
	epoch            int64 = 1680000000000
	workerIDBits     uint8 = 10
	sequenceBits     uint8 = 12
	maxWorkerID           = -1 ^ (-1 << workerIDBits)
	maxSequence           = -1 ^ (-1 << sequenceBits)
	workerIDShift   uint8 = sequenceBits
	timestampShift  uint8 = sequenceBits + workerIDBits
)

type Generator struct {
	mu            sync.Mutex
	lastTimestamp int64
	sequence      int64
	workerID      int64
}

func NewGenerator(workerID int64) *Generator {
	if workerID < 0 || workerID > int64(maxWorkerID) {
		workerID = 0
	}
	return &Generator{workerID: workerID}
}

func (g *Generator) NextID() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	timestamp := time.Now().UnixMilli()
	if timestamp == g.lastTimestamp {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			for timestamp <= g.lastTimestamp {
				timestamp = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTimestamp = timestamp

	return ((timestamp - epoch) << timestampShift) | (g.workerID << workerIDShift) | g.sequence
}
