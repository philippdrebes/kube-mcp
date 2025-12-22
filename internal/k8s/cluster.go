package k8s

import (
	"context"
	"fmt"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// NodeInfoDetailed represents detailed information about a Kubernetes node
type NodeInfoDetailed struct {
	Name              string                 `json:"name"`
	Status            string                 `json:"status"`
	Roles             []string               `json:"roles"`
	Age               string                 `json:"age"`
	Version           string                 `json:"version"`
	InternalIP        string                 `json:"internalIP,omitempty"`
	ExternalIP        string                 `json:"externalIP,omitempty"`
	Hostname          string                 `json:"hostname,omitempty"`
	OSImage           string                 `json:"osImage,omitempty"`
	KernelVersion     string                 `json:"kernelVersion,omitempty"`
	ContainerRuntime  string                 `json:"containerRuntime,omitempty"`
	Allocatable       map[string]string      `json:"allocatable,omitempty"`
	Capacity          map[string]string      `json:"capacity,omitempty"`
	Conditions        []NodeConditionDetail  `json:"conditions,omitempty"`
	Taints            []NodeTaint            `json:"taints,omitempty"`
	PodCount          int                    `json:"podCount"`
	MaxPods           int                    `json:"maxPods"`
}

// NodeConditionDetail represents a node condition with details
type NodeConditionDetail struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// NodeTaint represents a node taint
type NodeTaint struct {
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
	Effect string `json:"effect"`
}

// NamespaceInfo represents information about a namespace
type NamespaceInfo struct {
	Name        string            `json:"name"`
	Status      string            `json:"status"`
	Age         string            `json:"age"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// ClusterInfoDetailed represents information about the Kubernetes cluster
type ClusterInfoDetailed struct {
	Version        string   `json:"version"`
	Platform       string   `json:"platform,omitempty"`
	NodeCount      int      `json:"nodeCount"`
	NamespaceCount int      `json:"namespaceCount"`
	Nodes          []string `json:"nodes,omitempty"`
}

// APIResourceInfo represents an API resource
type APIResourceInfo struct {
	Name         string   `json:"name"`
	SingularName string   `json:"singularName,omitempty"`
	Namespaced   bool     `json:"namespaced"`
	Kind         string   `json:"kind"`
	Verbs        []string `json:"verbs"`
	ShortNames   []string `json:"shortNames,omitempty"`
	Group        string   `json:"group,omitempty"`
	Version      string   `json:"version"`
}

// ListNodes retrieves all nodes in the cluster
func (c *Client) ListNodes(ctx context.Context) ([]NodeInfoDetailed, error) {
	nodes, err := c.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	nodeInfos := make([]NodeInfoDetailed, len(nodes.Items))
	for i, node := range nodes.Items {
		nodeInfos[i] = c.nodeToInfo(&node)
	}

	return nodeInfos, nil
}

// GetNode retrieves detailed information about a specific node
func (c *Client) GetNode(ctx context.Context, name string) (*NodeInfoDetailed, error) {
	node, err := c.clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	info := c.nodeToInfo(node)

	// Get pod count for this node
	pods, err := c.clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("spec.nodeName=%s", name),
	})
	if err == nil {
		info.PodCount = len(pods.Items)
	}

	return &info, nil
}

// nodeToInfo converts a Node to NodeInfoDetailed
func (c *Client) nodeToInfo(node *corev1.Node) NodeInfoDetailed {
	info := NodeInfoDetailed{
		Name:             node.Name,
		Status:           getNodeStatus(node),
		Roles:            getNodeRoles(node),
		Age:              time.Since(node.CreationTimestamp.Time).Round(time.Second).String(),
		Version:          node.Status.NodeInfo.KubeletVersion,
		OSImage:          node.Status.NodeInfo.OSImage,
		KernelVersion:    node.Status.NodeInfo.KernelVersion,
		ContainerRuntime: node.Status.NodeInfo.ContainerRuntimeVersion,
		Allocatable:      make(map[string]string),
		Capacity:         make(map[string]string),
	}

	// Extract addresses
	for _, addr := range node.Status.Addresses {
		switch addr.Type {
		case corev1.NodeInternalIP:
			info.InternalIP = addr.Address
		case corev1.NodeExternalIP:
			info.ExternalIP = addr.Address
		case corev1.NodeHostName:
			info.Hostname = addr.Address
		}
	}

	// Extract allocatable resources
	for k, v := range node.Status.Allocatable {
		info.Allocatable[string(k)] = v.String()
	}

	// Extract capacity
	for k, v := range node.Status.Capacity {
		info.Capacity[string(k)] = v.String()
	}

	// Extract max pods
	if maxPods, ok := node.Status.Capacity[corev1.ResourcePods]; ok {
		info.MaxPods = int(maxPods.Value())
	}

	// Extract conditions
	for _, cond := range node.Status.Conditions {
		info.Conditions = append(info.Conditions, NodeConditionDetail{
			Type:    string(cond.Type),
			Status:  string(cond.Status),
			Reason:  cond.Reason,
			Message: cond.Message,
		})
	}

	// Extract taints
	for _, taint := range node.Spec.Taints {
		info.Taints = append(info.Taints, NodeTaint{
			Key:    taint.Key,
			Value:  taint.Value,
			Effect: string(taint.Effect),
		})
	}

	return info
}

// getNodeStatus determines the status of a node
func getNodeStatus(node *corev1.Node) string {
	for _, cond := range node.Status.Conditions {
		if cond.Type == corev1.NodeReady {
			if cond.Status == corev1.ConditionTrue {
				return "Ready"
			}
			return "NotReady"
		}
	}
	return "Unknown"
}

// getNodeRoles extracts the roles from node labels
func getNodeRoles(node *corev1.Node) []string {
	roles := []string{}
	for label := range node.Labels {
		if strings.HasPrefix(label, "node-role.kubernetes.io/") {
			role := strings.TrimPrefix(label, "node-role.kubernetes.io/")
			if role != "" {
				roles = append(roles, role)
			}
		}
	}
	if len(roles) == 0 {
		roles = append(roles, "<none>")
	}
	return roles
}

// ListNamespaces retrieves all namespaces in the cluster
func (c *Client) ListNamespaces(ctx context.Context) ([]NamespaceInfo, error) {
	namespaces, err := c.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	nsInfos := make([]NamespaceInfo, len(namespaces.Items))
	for i, ns := range namespaces.Items {
		nsInfos[i] = NamespaceInfo{
			Name:        ns.Name,
			Status:      string(ns.Status.Phase),
			Age:         time.Since(ns.CreationTimestamp.Time).Round(time.Second).String(),
			Labels:      ns.Labels,
			Annotations: ns.Annotations,
		}
	}

	return nsInfos, nil
}

// GetNamespace retrieves information about a specific namespace
func (c *Client) GetNamespace(ctx context.Context, name string) (*NamespaceInfo, error) {
	ns, err := c.clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	return &NamespaceInfo{
		Name:        ns.Name,
		Status:      string(ns.Status.Phase),
		Age:         time.Since(ns.CreationTimestamp.Time).Round(time.Second).String(),
		Labels:      ns.Labels,
		Annotations: ns.Annotations,
	}, nil
}

// GetClusterInfo retrieves general information about the cluster
func (c *Client) GetClusterInfo(ctx context.Context) (*ClusterInfoDetailed, error) {
	// Get version
	version, err := c.clientset.Discovery().ServerVersion()
	if err != nil {
		return nil, convertK8sError(err)
	}

	// Get nodes
	nodes, err := c.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	// Get namespaces
	namespaces, err := c.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	nodeNames := make([]string, len(nodes.Items))
	for i, node := range nodes.Items {
		nodeNames[i] = node.Name
	}

	return &ClusterInfoDetailed{
		Version:        version.GitVersion,
		Platform:       version.Platform,
		NodeCount:      len(nodes.Items),
		NamespaceCount: len(namespaces.Items),
		Nodes:          nodeNames,
	}, nil
}

// ListAPIResources retrieves all API resources available in the cluster
func (c *Client) ListAPIResources(ctx context.Context) ([]APIResourceInfo, error) {
	_, apiResourceLists, err := c.discovery.ServerGroupsAndResources()
	if err != nil {
		// Partial errors are OK - some API groups might not be available
		// We'll continue with what we have
	}

	var resources []APIResourceInfo
	for _, apiResourceList := range apiResourceLists {
		gv, err := schema.ParseGroupVersion(apiResourceList.GroupVersion)
		if err != nil {
			continue
		}

		for _, apiResource := range apiResourceList.APIResources {
			// Skip subresources (contain '/')
			if strings.Contains(apiResource.Name, "/") {
				continue
			}

			resources = append(resources, APIResourceInfo{
				Name:         apiResource.Name,
				SingularName: apiResource.SingularName,
				Namespaced:   apiResource.Namespaced,
				Kind:         apiResource.Kind,
				Verbs:        apiResource.Verbs,
				ShortNames:   apiResource.ShortNames,
				Group:        gv.Group,
				Version:      gv.Version,
			})
		}
	}

	return resources, nil
}

// GetAPIResourcesByKind retrieves API resources filtered by kind
func (c *Client) GetAPIResourcesByKind(ctx context.Context, kind string) ([]APIResourceInfo, error) {
	allResources, err := c.ListAPIResources(ctx)
	if err != nil {
		return nil, err
	}

	var filtered []APIResourceInfo
	for _, resource := range allResources {
		if strings.EqualFold(resource.Kind, kind) {
			filtered = append(filtered, resource)
		}
	}

	return filtered, nil
}
