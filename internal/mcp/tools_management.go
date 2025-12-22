package mcp

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pdrebes/kube-mcp/internal/k8s"
	"github.com/pdrebes/kube-mcp/internal/util"
	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Management operation input/output types

// CreateResourceInput represents the input for k8s_create_resource tool
type CreateResourceInput struct {
	Context   string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Manifest  string `json:"manifest" jsonschema:"Resource manifest in YAML or JSON format"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Override namespace in manifest"`
	DryRun    bool   `json:"dryRun,omitempty" jsonschema:"Perform dry-run validation only - default is false"`
}

// CreateResourceOutput represents the output for k8s_create_resource tool
type CreateResourceOutput struct {
	Kind      string                 `json:"kind"`
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace,omitempty"`
	Message   string                 `json:"message"`
	Resource  interface{}            `json:"resource,omitempty"`
	Metadata  k8s.ResourceMetadata   `json:"metadata"`
}

// UpdateResourceInput represents the input for k8s_update_resource tool
type UpdateResourceInput struct {
	Context   string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Manifest  string `json:"manifest" jsonschema:"Updated resource manifest in YAML or JSON"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Override namespace in manifest"`
	DryRun    bool   `json:"dryRun,omitempty" jsonschema:"Perform dry-run validation only"`
}

// UpdateResourceOutput represents the output for k8s_update_resource tool
type UpdateResourceOutput struct {
	Kind      string                 `json:"kind"`
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace,omitempty"`
	Message   string                 `json:"message"`
	Resource  interface{}            `json:"resource,omitempty"`
	Metadata  k8s.ResourceMetadata   `json:"metadata"`
}

// DeleteResourceInput represents the input for k8s_delete_resource tool
type DeleteResourceInput struct {
	Context           string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Namespace         string `json:"namespace,omitempty" jsonschema:"Namespace of the resource"`
	Kind              string `json:"kind" jsonschema:"Resource kind"`
	Name              string `json:"name" jsonschema:"Name of the resource"`
	GracePeriodSecs   *int64 `json:"gracePeriodSeconds,omitempty" jsonschema:"Grace period for pod termination in seconds"`
	PropagationPolicy string `json:"propagationPolicy,omitempty" jsonschema:"Deletion propagation policy: Foreground Background Orphan"`
}

// DeleteResourceOutput represents the output for k8s_delete_resource tool
type DeleteResourceOutput struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Message   string `json:"message"`
}

// ApplyResourceInput represents the input for k8s_apply_resource tool
type ApplyResourceInput struct {
	Context      string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Manifest     string `json:"manifest" jsonschema:"Resource manifest in YAML or JSON format"`
	Namespace    string `json:"namespace,omitempty" jsonschema:"Override namespace in manifest"`
	FieldManager string `json:"fieldManager,omitempty" jsonschema:"Field manager name for server-side apply - default is kube-mcp"`
	Force        bool   `json:"force,omitempty" jsonschema:"Force apply to resolve conflicts"`
}

// ApplyResourceOutput represents the output for k8s_apply_resource tool
type ApplyResourceOutput struct {
	Kind      string                 `json:"kind"`
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace,omitempty"`
	Message   string                 `json:"message"`
	Resource  interface{}            `json:"resource,omitempty"`
	Metadata  k8s.ResourceMetadata   `json:"metadata"`
}

// ScaleResourceInput represents the input for k8s_scale_resource tool
type ScaleResourceInput struct {
	Context   string `json:"context,omitempty" jsonschema:"Kubeconfig context to use"`
	Namespace string `json:"namespace" jsonschema:"Namespace of the resource"`
	Kind      string `json:"kind" jsonschema:"Resource kind: deployment statefulset replicaset"`
	Name      string `json:"name" jsonschema:"Name of the resource"`
	Replicas  int    `json:"replicas" jsonschema:"Desired number of replicas"`
}

// ScaleResourceOutput represents the output for k8s_scale_resource tool
type ScaleResourceOutput struct {
	Kind         string `json:"kind"`
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	OldReplicas  int32  `json:"oldReplicas"`
	NewReplicas  int32  `json:"newReplicas"`
	Message      string `json:"message"`
}

// Tool handlers

// handleCreateResource handles the k8s_create_resource tool
func (s *Server) handleCreateResource(ctx context.Context, req *mcp.CallToolRequest, input CreateResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateCreateResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	logrus.WithFields(logrus.Fields{
		"dryRun": input.DryRun,
	}).Info("Creating resource")

	// Create the resource
	created, err := client.CreateFromManifest(ctx, input.Manifest, input.Namespace, input.DryRun)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, "", "")), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to create resource", err)), nil, nil
	}

	// Build response
	message := fmt.Sprintf("Successfully created %s/%s", created.GetKind(), created.GetName())
	if input.DryRun {
		message = fmt.Sprintf("Dry-run: %s/%s would be created", created.GetKind(), created.GetName())
	}

	response := CreateResourceOutput{
		Kind:      created.GetKind(),
		Name:      created.GetName(),
		Namespace: created.GetNamespace(),
		Message:   message,
		Resource:  created,
		Metadata:  extractMetadataFromUnstructured(created),
	}

	return createSuccessResult(response), response, nil
}

// handleUpdateResource handles the k8s_update_resource tool
func (s *Server) handleUpdateResource(ctx context.Context, req *mcp.CallToolRequest, input UpdateResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateUpdateResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	logrus.WithFields(logrus.Fields{
		"dryRun": input.DryRun,
	}).Info("Updating resource")

	// Update the resource
	updated, err := client.UpdateFromManifest(ctx, input.Manifest, input.Namespace, input.DryRun)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, "", "")), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to update resource", err)), nil, nil
	}

	// Build response
	message := fmt.Sprintf("Successfully updated %s/%s", updated.GetKind(), updated.GetName())
	if input.DryRun {
		message = fmt.Sprintf("Dry-run: %s/%s would be updated", updated.GetKind(), updated.GetName())
	}

	response := UpdateResourceOutput{
		Kind:      updated.GetKind(),
		Name:      updated.GetName(),
		Namespace: updated.GetNamespace(),
		Message:   message,
		Resource:  updated,
		Metadata:  extractMetadataFromUnstructured(updated),
	}

	return createSuccessResult(response), response, nil
}

// handleDeleteResource handles the k8s_delete_resource tool
func (s *Server) handleDeleteResource(ctx context.Context, req *mcp.CallToolRequest, input DeleteResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateDeleteResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get GVR for the resource kind
	gvr, err := client.GetGVRForKind(ctx, input.Kind)
	if err != nil {
		return createErrorResult(util.NewMCPError(util.ErrCodeBadRequest, fmt.Sprintf("unknown resource kind: %s", input.Kind), err)), nil, nil
	}

	logrus.WithFields(logrus.Fields{
		"kind":      input.Kind,
		"namespace": input.Namespace,
		"name":      input.Name,
	}).Info("Deleting resource")

	// Delete the resource
	deleteOpts := k8s.DeleteOptions{
		GracePeriodSeconds: input.GracePeriodSecs,
		PropagationPolicy:  input.PropagationPolicy,
	}

	err = client.DeleteResource(ctx, gvr, input.Namespace, input.Name, deleteOpts)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, input.Name)), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to delete resource", err)), nil, nil
	}

	// Build response
	response := DeleteResourceOutput{
		Kind:      input.Kind,
		Name:      input.Name,
		Namespace: input.Namespace,
		Message:   fmt.Sprintf("Successfully deleted %s/%s", input.Kind, input.Name),
	}

	return createSuccessResult(response), response, nil
}

// handleApplyResource handles the k8s_apply_resource tool
func (s *Server) handleApplyResource(ctx context.Context, req *mcp.CallToolRequest, input ApplyResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateApplyResourceInput(input); err != nil {
		return createErrorResult(err), nil, nil
	}

	// Get the appropriate client
	client, err := s.getClientForContext(input.Context)
	if err != nil {
		return createErrorResult(err), nil, nil
	}

	logrus.WithFields(logrus.Fields{
		"fieldManager": input.FieldManager,
		"force":        input.Force,
	}).Info("Applying resource")

	// Apply the resource
	applyOpts := k8s.ApplyOptions{
		FieldManager: input.FieldManager,
		Force:        input.Force,
	}

	applied, err := client.ApplyFromManifest(ctx, input.Manifest, input.Namespace, applyOpts)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, "", "")), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to apply resource", err)), nil, nil
	}

	// Build response
	response := ApplyResourceOutput{
		Kind:      applied.GetKind(),
		Name:      applied.GetName(),
		Namespace: applied.GetNamespace(),
		Message:   fmt.Sprintf("Successfully applied %s/%s", applied.GetKind(), applied.GetName()),
		Resource:  applied,
		Metadata:  extractMetadataFromUnstructured(applied),
	}

	return createSuccessResult(response), response, nil
}

// handleScaleResource handles the k8s_scale_resource tool
func (s *Server) handleScaleResource(ctx context.Context, req *mcp.CallToolRequest, input ScaleResourceInput) (*mcp.CallToolResult, any, error) {
	// Validate input
	if err := validateScaleResourceInput(input); err != nil {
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
		"replicas":  input.Replicas,
	}).Info("Scaling resource")

	// Get current scale
	currentScale, err := client.GetScale(ctx, input.Kind, input.Namespace, input.Name)
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, input.Name)), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to get current scale", err)), nil, nil
	}

	oldReplicas := currentScale.Spec.Replicas

	// Scale the resource
	err = client.ScaleByKind(ctx, input.Kind, input.Namespace, input.Name, int32(input.Replicas))
	if err != nil {
		if k8sErr, ok := err.(*k8s.K8sError); ok {
			return createErrorResult(convertK8sError(k8sErr, input.Kind, input.Name)), nil, nil
		}
		return createErrorResult(util.NewMCPError(util.ErrCodeInternalServerError, "failed to scale resource", err)), nil, nil
	}

	// Build response
	response := ScaleResourceOutput{
		Kind:        input.Kind,
		Name:        input.Name,
		Namespace:   input.Namespace,
		OldReplicas: oldReplicas,
		NewReplicas: int32(input.Replicas),
		Message:     fmt.Sprintf("Successfully scaled %s/%s from %d to %d replicas", input.Kind, input.Name, oldReplicas, input.Replicas),
	}

	return createSuccessResult(response), response, nil
}

// Validation functions

func validateCreateResourceInput(input CreateResourceInput) error {
	if err := util.ValidateManifest(input.Manifest); err != nil {
		return util.NewInvalidInputError("manifest", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateUpdateResourceInput(input UpdateResourceInput) error {
	if err := util.ValidateManifest(input.Manifest); err != nil {
		return util.NewInvalidInputError("manifest", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateDeleteResourceInput(input DeleteResourceInput) error {
	if err := util.ValidateResourceKind(input.Kind); err != nil {
		return util.NewInvalidInputError("kind", err.Error())
	}

	if err := util.ValidateResourceName(input.Name); err != nil {
		return util.NewInvalidInputError("name", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateGracePeriod(input.GracePeriodSecs); err != nil {
		return util.NewInvalidInputError("gracePeriodSeconds", err.Error())
	}

	if err := util.ValidatePropagationPolicy(input.PropagationPolicy); err != nil {
		return util.NewInvalidInputError("propagationPolicy", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateApplyResourceInput(input ApplyResourceInput) error {
	if err := util.ValidateManifest(input.Manifest); err != nil {
		return util.NewInvalidInputError("manifest", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

func validateScaleResourceInput(input ScaleResourceInput) error {
	if err := util.ValidateResourceKind(input.Kind); err != nil {
		return util.NewInvalidInputError("kind", err.Error())
	}

	// Validate it's a scalable kind
	if input.Kind != "deployment" && input.Kind != "statefulset" && input.Kind != "replicaset" {
		return util.NewInvalidInputError("kind", "must be one of: deployment, statefulset, replicaset")
	}

	if err := util.ValidateResourceName(input.Name); err != nil {
		return util.NewInvalidInputError("name", err.Error())
	}

	if err := util.ValidateNamespace(input.Namespace); err != nil {
		return util.NewInvalidInputError("namespace", err.Error())
	}

	if input.Namespace == "" {
		return util.NewInvalidInputError("namespace", "namespace is required for scale operations")
	}

	if err := util.ValidateReplicas(input.Replicas); err != nil {
		return util.NewInvalidInputError("replicas", err.Error())
	}

	if err := util.ValidateContext(input.Context); err != nil {
		return util.NewInvalidInputError("context", err.Error())
	}

	return nil
}

// Helper to extract metadata from unstructured
func extractMetadataFromUnstructured(resource *unstructured.Unstructured) k8s.ResourceMetadata {
	return k8s.ResourceMetadata{
		Kind:        resource.GetKind(),
		Name:        resource.GetName(),
		Namespace:   resource.GetNamespace(),
		Created:     resource.GetCreationTimestamp().Time,
		Labels:      resource.GetLabels(),
		Annotations: resource.GetAnnotations(),
	}
}
