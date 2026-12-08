/*
Copyright 2026 The kcp Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package policyclusters

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apiserver/pkg/admission"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/kcp-dev/logicalcluster/v3"
	apisv1alpha2 "github.com/kcp-dev/sdk/apis/apis/v1alpha2"

	kcpfeatures "github.com/kcp-dev/kcp/pkg/features"
)

//nolint:paralleltest // overrides the ConsumerAdmissionPolicies feature gate, incompatible with t.Parallel().
func TestFor(t *testing.T) {
	const (
		consumer = logicalcluster.Name("consumer")
		provider = logicalcluster.Name("provider")
	)
	cowboys := schema.GroupVersionResource{Group: "wildwest.dev", Version: "v1alpha1", Resource: "cowboys"}

	binding := func(exportCluster logicalcluster.Name, resources ...schema.GroupResource) *apisv1alpha2.APIBinding {
		b := &apisv1alpha2.APIBinding{
			Status: apisv1alpha2.APIBindingStatus{APIExportClusterName: exportCluster.String()},
		}
		for _, gr := range resources {
			b.Status.BoundResources = append(b.Status.BoundResources, apisv1alpha2.BoundAPIResource{Group: gr.Group, Resource: gr.Resource})
		}
		return b
	}

	tests := map[string]struct {
		bindings     []*apisv1alpha2.APIBinding
		wantEnabled  []logicalcluster.Name
		wantDisabled []logicalcluster.Name
	}{
		"no bindings": {
			wantEnabled:  []logicalcluster.Name{consumer},
			wantDisabled: []logicalcluster.Name{consumer},
		},
		"resource bound from another cluster": {
			bindings:     []*apisv1alpha2.APIBinding{binding(provider, cowboys.GroupResource())},
			wantEnabled:  []logicalcluster.Name{provider, consumer},
			wantDisabled: []logicalcluster.Name{provider},
		},
		"resource bound from the same cluster": {
			bindings:     []*apisv1alpha2.APIBinding{binding(consumer, cowboys.GroupResource())},
			wantEnabled:  []logicalcluster.Name{consumer},
			wantDisabled: []logicalcluster.Name{consumer},
		},
		"other resource of the same group bound": {
			bindings:     []*apisv1alpha2.APIBinding{binding(provider, schema.GroupResource{Group: cowboys.Group, Resource: "sheriffs"})},
			wantEnabled:  []logicalcluster.Name{consumer},
			wantDisabled: []logicalcluster.Name{consumer},
		},
		"same resource of another group bound": {
			bindings:     []*apisv1alpha2.APIBinding{binding(provider, schema.GroupResource{Group: "example.org", Resource: cowboys.Resource})},
			wantEnabled:  []logicalcluster.Name{consumer},
			wantDisabled: []logicalcluster.Name{consumer},
		},
		"resource bound by one of many bindings": {
			bindings: []*apisv1alpha2.APIBinding{
				binding("other", schema.GroupResource{Group: "example.org", Resource: "widgets"}),
				binding(provider, schema.GroupResource{Group: cowboys.Group, Resource: "sheriffs"}, cowboys.GroupResource()),
			},
			wantEnabled:  []logicalcluster.Name{provider, consumer},
			wantDisabled: []logicalcluster.Name{provider},
		},
	}

	for _, enabled := range []bool{true, false} {
		t.Run(fmt.Sprintf("%s=%t", kcpfeatures.ConsumerAdmissionPolicies, enabled), func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, kcpfeatures.DefaultFeatureGate, kcpfeatures.ConsumerAdmissionPolicies, enabled)

			for name, tc := range tests {
				t.Run(name, func(t *testing.T) {
					want := tc.wantDisabled
					if enabled {
						want = tc.wantEnabled
					}

					a := admission.NewAttributesRecord(nil, nil, schema.GroupVersionKind{}, "default", "joe", cowboys, "", admission.Create, &metav1.CreateOptions{}, false, nil)
					require.Equal(t, want, For(consumer, a, tc.bindings))
				})
			}
		})
	}
}
