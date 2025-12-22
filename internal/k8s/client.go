package k8s

import (
	"context"
	"fmt"
	"sync"

	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// Client wraps the Kubernetes clients and provides a unified interface
type Client struct {
	// clientset is the typed Kubernetes client
	clientset *kubernetes.Clientset

	// dynamic is the dynamic client for CRDs and unstructured resources
	dynamic dynamic.Interface

	// discovery is the discovery client for API resource discovery
	discovery discovery.DiscoveryInterface

	// config is the REST configuration
	config *rest.Config

	// context is the Kubernetes context name
	context string

	// mu protects concurrent access
	mu sync.RWMutex

	// resourceCache caches discovered API resources
	resourceCache map[string]schema.GroupVersionResource
}

// NewClient creates a new Kubernetes client from a REST configuration
func NewClient(config *rest.Config, context string) (*Client, error) {
	if config == nil {
		return nil, fmt.Errorf("REST config cannot be nil")
	}

	// Create typed clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %w", err)
	}

	// Create dynamic client
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	// Create discovery client
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create discovery client: %w", err)
	}

	client := &Client{
		clientset:     clientset,
		dynamic:       dynamicClient,
		discovery:     discoveryClient,
		config:        config,
		context:       context,
		resourceCache: make(map[string]schema.GroupVersionResource),
	}

	logrus.WithFields(logrus.Fields{
		"context": context,
	}).Info("Kubernetes client initialized")

	return client, nil
}

// GetClientset returns the typed Kubernetes clientset
func (c *Client) GetClientset() *kubernetes.Clientset {
	return c.clientset
}

// GetDynamicClient returns the dynamic client
func (c *Client) GetDynamicClient() dynamic.Interface {
	return c.dynamic
}

// GetDiscoveryClient returns the discovery client
func (c *Client) GetDiscoveryClient() discovery.DiscoveryInterface {
	return c.discovery
}

// GetContext returns the current context name
func (c *Client) GetContext() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.context
}

// GetServerVersion returns the Kubernetes server version
func (c *Client) GetServerVersion(ctx context.Context) (string, error) {
	version, err := c.discovery.ServerVersion()
	if err != nil {
		return "", fmt.Errorf("failed to get server version: %w", err)
	}
	return version.String(), nil
}

// GetGVRForKind returns the GroupVersionResource for a given resource kind
// It first checks the cache, then static mapping, and finally uses API discovery
func (c *Client) GetGVRForKind(ctx context.Context, kind string) (schema.GroupVersionResource, error) {
	c.mu.RLock()
	if gvr, ok := c.resourceCache[kind]; ok {
		c.mu.RUnlock()
		return gvr, nil
	}
	c.mu.RUnlock()

	// Try static mapping first (from types.go)
	gvr, err := GetGVR(kind)
	if err == nil {
		c.mu.Lock()
		c.resourceCache[kind] = gvr
		c.mu.Unlock()
		return gvr, nil
	}

	// Fall back to API discovery
	gvr, err = c.discoverGVR(ctx, kind)
	if err != nil {
		return schema.GroupVersionResource{}, fmt.Errorf("failed to discover GVR for kind %s: %w", kind, err)
	}

	c.mu.Lock()
	c.resourceCache[kind] = gvr
	c.mu.Unlock()

	return gvr, nil
}

// discoverGVR uses API discovery to find the GVR for a resource kind
func (c *Client) discoverGVR(ctx context.Context, kind string) (schema.GroupVersionResource, error) {
	// Get all API resources
	_, apiResourceLists, err := c.discovery.ServerGroupsAndResources()
	if err != nil {
		return schema.GroupVersionResource{}, fmt.Errorf("failed to discover API resources: %w", err)
	}

	// Search for the kind in API resources
	for _, apiResourceList := range apiResourceLists {
		gv, err := schema.ParseGroupVersion(apiResourceList.GroupVersion)
		if err != nil {
			continue
		}

		for _, apiResource := range apiResourceList.APIResources {
			if apiResource.Kind == kind {
				return schema.GroupVersionResource{
					Group:    gv.Group,
					Version:  gv.Version,
					Resource: apiResource.Name,
				}, nil
			}
		}
	}

	return schema.GroupVersionResource{}, fmt.Errorf("resource kind %s not found in API discovery", kind)
}

// GetResource retrieves a single resource using the dynamic client
func (c *Client) GetResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string) (*unstructured.Unstructured, error) {
	var resource *unstructured.Unstructured
	var err error

	if namespace != "" {
		resource, err = c.dynamic.Resource(gvr).Namespace(namespace).Get(ctx, name, getOptions())
	} else {
		resource, err = c.dynamic.Resource(gvr).Get(ctx, name, getOptions())
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	return resource, nil
}

// ListResources retrieves multiple resources using the dynamic client
func (c *Client) ListResources(ctx context.Context, gvr schema.GroupVersionResource, opts ListOptions) (*unstructured.UnstructuredList, error) {
	listOpts := listOptions(opts)

	var list *unstructured.UnstructuredList
	var err error

	if opts.Namespace != "" {
		list, err = c.dynamic.Resource(gvr).Namespace(opts.Namespace).List(ctx, listOpts)
	} else {
		list, err = c.dynamic.Resource(gvr).List(ctx, listOpts)
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	return list, nil
}

// CreateResource creates a new resource
func (c *Client) CreateResource(ctx context.Context, gvr schema.GroupVersionResource, resource *unstructured.Unstructured, namespace string) (*unstructured.Unstructured, error) {
	var created *unstructured.Unstructured
	var err error

	if namespace != "" {
		created, err = c.dynamic.Resource(gvr).Namespace(namespace).Create(ctx, resource, createOptions())
	} else {
		created, err = c.dynamic.Resource(gvr).Create(ctx, resource, createOptions())
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	logrus.WithFields(logrus.Fields{
		"gvr":       gvr.String(),
		"namespace": namespace,
		"name":      resource.GetName(),
	}).Info("Resource created")

	return created, nil
}

// UpdateResource updates an existing resource
func (c *Client) UpdateResource(ctx context.Context, gvr schema.GroupVersionResource, resource *unstructured.Unstructured, namespace string) (*unstructured.Unstructured, error) {
	var updated *unstructured.Unstructured
	var err error

	if namespace != "" {
		updated, err = c.dynamic.Resource(gvr).Namespace(namespace).Update(ctx, resource, updateOptions())
	} else {
		updated, err = c.dynamic.Resource(gvr).Update(ctx, resource, updateOptions())
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	logrus.WithFields(logrus.Fields{
		"gvr":       gvr.String(),
		"namespace": namespace,
		"name":      resource.GetName(),
	}).Info("Resource updated")

	return updated, nil
}

// DeleteResource deletes a resource
func (c *Client) DeleteResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, opts DeleteOptions) error {
	deleteOpts := deleteOptions(opts)

	var err error
	if namespace != "" {
		err = c.dynamic.Resource(gvr).Namespace(namespace).Delete(ctx, name, deleteOpts)
	} else {
		err = c.dynamic.Resource(gvr).Delete(ctx, name, deleteOpts)
	}

	if err != nil {
		return convertK8sError(err)
	}

	logrus.WithFields(logrus.Fields{
		"gvr":       gvr.String(),
		"namespace": namespace,
		"name":      name,
	}).Info("Resource deleted")

	return nil
}

// PatchResource patches a resource
func (c *Client) PatchResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, patchData []byte, patchType PatchType) (*unstructured.Unstructured, error) {
	var patched *unstructured.Unstructured
	var err error

	if namespace != "" {
		patched, err = c.dynamic.Resource(gvr).Namespace(namespace).Patch(ctx, name, patchType, patchData, patchOptions())
	} else {
		patched, err = c.dynamic.Resource(gvr).Patch(ctx, name, patchType, patchData, patchOptions())
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	logrus.WithFields(logrus.Fields{
		"gvr":       gvr.String(),
		"namespace": namespace,
		"name":      name,
	}).Info("Resource patched")

	return patched, nil
}
