package main

import (
	"bytes"
	"fmt"
	"net"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const (
	minCPUs        = 4
	minMemoryBytes = 8_000_000_000
	controlPlane   = clusterName + "-control-plane"
)

var requiredTools = []string{"kind", "kubectl", "kustomize", "helm"}

type lookPathFunc func(file string) (string, error)

type hostFuncs struct {
	lookPath  lookPathFunc
	portInUse func(addr string) bool
}

func productionHost() hostFuncs {
	return hostFuncs{lookPath: exec.LookPath, portInUse: portInUse}
}

func portInUse(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func preflight(run execFunc, host hostFuncs, cfg config) error {
	var info bytes.Buffer
	if err := run(&info, "docker", "info", "--format", "{{.NCPU}} {{.MemTotal}}"); err != nil {
		return fmt.Errorf("Docker runtime is not running: %w", err)
	}
	var cpus int
	var memory int64
	if _, err := fmt.Sscanf(info.String(), "%d %d", &cpus, &memory); err != nil {
		return fmt.Errorf("read Docker resources: %w", err)
	}

	var missing []string
	for _, tool := range requiredTools {
		if _, err := host.lookPath(tool); err != nil {
			missing = append(missing, tool)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing tools on PATH: %s", strings.Join(missing, ", "))
	}

	if cpus < minCPUs || memory < minMemoryBytes {
		return fmt.Errorf("Docker runtime has %d CPUs and %.1f GB memory; devkube needs at least %d CPUs and 8 GB",
			cpus, float64(memory)/1e9, minCPUs)
	}

	if err := checkPort(run, host, 80, controlPlane, "80/tcp"); err != nil {
		return err
	}
	return checkPort(run, host, cfg.Registry.Port, registryName, "5000/tcp")
}

func checkPort(run execFunc, host hostFuncs, port int, owner, containerPort string) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	if !host.portInUse(addr) {
		return nil
	}
	var published bytes.Buffer
	if err := run(&published, "docker", "port", owner, containerPort); err == nil &&
		slices.Contains(strings.Fields(published.String()), addr) {
		return nil
	}
	return fmt.Errorf("port %d is in use by another process; free it and run devkube up again", port)
}
