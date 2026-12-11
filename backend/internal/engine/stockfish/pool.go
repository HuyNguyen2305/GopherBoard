package stockfish

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// Pool is a fixed-size set of Stockfish processes. The buffered channel is the
// whole synchronisation story: receiving from it borrows a process, sending
// back returns it, and when it is empty callers wait (or give up when their
// ctx ends).
type Pool struct {
	path          string
	threads, hash int
	free          chan *Process
	closeOnce     sync.Once
	done          chan struct{} // closed by Close; stops restart retries
}

// NewPool starts size processes in parallel.
func NewPool(ctx context.Context, path string, size, threadsPerProc, hashMB int) (*Pool, error) {
	p := &Pool{path: path, threads: threadsPerProc, hash: hashMB, free: make(chan *Process, size), done: make(chan struct{})}

	type started struct {
		proc *Process
		err  error
	}
	results := make(chan started, size)
	for i := 0; i < size; i++ {
		go func() {
			proc, err := Start(ctx, path, threadsPerProc, hashMB)
			results <- started{proc, err}
		}()
	}
	var firstErr error
	for i := 0; i < size; i++ {
		r := <-results
		if r.err != nil {
			if firstErr == nil {
				firstErr = r.err
			}
			continue
		}
		p.free <- r.proc
	}
	if firstErr != nil {
		p.Close()
		return nil, fmt.Errorf("stockfish pool: %w", firstErr)
	}
	return p, nil
}

// Size is the number of processes the pool holds.
func (p *Pool) Size() int { return cap(p.free) }

// Search borrows a process, runs one search and gives the process back. If
// the process breaks it is replaced with a fresh one.
func (p *Pool) Search(ctx context.Context, sp SearchParams) (Result, error) {
	var proc *Process
	select {
	case proc = <-p.free:
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}

	res, err := proc.Search(ctx, sp)
	if err != nil {
		// Any error (even with an expired ctx) leaves the process in an unknown
		// state, e.g. an unread "bestmove" line: replace it. A clean timeout
		// returns err == nil, so it never gets here.
		log.Printf("stockfish: replacing broken process: %v", err)
		proc.Kill()
		go p.restart()
		return res, err
	}
	p.free <- proc
	return res, err
}

// restart starts a replacement process, retrying every second until it works
// or the pool is closed, so a failed start never shrinks the pool for good.
func (p *Pool) restart() {
	for {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		fresh, err := Start(sctx, p.path, p.threads, p.hash)
		cancel()
		if err == nil {
			select {
			case <-p.done:
				fresh.Kill()
			default:
				p.free <- fresh
			}
			return
		}
		log.Printf("stockfish: could not restart: %v", err)
		select {
		case <-p.done:
			return
		case <-time.After(time.Second):
		}
	}
}

// Close kills every idle process. Call it once at shutdown.
func (p *Pool) Close() {
	p.closeOnce.Do(func() {
		close(p.done)
		for {
			select {
			case proc := <-p.free:
				proc.Kill()
			default:
				return
			}
		}
	})
}
