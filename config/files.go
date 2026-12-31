// Package config holds the cluster templates. They are compiled into the devkube binary.
package config

import _ "embed"

//go:embed kind-config.yaml
var KindConfig string

//go:embed traefik-values.yaml
var TraefikValues string

//go:embed local-registry-hosting.yaml
var LocalRegistryHosting string
