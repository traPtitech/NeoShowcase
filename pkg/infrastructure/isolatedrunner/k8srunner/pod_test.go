package k8srunner

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner"
)

func TestPodSpec_AppliesSettingsToEveryContainer(t *testing.T) {
	config := Config{Namespace: "builds"}
	config.Resources.Requests.CPU = "10m"
	config.Resources.Limits.Memory = "128Mi"
	config.NodeSelector = []NodeLabel{{Key: "dedicated", Value: "builder"}}
	config.Tolerations = []Toleration{{Key: "ns.trap.jp/builder", Operator: "Exists", Effect: "NoSchedule"}}
	r, err := NewRunner(nil, nil, Options{Config: config, PullPolicy: isolatedrunner.PullIfNotPresent, ActiveDeadline: time.Minute})
	require.NoError(t, err)

	pod := r.podSpec("p", builder.IsolatedJob{Steps: []builder.IsolatedStep{{Name: "first"}, {Name: "last"}}})

	want := v1.ResourceRequirements{
		Requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse("10m")},
		Limits:   v1.ResourceList{v1.ResourceMemory: resource.MustParse("128Mi")},
	}
	containers := append(pod.Spec.InitContainers, pod.Spec.Containers...)
	require.Len(t, containers, 3, "receive and the two steps")
	for _, c := range containers {
		require.Truef(t, equality.Semantic.DeepEqual(want, c.Resources), "resources of %s: %v", c.Name, c.Resources)
	}
	require.Equal(t, map[string]string{"dedicated": "builder"}, pod.Spec.NodeSelector)
	require.Equal(t, []v1.Toleration{{Key: "ns.trap.jp/builder", Operator: v1.TolerationOpExists, Effect: v1.TaintEffectNoSchedule}}, pod.Spec.Tolerations)
	require.Equal(t, ptr.To[int64](60), pod.Spec.ActiveDeadlineSeconds)
	require.Equal(t, ptr.To(false), pod.Spec.EnableServiceLinks)
}

func TestPodSpec_DeferredSecretIsRequiredOnlyByItsStep(t *testing.T) {
	r, err := NewRunner(nil, nil, Options{Config: Config{Namespace: "builds"}, PullPolicy: isolatedrunner.PullIfNotPresent, ActiveDeadline: time.Minute})
	require.NoError(t, err)
	pod := r.podSpec("job", builder.IsolatedJob{Steps: []builder.IsolatedStep{
		{Name: "build"},
		{Name: "export", DeferredSecretEnv: map[string]func(context.Context) (string, error){
			"CNB_REGISTRY_AUTH": func(context.Context) (string, error) {
				t.Fatal("pod creation resolved a deferred secret")
				return "", nil
			},
		}},
	}})
	for _, c := range pod.Spec.InitContainers {
		require.Empty(t, c.Env, c.Name)
	}
	require.Equal(t, ptr.To(false), pod.Spec.AutomountServiceAccountToken)
	require.Equal(t, []v1.EnvVar{{
		Name: "CNB_REGISTRY_AUTH",
		ValueFrom: &v1.EnvVarSource{SecretKeyRef: &v1.SecretKeySelector{
			LocalObjectReference: v1.LocalObjectReference{Name: "job.export"},
			Key:                  "CNB_REGISTRY_AUTH",
		}},
	}}, pod.Spec.Containers[0].Env)
}

func TestEndedAt_CountsFromTheLastContainerToExit(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	exited := created.Add(10 * time.Minute)
	terminated := v1.ContainerState{Terminated: &v1.ContainerStateTerminated{FinishedAt: metav1.NewTime(exited)}}
	waiting := v1.ContainerState{Waiting: &v1.ContainerStateWaiting{Reason: "PodInitializing"}}
	tests := []struct {
		name   string
		status v1.PodStatus
		want   time.Time
	}{
		{name: "last step ran long", status: v1.PodStatus{
			InitContainerStatuses: []v1.ContainerStatus{{State: v1.ContainerState{Terminated: &v1.ContainerStateTerminated{FinishedAt: metav1.NewTime(created)}}}},
			ContainerStatuses:     []v1.ContainerStatus{{State: terminated}},
		}, want: exited},
		// A pod whose init container fails never starts its last container.
		{name: "step before the last ran long and failed", status: v1.PodStatus{
			InitContainerStatuses: []v1.ContainerStatus{{State: terminated}},
			ContainerStatuses:     []v1.ContainerStatus{{State: waiting}},
		}, want: exited},
		{name: "no container ran", status: v1.PodStatus{
			ContainerStatuses: []v1.ContainerStatus{{State: waiting}},
		}, want: created},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := &v1.Pod{CreationTimestamp: metav1.NewTime(created), Status: tt.status}
			require.Equal(t, tt.want, endedAt(pod))
		})
	}
}
