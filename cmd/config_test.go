package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/backend/dockerimpl"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner/k8srunner"
	"github.com/traPtitech/neoshowcase/pkg/util/cli"
)

func loadConfig(t *testing.T, yaml string) Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ns.yaml")
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0o600))
	var c Config
	cli.CobraOnInitializeFunc(&path, &c)()
	return c
}

func TestNewBuilder_RequiresRuntime(t *testing.T) {
	// The builder config of the docker setup before buildpack builds ran in containers of their own.
	c := loadConfig(t, `
components:
  builder:
    buildpack:
      helper:
        address: http://ns-builder:1235
`)
	_, err := NewBuilder(c)
	require.ErrorContains(t, err, "components.builder.buildpack.runtime is required")
}

func TestNewBuilder_RejectsUnknownRuntime(t *testing.T) {
	c := loadConfig(t, `
components:
  builder:
    buildpack:
      runtime: podman
`)
	_, err := NewBuilder(c)
	require.ErrorContains(t, err, "invalid components.builder.buildpack.runtime")
}

func TestNewBuilder_AcceptsTheRuntimeNamesOfTheController(t *testing.T) {
	// Building the k8s runtime fails outside a cluster on loading the in-cluster config, before connecting to the controller.
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	c := loadConfig(t, `
components:
  controller:
    token: token
  builder:
    buildpack:
      runtime: kubernetes
      k8s:
        namespace: builds
`)
	_, err := NewBuilder(c)
	require.ErrorIs(t, err, rest.ErrNotInCluster)
}

func TestProvideK8sRunnerOptions(t *testing.T) {
	c := loadConfig(t, `
components:
  builder:
    stepTimeout: 20m
    buildpack:
      runtime: k8s
      imagePullPolicy: Never
      k8s:
        namespace: builds
        resources:
          limits:
            cpu: "3"
`)
	builderConfig, err := provideBuilderConfig(c)
	require.NoError(t, err)
	opts, err := provideK8sRunnerOptions(c, builderConfig)
	require.NoError(t, err)

	hostname, err := os.Hostname()
	require.NoError(t, err)
	var want k8srunner.Options
	want.Config.Namespace = "builds"
	want.Config.Resources.Limits.CPU = "3"
	want.Hostname = hostname
	want.PullPolicy = isolatedrunner.PullNever
	want.ActiveDeadline = 20 * time.Minute
	require.Equal(t, want, opts)
}

func TestProvideRunners_WithDefaults(t *testing.T) {
	c := loadConfig(t, `
components:
  builder:
    buildpack:
      k8s:
        namespace: builds
`)
	builderConfig, err := provideBuilderConfig(c)
	require.NoError(t, err)

	t.Run("k8s", func(t *testing.T) {
		opts, err := provideK8sRunnerOptions(c, builderConfig)
		require.NoError(t, err)
		restConfig := &rest.Config{Host: "https://k8s.invalid"}
		client, err := kubernetes.NewForConfig(restConfig)
		require.NoError(t, err)
		runner, err := provideK8sRunner(restConfig, client, opts)
		require.NoError(t, err)
		require.NotNil(t, runner)
		require.Equal(t, isolatedrunner.PullIfNotPresent, opts.PullPolicy)
	})
	t.Run("docker", func(t *testing.T) {
		opts, err := provideDockerRunnerOptions(c)
		require.NoError(t, err)
		client, err := dockerimpl.NewClientFromEnv()
		require.NoError(t, err)
		runner, err := provideDockerRunner(client, opts)
		require.NoError(t, err)
		require.NotNil(t, runner)
		require.Equal(t, isolatedrunner.PullIfNotPresent, opts.PullPolicy)
	})
}

func TestMCPConfiguration(t *testing.T) {
	c := loadConfig(t, "{}")
	auth, err := provideMCPAuth(c.Components.Gateway, nil, nil)
	require.NoError(t, err)
	require.Nil(t, auth.Authenticator)
	require.Nil(t, auth.PersonalTokens)
	c = loadConfig(t, `
components:
  gateway:
    mcp:
      enabled: true
      traQOrigin: https://directory.example.org
      traQTokenFile: missing-token
`)
	require.Equal(t, "https://directory.example.org", c.Components.Gateway.MCP.TraQOrigin)
	_, err = provideMCPAuth(c.Components.Gateway, nil, nil)
	require.Error(t, err)
	file := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(file, []byte("test-credential"), 0600))
	c.Components.Gateway.MCP.TraQTokenFile = file
	auth, err = provideMCPAuth(c.Components.Gateway, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, auth.PersonalTokens)
	require.Same(t, auth.PersonalTokens, auth.Authenticator)
}
