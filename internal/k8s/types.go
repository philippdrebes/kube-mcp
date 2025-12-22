package k8s

import (
	"context"
	"io"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// ResourceIdentifier uniquely identifies a Kubernetes resource
type ResourceIdentifier struct {
	Kind      string
	Namespace string
	Name      string
	Group     string
	Version   string
}

// ListOptions contains options for listing resources
type ListOptions struct {
	Namespace     string
	LabelSelector string
	FieldSelector string
	Limit         int64
	Continue      string
}

// DeleteOptions contains options for deleting resources
type DeleteOptions struct {
	GracePeriodSeconds *int64
	PropagationPolicy  string
}

// ApplyOptions contains options for server-side apply
type ApplyOptions struct {
	FieldManager string
	Force        bool
}

// ResourceGetter defines the interface for getting Kubernetes resources
type ResourceGetter interface {
	// Get retrieves a single resource by identifier
	Get(ctx context.Context, id ResourceIdentifier) (*unstructured.Unstructured, error)

	// List retrieves multiple resources based on options
	List(ctx context.Context, gvr schema.GroupVersionResource, opts ListOptions) (*unstructured.UnstructuredList, error)
}

// ResourceManager defines the interface for managing Kubernetes resources
type ResourceManager interface {
	// Create creates a new resource
	Create(ctx context.Context, resource *unstructured.Unstructured, namespace string) (*unstructured.Unstructured, error)

	// Update updates an existing resource
	Update(ctx context.Context, resource *unstructured.Unstructured, namespace string) (*unstructured.Unstructured, error)

	// Delete deletes a resource
	Delete(ctx context.Context, id ResourceIdentifier, opts DeleteOptions) error

	// Apply performs server-side apply
	Apply(ctx context.Context, resource *unstructured.Unstructured, namespace string, opts ApplyOptions) (*unstructured.Unstructured, error)

	// Patch patches a resource
	Patch(ctx context.Context, id ResourceIdentifier, patchData []byte, patchType string) (*unstructured.Unstructured, error)
}

// ScaleManager defines the interface for scaling resources
type ScaleManager interface {
	// Scale scales a resource to the specified number of replicas
	Scale(ctx context.Context, id ResourceIdentifier, replicas int32) error
}

// LogOptions contains options for retrieving pod logs
type LogOptions struct {
	Container    string
	Previous     bool
	TailLines    *int64
	SinceSeconds *int64
	LimitBytes   *int64
	Timestamps   bool
	Follow       bool
}

// ExecOptions contains options for executing commands in containers
type ExecOptions struct {
	Container string
	Command   []string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	TTY       bool
}

// ExecOutput contains the result of command execution
type ExecOutput struct {
	Stdout    string
	Stderr    string
	ExitCode  int
	Container string
	Pod       string
	Namespace string
}

// EventOptions contains options for retrieving events
type EventOptions struct {
	Namespace     string
	FieldSelector string
	Limit         int
}

// NodeInfo represents information about a Kubernetes node
type NodeInfo struct {
	Name              string
	Status            string
	Roles             []string
	Age               string
	Version           string
	InternalIP        string
	ExternalIP        string
	OSImage           string
	KernelVersion     string
	ContainerRuntime  string
	Allocatable       map[string]string
	Capacity          map[string]string
	Conditions        []NodeCondition
}

// NodeCondition represents a node condition
type NodeCondition struct {
	Type    string
	Status  string
	Reason  string
	Message string
}

// ClusterInfo represents information about the Kubernetes cluster
type ClusterInfo struct {
	Name           string
	ServerVersion  string
	ServerURL      string
	CurrentContext string
	Namespaces     int
	Nodes          int
	APIGroups      []string
}

// ContextInfo represents information about a kubeconfig context
type ContextInfo struct {
	Name      string
	Cluster   string
	User      string
	Namespace string
	IsCurrent bool
}

// ResourceKind represents a Kubernetes resource kind
type ResourceKind struct {
	Kind       string
	Group      string
	Version    string
	Namespaced bool
}

// Common GroupVersionResource helpers

// GetGVR returns the GroupVersionResource for a given resource kind
func GetGVR(kind string) (schema.GroupVersionResource, error) {
	// This is a simplified mapping. In a real implementation,
	// you would use API discovery to dynamically determine GVRs
	gvrMap := map[string]schema.GroupVersionResource{
		// Core resources
		"pod":                   {Group: "", Version: "v1", Resource: "pods"},
		"service":               {Group: "", Version: "v1", Resource: "services"},
		"configmap":             {Group: "", Version: "v1", Resource: "configmaps"},
		"secret":                {Group: "", Version: "v1", Resource: "secrets"},
		"namespace":             {Group: "", Version: "v1", Resource: "namespaces"},
		"node":                  {Group: "", Version: "v1", Resource: "nodes"},
		"persistentvolume":      {Group: "", Version: "v1", Resource: "persistentvolumes"},
		"persistentvolumeclaim": {Group: "", Version: "v1", Resource: "persistentvolumeclaims"},
		"serviceaccount":        {Group: "", Version: "v1", Resource: "serviceaccounts"},
		"event":                 {Group: "", Version: "v1", Resource: "events"},

		// Apps resources
		"deployment":  {Group: "apps", Version: "v1", Resource: "deployments"},
		"daemonset":   {Group: "apps", Version: "v1", Resource: "daemonsets"},
		"statefulset": {Group: "apps", Version: "v1", Resource: "statefulsets"},
		"replicaset":  {Group: "apps", Version: "v1", Resource: "replicasets"},

		// Batch resources
		"job":     {Group: "batch", Version: "v1", Resource: "jobs"},
		"cronjob": {Group: "batch", Version: "v1", Resource: "cronjobs"},

		// Networking resources
		"ingress":       {Group: "networking.k8s.io", Version: "v1", Resource: "ingresses"},
		"networkpolicy": {Group: "networking.k8s.io", Version: "v1", Resource: "networkpolicies"},

		// RBAC resources
		"role":               {Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "roles"},
		"rolebinding":        {Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "rolebindings"},
		"clusterrole":        {Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "clusterroles"},
		"clusterrolebinding": {Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "clusterrolebindings"},

		// Storage resources
		"storageclass": {Group: "storage.k8s.io", Version: "v1", Resource: "storageclasses"},

		// Autoscaling resources
		"horizontalpodautoscaler": {Group: "autoscaling", Version: "v2", Resource: "horizontalpodautoscalers"},
	}

	gvr, ok := gvrMap[kind]
	if !ok {
		// Return a generic GVR - the caller will need to handle this
		return schema.GroupVersionResource{}, ErrUnknownResourceKind
	}

	return gvr, nil
}

// IsNamespaced returns whether a resource kind is namespaced
func IsNamespaced(kind string) bool {
	clusterScoped := map[string]bool{
		"namespace":             true,
		"node":                  true,
		"persistentvolume":      true,
		"clusterrole":           true,
		"clusterrolebinding":    true,
		"storageclass":          true,
	}

	return !clusterScoped[kind]
}

// Errors

var (
	// ErrUnknownResourceKind is returned when a resource kind is not recognized
	ErrUnknownResourceKind = &K8sError{
		Type:    ErrorTypeUnknown,
		Message: "unknown resource kind",
	}

	// ErrResourceNotFound is returned when a resource is not found
	ErrResourceNotFound = &K8sError{
		Type:    ErrorTypeNotFound,
		Message: "resource not found",
	}

	// ErrUnauthorized is returned when access is unauthorized
	ErrUnauthorized = &K8sError{
		Type:    ErrorTypeUnauthorized,
		Message: "unauthorized",
	}

	// ErrForbidden is returned when access is forbidden
	ErrForbidden = &K8sError{
		Type:    ErrorTypeForbidden,
		Message: "forbidden",
	}
)

// ErrorType represents the type of Kubernetes error
type ErrorType string

const (
	// ErrorTypeUnknown represents an unknown error
	ErrorTypeUnknown ErrorType = "unknown"

	// ErrorTypeNotFound represents a not found error
	ErrorTypeNotFound ErrorType = "not_found"

	// ErrorTypeUnauthorized represents an unauthorized error
	ErrorTypeUnauthorized ErrorType = "unauthorized"

	// ErrorTypeForbidden represents a forbidden error
	ErrorTypeForbidden ErrorType = "forbidden"

	// ErrorTypeConflict represents a conflict error
	ErrorTypeConflict ErrorType = "conflict"

	// ErrorTypeInvalid represents an invalid input error
	ErrorTypeInvalid ErrorType = "invalid"

	// ErrorTypeTimeout represents a timeout error
	ErrorTypeTimeout ErrorType = "timeout"
)

// K8sError represents a Kubernetes-specific error
type K8sError struct {
	Type    ErrorType
	Message string
	Err     error
}

// Error implements the error interface
func (e *K8sError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap implements error unwrapping
func (e *K8sError) Unwrap() error {
	return e.Err
}
