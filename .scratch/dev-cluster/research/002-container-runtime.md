# Container runtime for kind: findings (ticket 002)

Question: which container runtime should the dev-cluster bootstrap assume on macOS (Apple Silicon and Intel) and Linux, and what must a developer install first?

Legend: **Verified** = read in a primary source during this research. **Secondary** = third-party write-up or issue thread, not tested here. **Unverified** = not confirmed; needs a test run.

## Comparison

| Option | kind support | Host HTTP ingress (ports 80/443) | Footprint | Developer licence |
|---|---|---|---|---|
| Docker Desktop (macOS) | Supported. Verified: kind node IPs are not reachable from the macOS host, so use `extraPortMappings` ([kind known issues](https://kind.sigs.k8s.io/docs/user/known-issues/)). | `extraPortMappings` is the documented path ([kind known issues](https://kind.sigs.k8s.io/docs/user/known-issues/)). Port 80/443 binding not re-tested here. | Verified: ≥6 GB RAM, 8 GB recommended for node-image builds ([kind quick start](https://kind.sigs.k8s.io/docs/user/quick-start/)). | Verified: free only for personal, education, non-commercial OSS, and companies with fewer than 250 employees and less than $10M revenue. Larger organisations need a paid plan ([Docker licence page](https://docs.docker.com/subscription/desktop-license/)). Secondary: paid tiers listed as Pro $9, Team $15, Business $24 per user per month. |
| Colima, Docker runtime (macOS) | Verified: Colima's FAQ says the Docker runtime is fully compatible with kind ([Colima FAQ](https://colima.run/docs/faq/)). Intel and Apple Silicon supported ([Colima README](https://github.com/abiosoft/colima)). | Secondary: `extraPortMappings` land on the Colima VM and Colima forwards them to macOS ([cloud-prakhar kind macOS guide](https://github.com/cloud-prakhar/basic-installations/blob/main/kubernetes-cluster-setup/kind/macos.md)). Unverified here. One secondary troubleshooting note says mapped ports can be unreachable and suggests `kubectl port-forward` as a fallback. | Verified defaults: 2 CPU, 2 GiB RAM, 100 GiB disk ([Colima README](https://github.com/abiosoft/colima)). Too small for kind. Colima's own Kubernetes example uses `--cpus 4 --memory 8` ([Colima runtimes](https://colima.run/docs/runtimes/)). | Verified: MIT ([Colima README](https://github.com/abiosoft/colima)). No seat or company-size limits. |
| Podman, rootful machine (macOS) | Secondary: kind's Podman provider needs root inside the VM, so the machine must be rootful (`podman machine set --rootful`). Podman Desktop's own docs say to use the rootful connection for Kind ([Podman Desktop: creating a Podman machine](https://podman-desktop.io/docs/podman/creating-a-podman-machine)). Not tested. | Unverified. Podman issue [#21679](https://github.com/containers/podman/issues/21679) reports macOS refusing to bind specific privileged ports for rootless machines. Rootful behaviour not verified. Non-privileged hostPorts (8080/8443) avoid the question. | Verified: CPU and memory are set with `podman machine init --cpus/--memory` ([podman-machine-init](https://docs.podman.io/en/latest/markdown/podman-machine-init.1.html)). Default sizes not confirmed in the fetched docs. | Verified: Apache-2.0 ([Podman LICENSE](https://github.com/containers/podman/blob/main/LICENSE)). Podman Desktop is also Apache-2.0, with no per-seat fees ([Podman Desktop kind docs](https://podman-desktop.io/docs/kind); [Podman Desktop LICENSE](https://github.com/podman-desktop/podman-desktop/blob/main/LICENSE)). |
| Podman, rootless (macOS) | Not usable with kind by default. The machine is rootless unless changed, and kind needs root in the VM (see rootful row). | Not applicable. | Same as rootful. | Same as rootful. |
| Docker Engine (Linux) | Native. kind's primary provider. Verified: on Linux with Docker without Desktop, node IPs are reachable from the host without `extraPortMappings` ([kind configuration](https://kind.sigs.k8s.io/docs/user/configuration/)). | Verified: `extraPortMappings` is the kind-documented ingress method ([kind ingress](https://kind.sigs.k8s.io/docs/user/ingress/)). Rootful Docker can bind 80/443 as root. Not tested here. | No VM. Footprint is the host itself. Not measured. | Verified: Apache-2.0 ([moby LICENSE](https://github.com/moby/moby/blob/master/LICENSE)). |
| Docker, rootless (Linux) | Verified: supported by kind with `DOCKER_HOST=unix://${XDG_RUNTIME_DIR}/docker.sock` ([kind rootless](https://kind.sigs.k8s.io/docs/user/rootless/)). | Verified: binding 80/443 needs `net.ipv4.ip_unprivileged_port_start=80`, or use hostPort 8080/8443 ([kind rootless](https://kind.sigs.k8s.io/docs/user/rootless/)). | No VM. | Apache-2.0. |
| Podman, rootless (Linux) | Verified: supported with `KIND_EXPERIMENTAL_PROVIDER=podman`, but needs cgroup v2, delegation, iptables kernel modules, pids_limit, and sometimes `log_driver = "k8s-file"` ([kind rootless](https://kind.sigs.k8s.io/docs/user/rootless/)). | Same privileged-port rule as rootless Docker. | No VM. | Apache-2.0. |

## Recommendation

**macOS (Apple Silicon and Intel): Colima with the Docker runtime.**
- Install: `brew install colima docker kind kubectl`, then `colima start --cpus 4 --memory 8`.
- Why: free at any company size (MIT), standard `docker` CLI so kind runs unmodified, and no paid licence decision for the developer.
- Use hostPort 8080 and 8443 in the kind config, not 80/443. This is verified kind guidance for rootless setups, and it avoids the privileged-port question for the Colima forwarder. Ticket 003 should confirm host access.
- Fallback: Docker Desktop, only if the developer's organisation is under 250 employees and under $10M revenue. Otherwise it needs a paid plan.
- Alternative: rootful Podman machine plus `KIND_EXPERIMENTAL_PROVIDER=podman`. Choose it only if Apache-2.0 tooling is a hard requirement. It needs an extra rootful step and has the port uncertainty above.

**Linux: Docker Engine (rootful), installed from the distribution or docker.com.**
- Why: kind's primary provider, no VM, node IPs reachable from the host, and Apache-2.0.
- Use rootless Docker or rootless Podman only if a root daemon is not allowed. Both add sysctl or cgroup setup.

## Unverified (needs a test run before the bootstrap relies on it)
- Colima plus kind: `extraPortMappings` on a real cluster, including whether 80/443 bind on macOS. Secondary sources say yes with the caveat above.
- Rootful Podman on macOS: a full kind create, and whether 80/443 bind.
- Actual RAM and CPU use of a kind cluster on Colima versus Docker Desktop. Only documented minimums were found.
- Podman machine default CPU and memory values.
- Intel Mac specifics for Colima and Podman (only the Colima README mentions Intel).
- Current Docker Desktop paid prices (secondary source only).
- Side note: kind issue [#4085](https://github.com/kubernetes-sigs/kind/issues/4085) reports kubelet crash loops with `kindest/node:v1.35.0` on macOS arm64 (secondary). Pin the node image in ticket 001 and test it.

## Sources
- kind rootless: https://kind.sigs.k8s.io/docs/user/rootless/
- kind quick start: https://kind.sigs.k8s.io/docs/user/quick-start/
- kind known issues: https://kind.sigs.k8s.io/docs/user/known-issues/
- kind configuration: https://kind.sigs.k8s.io/docs/user/configuration/
- kind ingress: https://kind.sigs.k8s.io/docs/user/ingress/
- Docker Desktop licence: https://docs.docker.com/subscription/desktop-license/
- Colima README: https://github.com/abiosoft/colima
- Colima FAQ: https://colima.run/docs/faq/
- Colima runtimes: https://colima.run/docs/runtimes/
- Podman machine init: https://docs.podman.io/en/latest/markdown/podman-machine-init.1.html
- Podman LICENSE: https://github.com/containers/podman/blob/main/LICENSE
- Podman Desktop kind: https://podman-desktop.io/docs/kind
- Podman Desktop creating a machine: https://podman-desktop.io/docs/podman/creating-a-podman-machine
- Podman Desktop LICENSE: https://github.com/podman-desktop/podman-desktop/blob/main/LICENSE
- moby LICENSE: https://github.com/moby/moby/blob/master/LICENSE
- Podman issue #21679: https://github.com/containers/podman/issues/21679
- Secondary (not verified): https://github.com/cloud-prakhar/basic-installations/blob/main/kubernetes-cluster-setup/kind/macos.md
