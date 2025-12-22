package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pdrebes/kube-mcp/internal/k8s"
	"github.com/sirupsen/logrus"
)

// ListNodesInput represents the input for k8s_list_nodes tool
type ListNodesInput struct {
	Context string `json:"context,omitempty"`
}

// GetNodeInput represents the input for k8s_get_node tool
type GetNodeInput struct {
	Context string `json:"context,omitempty"`
	Name    string `json:"name"`
}

// ListNamespacesInput represents the input for k8s_list_namespaces tool
type ListNamespacesInput struct {
	Context string `json:"context,omitempty"`
}

// GetClusterInfoInput represents the input for k8s_get_cluster_info tool
type GetClusterInfoInput struct {
	Context string `json:"context,omitempty"`
}

// ListContextsInput represents the input for k8s_list_contexts tool
type ListContextsInput struct {
}

// ListAPIResourcesInput represents the input for k8s_list_api_resources tool
type ListAPIResourcesInput struct {
	Context string `json:"context,omitempty"`
	Kind    string `json:"kind,omitempty"`
}

// handleListNodes handles the k8s_list_nodes tool
func (s *Server) handleListNodes(ctx context.Context, req *mcp.CallToolRequest, input ListNodesInput) (*mcp.CallToolResult, any, error) {
	logrus.Info("Listing nodes")

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// List nodes
	nodes, err := client.ListNodes(ctx)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Nodes (%d total) ===\n\n", len(nodes)))

	if len(nodes) == 0 {
		output.WriteString("No nodes found.\n")
	} else {
		// Table header
		output.WriteString("NAME                          STATUS    ROLES           AGE       VERSION\n")
		output.WriteString("─────────────────────────────────────────────────────────────────────────────\n")

		for _, node := range nodes {
			roles := strings.Join(node.Roles, ",")
			output.WriteString(fmt.Sprintf("%-30s %-9s %-15s %-9s %s\n",
				truncateString(node.Name, 30),
				node.Status,
				truncateString(roles, 15),
				node.Age,
				node.Version,
			))
		}

		// Also provide JSON for detailed view
		nodesJSON, _ := json.MarshalIndent(nodes, "", "  ")
		output.WriteString(fmt.Sprintf("\n\n=== Detailed Node Information (JSON) ===\n%s\n", string(nodesJSON)))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleGetNode handles the k8s_get_node tool
func (s *Server) handleGetNode(ctx context.Context, req *mcp.CallToolRequest, input GetNodeInput) (*mcp.CallToolResult, any, error) {
	logrus.WithField("node", input.Name).Info("Getting node details")

	if input.Name == "" {
		return createErrorResult(fmt.Errorf("node name is required")), nil, nil
	}

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get node
	node, err := client.GetNode(ctx, input.Name)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Node: %s ===\n\n", node.Name))
	output.WriteString(fmt.Sprintf("Status:           %s\n", node.Status))
	output.WriteString(fmt.Sprintf("Roles:            %s\n", strings.Join(node.Roles, ", ")))
	output.WriteString(fmt.Sprintf("Age:              %s\n", node.Age))
	output.WriteString(fmt.Sprintf("Version:          %s\n", node.Version))
	output.WriteString(fmt.Sprintf("Internal IP:      %s\n", node.InternalIP))
	if node.ExternalIP != "" {
		output.WriteString(fmt.Sprintf("External IP:      %s\n", node.ExternalIP))
	}
	output.WriteString(fmt.Sprintf("OS Image:         %s\n", node.OSImage))
	output.WriteString(fmt.Sprintf("Kernel:           %s\n", node.KernelVersion))
	output.WriteString(fmt.Sprintf("Container Runtime:%s\n", node.ContainerRuntime))
	output.WriteString(fmt.Sprintf("Pods:             %d / %d\n", node.PodCount, node.MaxPods))

	// Capacity and Allocatable
	output.WriteString("\n=== Capacity ===\n")
	for k, v := range node.Capacity {
		allocatable := node.Allocatable[k]
		output.WriteString(fmt.Sprintf("%-20s %s (allocatable: %s)\n", k, v, allocatable))
	}

	// Conditions
	if len(node.Conditions) > 0 {
		output.WriteString("\n=== Conditions ===\n")
		for _, cond := range node.Conditions {
			output.WriteString(fmt.Sprintf("%-20s %s\n", cond.Type, cond.Status))
			if cond.Message != "" {
				output.WriteString(fmt.Sprintf("  %s\n", cond.Message))
			}
		}
	}

	// Taints
	if len(node.Taints) > 0 {
		output.WriteString("\n=== Taints ===\n")
		for _, taint := range node.Taints {
			output.WriteString(fmt.Sprintf("%s=%s:%s\n", taint.Key, taint.Value, taint.Effect))
		}
	}

	// JSON output
	nodeJSON, _ := json.MarshalIndent(node, "", "  ")
	output.WriteString(fmt.Sprintf("\n\n=== Full Node Details (JSON) ===\n%s\n", string(nodeJSON)))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleListNamespaces handles the k8s_list_namespaces tool
func (s *Server) handleListNamespaces(ctx context.Context, req *mcp.CallToolRequest, input ListNamespacesInput) (*mcp.CallToolResult, any, error) {
	logrus.Info("Listing namespaces")

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// List namespaces
	namespaces, err := client.ListNamespaces(ctx)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Namespaces (%d total) ===\n\n", len(namespaces)))

	if len(namespaces) == 0 {
		output.WriteString("No namespaces found.\n")
	} else {
		// Table header
		output.WriteString("NAME                          STATUS    AGE\n")
		output.WriteString("────────────────────────────────────────────────\n")

		for _, ns := range namespaces {
			output.WriteString(fmt.Sprintf("%-30s %-9s %s\n",
				truncateString(ns.Name, 30),
				ns.Status,
				ns.Age,
			))
		}

		// Also provide JSON for detailed view
		namespacesJSON, _ := json.MarshalIndent(namespaces, "", "  ")
		output.WriteString(fmt.Sprintf("\n\n=== Detailed Namespace Information (JSON) ===\n%s\n", string(namespacesJSON)))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleGetClusterInfo handles the k8s_get_cluster_info tool
func (s *Server) handleGetClusterInfo(ctx context.Context, req *mcp.CallToolRequest, input GetClusterInfoInput) (*mcp.CallToolResult, any, error) {
	logrus.Info("Getting cluster information")

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get cluster info
	clusterInfo, err := client.GetClusterInfo(ctx)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString("=== Kubernetes Cluster Information ===\n\n")
	output.WriteString(fmt.Sprintf("Version:          %s\n", clusterInfo.Version))
	if clusterInfo.Platform != "" {
		output.WriteString(fmt.Sprintf("Platform:         %s\n", clusterInfo.Platform))
	}
	output.WriteString(fmt.Sprintf("Nodes:            %d\n", clusterInfo.NodeCount))
	output.WriteString(fmt.Sprintf("Namespaces:       %d\n", clusterInfo.NamespaceCount))

	if len(clusterInfo.Nodes) > 0 {
		output.WriteString("\n=== Nodes ===\n")
		for _, node := range clusterInfo.Nodes {
			output.WriteString(fmt.Sprintf("- %s\n", node))
		}
	}

	// JSON output
	clusterJSON, _ := json.MarshalIndent(clusterInfo, "", "  ")
	output.WriteString(fmt.Sprintf("\n\n=== Full Cluster Info (JSON) ===\n%s\n", string(clusterJSON)))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleListContexts handles the k8s_list_contexts tool
func (s *Server) handleListContexts(ctx context.Context, req *mcp.CallToolRequest, input ListContextsInput) (*mcp.CallToolResult, any, error) {
	logrus.Info("Listing kubeconfig contexts")

	// List contexts from config
	contexts, err := s.config.ListContexts()
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	currentContext := s.config.GetCurrentContext()

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Kubeconfig Contexts (%d total) ===\n\n", len(contexts)))
	output.WriteString(fmt.Sprintf("Current context: %s\n\n", currentContext))

	if len(contexts) == 0 {
		output.WriteString("No contexts found.\n")
	} else {
		// Table header
		output.WriteString("CURRENT   NAME\n")
		output.WriteString("─────────────────────────────────────\n")

		for _, ctxName := range contexts {
			current := ""
			if ctxName == currentContext {
				current = "*"
			}
			output.WriteString(fmt.Sprintf("%-9s %s\n", current, ctxName))
		}

		output.WriteString("\n\nTo use a different context, specify the 'context' parameter in your tool calls.\n")
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleListAPIResources handles the k8s_list_api_resources tool
func (s *Server) handleListAPIResources(ctx context.Context, req *mcp.CallToolRequest, input ListAPIResourcesInput) (*mcp.CallToolResult, any, error) {
	logrus.WithField("kind", input.Kind).Info("Listing API resources")

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	var resources []k8s.APIResourceInfo

	// Get API resources
	if input.Kind != "" {
		resources, err = client.GetAPIResourcesByKind(ctx, input.Kind)
	} else {
		resources, err = client.ListAPIResources(ctx)
	}

	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	if input.Kind != "" {
		output.WriteString(fmt.Sprintf("=== API Resources for Kind: %s (%d found) ===\n\n", input.Kind, len(resources)))
	} else {
		output.WriteString(fmt.Sprintf("=== API Resources (%d total) ===\n\n", len(resources)))
	}

	if len(resources) == 0 {
		output.WriteString("No API resources found.\n")
	} else {
		// Table header
		output.WriteString("NAME                          APIVERSION                     NAMESPACED   KIND\n")
		output.WriteString("──────────────────────────────────────────────────────────────────────────────────────\n")

		for _, resource := range resources {
			apiVersion := resource.Version
			if resource.Group != "" {
				apiVersion = resource.Group + "/" + resource.Version
			}

			namespaced := "false"
			if resource.Namespaced {
				namespaced = "true"
			}

			output.WriteString(fmt.Sprintf("%-30s %-30s %-12s %s\n",
				truncateString(resource.Name, 30),
				truncateString(apiVersion, 30),
				namespaced,
				resource.Kind,
			))
		}

		// Limit JSON output for large lists
		if len(resources) <= 50 {
			resourcesJSON, _ := json.MarshalIndent(resources, "", "  ")
			output.WriteString(fmt.Sprintf("\n\n=== Detailed API Resources (JSON) ===\n%s\n", string(resourcesJSON)))
		} else {
			output.WriteString(fmt.Sprintf("\n\nNote: JSON output omitted due to large number of resources (%d). Use 'kind' filter to get detailed information.\n", len(resources)))
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}
