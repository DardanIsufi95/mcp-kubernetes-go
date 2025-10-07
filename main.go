package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// Initialize Kubernetes client
	if err := initKubernetesClient(); err != nil {
		log.Fatalf("Kubernetes client initialization failed: %v", err)
	}

	// Create MCP server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "mcp-kubernetes-troubleshooting",
			Version: "v1.0.0",
		},
		nil,
	)

	// Register troubleshooting tools
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pods",
		Description: `List pods in a namespace with their status, ready state, and restart counts.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetPods)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pod_details",
		Description: `Get detailed information about a specific pod including events, conditions, and container status.

**Example usage:**
` + "```json" + `
{
  "name": "my-pod",
  "namespace": "default"
}
` + "```",
	}, GetPodDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pod_logs",
		Description: `Get logs from a pod container. Supports tailing and filtering by container name.

**Example usage:**
` + "```json" + `
{
  "name": "my-pod",
  "namespace": "default",
  "container": "main-container",
  "tail_lines": 100
}
` + "```",
	}, GetPodLogs)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_deployments",
		Description: `List deployments in a namespace with their status and replica counts.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetDeployments)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_deployment_details",
		Description: `Get detailed information about a deployment including rollout status and conditions.

**Example usage:**
` + "```json" + `
{
  "name": "my-deployment",
  "namespace": "default"
}
` + "```",
	}, GetDeploymentDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_services",
		Description: `List services in a namespace with their type, cluster IP, and ports.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetServices)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_service_details",
		Description: `Get detailed information about a service including endpoints and selector.

**Example usage:**
` + "```json" + `
{
  "name": "my-service",
  "namespace": "default"
}
` + "```",
	}, GetServiceDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_ingresses",
		Description: `List ingresses in a namespace with their hosts and status.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetIngresses)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_ingress_details",
		Description: `Get detailed information about an ingress including rules and backend services.

**Example usage:**
` + "```json" + `
{
  "name": "my-ingress",
  "namespace": "default"
}
` + "```",
	}, GetIngressDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_configmaps",
		Description: `List configmaps in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetConfigMaps)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_secrets",
		Description: `List secrets in a namespace (metadata only, no sensitive data).

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetSecrets)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_events",
		Description: `Get events in a namespace, optionally filtered by resource type and name.

**Example usage:**
` + "```json" + `
{
  "namespace": "default",
  "resource_type": "Pod",
  "resource_name": "my-pod"
}
` + "```",
	}, GetEvents)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_node_status",
		Description: `Get cluster node status and resource usage.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNodeStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_namespaces",
		Description: `List all namespaces in the cluster.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNamespaces)

	mcp.AddTool(server, &mcp.Tool{
		Name: "describe_resource",
		Description: `Get detailed description of any Kubernetes resource (similar to kubectl describe).

**Example usage:**
` + "```json" + `
{
  "resource_type": "pod",
  "name": "my-pod",
  "namespace": "default"
}
` + "```",
	}, DescribeResource)

	// Register volume tools
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_persistent_volumes",
		Description: `List persistent volumes with their status, capacity, and access modes.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetPersistentVolumes)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_persistent_volume_claims",
		Description: `List persistent volume claims in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetPersistentVolumeClaims)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_persistent_volume_details",
		Description: `Get detailed information about a specific persistent volume.

**Example usage:**
` + "```json" + `
{
  "name": "my-pv"
}
` + "```",
	}, GetPersistentVolumeDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_storage_classes",
		Description: `List storage classes available in the cluster.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetStorageClasses)

	// Register health check tools
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pod_health_status",
		Description: `Get health check status for all pods in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetPodHealthStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_health_check_details",
		Description: `Get detailed health check information for a specific pod.

**Example usage:**
` + "```json" + `
{
  "name": "my-pod",
  "namespace": "default"
}
` + "```",
	}, GetHealthCheckDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_node_health_status",
		Description: `Get health status for all nodes in the cluster.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNodeHealthStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_cluster_health_summary",
		Description: `Get overall cluster health summary.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetClusterHealthSummary)

	// Register metrics tools
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_node_resource_usage",
		Description: `Get CPU and memory usage for all nodes (requires metrics-server).

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNodeResourceUsage)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pod_resource_usage",
		Description: `Get CPU and memory usage for all pods in a namespace (requires metrics-server).

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetPodResourceUsage)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_pod_resource_details",
		Description: `Get detailed resource usage for a specific pod (requires metrics-server).

**Example usage:**
` + "```json" + `
{
  "name": "my-pod",
  "namespace": "default"
}
` + "```",
	}, GetPodResourceDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_node_disk_usage",
		Description: `Get disk usage information for all nodes.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNodeDiskUsage)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_resource_quotas",
		Description: `List resource quotas in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetResourceQuotas)

	// Register network tools
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_network_policies",
		Description: `List network policies in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetNetworkPolicies)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_network_policy_details",
		Description: `Get detailed information about a specific network policy.

**Example usage:**
` + "```json" + `
{
  "name": "my-network-policy",
  "namespace": "default"
}
` + "```",
	}, GetNetworkPolicyDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_endpoints",
		Description: `List endpoints in a namespace.

**Example usage:**
` + "```json" + `
{
  "namespace": "default"
}
` + "```",
	}, GetEndpoints)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_endpoint_details",
		Description: `Get detailed information about a specific endpoint.

**Example usage:**
` + "```json" + `
{
  "name": "my-service",
  "namespace": "default"
}
` + "```",
	}, GetEndpointDetails)

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_network_policy_summary",
		Description: `Get summary of all network policies across all namespaces.

**Example usage:**
` + "```json" + `
{}
` + "```",
	}, GetNetworkPolicySummary)

	log.Printf("Starting MCP Kubernetes troubleshooting server with 30 tools")

	// Run the server over stdin/stdout
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
