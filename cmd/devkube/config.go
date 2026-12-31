package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"text/template"

	"gopkg.in/yaml.v3"
)

const configPath = "config/devkube.yaml"

type config struct {
	Registry registryConfig `yaml:"registry"`
	Traefik  traefikConfig  `yaml:"traefik"`
	Kind     kindSettings   `yaml:"kind"`
}

type registryConfig struct {
	Port int `yaml:"port"`
}

type traefikConfig struct {
	ChartVersion string `yaml:"chartVersion"`
}

type kindSettings struct {
	NodeImage string `yaml:"nodeImage"`
}

func defaultConfig() config {
	return config{
		Registry: registryConfig{Port: 5001},
		Traefik:  traefikConfig{ChartVersion: "43.4.0"},
		Kind:     kindSettings{NodeImage: "kindest/node:v1.35.0"},
	}
}

func loadConfig(path string) (config, error) {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("read %s: %w", path, err)
	}
	return cfg, nil
}

func parseUp(args []string, path string, stderr io.Writer) (config, error) {
	cfg, err := loadConfig(path)
	if err != nil {
		return cfg, err
	}
	flags := flag.NewFlagSet("up", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.IntVar(&cfg.Registry.Port, "registry-port", cfg.Registry.Port, "host port for the local registry")
	flags.StringVar(&cfg.Traefik.ChartVersion, "traefik-chart-version", cfg.Traefik.ChartVersion, "Traefik Helm chart version")
	flags.StringVar(&cfg.Kind.NodeImage, "node-image", cfg.Kind.NodeImage, "kind node image")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	if flags.NArg() > 0 {
		return cfg, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return cfg, nil
}

func render(src string, cfg config) (string, error) {
	t, err := template.New("").Parse(src)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := t.Execute(&out, cfg); err != nil {
		return "", err
	}
	return out.String(), nil
}
