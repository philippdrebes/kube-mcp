package k8s

import (
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// Helper functions for creating Kubernetes API options

// getOptions returns default Get options
func getOptions() metav1.GetOptions {
	return metav1.GetOptions{}
}

// listOptions converts our ListOptions to Kubernetes ListOptions
func listOptions(opts ListOptions) metav1.ListOptions {
	return metav1.ListOptions{
		LabelSelector: opts.LabelSelector,
		FieldSelector: opts.FieldSelector,
		Limit:         opts.Limit,
		Continue:      opts.Continue,
	}
}

// createOptions returns default Create options
func createOptions() metav1.CreateOptions {
	return metav1.CreateOptions{}
}

// updateOptions returns default Update options
func updateOptions() metav1.UpdateOptions {
	return metav1.UpdateOptions{}
}

// deleteOptions converts our DeleteOptions to Kubernetes DeleteOptions
func deleteOptions(opts DeleteOptions) metav1.DeleteOptions {
	deleteOpts := metav1.DeleteOptions{}

	if opts.GracePeriodSeconds != nil {
		deleteOpts.GracePeriodSeconds = opts.GracePeriodSeconds
	}

	if opts.PropagationPolicy != "" {
		policy := metav1.DeletionPropagation(opts.PropagationPolicy)
		deleteOpts.PropagationPolicy = &policy
	}

	return deleteOpts
}

// patchOptions returns default Patch options
func patchOptions() metav1.PatchOptions {
	return metav1.PatchOptions{}
}

// applyOptions converts our ApplyOptions to Kubernetes ApplyOptions
func applyOptions(opts ApplyOptions) metav1.ApplyOptions {
	applyOpts := metav1.ApplyOptions{
		FieldManager: opts.FieldManager,
	}

	if opts.Force {
		applyOpts.Force = true
	}

	return applyOpts
}

// convertK8sError converts Kubernetes API errors to our custom error types
func convertK8sError(err error) error {
	if err == nil {
		return nil
	}

	if errors.IsNotFound(err) {
		return &K8sError{
			Type:    ErrorTypeNotFound,
			Message: "resource not found",
			Err:     err,
		}
	}

	if errors.IsUnauthorized(err) {
		return &K8sError{
			Type:    ErrorTypeUnauthorized,
			Message: "unauthorized",
			Err:     err,
		}
	}

	if errors.IsForbidden(err) {
		return &K8sError{
			Type:    ErrorTypeForbidden,
			Message: "forbidden",
			Err:     err,
		}
	}

	if errors.IsConflict(err) {
		return &K8sError{
			Type:    ErrorTypeConflict,
			Message: "conflict",
			Err:     err,
		}
	}

	if errors.IsInvalid(err) {
		return &K8sError{
			Type:    ErrorTypeInvalid,
			Message: "invalid",
			Err:     err,
		}
	}

	if errors.IsTimeout(err) {
		return &K8sError{
			Type:    ErrorTypeTimeout,
			Message: "timeout",
			Err:     err,
		}
	}

	return &K8sError{
		Type:    ErrorTypeUnknown,
		Message: "unknown error",
		Err:     err,
	}
}

// PatchType represents the type of patch operation
type PatchType = types.PatchType

const (
	// JSONPatchType is the JSON patch type
	JSONPatchType PatchType = types.JSONPatchType

	// MergePatchType is the merge patch type
	MergePatchType PatchType = types.MergePatchType

	// StrategicMergePatchType is the strategic merge patch type
	StrategicMergePatchType PatchType = types.StrategicMergePatchType

	// ApplyPatchType is the apply patch type (server-side apply)
	ApplyPatchType PatchType = types.ApplyPatchType
)
