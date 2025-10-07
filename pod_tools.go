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

func GetPods(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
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
	output.WriteString(fmt.Sprintf("Pods in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Status | Ready | Restarts | Age |\n")
	output.WriteString("|------|--------|-------|----------|-----|\n")

	for _, pod := range pods.Items {
		status := string(pod.Status.Phase)
		ready := getReadyContainers(pod)
		restarts := getTotalRestarts(pod)
		age := getAge(pod.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %d | %s |\n",
			pod.Name, status, ready, restarts, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPodDetails(ctx context.Context, req *mcp.CallToolRequest, input PodInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Pod Details: %s/%s\n\n", namespace, input.Name))

	// Basic Info
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", pod.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", pod.Namespace))
	output.WriteString(fmt.Sprintf("Status: %s\n", pod.Status.Phase))
	output.WriteString(fmt.Sprintf("Node: %s\n", pod.Spec.NodeName))
	output.WriteString(fmt.Sprintf("Created: %s\n", pod.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(pod.CreationTimestamp.Time)))

	// Labels and Annotations
	if len(pod.Labels) > 0 {
		output.WriteString("## Labels\n")
		for key, value := range pod.Labels {
			output.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
		output.WriteString("\n")
	}

	// Container Status
	output.WriteString("## Container Status\n")
	for _, container := range pod.Status.ContainerStatuses {
		output.WriteString(fmt.Sprintf("Container: %s\n", container.Name))
		output.WriteString(fmt.Sprintf("  Image: %s\n", container.Image))
		output.WriteString(fmt.Sprintf("  Ready: %t\n", container.Ready))
		output.WriteString(fmt.Sprintf("  Restarts: %d\n", container.RestartCount))
		
		if container.State.Running != nil {
			output.WriteString(fmt.Sprintf("  State: Running (since %s)\n", container.State.Running.StartedAt.Format(time.RFC3339)))
		} else if container.State.Waiting != nil {
			output.WriteString(fmt.Sprintf("  State: Waiting - %s: %s\n", container.State.Waiting.Reason, container.State.Waiting.Message))
		} else if container.State.Terminated != nil {
			output.WriteString(fmt.Sprintf("  State: Terminated - %s (exit code: %d)\n", container.State.Terminated.Reason, container.State.Terminated.ExitCode))
		}
		output.WriteString("\n")
	}

	// Pod Conditions
	if len(pod.Status.Conditions) > 0 {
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
	}

	// Recent Events
	events, err := clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=Pod", input.Name),
	})
	if err == nil && len(events.Items) > 0 {
		output.WriteString("## Recent Events\n")
		// Show last 5 events
		eventCount := len(events.Items)
		if eventCount > 5 {
			eventCount = 5
		}
		for i := len(events.Items) - eventCount; i < len(events.Items); i++ {
			event := events.Items[i]
			output.WriteString(fmt.Sprintf("%s %s %s: %s\n",
				event.FirstTimestamp.Format("15:04:05"),
				event.Type,
				event.Reason,
				event.Message))
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPodLogs(ctx context.Context, req *mcp.CallToolRequest, input PodLogsInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	// Get pod to check container names
	pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get pod: %w", err)
	}

	if len(pod.Spec.Containers) == 0 {
		return nil, struct{}{}, fmt.Errorf("pod has no containers")
	}

	// Determine container name
	containerName := input.Container
	if containerName == "" {
		containerName = pod.Spec.Containers[0].Name
	}

	// Validate container exists
	containerExists := false
	for _, container := range pod.Spec.Containers {
		if container.Name == containerName {
			containerExists = true
			break
		}
	}
	if !containerExists {
		return nil, struct{}{}, fmt.Errorf("container '%s' not found in pod", containerName)
	}

	// Set default tail lines
	tailLines := int64(input.TailLines)
	if tailLines <= 0 {
		tailLines = 100
	}

	// Get logs
	logs, err := clientset.CoreV1().Pods(namespace).GetLogs(input.Name, &corev1.PodLogOptions{
		Container: containerName,
		TailLines: &tailLines,
	}).Stream(ctx)
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get logs: %w", err)
	}
	defer logs.Close()

	// Read logs
	var logOutput strings.Builder
	buf := make([]byte, 1024)
	for {
		n, err := logs.Read(buf)
		if n > 0 {
			logOutput.Write(buf[:n])
		}
		if err != nil {
			break
		}
	}

	text := fmt.Sprintf("Logs for pod %s/%s, container %s (last %d lines):\n\n%s",
		namespace, input.Name, containerName, tailLines, logOutput.String())

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}, struct{}{}, nil
}

// Helper functions
func getReadyContainers(pod corev1.Pod) string {
	ready := 0
	total := len(pod.Spec.Containers)
	
	for _, container := range pod.Status.ContainerStatuses {
		if container.Ready {
			ready++
		}
	}
	
	return fmt.Sprintf("%d/%d", ready, total)
}

func getTotalRestarts(pod corev1.Pod) int32 {
	var total int32
	for _, container := range pod.Status.ContainerStatuses {
		total += container.RestartCount
	}
	return total
}

func getAge(creationTime time.Time) string {
	duration := time.Since(creationTime)
	
	if duration < time.Minute {
		return fmt.Sprintf("%ds", int(duration.Seconds()))
	} else if duration < time.Hour {
		return fmt.Sprintf("%dm", int(duration.Minutes()))
	} else if duration < 24*time.Hour {
		return fmt.Sprintf("%dh", int(duration.Hours()))
	} else {
		return fmt.Sprintf("%dd", int(duration.Hours()/24))
	}
}
