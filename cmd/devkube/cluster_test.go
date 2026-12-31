package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	configfiles "github.com/anoopss83/devkubernetes/config"
	"gopkg.in/yaml.v3"
)

type fakeRunner struct {
	stdout   map[string]string
	failures map[string]error
	calls    []string
	files    map[string]string
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{
		stdout: map[string]string{
			"docker info": "16 8589934592\n",
			"helm list":   "[]",
		},
		failures: map[string]error{},
		files:    map[string]string{},
	}
}

func (f *fakeRunner) run(stdout io.Writer, name string, args ...string) error {
	shown := append([]string{name}, args...)
	for i, a := range shown {
		if a == "--config" || a == "-f" {
			data, _ := os.ReadFile(shown[i+1])
			base := filepath.Base(shown[i+1])
			f.files[base] = string(data)
			shown[i+1] = base
		}
	}
	cmd := strings.Join(shown, " ")
	f.calls = append(f.calls, cmd)

	for prefix, out := range f.stdout {
		if strings.HasPrefix(cmd, prefix) {
			io.WriteString(stdout, out)
		}
	}
	for prefix, err := range f.failures {
		if strings.HasPrefix(cmd, prefix) {
			return err
		}
	}
	return nil
}

func probeReturning(status int, err error) probeFunc {
	return func(string) (int, error) { return status, err }
}

var registryCalls = []string{
	"docker ps -aq --filter name=^kind-registry$",
	"docker run -d --restart=always -p 127.0.0.1:5001:5000 --network bridge --name kind-registry registry:3",
	"docker network inspect kind -f {{range .Containers}}{{.Name}} {{end}}",
	"docker network connect kind kind-registry",
	"kind get nodes --name devkube",
	"kubectl --context kind-devkube apply -f local-registry-hosting.yaml",
}

var traefikCalls = []string{
	"helm list -n traefik --kube-context kind-devkube -o json",
	"helm repo add --force-update traefik https://traefik.github.io/charts",
	"helm repo update traefik",
	"helm upgrade --install traefik traefik/traefik --version 43.4.0 --namespace traefik --create-namespace --kube-context kind-devkube -f traefik-values.yaml",
	"kubectl --context kind-devkube -n traefik rollout status deployment/traefik --timeout=180s",
}

func TestUpCreatesClusterAndInstallsTraefikWhenAbsent(t *testing.T) {
	f := newFakeRunner()

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}

	want := concat(preflightCalls, []string{
		"kind get clusters",
		"kind create cluster --name devkube --config kind-config.yaml",
	}, registryCalls, traefikCalls)
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	wantKind, err := render(configfiles.KindConfig, defaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if f.files["kind-config.yaml"] != wantKind {
		t.Errorf("config passed to kind differs from the rendered kind config")
	}
	if f.files["traefik-values.yaml"] != configfiles.TraefikValues {
		t.Errorf("values passed to helm differ from the embedded traefik values")
	}
}

func TestUpSkipsCreateButStillInstallsTraefikWhenClusterExists(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get clusters"] = "other\ndevkube\n"
	var out bytes.Buffer

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), &out); err != nil {
		t.Fatal(err)
	}

	want := concat(preflightCalls, []string{
		"kind get clusters",
		"docker exec devkube-control-plane sh -c " + containerdPatchCheck,
	}, registryCalls, traefikCalls)
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if !strings.Contains(out.String(), "already exists") {
		t.Errorf("output = %q, want a message that the cluster already exists", out.String())
	}
}

func helmRelease(chart string) string {
	return `[{"name":"traefik","namespace":"traefik","status":"deployed","chart":"` + chart + `"}]`
}

func valuesJSON(t *testing.T, src string) string {
	t.Helper()
	var v any
	if err := yaml.Unmarshal([]byte(src), &v); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func hasCallWithPrefix(calls []string, prefix string) bool {
	for _, c := range calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func TestUpChangesNothingOnHealthyEnvironment(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get clusters"] = "devkube\n"
	f.stdout["docker ps"] = "4f1c2b\n"
	f.stdout["docker network inspect"] = "devkube-control-plane kind-registry \n"
	f.stdout["helm list"] = helmRelease("traefik-43.4.0")
	f.stdout["helm get values"] = valuesJSON(t, configfiles.TraefikValues)

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"kind create", "docker run", "docker network connect", "helm repo ", "helm upgrade"} {
		if hasCallWithPrefix(f.calls, prefix) {
			t.Errorf("up changed the environment on a healthy run: call with prefix %q", prefix)
		}
	}
}

func TestUpReinstallsTraefikWhenChartVersionChanges(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get clusters"] = "devkube\n"
	f.stdout["helm list"] = helmRelease("traefik-43.3.0")
	f.stdout["helm get values"] = valuesJSON(t, configfiles.TraefikValues)

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if !hasCallWithPrefix(f.calls, "helm upgrade --install traefik traefik/traefik --version 43.4.0 ") {
		t.Errorf("calls = %q, want a helm upgrade to chart 43.4.0", f.calls)
	}
}

func TestUpReinstallsTraefikWhenValuesChange(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get clusters"] = "devkube\n"
	f.stdout["helm list"] = helmRelease("traefik-43.4.0")
	f.stdout["helm get values"] = "{}"

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if !hasCallWithPrefix(f.calls, "helm upgrade --install traefik traefik/traefik") {
		t.Errorf("calls = %q, want a helm upgrade when the values differ", f.calls)
	}
}

func TestUpStopsWhenClusterLacksContainerdPatch(t *testing.T) {
	f := newFakeRunner()
	f.stdout["kind get clusters"] = "devkube\n"
	f.failures["docker exec devkube-control-plane"] = errors.New("exit status 1")

	err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "devkube down") {
		t.Fatalf("up() error = %v, want a message to run devkube down and then devkube up", err)
	}
	for _, prefix := range []string{"kind delete", "kind create", "docker run", "helm "} {
		if hasCallWithPrefix(f.calls, prefix) {
			t.Errorf("call with prefix %q ran after the containerd check failed", prefix)
		}
	}
}

func TestUpReturnsCreateError(t *testing.T) {
	f := newFakeRunner()
	f.failures["kind create"] = errors.New("boom")

	if err := up(f.run, probeReturning(404, nil), healthyHost, defaultConfig(), io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from kind create")
	}
}

func TestUpStopsBeforeTraefikWhenRegistryFails(t *testing.T) {
	f := newFakeRunner()
	f.failures["docker run"] = errors.New("boom")
	probed := false
	probe := func(string) (int, error) {
		probed = true
		return 404, nil
	}

	if err := up(f.run, probe, healthyHost, defaultConfig(), io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from docker run")
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "helm ") {
			t.Errorf("helm ran after the registry failed: %q", c)
		}
	}
	if probed {
		t.Error("smoke check ran after the registry failed")
	}
}

func TestUpStopsBeforeSmokeCheckWhenHelmFails(t *testing.T) {
	f := newFakeRunner()
	f.failures["helm"] = errors.New("boom")
	probed := false
	probe := func(string) (int, error) {
		probed = true
		return 404, nil
	}

	if err := up(f.run, probe, healthyHost, defaultConfig(), io.Discard); err == nil {
		t.Fatal("up() error = nil, want error from helm")
	}
	if probed {
		t.Error("smoke check ran after helm failed")
	}
}

func TestUpFailsWhenPort80RefusesConnection(t *testing.T) {
	f := newFakeRunner()

	err := up(f.run, probeReturning(0, errors.New("connection refused")), healthyHost, defaultConfig(), io.Discard)
	if err == nil {
		t.Fatal("up() error = nil, want smoke check failure")
	}
	if !strings.Contains(err.Error(), "http://localhost:80/") {
		t.Errorf("error = %q, want it to name http://localhost:80/", err)
	}
}

func TestUpFailsWhenPort80ReturnsNonTraefikStatus(t *testing.T) {
	f := newFakeRunner()

	if err := up(f.run, probeReturning(200, nil), healthyHost, defaultConfig(), io.Discard); err == nil {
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

func TestDownDeletesClusterAndRegistryWithItsVolume(t *testing.T) {
	f := newFakeRunner()
	f.stdout["docker ps"] = "3f2a9c1b\n"

	if err := down(f.run, io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"kind delete cluster --name devkube",
		"docker ps -aq --filter name=^kind-registry$",
		"docker rm -fv kind-registry",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

func TestDownSkipsRegistryRemovalWhenAbsent(t *testing.T) {
	f := newFakeRunner()

	if err := down(f.run, io.Discard); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"kind delete cluster --name devkube",
		"docker ps -aq --filter name=^kind-registry$",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

func TestDownStopsBeforeRegistryWhenClusterDeleteFails(t *testing.T) {
	f := newFakeRunner()
	f.failures["kind delete"] = errors.New("boom")

	if err := down(f.run, io.Discard); err == nil {
		t.Fatal("down() error = nil, want error from kind delete")
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "docker ") {
			t.Errorf("docker ran after kind delete failed: %q", c)
		}
	}
}

func TestKindConfigMapsPortAndSetsRegistryPath(t *testing.T) {
	for _, want := range []string{
		"containerPort: 80",
		"hostPort: 80",
		`listenAddress: "127.0.0.1"`,
		`config_path = "/etc/containerd/certs.d"`,
	} {
		if !strings.Contains(configfiles.KindConfig, want) {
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
		if !strings.Contains(configfiles.TraefikValues, want) {
			t.Errorf("traefik values missing %q", want)
		}
	}
}
