package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	registryName = "kind-registry"
	registryBind = "127.0.0.1:5001:5000"
	registryHost = "localhost:5001"
	kindNetwork  = "kind"
)

//go:embed local-registry-hosting.yaml
var localRegistryHosting string

const registryHostsTOML = `[host."http://kind-registry:5000"]
  capabilities = ["pull", "resolve"]
`

func ensureRegistry(run execFunc, out io.Writer) error {
	var ps bytes.Buffer
	if err := run(&ps, "docker", "ps", "-aq", "--filter", "name=^"+registryName+"$"); err != nil {
		return fmt.Errorf("look up registry container: %w", err)
	}
	if strings.TrimSpace(ps.String()) == "" {
		if err := run(out, "docker", "run", "-d", "--restart=always", "-p", registryBind,
			"--network", "bridge", "--name", registryName, "registry:3"); err != nil {
			return fmt.Errorf("start registry container: %w", err)
		}
	} else {
		if err := run(out, "docker", "start", registryName); err != nil {
			return fmt.Errorf("start existing registry container: %w", err)
		}
	}
	return connectRegistry(run, out)
}

func connectRegistry(run execFunc, out io.Writer) error {
	var members bytes.Buffer
	if err := run(&members, "docker", "network", "inspect", kindNetwork, "-f", "{{range .Containers}}{{.Name}} {{end}}"); err != nil {
		return fmt.Errorf("inspect kind network: %w", err)
	}
	if slices.Contains(strings.Fields(members.String()), registryName) {
		return nil
	}
	if err := run(out, "docker", "network", "connect", kindNetwork, registryName); err != nil {
		return fmt.Errorf("connect registry to kind network: %w", err)
	}
	return nil
}

func mapRegistryOnNodes(run execFunc, out io.Writer) error {
	var nodes bytes.Buffer
	if err := run(&nodes, "kind", "get", "nodes", "--name", clusterName); err != nil {
		return fmt.Errorf("list kind nodes: %w", err)
	}
	dir := "/etc/containerd/certs.d/" + registryHost
	script := fmt.Sprintf("mkdir -p %s && printf '%%s' '%s' > %s/hosts.toml", dir, registryHostsTOML, dir)
	for _, node := range strings.Fields(nodes.String()) {
		if err := run(out, "docker", "exec", node, "sh", "-c", script); err != nil {
			return fmt.Errorf("map registry on node %s: %w", node, err)
		}
	}
	return nil
}

func applyRegistryHosting(run execFunc, dir string, out io.Writer) error {
	path := filepath.Join(dir, "local-registry-hosting.yaml")
	if err := os.WriteFile(path, []byte(localRegistryHosting), 0o600); err != nil {
		return err
	}
	if err := run(out, "kubectl", "--context", kubeContext, "apply", "-f", path); err != nil {
		return fmt.Errorf("apply registry hosting configmap: %w", err)
	}
	return nil
}
