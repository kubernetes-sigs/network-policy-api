# Implementations

This document tracks downstream(actual and planned) implementations of
Network Policy API resources and provides status and resource references for them.

Implementors of Network Policy API resources are encouraged to update this document with status information about their
implementations, the versions they cover, and documentation to help users get started.

Implementations are also strongly encouraged to substantiate their entries by
submitting a [conformance report](https://github.com/kubernetes-sigs/network-policy-api/tree/main/conformance/reports)
— a machine-generated record of exactly which profiles and features were
tested and passed, with a link to the CI run that produced it. See the
[reports README](https://github.com/kubernetes-sigs/network-policy-api/blob/main/conformance/reports/README.md)
for how to generate and submit one.

## ClusterNetworkPolicy

Updated: 03-December-2026

- [Kube-network-policies](https://github.com/kubernetes-sigs/kube-network-policies) ([conformance report](https://github.com/kubernetes-sigs/network-policy-api/blob/main/conformance/reports/v0.2.0/kube-network-policies.yaml))
- [Kube-OVN CNI](https://github.com/kubeovn/kube-ovn) (Experimental support)
- [Calico CNI](https://github.com/projectcalico/calico) (Standard support in Calico v3.32)
- [Cilium CNI](https://github.com/cilium/cilium) (Supported starting with Cilium v1.20, see [documentation](https://docs.cilium.io/en/stable/network/kubernetes/policy/#clusternetworkpolicy))

## AdminNetworkPolicy and BaseLineAdminNetworkPolicy (v1alpha1)

Updated: 21-April-2026

- [Kube-network-policies](https://github.com/kubernetes-sigs/kube-network-policies/tree/v0.8.1)
- [OVN-Kubernetes CNI](https://github.com/ovn-org/ovn-kubernetes/) (Has implemented standard fields of the API + Nodes/Networks in Experimental)
- [Antrea CNI](https://github.com/antrea-io/antrea/) (Has implemented standard fields of the API)
- [Kube-OVN CNI](https://github.com/kubeovn/kube-ovn) (Has implemented standard fields of the API)
- [Calico CNI](https://github.com/projectcalico/calico) (Has implemented standard fields of the API + Networks peer in experimental in Calico v3.29, v3.30, and v3.31)
