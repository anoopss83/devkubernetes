# 011 — Host registry wired to the cluster

**What to build:** `devkube up` starts a `registry:3` container on the host, connects it to the kind network, and maps `localhost:5001` on each node to it. A developer can push an image on the host and run it in the cluster.

**Blocked by:** [009](009-cluster-up-and-down.md)

**Status:** done

- [x] `up` starts container `kind-registry` on `127.0.0.1:5001` with `--restart=always`, using `registry:3`.
- [x] `kind-registry` is connected to the `kind` Docker network.
- [x] Each node has a `localhost:5001` mapping to `http://kind-registry:5000`. The mapping is rewritten on every run.
- [x] A `local-registry-hosting` ConfigMap exists in `kube-public`.
- [x] `docker push localhost:5001/dev/<app>:<tag>` succeeds, and a pod in the cluster pulls and runs that image.
- [x] The registry's request log shows the node's GET for the image. The `crictl` "up to date" message is not evidence.
