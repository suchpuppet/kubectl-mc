package executor

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/suchpuppet/kubectl-mc/pkg/client"
	"github.com/suchpuppet/kubectl-mc/pkg/discovery"
	"github.com/suchpuppet/kubectl-mc/pkg/kubeconfig"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	k8sdiscovery "k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
)

// Executor handles multi-cluster command execution
type Executor struct {
	mappingManager *kubeconfig.Manager
	configFlags    *genericclioptions.ConfigFlags
	config         ExecutorConfig
}

// NewExecutor creates a new multi-cluster executor
func NewExecutor(mappingManager *kubeconfig.Manager, configFlags *genericclioptions.ConfigFlags) *Executor {
	return &Executor{
		mappingManager: mappingManager,
		configFlags:    configFlags,
		config:         DefaultConfig(),
	}
}

// Get executes a get command across multiple clusters
func (e *Executor) Get(ctx context.Context, clusters []discovery.ClusterInfo, resource, name, namespace string) (*AggregatedResults, error) {
	results := NewAggregatedResults(clusters)

	// Create a channel for results
	resultChan := make(chan ClusterResult, len(clusters))

	// Create semaphore for concurrency control
	sem := make(chan struct{}, e.config.MaxConcurrency)

	// WaitGroup to wait for all goroutines
	var wg sync.WaitGroup

	// Execute get on each cluster in parallel
	for _, cluster := range clusters {
		wg.Add(1)
		go func(c discovery.ClusterInfo) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Create context with timeout
			ctx, cancel := context.WithTimeout(ctx, time.Duration(e.config.TimeoutSeconds)*time.Second)
			defer cancel()

			// Execute get on this cluster
			result := e.getFromCluster(ctx, c, resource, name, namespace)
			resultChan <- result
		}(cluster)
	}

	// Wait for all goroutines to complete and close the channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		results.AddResult(result)
	}

	return results, nil
}

// Describe executes a describe command across multiple clusters
func (e *Executor) Describe(ctx context.Context, clusters []discovery.ClusterInfo, resource, name, namespace string) (*AggregatedResults, error) {
	results := NewAggregatedResults(clusters)

	// Create a channel for results
	resultChan := make(chan ClusterResult, len(clusters))

	// Create semaphore for concurrency control
	sem := make(chan struct{}, e.config.MaxConcurrency)

	// WaitGroup to wait for all goroutines
	var wg sync.WaitGroup

	// Execute describe on each cluster in parallel
	for _, cluster := range clusters {
		wg.Add(1)
		go func(c discovery.ClusterInfo) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Create context with timeout
			ctx, cancel := context.WithTimeout(ctx, time.Duration(e.config.TimeoutSeconds)*time.Second)
			defer cancel()

			// Execute describe on this cluster
			result := e.describeFromCluster(ctx, c, resource, name, namespace)
			resultChan <- result
		}(cluster)
	}

	// Wait for all goroutines to complete and close the channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		results.AddResult(result)
	}

	return results, nil
}

// Apply executes an apply command across multiple clusters
func (e *Executor) Apply(ctx context.Context, clusters []discovery.ClusterInfo, files []string, namespace, dryRun string) (*AggregatedResults, error) {
	results := NewAggregatedResults(clusters)

	// Use a semaphore to limit concurrency
	sem := make(chan struct{}, e.config.MaxConcurrency)
	var wg sync.WaitGroup
	resultChan := make(chan ClusterResult, len(clusters))

	for _, cluster := range clusters {
		wg.Add(1)
		go func(c discovery.ClusterInfo) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Create context with timeout
			ctx, cancel := context.WithTimeout(ctx, time.Duration(e.config.TimeoutSeconds)*time.Second)
			defer cancel()

			// Execute apply on this cluster
			result := e.applyToCluster(ctx, c, files, namespace, dryRun)
			resultChan <- result
		}(cluster)
	}

	// Wait for all goroutines to complete and close the channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		results.AddResult(result)
	}

	return results, nil
}

// Delete executes a delete command across multiple clusters
func (e *Executor) Delete(ctx context.Context, clusters []discovery.ClusterInfo, files []string, namespace string, args []string) (*AggregatedResults, error) {
	results := NewAggregatedResults(clusters)

	// Use a semaphore to limit concurrency
	sem := make(chan struct{}, e.config.MaxConcurrency)
	var wg sync.WaitGroup
	resultChan := make(chan ClusterResult, len(clusters))

	for _, cluster := range clusters {
		wg.Add(1)
		go func(c discovery.ClusterInfo) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Create context with timeout
			ctx, cancel := context.WithTimeout(ctx, time.Duration(e.config.TimeoutSeconds)*time.Second)
			defer cancel()

			// Execute delete on this cluster
			result := e.deleteFromCluster(ctx, c, files, namespace, args)
			resultChan <- result
		}(cluster)
	}

	// Wait for all goroutines to complete and close the channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		results.AddResult(result)
	}

	return results, nil
}

// getFromCluster executes a get command on a single cluster
func (e *Executor) getFromCluster(ctx context.Context, cluster discovery.ClusterInfo, resource, name, namespace string) ClusterResult {
	result := ClusterResult{
		ClusterName: cluster.Name,
		Items:       []unstructured.Unstructured{},
	}

	// Get the kubeconfig context for this cluster
	contextName, err := e.mappingManager.GetContext(cluster.Name)
	if err != nil {
		result.Error = fmt.Errorf("no kubeconfig context mapped for cluster %s", cluster.Name)
		return result
	}

	// Create client factory for this cluster's context
	factory, err := client.NewFactory(contextName, e.configFlags)
	if err != nil {
		result.Error = fmt.Errorf("failed to create client factory: %w", err)
		return result
	}

	// Get dynamic client
	dynamicClient, err := factory.DynamicClient()
	if err != nil {
		result.Error = fmt.Errorf("failed to create dynamic client: %w", err)
		return result
	}

	// Get discovery client to resolve resource types
	discoveryClient, err := factory.DiscoveryClient()
	if err != nil {
		result.Error = fmt.Errorf("failed to create discovery client: %w", err)
		return result
	}

	// Handle special "all" resource type - expand to common resource types
	if resource == "all" {
		return e.getAllResources(ctx, cluster, dynamicClient, discoveryClient, name, namespace)
	}

	// Resolve the GVR for the resource and check if it's namespaced
	gvr, isNamespaced, err := e.resolveGVRWithScope(discoveryClient, resource)
	if err != nil {
		result.Error = fmt.Errorf("failed to resolve resource type: %w", err)
		return result
	}

	// Execute the get operation
	var resourceInterface dynamic.ResourceInterface
	if isNamespaced && namespace != "" {
		// Only apply namespace scope if the resource is actually namespaced
		resourceInterface = dynamicClient.Resource(gvr).Namespace(namespace)
	} else {
		// Cluster-scoped resource or no namespace specified
		resourceInterface = dynamicClient.Resource(gvr)
	}

	// Check if name contains wildcards
	hasWildcard := name != "" && (strings.Contains(name, "*") || strings.Contains(name, "?") || strings.Contains(name, "["))

	// If we have a specific name (no wildcards) AND a namespace is specified, we can use Get
	// Otherwise, we need to List and filter
	if name != "" && !hasWildcard && namespace != "" && isNamespaced {
		// Get specific resource by exact name in a specific namespace
		item, err := resourceInterface.Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			result.Error = fmt.Errorf("failed to get resource: %w", err)
			return result
		}
		result.Items = append(result.Items, *item)
	} else {
		// List resources in one of these cases:
		// 1. No name specified (list all)
		// 2. Name has wildcards (list and filter)
		// 3. Name specified but namespace is empty (all namespaces - must list and filter)
		// 4. Cluster-scoped resource with name (must list and filter)
		list, err := resourceInterface.List(ctx, metav1.ListOptions{})
		if err != nil {
			result.Error = fmt.Errorf("failed to list resources: %w", err)
			return result
		}

		// If specific name or wildcard pattern specified, filter results
		if name != "" {
			for _, item := range list.Items {
				if hasWildcard {
					// Wildcard matching
					matched, err := filepath.Match(name, item.GetName())
					if err == nil && matched {
						result.Items = append(result.Items, item)
					}
				} else {
					// Exact name matching (for all-namespaces case)
					if item.GetName() == name {
						result.Items = append(result.Items, item)
					}
				}
			}
		} else {
			// No filter, return all
			result.Items = append(result.Items, list.Items...)
		}
	}

	result.Success = true
	return result
}

// getAllResources handles the special "all" resource type by querying multiple common resource types
func (e *Executor) getAllResources(ctx context.Context, cluster discovery.ClusterInfo, dynamicClient dynamic.Interface, discoveryClient k8sdiscovery.DiscoveryInterface, name, namespace string) ClusterResult {
	result := ClusterResult{
		ClusterName: cluster.Name,
		Items:       []unstructured.Unstructured{},
	}

	// List of resource types that "kubectl get all" includes
	// Based on kubectl's behavior: pods, services, daemonsets, deployments, replicasets, statefulsets, jobs, cronjobs
	allResourceTypes := []string{
		"pods",
		"services",
		"daemonsets",
		"deployments",
		"replicasets",
		"statefulsets",
		"jobs",
		"cronjobs",
	}

	// Query each resource type and aggregate results
	for _, resourceType := range allResourceTypes {
		// Resolve the GVR for this resource type
		gvr, isNamespaced, err := e.resolveGVRWithScope(discoveryClient, resourceType)
		if err != nil {
			// Skip resources that don't exist in this cluster (e.g., older k8s versions)
			continue
		}

		// Execute the get operation for this resource type
		var resourceInterface dynamic.ResourceInterface
		if isNamespaced && namespace != "" {
			resourceInterface = dynamicClient.Resource(gvr).Namespace(namespace)
		} else {
			resourceInterface = dynamicClient.Resource(gvr)
		}

		// List resources (name filtering not typically used with "all")
		list, err := resourceInterface.List(ctx, metav1.ListOptions{})
		if err != nil {
			// Skip on error - some resources may not be accessible
			continue
		}

		// Add items to result
		result.Items = append(result.Items, list.Items...)
	}

	result.Success = true
	return result
}

// resolveGVRWithScope resolves a resource name to its GroupVersionResource and scope using discovery
func (e *Executor) resolveGVRWithScope(discoveryClient k8sdiscovery.DiscoveryInterface, resource string) (schema.GroupVersionResource, bool, error) {
	// Use discovery client to get all API resources
	apiResourceLists, err := discoveryClient.ServerPreferredResources()
	if err != nil {
		// Partial errors are OK - some APIs may not be available
		if apiResourceLists == nil {
			return schema.GroupVersionResource{}, false, fmt.Errorf("failed to discover API resources: %w", err)
		}
	}

	// Search for matching resource
	for _, apiResourceList := range apiResourceLists {
		if apiResourceList == nil {
			continue
		}

		// Parse GroupVersion from the list
		gv, err := schema.ParseGroupVersion(apiResourceList.GroupVersion)
		if err != nil {
			continue
		}

		// Check each resource in this API group
		for _, apiResource := range apiResourceList.APIResources {
			// Match by name, singular name, or short names
			if apiResource.Name == resource ||
				apiResource.SingularName == resource ||
				containsString(apiResource.ShortNames, resource) {
				return schema.GroupVersionResource{
					Group:    gv.Group,
					Version:  gv.Version,
					Resource: apiResource.Name,
				}, apiResource.Namespaced, nil
			}
		}
	}

	return schema.GroupVersionResource{}, false, fmt.Errorf("resource type '%s' not found in API", resource)
}

// containsString checks if a string is in a slice
func containsString(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}

// describeFromCluster executes a describe command on a single cluster using kubectl
func (e *Executor) describeFromCluster(ctx context.Context, cluster discovery.ClusterInfo, resource, name, namespace string) ClusterResult {
	result := ClusterResult{
		ClusterName: cluster.Name,
		Items:       []unstructured.Unstructured{},
	}

	// Get the kubeconfig context for this cluster
	contextName, err := e.mappingManager.GetContext(cluster.Name)
	if err != nil {
		result.Error = fmt.Errorf("no kubeconfig context mapped for cluster %s", cluster.Name)
		return result
	}

	// Use kubectl describe directly for perfect formatting
	output, err := e.executeKubectlDescribe(ctx, contextName, resource, name, namespace)
	if err != nil {
		result.Error = err
		return result
	}

	result.Output = output
	result.Success = true
	return result
}

// applyToCluster executes kubectl apply on a single cluster
func (e *Executor) applyToCluster(ctx context.Context, cluster discovery.ClusterInfo, files []string, namespace, dryRun string) ClusterResult {
	result := ClusterResult{
		ClusterName: cluster.Name,
		Items:       []unstructured.Unstructured{},
	}

	// Get the kubeconfig context for this cluster
	contextName, err := e.mappingManager.GetContext(cluster.Name)
	if err != nil {
		result.Error = fmt.Errorf("no kubeconfig context mapped for cluster %s", cluster.Name)
		return result
	}

	// Build kubectl apply command
	args := []string{"apply"}

	// Add files
	for _, file := range files {
		args = append(args, "-f", file)
	}

	// Add namespace if specified
	if namespace != "" {
		args = append(args, "-n", namespace)
	}

	// Add dry-run flag if specified
	if dryRun != "" {
		args = append(args, "--dry-run="+dryRun)
	}

	// Add context
	args = append(args, "--context", contextName)

	// Execute kubectl apply
	cmd := exec.CommandContext(ctx, "kubectl", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		result.Error = fmt.Errorf("kubectl apply failed: %w, output: %s", err, string(output))
		return result
	}

	result.Output = string(output)
	result.Success = true
	return result
}

// deleteFromCluster executes kubectl delete on a single cluster
func (e *Executor) deleteFromCluster(ctx context.Context, cluster discovery.ClusterInfo, files []string, namespace string, args []string) ClusterResult {
	result := ClusterResult{
		ClusterName: cluster.Name,
		Items:       []unstructured.Unstructured{},
	}

	// Get the kubeconfig context for this cluster
	contextName, err := e.mappingManager.GetContext(cluster.Name)
	if err != nil {
		result.Error = fmt.Errorf("no kubeconfig context mapped for cluster %s", cluster.Name)
		return result
	}

	// Build kubectl delete command
	cmdArgs := []string{"delete"}

	// Add files if specified
	if len(files) > 0 {
		for _, file := range files {
			cmdArgs = append(cmdArgs, "-f", file)
		}
	} else if len(args) > 0 {
		// Add resource type and name from args
		cmdArgs = append(cmdArgs, args...)
	}

	// Add namespace if specified
	if namespace != "" {
		cmdArgs = append(cmdArgs, "-n", namespace)
	}

	// Add context
	cmdArgs = append(cmdArgs, "--context", contextName)

	// Execute kubectl delete
	cmd := exec.CommandContext(ctx, "kubectl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if the error is "NotFound" - treat as success since resource doesn't exist
		outputStr := string(output)
		if strings.Contains(outputStr, "NotFound") || strings.Contains(outputStr, "not found") {
			result.Output = outputStr
			result.Success = true
			return result
		}
		result.Error = fmt.Errorf("kubectl delete failed: %w, output: %s", err, outputStr)
		return result
	}

	result.Output = string(output)
	result.Success = true
	return result
}

// executeKubectlDescribe shells out to kubectl describe for perfect formatting
func (e *Executor) executeKubectlDescribe(ctx context.Context, contextName, resource, name, namespace string) (string, error) {
	args := []string{"describe", resource}

	if name != "" {
		args = append(args, name)
	}

	if namespace != "" {
		args = append(args, "-n", namespace)
	}

	args = append(args, "--context", contextName)

	// Execute kubectl
	cmd := exec.CommandContext(ctx, "kubectl", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("kubectl describe failed: %w, output: %s", err, string(output))
	}

	return string(output), nil
}
