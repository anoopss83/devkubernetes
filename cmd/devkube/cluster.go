package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	clusterName = "devkube"
	kubeContext = "kind-devkube"
	smokeURL    = "http://localhost:80/"
)

//go:embed kind-config.yaml
var kindConfig string

//go:embed traefik-values.yaml
var traefikValues string

type execFunc func(stdout io.Writer, name string, args ...string) error

type probeFunc func(url string) (int, error)

func up(run execFunc, probe probeFunc, host hostFuncs, cfg config, out io.Writer) error {
	if err := preflight(run, host, cfg); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "devkube-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	var list bytes.Buffer
	if err := run(&list, "kind", "get", "clusters"); err != nil {
		return fmt.Errorf("list kind clusters: %w", err)
	}
	if hasCluster(list.String(), clusterName) {
		fmt.Fprintf(out, "cluster %q already exists\n", clusterName)
	} else {
		rendered, err := render(kindConfig, cfg)
		if err != nil {
			return err
		}
		cfgPath := filepath.Join(dir, "kind-config.yaml")
		if err := os.WriteFile(cfgPath, []byte(rendered), 0o600); err != nil {
			return err
		}
		if err := run(out, "kind", "create", "cluster", "--name", clusterName, "--config", cfgPath); err != nil {
			return err
		}
	}

	if err := ensureRegistry(run, cfg, out); err != nil {
		return err
	}
	if err := mapRegistryOnNodes(run, cfg, out); err != nil {
		return err
	}
	if err := applyRegistryHosting(run, dir, cfg, out); err != nil {
		return err
	}
	if err := installTraefik(run, dir, cfg, out); err != nil {
		return err
	}
	return smokeCheck(probe)
}

func hasCluster(list, name string) bool {
	for _, c := range strings.Fields(list) {
		if c == name {
			return true
		}
	}
	return false
}

func installTraefik(run execFunc, dir string, cfg config, out io.Writer) error {
	values := filepath.Join(dir, "traefik-values.yaml")
	if err := os.WriteFile(values, []byte(traefikValues), 0o600); err != nil {
		return err
	}
	if err := run(out, "helm", "repo", "add", "--force-update", "traefik", "https://traefik.github.io/charts"); err != nil {
		return fmt.Errorf("add traefik helm repo: %w", err)
	}
	if err := run(out, "helm", "repo", "update", "traefik"); err != nil {
		return fmt.Errorf("update traefik helm repo: %w", err)
	}
	if err := run(out, "helm", "upgrade", "--install", "traefik", "traefik/traefik",
		"--version", cfg.Traefik.ChartVersion,
		"--namespace", "traefik", "--create-namespace",
		"--kube-context", kubeContext,
		"-f", values); err != nil {
		return fmt.Errorf("install traefik: %w", err)
	}
	if err := run(out, "kubectl", "--context", kubeContext, "-n", "traefik",
		"rollout", "status", "deployment/traefik", "--timeout=180s"); err != nil {
		return fmt.Errorf("wait for traefik: %w", err)
	}
	return nil
}

func smokeCheck(probe probeFunc) error {
	status, err := probe(smokeURL)
	if err != nil {
		return fmt.Errorf("traefik is not answering on %s: %w", smokeURL, err)
	}
	if status != http.StatusNotFound {
		return fmt.Errorf("%s returned %d, want 404 from traefik", smokeURL, status)
	}
	return nil
}

func httpProbe(url string) (int, error) {
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func down(run execFunc, out io.Writer) error {
	return run(out, "kind", "delete", "cluster", "--name", clusterName)
}
