package service

import (
	"fmt"
	"sync/atomic"
)

type IDGenerator struct{ sequence uint64 }

func (g *IDGenerator) Next(prefix string) string {
	value := atomic.AddUint64(&g.sequence, 1)
	return fmt.Sprintf("%s-%04d", prefix, value)
}
