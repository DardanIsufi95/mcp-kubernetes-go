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

func GetPersistentVolumes(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	pvs, err := clientset.CoreV1().PersistentVolumes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list persistent volumes: %w", err)
	}

	if len(pvs.Items) == 0 {
		text := "No persistent volumes found in cluster"
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString("Persistent Volumes:\n\n")
	output.WriteString("| Name | Status | Capacity | Access Modes | Reclaim Policy | Storage Class | Age |\n")
	output.WriteString("|------|--------|----------|--------------|----------------|---------------|-----|\n")

	for _, pv := range pvs.Items {
		status := string(pv.Status.Phase)
		capacity := pv.Spec.Capacity.Storage().String()
		accessModes := strings.Join(getAccessModes(pv.Spec.AccessModes), ",")
		reclaimPolicy := string(pv.Spec.PersistentVolumeReclaimPolicy)
		storageClass := getStorageClass(pv)
		age := getAge(pv.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |\n",
			pv.Name, status, capacity, accessModes, reclaimPolicy, storageClass, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPersistentVolumeClaims(ctx context.Context, req *mcp.CallToolRequest, input NamespaceInput) (*mcp.CallToolResult, struct{}, error) {
	namespace := validateNamespace(input.Namespace)

	pvcs, err := clientset.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list persistent volume claims: %w", err)
	}

	if len(pvcs.Items) == 0 {
		text := fmt.Sprintf("No persistent volume claims found in namespace '%s'", namespace)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Persistent Volume Claims in namespace '%s':\n\n", namespace))
	output.WriteString("| Name | Status | Volume | Capacity | Access Modes | Storage Class | Age |\n")
	output.WriteString("|------|--------|--------|----------|--------------|---------------|-----|\n")

	for _, pvc := range pvcs.Items {
		status := string(pvc.Status.Phase)
		volume := pvc.Spec.VolumeName
		if volume == "" {
			volume = "<unbound>"
		}
		capacity := getPVCCapacity(pvc)
		accessModes := strings.Join(getAccessModes(pvc.Spec.AccessModes), ",")
		storageClass := getPVCStorageClass(pvc)
		age := getAge(pvc.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |\n",
			pvc.Name, status, volume, capacity, accessModes, storageClass, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

func GetPersistentVolumeDetails(ctx context.Context, req *mcp.CallToolRequest, input struct {
	Name string `json:"name" jsonschema_description:"Persistent Volume name"`
}) (*mcp.CallToolResult, struct{}, error) {
	pv, err := clientset.CoreV1().PersistentVolumes().Get(ctx, input.Name, metav1.GetOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to get persistent volume: %w", err)
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Persistent Volume Details: %s\n\n", input.Name))

	// Basic Information
	output.WriteString("## Basic Information\n")
	output.WriteString(fmt.Sprintf("Name: %s\n", pv.Name))
	output.WriteString(fmt.Sprintf("Status: %s\n", pv.Status.Phase))
	output.WriteString(fmt.Sprintf("Capacity: %s\n", pv.Spec.Capacity.Storage().String()))
	output.WriteString(fmt.Sprintf("Created: %s\n", pv.CreationTimestamp.Format(time.RFC3339)))
	output.WriteString(fmt.Sprintf("Age: %s\n\n", getAge(pv.CreationTimestamp.Time)))

	// Access Modes
	output.WriteString("## Access Modes\n")
	for _, mode := range pv.Spec.AccessModes {
		output.WriteString(fmt.Sprintf("- %s\n", mode))
	}
	output.WriteString("\n")

	// Reclaim Policy
	output.WriteString("## Reclaim Policy\n")
	output.WriteString(fmt.Sprintf("%s\n\n", pv.Spec.PersistentVolumeReclaimPolicy))

	// Storage Class
	if pv.Spec.StorageClassName != "" {
		output.WriteString("## Storage Class\n")
		output.WriteString(fmt.Sprintf("%s\n\n", pv.Spec.StorageClassName))
	}

	// Claim Reference
	if pv.Spec.ClaimRef != nil {
		output.WriteString("## Bound Claim\n")
		output.WriteString(fmt.Sprintf("Namespace: %s\n", pv.Spec.ClaimRef.Namespace))
		output.WriteString(fmt.Sprintf("Name: %s\n\n", pv.Spec.ClaimRef.Name))
	}

	// Volume Source
	output.WriteString("## Volume Source\n")
	if pv.Spec.HostPath != nil {
		output.WriteString(fmt.Sprintf("Type: HostPath\n"))
		output.WriteString(fmt.Sprintf("Path: %s\n", pv.Spec.HostPath.Path))
	} else if pv.Spec.AWSElasticBlockStore != nil {
		output.WriteString(fmt.Sprintf("Type: AWS EBS\n"))
		output.WriteString(fmt.Sprintf("Volume ID: %s\n", pv.Spec.AWSElasticBlockStore.VolumeID))
	} else if pv.Spec.GCEPersistentDisk != nil {
		output.WriteString(fmt.Sprintf("Type: GCE Persistent Disk\n"))
		output.WriteString(fmt.Sprintf("PD Name: %s\n", pv.Spec.GCEPersistentDisk.PDName))
	} else if pv.Spec.AzureDisk != nil {
		output.WriteString(fmt.Sprintf("Type: Azure Disk\n"))
		output.WriteString(fmt.Sprintf("Disk Name: %s\n", pv.Spec.AzureDisk.DiskName))
	} else if pv.Spec.NFS != nil {
		output.WriteString(fmt.Sprintf("Type: NFS\n"))
		output.WriteString(fmt.Sprintf("Server: %s\n", pv.Spec.NFS.Server))
		output.WriteString(fmt.Sprintf("Path: %s\n", pv.Spec.NFS.Path))
	} else if pv.Spec.CSI != nil {
		output.WriteString(fmt.Sprintf("Type: CSI\n"))
		output.WriteString(fmt.Sprintf("Driver: %s\n", pv.Spec.CSI.Driver))
		output.WriteString(fmt.Sprintf("Volume Handle: %s\n", pv.Spec.CSI.VolumeHandle))
	} else {
		output.WriteString("Type: Unknown\n")
	}
	output.WriteString("\n")

	// Events
	events, err := clientset.CoreV1().Events("").List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=PersistentVolume", input.Name),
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

func GetStorageClasses(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, struct{}, error) {
	scs, err := clientset.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, struct{}{}, fmt.Errorf("failed to list storage classes: %w", err)
	}

	if len(scs.Items) == 0 {
		text := "No storage classes found in cluster"
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, struct{}{}, nil
	}

	var output strings.Builder
	output.WriteString("Storage Classes:\n\n")
	output.WriteString("| Name | Provisioner | Reclaim Policy | Volume Binding Mode | Allow Volume Expansion | Age |\n")
	output.WriteString("|------|-------------|----------------|---------------------|------------------------|-----|\n")

	for _, sc := range scs.Items {
		provisioner := sc.Provisioner
		reclaimPolicy := string(*sc.ReclaimPolicy)
		bindingMode := string(*sc.VolumeBindingMode)
		allowExpansion := "false"
		if sc.AllowVolumeExpansion != nil && *sc.AllowVolumeExpansion {
			allowExpansion = "true"
		}
		age := getAge(sc.CreationTimestamp.Time)

		output.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s |\n",
			sc.Name, provisioner, reclaimPolicy, bindingMode, allowExpansion, age))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, struct{}{}, nil
}

// Helper functions for volumes
func getAccessModes(modes []corev1.PersistentVolumeAccessMode) []string {
	var result []string
	for _, mode := range modes {
		result = append(result, string(mode))
	}
	return result
}

func getStorageClass(pv corev1.PersistentVolume) string {
	if pv.Spec.StorageClassName != "" {
		return pv.Spec.StorageClassName
	}
	return "<none>"
}

func getPVCCapacity(pvc corev1.PersistentVolumeClaim) string {
	if pvc.Status.Capacity != nil && pvc.Status.Capacity.Storage() != nil {
		return pvc.Status.Capacity.Storage().String()
	}
	if pvc.Spec.Resources.Requests != nil && pvc.Spec.Resources.Requests.Storage() != nil {
		return pvc.Spec.Resources.Requests.Storage().String()
	}
	return "<unknown>"
}

func getPVCStorageClass(pvc corev1.PersistentVolumeClaim) string {
	if pvc.Spec.StorageClassName != nil {
		return *pvc.Spec.StorageClassName
	}
	return "<none>"
}
