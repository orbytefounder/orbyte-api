package internal

import (
 "errors"
 "sync"
 "time"
)

type ConnectionPool struct {
 mu sync.Mutex
 connections chan string
 maxSize int
}

func NewConnectionPool(size int) *ConnectionPool {
 if size <= 0 {
  size = 10
 }
 pool := &ConnectionPool{
  connections: make(chan string, size),
  maxSize: size,
 }
 for i := 0; i < size; i++ {
  pool.connections <- "db-connection-active"
 }
 return pool
}

func (p *ConnectionPool) Acquire(timeout time.Duration) (string, error) {
 timer := time.NewTimer(timeout)
 defer timer.Stop()

 select {
 case conn := <-p.connections:
  return conn, nil
 case <-timer.C:
  return "", errors.New("database connection timeout: pool is exhausted")
 }
}

func (p *ConnectionPool) Release(conn string) {
 p.mu.Lock()
 defer p.mu.Unlock()

 select {
 case p.connections <- conn:
 default:
 }
}
