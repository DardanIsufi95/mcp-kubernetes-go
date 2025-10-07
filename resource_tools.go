package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

var dynamicClient dynamic.Interface

func init() {
	// This will be called after k8s_client.go initializes the rest config
}

func initDynamicClient() error {
	if kubeConfig == nil {
		return fmt.Errorf("kubernetes config not initialized")
	}
	
	var err error
	dynamicClient, err = dynamic.NewForConfig(kubeConfig)
	if err != nil {
		return fmt.Errorf("failed to create dynamic client: %w", err)
	}
	return nil
}

func GetConfigMaps(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	configMaps, err := clientset.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list configmaps: %w", err)
	}

	if len(configMaps.Items) == 0 {
		text := fmt.Sprintf("No configmaps found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("ConfigMaps in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Data | Age |\n")
	output.WriteString("|------|------|-----|\n")

	for _, cm := range configMaps.Items {
		dataCount := len(cm.Data)
		age := getAge(cm.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %d | %s |\n", cm.Name, dataCount, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetSecrets(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	secrets, err := clientset.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list secrets: %w", err)
	}

	if len(secrets.Items) == 0 {
		text := fmt.Sprintf("No secrets found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Secrets in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Type | Data | Age |\n")
	output.WriteString("|------|------|------|-----|\n")

	for _, secret := range secrets.Items {
		secretType := string(secret.Type)
		dataCount := len(secret.Data)
		age := getAge(secret.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %d | %s |\n", secret.Name, secretType, dataCount, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetEvents(ctx context.Context, req *mcp.CallToolRequest, input EventsInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	// Build field selector
	fieldSelector := ""
	if input.ResourceType != "" && input.ResourceName != "" {
		fieldSelector = fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=%s", input.ResourceName, input.ResourceType)
	} else if input.ResourceType != "" {
		fieldSelector = fmt.Sprintf("involvedObject.kind=%s", input.ResourceType)
	}

	events, err := clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fieldSelector,
	})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list events: %w", err)
	}

	if len(events.Items) == 0 {
		text := fmt.Sprintf("No events found in namespace '%s'", namespace)
		if input.ResourceType != "" {
			text += fmt.Sprintf(" for resource type '%s'", input.ResourceType)
		}
		if input.ResourceName != "" {
			text += fmt.Sprintf(" named '%s'", input.ResourceName)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Events in namespace '%s':\n\n", namespace))
	output.WriteString("| Type | Reason | Object | Message | First Seen | Last Seen | Count | Source |\n")
	output.WriteString("|------|--------|--------|---------|------------|-----------|-------|--------|\n")

	// Sort events by last timestamp (most recent first)
	eventList := events.Items
	for i := 0; i < len(eventList)-1; i++ {
		for j := i + 1; j < len(eventList); j++ {
			if eventList[i].LastTimestamp.Time.Before(eventList[j].LastTimestamp.Time) {
				eventList[i], eventList[j] = eventList[j], eventList[i]
			}
		}
	}

	for _, event := range eventList {
		objectName := fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name)
		message := event.Message
		if len(message) > 100 {
			message = message[:97] + "..."
		}

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %d | %s |\n",
			event.Type,
			event.Reason,
			objectName,
			message,
			event.FirstTimestamp.Format("15:04:05"),
			event.LastTimestamp.Format("15:04:05"),
			event.Count,
			event.Source.Component))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNodeStatus(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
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
	output.WriteString("Cluster Nodes:\n\n")
	output.WriteString("| Name | Status | Roles | Age | Version | Internal-IP | External-IP | OS Image | Kernel | Container |\n")
	output.WriteString("|------|--------|-------|-----|---------|-------------|-------------|----------|--------|-----------|\n")

	for _, node := range nodes.Items {
		status := getNodeStatus(node)
		roles := getNodeRoles(node)
		age := getAge(node.CreationTimestamp.Time)
		version := node.Status.NodeInfo.KubeletVersion
		internalIP := getNodeInternalIP(node)
		externalIP := getNodeExternalIP(node)
		osImage := node.Status.NodeInfo.OSImage
		kernel := node.Status.NodeInfo.KernelVersion
		container := node.Status.NodeInfo.ContainerRuntimeVersion

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			node.Name, status, roles, age, version, internalIP, externalIP, osImage, kernel, container))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNamespaces(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list namespaces: %w", err)
	}

	if len(namespaces.Items) == 0 {
		text := "No namespaces found in cluster"
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString("Namespaces:\n\n")
	output.WriteString("| Name | Status | Age |\n")
	output.WriteString("|------|--------|-----|\n")

	for _, ns := range namespaces.Items {
		status := string(ns.Status.Phase)
		age := getAge(ns.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s |\n", ns.Name, status, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func DescribeResource(ctx context.Context, req *mcp.CallToolRequest, input DescribeResourceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	// Initialize dynamic client if not already done
	if dynamicClient == nil {
		if err := initDynamicClient(); err != nil {
			return nil, struct{}{}, fmt.Errorf("failed to initialize dynamic client: %w", err)
		}
	}

	// Map resource types to their GVRs
	gvrMap := map[string]schema.GroupVersionResource{
		"pod":        {Group: "", Version: "v1", Resource: "pods"},
		"deployment": {Group: "apps", Version: "v1", Resource: "deployments"},
		"service":    {Group: "", Version: "v1", Resource: "services"},
		"ingress":    {Group: "networking.k8s.io", Version: "v1", Resource: "ingresses"},
		"configmap":  {Group: "", Version: "v1", Resource: "configmaps"},
		"secret":     {Group: "", Version: "v1", Resource: "secrets"},
		"namespace":  {Group: "", Version: "v1", Resource: "namespaces"},
		"node":       {Group: "", Version: "v1", Resource: "nodes"},
	}

	resourceType := strings.ToLower(input.ResourceType)
	gvr, exists := gvrMap[resourceType]
	if !exists {
		return nil, struct{}{}, fmt.Errorf("unsupported resource type: %s", input.ResourceType)
	}

	// Get the resource
	var resource interface{}
	var err error

	if resourceType == "namespace" || resourceType == "node" {
		// These are cluster-scoped resources
		resource, err = dynamicClient.Resource(gvr).Get(ctx, input.Name, metav1.GetOptions{})
	} else {
		// These are namespace-scoped resources
		resource, err = dynamicClient.Resource(gvr).Namespace(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	}

	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get resource: %w", err)
	}

	// Convert to YAML for display
	yamlData, err := convertToYAML(resource)
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to convert resource to YAML: %w", err)
	}

	text := fmt.Sprintf("Resource Details: %s/%s\n\n%s", resourceType, input.Name, yamlData)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}, struct{}{}, nil
}

// Helper functions
func getNodeStatus(node corev1.Node) string {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status == corev1.ConditionTrue {
				return "Ready"
			}
			return "NotReady"
		}
	}
	return "Unknown"
}

func getNodeRoles(node corev1.Node) string {
	var roles []string
	for label := range node.Labels {
		if strings.HasPrefix(label, "node-role.kubernetes.io/") {
			role := strings.TrimPrefix(label, "node-role.kubernetes.io/")
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		return "worker"
	}
	return strings.Join(roles, ",")
}

func getNodeInternalIP(node corev1.Node) string {
	for _, address := range node.Status.Addresses {
		if address.Type == corev1.NodeInternalIP {
			return address.Address
		}
	}
	return "<none>"
}

func getNodeExternalIP(node corev1.Node) string {
	for _, address := range node.Status.Addresses {
		if address.Type == corev1.NodeExternalIP {
			return address.Address
		}
	}
	return "<none>"
}

func convertToYAML(resource interface{}) (string, error) {
	// This is a simplified implementation
	// In a real implementation, you'd use a proper YAML marshaler
	return fmt.Sprintf("%+v", resource), nil
}
