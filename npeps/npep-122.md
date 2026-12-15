# NPEP-122: Tenancy API

* Issue: [#122](https://github.com/kubernetes-sigs/network-policy-api/issues/122)
* Status: Implementable

## TLDR

Tenancy definition and the API (SameLabels/NotSameLabels) is confusing and ambiguous as of now. 
We want to rethink the tenancy use cases and the API to keep it simple and easy to understand, but
flexible enough to cover all defined use cases.

## Goals

- Clarify tenancy use cases.
- Provide a complete definition of a tenant in respect to CNP.
- Avoid unneeded tenancy configs that only exist because of CNP use cases.

## Non-Goals

- Define new use cases for tenancy (as opposed to clarify the ones we considered initially, but didn't explain well enough)
- Define user stories for multiple tenancy policies in the same cluster.

## Introduction

The KEP doesn’t say a whole lot about tenants…

From the Goals:

    As a cluster administrator, I want to have the option to enforce in-cluster network level access controls that 
    facilitate network multi-tenancy and strict network level isolation between multiple teams and tenants sharing 
    a cluster via use of namespaces or groupings of namespaces per tenant.
    
    Example: I would like to define two tenants in my cluster, one composed of the pods in foo-ns-1 and foo-ns-2 
    and the other with pods in bar-ns-1, where inter-tenant traffic is denied.

From the User Stories:

    Story 4: Create and Isolate multiple tenants in a cluster
    
    As a cluster admin, I want to build tenants in my cluster that are isolated from each other by default. 
    Tenancy may be modeled as 1:1, where 1 tenant is mapped to a single Namespace, or 1:n, where a single tenant 
    may own more than 1 Namespace.

Elsewhere:

    AdminNetworkPolicy Pass rules allows an admin to delegate security posture for certain traffic to the Namespace 
    owners by overriding any lower precedence Allow or Deny rules. For example, intra-tenant traffic management can be 
    delegated to tenant admins explicitly with the use of Pass rules.
    
So really, the only solidly-agreed-upon use case is that you should be able to create enforced isolation 
between particular sets of namespaces.

### Clarifying user stories

#### Story 4.1: Create and Isolate multiple tenants in a cluster by default, overridable isolation

Here is the existing tenancy related user story from our website:

    As a cluster admin, I want to build tenants in my cluster that are isolated from each other by default. 
    Tenancy may be modeled as 1:1, where 1 tenant is mapped to a single Namespace, or 1:n, where a single tenant 
    may own more than 1 Namespace.

The wording used here has led to much confusion. Specifically, the "by default" part actually means this policy should 
be at the Baseline tier, and solves the "Engineering org vs Marketing org" use case where you want to keep orgs 
from accidentally interfering with each other. By default, cross-tenant traffic should be dropped. 
However, namespace owners can override this behavior by applying their own policies as needed. 

In reality, the CR attached to this story defines strict tenancy, which should be a separate use case (see next section).

To make the use case more obvious we can add some details to it like the following

    As a cluster admin, I want to build tenants for different departments (e.g. Engineering vs Marketing) 
    in my cluster that are isolated from each other by default.
    By default, cross-tenant traffic is dropped. However, namespace owners can override this behavior by applying 
    their own policies as needed.
    Tenancy may be modeled as 1:1, where 1 tenant is mapped to a single Namespace, or 1:n, where a single tenant 
    may own more than 1 Namespace.

    A use case from the real user falling under this story:
    As a cluster admin, I want to set an overridable policy to allow same namespace and deny everything else.
    Namespaces that should be affected by this policy are selected by the presence of the "foo" label.

#### Story 4.2: Create and Isolate multiple tenants in a cluster, strict isolation

Strict tenancy is the "Coke vs Pepsi" sort of thing where you want each tenant to feel like it has its own cluster, 
and be totally independent of the other tenants. We can write it down like this

    As a cluster admin, I want to build tenants for different organizations (e.g. Coke vs Pepsi) 
    in my cluster that are isolated from each other, where this isolation
    can't be overridden by namespace owners. This policy should make every tenant completely independent and isolated 
    from other tenants. Tenancy may be modeled as 1:1, where 1 tenant is mapped to a single Namespace, or 1:n, where a single tenant 
    may own more than 1 Namespace.

    As a cluster admin, I want to be able to make exceptions to the strict isolation (e.g. using Admin tier).

    - Perhaps Coke and Pepsi are considering a merger and we want to allow coke-admin-team to talk to pepsi-admin-team.
    - Perhaps there is a sensitive database that only some tenant teams are allowed access to and I want to use CNP to 
    gate-keep the database. OTOH, the database may be in the "database team's" tenancy for bookkeeping reasons.

#### Story 4.3: Allow internal connections for tenants

    tier: Baseline
    As a cluster admin, I want to setup an overridable deny-all policy to protect namespaces by default.
    At the same time I want to build tenants in my cluster and allow connections inside one tenant by default.
    
    tier: Admin
    As a cluster admin, I want to setup a deny-all policy to only allow connections that are explicitly specified.
    Besides allowing required cluster services (like kube-api, dns, etc.) with CNP, I want to build tenants 
    and allow connections inside one tenant.

Both user stories have zero-trust policy in mind, where every allowed connection should be explicitly specified,
and everything else is denied. It may be set up as "by default"/overridable/tier=Baseline or strict/tier=Admin.
Allow connection inside one tenant in this context means skip deny rules for same tenant, and delegate same-tenant 
policies to the namespaces NetworkPolicy. We assume that there is no reason for cluster admin to forcefully allow connections
inside one tenant instead of delegating to NetworkPolicy.

#### Story 4.4: Tenants interaction with CNP

    As a cluster admin, I want to be able to setup policies with higher and lower priority than tenancy policy.
    I want to deny inter-tenant connections, but I want to allow ingress traffic from the monitoring namespace
    to all namespaces. Therefore, I need "allow from monitoring" rule to have higher priority than "deny from
    other tenants".
    I want to setup "deny all" Baseline CNP to protect cluster workloads, but I want to allow internal connections
    within tenant. Therefore, I need "allow from same tenant" rule to have higher priority than "deny all" BAseline CNP.

#### What I couldn't figure out user stories for

- Ports *[]AdminNetworkPolicyPort

### Existing API

AdminNetworkPolicy had the “SameLabels” and “NotSameLabels” fields to support the use cases involving tenancy. For example:

**Use case**

Traffic should be disallowed by default between namespaces owned by different users (defined by labels i.e `user=foo` or `user=bar`).

**Policy**
```
kind: BaselineAdminNetworkPolicy
apiVersion: policy.networking.k8s.io/v1alpha1
metadata:
  name: user-based-tenancy
spec:
  subject:
    namespaces:
      matchExpressions:
        - key: user
          operator: Exists
  ingress:
    - action: Deny
      from:
        - namespaces:
            notSameLabels:
              - user
```

**Meaning**

In namespaces that have a “user” label, by default, deny ingress from namespaces that have a different “user” label.

There are several major problems with this implementation of tenancy as it pertains to the user stories.

First, There is no explicit definition of "tenancy" anywhere. The administrator has an idea of 
"tenants are defined by the user label", but that's only true because this particular ANP happens to include that
particular rule, and there's no way to find the ANP(s) that defines tenancy if you don't already know what they are.

Second, the SameLabels/NotSameLabels selectors behave really differently from other peers, causing multiple underlying 
rules to be created, and the syntax doesn't make that obvious.

Third, the syntax is very general purpose / powerful. ANP has subjects and peers, which are different, 
and currently Tenancy is defined on the peers side. Tenancy by itself has the same subject and peer, 
at least for the existing use cases, and having separate selectors for subject and peer allows for more
configurations than needed. 

Fourth, the ANP subject allows using pod selectors, while tenancy use cases only need namespace selectors.

## API

### Tenant definition

There are 2 namespace selectors that are needed to define tenancy: one to select which namespaces should be affected by Tenancy rules, 
and another to define how the selected namespaces are split into Tenants.

For example, to define single-namespace tenants, the easiest tenancy label to use is `kubernetes.io/metadata.name`,
but that would affect all namespaces in the cluster. To limit the scope of tenancy to only namespaces that have a `user` label,
and avoid isolating system namespaces, we can use something like this
```yaml
spec:
  namespaceSelector:
    matchExpressions:
       - key: user
         operator: Exists
  tenancyLabels:
    - kubernetes.io/metadata.name
```

`tenancyLabels` is a set of label keys, based on which all namespaces affected by tenancy should be split into Tenants.
A Tenant is identified by values of `tenancyLabels`, which are shared by all namespaces in a given Tenant.

`kubernetes.io/metadata.name` is present on each namespace, but if we use a different user-defined label, e.g.
`tenant`, then some of the selected namespaces may not have that label set, which makes defining their tenant impossible. 
For example, let's say a cluster has labeled all system namespaces with `system-namespace` label, if we simply use

```yaml
spec:
  namespaceSelector:
    matchExpressions:
       - key: system-namespace
         operator: DoesNotExist
  tenancyLabels:
    - tenant
```

some of the non-system namespaces may not have `tenant` label, which means we can't define a Tenant for them.
We could say that only namespaces that have all `tenancyLabels` are affected by Tenancy rules, and other namespaces
are not affected, even if they are selected by `namespaceSelector`. Or we could introduce a concept of "None Tenant"
for namespaces that don't have all `tenancyLabels` set, and treat them as a separate Tenant.

### Peers and actions

Based on the existing User Stories, Tenancy only needs action to "pass same tenant" and "deny not same tenant".
Using both actions at the same time doesn't make a lot of sense, since "pass same tenant" action only makes sense if
there is a CNP that will deny cross-tenant connections. Otherwise, "deny not same tenant" is sufficient.

Tenancy rules don't need to specify separate rules for ingress and egress, because
- for `SameTenant` if ingress is denied, then egress to the same tenant may be allowed when leaving the source pod, but will
  be denied by ingress rule when coming to the destination pod. The same applies to egress.
- for `NotSameTenant` if ingress is denied, then egress from `Tenant1` to `Tenant2` will be allowed by `Tenant1`, but
  considered ingress from another tenant by `Tenant2`, and denied. The same applies to egress.

It means that deny in at least one direction automatically denies the other direction.

Deny not same tenant means deny everything else, but my tenant, which may be hard to define in a single rule.
Should this mean deny east-west or north-south too? Should kubeapi, cluster dns and kubelet probes be denied too?
To avoid confusion, it may be easier to express this as "pass same tenant" and let CNP deny all other traffic,
with more ways to define exceptions for what else should be allowed.

In that case, the only tenancy action needed is "pass same tenant", so the action is pre-defined, and we could
just rename the tenancy selector to `passSameTenantLabels` or something similar.

### Priorities

We don't have a user story for multiple tenancy definition, so the ability to define more than 1 tenant can be considered
a disadvantage (users can shoot themselves in the foot by defining multiple conflicting tenancy rules) or an advantage
as a flexible design.

Based on User Story 4.4, we need to have Tenancy in the same priority range as Admin and Baseline tiers. There are multiple ways to do so.

1. Add implicit tenancy priority to CNP with extra fields. We could say tenancy rules have higher priority than ingress/egress rules,
then the following CNP would define deny everything 

```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 10
  # normal CNP part
  subject:
    # if tenancy is present, then subject should only allow namespace selector, and not pod selector
    namespaces:
      matchExpressions:
        - key: system-namespace
          operator: DoesNotExist
  egress:
    - action: Deny
      to:
        - namespaces: {}
  ingress:
    - action: Deny
      from:
        - namespaces: {}
  # tenancy rule with higher precedence than ingress/egress rules
  passSameTenantLabels: ["tenant"]
```

**CONS**

- Each CNP ingress/egress section allows [25 Rules](https://github.com/kubernetes-sigs/network-policy-api/blob/1e7346be9fd048c012b8db936d7207c149b9ecda/apis/v1alpha2/clusternetworkpolicy_types.go#L125),
each Rule allows [25 Peers](https://github.com/kubernetes-sigs/network-policy-api/blob/1e7346be9fd048c012b8db936d7207c149b9ecda/apis/v1alpha2/clusternetworkpolicy_types.go#L217),
which may be used by some implementations to "flatten" all priorities into one range, by reserving 625 priorities for each CNP. 
If we add one extra priority for Tenancy, such implementations may not have extra space between reserved ranges.

**UNKNOWN (may be considered good or bad)**

- allows multiple tenancy definitions

2. Reuse CNP to define priority, replace other spec fields with tenancy spec to ensure CNP with tenancy defined doesn't have 
any other ingress/egress conflicting rules.

```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 10
  subject:
    # if tenancy is present, then subject should only allow namespace selector, and not pod selector
    namespaces:
      matchExpressions:
        - key: system-namespace
          operator: DoesNotExist
  # this field turns on tenancy, and turns off ingress and egress peers
  passSameTenantLabels: ["tenant"]
```

**CONS**

- "switch" that enables and disables fields is not the best API design

**UNKNOWN (may be considered good or bad)**

- allows multiple tenancy definitions

3. Create a new CRD with CNP priorities

```yaml
kind: TenancyNetworkPolicy
spec:
  tier: Admin
  priority: 10
  subject:
    namespaces: # here only namespaces selector will be defined in the CRD
      matchExpressions:
        - key: system-namespace
          operator: DoesNotExist
  passSameTenantLabels: ["tenant"]
```

Ensuring non-overlapping priorities not only among CNP, but with the new CRD becomes even more complicated.

**CONS**: 

- new CRD
- makes it harder to manage priorities across CRDs

**PROS**

- No changes to the existing CNP object
- Users that don't care about tenancy can just ignore this CRD
- We can throw it away if we want to change API again
- Lets us decide whether we want only 1 tenancy definition or multiple tenancy definitions in the cluster

#### Example

Using option 1 from the previous section on priorities specification, we can outline further details here to get yaml
examples for every use case.

* 4.1 "overridable isolation", Engineering vs Marketing
```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Baseline
  priority: 10
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/department
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/department"]
  # deny cluster internal traffic by default
  egress:
    - action: Deny
      to:
        - namespaces: {}
  ingress:
    - action: Deny
      from:
        - namespaces: {}
```

If a department wants to override this rule, they can apply a namespaced NetworkPolicy.

* 4.2 strict isolation, Coke vs Pepsi

```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 10
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/tenant
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/tenant"]
  egress:
    - action: Deny
      to:
        - namespaces: {}
  ingress:
    - action: Deny
      from:
        - namespaces: {}
```

To make an admin-level exception, e.g. allowing coke-admin-team to talk to pepsi-admin-team, we can create 2 more
CNPs with higher priority like so

```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 5
  subject:
    namespaces:
      matchLabels:
        importantcompany.com/team: coke-admin-team
  egress:
    - action: Accept
      to:
        - namespaces:
            matchLabels:
              importantcompany.com/team: pepsi-admin-team
  ingress:
    - action: Accept
      from:
        - namespaces:
            matchLabels:
              importantcompany.com/team: pepsi-admin-team
---
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 5
  subject:
    namespaces:
      matchLabels:
        importantcompany.com/team: pepsi-admin-team
  egress:
    - action: Accept
      to:
        - namespaces:
            matchLabels: 
              importantcompany.com/team: coke-admin-team
  ingress:
    - action: Accept
      from:
        - namespaces:
            matchLabels:
              importantcompany.com/team: coke-admin-team
```

* 4.3 Allow internal connections for tenants

Baseline tier, simple guardrails

```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Baseline
  priority: 10
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/tenant
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/tenant"]
  # deny cluster internal traffic by default
  egress:
    - action: Deny
      to:
        - namespaces: {}
  ingress:
    - action: Deny
      from:
        - namespaces: {}
```

Admin tier, strict allow-list policy
```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 10
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/tenant
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/tenant"]
  egress:
    - name: allow-dns
      action: Accept
      to:
        - pods:
            namespaceSelector:
              matchLabels:
                kubernetes.io/metadata.name: kube-system
            podSelector:
              matchLabels:
                k8s-app: kube-dns
      protocols:
        - udp:
            destinationPort:
              number: 53
        - tcp:
            destinationPort:
              number: 53
    - name: allow-kube-apiserver
      action: Accept
      to:
        - nodes:
            matchExpressions:
              - {key: node-role.kubernetes.io/control-plane, operator: Exists}
      protocols:
        - tcp:
            destinationPort:
              number: 6443
    - action: Deny
      to:
        - networks: ["0.0.0.0/0", "::/0"]
  ingress:
    - action: Deny
      from:
        - namespaces: {}
```

* 4.4 Tenants interaction with CNP

* 4.4.1 allow from monitoring + deny from not same tenant
```yaml
kind: ClusterNetworkPolicy
spec:
  tier: Admin
  priority: 10
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/tenant
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/tenant"]
  ingress:
    - name: allow-from-prometheus
      action: Accept
      from:
        - pods:
            namespaceSelector:
              matchLabels:
                kubernetes.io/metadata.name: monitoring
            podSelector:
              matchLabels:
                app.kubernetes.io/name: prometheus
    - action: Deny
      from:
        - namespaces: {}
  egress:
    - action: Deny
      to:
        - namespaces: {}
```

* 4.4.2 allow from same tenant + BANP deny all
```yaml
# tenancy: pass same-tenant traffic, ranked above the cluster-wide deny
kind: ClusterNetworkPolicy
spec:
  tier: Baseline
  priority: 5
  subject:
    namespaces:
      matchExpressions:
        - key: importantcompany.com/tenant
          operator: Exists
  passSameTenantLabels: ["importantcompany.com/tenant"]
---
# existing cluster-wide default deny, for all namespaces
kind: ClusterNetworkPolicy
spec:
  tier: Baseline
  priority: 10
  subject:
    namespaces: {}
  egress:
    - action: Deny
      to:
        - namespaces: {}
  ingress:
    - action: Deny
      from:
        - namespaces: {}
```

## Conformance Details

TBD
<!---
(This section describes the names to be used for the feature or
features in conformance tests and profiles.

These should be `CamelCase` names that specify the feature as
precisely as possible, and are particularly important for
Extended features, since they may be surfaced to users.)
-->

## Alternatives

Other alternatives were mentioned https://docs.google.com/document/d/113xBe7VMK7hMYdIdB9gobp7JwVkWQLnqdMPNkamfaK8/edit,
but none of them cover all the Goals defined in this NPEP.

There are 2 main problems with leaving Tenancy as a CNP peer:
1. tenancy is only based on namespace labels, but CNP subject allows using pod selector too
2. tenancy definition is less obvious, since it is a part of the peers list. Usually peer rules are the same for
all CNP subject pods, but for tenancy that is not true.
3. There are actually more that 2 problems, mainly about allowing much more configurations for tenancy than we have
user stories for, but it is covered in the previous sections :)

## References

- https://docs.google.com/document/d/113xBe7VMK7hMYdIdB9gobp7JwVkWQLnqdMPNkamfaK8
