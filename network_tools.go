package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func GetNetworkPolicies(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	networkPolicies, err := clientset.NetworkingV1().NetworkPolicies(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list network policies: %w", err)
	}

	if len(networkPolicies.Items) == 0 {
		text := fmt.Sprintf("No network policies found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Network Policies in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Pod Selector | Policy Types | Age |\n")
	output.WriteString("|------|--------------|--------------|-----|\n")

	for _, np := range networkPolicies.Items {
		podSelector := getPodSelector(np.Spec.PodSelector)
		policyTypes := strings.Join(getPolicyTypes(np.Spec.PolicyTypes), ",")
		age := getAge(np.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
			np.Name, podSelector, policyTypes, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNetworkPolicyDetails(ctx context.Context, req *mcp.CallToolRequest, input struct {
	Name      string `json:"name" jsonschema_description:"Network Policy name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	networkPolicy, err := clientset.NetworkingV1().NetworkPolicies(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get network policy: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Network Policy Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", networkPolicy.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", networkPolicy.Namespace))
	output.WriteString(fmt.Sprintf("Created: %s\n", networkPolicy.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(networkPolicy.CreationTimestamp.Time)))

	// Pod Selector
	output.WriteString("## Pod Selector\n")
	if len(networkPolicy.Spec.PodSelector.MatchLabels) > 0 {
		for key, value := range networkPolicy.Spec.PodSelector.MatchLabels {
			output.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
	} else {
		output.WriteString("All pods in namespace\n")
	}
	output.WriteString("\n")

	// Policy Types
	output.WriteString("## Policy Types\n")
	for _, policyType := range networkPolicy.Spec.PolicyTypes {
		output.WriteString(fmt.Sprintf("- %s\n", policyType))
	}
	output.WriteString("\n")

	// Ingress Rules
	if len(networkPolicy.Spec.Ingress) > 0 {
		output.WriteString("## Ingress Rules\n")
		for i, rule := range networkPolicy.Spec.Ingress {
			output.WriteString(fmt.Sprintf("Rule %d:\n", i+1))
			
			// From
			if len(rule.From) > 0 {
				output.WriteString("  From:\n")
				for j, from := range rule.From {
					output.WriteString(fmt.Sprintf("    %d:\n", j+1))
					if from.PodSelector != nil && len(from.PodSelector.MatchLabels) > 0 {
						output.WriteString("      Pod Selector:\n")
						for key, value := range from.PodSelector.MatchLabels {
							output.WriteString(fmt.Sprintf("        %s: %s\n", key, value))
						}
					}
					if from.NamespaceSelector != nil && len(from.NamespaceSelector.MatchLabels) > 0 {
						output.WriteString("      Namespace Selector:\n")
						for key, value := range from.NamespaceSelector.MatchLabels {
							output.WriteString(fmt.Sprintf("        %s: %s\n", key, value))
						}
					}
					if from.IPBlock != nil {
						output.WriteString("      IP Block:\n")
						output.WriteString(fmt.Sprintf("        CIDR: %s\n", from.IPBlock.CIDR))
						if len(from.IPBlock.Except) > 0 {
							output.WriteString("        Except:\n")
							for _, except := range from.IPBlock.Except {
								output.WriteString(fmt.Sprintf("          - %s\n", except))
							}
						}
					}
				}
			}

			// Ports
			if len(rule.Ports) > 0 {
				output.WriteString("  Ports:\n")
				for _, port := range rule.Ports {
					protocol := "TCP"
					if port.Protocol != nil {
						protocol = string(*port.Protocol)
					}
					if port.Port != nil {
						output.WriteString(fmt.Sprintf("    %s/%s\n", port.Port.String(), protocol))
					} else {
						output.WriteString(fmt.Sprintf("    All ports/%s\n", protocol))
					}
				}
			}
			output.WriteString("\n")
		}
	}

	// Egress Rules
	if len(networkPolicy.Spec.Egress) > 0 {
		output.WriteString("## Egress Rules\n")
		for i, rule := range networkPolicy.Spec.Egress {
			output.WriteString(fmt.Sprintf("Rule %d:\n", i+1))
			
			// To
			if len(rule.To) > 0 {
				output.WriteString("  To:\n")
				for j, to := range rule.To {
					output.WriteString(fmt.Sprintf("    %d:\n", j+1))
					if to.PodSelector != nil && len(to.PodSelector.MatchLabels) > 0 {
						output.WriteString("      Pod Selector:\n")
						for key, value := range to.PodSelector.MatchLabels {
							output.WriteString(fmt.Sprintf("        %s: %s\n", key, value))
						}
					}
					if to.NamespaceSelector != nil && len(to.NamespaceSelector.MatchLabels) > 0 {
						output.WriteString("      Namespace Selector:\n")
						for key, value := range to.NamespaceSelector.MatchLabels {
							output.WriteString(fmt.Sprintf("        %s: %s\n", key, value))
						}
					}
					if to.IPBlock != nil {
						output.WriteString("      IP Block:\n")
						output.WriteString(fmt.Sprintf("        CIDR: %s\n", to.IPBlock.CIDR))
						if len(to.IPBlock.Except) > 0 {
							output.WriteString("        Except:\n")
							for _, except := range to.IPBlock.Except {
								output.WriteString(fmt.Sprintf("          - %s\n", except))
							}
						}
					}
				}
			}

			// Ports
			if len(rule.Ports) > 0 {
				output.WriteString("  Ports:\n")
				for _, port := range rule.Ports {
					protocol := "TCP"
					if port.Protocol != nil {
						protocol = string(*port.Protocol)
					}
					if port.Port != nil {
						output.WriteString(fmt.Sprintf("    %s/%s\n", port.Port.String(), protocol))
					} else {
						output.WriteString(fmt.Sprintf("    All ports/%s\n", protocol))
					}
				}
			}
			output.WriteString("\n")
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetEndpoints(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	endpoints, err := clientset.CoreV1().Endpoints(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list endpoints: %w", err)
	}

	if len(endpoints.Items) == 0 {
		text := fmt.Sprintf("No endpoints found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Endpoints in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Endpoints | Ports | Age |\n")
	output.WriteString("|------|-----------|-------|-----|\n")

	for _, ep := range endpoints.Items {
		endpointCount := 0
		for _, subset := range ep.Subsets {
			endpointCount += len(subset.Addresses)
		}
		
		var ports []string
		if len(ep.Subsets) > 0 && len(ep.Subsets[0].Ports) > 0 {
			for _, port := range ep.Subsets[0].Ports {
				ports = append(ports, fmt.Sprintf("%s/%s", port.Name, port.Protocol))
			}
		}
		portStr := strings.Join(ports, ",")
		if portStr == "" {
			portStr = "<none>"
		}
		
		age := getAge(ep.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %d | %s | %s |\n",
			ep.Name, endpointCount, portStr, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetEndpointDetails(ctx context.Context, req *mcp.CallToolRequest, input struct {
	Name      string `json:"name" jsonschema_description:"Endpoint name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	endpoint, err := clientset.CoreV1().Endpoints(namespace).Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get endpoint: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Endpoint Details: %s/%s\n\n", namespace, input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", endpoint.Name))
	output.WriteString(fmt.Sprintf("Namespace: %s\n", endpoint.Namespace))
	output.WriteString(fmt.Sprintf("Created: %s\n", endpoint.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(endpoint.CreationTimestamp.Time)))

	// Subsets
	if len(endpoint.Subsets) > 0 {
		output.WriteString("## Endpoint Subsets\n")
		for i, subset := range endpoint.Subsets {
			output.WriteString(fmt.Sprintf("Subset %d:\n", i+1))
			
			// Addresses
			if len(subset.Addresses) > 0 {
				output.WriteString("  Addresses:\n")
				for _, address := range subset.Addresses {
					output.WriteString(fmt.Sprintf("    IP: %s\n", address.IP))
					if address.TargetRef != nil {
						output.WriteString(fmt.Sprintf("      Pod: %s/%s\n", address.TargetRef.Namespace, address.TargetRef.Name))
					}
					if address.Hostname != "" {
						output.WriteString(fmt.Sprintf("      Hostname: %s\n", address.Hostname))
					}
				}
			}

			// Not Ready Addresses
			if len(subset.NotReadyAddresses) > 0 {
				output.WriteString("  Not Ready Addresses:\n")
				for _, address := range subset.NotReadyAddresses {
					output.WriteString(fmt.Sprintf("    IP: %s\n", address.IP))
					if address.TargetRef != nil {
						output.WriteString(fmt.Sprintf("      Pod: %s/%s\n", address.TargetRef.Namespace, address.TargetRef.Name))
					}
				}
			}

			// Ports
			if len(subset.Ports) > 0 {
				output.WriteString("  Ports:\n")
				for _, port := range subset.Ports {
					output.WriteString(fmt.Sprintf("    %s: %d/%s\n", port.Name, port.Port, port.Protocol))
				}
			}
			output.WriteString("\n")
		}
	} else {
		output.WriteString("## Endpoint Subsets\nNo subsets found\n\n")
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetNetworkPolicySummary(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var output strings.Builder
	output.WriteString("Network Policy Summary:\n\n")

	totalPolicies := 0
	for _, ns := range namespaces.Items {
		networkPolicies, err := clientset.NetworkingV1().NetworkPolicies(ns.Name).List(ctx, metav1.ListOptions{})
		if err != nil {
			continue
		}
		
		if len(networkPolicies.Items) > 0 {
			output.WriteString(fmt.Sprintf("Namespace: %s (%d policies)\n", ns.Name, len(networkPolicies.Items)))
			for _, np := range networkPolicies.Items {
				output.WriteString(fmt.Sprintf("  - %s\n", np.Name))
			}
			output.WriteString("\n")
			totalPolicies += len(networkPolicies.Items)
		}
	}

	if totalPolicies == 0 {
		output.WriteString("No network policies found in any namespace\n")
	} else {
		output.WriteString(fmt.Sprintf("Total Network Policies: %d\n", totalPolicies))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

// Helper functions for network policies
func getPodSelector(selector metav1.LabelSelector) string {
	if len(selector.MatchLabels) > 0 {
		var labels []string
		for key, value := range selector.MatchLabels {
			labels = append(labels, fmt.Sprintf("%s=%s", key, value))
		}
		return strings.Join(labels, ",")
	}
	return "All pods"
}

func getPolicyTypes(policyTypes []networkingv1.PolicyType) []string {
	var types []string
	for _, policyType := range policyTypes {
		types = append(types, string(policyType))
	}
	return types
}
