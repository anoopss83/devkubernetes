package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeConfigFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "devkube.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigUsesBuiltInDefaultsWhenFileMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devkube.yaml")

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, defaultConfig()) {
		t.Errorf("config = %+v, want built-in defaults %+v", cfg, defaultConfig())
	}
}

func TestLoadConfigFileOverridesDefaultsAndKeepsUnsetKeys(t *testing.T) {
	path := writeConfigFile(t, `registry:
  port: 5002
kind:
  nodeImage: kindest/node:v1.34.0
`)

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Registry.Port != 5002 {
		t.Errorf("registry port = %d, want 5002 from the file", cfg.Registry.Port)
	}
	if cfg.Kind.NodeImage != "kindest/node:v1.34.0" {
		t.Errorf("node image = %q, want the file's image", cfg.Kind.NodeImage)
	}
	if cfg.Traefik.ChartVersion != defaultConfig().Traefik.ChartVersion {
		t.Errorf("chart version = %q, want the built-in default when the file omits it", cfg.Traefik.ChartVersion)
	}
}

func TestLoadConfigRejectsInvalidYAML(t *testing.T) {
	path := writeConfigFile(t, "registry: [\n")

	if _, err := loadConfig(path); err == nil {
		t.Fatal("loadConfig() error = nil, want a YAML parse error")
	}
}

func TestLoadConfigIgnoresHTTPPortInFile(t *testing.T) {
	path := writeConfigFile(t, "http:\n  port: 8080\n")

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, defaultConfig()) {
		t.Errorf("config = %+v, want the HTTP port ignored and defaults kept", cfg)
	}
}

func TestParseUpFlagsOverrideFile(t *testing.T) {
	path := writeConfigFile(t, "registry:\n  port: 5002\ntraefik:\n  chartVersion: 42.0.0\n")

	cfg, err := parseUp([]string{
		"--registry-port", "5003",
		"--traefik-chart-version", "44.0.0",
		"--node-image", "kindest/node:v1.34.0",
	}, path, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Registry.Port != 5003 {
		t.Errorf("registry port = %d, want 5003 from the flag", cfg.Registry.Port)
	}
	if cfg.Traefik.ChartVersion != "44.0.0" {
		t.Errorf("chart version = %q, want 44.0.0 from the flag", cfg.Traefik.ChartVersion)
	}
	if cfg.Kind.NodeImage != "kindest/node:v1.34.0" {
		t.Errorf("node image = %q, want the flag's image", cfg.Kind.NodeImage)
	}
}

func TestParseUpFileValueUsedWhenFlagAbsent(t *testing.T) {
	path := writeConfigFile(t, "traefik:\n  chartVersion: 42.0.0\n")

	cfg, err := parseUp([]string{"--registry-port", "5003"}, path, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Traefik.ChartVersion != "42.0.0" {
		t.Errorf("chart version = %q, want 42.0.0 from the file when no flag is set", cfg.Traefik.ChartVersion)
	}
}

func TestParseUpRejectsHTTPPortFlag(t *testing.T) {
	var stderr bytes.Buffer

	_, err := parseUp([]string{"--http-port", "8080"}, filepath.Join(t.TempDir(), "none.yaml"), &stderr)
	if err == nil {
		t.Fatal("parseUp() error = nil, want an unknown flag error for --http-port")
	}
	if !strings.Contains(stderr.String(), "http-port") {
		t.Errorf("stderr = %q, want it to name the unknown flag", stderr.String())
	}
}

func TestUpUsesConfiguredValues(t *testing.T) {
	f := newFakeRunner()
	cfg := defaultConfig()
	cfg.Registry.Port = 5002
	cfg.Traefik.ChartVersion = "44.0.0"
	cfg.Kind.NodeImage = "kindest/node:v1.34.0"

	if err := up(f.run, probeReturning(404, nil), healthyHost, cfg, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"docker run -d --restart=always -p 127.0.0.1:5002:5000 --network bridge --name kind-registry registry:3",
		"kind get nodes --name devkube",
		"helm upgrade --install traefik traefik/traefik --version 44.0.0 --namespace traefik --create-namespace --kube-context kind-devkube -f traefik-values.yaml",
	} {
		if !containsCall(f.calls, want) {
			t.Errorf("calls do not include %q", want)
		}
	}
	if !strings.Contains(f.files["kind-config.yaml"], "image: kindest/node:v1.34.0") {
		t.Errorf("kind config = %q, want the configured node image", f.files["kind-config.yaml"])
	}
	if !strings.Contains(f.files["local-registry-hosting.yaml"], `host: "localhost:5002"`) {
		t.Errorf("registry hosting = %q, want localhost:5002", f.files["local-registry-hosting.yaml"])
	}
}

func TestPreflightChecksConfiguredRegistryPort(t *testing.T) {
	f := newFakeRunner()
	cfg := defaultConfig()
	cfg.Registry.Port = 5002

	err := preflight(f.run, busyPorts("127.0.0.1:5002"), cfg)
	if err == nil || !strings.Contains(err.Error(), "port 5002") {
		t.Fatalf("preflight() error = %v, want it to name configured port 5002", err)
	}
}

func containsCall(calls []string, want string) bool {
	for _, c := range calls {
		if c == want {
			return true
		}
	}
	return false
}
