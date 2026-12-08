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

// Package policyclusters determines which logical clusters' admission policies
// (ValidatingAdmissionPolicies and MutatingAdmissionPolicies) apply to an
// admission request, and in which order.
package policyclusters

import (
	"k8s.io/apiserver/pkg/admission"

	"github.com/kcp-dev/logicalcluster/v3"
	apisv1alpha2 "github.com/kcp-dev/sdk/apis/apis/v1alpha2"

	kcpfeatures "github.com/kcp-dev/kcp/pkg/features"
)

// For returns the logical clusters whose admission policies apply to the
// request a in clusterName, in the order they must be evaluated. bindings are
// the APIBindings of clusterName.
//
// The policies of the cluster owning the resource's schema come first: for a
// resource bound through an APIBinding this is the cluster of its APIExport,
// otherwise it is clusterName itself. If the schema is owned elsewhere and the
// ConsumerAdmissionPolicies feature gate is enabled, the policies of
// clusterName follow, so that consumers can add to, but never replace, the
// policies of the API provider.
func For(clusterName logicalcluster.Name, a admission.Attributes, bindings []*apisv1alpha2.APIBinding) []logicalcluster.Name {
	gr := a.GetResource().GroupResource()
	for _, binding := range bindings {
		for _, br := range binding.Status.BoundResources {
			if br.Group != gr.Group || br.Resource != gr.Resource {
				continue
			}
			exportCluster := logicalcluster.Name(binding.Status.APIExportClusterName)
			if exportCluster != clusterName && kcpfeatures.DefaultFeatureGate.Enabled(kcpfeatures.ConsumerAdmissionPolicies) {
				return []logicalcluster.Name{exportCluster, clusterName}
			}
			return []logicalcluster.Name{exportCluster}
		}
	}
	return []logicalcluster.Name{clusterName}
}
