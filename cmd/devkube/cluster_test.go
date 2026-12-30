package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type fakeKind struct {
	clusters  string
	createErr error
	calls     []string
	config    string
}

func (f *fakeKind) run(stdout io.Writer, name string, args ...string) error {
	shown := append([]string{name}, args...)
	for i, a := range shown {
		if a == "--config" {
			data, _ := os.ReadFile(shown[i+1])
			f.config = string(data)
			shown[i+1] = "CONFIG"
		}
	}
	f.calls = append(f.calls, strings.Join(shown, " "))

	switch args[0] {
	case "get":
		io.WriteString(stdout, f.clusters)
	case "create":
		return f.createErr
	}
	return nil
}

func TestUpCreatesClusterWhenAbsent(t *testing.T) {
	f := &fakeKind{}

	if err := up(f.run, io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"kind get clusters",
		"kind create cluster --name devkube --config CONFIG",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if f.config != kindConfig {
		t.Errorf("config passed to kind differs from the embedded kind config")
	}
}

func TestUpSkipsCreateWhenClusterExists(t *testing.T) {
	f := &fakeKind{clusters: "other\ndevkube\n"}
	var out bytes.Buffer

	if err := up(f.run, &out); err != nil {
		t.Fatal(err)
	}

	want := []string{"kind get clusters"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if !strings.Contains(out.String(), "already exists") {
		t.Errorf("output = %q, want a message that the cluster already exists", out.String())
	}
}

func TestUpReturnsCreateError(t *testing.T) {
	f := &fakeKind{createErr: errors.New("boom")}

	if err := up(f.run, io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from kind create")
	}
}

func TestDownDeletesCluster(t *testing.T) {
	f := &fakeKind{}

	if err := down(f.run, io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{"kind delete cluster --name devkube"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

func TestKindConfigMapsPortAndSetsRegistryPath(t *testing.T) {
	for _, want := range []string{
		"containerPort: 80",
		"hostPort: 80",
		`listenAddress: "127.0.0.1"`,
		`config_path = "/etc/containerd/certs.d"`,
	} {
		if !strings.Contains(kindConfig, want) {
			t.Errorf("kind config missing %q", want)
		}
	}
}
