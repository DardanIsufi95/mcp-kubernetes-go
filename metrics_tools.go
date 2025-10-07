package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
	"k8s.io/metrics/pkg/client/clientset/versioned"
)

var metricsClient *versioned.Clientset

func initMetricsClient() error {
	if kubeConfig == nil {
		return fmt.Errorf("kubernetes config not initialized")
	}
	
	var err error
	metricsClient, err = versioned.NewForConfig(kubeConfig)
	if err != nil {
		return fmt.Errorf("failed to create metrics client: %w", err)
	}
	return nil
}

func GetNodeResourceUsage(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	// Initialize metrics client if not already done
	if metricsClient == nil {
		if err := initMetricsClient(); err != nil {
			return nil, struct{}{}, fmt.Errorf("metrics API not available: %w", err)
		}
	}

	// Get node metrics
	nodeMetrics, err := metricsClient.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get node metrics: %w", err)
	}

	// Get node information
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list nodes: %w", err)
	}

	if len(nodeMetrics.Items) == 0 {
		text := "No node metrics available (metrics-server may not be installed)"
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString("Node Resource Usage:\n\n")
	output.WriteString("| Name | CPU Usage | CPU Capacity | CPU % | Memory Usage | Memory Capacity | Memory % | Age |\n")
	output.WriteString("|------|-----------|--------------|-------|--------------|-----------------|----------|-----|\n")

	// Create a map of node metrics for quick lookup
	metricsMap := make(map[string]*metricsv1beta1.NodeMetrics)
	for i := range nodeMetrics.Items {
		metricsMap[nodeMetrics.Items[i].Name] = &nodeMetrics.Items[i]
	}

	for _, node := range nodes.Items {
		nodeMetric, exists := metricsMap[node.Name]
		if !exists {
			continue
		}

		// Get CPU usage
		cpuUsage := nodeMetric.Usage.Cpu().MilliValue()
		cpuCapacity := node.Status.Capacity.Cpu().MilliValue()
		cpuPercent := float64(cpuUsage) / float64(cpuCapacity) * 100

		// Get Memory usage
		memoryUsage := nodeMetric.Usage.Memory().Value()
		memoryCapacity := node.Status.Capacity.Memory().Value()
		memoryPercent := float64(memoryUsage) / float64(memoryCapacity) * 100

		age := getAge(node.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %dm | %dm | %.1f%% | %s | %s | %.1f%% | %s |\n",
			node.Name,
			cpuUsage,
			cpuCapacity,
			cpuPercent,
			formatBytes(memoryUsage),
			formatBytes(memoryCapacity),
			memoryPercent,
			age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPodResourceUsage(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	// Initialize metrics client if not already done
	if metricsClient == nil {
		if err := initMetricsClient(); err != nil {
			return nil, struct{}{}, fmt.Errorf("metrics API not available: %w", err)
		}
	}

	// Get pod metrics
	podMetrics, err := metricsClient.MetricsV1beta1().PodMetricses(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod metrics: %w", err)
	}

	if len(podMetrics.Items) == 0 {
		text := fmt.Sprintf("No pod metrics available in namespace '%s' (metrics-server may not be installed)", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Pod Resource Usage in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | CPU Usage | Memory Usage | Age |\n")
	output.WriteString("|------|-----------|--------------|-----|\n")

	for _, podMetric := range podMetrics.Items {
		// Calculate total CPU and memory usage for all containers
		var totalCPU int64
		var totalMemory int64
		
		for _, container := range podMetric.Containers {
			totalCPU += container.Usage.Cpu().MilliValue()
			totalMemory += container.Usage.Memory().Value()
		}

		age := getAge(podMetric.Timestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %dm | %s | %s |\n",
			podMetric.Name,
			totalCPU,
			formatBytes(totalMemory),
			age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPodResourceDetails(ctx context.Context, req *mcp.CallToolRequest, input PodInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	// Initialize metrics client if not already done
	if metricsClient == nil {
		if err := initMetricsClient(); err != nil {
			return nil, struct{}{}, fmt.Errorf("metrics API not available: %w", err)
		}
	}

	// Get pod metrics
	podMetric, err := metricsClient.MetricsV1beta1().PodMetricses(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod metrics: %w", err)
	}

	// Get pod information
	pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Pod Resource Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", pod.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", pod.Namespace))
	output.WriteString(fmt.Sprintf("Node: %s\n", pod.Spec.NodeName))
	output.WriteString(fmt.Sprintf("Metrics Timestamp: %s\n\n", podMetric.Timestamp.Format(time.RFC3339)))

	// Container Resource Usage
	output.WriteString("## Container Resource Usage\n")
	for _, containerMetric := range podMetric.Containers {
		output.WriteString(fmt.Sprintf("Container: %s\n", containerMetric.Name))
		output.WriteString(fmt.Sprintf("  CPU Usage: %dm\n", containerMetric.Usage.Cpu().MilliValue()))
		output.WriteString(fmt.Sprintf("  Memory Usage: %s\n", formatBytes(containerMetric.Usage.Memory().Value())))
		
		// Get container resource requests and limits
		for _, container := range pod.Spec.Containers {
			if container.Name == containerMetric.Name {
				if container.Resources.Requests != nil {
					if cpu := container.Resources.Requests.Cpu(); cpu != nil {
						output.WriteString(fmt.Sprintf("  CPU Request: %dm\n", cpu.MilliValue()))
					}
					if memory := container.Resources.Requests.Memory(); memory != nil {
						output.WriteString(fmt.Sprintf("  Memory Request: %s\n", memory.String()))
					}
				}
				if container.Resources.Limits != nil {
					if cpu := container.Resources.Limits.Cpu(); cpu != nil {
						output.WriteString(fmt.Sprintf("  CPU Limit: %dm\n", cpu.MilliValue()))
					}
					if memory := container.Resources.Limits.Memory(); memory != nil {
						output.WriteString(fmt.Sprintf("  Memory Limit: %s\n", memory.String()))
					}
				}
			}
		}
		output.WriteString("\n")
	}

	// Total Resource Usage
	output.WriteString("## Total Resource Usage\n")
	var totalCPU int64
	var totalMemory int64
	for _, container := range podMetric.Containers {
		totalCPU += container.Usage.Cpu().MilliValue()
		totalMemory += container.Usage.Memory().Value()
	}
	output.WriteString(fmt.Sprintf("Total CPU Usage: %dm\n", totalCPU))
	output.WriteString(fmt.Sprintf("Total Memory Usage: %s\n", formatBytes(totalMemory)))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNodeDiskUsage(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list nodes: %w", err)
	}

	var output strings.Builder
	output.WriteString("Node Disk Usage:\n\n")
	output.WriteString("| Name | Status | Disk Pressure | Ephemeral Storage | Age |\n")
	output.WriteString("|------|--------|---------------|-------------------|-----|\n")

	for _, node := range nodes.Items {
		status := getNodeStatus(node)
		diskPressure := getNodeConditionStatus(node, corev1.NodeDiskPressure)
		ephemeralStorage := getEphemeralStorageInfo(node)
		age := getAge(node.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
			node.Name, status, diskPressure, ephemeralStorage, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetResourceQuotas(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	quotas, err := clientset.CoreV1().ResourceQuotas(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list resource quotas: %w", err)
	}

	if len(quotas.Items) == 0 {
		text := fmt.Sprintf("No resource quotas found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Resource Quotas in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | CPU Requests | CPU Limits | Memory Requests | Memory Limits | Age |\n")
	output.WriteString("|------|--------------|------------|-----------------|---------------|-----|\n")

	for _, quota := range quotas.Items {
		cpuRequests := getQuotaValue(quota, "requests.cpu")
		cpuLimits := getQuotaValue(quota, "limits.cpu")
		memoryRequests := getQuotaValue(quota, "requests.memory")
		memoryLimits := getQuotaValue(quota, "limits.memory")
		age := getAge(quota.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s |\n",
			quota.Name, cpuRequests, cpuLimits, memoryRequests, memoryLimits, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

// Helper functions for metrics
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func getEphemeralStorageInfo(node corev1.Node) string {
	// This is a simplified implementation
	// In a real implementation, you'd need to query node metrics or use a monitoring solution
	return "Unknown"
}

func getQuotaValue(quota corev1.ResourceQuota, resource string) string {
	if val, exists := quota.Status.Used[corev1.ResourceName(resource)]; exists {
		return val.String()
	}
	return "<none>"
}
