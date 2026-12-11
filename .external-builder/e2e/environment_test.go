package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func prepareEnvironment(t *testing.T) {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	tmp := t.TempDir()
	name := fmt.Sprintf("ns-e2e-%d", time.Now().UnixNano())
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "known_hosts"), nil, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "buildkitd.toml"), []byte("[registry.\"registry.local:15000\"]\nhttp = true\n"), 0600))

	env := append(os.Environ(), "COMPOSE_PROJECT_NAME="+name, "NS_E2E_DIR="+tmp,
		"NS_DEV_COMPOSE_VOLUMES_DIR="+filepath.Join(tmp, "volumes"))
	main := []string{"compose", "-f", "compose.yaml", "-f", ".external-builder/e2e/compose.yaml"}
	builder := []string{"compose", "-p", name + "-builder", "-f", ".external-builder/e2e/builder-compose.yaml"}
	run := func(ctx context.Context, args ...string) error {
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = root, env, os.Stdout, os.Stderr
		return cmd.Run()
	}
	output := func(ctx context.Context, args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Dir, cmd.Env = root, env
		out, err := cmd.Output()
		require.NoError(t, err)
		return strings.TrimSpace(string(out))
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Minute)
	defer cancel()
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if t.Failed() {
			_ = run(cleanup, append(builder, "logs", "--no-color", "--tail=100")...)
			_ = run(cleanup, append(main, "logs", "--no-color", "--tail=100", "ns-controller", "ns-gateway", "registry")...)
		}
		if err := run(cleanup, append(builder, "down", "--volumes", "--rmi", "local", "--remove-orphans")...); err != nil {
			t.Errorf("remove external builder environment: %v", err)
		}
		if err := run(cleanup, append(main, "down", "--volumes", "--rmi", "local", "--remove-orphans")...); err != nil {
			t.Errorf("remove main compose environment: %v", err)
		}
	})

	t.Log("Starting the controller and registry")
	require.NoError(t, run(ctx, append(main, "up", "-d", "--build", "ns-controller", "ns-gateway", "registry")...))
	t.Log("Starting the external builder on an isolated network")
	require.NoError(t, run(ctx, append(builder, "up", "-d", "--build")...))

	type container struct {
		NetworkSettings struct {
			Networks map[string]struct{ IPAddress string }
			Ports    map[string]json.RawMessage
		}
	}
	inspect := func(compose []string, service string) (string, container) {
		t.Helper()
		id := output(ctx, append(compose, "ps", "-q", service)...)
		require.NotEmpty(t, id, "%s must be running", service)
		var containers []container
		require.NoError(t, json.Unmarshal([]byte(output(ctx, "inspect", id)), &containers))
		require.Len(t, containers, 1)
		return id, containers[0]
	}
	for _, port := range []string{"10001", "15000"} {
		require.Eventually(t, func() bool {
			conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), time.Second)
			if err != nil {
				return false
			}
			conn.Close()
			return true
		}, 30*time.Second, time.Second, "published port %s must be ready", port)
	}
	_, controller := inspect(main, "ns-controller")
	_, registry := inspect(main, "registry")
	_, mysql := inspect(main, "mysql")
	require.JSONEq(t, "null", string(mysql.NetworkSettings.Ports["3306/tcp"]), "MySQL port must not be published")
	builderID, external := inspect(builder, "builder")
	_, buildkit := inspect(builder, "buildkitd")
	for _, c := range []container{external, buildkit} {
		require.Len(t, c.NetworkSettings.Networks, 1)
		for network := range c.NetworkSettings.Networks {
			require.NotContains(t, controller.NetworkSettings.Networks, network)
			require.NotContains(t, registry.NetworkSettings.Networks, network)
		}
	}
	require.NotEmpty(t, mysql.NetworkSettings.Networks)
	for _, network := range mysql.NetworkSettings.Networks {
		require.NotEmpty(t, network.IPAddress)
		cmd := exec.CommandContext(ctx, "docker", "exec", builderID, "nc", "-z", "-w", "2", network.IPAddress, "3306")
		cmd.Dir, cmd.Env = root, env
		err := cmd.Run()
		var exit *exec.ExitError
		require.ErrorAs(t, err, &exit, "unpublished MySQL port must be unreachable")
		require.Equal(t, 1, exit.ExitCode(), "network probe must run successfully")
	}
	for _, endpoint := range [][2]string{{"host.k3d.internal", "10001"}, {"registry.local", "15000"}} {
		require.Eventually(t, func() bool {
			cmd := exec.CommandContext(ctx, "docker", "exec", builderID, "nc", "-z", "-w", "2", endpoint[0], endpoint[1])
			cmd.Dir, cmd.Env = root, env
			return cmd.Run() == nil
		}, 30*time.Second, time.Second, "public endpoint %s:%s must be reachable", endpoint[0], endpoint[1])
	}
}
