package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func GetPodHealthStatus(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	pods, err := clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list pods: %w", err)
	}

	if len(pods.Items) == 0 {
		text := fmt.Sprintf("No pods found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Pod Health Status in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Status | Ready | Restarts | Liveness | Readiness | Startup | Age |\n")
	output.WriteString("|------|--------|-------|----------|----------|-----------|---------|-----|\n")

	for _, pod := range pods.Items {
		status := string(pod.Status.Phase)
		ready := getReadyContainers(pod)
		restarts := getTotalRestarts(pod)
		liveness := getHealthCheckStatus(pod, "liveness")
		readiness := getHealthCheckStatus(pod, "readiness")
		startup := getHealthCheckStatus(pod, "startup")
		age := getAge(pod.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %d | %s | %s | %s | %s |\n",
			pod.Name, status, ready, restarts, liveness, readiness, startup, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetHealthCheckDetails(ctx context.Context, req *mcp.CallToolRequest, input PodInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Health Check Details for Pod: %s/%s\n\n", namespace, input.Name))

	// Container Health Checks
	output.WriteString("## Container Health Checks\n")
	for _, container := range pod.Spec.Containers {
		output.WriteString(fmt.Sprintf("Container: %s\n", container.Name))
		
		// Liveness Probe
		if container.LivenessProbe != nil {
			output.WriteString("  Liveness Probe:\n")
			output.WriteString(fmt.Sprintf("    Type: %s\n", getProbeType(container.LivenessProbe)))
			output.WriteString(fmt.Sprintf("    Initial Delay: %ds\n", container.LivenessProbe.InitialDelaySeconds))
			output.WriteString(fmt.Sprintf("    Period: %ds\n", container.LivenessProbe.PeriodSeconds))
			output.WriteString(fmt.Sprintf("    Timeout: %ds\n", container.LivenessProbe.TimeoutSeconds))
			output.WriteString(fmt.Sprintf("    Success Threshold: %d\n", container.LivenessProbe.SuccessThreshold))
			output.WriteString(fmt.Sprintf("    Failure Threshold: %d\n", container.LivenessProbe.FailureThreshold))
		} else {
			output.WriteString("  Liveness Probe: None\n")
		}

		// Readiness Probe
		if container.ReadinessProbe != nil {
			output.WriteString("  Readiness Probe:\n")
			output.WriteString(fmt.Sprintf("    Type: %s\n", getProbeType(container.ReadinessProbe)))
			output.WriteString(fmt.Sprintf("    Initial Delay: %ds\n", container.ReadinessProbe.InitialDelaySeconds))
			output.WriteString(fmt.Sprintf("    Period: %ds\n", container.ReadinessProbe.PeriodSeconds))
			output.WriteString(fmt.Sprintf("    Timeout: %ds\n", container.ReadinessProbe.TimeoutSeconds))
			output.WriteString(fmt.Sprintf("    Success Threshold: %d\n", container.ReadinessProbe.SuccessThreshold))
			output.WriteString(fmt.Sprintf("    Failure Threshold: %d\n", container.ReadinessProbe.FailureThreshold))
		} else {
			output.WriteString("  Readiness Probe: None\n")
		}

		// Startup Probe
		if container.StartupProbe != nil {
			output.WriteString("  Startup Probe:\n")
			output.WriteString(fmt.Sprintf("    Type: %s\n", getProbeType(container.StartupProbe)))
			output.WriteString(fmt.Sprintf("    Initial Delay: %ds\n", container.StartupProbe.InitialDelaySeconds))
			output.WriteString(fmt.Sprintf("    Period: %ds\n", container.StartupProbe.PeriodSeconds))
			output.WriteString(fmt.Sprintf("    Timeout: %ds\n", container.StartupProbe.TimeoutSeconds))
			output.WriteString(fmt.Sprintf("    Success Threshold: %d\n", container.StartupProbe.SuccessThreshold))
			output.WriteString(fmt.Sprintf("    Failure Threshold: %d\n", container.StartupProbe.FailureThreshold))
		} else {
			output.WriteString("  Startup Probe: None\n")
		}
		output.WriteString("\n")
	}

	// Container Status
	output.WriteString("## Container Status\n")
	for _, containerStatus := range pod.Status.ContainerStatuses {
		output.WriteString(fmt.Sprintf("Container: %s\n", containerStatus.Name))
		output.WriteString(fmt.Sprintf("  Ready: %t\n", containerStatus.Ready))
		output.WriteString(fmt.Sprintf("  Restart Count: %d\n", containerStatus.RestartCount))
		
		if containerStatus.State.Running != nil {
			output.WriteString(fmt.Sprintf("  State: Running (since %s)\n", containerStatus.State.Running.StartedAt.Format(time.RFC3339)))
		} else if containerStatus.State.Waiting != nil {
			output.WriteString(fmt.Sprintf("  State: Waiting - %s: %s\n", containerStatus.State.Waiting.Reason, containerStatus.State.Waiting.Message))
		} else if containerStatus.State.Terminated != nil {
			output.WriteString(fmt.Sprintf("  State: Terminated - %s (exit code: %d)\n", containerStatus.State.Terminated.Reason, containerStatus.State.Terminated.ExitCode))
		}

		// Last State
		if containerStatus.LastTerminationState.Terminated != nil {
			output.WriteString(fmt.Sprintf("  Last Termination: %s (exit code: %d)\n", 
				containerStatus.LastTerminationState.Terminated.Reason, 
				containerStatus.LastTerminationState.Terminated.ExitCode))
		}
		output.WriteString("\n")
	}

	// Pod Conditions
	output.WriteString("## Pod Conditions\n")
	for _, condition := range pod.Status.Conditions {
		output.WriteString(fmt.Sprintf("%s: %s\n", condition.Type, condition.Status))
		if condition.Reason != "" {
			output.WriteString(fmt.Sprintf("  Reason: %s\n", condition.Reason))
		}
		if condition.Message != "" {
			output.WriteString(fmt.Sprintf("  Message: %s\n", condition.Message))
		}
		output.WriteString(fmt.Sprintf("  Last Transition: %s\n", condition.LastTransitionTime.Format(time.RFC3339)))
		output.WriteString("\n")
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNodeHealthStatus(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list nodes: %w", err)
	}

	if len(nodes.Items) == 0 {
		text := "No nodes found in cluster"
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString("Node Health Status:\n\n")
	output.WriteString("| Name | Status | Ready | Memory Pressure | Disk Pressure | PID Pressure | Network Unavailable | Age |\n")
	output.WriteString("|------|--------|-------|-----------------|---------------|--------------|---------------------|-----|\n")

	for _, node := range nodes.Items {
		status := getNodeStatus(node)
		ready := getNodeReadyStatus(node)
		memoryPressure := getNodeConditionStatus(node, corev1.NodeMemoryPressure)
		diskPressure := getNodeConditionStatus(node, corev1.NodeDiskPressure)
		pidPressure := getNodeConditionStatus(node, corev1.NodePIDPressure)
		networkUnavailable := getNodeConditionStatus(node, corev1.NodeNetworkUnavailable)
		age := getAge(node.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s |\n",
			node.Name, status, ready, memoryPressure, diskPressure, pidPressure, networkUnavailable, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetClusterHealthSummary(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	var output strings.Builder
	output.WriteString("Cluster Health Summary:\n\n")

	// Get cluster info
	clusterInfo, err := getClusterInfo()
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get cluster info: %w", err)
	}
	output.WriteString(fmt.Sprintf("%s\n\n", clusterInfo))

	// Node Health Summary
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err == nil {
		readyNodes := 0
		notReadyNodes := 0
		for _, node := range nodes.Items {
			if getNodeStatus(node) == "Ready" {
				readyNodes++
			} else {
				notReadyNodes++
			}
		}
		output.WriteString(fmt.Sprintf("Nodes: %d Ready, %d Not Ready\n", readyNodes, notReadyNodes))
	}

	// Pod Health Summary
	allPods, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err == nil {
		runningPods := 0
		pendingPods := 0
		failedPods := 0
		for _, pod := range allPods.Items {
			switch pod.Status.Phase {
			case corev1.PodRunning:
				runningPods++
			case corev1.PodPending:
				pendingPods++
			case corev1.PodFailed:
				failedPods++
			}
		}
		output.WriteString(fmt.Sprintf("Pods: %d Running, %d Pending, %d Failed\n", runningPods, pendingPods, failedPods))
	}

	// Recent Critical Events
	events, err := clientset.CoreV1().Events("").List(ctx, metav1.ListOptions{
		Limit: 10,
	})
	if err == nil && len(events.Items) > 0 {
		output.WriteString("\nRecent Critical Events:\n")
		for _, event := range events.Items {
			if event.Type == "Warning" {
				output.WriteString(fmt.Sprintf("- %s %s: %s\n", event.Reason, event.InvolvedObject.Kind, event.Message))
			}
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

// Helper functions for health checks
func getHealthCheckStatus(pod corev1.Pod, probeType string) string {
	for _, container := range pod.Spec.Containers {
		switch probeType {
		case "liveness":
			if container.LivenessProbe != nil {
				return "Configured"
			}
		case "readiness":
			if container.ReadinessProbe != nil {
				return "Configured"
			}
		case "startup":
			if container.StartupProbe != nil {
				return "Configured"
			}
		}
	}
	return "None"
}

func getProbeType(probe *corev1.Probe) string {
	if probe.HTTPGet != nil {
		return "HTTP"
	} else if probe.TCPSocket != nil {
		return "TCP"
	} else if probe.Exec != nil {
		return "Exec"
	}
	return "Unknown"
}

func getNodeReadyStatus(node corev1.Node) string {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status == corev1.ConditionTrue {
				return "True"
			}
			return "False"
		}
	}
	return "Unknown"
}

func getNodeConditionStatus(node corev1.Node, conditionType corev1.NodeConditionType) string {
	for _, condition := range node.Status.Conditions {
		if condition.Type == conditionType {
			if condition.Status == corev1.ConditionTrue {
				return "True"
			}
			return "False"
		}
	}
	return "Unknown"
}
