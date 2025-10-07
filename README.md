# MCP Kubernetes Troubleshooting Server

A Model Context Protocol (MCP) server for Kubernetes cluster troubleshooting and inspection, implemented in Go. This server provides read-only access to Kubernetes resources for debugging and monitoring purposes.

## Features

✅ **Read-Only Operations**: Safe, non-destructive troubleshooting  
✅ **Comprehensive Resource Coverage**: Pods, Deployments, Services, Ingresses, ConfigMaps, Secrets, Events, Nodes, Namespaces  
✅ **Detailed Resource Inspection**: Get detailed information about any Kubernetes resource  
✅ **Log Access**: Retrieve container logs with configurable tailing  
✅ **Event Monitoring**: View cluster events with filtering capabilities  
✅ **Node Status**: Monitor cluster node health and resource usage  
✅ **Namespace Management**: List and inspect namespaces  
✅ **Stdio Transport**: Works with Cursor, Claude Desktop, and other MCP clients  

## Quick Start

### 1. Prerequisites

- Go 1.23.0 or higher
- Access to a Kubernetes cluster
- Valid kubeconfig file or in-cluster configuration

### 2. Build and Run

```bash
go mod tidy
go build -o mcp-kubernetes-server.exe .
./mcp-kubernetes-server.exe
```

### 3. Configuration

The server automatically detects the Kubernetes configuration:

- **In-cluster**: Uses service account when running inside a pod
- **Out-of-cluster**: Uses `~/.kube/config` or `KUBECONFIG` environment variable

## MCP Client Configuration

### Cursor / VS Code

Create `.cursor/mcp.json` or `.vscode/mcp.json`:

```json
{
  "mcpServers": {
    "kubernetes-troubleshooting": {
      "command": "C:\\Users\\PC\\Desktop\\mcp-kubernetes-troubleshooting\\mcp-kubernetes-server.exe",
      "env": {
        "KUBECONFIG": "C:\\Users\\PC\\.kube\\config"
      }
    }
  }
}
```

### Claude Desktop

Add to Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`  
**Windows**: `%APPDATA%\\Claude\\claude_desktop_config.json`  
**Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "kubernetes-troubleshooting": {
      "command": "/path/to/mcp-kubernetes-server",
      "env": {
        "KUBECONFIG": "/path/to/kubeconfig"
      }
    }
  }
}
```

## Available Tools (30 Total)

### Pod Tools (3 tools)

#### 1. `get_pods` - List Pods
List pods in a namespace with their status, ready state, and restart counts.

**Input:**
```json
{
  "namespace": "default"
}
```

**Output:**
```
Pods in namespace 'default':

| Name | Status | Ready | Restarts | Age |
|------|--------|-------|----------|-----|
| my-pod | Running | 1/1 | 0 | 2h |
```

#### 2. `get_pod_details` - Get Pod Details
Get detailed information about a specific pod including events, conditions, and container status.

**Input:**
```json
{
  "name": "my-pod",
  "namespace": "default"
}
```

#### 3. `get_pod_logs` - Get Pod Logs
Get logs from a pod container with configurable tailing.

**Input:**
```json
{
  "name": "my-pod",
  "namespace": "default",
  "container": "main-container",
  "tail_lines": 100
}
```

### Deployment Tools (2 tools)

#### 4. `get_deployments` - List Deployments
List deployments in a namespace with their status and replica counts.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 5. `get_deployment_details` - Get Deployment Details
Get detailed information about a deployment including rollout status and conditions.

**Input:**
```json
{
  "name": "my-deployment",
  "namespace": "default"
}
```

### Service Tools (4 tools)

#### 6. `get_services` - List Services
List services in a namespace with their type, cluster IP, and ports.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 7. `get_service_details` - Get Service Details
Get detailed information about a service including endpoints and selector.

**Input:**
```json
{
  "name": "my-service",
  "namespace": "default"
}
```

#### 8. `get_ingresses` - List Ingresses
List ingresses in a namespace with their hosts and status.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 9. `get_ingress_details` - Get Ingress Details
Get detailed information about an ingress including rules and backend services.

**Input:**
```json
{
  "name": "my-ingress",
  "namespace": "default"
}
```

### Resource Tools (6 tools)

#### 10. `get_configmaps` - List ConfigMaps
List configmaps in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 11. `get_secrets` - List Secrets
List secrets in a namespace (metadata only, no sensitive data).

**Input:**
```json
{
  "namespace": "default"
}
```

#### 12. `get_events` - Get Events
Get events in a namespace, optionally filtered by resource type and name.

**Input:**
```json
{
  "namespace": "default",
  "resource_type": "Pod",
  "resource_name": "my-pod"
}
```

#### 13. `get_node_status` - Get Node Status
Get cluster node status and resource usage.

**Input:**
```json
{}
```

#### 14. `get_namespaces` - Get Namespaces
List all namespaces in the cluster.

**Input:**
```json
{}
```

#### 15. `describe_resource` - Describe Resource
Get detailed description of any Kubernetes resource (similar to kubectl describe).

**Input:**
```json
{
  "resource_type": "pod",
  "name": "my-pod",
  "namespace": "default"
}
```

### Volume Tools (4 tools)

#### 16. `get_persistent_volumes` - List Persistent Volumes
List persistent volumes with their status, capacity, and access modes.

**Input:**
```json
{}
```

#### 17. `get_persistent_volume_claims` - List PVCs
List persistent volume claims in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 18. `get_persistent_volume_details` - Get PV Details
Get detailed information about a specific persistent volume.

**Input:**
```json
{
  "name": "my-pv"
}
```

#### 19. `get_storage_classes` - List Storage Classes
List storage classes available in the cluster.

**Input:**
```json
{}
```

### Health Check Tools (4 tools)

#### 20. `get_pod_health_status` - Get Pod Health Status
Get health check status for all pods in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 21. `get_health_check_details` - Get Health Check Details
Get detailed health check information for a specific pod.

**Input:**
```json
{
  "name": "my-pod",
  "namespace": "default"
}
```

#### 22. `get_node_health_status` - Get Node Health Status
Get health status for all nodes in the cluster.

**Input:**
```json
{}
```

#### 23. `get_cluster_health_summary` - Get Cluster Health Summary
Get overall cluster health summary.

**Input:**
```json
{}
```

### Metrics Tools (5 tools)

#### 24. `get_node_resource_usage` - Get Node Resource Usage
Get CPU and memory usage for all nodes (requires metrics-server).

**Input:**
```json
{}
```

#### 25. `get_pod_resource_usage` - Get Pod Resource Usage
Get CPU and memory usage for all pods in a namespace (requires metrics-server).

**Input:**
```json
{
  "namespace": "default"
}
```

#### 26. `get_pod_resource_details` - Get Pod Resource Details
Get detailed resource usage for a specific pod (requires metrics-server).

**Input:**
```json
{
  "name": "my-pod",
  "namespace": "default"
}
```

#### 27. `get_node_disk_usage` - Get Node Disk Usage
Get disk usage information for all nodes.

**Input:**
```json
{}
```

#### 28. `get_resource_quotas` - Get Resource Quotas
List resource quotas in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

### Network Tools (5 tools)

#### 29. `get_network_policies` - List Network Policies
List network policies in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 30. `get_network_policy_details` - Get Network Policy Details
Get detailed information about a specific network policy.

**Input:**
```json
{
  "name": "my-network-policy",
  "namespace": "default"
}
```

#### 31. `get_endpoints` - List Endpoints
List endpoints in a namespace.

**Input:**
```json
{
  "namespace": "default"
}
```

#### 32. `get_endpoint_details` - Get Endpoint Details
Get detailed information about a specific endpoint.

**Input:**
```json
{
  "name": "my-service",
  "namespace": "default"
}
```

#### 33. `get_network_policy_summary` - Get Network Policy Summary
Get summary of all network policies across all namespaces.

**Input:**
```json
{}
```

## Security Features

✅ **Read-Only Access**: All operations are read-only, no modifications allowed  
✅ **RBAC Compliance**: Respects Kubernetes RBAC permissions  
✅ **Namespace Isolation**: Can be configured to access specific namespaces  
✅ **No Sensitive Data**: Secrets are listed but content is not exposed  
✅ **Event Filtering**: Events can be filtered by resource type and name  
✅ **Safe Log Access**: Container logs are retrieved safely with limits  

## Troubleshooting Examples

### Example 1: Debug a Failing Pod

```json
{
  "tool": "get_pod_details",
  "input": {
    "name": "failing-pod",
    "namespace": "production"
  }
}
```

### Example 2: Check Deployment Status

```json
{
  "tool": "get_deployment_details",
  "input": {
    "name": "web-app",
    "namespace": "production"
  }
}
```

### Example 3: Get Recent Events

```json
{
  "tool": "get_events",
  "input": {
    "namespace": "production",
    "resource_type": "Pod"
  }
}
```

### Example 4: Check Node Health

```json
{
  "tool": "get_node_status",
  "input": {}
}
```

### Example 5: Get Application Logs

```json
{
  "tool": "get_pod_logs",
  "input": {
    "name": "web-app-7d4b8c9f6-abc12",
    "namespace": "production",
    "container": "web",
    "tail_lines": 200
  }
}
```

## Development

### Project Structure

```
mcp-kubernetes-troubleshooting/
├── main.go              # Server setup and tool registration
├── types.go             # Input/output type definitions
├── k8s_client.go        # Kubernetes client initialization
├── pod_tools.go         # Pod-related tools
├── deployment_tools.go  # Deployment-related tools
├── service_tools.go     # Service and Ingress tools
├── resource_tools.go    # ConfigMaps, Secrets, Events, Nodes, Namespaces
├── volume_tools.go      # Persistent Volumes, PVCs, Storage Classes
├── health_tools.go      # Health check status tools
├── metrics_tools.go     # Resource utilization metrics
├── network_tools.go     # Network policies and endpoints
├── go.mod               # Go dependencies
├── go.sum               # Dependency checksums
├── README.md            # This file
```

### Building

```bash
# Build for current platform
go build -o mcp-kubernetes-server .

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o mcp-kubernetes-server-linux .

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o mcp-kubernetes-server-macos .

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o mcp-kubernetes-server.exe .
```

### Testing

```bash
# Test with local kubeconfig
KUBECONFIG=~/.kube/config ./mcp-kubernetes-server

# Test with specific namespace
KUBECTL_NAMESPACE=production ./mcp-kubernetes-server
```

## Requirements

- Go 1.23.0 or higher
- Kubernetes cluster access
- [MCP Go SDK v1.0.0](https://github.com/modelcontextprotocol/go-sdk)
- [Kubernetes Go client v0.34.1](https://github.com/kubernetes/client-go)
- [Kubernetes Metrics API v0.34.1](https://github.com/kubernetes/metrics) (for resource usage tools)

## Dependencies

- `github.com/modelcontextprotocol/go-sdk` - MCP protocol implementation
- `k8s.io/api` - Kubernetes API types
- `k8s.io/apimachinery` - Kubernetes API machinery
- `k8s.io/client-go` - Kubernetes Go client
- `k8s.io/metrics` - Kubernetes metrics API client

## Use Cases

- **Production Debugging**: Safely inspect production clusters without risk
- **CI/CD Monitoring**: Check deployment status and health
- **Incident Response**: Quickly gather information during outages
- **Development Support**: Debug local and development environments
- **Cluster Health Monitoring**: Monitor node status and resource usage
- **Log Analysis**: Access container logs for debugging
- **Event Investigation**: Review cluster events for troubleshooting

## Future Enhancements

Potential additions:

- [ ] Custom resource definition support
- [ ] Multi-cluster support
- [ ] Resource comparison tools
- [ ] Performance metrics
- [ ] Alert integration
- [ ] Resource dependency mapping
- [ ] Backup and restore status
- [ ] Security policy inspection
- [ ] Cost analysis tools
- [ ] Automated troubleshooting suggestions

## License

MIT

## References

- [Model Context Protocol](https://modelcontextprotocol.io/)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [Kubernetes Go Client](https://github.com/kubernetes/client-go)
- [Kubernetes API Documentation](https://kubernetes.io/docs/reference/generated/kubernetes-api/)
