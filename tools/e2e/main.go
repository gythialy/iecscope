// Command e2e checks iecscope against an implementation it shares no code with.
//
// Direction A: `iecscope run` faces a reference outstation written from the
// standard (reference_peer.go), so what is measured is the frames this app
// sends — including the 1-octet information object of C_IC_NA_1. Direction B: a
// go-iecp5 master interrogates the simulator started through MCP. Both have to
// see a monitor ASDU come back; a timeout means the two ends disagree, which
// the in-repo loopback cannot see because both ends are g60870.
//
// The tool is not part of `make check`: it needs a second protocol stack and a
// free port. Run it with `make e2e`.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// The plans travel with the tool: running it from another directory must not
// depend on the working directory.
//
//go:embed plans/*.yaml
var plans embed.FS

func main() {
	var (
		binary  = flag.String("iecscope", "bin/iecscope", "path to the iecscope binary")
		outAddr = flag.String("outstation", "127.0.0.1:24040", "address the reference outstation listens on")
		simAddr = flag.String("sim", "127.0.0.1:24041", "address the simulator listens on")
		step    = flag.Duration("timeout", 10*time.Second, "bound on each direction")
		verbose = flag.Bool("v", false, "log the APCI frames of both third-party ends")
		serve   = flag.String("serve", "", "run only the reference outstation on this address and wait")
	)
	flag.Parse()
	logFrames = *verbose

	if *serve != "" {
		peer, err := startReferencePeer(*serve)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer func() { _ = peer.Close() }()
		fmt.Printf("reference outstation on %s\n", *serve)
		select {}
	}

	if _, err := os.Stat(*binary); err != nil {
		fmt.Fprintf(os.Stderr, "iecscope binary %q: %v\nbuild it first: make build\n", *binary, err)
		os.Exit(2)
	}

	// The control run is the harness checking itself: both ends are ours, so a
	// failure here means the plumbing is wrong, not the protocol.
	if err := control(*binary, *simAddr, *step); err != nil {
		fmt.Fprintf(os.Stderr, "the harness itself is broken: %v\n", err)
		os.Exit(2)
	}
	fmt.Print("ok    control: iecscope master  ->  iecscope outstation\n")

	failed := 0
	if err := asMaster(*binary, *outAddr, "plans/round-trip.yaml", *step); err != nil {
		fmt.Printf("FAIL  iecscope master  ->  reference outstation\n      %v\n", err)
		failed++
	} else {
		fmt.Print("ok    iecscope master  ->  reference outstation\n")
	}
	if err := asOutstation(*binary, *simAddr, *step); err != nil {
		fmt.Printf("FAIL  third-party master  ->  iecscope outstation\n      %v\n", err)
		failed++
	} else {
		fmt.Print("ok    third-party master  ->  iecscope outstation\n")
	}

	if failed > 0 {
		fmt.Fprintf(os.Stderr, "\n%d of 2 directions failed. The two ends disagree on the wire; "+
			"the in-repo loopback cannot show this because both of its ends are g60870.\n", failed)
		os.Exit(1)
	}
}

// asMaster runs our master against the reference outstation, then checks what
// it put on the wire for the interrogation it was answered.
func asMaster(binary, addr, planPath string, timeout time.Duration) error {
	peer, err := startReferencePeer(addr)
	if err != nil {
		return err
	}
	defer func() { _ = peer.Close() }()

	if err := runPlan(binary, addr, planPath, timeout); err != nil {
		return err
	}
	if body := peer.InterrogationBody(); body != 1 {
		return fmt.Errorf("the master sent a C_IC_NA_1 with a %d-octet information object; "+
			"the standard carries the 1-octet QOI", body)
	}
	return nil
}

// control proves the harness can report success at all: both ends are g60870.
func control(binary, simAddr string, timeout time.Duration) error {
	mcp, err := startMCP(binary)
	if err != nil {
		return err
	}
	defer func() { _ = mcp.Close() }()

	addr, err := startSim(mcp, simAddr, timeout)
	if err != nil {
		return err
	}
	defer stopSim(mcp)
	return runPlan(binary, addr, "plans/control.yaml", timeout)
}

// runPlan fills the plan's address in and runs it against addr.
func runPlan(binary, addr, planPath string, timeout time.Duration) error {
	tpl, err := plans.ReadFile(planPath)
	if err != nil {
		return fmt.Errorf("read the plan template: %w", err)
	}
	plan := strings.ReplaceAll(string(tpl), "__ADDR__", addr)
	f, err := os.CreateTemp("", "iecscope-e2e-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(plan); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	level := "info"
	if logFrames {
		level = "debug"
	}
	run := exec.Command(binary, "run", "-l", level, f.Name())
	done := make(chan error, 1)
	var out []byte
	go func() {
		var runErr error
		out, runErr = run.CombinedOutput()
		done <- runErr
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%v\n      %s", err, lastLines(string(out), 24))
		}
		return nil
	case <-time.After(timeout):
		if run.Process != nil {
			_ = run.Process.Kill()
		}
		<-done
		return fmt.Errorf("`iecscope run` did not finish within %s\n      %s", timeout, lastLines(string(out), 24))
	}
}

// asOutstation runs their master against our simulator, started through MCP so
// the harness uses the same entry an agent would.
func asOutstation(binary, addr string, timeout time.Duration) error {
	mcp, err := startMCP(binary)
	if err != nil {
		return err
	}
	defer func() { _ = mcp.Close() }()

	started, err := startSim(mcp, addr, timeout)
	if err != nil {
		return err
	}
	defer stopSim(mcp)
	return interrogate(started, timeout)
}

// startSim starts the simulator through MCP and returns the address it bound.
func startSim(mcp *mcpClient, addr string, timeout time.Duration) (string, error) {
	started, err := mcp.toolCall("sim_start", map[string]any{
		"listen": addr,
		"ca":     1,
		"points": []map[string]any{
			{"ioa": int(pointSwitch), "kind": "single", "value": "on"},
			{"ioa": int(pointFloat), "kind": "float", "value": 12.48},
		},
	}, timeout)
	if err != nil {
		return "", err
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Address string `json:"address"`
		} `json:"data"`
	}
	if err := json.Unmarshal(started, &envelope); err != nil || !envelope.OK {
		return "", fmt.Errorf("sim_start did not answer a running simulator: %s", string(started))
	}
	return envelope.Data.Address, nil
}

func stopSim(mcp *mcpClient) {
	_, _ = mcp.toolCall("sim_stop", map[string]any{}, 3*time.Second)
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n      ")
}
