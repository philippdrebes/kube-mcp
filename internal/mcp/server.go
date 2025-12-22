package mcp

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pdrebes/kube-mcp/internal/config"
	"github.com/pdrebes/kube-mcp/internal/k8s"
	"github.com/sirupsen/logrus"
)

// Server represents the MCP server for Kubernetes operations
type Server struct {
	server *mcp.Server
	config *config.ServerConfig
	client *k8s.Client
}

// NewServer creates a new MCP server instance
func NewServer(cfg *config.ServerConfig) (*Server, error) {
	if cfg == nil {
		return nil, fmt.Errorf("server config cannot be nil")
	}

	// Create Kubernetes client
	restConfig, err := cfg.GetRestConfig("")
	if err != nil {
		return nil, fmt.Errorf("failed to get REST config: %w", err)
	}

	k8sClient, err := k8s.NewClient(restConfig, cfg.GetCurrentContext())
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	// Create MCP server
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    "kube-mcp",
		Version: "0.1.0",
	}, nil)

	s := &Server{
		server: mcpServer,
		config: cfg,
		client: k8sClient,
	}

	// Register all tools
	if err := s.registerTools(); err != nil {
		return nil, fmt.Errorf("failed to register tools: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"context": cfg.GetCurrentContext(),
		"auth":    cfg.GetAuthType(),
	}).Info("MCP server initialized")

	return s, nil
}

// registerTools registers all MCP tools with the server
func (s *Server) registerTools() error {
	// Register k8s_get_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_get_resource",
		Description: "Get a single Kubernetes resource by kind, namespace, and name. Returns the resource in the specified format (table, json, or yaml).",
	}, s.handleGetResource)

	// Register k8s_list_resources
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_list_resources",
		Description: "List Kubernetes resources of a specific kind. Supports filtering by namespace, labels, and field selectors. Returns resources in the specified format.",
	}, s.handleListResources)

	// Register k8s_describe_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_describe_resource",
		Description: "Get detailed information about a Kubernetes resource including related events, pods, and conditions. Provides a comprehensive view similar to 'kubectl describe'.",
	}, s.handleDescribeResource)

	// Register k8s_create_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_create_resource",
		Description: "Create a new Kubernetes resource from a YAML or JSON manifest. Supports dry-run validation before actual creation.",
	}, s.handleCreateResource)

	// Register k8s_update_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_update_resource",
		Description: "Update an existing Kubernetes resource from a YAML or JSON manifest. Supports dry-run validation before actual update.",
	}, s.handleUpdateResource)

	// Register k8s_delete_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_delete_resource",
		Description: "Delete a Kubernetes resource by kind, namespace, and name. Supports grace period and propagation policy options.",
	}, s.handleDeleteResource)

	// Register k8s_apply_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_apply_resource",
		Description: "Apply a Kubernetes resource using server-side apply. Creates the resource if it doesn't exist, or updates it if it does. Supports force option to resolve conflicts.",
	}, s.handleApplyResource)

	// Register k8s_scale_resource
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_scale_resource",
		Description: "Scale a deployment, statefulset, or replicaset to a specified number of replicas.",
	}, s.handleScaleResource)

	// Register k8s_get_logs
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_get_logs",
		Description: "Get logs from a pod container. Supports filtering by container, tail lines, timestamps, and previous container logs.",
	}, s.handleGetLogs)

	// Register k8s_exec_command
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_exec_command",
		Description: "Execute a command in a pod container. Returns stdout, stderr, and exit code of the command.",
	}, s.handleExecCommand)

	// Register k8s_get_events
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_get_events",
		Description: "Get Kubernetes events for a namespace or specific resource. Useful for debugging and understanding what happened to resources.",
	}, s.handleGetEvents)

	// Register k8s_list_nodes
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_list_nodes",
		Description: "List all nodes in the Kubernetes cluster with their status, roles, and resource information.",
	}, s.handleListNodes)

	// Register k8s_get_node
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_get_node",
		Description: "Get detailed information about a specific node including capacity, allocatable resources, conditions, and taints.",
	}, s.handleGetNode)

	// Register k8s_list_namespaces
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_list_namespaces",
		Description: "List all namespaces in the Kubernetes cluster.",
	}, s.handleListNamespaces)

	// Register k8s_get_cluster_info
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_get_cluster_info",
		Description: "Get general information about the Kubernetes cluster including version, node count, and namespaces.",
	}, s.handleGetClusterInfo)

	// Register k8s_list_contexts
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_list_contexts",
		Description: "List all available kubeconfig contexts for multi-cluster management.",
	}, s.handleListContexts)

	// Register k8s_list_api_resources
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "k8s_list_api_resources",
		Description: "List all API resources available in the cluster, optionally filtered by kind. Useful for discovering available resource types.",
	}, s.handleListAPIResources)

	logrus.Info("Registered 17 MCP tools: 3 read + 5 management + 3 debugging + 6 cluster operations")
	return nil
}

// Run starts the MCP server with stdio transport
func (s *Server) Run(ctx context.Context) error {
	logrus.Info("Starting MCP server with stdio transport")

	// Run the MCP server with stdio transport
	if err := s.server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("MCP server error: %w", err)
	}

	return nil
}

// GetK8sClient returns the Kubernetes client (useful for testing)
func (s *Server) GetK8sClient() *k8s.Client {
	return s.client
}

// GetConfig returns the server configuration (useful for testing)
func (s *Server) GetConfig() *config.ServerConfig {
	return s.config
}
