package main

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

var preflightCalls = []string{"docker info --format {{.NCPU}} {{.MemTotal}}"}

func concat(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

var healthyHost = hostFuncs{
	lookPath:  func(string) (string, error) { return "/usr/local/bin/tool", nil },
	portInUse: func(string) bool { return false },
}

func missingTools(missing ...string) hostFuncs {
	return hostFuncs{
		lookPath: func(file string) (string, error) {
			for _, m := range missing {
				if m == file {
					return "", errors.New("not found")
				}
			}
			return "/usr/local/bin/" + file, nil
		},
		portInUse: func(string) bool { return false },
	}
}

func busyPorts(busy ...string) hostFuncs {
	return hostFuncs{
		lookPath: healthyHost.lookPath,
		portInUse: func(addr string) bool {
			for _, b := range busy {
				if b == addr {
					return true
				}
			}
			return false
		},
	}
}

func TestPreflightFailsWhenDockerIsNotRunning(t *testing.T) {
	f := newFakeRunner()
	f.failures["docker info"] = errors.New("cannot connect to the Docker daemon")

	err := preflight(f.run, healthyHost, defaultConfig())
	if err == nil || !strings.Contains(err.Error(), "Docker runtime is not running") {
		t.Fatalf("preflight() error = %v, want Docker runtime is not running", err)
	}
}

func TestPreflightNamesEveryMissingTool(t *testing.T) {
	f := newFakeRunner()

	err := preflight(f.run, missingTools("kustomize", "helm"), defaultConfig())
	if err == nil {
		t.Fatal("preflight() error = nil, want missing tools")
	}
	for _, want := range []string{"kustomize", "helm"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to name %s", err, want)
		}
	}
	if strings.Contains(err.Error(), "kind") {
		t.Errorf("error = %q, names kind, which is installed", err)
	}
}

func TestPreflightRejectsTooFewCPUs(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker info"] = "2 8589934592\n"

	err := preflight(f.run, healthyHost, defaultConfig())
	if err == nil || !strings.Contains(err.Error(), "2 CPUs") {
		t.Fatalf("preflight() error = %v, want it to report 2 CPUs", err)
	}
}

func TestPreflightRejectsTooLittleMemory(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker info"] = "4 4294967296\n"

	err := preflight(f.run, healthyHost, defaultConfig())
	if err == nil || !strings.Contains(err.Error(), "4.3 GB") {
		t.Fatalf("preflight() error = %v, want it to report 4.3 GB", err)
	}
}

func TestPreflightAcceptsDockerDesktopEightGigabyteSetting(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker info"] = "4 8318644224\n"

	if err := preflight(f.run, healthyHost, defaultConfig()); err != nil {
		t.Fatalf("preflight() error = %v, want nil for Docker Desktop's 8 GB setting", err)
	}
}

func TestPreflightFailsWhenPort80HeldByAnotherProcess(t *testing.T) {
	f := newFakeRunner()
	host := busyPorts("127.0.0.1:80")

	err := preflight(f.run, host, defaultConfig())
	if err == nil || !strings.Contains(err.Error(), "port 80") {
		t.Fatalf("preflight() error = %v, want it to name port 80", err)
	}
}

func TestPreflightAllowsPort80HeldByDevkubeCluster(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker port devkube-control-plane 80/tcp"] = "127.0.0.1:80\n"

	if err := preflight(f.run, busyPorts("127.0.0.1:80"), defaultConfig()); err != nil {
		t.Fatalf("preflight() error = %v, want nil when the devkube cluster holds port 80", err)
	}
}

func TestPreflightRejectsPort80PublishedOnAnotherPort(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker port devkube-control-plane 80/tcp"] = "127.0.0.1:8080\n"

	if err := preflight(f.run, busyPorts("127.0.0.1:80"), defaultConfig()); err == nil {
		t.Fatal("preflight() error = nil, want port 80 conflict; 8080 is not 80")
	}
}

func TestPreflightFailsWhenPort5001HeldByAnotherProcess(t *testing.T) {
	f := newFakeRunner()

	err := preflight(f.run, busyPorts("127.0.0.1:5001"), defaultConfig())
	if err == nil || !strings.Contains(err.Error(), "port 5001") {
		t.Fatalf("preflight() error = %v, want it to name port 5001", err)
	}
}

func TestPreflightAllowsPort5001HeldByRegistry(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker port kind-registry 5000/tcp"] = "127.0.0.1:5001\n"

	if err := preflight(f.run, busyPorts("127.0.0.1:5001"), defaultConfig()); err != nil {
		t.Fatalf("preflight() error = %v, want nil when the devkube registry holds 5001", err)
	}
}

func TestUpChangesNothingWhenPreflightFails(t *testing.T) {
	f := newFakeRunner()

	err := up(f.run, probeReturning(404, nil), missingTools("kustomize"), defaultConfig(), io.Discard)
	if err == nil {
		t.Fatal("up() error = nil, want missing kustomize")
	}
	if !reflect.DeepEqual(f.calls, preflightCalls) {
		t.Errorf("calls = %q, want only preflight calls %q", f.calls, preflightCalls)
	}
}
