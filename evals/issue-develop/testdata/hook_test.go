// This offline check runs inside the lifecycle package of the historical snapshot.
package lifecycle

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"sigs.k8s.io/rbgs/api/workloads/constants"
	api "sigs.k8s.io/rbgs/api/workloads/v1alpha2"
)

func TestIssueDevelopHook(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	require.NoError(t, api.AddToScheme(scheme))
	const foreign, other, hook = "example.org/protect", "example.org/hold", "example.org/hook"

	for _, tc := range []struct {
		name      string
		existing  []string
		requested []string
		want      []string
		lateWrite bool
	}{
		{"labels", []string{foreign}, nil, []string{foreign}, false},
		{"empty list", []string{foreign}, []string{}, []string{foreign}, false},
		{"late write", []string{foreign}, nil, []string{foreign, other}, true},
		{"explicit hook", nil, []string{hook}, []string{hook}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := &api.RoleInstance{ObjectMeta: metav1.ObjectMeta{
				Namespace: "default", Name: "subject", Finalizers: tc.existing,
				Labels: map[string]string{constants.RoleInstanceSetLifecycleStateKey: string(constants.RoleInstanceLifecycleStateUpdated)},
			}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj).Build()
			key := client.ObjectKeyFromObject(obj)
			require.NoError(t, c.Get(ctx, key, obj))
			if tc.lateWrite {
				// A second controller writes between the read and the hook.
				live := obj.DeepCopy()
				live.Finalizers = append(live.Finalizers, other)
				require.NoError(t, c.Update(ctx, live))
			}
			handler := &api.RoleInstanceSetLifecycleHook{
				LabelsHandler:     map[string]string{"example.org/status": "pending"},
				FinalizersHandler: tc.requested,
			}
			state := constants.RoleInstanceLifecycleStatePreparingUpdate
			control := New(c)
			_, _, err := control.UpdateRoleInstanceLifecycleWithHandler(obj, state, handler)
			if tc.lateWrite && apierrors.IsConflict(err) {
				require.NoError(t, c.Get(ctx, key, obj))
				_, _, err = control.UpdateRoleInstanceLifecycleWithHandler(obj, state, handler)
			}
			require.NoError(t, err)

			got := &api.RoleInstance{}
			require.NoError(t, c.Get(ctx, key, got))
			require.Equal(t, state, GetRoleInstanceLifecycleState(got))
			require.Equal(t, "pending", got.Labels["example.org/status"])
			require.ElementsMatch(t, tc.want, got.Finalizers)
		})
	}
}
