package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const clusterName = "devkube"

//go:embed kind-config.yaml
var kindConfig string

type execFunc func(stdout io.Writer, name string, args ...string) error

func up(run execFunc, out io.Writer) error {
	var list bytes.Buffer
	if err := run(&list, "kind", "get", "clusters"); err != nil {
		return fmt.Errorf("list kind clusters: %w", err)
	}
	for _, name := range strings.Fields(list.String()) {
		if name == clusterName {
			fmt.Fprintf(out, "cluster %q already exists\n", clusterName)
			return nil
		}
	}

	dir, err := os.MkdirTemp("", "devkube-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	cfg := filepath.Join(dir, "kind-config.yaml")
	if err := os.WriteFile(cfg, []byte(kindConfig), 0o600); err != nil {
		return err
	}
	return run(out, "kind", "create", "cluster", "--name", clusterName, "--config", cfg)
}

func down(run execFunc, out io.Writer) error {
	return run(out, "kind", "delete", "cluster", "--name", clusterName)
}
