package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pdrebes/kube-mcp/internal/k8s"
	"github.com/pdrebes/kube-mcp/internal/util"
	"github.com/sirupsen/logrus"
)

// GetLogsInput represents the input for k8s_get_logs tool
type GetLogsInput struct {
	Context      string `json:"context,omitempty"`
	Namespace    string `json:"namespace,omitempty"`
	Pod          string `json:"pod"`
	Container    string `json:"container,omitempty"`
	Previous     bool   `json:"previous,omitempty"`
	Timestamps   bool   `json:"timestamps,omitempty"`
	TailLines    *int64 `json:"tailLines,omitempty"`
	SinceSeconds *int64 `json:"sinceSeconds,omitempty"`
}

// ExecCommandInput represents the input for k8s_exec_command tool
type ExecCommandInput struct {
	Context   string   `json:"context,omitempty"`
	Namespace string   `json:"namespace,omitempty"`
	Pod       string   `json:"pod"`
	Container string   `json:"container,omitempty"`
	Command   []string `json:"command"`
}

// GetEventsInput represents the input for k8s_get_events tool
type GetEventsInput struct {
	Context       string `json:"context,omitempty"`
	Namespace     string `json:"namespace,omitempty"`
	Kind          string `json:"kind,omitempty"`
	Name          string `json:"name,omitempty"`
	FieldSelector string `json:"fieldSelector,omitempty"`
	LabelSelector string `json:"labelSelector,omitempty"`
	Limit         int    `json:"limit,omitempty"`
}

// handleGetLogs handles the k8s_get_logs tool
func (s *Server) handleGetLogs(ctx context.Context, req *mcp.CallToolRequest, input GetLogsInput) (*mcp.CallToolResult, any, error) {
	logrus.WithFields(logrus.Fields{
		"pod":       input.Pod,
		"namespace": input.Namespace,
		"container": input.Container,
	}).Info("Getting pod logs")

	// Validate input
	if input.Pod == "" {
		return createErrorResult(util.NewInvalidInputError("pod", "pod name is required")), nil, nil
	}

	if err := util.ValidateResourceName(input.Pod); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get namespace
	namespace := input.Namespace
	if namespace == "" {
		namespace = s.config.DefaultNamespace
	}

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Build log options
	logOpts := k8s.LogOptions{
		Container:    input.Container,
		Previous:     input.Previous,
		Timestamps:   input.Timestamps,
		TailLines:    input.TailLines,
		SinceSeconds: input.SinceSeconds,
	}

	// Get logs
	result, err := client.GetLogs(ctx, namespace, input.Pod, logOpts)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Logs for pod/%s", result.Pod))
	if result.Container != "" {
		output.WriteString(fmt.Sprintf(" container/%s", result.Container))
	}
	output.WriteString(fmt.Sprintf(" (namespace: %s) ===\n\n", result.Namespace))
	output.WriteString(result.Logs)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleExecCommand handles the k8s_exec_command tool
func (s *Server) handleExecCommand(ctx context.Context, req *mcp.CallToolRequest, input ExecCommandInput) (*mcp.CallToolResult, any, error) {
	logrus.WithFields(logrus.Fields{
		"pod":       input.Pod,
		"namespace": input.Namespace,
		"container": input.Container,
		"command":   input.Command,
	}).Info("Executing command in pod")

	// Validate input
	if input.Pod == "" {
		return createErrorResult(util.NewInvalidInputError("pod", "pod name is required")), nil, nil
	}

	if len(input.Command) == 0 {
		return createErrorResult(util.NewInvalidInputError("command", "command is required")), nil, nil
	}

	if err := util.ValidateResourceName(input.Pod); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get namespace
	namespace := input.Namespace
	if namespace == "" {
		namespace = s.config.DefaultNamespace
	}

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Build exec options
	execOpts := k8s.ExecOptions{
		Container: input.Container,
		Command:   input.Command,
	}

	// Execute command
	result, err := client.ExecCommand(ctx, namespace, input.Pod, execOpts)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("=== Command execution in pod/%s", result.Pod))
	if result.Container != "" {
		output.WriteString(fmt.Sprintf(" container/%s", result.Container))
	}
	output.WriteString(fmt.Sprintf(" (namespace: %s) ===\n\n", result.Namespace))
	output.WriteString(fmt.Sprintf("Command: %s\n", strings.Join(input.Command, " ")))
	output.WriteString(fmt.Sprintf("Exit Code: %d\n\n", result.ExitCode))

	if result.Stdout != "" {
		output.WriteString("=== STDOUT ===\n")
		output.WriteString(result.Stdout)
		output.WriteString("\n")
	}

	if result.Stderr != "" {
		output.WriteString("\n=== STDERR ===\n")
		output.WriteString(result.Stderr)
		output.WriteString("\n")
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// handleGetEvents handles the k8s_get_events tool
func (s *Server) handleGetEvents(ctx context.Context, req *mcp.CallToolRequest, input GetEventsInput) (*mcp.CallToolResult, any, error) {
	logrus.WithFields(logrus.Fields{
		"namespace": input.Namespace,
		"kind":      input.Kind,
		"name":      input.Name,
	}).Info("Getting events")

	// Get namespace
	namespace := input.Namespace
	if namespace == "" {
		namespace = s.config.DefaultNamespace
	}

	// Get or create k8s client for the specified context
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	var result *k8s.EventOutput

	// Get events - either for a specific resource or all in namespace
	if input.Kind != "" && input.Name != "" {
		// Get events for specific resource
		result, err = client.GetEventsForResource(ctx, namespace, input.Kind, input.Name)
	} else {
		// Get all events with optional filtering
		limit := int64(input.Limit)
		if limit == 0 {
			limit = int64(s.config.MaxListLimit)
		}
		opts := k8s.ListOptions{
			FieldSelector: input.FieldSelector,
			LabelSelector: input.LabelSelector,
			Limit:         limit,
		}
		result, err = client.GetEvents(ctx, namespace, opts)
	}

	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Format output
	var output strings.Builder
	if input.Kind != "" && input.Name != "" {
		output.WriteString(fmt.Sprintf("=== Events for %s/%s (namespace: %s) ===\n\n", input.Kind, input.Name, namespace))
	} else {
		output.WriteString(fmt.Sprintf("=== Events in namespace: %s ===\n\n", namespace))
	}
	output.WriteString(fmt.Sprintf("Total events: %d\n\n", result.Count))

	if result.Count == 0 {
		output.WriteString("No events found.\n")
	} else {
		// Format as table
		output.WriteString("TYPE        REASON                 OBJECT                          MESSAGE\n")
		output.WriteString("────────────────────────────────────────────────────────────────────────────────────────\n")

		for _, event := range result.Events {
			// Truncate message if too long
			message := event.Message
			if len(message) > 50 {
				message = message[:47] + "..."
			}

			output.WriteString(fmt.Sprintf("%-11s %-22s %-30s %s\n",
				event.Type,
				truncateString(event.Reason, 22),
				truncateString(event.Object, 30),
				message,
			))
		}

		// Also provide JSON for detailed view
		eventsJSON, _ := json.MarshalIndent(result.Events, "", "  ")
		output.WriteString(fmt.Sprintf("\n\n=== Detailed Events (JSON) ===\n%s\n", string(eventsJSON)))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: output.String()},
		},
	}, nil, nil
}

// truncateString truncates a string to the specified length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
