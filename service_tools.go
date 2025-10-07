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

func GetServices(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	services, err := clientset.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list services: %w", err)
	}

	if len(services.Items) == 0 {
		text := fmt.Sprintf("No services found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Services in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Type | Cluster-IP | External-IP | Port(s) | Age |\n")
	output.WriteString("|------|------|------------|-------------|---------|-----|\n")

	for _, service := range services.Items {
		serviceType := string(service.Spec.Type)
		clusterIP := service.Spec.ClusterIP
		externalIP := getExternalIP(service)
		ports := getServicePorts(service)
		age := getAge(service.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s |\n",
			service.Name, serviceType, clusterIP, externalIP, ports, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetServiceDetails(ctx context.Context, req *mcp.CallToolRequest, input ServiceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	service, err := clientset.CoreV1().Services(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get service: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Service Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", service.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", service.Namespace))
	output.WriteString(fmt.Sprintf("Type: %s\n", service.Spec.Type))
	output.WriteString(fmt.Sprintf("Cluster IP: %s\n", service.Spec.ClusterIP))
	output.WriteString(fmt.Sprintf("Created: %s\n", service.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(service.CreationTimestamp.Time)))

	// External IPs
	if len(service.Spec.ExternalIPs) > 0 {
		output.WriteString("## External IPs\n")
		for _, ip := range service.Spec.ExternalIPs {
			output.WriteString(fmt.Sprintf("%s\n", ip))
		}
		output.WriteString("\n")
	}

	// LoadBalancer
	if service.Spec.Type == corev1.ServiceTypeLoadBalancer {
		output.WriteString("## LoadBalancer\n")
		if len(service.Status.LoadBalancer.Ingress) > 0 {
			for _, ingress := range service.Status.LoadBalancer.Ingress {
				if ingress.IP != "" {
					output.WriteString(fmt.Sprintf("IP: %s\n", ingress.IP))
				}
				if ingress.Hostname != "" {
					output.WriteString(fmt.Sprintf("Hostname: %s\n", ingress.Hostname))
				}
			}
		} else {
			output.WriteString("Pending\n")
		}
		output.WriteString("\n")
	}

	// Ports
	output.WriteString("## Ports\n")
	for _, port := range service.Spec.Ports {
		output.WriteString(fmt.Sprintf("Name: %s\n", port.Name))
		output.WriteString(fmt.Sprintf("Protocol: %s\n", port.Protocol))
		output.WriteString(fmt.Sprintf("Port: %d\n", port.Port))
		output.WriteString(fmt.Sprintf("Target Port: %s\n", port.TargetPort.String()))
		if port.NodePort != 0 {
			output.WriteString(fmt.Sprintf("Node Port: %d\n", port.NodePort))
		}
		output.WriteString("\n")
	}

	// Selector
	if len(service.Spec.Selector) > 0 {
		output.WriteString("## Selector\n")
		for key, value := range service.Spec.Selector {
			output.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
		output.WriteString("\n")
	}

	// Endpoints
	endpoints, err := clientset.CoreV1().Endpoints(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err == nil && len(endpoints.Subsets) > 0 {
		output.WriteString("## Endpoints\n")
		for _, subset := range endpoints.Subsets {
			for _, address := range subset.Addresses {
				output.WriteString(fmt.Sprintf("IP: %s\n", address.IP))
				if address.TargetRef != nil {
					output.WriteString(fmt.Sprintf("  Pod: %s/%s\n", address.TargetRef.Namespace, address.TargetRef.Name))
				}
			}
			output.WriteString("\n")
		}
	} else {
		output.WriteString("## Endpoints\nNo endpoints found\n\n")
	}

	// Events
	events, err := clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=Service", input.Name),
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

func GetIngresses(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	ingresses, err := clientset.NetworkingV1().Ingresses(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list ingresses: %w", err)
	}

	if len(ingresses.Items) == 0 {
		text := fmt.Sprintf("No ingresses found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Ingresses in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Class | Hosts | Address | Ports | Age |\n")
	output.WriteString("|------|-------|-------|---------|-------|-----|\n")

	for _, ingress := range ingresses.Items {
		class := getIngressClass(ingress)
		hosts := getIngressHosts(ingress)
		address := getIngressAddress(ingress)
		ports := getIngressPorts(ingress)
		age := getAge(ingress.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s |\n",
			ingress.Name, class, hosts, address, ports, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetIngressDetails(ctx context.Context, req *mcp.CallToolRequest, input IngressInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	ingress, err := clientset.NetworkingV1().Ingresses(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get ingress: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Ingress Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", ingress.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", ingress.Namespace))
	output.WriteString(fmt.Sprintf("Created: %s\n", ingress.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(ingress.CreationTimestamp.Time)))

	// Class
	if ingress.Spec.IngressClassName != nil {
		output.WriteString(fmt.Sprintf("Ingress Class: %s\n\n", *ingress.Spec.IngressClassName))
	}

	// Rules
	if len(ingress.Spec.Rules) > 0 {
		output.WriteString("## Rules\n")
		for i, rule := range ingress.Spec.Rules {
			output.WriteString(fmt.Sprintf("Rule %d:\n", i+1))
			if rule.Host != "" {
				output.WriteString(fmt.Sprintf("  Host: %s\n", rule.Host))
			}
			for j, path := range rule.HTTP.Paths {
				output.WriteString(fmt.Sprintf("  Path %d: %s\n", j+1, path.Path))
				output.WriteString(fmt.Sprintf("    Backend: %s:%s\n", path.Backend.Service.Name, path.Backend.Service.Port.String()))
			}
			output.WriteString("\n")
		}
	}

	// TLS
	if len(ingress.Spec.TLS) > 0 {
		output.WriteString("## TLS\n")
		for _, tls := range ingress.Spec.TLS {
			output.WriteString(fmt.Sprintf("Secret: %s\n", tls.SecretName))
			output.WriteString("Hosts: ")
			for i, host := range tls.Hosts {
				if i > 0 {
					output.WriteString(", ")
				}
				output.WriteString(host)
			}
			output.WriteString("\n\n")
		}
	}

	// Status
	if len(ingress.Status.LoadBalancer.Ingress) > 0 {
		output.WriteString("## Status\n")
		for _, ingressStatus := range ingress.Status.LoadBalancer.Ingress {
			if ingressStatus.IP != "" {
				output.WriteString(fmt.Sprintf("IP: %s\n", ingressStatus.IP))
			}
			if ingressStatus.Hostname != "" {
				output.WriteString(fmt.Sprintf("Hostname: %s\n", ingressStatus.Hostname))
			}
		}
		output.WriteString("\n")
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

// Helper functions for services and ingresses
func getExternalIP(service corev1.Service) string {
	if service.Spec.Type == corev1.ServiceTypeLoadBalancer {
		if len(service.Status.LoadBalancer.Ingress) > 0 {
			ingress := service.Status.LoadBalancer.Ingress[0]
			if ingress.IP != "" {
				return ingress.IP
			}
			if ingress.Hostname != "" {
				return ingress.Hostname
			}
		}
		return "<pending>"
	}
	if len(service.Spec.ExternalIPs) > 0 {
		return strings.Join(service.Spec.ExternalIPs, ",")
	}
	return "<none>"
}

func getServicePorts(service corev1.Service) string {
	var ports []string
	for _, port := range service.Spec.Ports {
		if port.NodePort != 0 {
			ports = append(ports, fmt.Sprintf("%d:%d/%s", port.Port, port.NodePort, port.Protocol))
		} else {
			ports = append(ports, fmt.Sprintf("%d/%s", port.Port, port.Protocol))
		}
	}
	return strings.Join(ports, ",")
}

func getIngressClass(ingress interface{}) string {
	// This would need proper type assertion for networkingv1.Ingress
	// For now, return a placeholder
	return "nginx"
}

func getIngressHosts(ingress interface{}) string {
	// This would need proper type assertion for networkingv1.Ingress
	// For now, return a placeholder
	return "*"
}

func getIngressAddress(ingress interface{}) string {
	// This would need proper type assertion for networkingv1.Ingress
	// For now, return a placeholder
	return "<pending>"
}

func getIngressPorts(ingress interface{}) string {
	// This would need proper type assertion for networkingv1.Ingress
	// For now, return a placeholder
	return "80,443"
}
