// Package stockfish talks to Stockfish over the UCI protocol and keeps a
// pool of Stockfish processes so many games and many candidate moves can be
// searched at the same time.
package stockfish

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Process is one running Stockfish. It is NOT safe for concurrent use; the
// Pool makes sure only one goroutine holds a Process at a time.
type Process struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan string // filled by a reader goroutine, closed when stdout ends
}

// Start launches the binary and performs the UCI handshake.
func Start(ctx context.Context, path string, threads, hashMB int) (*Process, error) {
	cmd := exec.Command(path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("stockfish: start %q: %w", path, err)
	}
	p := &Process{cmd: cmd, stdin: stdin, lines: make(chan string, 256)}

	// One goroutine per process turns stdout into a channel of lines, so the
	// rest of the code can select on it together with ctx.Done().
	go func() {
		defer close(p.lines)
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			p.lines <- sc.Text()
		}
	}()

	if err := p.send("uci"); err != nil {
		p.Kill()
		return nil, err
	}
	if _, err := p.waitFor(ctx, "uciok"); err != nil {
		p.Kill()
		return nil, err
	}
	p.send(fmt.Sprintf("setoption name Threads value %d", threads))
	p.send(fmt.Sprintf("setoption name Hash value %d", hashMB))
	if err := p.ready(ctx); err != nil {
		p.Kill()
		return nil, err
	}
	return p, nil
}

func (p *Process) send(cmd string) error {
	_, err := io.WriteString(p.stdin, cmd+"\n")
	return err
}

// waitFor reads lines until one starts with prefix. It returns every line it
// read (so callers can parse "info" lines) or an error if ctx ends first.
func (p *Process) waitFor(ctx context.Context, prefix string) ([]string, error) {
	var seen []string
	for {
		select {
		case <-ctx.Done():
			return seen, ctx.Err()
		case line, ok := <-p.lines:
			if !ok {
				return seen, errors.New("stockfish: process exited")
			}
			seen = append(seen, line)
			if strings.HasPrefix(line, prefix) {
				return seen, nil
			}
		}
	}
}

func (p *Process) ready(ctx context.Context) error {
	if err := p.send("isready"); err != nil {
		return err
	}
	_, err := p.waitFor(ctx, "readyok")
	return err
}

// Kill stops the process. Safe to call more than once.
func (p *Process) Kill() {
	_ = p.send("quit")
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	_ = p.cmd.Wait()
}

// SearchParams controls one "go" command.
type SearchParams struct {
	FEN         string
	SearchMoves []string // restrict the root to these moves (UCI "searchmoves")
	Depth       int
	Elo         int // 0 = full strength; else UCI_LimitStrength at this UCI_Elo
}

// Result of one search. Score is in centipawns from the side to move's view;
// mates are mapped to +/- (MateScore - plies).
type Result struct {
	BestMove string
	Score    int
	Depth    int
	Nodes    int64
}

const MateScore = 100000

// Search runs one search. If ctx is cancelled it sends "stop" and still waits
// briefly for "bestmove" so the process is left in a clean state.
func (p *Process) Search(ctx context.Context, sp SearchParams) (Result, error) {
	// Pool processes are shared, so each search sets its own strength: a game
	// at 1500 Elo must not leave the next game's scoring weakened.
	if sp.Elo > 0 {
		p.send(fmt.Sprintf("setoption name UCI_Elo value %d", sp.Elo))
	}
	p.send(fmt.Sprintf("setoption name UCI_LimitStrength value %t", sp.Elo > 0))
	if err := p.send("position fen " + sp.FEN); err != nil {
		return Result{}, err
	}
	goCmd := "go"
	if sp.Depth > 0 {
		goCmd += " depth " + strconv.Itoa(sp.Depth)
	}
	if len(sp.SearchMoves) > 0 {
		goCmd += " searchmoves " + strings.Join(sp.SearchMoves, " ")
	}
	if err := p.send(goCmd); err != nil {
		return Result{}, err
	}

	lines, err := p.waitFor(ctx, "bestmove")
	if err != nil && ctx.Err() != nil {
		// Deadline hit: ask Stockfish to stop and drain until bestmove.
		p.send("stop")
		drainCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		more, derr := p.waitFor(drainCtx, "bestmove")
		cancel()
		if derr != nil {
			return Result{}, fmt.Errorf("stockfish: did not stop cleanly: %w", derr)
		}
		lines = append(lines, more...)
	} else if err != nil {
		return Result{}, err
	}
	return parse(lines), nil
}

// parse reads the last "info ... score" line and the "bestmove" line.
func parse(lines []string) Result {
	var r Result
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == "bestmove" && len(f) > 1 {
			r.BestMove = f[1]
			continue
		}
		if f[0] != "info" {
			continue
		}
		for i := 1; i < len(f)-1; i++ {
			switch f[i] {
			case "depth":
				r.Depth, _ = strconv.Atoi(f[i+1])
			case "nodes":
				r.Nodes, _ = strconv.ParseInt(f[i+1], 10, 64)
			case "score":
				if i+2 < len(f) {
					v, _ := strconv.Atoi(f[i+2])
					switch f[i+1] {
					case "cp":
						r.Score = v
					case "mate":
						if v > 0 {
							r.Score = MateScore - v
						} else {
							r.Score = -MateScore - v
						}
					}
				}
			}
		}
	}
	return r
}
