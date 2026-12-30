package main

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestEnsureRegistryStartsContainerWhenAbsent(t *testing.T) {
	f := newFakeRunner()

	if err := ensureRegistry(f.run, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"docker ps -aq --filter name=^kind-registry$",
		"docker run -d --restart=always -p 127.0.0.1:5001:5000 --network bridge --name kind-registry registry:3",
		"docker network inspect kind -f {{range .Containers}}{{.Name}} {{end}}",
		"docker network connect kind kind-registry",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

func TestEnsureRegistryLeavesExistingContainerAlone(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker ps"] = "3f2a9c1b\n"
	f.stdout["docker network inspect"] = "devkube-control-plane kind-registry \n"

	if err := ensureRegistry(f.run, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	for _, c := range f.calls {
		if strings.HasPrefix(c, "docker run") || strings.HasPrefix(c, "docker network connect") {
			t.Errorf("unexpected call %q for an existing, connected registry", c)
		}
	}
}

func TestEnsureRegistryStartsExistingStoppedContainer(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker ps"] = "3f2a9c1b\n"
	f.stdout["docker network inspect"] = "devkube-control-plane kind-registry \n"

	if err := ensureRegistry(f.run, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"docker ps -aq --filter name=^kind-registry$",
		"docker start kind-registry",
		"docker network inspect kind -f {{range .Containers}}{{.Name}} {{end}}",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

func TestEnsureRegistryConnectsWhenNotOnKindNetwork(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker network inspect"] = "devkube-control-plane \n"

	if err := ensureRegistry(f.run, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	last := f.calls[len(f.calls)-1]
	if last != "docker network connect kind kind-registry" {
		t.Errorf("last call = %q, want the network connect", last)
	}
}

func TestEnsureRegistryReturnsRunError(t *testing.T) {
	f := newFakeRunner()
	f.failures["docker run"] = errors.New("port is allocated")

	if err := ensureRegistry(f.run, defaultConfig(), io.Discard); err == nil {
		t.Fatal("ensureRegistry() error = nil, want error from docker run")
	}
}

func TestMapRegistryOnEveryNode(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get nodes"] = "devkube-control-plane\ndevkube-worker\n"

	if err := mapRegistryOnNodes(f.run, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	var execs []string
	for _, c := range f.calls {
		if strings.HasPrefix(c, "docker exec") {
			execs = append(execs, c)
		}
	}
	if len(execs) != 2 {
		t.Fatalf("docker exec calls = %d, want one per node: %q", len(execs), execs)
	}
	for i, node := range []string{"devkube-control-plane", "devkube-worker"} {
		if !strings.HasPrefix(execs[i], "docker exec "+node+" sh -c ") {
			t.Errorf("exec %d = %q, want it to target %s", i, execs[i], node)
		}
		for _, want := range []string{
			"mkdir -p /etc/containerd/certs.d/localhost:5001",
			"/etc/containerd/certs.d/localhost:5001/hosts.toml",
			`[host."http://kind-registry:5000"]`,
			`capabilities = ["pull", "resolve"]`,
		} {
			if !strings.Contains(execs[i], want) {
				t.Errorf("exec %d = %q, missing %q", i, execs[i], want)
			}
		}
	}
}

func TestMapRegistryFailsWhenNodeWriteFails(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get nodes"] = "devkube-control-plane\n"
	f.failures["docker exec"] = errors.New("no such container")

	if err := mapRegistryOnNodes(f.run, defaultConfig(), io.Discard); err == nil {
		t.Fatal("mapRegistryOnNodes() error = nil, want error from docker exec")
	}
}

func TestApplyRegistryHostingConfigMap(t *testing.T) {
	f := newFakeRunner()

	if err := applyRegistryHosting(f.run, t.TempDir(), defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{"kubectl --context kind-devkube apply -f local-registry-hosting.yaml"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	for _, want := range []string{
		"name: local-registry-hosting",
		"namespace: kube-public",
		`host: "localhost:5001"`,
	} {
		if !strings.Contains(f.files["local-registry-hosting.yaml"], want) {
			t.Errorf("ConfigMap missing %q", want)
		}
	}
}
