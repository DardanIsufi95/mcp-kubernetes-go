package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func GetDeployments(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	deployments, err := clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list deployments: %w", err)
	}

	if len(deployments.Items) == 0 {
		text := fmt.Sprintf("No deployments found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Deployments in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Ready | Up-to-date | Available | Age |\n")
	output.WriteString("|------|-------|------------|-----------|-----|\n")

	for _, deployment := range deployments.Items {
		ready := fmt.Sprintf("%d/%d", deployment.Status.ReadyReplicas, *deployment.Spec.Replicas)
		upToDate := deployment.Status.UpdatedReplicas
		available := deployment.Status.AvailableReplicas
		age := getAge(deployment.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %d | %d | %s |\n",
			deployment.Name, ready, upToDate, available, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetDeploymentDetails(ctx context.Context, req *mcp.CallToolRequest, input DeploymentInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get deployment: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Deployment Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", deployment.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", deployment.Namespace))
	output.WriteString(fmt.Sprintf("Created: %s\n", deployment.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(deployment.CreationTimestamp.Time)))

	// Replica Status
	output.WriteString("## Replica Status\n")
	output.WriteString(fmt.Sprintf("Desired: %d\n", *deployment.Spec.Replicas))
	output.WriteString(fmt.Sprintf("Current: %d\n", deployment.Status.Replicas))
	output.WriteString(fmt.Sprintf("Ready: %d\n", deployment.Status.ReadyReplicas))
	output.WriteString(fmt.Sprintf("Available: %d\n", deployment.Status.AvailableReplicas))
	output.WriteString(fmt.Sprintf("Updated: %d\n", deployment.Status.UpdatedReplicas))
	output.WriteString("\n")

	// Strategy
	output.WriteString("## Deployment Strategy\n")
	output.WriteString(fmt.Sprintf("Type: %s\n", deployment.Spec.Strategy.Type))
	if deployment.Spec.Strategy.RollingUpdate != nil {
		output.WriteString(fmt.Sprintf("Max Unavailable: %s\n", deployment.Spec.Strategy.RollingUpdate.MaxUnavailable.String()))
		output.WriteString(fmt.Sprintf("Max Surge: %s\n", deployment.Spec.Strategy.RollingUpdate.MaxSurge.String()))
	}
	output.WriteString("\n")

	// Selector
	output.WriteString("## Pod Selector\n")
	for key, value := range deployment.Spec.Selector.MatchLabels {
		output.WriteString(fmt.Sprintf("%s: %s\n", key, value))
	}
	output.WriteString("\n")

	// Template
	output.WriteString("## Pod Template\n")
	output.WriteString(fmt.Sprintf("Image: %s\n", deployment.Spec.Template.Spec.Containers[0].Image))
	output.WriteString(fmt.Sprintf("Ports: "))
	if len(deployment.Spec.Template.Spec.Containers[0].Ports) > 0 {
		for i, port := range deployment.Spec.Template.Spec.Containers[0].Ports {
			if i > 0 {
				output.WriteString(", ")
			}
			output.WriteString(fmt.Sprintf("%d/%s", port.ContainerPort, port.Protocol))
		}
	} else {
		output.WriteString("None")
	}
	output.WriteString("\n\n")

	// Conditions
	if len(deployment.Status.Conditions) > 0 {
		output.WriteString("## Conditions\n")
		for _, condition := range deployment.Status.Conditions {
			output.WriteString(fmt.Sprintf("%s: %s\n", condition.Type, condition.Status))
			if condition.Reason != "" {
				output.WriteString(fmt.Sprintf("  Reason: %s\n", condition.Reason))
			}
			if condition.Message != "" {
				output.WriteString(fmt.Sprintf("  Message: %s\n", condition.Message))
			}
			output.WriteString(fmt.Sprintf("  Last Update: %s\n", condition.LastUpdateTime.Format(time.RFC3339)))
			output.WriteString("\n")
		}
	}

	// Events
	events, err := clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=Deployment", input.Name),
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
