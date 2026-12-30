package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

type fakeRunner struct {
	clusters  string
	createErr error
	helmErr   error
	calls     []string
	config    string
	values    string
}

func (f *fakeRunner) run(stdout io.Writer, name string, args ...string) error {
	shown := append([]string{name}, args...)
	for i, a := range shown {
		if a == "--config" || a == "-f" {
			data, _ := os.ReadFile(shown[i+1])
			if a == "--config" {
				f.config = string(data)
				shown[i+1] = "CONFIG"
			} else {
				f.values = string(data)
				shown[i+1] = "VALUES"
			}
		}
	}
	f.calls = append(f.calls, strings.Join(shown, " "))

	switch {
	case name == "helm":
		return f.helmErr
	case args[0] == "get":
		io.WriteString(stdout, f.clusters)
	case args[0] == "create":
		return f.createErr
	}
	return nil
}

func probeReturning(status int, err error) probeFunc {
	return func(string) (int, error) { return status, err }
}

var traefikCalls = []string{
	"helm repo add --force-update traefik https://traefik.github.io/charts",
	"helm repo update traefik",
	"helm upgrade --install traefik traefik/traefik --version 43.4.0 --namespace traefik --create-namespace --kube-context kind-devkube -f VALUES",
	"kubectl --context kind-devkube -n traefik rollout status deployment/traefik --timeout=180s",
}

func TestUpCreatesClusterAndInstallsTraefikWhenAbsent(t *testing.T) {
	f := &fakeRunner{}

	if err := up(f.run, probeReturning(404, nil), io.Discard); err != nil {
		t.Fatal(err)
	}

	want := append([]string{
		"kind get clusters",
		"kind create cluster --name devkube --config CONFIG",
	}, traefikCalls...)
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if f.config != kindConfig {
		t.Errorf("config passed to kind differs from the embedded kind config")
	}
	if f.values != traefikValues {
		t.Errorf("values passed to helm differ from the embedded traefik values")
	}
}

func TestUpSkipsCreateButStillInstallsTraefikWhenClusterExists(t *testing.T) {
	f := &fakeRunner{clusters: "other\ndevkube\n"}
	var out bytes.Buffer

	if err := up(f.run, probeReturning(404, nil), &out); err != nil {
		t.Fatal(err)
	}

	want := append([]string{"kind get clusters"}, traefikCalls...)
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if !strings.Contains(out.String(), "already exists") {
		t.Errorf("output = %q, want a message that the cluster already exists", out.String())
	}
}

func TestUpReturnsCreateError(t *testing.T) {
	f := &fakeRunner{createErr: errors.New("boom")}

	if err := up(f.run, probeReturning(404, nil), io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from kind create")
	}
}

func TestUpStopsBeforeSmokeCheckWhenHelmFails(t *testing.T) {
	f := &fakeRunner{helmErr: errors.New("boom")}
	probed := false
	probe := func(string) (int, error) {
		probed = true
		return 404, nil
	}

	if err := up(f.run, probe, io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from helm")
	}
	if probed {
		t.Error("smoke check ran after helm failed")
	}
}

func TestUpFailsWhenPort80RefusesConnection(t *testing.T) {
	f := &fakeRunner{}

	err := up(f.run, probeReturning(0, errors.New("connection refused")), io.Discard)
	if err == nil {
		t.Fatal("up() error = nil, want smoke check failure")
	}
	if !strings.Contains(err.Error(), "http://localhost:80/") {
		t.Errorf("error = %q, want it to name http://localhost:80/", err)
	}
}

func TestUpFailsWhenPort80ReturnsNonTraefikStatus(t *testing.T) {
	f := &fakeRunner{}

	if err := up(f.run, probeReturning(200, nil), io.Discard); err == nil {
		t.Fatal("up() error = nil, want smoke check failure for status 200")
	}
}

func TestHTTPProbeReturnsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	status, err := httpProbe(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusNotFound {
		t.Errorf("status = %d, want %d", status, http.StatusNotFound)
	}
}

func TestDownDeletesCluster(t *testing.T) {
	f := &fakeRunner{}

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

func TestTraefikValuesServeHTTPOnPort80AsDefaultClass(t *testing.T) {
	for _, want := range []string{
		"hostPort: 80",
		"websecure:\n    enabled: false",
		"isDefaultClass: true",
	} {
		if !strings.Contains(traefikValues, want) {
			t.Errorf("traefik values missing %q", want)
		}
	}
}
