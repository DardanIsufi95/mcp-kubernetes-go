package main

// ===== INPUT TYPES =====

type NamespaceInput struct {
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type PodInput struct {
	Name      string `json:"name" jsonschema_description:"Pod name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type PodLogsInput struct {
	Name      string `json:"name" jsonschema_description:"Pod name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
	Container string `json:"container,omitempty" jsonschema_description:"Container name (optional, defaults to first container)"`
	TailLines int    `json:"tail_lines,omitempty" jsonschema_description:"Number of lines to tail from logs (default: 100)"`
}

type DeploymentInput struct {
	Name      string `json:"name" jsonschema_description:"Deployment name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type ServiceInput struct {
	Name      string `json:"name" jsonschema_description:"Service name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type IngressInput struct {
	Name      string `json:"name" jsonschema_description:"Ingress name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type EventsInput struct {
	Namespace    string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
	ResourceType string `json:"resource_type,omitempty" jsonschema_description:"Resource type filter (e.g., 'Pod', 'Deployment')"`
	ResourceName string `json:"resource_name,omitempty" jsonschema_description:"Resource name filter"`
}

type DescribeResourceInput struct {
	ResourceType string `json:"resource_type" jsonschema_description:"Kubernetes resource type (e.g., 'pod', 'deployment', 'service')"`
	Name         string `json:"name" jsonschema_description:"Resource name"`
	Namespace    string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

// ===== OUTPUT TYPES =====

type TextOutput struct {
	Text string `json:"text" jsonschema_description:"Text output"`
}

type ListOutput struct {
	Items []string `json:"items" jsonschema_description:"List of items"`
}

type TableOutput struct {
	Headers []string                 `json:"headers" jsonschema_description:"Table headers"`
	Rows    []map[string]interface{} `json:"rows" jsonschema_description:"Table rows"`
}

type ResourceDetails struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace"`
	Type      string                 `json:"type"`
	Status    string                 `json:"status"`
	Details   map[string]interface{} `json:"details"`
}

type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Ready     string `json:"ready"`
	Restarts  int32  `json:"restarts"`
	Age       string `json:"age"`
}

type DeploymentInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Ready     string `json:"ready"`
	UpToDate  int32  `json:"up_to_date"`
	Available int32  `json:"available"`
	Age       string `json:"age"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Namespace   string `json:"namespace"`
	Type        string `json:"type"`
	ClusterIP   string `json:"cluster_ip"`
	ExternalIP  string `json:"external_ip"`
	Ports       string `json:"ports"`
	Age         string `json:"age"`
}

type IngressInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Class     string `json:"class"`
	Hosts     string `json:"hosts"`
	Address   string `json:"address"`
	Ports     string `json:"ports"`
	Age       string `json:"age"`
}

type NodeInfo struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Roles      string `json:"roles"`
	Age        string `json:"age"`
	Version    string `json:"version"`
	InternalIP string `json:"internal_ip"`
	ExternalIP string `json:"external_ip"`
	OSImage    string `json:"os_image"`
	Kernel     string `json:"kernel"`
	Container  string `json:"container"`
}

type EventInfo struct {
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Object    string `json:"object"`
	Message   string `json:"message"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
	Count     int32  `json:"count"`
	Source    string `json:"source"`
}

type ConfigMapInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Data      int    `json:"data"`
	Age       string `json:"age"`
}

type SecretInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	Data      int    `json:"data"`
	Age       string `json:"age"`
}

// ===== NEW INPUT TYPES =====

type PersistentVolumeInput struct {
	Name string `json:"name" jsonschema_description:"Persistent Volume name"`
}

type PersistentVolumeClaimInput struct {
	Name      string `json:"name" jsonschema_description:"PVC name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type NetworkPolicyInput struct {
	Name      string `json:"name" jsonschema_description:"Network Policy name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

type EndpointInput struct {
	Name      string `json:"name" jsonschema_description:"Endpoint name"`
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Kubernetes namespace (defaults to 'default')"`
}

// ===== NEW OUTPUT TYPES =====

type PersistentVolumeInfo struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	Capacity       string `json:"capacity"`
	AccessModes    string `json:"access_modes"`
	ReclaimPolicy  string `json:"reclaim_policy"`
	StorageClass   string `json:"storage_class"`
	Age            string `json:"age"`
}

type PersistentVolumeClaimInfo struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Status       string `json:"status"`
	Volume       string `json:"volume"`
	Capacity     string `json:"capacity"`
	AccessModes  string `json:"access_modes"`
	StorageClass string `json:"storage_class"`
	Age          string `json:"age"`
}

type StorageClassInfo struct {
	Name                 string `json:"name"`
	Provisioner          string `json:"provisioner"`
	ReclaimPolicy        string `json:"reclaim_policy"`
	VolumeBindingMode    string `json:"volume_binding_mode"`
	AllowVolumeExpansion string `json:"allow_volume_expansion"`
	Age                  string `json:"age"`
}

type HealthCheckInfo struct {
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Status     string `json:"status"`
	Ready      string `json:"ready"`
	Restarts   int32  `json:"restarts"`
	Liveness   string `json:"liveness"`
	Readiness  string `json:"readiness"`
	Startup    string `json:"startup"`
	Age        string `json:"age"`
}

type NodeHealthInfo struct {
	Name               string `json:"name"`
	Status             string `json:"status"`
	Ready              string `json:"ready"`
	MemoryPressure     string `json:"memory_pressure"`
	DiskPressure       string `json:"disk_pressure"`
	PIDPressure        string `json:"pid_pressure"`
	NetworkUnavailable string `json:"network_unavailable"`
	Age                string `json:"age"`
}

type ResourceUsageInfo struct {
	Name           string  `json:"name"`
	CPUUsage       int64   `json:"cpu_usage"`
	CPUCapacity    int64   `json:"cpu_capacity"`
	CPUPercent     float64 `json:"cpu_percent"`
	MemoryUsage    int64   `json:"memory_usage"`
	MemoryCapacity int64   `json:"memory_capacity"`
	MemoryPercent  float64 `json:"memory_percent"`
	Age            string  `json:"age"`
}

type PodResourceInfo struct {
	Name        string `json:"name"`
	CPUUsage    int64  `json:"cpu_usage"`
	MemoryUsage int64  `json:"memory_usage"`
	Age         string `json:"age"`
}

type NetworkPolicyInfo struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	PodSelector  string `json:"pod_selector"`
	PolicyTypes  string `json:"policy_types"`
	Age          string `json:"age"`
}

type EndpointInfo struct {
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Endpoints  int    `json:"endpoints"`
	Ports      string `json:"ports"`
	Age        string `json:"age"`
}

type ResourceQuotaInfo struct {
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	CPURequests     string `json:"cpu_requests"`
	CPULimits       string `json:"cpu_limits"`
	MemoryRequests  string `json:"memory_requests"`
	MemoryLimits    string `json:"memory_limits"`
	Age             string `json:"age"`
}
