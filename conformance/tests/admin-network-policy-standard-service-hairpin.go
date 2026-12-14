/*
Copyright 2026 The Kubernetes Authors.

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

package tests

import (
	"testing"

	api "sigs.k8s.io/network-policy-api/apis/v1beta1"
	"sigs.k8s.io/network-policy-api/conformance/utils/kubernetes"
	"sigs.k8s.io/network-policy-api/conformance/utils/suite"
)

func init() {
	ConformanceTests = append(ConformanceTests,
		CNPAdminTierServiceHairpin,
	)
}

// CNPAdminTierServiceHairpin is an optional test (see OptionalTests in the ClusterNetworkPolicy conformance
// profile): enforcing policy on a pod that connects to itself through a service is the preferred behavior,
// but it is not required for conformance.
var CNPAdminTierServiceHairpin = suite.ConformanceTest{
	ShortName:   "CNPAdminTierServiceHairpin",
	Description: "Tests support for hairpin traffic using cluster network policy API: a pod that connects to itself through a service is subject to policy, a pod that connects to its own pod IP is not",
	Features: []suite.SupportedFeature{
		suite.SupportClusterNetworkPolicy,
	},
	Manifests: []string{"base/admin_tier/standard-service-hairpin.yaml"},
	Test: func(t *testing.T, s *suite.ConformanceTestSuite) {
		// harry-potter-0 is our client pod in gryffindor namespace. It is also the only endpoint of the
		// `harry-potter-0` service, so its connections to the service always come back to itself.
		// The `service-hairpin` admin CNP has gryffindor as both subject and peer, so its rules match them.
		clientPod := kubernetes.GetPod(t, s.Client, "network-policy-conformance-gryffindor", "harry-potter-0", s.TimeoutConfig.GetTimeout)
		service := kubernetes.GetService(t, s.Client, "network-policy-conformance-gryffindor", "harry-potter-0", s.TimeoutConfig.GetTimeout)

		t.Run("Should apply an egress rule to a pod that connects to itself through a service", func(t *testing.T) {
			// ensure the service is ALLOWED at port 8080, which no rule denies.
			// Keep this step first: it shows the service is ready and the pod can reach itself through it.
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				service.Spec.ClusterIP, int32(8080), s.TimeoutConfig, true)
			// ensure the service is DENIED at port 80; egressRule at index0 should take effect
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				service.Spec.ClusterIP, int32(80), s.TimeoutConfig, false)
			// ensure the pod's own IP is ALLOWED at port 80; that connection never leaves the pod, so no rule applies to it
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				clientPod.Status.PodIP, int32(80), s.TimeoutConfig, true)
		})

		t.Run("Should apply an ingress rule to a pod that connects to itself through a service", func(t *testing.T) {
			cnp := kubernetes.GetClusterNetworkPolicy(t, s.Client, "service-hairpin", s.TimeoutConfig.GetTimeout)
			mutate := cnp.DeepCopy()
			// swap the actions: egress at port 80 is now accepted and ingress at port 8080 is now denied
			mutate.Spec.Egress[0].Action = api.ClusterNetworkPolicyRuleActionAccept
			mutate.Spec.Ingress[0].Action = api.ClusterNetworkPolicyRuleActionDeny
			kubernetes.PatchClusterNetworkPolicy(t, s.Client, cnp, mutate, s.TimeoutConfig.GetTimeout)
			// ensure the service is ALLOWED at port 80; egressRule at index0 should take effect
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				service.Spec.ClusterIP, int32(80), s.TimeoutConfig, true)
			// ensure the service is DENIED at port 8080; ingressRule at index0 should take effect.
			// The source of the connection is still harry-potter-0, even if the service proxy rewrote its source IP.
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				service.Spec.ClusterIP, int32(8080), s.TimeoutConfig, false)
			// ensure the pod's own IP is ALLOWED at port 8080; that connection never leaves the pod, so no rule applies to it
			kubernetes.PokeServer(t, s.ClientSet, &s.KubeConfig, "network-policy-conformance-gryffindor", "harry-potter-0", "tcp",
				clientPod.Status.PodIP, int32(8080), s.TimeoutConfig, true)
		})
	},
}
