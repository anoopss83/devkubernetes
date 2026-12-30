package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	clusterName          = "devkube"
	kubeContext          = "kind-devkube"
	smokeURL             = "http://localhost:80/"
	containerdPatchCheck = `grep -q 'config_path = "/etc/containerd/certs.d"' /etc/containerd/config.toml`
)

type helmReleaseEntry struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Chart  string `json:"chart"`
}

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
		if err := run(io.Discard, "docker", "exec", controlPlane, "sh", "-c", containerdPatchCheck); err != nil {
			return fmt.Errorf("cluster %q was created without the containerd registry patch; run devkube down, then devkube up: %w", clusterName, err)
		}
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
	current, err := traefikCurrent(run, cfg)
	if err != nil {
		return err
	}
	if !current {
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
	}
	if err := run(out, "kubectl", "--context", kubeContext, "-n", "traefik",
		"rollout", "status", "deployment/traefik", "--timeout=180s"); err != nil {
		return fmt.Errorf("wait for traefik: %w", err)
	}
	return nil
}

func traefikCurrent(run execFunc, cfg config) (bool, error) {
	var list bytes.Buffer
	if err := run(&list, "helm", "list", "-n", "traefik", "--kube-context", kubeContext, "-o", "json"); err != nil {
		return false, fmt.Errorf("list traefik release: %w", err)
	}
	var releases []helmReleaseEntry
	if err := json.Unmarshal(list.Bytes(), &releases); err != nil {
		return false, fmt.Errorf("read traefik release list: %w", err)
	}
	for _, r := range releases {
		if r.Name != "traefik" {
			continue
		}
		if r.Status != "deployed" || r.Chart != "traefik-"+cfg.Traefik.ChartVersion {
			return false, nil
		}
		var got bytes.Buffer
		if err := run(&got, "helm", "get", "values", "traefik", "-n", "traefik", "--kube-context", kubeContext, "-o", "json"); err != nil {
			return false, fmt.Errorf("read traefik values: %w", err)
		}
		return sameValues(got.Bytes(), traefikValues)
	}
	return false, nil
}

func sameValues(deployed []byte, src string) (bool, error) {
	var current any
	if err := json.Unmarshal(deployed, &current); err != nil {
		return false, fmt.Errorf("read deployed traefik values: %w", err)
	}
	var parsed any
	if err := yaml.Unmarshal([]byte(src), &parsed); err != nil {
		return false, fmt.Errorf("parse embedded traefik values: %w", err)
	}
	data, err := json.Marshal(parsed)
	if err != nil {
		return false, err
	}
	var want any
	if err := json.Unmarshal(data, &want); err != nil {
		return false, err
	}
	return reflect.DeepEqual(current, want), nil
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
	if err := run(out, "kind", "delete", "cluster", "--name", clusterName); err != nil {
		return fmt.Errorf("delete kind cluster: %w", err)
	}
	return removeRegistry(run, out)
}
