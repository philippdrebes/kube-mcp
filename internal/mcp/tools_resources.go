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
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// handleGetResource handles the k8s_get_resource tool
func (s *Server) handleGetResource(ctx context.Context, req *mcp.CallToolRequest, input GetResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateGetResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Determine format
	format := k8s.OutputFormatTable
	if input.Format != "" {
		format = k8s.OutputFormat(input.Format)
	}

	logrus.WithFields(logrus.Fields{
		"kind":      input.Kind,
		"namespace": input.Namespace,
		"name":      input.Name,
		"format":    format,
	}).Info("Getting resource")

	// Get the resource
	output, err := client.Get(ctx, input.Kind, input.Namespace, input.Name, format)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, input.Name)), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to get resource", err)), nil, nil
	}

	// Create response
	response := GetResourceOutput{
		Kind:      output.Metadata.Kind,
		Name:      output.Metadata.Name,
		Namespace: output.Metadata.Namespace,
		Format:    string(output.Format),
		Content:   output.Content,
		Metadata:  output.Metadata,
	}

	// Include full resource if format is JSON or YAML
	if format == k8s.OutputFormatJSON || format == k8s.OutputFormatYAML {
		response.Resource = output.Resource
	}

	return createSuccessResult(response), response, nil
}

// handleListResources handles the k8s_list_resources tool
func (s *Server) handleListResources(ctx context.Context, req *mcp.CallToolRequest, input ListResourcesInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateListResourcesInput(input, s.config.GetMaxListLimit()); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Set default limit
	if input.Limit == 0 {
		input.Limit = 100
	}
	if input.Limit > s.config.GetMaxListLimit() {
		input.Limit = s.config.GetMaxListLimit()
	}

	// Determine format
	format := k8s.OutputFormatTable
	if input.Format != "" {
		format = k8s.OutputFormat(input.Format)
	}

	logrus.WithFields(logrus.Fields{
		"kind":          input.Kind,
		"namespace":     input.Namespace,
		"labelSelector": input.LabelSelector,
		"fieldSelector": input.FieldSelector,
		"limit":         input.Limit,
		"format":        format,
	}).Info("Listing resources")

	// List the resources
	listOpts := k8s.ListOptions{
		Namespace:     input.Namespace,
		LabelSelector: input.LabelSelector,
		FieldSelector: input.FieldSelector,
		Limit:         int64(input.Limit),
	}

	output, err := client.List(ctx, input.Kind, listOpts, format)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, "")), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to list resources", err)), nil, nil
	}

	// Count items
	count := 0
	if list, ok := output.Resource.(*unstructured.UnstructuredList); ok {
		count = len(list.Items)
	}

	// Create response
	response := ListResourcesOutput{
		Kind:      input.Kind,
		Namespace: input.Namespace,
		Count:     count,
		Format:    string(output.Format),
		Content:   output.Content,
	}

	// Include items if format is JSON or YAML
	if format == k8s.OutputFormatJSON || format == k8s.OutputFormatYAML {
		response.Items = output.Resource
	}

	return createSuccessResult(response), response, nil
}

// handleDescribeResource handles the k8s_describe_resource tool
func (s *Server) handleDescribeResource(ctx context.Context, req *mcp.CallToolRequest, input DescribeResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateDescribeResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	logrus.WithFields(logrus.Fields{
		"kind":      input.Kind,
		"namespace": input.Namespace,
		"name":      input.Name,
	}).Info("Describing resource")

	// Describe the resource
	output, err := client.Describe(ctx, input.Kind, input.Namespace, input.Name)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, input.Name)), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to describe resource", err)), nil, nil
	}

	// Build summary
	summary := buildDescribeSummary(output)

	// Create response
	response := DescribeResourceOutput{
		Kind:        output.Metadata.Kind,
		Name:        output.Metadata.Name,
		Namespace:   output.Metadata.Namespace,
		Resource:    output.Resource,
		Metadata:    output.Metadata,
		Events:      output.Events,
		RelatedPods: output.RelatedPods,
		Conditions:  output.Conditions,
		Summary:     summary,
	}

	return createSuccessResult(response), response, nil
}

// Helper functions

// getClientForContext returns the appropriate Kubernetes client for the given context
func (s *Server) getClientForContext(context string) (*k8s.Client, error) {
	// If no context specified, use the current client
	if context == "" || context == s.config.GetCurrentContext() {
		return s.client, nil
	}

	// Get REST config for the specified context
	restConfig, err := s.config.GetRestConfig(context)
	if err != nil {
		return nil, util.NewBadRequestError(fmt.Sprintf("failed to get config for context '%s'", context), err)
	}

	// Create a new client for this context
	client, err := k8s.NewClient(restConfig, context)
	if err != nil {
		return nil, util.NewMCPError(util.ErrCodeInternalServerError, "failed to create client for context", err)
	}

	return client, nil
}

// Validation functions

func validateGetResourceInput(input GetResourceInput) error {
	if err := util.ValidateResourceKind(input.Kind); err != nil {
		return util.NewInvalidInputError("kind", err.Error())
	}

	if err := util.ValidateResourceName(input.Name); err != nil {
		return util.NewInvalidInputError("name", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateListResourcesInput(input ListResourcesInput, maxLimit int) error {
	if err := util.ValidateResourceKind(input.Kind); err != nil {
		return util.NewInvalidInputError("kind", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateLabelSelector(input.LabelSelector); err != nil {
		return util.NewInvalidInputError("labelSelector", err.Error())
	}

	if err := util.ValidateFieldSelector(input.FieldSelector); err != nil {
		return util.NewInvalidInputError("fieldSelector", err.Error())
	}

	if err := util.ValidateLimit(input.Limit, maxLimit); err != nil {
		return util.NewInvalidInputError("limit", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateDescribeResourceInput(input DescribeResourceInput) error {
	if err := util.ValidateResourceKind(input.Kind); err != nil {
		return util.NewInvalidInputError("kind", err.Error())
	}

	if err := util.ValidateResourceName(input.Name); err != nil {
		return util.NewInvalidInputError("name", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

// convertK8sError converts a K8s error to an MCP error
func convertK8sError(k8sErr *k8s.K8sError, kind, name string) *util.MCPError {
	switch k8sErr.Type {
	case k8s.ErrorTypeNotFound:
		return util.NewNotFoundError(kind, name)
	case k8s.ErrorTypeForbidden:
		return util.NewForbiddenError("access", kind, k8sErr.Err)
	case k8s.ErrorTypeUnauthorized:
		return util.NewUnauthorizedError(k8sErr.Err)
	case k8s.ErrorTypeTimeout:
		return util.NewTimeoutError(fmt.Sprintf("accessing %s", kind), k8sErr.Err)
	default:
		return util.NewMCPError(util.ErrCodeInternalServerError, k8sErr.Message, k8sErr.Err)
	}
}

// createSuccessResult creates a successful tool result
func createSuccessResult(data interface{}) *mcp.CallToolResult {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to marshal response", err))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonData)},
		},
	}
}

// createErrorResult creates an error tool result
func createErrorResult(err error) *mcp.CallToolResult {
	var message string

	if mcpErr, ok := err.(*util.MCPError); ok {
		message = mcpErr.ToMCPContent()
	} else {
		message = fmt.Sprintf("Error: %v", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: message},
		},
		IsError: true,
	}
}

// buildDescribeSummary builds a human-readable summary of the describe output
func buildDescribeSummary(output *k8s.DescribeOutput) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Resource: %s/%s\n", output.Metadata.Kind, output.Metadata.Name))
	if output.Metadata.Namespace != "" {
		sb.WriteString(fmt.Sprintf("Namespace: %s\n", output.Metadata.Namespace))
	}
	sb.WriteString(fmt.Sprintf("Created: %s\n", output.Metadata.Created.Format("2006-01-02 15:04:05 MST")))

	if len(output.Metadata.Labels) > 0 {
		sb.WriteString("\nLabels:\n")
		for k, v := range output.Metadata.Labels {
			sb.WriteString(fmt.Sprintf("  %s=%s\n", k, v))
		}
	}

	if len(output.Conditions) > 0 {
		sb.WriteString("\nConditions:\n")
		for _, cond := range output.Conditions {
			sb.WriteString(fmt.Sprintf("  %s: %s", cond.Type, cond.Status))
			if cond.Reason != "" {
				sb.WriteString(fmt.Sprintf(" (%s)", cond.Reason))
			}
			sb.WriteString("\n")
		}
	}

	if len(output.RelatedPods) > 0 {
		sb.WriteString(fmt.Sprintf("\nRelated Pods: %d\n", len(output.RelatedPods)))
		for _, pod := range output.RelatedPods {
			sb.WriteString(fmt.Sprintf("  - %s: %s (Ready: %s, Restarts: %d)\n",
				pod.Name, pod.Phase, pod.Ready, pod.Restarts))
		}
	}

	if len(output.Events) > 0 {
		sb.WriteString(fmt.Sprintf("\nRecent Events: %d\n", len(output.Events)))
		for i, event := range output.Events {
			if i >= 5 { // Show only first 5 events
				sb.WriteString(fmt.Sprintf("  ... and %d more events\n", len(output.Events)-5))
				break
			}
			sb.WriteString(fmt.Sprintf("  - [%s] %s: %s\n", event.Type, event.Reason, event.Message))
		}
	}

	return sb.String()
}
