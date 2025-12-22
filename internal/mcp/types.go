package mcp

import (
	"github.com/pdrebes/kube-mcp/internal/k8s"
)

// GetResourceInput represents the input for k8s_get_resource tool
type GetResourceInput struct {
	Context   string `json:"context,omitempty" jsonschema:"Kubeconfig context to use - optional for in-cluster or current context"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Namespace of the resource - omit for cluster-scoped resources"`
	Kind      string `json:"kind" jsonschema:"Resource kind like pod deployment service configmap"`
	Name      string `json:"name" jsonschema:"Name of the resource"`
	Format    string `json:"format,omitempty" jsonschema:"Output format: table json yaml - default is table"`
}

// GetResourceOutput represents the output for k8s_get_resource tool
type GetResourceOutput struct {
	Kind      string                 `json:"kind"`
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace,omitempty"`
	Format    string                 `json:"format"`
	Content   string                 `json:"content"`
	Resource  interface{}            `json:"resource,omitempty"`
	Metadata  k8s.ResourceMetadata   `json:"metadata"`
}

// ListResourcesInput represents the input for k8s_list_resources tool
type ListResourcesInput struct {
	Context       string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Namespace     string `json:"namespace,omitempty" jsonschema:"Namespace to list from - omit for all namespaces or cluster-scoped resources"`
	Kind          string `json:"kind" jsonschema:"Resource kind to list like pod deployment service"`
	LabelSelector string `json:"labelSelector,omitempty" jsonschema:"Label selector filter like app=nginx,env=prod"`
	FieldSelector string `json:"fieldSelector,omitempty" jsonschema:"Field selector filter like status.phase=Running,metadata.name=foo"`
	Limit         int    `json:"limit,omitempty" jsonschema:"Maximum number of items to return - default 100 max configurable"`
	Format        string `json:"format,omitempty" jsonschema:"Output format: table json yaml"`
}

// ListResourcesOutput represents the output for k8s_list_resources tool
type ListResourcesOutput struct {
	Kind      string      `json:"kind"`
	Namespace string      `json:"namespace,omitempty"`
	Count     int         `json:"count"`
	Format    string      `json:"format"`
	Content   string      `json:"content"`
	Items     interface{} `json:"items,omitempty"`
}

// DescribeResourceInput represents the input for k8s_describe_resource tool
type DescribeResourceInput struct {
	Context   string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Namespace of the resource"`
	Kind      string `json:"kind" jsonschema:"Resource kind"`
	Name      string `json:"name" jsonschema:"Name of the resource"`
}

// DescribeResourceOutput represents the output for k8s_describe_resource tool
type DescribeResourceOutput struct {
	Kind          string                 `json:"kind"`
	Name          string                 `json:"name"`
	Namespace     string                 `json:"namespace,omitempty"`
	Resource      interface{}            `json:"resource"`
	Metadata      k8s.ResourceMetadata   `json:"metadata"`
	Events        []k8s.EventInfo        `json:"events,omitempty"`
	RelatedPods   []k8s.PodInfo          `json:"relatedPods,omitempty"`
	Conditions    []k8s.Condition        `json:"conditions,omitempty"`
	Summary       string                 `json:"summary"`
}

// ToolError represents an error in MCP tool execution
type ToolError struct {
	Code        int      `json:"code"`
	Message     string   `json:"message"`
	Suggestions []string `json:"suggestions,omitempty"`
}

// Error implements the error interface
func (e *ToolError) Error() string {
	return e.Message
}
