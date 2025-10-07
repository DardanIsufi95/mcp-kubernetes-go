package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

var clientset *kubernetes.Clientset
var kubeConfig *rest.Config

func initKubernetesClient() error {
	var err error

	// Try to get kubeconfig path from environment or use default
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		if home := homedir.HomeDir(); home != "" {
			kubeconfigPath = filepath.Join(home, ".kube", "config")
		}
	}

	// Check if we're running inside a cluster
	if _, exists := os.LookupEnv("KUBERNETES_SERVICE_HOST"); exists {
		// Running inside cluster - use in-cluster config
		log.Println("Using in-cluster Kubernetes configuration")
		kubeConfig, err = rest.InClusterConfig()
		if err != nil {
			return fmt.Errorf("failed to create in-cluster config: %w", err)
		}
	} else {
		// Running outside cluster - use kubeconfig file
		if kubeconfigPath == "" {
			return fmt.Errorf("kubeconfig not found. Set KUBECONFIG environment variable or ensure ~/.kube/config exists")
		}

		log.Printf("Using kubeconfig: %s", kubeconfigPath)
		kubeConfig, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
		if err != nil {
			return fmt.Errorf("failed to build config from kubeconfig: %w", err)
		}
	}

	// Create the clientset
	clientset, err = kubernetes.NewForConfig(kubeConfig)
	if err != nil {
		return fmt.Errorf("failed to create clientset: %w", err)
	}

	// Test the connection
	_, err = clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{Limit: 1})
	if err != nil {
		return fmt.Errorf("failed to connect to Kubernetes cluster: %w", err)
	}

	log.Println("Successfully connected to Kubernetes cluster")
	return nil
}

func getDefaultNamespace() string {
	if ns := os.Getenv("KUBECTL_NAMESPACE"); ns != "" {
		return ns
	}
	return "default"
}

func validateNamespace(namespace string) string {
	if namespace == "" {
		return getDefaultNamespace()
	}
	return namespace
}

func getClusterInfo() (string, error) {
	version, err := clientset.Discovery().ServerVersion()
	if err != nil {
		return "", fmt.Errorf("failed to get server version: %w", err)
	}

	nodes, err := clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list nodes: %w", err)
	}

	namespaces, err := clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list namespaces: %w", err)
	}

	return fmt.Sprintf("Cluster: %s\nNodes: %d\nNamespaces: %d", 
		version.GitVersion, len(nodes.Items), len(namespaces.Items)), nil
}
