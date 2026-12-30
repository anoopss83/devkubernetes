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
	kindNetwork  = "kind"
)

//go:embed local-registry-hosting.yaml
var localRegistryHosting string

const registryHostsTOML = `[host."http://kind-registry:5000"]
  capabilities = ["pull", "resolve"]
`

func ensureRegistry(run execFunc, cfg config, out io.Writer) error {
	existing, err := findRegistry(run)
	if err != nil {
		return err
	}
	if existing == "" {
		bind := fmt.Sprintf("127.0.0.1:%d:5000", cfg.Registry.Port)
		if err := run(out, "docker", "run", "-d", "--restart=always", "-p", bind,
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

func findRegistry(run execFunc) (string, error) {
	var ps bytes.Buffer
	if err := run(&ps, "docker", "ps", "-aq", "--filter", "name=^"+registryName+"$"); err != nil {
		return "", fmt.Errorf("look up registry container: %w", err)
	}
	return strings.TrimSpace(ps.String()), nil
}

func removeRegistry(run execFunc, out io.Writer) error {
	existing, err := findRegistry(run)
	if err != nil {
		return err
	}
	if existing == "" {
		return nil
	}
	if err := run(out, "docker", "rm", "-fv", registryName); err != nil {
		return fmt.Errorf("remove registry container: %w", err)
	}
	return nil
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

func mapRegistryOnNodes(run execFunc, cfg config, out io.Writer) error {
	var nodes bytes.Buffer
	if err := run(&nodes, "kind", "get", "nodes", "--name", clusterName); err != nil {
		return fmt.Errorf("list kind nodes: %w", err)
	}
	dir := fmt.Sprintf("/etc/containerd/certs.d/localhost:%d", cfg.Registry.Port)
	script := fmt.Sprintf("mkdir -p %s && printf '%%s' '%s' > %s/hosts.toml", dir, registryHostsTOML, dir)
	for _, node := range strings.Fields(nodes.String()) {
		if err := run(out, "docker", "exec", node, "sh", "-c", script); err != nil {
			return fmt.Errorf("map registry on node %s: %w", node, err)
		}
	}
	return nil
}

func applyRegistryHosting(run execFunc, dir string, cfg config, out io.Writer) error {
	rendered, err := render(localRegistryHosting, cfg)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "local-registry-hosting.yaml")
	if err := os.WriteFile(path, []byte(rendered), 0o600); err != nil {
		return err
	}
	if err := run(out, "kubectl", "--context", kubeContext, "apply", "-f", path); err != nil {
		return fmt.Errorf("apply registry hosting configmap: %w", err)
	}
	return nil
}
