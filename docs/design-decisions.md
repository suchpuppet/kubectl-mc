# Design Decisions

This document explains the key architectural and strategic decisions made for kubectl-mc.

## Why Not OCM-Specific?

While this project uses OCM infrastructure for development, the plugin is designed to work with any sig-multicluster-compliant environment. This ensures:

- **Broader adoption** across different multi-cluster solutions
- **Alignment** with sig-multicluster's vendor-neutral mission
- **Suitability** for donation to the sig-multicluster community

OCM-specific tooling (like `clusteradm`) serves OCM users. This plugin serves all sig-multicluster users.

### OCM-Specific Alternative

For OCM-only environments, a separate plugin could be developed that:
- Directly queries `ManagedCluster` resources
- Leverages OCM-specific features and metadata
- Provides tighter OCM integration

This separation maintains vendor neutrality for the sig-multicluster donation while allowing ecosystem-specific enhancements.

## Why Not Extend `clusteradm`?

`clusteradm` is OCM's administrative CLI for cluster lifecycle management (registration, acceptance, addon management). This plugin provides kubectl-style resource operations across clusters - a fundamentally different use case.

**clusteradm focuses on:**
- Cluster registration and lifecycle
- Hub installation and configuration
- Addon management
- Administrative operations

**kubectl-mc focuses on:**
- Day-to-day resource operations (get, describe, apply)
- kubectl-familiar UX for developers
- End-user operations, not admin operations
- Multi-cluster resource management

They complement each other: `clusteradm` sets up the infrastructure, `kubectl-mc` operates within it.

## Write Operations: Implemented with Safety First

Write operations (`apply`, `delete`) are now implemented with careful attention to safety and user experience.

### Design Principles for Write Operations

Multi-cluster write operations are inherently risky. A single command could affect dozens of clusters. We implemented several safety mechanisms:

1. **Default to all clusters** - Matches kubectl UX where operations apply broadly unless explicitly scoped
2. **Clear warnings** - Shows which clusters will be affected before executing
3. **Cluster targeting** - Support `--clusters` and `--exclude` flags for explicit control
4. **Dry-run support** - `--dry-run` flag for preview without changes
5. **Comprehensive reporting** - Per-cluster results with success/failure summary
6. **Shell out to kubectl** - Leverage native kubectl for apply/delete to ensure compatibility

### Safety Mechanisms

**Warning Before Execution:**
```
⚠️  WARNING: This will apply changes to 3 cluster(s)
Clusters: prod-us-east, prod-us-west, prod-eu-west
```

**Per-Cluster Results:**
- Shows exactly what happened on each cluster
- Clear success/failure indicators (✅/❌)
- Full kubectl output preserved
- Summary statistics at end

**Explicit Targeting:**
```bash
# Default to all discovered clusters
kubectl mc apply -f deployment.yaml

# Target specific clusters
kubectl mc apply -f deployment.yaml --clusters=prod-*

# Exclude clusters
kubectl mc apply -f deployment.yaml --exclude=*-staging
```

### Shell-Out Hybrid Approach

For `apply` and `delete`, we shell out to `kubectl` rather than using client-go directly:

**Benefits:**
- Leverage all kubectl features and flags
- Perfect compatibility with kubectl behavior
- Support for features like strategic merge, server-side apply
- Consistent output formatting

**Implementation:**
```go
// Execute kubectl apply on each cluster in parallel
cmd := exec.CommandContext(ctx, "kubectl", "apply", "-f", file, "--context", contextName)
output, err := cmd.CombinedOutput()
```

This hybrid approach (native client-go for `get`, shell-out for `apply`/`delete`) balances safety, compatibility, and functionality.

## Kubeconfig Management: Two-Track Approach

The plugin supports both manual context configuration and platform-specific automation, recognizing that real-world environments are heterogeneous.

### Track 1: Manual Context Management (Universal)

**Why it's essential:**
- Works for ANY cluster (cloud, on-prem, edge, custom)
- Users retain full control over authentication
- No assumptions about infrastructure
- Standard kubectl patterns

**How it works:**
```bash
# User configures contexts themselves
kubectl config set-context cluster-1 --cluster=prod-us-west --user=my-user

# Plugin creates mapping file
kubectl mc setup
# Interactive: "Cluster 'prod-us-west-1' -> which context? cluster-1"
```

### Track 2: Platform-Specific Helpers (Convenience)

**Why it's valuable:**
- Automates repetitive cloud credential fetching
- Reduces setup friction for cloud-native users
- Leverages existing cloud CLI tools
- Optional enhancement, not a requirement

**How it works:**
```bash
kubectl mc setup --provider aws
# Plugin discovers clusters via ClusterProfile
# Extracts AWS metadata (region, cluster name)
# Executes: aws eks update-kubeconfig --name <name> --region <region>
# Creates context mapping automatically
```

## ClusterProfile Properties vs Secrets for Authentication

### Why Properties, Not Secrets?

For Phase 2 automatic credential configuration, we use ClusterProfile `status.properties` to store exec plugin metadata rather than Kubernetes Secrets. This design decision reflects the user credentials model.

#### The Problem with Secrets

The KEP-4322 (ClusterProfile API) suggests using Secrets to store kubeconfig data:

```yaml
apiVersion: v1
kind: Secret
metadata:
  labels:
    x-k8s.io/cluster-profile: eks-prod
data:
  Config: <base64-kubeconfig-with-exec-plugin>
```

**This doesn't work for user-credential-based exec plugins** because:

1. **Static credentials**: Secrets assume stored tokens/certs, not dynamic user credentials
2. **Security**: Storing exec commands in secrets doesn't help - users need their own cloud CLI credentials
3. **Shared state**: Secrets would need to be per-user, creating management complexity
4. **Wrong abstraction**: The secret can't contain the user's `~/.aws/credentials` or gcloud auth

#### The Properties Solution

Store exec plugin **metadata** in ClusterProfile properties:

```yaml
status:
  properties:
  - name: auth.exec.command
    value: "aws"
  - name: auth.exec.args
    value: "eks,get-token,--cluster-name,production,--region,us-east-1"
  - name: auth.exec.apiVersion
    value: "client.authentication.k8s.io/v1beta1"
```

**Benefits:**

1. **User credentials**: Exec plugin runs locally using user's own cloud CLI credentials
2. **No secrets**: Metadata is configuration, not sensitive data
3. **Shared**: Same ClusterProfile works for all users (they use their own creds)
4. **Simple**: OCM addon populates once, works for everyone
5. **Cloud-native**: Leverages existing AWS CLI, gcloud, az CLI authentication

#### When Secrets ARE Appropriate

Secrets remain useful for:
- Service account tokens
- Static client certificates
- OIDC tokens for service accounts
- Hub cluster service principals

But for **end-user operations with cloud CLI tools**, properties + local credentials is the right model.

### No Hardcoded Logic Per Cloud

The properties approach avoids hardcoding cloud-specific logic in kubectl-mc:

**Bad (hardcoded)**:
```go
if clusterType == "eks" {
    // Hardcode AWS logic
    execConfig = buildAWSExecConfig(clusterName, region)
} else if clusterType == "gke" {
    // Hardcode GCP logic
    execConfig = buildGKEExecConfig(project, zone, clusterName)
}
```

**Good (generic)**:
```go
// Read exec config from properties generically
execCommand := getProperty(props, "auth.exec.command")
if execCommand != "" {
    execConfig = &api.ExecConfig{
        Command:    execCommand,
        Args:       strings.Split(getProperty(props, "auth.exec.args"), ","),
        APIVersion: getProperty(props, "auth.exec.apiVersion"),
    }
}
```

kubectl-mc remains cloud-agnostic. The OCM addon (or cluster manager) provides the cloud-specific metadata.

### Why Both?

Real organizations use mixed environments:
- Some EKS clusters (can use AWS helper)
- Some on-prem clusters (need manual setup)
- Some GKE clusters (can use GCP helper)
- Some custom Kubernetes distributions

The two-track approach accommodates this reality without forcing users into a single authentication model.

## Vendor Neutrality: A Non-Negotiable Principle

Since this plugin is intended for donation to sig-multicluster, it **must not depend on any vendor-specific APIs**.

### What This Means

**Use:**
- ClusterProfile API (sig-multicluster standard)
- About API (sig-multicluster standard)
- Cluster Inventory API (sig-multicluster standard)

**Do NOT use:**
- OCM `ManagedCluster` resources
- Rancher-specific APIs
- Any vendor/solution-specific extensions

### Why This Matters

1. **sig-multicluster mission**: Promote interoperability and standards
2. **Broader applicability**: Works across different multi-cluster solutions
3. **Community adoption**: Not tied to any single ecosystem
4. **Upstream acceptance**: Essential for sig-multicluster hosting

### Relationship with OCM

This project is **orthogonal to OCM** and designed to complement it:

- OCM provides hub cluster infrastructure
- OCM manages cluster lifecycle and registration
- `kubectl-mc` provides the user-facing kubectl-like experience
- Both use sig-multicluster standard APIs

**OCM users benefit from kubectl-mc without kubectl-mc requiring OCM.**

## Error Handling Philosophy

Multi-cluster operations will experience partial failures. This is normal, not exceptional.

### Graceful Degradation

Show partial results rather than failing entirely:

```
Warning: Failed to query 2 clusters:
  - cluster-3: connection timeout (possible network issue)
  - cluster-7: unauthorized (check your credentials)

Showing results from 8/10 clusters:

NAMESPACE     NAME              CLUSTER        READY   STATUS    RESTARTS   AGE
default       nginx-abc123      cluster-1      1/1     Running   0          5d
...
```

### Design Principles

1. **Partial success is success** - Return available data
2. **Clear attribution** - Show which cluster failed and why
3. **Actionable errors** - Guide users to solutions
4. **Don't block on failures** - Continue processing other clusters
5. **Summary at end** - Remind user of partial results

## Phased Implementation Strategy

### Why Phases?

1. **Risk management** - Validate before expanding scope
2. **Community feedback** - Iterate based on real usage
3. **Foundation first** - Establish patterns before complexity
4. **Learning** - Understand multi-cluster challenges incrementally

### Phase Breakdown

**Phase 1: Prove the Concept**
- Read-only operations only
- Basic discovery and aggregation
- Manual kubeconfig setup
- Get community using it and providing feedback

**Phase 2: Polish the Experience**
- Automated credential helpers
- Advanced filtering
- Better error messages

**Phase 3: Carefully Add Write Operations**
- Safety mechanisms in place
- Confirmation prompts
- Dry-run mode
- Progressive rollout

**Phase 4: Enhanced UX**
- Visual improvements
- Interactive features
- Quality-of-life enhancements

## Scale Considerations

The plugin is designed for environments with **10s to 100s of clusters**.

### Performance Strategies

1. **Parallel execution** - Query clusters concurrently
2. **Timeouts** - Don't wait forever for slow clusters
3. **Caching** - Cache cluster discovery with appropriate TTL
4. **Streaming output** - Show results as they arrive
5. **Selective targeting** - Filter clusters before execution

### When NOT to Use This Plugin

- **1000+ clusters** - Consider purpose-built aggregation systems
- **Real-time monitoring** - Use dedicated monitoring solutions
- **Complex cross-cluster queries** - May need custom tooling

## Future Evolution

This is a v1 design. Future versions may explore:

- Policy-based cluster selection
- Cross-cluster resource dependencies
- RBAC aggregation and visualization
- Integration with GitOps workflows
- Cost/usage reporting across clusters
- Cluster health scoring

All future features must maintain vendor neutrality and sig-multicluster standards compliance.
