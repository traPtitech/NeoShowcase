package k8srunner

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner/runnertest"
	"github.com/traPtitech/neoshowcase/pkg/util/random"
)

const (
	// builderNamespace stands in for the namespace the builder runs in, which holds secrets of other components.
	builderNamespace = "ns-isolated-runner-test"
	// buildNamespace is the namespace dedicated to build pods.
	buildNamespace = "ns-isolated-runner-test-build"
)

func prepareClient(t *testing.T) (*rest.Config, *kubernetes.Clientset) {
	t.Helper()
	if ok, _ := strconv.ParseBool(os.Getenv("ENABLE_K8S_TESTS")); !ok {
		t.SkipNow()
	}

	var (
		kubeconf *rest.Config
		err      error
	)
	if ctx := os.Getenv("K8S_TESTS_CLUSTER_CONTEXT"); len(ctx) > 0 {
		kubeconf, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			&clientcmd.ClientConfigLoadingRules{ExplicitPath: clientcmd.RecommendedHomeFile},
			&clientcmd.ConfigOverrides{ClusterInfo: clientcmdapi.Cluster{Server: ""}, CurrentContext: ctx}).ClientConfig()
	} else {
		kubeconf, err = clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	}
	require.NoError(t, err)
	client, err := kubernetes.NewForConfig(kubeconf)
	require.NoError(t, err)

	for _, ns := range []string{builderNamespace, buildNamespace} {
		_, err = client.CoreV1().Namespaces().Create(context.Background(), &v1.Namespace{
			Name: ns,
		}, metav1.CreateOptions{})
		if err != nil && !errors.IsAlreadyExists(err) {
			t.Fatal(err)
		}
	}
	return kubeconf, client
}

// builderRole has the same rules as the builder Role in charts/neoshowcase/templates/builder/role.yaml.
var builderRole = []rbacv1.PolicyRule{
	{APIGroups: []string{""}, Resources: []string{"pods"}, Verbs: []string{"create", "get", "list", "watch", "delete", "deletecollection"}},
	{APIGroups: []string{""}, Resources: []string{"pods/log"}, Verbs: []string{"get"}},
	{APIGroups: []string{""}, Resources: []string{"pods/exec"}, Verbs: []string{"create", "get"}},
	{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"create", "delete"}},
}

// builderClient returns a client acting as a ServiceAccount in builderNamespace,
// bound to builderRole in buildNamespace as the chart does.
func builderClient(t *testing.T, kubeconf *rest.Config, client *kubernetes.Clientset) (*rest.Config, *kubernetes.Clientset) {
	t.Helper()
	return serviceAccountClient(t, kubeconf, client, "ns-builder", builderRole)
}

// serviceAccountClient returns a client acting as the ServiceAccount of the name in builderNamespace,
// bound to a Role with the rules in buildNamespace.
func serviceAccountClient(t *testing.T, kubeconf *rest.Config, client *kubernetes.Clientset, name string, rules []rbacv1.PolicyRule) (*rest.Config, *kubernetes.Clientset) {
	t.Helper()
	ctx := context.Background()
	ignoreExists := func(_ any, err error) {
		if err != nil && !errors.IsAlreadyExists(err) {
			t.Fatal(err)
		}
	}
	ignoreExists(client.CoreV1().ServiceAccounts(builderNamespace).Create(ctx,
		&v1.ServiceAccount{Name: name}, metav1.CreateOptions{}))
	_, err := client.RbacV1().Roles(buildNamespace).Update(ctx,
		&rbacv1.Role{Name: name, Rules: rules}, metav1.UpdateOptions{})
	if errors.IsNotFound(err) {
		_, err = client.RbacV1().Roles(buildNamespace).Create(ctx,
			&rbacv1.Role{Name: name, Rules: rules}, metav1.CreateOptions{})
	}
	require.NoError(t, err)
	ignoreExists(client.RbacV1().RoleBindings(buildNamespace).Create(ctx, &rbacv1.RoleBinding{
		Name:     name,
		RoleRef:  rbacv1.RoleRef{APIGroup: "rbac.authorization.k8s.io", Kind: "Role", Name: name},
		Subjects: []rbacv1.Subject{{Kind: "ServiceAccount", Name: name, Namespace: builderNamespace}},
	}, metav1.CreateOptions{}))

	conf := rest.CopyConfig(kubeconf)
	conf.Impersonate.UserName = "system:serviceaccount:" + builderNamespace + ":" + name
	c, err := kubernetes.NewForConfig(conf)
	require.NoError(t, err)
	return conf, c
}

// newTestRunner returns a runner with the permissions of the builder, and an admin client to inspect the cluster.
func newTestRunner(t *testing.T) (*Runner, *kubernetes.Clientset) {
	t.Helper()
	kubeconf, client := prepareClient(t)
	bConf, bClient := builderClient(t, kubeconf, client)
	hostname := "fake-builder-" + random.SecureGenerateHex(4)
	r, err := NewRunner(bConf, bClient, Options{Config: Config{Namespace: buildNamespace}, Hostname: hostname, PullPolicy: isolatedrunner.PullIfNotPresent, ActiveDeadline: 10 * time.Minute})
	require.NoError(t, err)
	return r, client
}

// liveObjects returns the names of the pods and secrets in buildNamespace with the given label that are not being deleted.
func liveObjects(t *testing.T, client *kubernetes.Clientset, selector string) []string {
	t.Helper()
	var names []string
	pods, err := client.CoreV1().Pods(buildNamespace).List(context.Background(), metav1.ListOptions{LabelSelector: selector})
	require.NoError(t, err)
	for _, p := range pods.Items {
		if p.DeletionTimestamp == nil {
			names = append(names, "pod/"+p.Name)
		}
	}
	secrets, err := client.CoreV1().Secrets(buildNamespace).List(context.Background(), metav1.ListOptions{LabelSelector: selector})
	require.NoError(t, err)
	for _, s := range secrets.Items {
		if s.DeletionTimestamp == nil {
			names = append(names, "secret/"+s.Name)
		}
	}
	return names
}

func TestRunner_Contract(t *testing.T) {
	r, client := newTestRunner(t)
	restarted, err := NewRunner(r.restConfig, r.client, Options{Config: r.config, Hostname: r.hostname, PullPolicy: r.pullPolicy, ActiveDeadline: r.activeDeadline})
	require.NoError(t, err)
	runnertest.Run(t, runnertest.Target{
		Runner:    r,
		Restarted: restarted,
		Leftovers: func(t *testing.T, jobID string) []string {
			return liveObjects(t, client, jobLabel+"="+jobID)
		},
	})
}

func TestRunner_SecretIsNotWrittenInPodSpec(t *testing.T) {
	r, client := newTestRunner(t)
	const secret = "pod-spec-secret-0b9e"
	job := builder.IsolatedJob{
		ID:    domain.NewID(),
		Image: runnertest.Image,
		RunAs: builder.UIDGID{UID: 1000, GID: 1000},
		Input: runnertest.TarOf(t, map[string]string{}),
		Steps: []builder.IsolatedStep{
			{Name: "with-secret", Cmd: []string{"sh", "-c", "sleep 5"}, SecretEnv: map[string]string{"TOKEN": secret}},
		},
	}

	var checked, leaked atomic.Bool
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Go(func() {
		for ctx.Err() == nil {
			pods, err := client.CoreV1().Pods(buildNamespace).List(ctx, metav1.ListOptions{LabelSelector: jobLabel + "=" + job.ID})
			if err == nil && len(pods.Items) > 0 {
				b, _ := json.Marshal(pods.Items)
				if bytes.Contains(b, []byte(secret)) {
					leaked.Store(true)
				}
				checked.Store(true)
			}
			time.Sleep(200 * time.Millisecond)
		}
	})

	var log bytes.Buffer
	err := r.Run(context.Background(), job, &log)
	cancel()
	wg.Wait()
	require.NoError(t, err, log.String())
	require.True(t, checked.Load())
	require.False(t, leaked.Load(), "secret found in pod spec")
}

func TestRunner_ImagePullFailureFailsFast(t *testing.T) {
	for _, policy := range []isolatedrunner.PullPolicy{isolatedrunner.PullIfNotPresent, isolatedrunner.PullNever} {
		t.Run(string(policy), func(t *testing.T) {
			r, client := newTestRunner(t)
			r.pullPolicy = policy
			job := builder.IsolatedJob{
				ID:    domain.NewID(),
				Image: "registry.invalid/no-such-image:1",
				Input: runnertest.TarOf(t, map[string]string{}),
				Steps: []builder.IsolatedStep{{Name: "never", Cmd: []string{"true"}}},
			}

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			err := r.Run(ctx, job, &bytes.Buffer{})
			require.Error(t, err)
			require.NoError(t, ctx.Err(), "should fail before the timeout")
			require.Empty(t, liveObjects(t, client, jobLabel+"="+job.ID))
		})
	}
}

func TestRunner_ReclaimOrphans(t *testing.T) {
	r, client := newTestRunner(t)
	ctx := context.Background()

	create := func(host string) {
		pod, err := client.CoreV1().Pods(buildNamespace).Create(ctx, &v1.Pod{
			GenerateName: "orphan-",
			Labels:       map[string]string{jobLabel: domain.NewID(), hostLabel: host},
			Spec: v1.PodSpec{
				Containers: []v1.Container{{Name: "c", Image: runnertest.Image, Command: []string{"sleep", "3600"}}},
			},
		}, metav1.CreateOptions{})
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.CoreV1().Pods(buildNamespace).Delete(ctx, pod.Name, metav1.DeleteOptions{}) })
	}
	create(r.hostname)
	create("other-builder")

	require.NoError(t, r.ReclaimOrphans(ctx))
	require.Empty(t, liveObjects(t, client, hostLabel+"="+r.hostname))
	require.NotEmpty(t, liveObjects(t, client, hostLabel+"=other-builder"))
}

// TestBuilderCannotReadSecretsOutsideBuildNamespace checks the reason build pods have their own namespace:
// whoever can create pods in a namespace can read every secret in it through the pod spec.
func TestBuilderCannotReadSecretsOutsideBuildNamespace(t *testing.T) {
	kubeconf, client := prepareClient(t)
	_, bClient := builderClient(t, kubeconf, client)
	ctx := context.Background()

	secret, err := client.CoreV1().Secrets(builderNamespace).Create(ctx, &v1.Secret{
		GenerateName: "db-password-",
		StringData:   map[string]string{"password": "do-not-read"},
	}, metav1.CreateOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.CoreV1().Secrets(builderNamespace).Delete(ctx, secret.Name, metav1.DeleteOptions{}) })

	_, err = bClient.CoreV1().Pods(builderNamespace).Create(ctx, &v1.Pod{
		GenerateName: "steal-",
		Spec: v1.PodSpec{
			RestartPolicy: v1.RestartPolicyNever,
			Containers: []v1.Container{{
				Name: "c", Image: runnertest.Image, Command: []string{"sh", "-c", "echo $PASSWORD"},
				Env: []v1.EnvVar{{Name: "PASSWORD", ValueFrom: &v1.EnvVarSource{SecretKeyRef: &v1.SecretKeySelector{
					LocalObjectReference: v1.LocalObjectReference{Name: secret.Name}, Key: "password",
				}}}},
			}},
		},
	}, metav1.CreateOptions{})
	require.True(t, errors.IsForbidden(err), "creating the pod should be forbidden, got: %v", err)
}

func TestRunner_ReclaimEnded(t *testing.T) {
	r, client := newTestRunner(t)
	ctx := context.Background()

	host := "gone-builder-" + random.SecureGenerateHex(4)
	create := func(script string) string {
		pod, err := client.CoreV1().Pods(buildNamespace).Create(ctx, &v1.Pod{
			GenerateName: "ended-",
			Labels:       map[string]string{jobLabel: domain.NewID(), hostLabel: host},
			Spec: v1.PodSpec{
				RestartPolicy: v1.RestartPolicyNever,
				Containers:    []v1.Container{{Name: "c", Image: runnertest.Image, Command: []string{"sh", "-c", script}}},
			},
		}, metav1.CreateOptions{})
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.CoreV1().Pods(buildNamespace).Delete(ctx, pod.Name, metav1.DeleteOptions{}) })
		return "pod/" + pod.Name
	}
	succeeded := create("true")
	failed := create("exit 1")
	running := create("sleep 3600")

	ended := func(name string) bool {
		pod, err := client.CoreV1().Pods(buildNamespace).Get(ctx, strings.TrimPrefix(name, "pod/"), metav1.GetOptions{})
		require.NoError(t, err)
		return pod.Status.Phase == v1.PodSucceeded || pod.Status.Phase == v1.PodFailed
	}
	require.Eventually(t, func() bool { return ended(succeeded) && ended(failed) }, 2*time.Minute, time.Second)

	// Pods that have just ended may still be watched by the builder that created them.
	require.NoError(t, r.ReclaimEnded(ctx))
	require.ElementsMatch(t, []string{succeeded, failed, running}, liveObjects(t, client, hostLabel+"="+host))

	r.endedPodGrace = 0
	require.NoError(t, r.ReclaimEnded(ctx))
	require.Equal(t, []string{running}, liveObjects(t, client, hostLabel+"="+host))
}

func TestRunner_UnschedulablePodFailsFast(t *testing.T) {
	r, client := newTestRunner(t)
	// No node has this much CPU, so the pod is never scheduled.
	r.config.Resources.Requests.CPU = "1000"
	r.config.Resources.Limits.Memory = "64Mi"
	job := builder.IsolatedJob{
		ID:    domain.NewID(),
		Image: runnertest.Image,
		Input: runnertest.TarOf(t, map[string]string{}),
		Steps: []builder.IsolatedStep{{Name: "never", Cmd: []string{"true"}}},
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err := r.Run(ctx, job, &bytes.Buffer{})
	require.ErrorContains(t, err, "unschedulable")
	require.ErrorContains(t, err, "nodes are available", "should tell why the scheduler cannot place the pod")
	require.NoError(t, ctx.Err(), "should fail as soon as the pod is unschedulable")
	require.Empty(t, liveObjects(t, client, jobLabel+"="+job.ID))
}

func TestRunner_DeletingTheBuildPodFailsTheJob(t *testing.T) {
	r, client := newTestRunner(t)
	job := builder.IsolatedJob{
		ID:    domain.NewID(),
		Image: runnertest.Image,
		Input: runnertest.TarOf(t, map[string]string{}),
		Steps: []builder.IsolatedStep{
			{Name: "slow", Cmd: []string{"sh", "-c", "echo slow-started; sleep 600"}},
			{Name: "never", Cmd: []string{"echo", "never-ran"}},
		},
	}
	var log runnertest.SyncBuffer
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	go func() {
		for ctx.Err() == nil && !strings.Contains(log.String(), "slow-started") {
			time.Sleep(100 * time.Millisecond)
		}
		// Deleting without the grace period removes the pod before the runner waits for it again,
		// so the runner sees no event of the deletion.
		_ = client.CoreV1().Pods(buildNamespace).DeleteCollection(context.Background(), metav1.DeleteOptions{GracePeriodSeconds: new(int64)},
			metav1.ListOptions{LabelSelector: jobLabel + "=" + job.ID})
	}()

	err := r.Run(ctx, job, &log)
	require.Error(t, err)
	require.NoError(t, ctx.Err(), "should fail as soon as the pod is deleted")
	require.NotContains(t, log.String(), "never-ran")
}

// TestRunner_SecretGoesWithItsPod checks that the secret of a build is deleted with its pod
// even when the builder does not delete the secret, as when ReclaimOrphans deletes only the pods of a crashed builder.
func TestRunner_SecretGoesWithItsPod(t *testing.T) {
	kubeconf, client := prepareClient(t)
	var rules []rbacv1.PolicyRule
	for _, rule := range builderRole {
		if slices.Contains(rule.Resources, "secrets") {
			rule.Verbs = []string{"create"}
		}
		rules = append(rules, rule)
	}
	conf, c := serviceAccountClient(t, kubeconf, client, "ns-builder-no-secret-delete", rules)
	r, err := NewRunner(conf, c, Options{Config: Config{Namespace: buildNamespace}, Hostname: "fake-builder-" + random.SecureGenerateHex(4), PullPolicy: isolatedrunner.PullIfNotPresent, ActiveDeadline: 10 * time.Minute})
	require.NoError(t, err)

	job := builder.IsolatedJob{
		ID:    domain.NewID(),
		Image: runnertest.Image,
		Input: runnertest.TarOf(t, map[string]string{}),
		Steps: []builder.IsolatedStep{{Name: "with-secret", Cmd: []string{"true"}, SecretEnv: map[string]string{"TOKEN": "t"}}},
	}
	require.NoError(t, r.Run(context.Background(), job, &bytes.Buffer{}))
	require.Eventually(t, func() bool {
		secrets, err := client.CoreV1().Secrets(buildNamespace).List(context.Background(), metav1.ListOptions{LabelSelector: jobLabel + "=" + job.ID})
		require.NoError(t, err)
		return len(secrets.Items) == 0
	}, 2*time.Minute, time.Second)
}
