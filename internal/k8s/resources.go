package k8s

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/yaml"
)

// OutputFormat represents the format for resource output
type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatJSON  OutputFormat = "json"
	OutputFormatYAML  OutputFormat = "yaml"
)

// ResourceOutput represents the output of a resource operation
type ResourceOutput struct {
	Format   OutputFormat    `json:"format"`
	Content  string          `json:"content"`
	Resource interface{}     `json:"resource,omitempty"`
	Metadata ResourceMetadata `json:"metadata"`
}

// ResourceMetadata contains metadata about a resource
type ResourceMetadata struct {
	Kind       string    `json:"kind"`
	Name       string    `json:"name"`
	Namespace  string    `json:"namespace,omitempty"`
	Created    time.Time `json:"created"`
	Labels     map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Get retrieves a single resource and formats it according to the specified format
func (c *Client) Get(ctx context.Context, kind, namespace, name string, format OutputFormat) (*ResourceOutput, error) {
	// Get GVR for the resource kind
	gvr, err := c.GetGVRForKind(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("failed to get GVR for kind %s: %w", kind, err)
	}

	// Retrieve the resource
	resource, err := c.GetResource(ctx, gvr, namespace, name)
	if err != nil {
		return nil, err
	}

	// Extract metadata
	metadata := extractMetadata(resource)

	// Format the output
	content, err := formatResource(resource, format)
	if err != nil {
		return nil, fmt.Errorf("failed to format resource: %w", err)
	}

	return &ResourceOutput{
		Format:   format,
		Content:  content,
		Resource: resource,
		Metadata: metadata,
	}, nil
}

// List retrieves multiple resources and formats them according to the specified format
func (c *Client) List(ctx context.Context, kind string, opts ListOptions, format OutputFormat) (*ResourceOutput, error) {
	// Get GVR for the resource kind
	gvr, err := c.GetGVRForKind(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("failed to get GVR for kind %s: %w", kind, err)
	}

	// Retrieve the resources
	list, err := c.ListResources(ctx, gvr, opts)
	if err != nil {
		return nil, err
	}

	// Format the output
	content, err := formatResourceList(list, kind, format)
	if err != nil {
		return nil, fmt.Errorf("failed to format resource list: %w", err)
	}

	return &ResourceOutput{
		Format:   format,
		Content:  content,
		Resource: list,
		Metadata: ResourceMetadata{
			Kind: kind,
			Namespace: opts.Namespace,
		},
	}, nil
}

// Describe retrieves a resource with detailed information including related resources
func (c *Client) Describe(ctx context.Context, kind, namespace, name string) (*DescribeOutput, error) {
	// Get GVR for the resource kind
	gvr, err := c.GetGVRForKind(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("failed to get GVR for kind %s: %w", kind, err)
	}

	// Retrieve the main resource
	resource, err := c.GetResource(ctx, gvr, namespace, name)
	if err != nil {
		return nil, err
	}

	output := &DescribeOutput{
		Resource: resource,
		Metadata: extractMetadata(resource),
	}

	// Get related events
	if namespace != "" {
		events, err := c.getRelatedEvents(ctx, namespace, name, kind)
		if err == nil {
			output.Events = events
		}
	}

	// Get related pods for certain resource types (deployments, statefulsets, etc.)
	if shouldGetRelatedPods(kind) && namespace != "" {
		pods, err := c.getRelatedPods(ctx, resource, namespace)
		if err == nil {
			output.RelatedPods = pods
		}
	}

	// Extract conditions if present
	conditions, err := extractConditions(resource)
	if err == nil && len(conditions) > 0 {
		output.Conditions = conditions
	}

	return output, nil
}

// DescribeOutput represents the detailed output of a describe operation
type DescribeOutput struct {
	Resource    *unstructured.Unstructured `json:"resource"`
	Metadata    ResourceMetadata           `json:"metadata"`
	Events      []EventInfo                `json:"events,omitempty"`
	RelatedPods []PodInfo                  `json:"relatedPods,omitempty"`
	Conditions  []Condition                `json:"conditions,omitempty"`
}

// EventInfo represents information about a Kubernetes event
type EventInfo struct {
	Type      string    `json:"type"`
	Reason    string    `json:"reason"`
	Message   string    `json:"message"`
	Count     int32     `json:"count"`
	FirstSeen time.Time `json:"firstSeen"`
	LastSeen  time.Time `json:"lastSeen"`
	Source    string    `json:"source,omitempty"`
	Object    string    `json:"object,omitempty"`
}

// PodInfo represents basic information about a pod
type PodInfo struct {
	Name      string    `json:"name"`
	Phase     string    `json:"phase"`
	Ready     string    `json:"ready"`
	Restarts  int32     `json:"restarts"`
	Age       string    `json:"age"`
	Created   time.Time `json:"created"`
}

// Condition represents a resource condition
type Condition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime time.Time `json:"lastTransitionTime,omitempty"`
}

// Helper functions

// extractMetadata extracts common metadata from a resource
func extractMetadata(resource *unstructured.Unstructured) ResourceMetadata {
	return ResourceMetadata{
		Kind:        resource.GetKind(),
		Name:        resource.GetName(),
		Namespace:   resource.GetNamespace(),
		Created:     resource.GetCreationTimestamp().Time,
		Labels:      resource.GetLabels(),
		Annotations: resource.GetAnnotations(),
	}
}

// formatResource formats a single resource according to the specified format
func formatResource(resource *unstructured.Unstructured, format OutputFormat) (string, error) {
	switch format {
	case OutputFormatJSON:
		data, err := json.MarshalIndent(resource.Object, "", "  ")
		if err != nil {
			return "", err
		}
		return string(data), nil

	case OutputFormatYAML:
		data, err := yaml.Marshal(resource.Object)
		if err != nil {
			return "", err
		}
		return string(data), nil

	case OutputFormatTable:
		return formatResourceAsTable(resource), nil

	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}
}

// formatResourceList formats a list of resources according to the specified format
func formatResourceList(list *unstructured.UnstructuredList, kind string, format OutputFormat) (string, error) {
	switch format {
	case OutputFormatJSON:
		data, err := json.MarshalIndent(list.Items, "", "  ")
		if err != nil {
			return "", err
		}
		return string(data), nil

	case OutputFormatYAML:
		data, err := yaml.Marshal(list.Items)
		if err != nil {
			return "", err
		}
		return string(data), nil

	case OutputFormatTable:
		return formatResourceListAsTable(list, kind), nil

	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}
}

// formatResourceAsTable formats a single resource as a human-readable table
func formatResourceAsTable(resource *unstructured.Unstructured) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Name:         %s\n", resource.GetName()))
	sb.WriteString(fmt.Sprintf("Namespace:    %s\n", resource.GetNamespace()))
	sb.WriteString(fmt.Sprintf("Kind:         %s\n", resource.GetKind()))
	sb.WriteString(fmt.Sprintf("API Version:  %s\n", resource.GetAPIVersion()))
	sb.WriteString(fmt.Sprintf("Created:      %s (%s ago)\n",
		resource.GetCreationTimestamp().Time.Format(time.RFC3339),
		time.Since(resource.GetCreationTimestamp().Time).Round(time.Second)))

	if labels := resource.GetLabels(); len(labels) > 0 {
		sb.WriteString("\nLabels:\n")
		for k, v := range labels {
			sb.WriteString(fmt.Sprintf("  %s=%s\n", k, v))
		}
	}

	if annotations := resource.GetAnnotations(); len(annotations) > 0 {
		sb.WriteString("\nAnnotations:\n")
		for k, v := range annotations {
			// Truncate long annotation values
			if len(v) > 80 {
				v = v[:77] + "..."
			}
			sb.WriteString(fmt.Sprintf("  %s: %s\n", k, v))
		}
	}

	return sb.String()
}

// formatResourceListAsTable formats a list of resources as a human-readable table
func formatResourceListAsTable(list *unstructured.UnstructuredList, kind string) string {
	if len(list.Items) == 0 {
		return fmt.Sprintf("No %s resources found\n", kind)
	}

	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("%-40s %-15s %-15s %s\n", "NAME", "NAMESPACE", "STATUS", "AGE"))
	sb.WriteString(strings.Repeat("-", 85) + "\n")

	// Sort by namespace then name
	sort.Slice(list.Items, func(i, j int) bool {
		if list.Items[i].GetNamespace() != list.Items[j].GetNamespace() {
			return list.Items[i].GetNamespace() < list.Items[j].GetNamespace()
		}
		return list.Items[i].GetName() < list.Items[j].GetName()
	})

	// Rows
	for _, item := range list.Items {
		name := item.GetName()
		if len(name) > 40 {
			name = name[:37] + "..."
		}

		namespace := item.GetNamespace()
		if namespace == "" {
			namespace = "<cluster>"
		}
		if len(namespace) > 15 {
			namespace = namespace[:12] + "..."
		}

		status := getResourceStatus(&item)
		if len(status) > 15 {
			status = status[:12] + "..."
		}

		age := time.Since(item.GetCreationTimestamp().Time).Round(time.Second).String()

		sb.WriteString(fmt.Sprintf("%-40s %-15s %-15s %s\n", name, namespace, status, age))
	}

	sb.WriteString(fmt.Sprintf("\nTotal: %d resources\n", len(list.Items)))

	return sb.String()
}

// getResourceStatus attempts to extract status from a resource
func getResourceStatus(resource *unstructured.Unstructured) string {
	// Try to get status.phase (common for pods)
	if phase, found, _ := unstructured.NestedString(resource.Object, "status", "phase"); found {
		return phase
	}

	// Try to get status.conditions (common for many resources)
	conditions, found, _ := unstructured.NestedSlice(resource.Object, "status", "conditions")
	if found && len(conditions) > 0 {
		// Look for a "Ready" condition
		for _, cond := range conditions {
			if condMap, ok := cond.(map[string]interface{}); ok {
				if condType, ok := condMap["type"].(string); ok && condType == "Ready" {
					if status, ok := condMap["status"].(string); ok {
						if status == "True" {
							return "Ready"
						}
						return "NotReady"
					}
				}
			}
		}
	}

	return "Unknown"
}

// getRelatedEvents retrieves events related to a specific resource
func (c *Client) getRelatedEvents(ctx context.Context, namespace, name, kind string) ([]EventInfo, error) {
	fieldSelector := fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=%s", name, kind)

	eventGVR, _ := GetGVR("event")
	events, err := c.ListResources(ctx, eventGVR, ListOptions{
		Namespace:     namespace,
		FieldSelector: fieldSelector,
		Limit:         50,
	})
	if err != nil {
		return nil, err
	}

	var eventInfos []EventInfo
	for _, event := range events.Items {
		// Convert to corev1.Event for easier access
		var coreEvent corev1.Event
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(event.Object, &coreEvent); err != nil {
			continue
		}

		eventInfos = append(eventInfos, EventInfo{
			Type:      coreEvent.Type,
			Reason:    coreEvent.Reason,
			Message:   coreEvent.Message,
			Count:     coreEvent.Count,
			FirstSeen: coreEvent.FirstTimestamp.Time,
			LastSeen:  coreEvent.LastTimestamp.Time,
			Source:    fmt.Sprintf("%s/%s", coreEvent.Source.Component, coreEvent.Source.Host),
			Object:    fmt.Sprintf("%s/%s", coreEvent.InvolvedObject.Kind, coreEvent.InvolvedObject.Name),
		})
	}

	// Sort by last seen time (most recent first)
	sort.Slice(eventInfos, func(i, j int) bool {
		return eventInfos[i].LastSeen.After(eventInfos[j].LastSeen)
	})

	return eventInfos, nil
}

// getRelatedPods retrieves pods related to a resource (e.g., deployment, statefulset)
func (c *Client) getRelatedPods(ctx context.Context, resource *unstructured.Unstructured, namespace string) ([]PodInfo, error) {
	// Get label selector from the resource spec
	selector, found, err := unstructured.NestedMap(resource.Object, "spec", "selector", "matchLabels")
	if err != nil || !found {
		return nil, fmt.Errorf("no selector found")
	}

	// Build label selector string
	var labelSelectors []string
	for k, v := range selector {
		labelSelectors = append(labelSelectors, fmt.Sprintf("%s=%v", k, v))
	}
	labelSelector := strings.Join(labelSelectors, ",")

	// List pods with the selector
	podGVR, _ := GetGVR("pod")
	pods, err := c.ListResources(ctx, podGVR, ListOptions{
		Namespace:     namespace,
		LabelSelector: labelSelector,
		Limit:         100,
	})
	if err != nil {
		return nil, err
	}

	var podInfos []PodInfo
	for _, pod := range pods.Items {
		// Convert to corev1.Pod for easier access
		var corePod corev1.Pod
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(pod.Object, &corePod); err != nil {
			continue
		}

		// Calculate ready containers
		ready := 0
		total := len(corePod.Spec.Containers)
		for _, status := range corePod.Status.ContainerStatuses {
			if status.Ready {
				ready++
			}
		}

		// Calculate total restarts
		var restarts int32
		for _, status := range corePod.Status.ContainerStatuses {
			restarts += status.RestartCount
		}

		age := time.Since(corePod.CreationTimestamp.Time).Round(time.Second).String()

		podInfos = append(podInfos, PodInfo{
			Name:     corePod.Name,
			Phase:    string(corePod.Status.Phase),
			Ready:    fmt.Sprintf("%d/%d", ready, total),
			Restarts: restarts,
			Age:      age,
			Created:  corePod.CreationTimestamp.Time,
		})
	}

	return podInfos, nil
}

// shouldGetRelatedPods returns true if the resource type typically has related pods
func shouldGetRelatedPods(kind string) bool {
	return kind == "deployment" || kind == "statefulset" || kind == "daemonset" || kind == "replicaset"
}

// extractConditions extracts conditions from a resource
func extractConditions(resource *unstructured.Unstructured) ([]Condition, error) {
	conditions, found, err := unstructured.NestedSlice(resource.Object, "status", "conditions")
	if err != nil || !found {
		return nil, err
	}

	var result []Condition
	for _, cond := range conditions {
		condMap, ok := cond.(map[string]interface{})
		if !ok {
			continue
		}

		condition := Condition{
			Type:   getStringField(condMap, "type"),
			Status: getStringField(condMap, "status"),
			Reason: getStringField(condMap, "reason"),
			Message: getStringField(condMap, "message"),
		}

		// Parse lastTransitionTime if present
		if timeStr := getStringField(condMap, "lastTransitionTime"); timeStr != "" {
			if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
				condition.LastTransitionTime = t
			}
		}

		result = append(result, condition)
	}

	return result, nil
}

// getStringField safely gets a string field from a map
func getStringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
