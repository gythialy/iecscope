package main

// Just enough of the MCP stdio client to start and stop the simulator. The
// server speaks newline-delimited JSON-RPC, so a reader, a counter and a
// timeout are all it takes.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

type mcpClient struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	log    *tailBuffer
	next   int
	mu     sync.Mutex
	closed bool
}

type tailBuffer struct {
	mu  sync.Mutex
	max int
	buf []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}

func startMCP(binary string) (*mcpClient, error) {
	cmd := exec.Command(binary, "mcp", "--no-audit")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	log := &tailBuffer{max: 4096}
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start iecscope mcp: %w", err)
	}
	c := &mcpClient{cmd: cmd, in: in, out: bufio.NewReader(out), log: log}
	if err := c.request("initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "iecscope-e2e", "version": "0"},
	}, 5*time.Second); err != nil {
		_ = c.Close()
		return nil, err
	}
	if err := c.notify("notifications/initialized", map[string]any{}); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (c *mcpClient) write(msg map[string]any) error {
	raw, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = c.in.Write(append(raw, '\n'))
	return err
}

func (c *mcpClient) notify(method string, params map[string]any) error {
	return c.write(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

// request sends one call and waits for the reply carrying its id. A timeout
// closes the pipe so the read cannot outlive the harness.
func (c *mcpClient) request(method string, params map[string]any, timeout time.Duration) error {
	c.mu.Lock()
	c.next++
	id := c.next
	c.mu.Unlock()

	if err := c.write(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() {
		for {
			line, err := c.out.ReadBytes('\n')
			if err != nil {
				done <- fmt.Errorf("mcp %s: %w; server said: %s", method, err, c.log.String())
				return
			}
			var resp struct {
				ID    *int `json:"id"`
				Error *struct{ Message string }
			}
			if json.Unmarshal(line, &resp) != nil || resp.ID == nil || *resp.ID != id {
				continue
			}
			if resp.Error != nil {
				done <- fmt.Errorf("mcp %s: %s", method, resp.Error.Message)
				return
			}
			done <- nil
			return
		}
	}()

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		_ = c.Close()
		return fmt.Errorf("mcp %s timed out after %s", method, timeout)
	}
}

// toolCall runs one tool and returns its structured data.
func (c *mcpClient) toolCall(name string, args map[string]any, timeout time.Duration) (json.RawMessage, error) {
	c.mu.Lock()
	c.next++
	id := c.next
	c.mu.Unlock()

	if err := c.write(map[string]any{
		"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args},
	}); err != nil {
		return nil, err
	}

	result := make(chan struct {
		data json.RawMessage
		err  error
	}, 1)
	go func() {
		for {
			line, err := c.out.ReadBytes('\n')
			if err != nil {
				result <- struct {
					data json.RawMessage
					err  error
				}{nil, fmt.Errorf("mcp %s: %w; server said: %s", name, err, c.log.String())}
				return
			}
			var resp struct {
				ID     *int `json:"id"`
				Result struct {
					Structured json.RawMessage `json:"structuredContent"`
				} `json:"result"`
				Error *struct{ Message string } `json:"error"`
			}
			if json.Unmarshal(line, &resp) != nil || resp.ID == nil || *resp.ID != id {
				continue
			}
			if resp.Error != nil {
				result <- struct {
					data json.RawMessage
					err  error
				}{nil, fmt.Errorf("mcp %s: %s", name, resp.Error.Message)}
				return
			}
			result <- struct {
				data json.RawMessage
				err  error
			}{resp.Result.Structured, nil}
			return
		}
	}()

	select {
	case got := <-result:
		return got.data, got.err
	case <-time.After(timeout):
		_ = c.Close()
		return nil, fmt.Errorf("mcp %s timed out after %s", name, timeout)
	}
}

func (c *mcpClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	_ = c.in.Close()
	if c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
	_ = c.cmd.Wait()
	return nil
}
