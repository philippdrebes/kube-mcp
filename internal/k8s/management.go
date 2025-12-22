package k8s

import (
	"context"
	"fmt"

	autoscalingv1 "k8s.io/api/autoscaling/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"
)

// CreateFromManifest creates a Kubernetes resource from a YAML or JSON manifest
func (c *Client) CreateFromManifest(ctx context.Context, manifest string, namespace string, dryRun bool) (*unstructured.Unstructured, error) {
	// Parse the manifest
	resource := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &resource.Object); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	// Override namespace if provided
	if namespace != "" {
		resource.SetNamespace(namespace)
	}

	// Get GVR from the resource
	gvr, err := c.getGVRFromResource(resource)
	if err != nil {
		return nil, err
	}

	// Prepare create options
	createOpts := metav1.CreateOptions{}
	if dryRun {
		createOpts.DryRun = []string{metav1.DryRunAll}
	}

	// Create the resource
	var created *unstructured.Unstructured
	if resource.GetNamespace() != "" {
		created, err = c.dynamic.Resource(gvr).Namespace(resource.GetNamespace()).Create(ctx, resource, createOpts)
	} else {
		created, err = c.dynamic.Resource(gvr).Create(ctx, resource, createOpts)
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	return created, nil
}

// UpdateFromManifest updates a Kubernetes resource from a YAML or JSON manifest
func (c *Client) UpdateFromManifest(ctx context.Context, manifest string, namespace string, dryRun bool) (*unstructured.Unstructured, error) {
	// Parse the manifest
	resource := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &resource.Object); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	// Override namespace if provided
	if namespace != "" {
		resource.SetNamespace(namespace)
	}

	// Get GVR from the resource
	gvr, err := c.getGVRFromResource(resource)
	if err != nil {
		return nil, err
	}

	// Prepare update options
	updateOpts := metav1.UpdateOptions{}
	if dryRun {
		updateOpts.DryRun = []string{metav1.DryRunAll}
	}

	// Update the resource
	var updated *unstructured.Unstructured
	if resource.GetNamespace() != "" {
		updated, err = c.dynamic.Resource(gvr).Namespace(resource.GetNamespace()).Update(ctx, resource, updateOpts)
	} else {
		updated, err = c.dynamic.Resource(gvr).Update(ctx, resource, updateOpts)
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	return updated, nil
}

// ApplyFromManifest applies a Kubernetes resource using server-side apply
func (c *Client) ApplyFromManifest(ctx context.Context, manifest string, namespace string, opts ApplyOptions) (*unstructured.Unstructured, error) {
	// Parse the manifest
	resource := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &resource.Object); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	// Override namespace if provided
	if namespace != "" {
		resource.SetNamespace(namespace)
	}

	// Get GVR from the resource
	gvr, err := c.getGVRFromResource(resource)
	if err != nil {
		return nil, err
	}

	// Set default field manager if not provided
	if opts.FieldManager == "" {
		opts.FieldManager = "kube-mcp"
	}

	// Convert to JSON for apply
	data, err := resource.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to marshal resource: %w", err)
	}

	// Prepare patch options for server-side apply
	patchOpts := metav1.PatchOptions{
		FieldManager: opts.FieldManager,
	}
	if opts.Force {
		patchOpts.Force = &opts.Force
	}

	// Apply the resource
	var applied *unstructured.Unstructured
	if resource.GetNamespace() != "" {
		applied, err = c.dynamic.Resource(gvr).Namespace(resource.GetNamespace()).
			Patch(ctx, resource.GetName(), ApplyPatchType, data, patchOpts)
	} else {
		applied, err = c.dynamic.Resource(gvr).
			Patch(ctx, resource.GetName(), ApplyPatchType, data, patchOpts)
	}

	if err != nil {
		return nil, convertK8sError(err)
	}

	return applied, nil
}

// Scale scales a deployment, statefulset, or replicaset to the specified number of replicas
func (c *Client) Scale(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, replicas int32) error {
	// Get the scale subresource
	scale, err := c.clientset.AppsV1().Deployments(namespace).GetScale(ctx, name, metav1.GetOptions{})
	if err != nil {
		// Try statefulset if deployment fails
		scale, err = c.clientset.AppsV1().StatefulSets(namespace).GetScale(ctx, name, metav1.GetOptions{})
		if err != nil {
			// Try replicaset if statefulset fails
			scale, err = c.clientset.AppsV1().ReplicaSets(namespace).GetScale(ctx, name, metav1.GetOptions{})
			if err != nil {
				return convertK8sError(err)
			}
			// Update replicaset scale
			scale.Spec.Replicas = replicas
			_, err = c.clientset.AppsV1().ReplicaSets(namespace).UpdateScale(ctx, name, scale, metav1.UpdateOptions{})
			return convertK8sError(err)
		}
		// Update statefulset scale
		scale.Spec.Replicas = replicas
		_, err = c.clientset.AppsV1().StatefulSets(namespace).UpdateScale(ctx, name, scale, metav1.UpdateOptions{})
		return convertK8sError(err)
	}

	// Update deployment scale
	scale.Spec.Replicas = replicas
	_, err = c.clientset.AppsV1().Deployments(namespace).UpdateScale(ctx, name, scale, metav1.UpdateOptions{})
	return convertK8sError(err)
}

// ScaleByKind scales a resource by its kind
func (c *Client) ScaleByKind(ctx context.Context, kind, namespace, name string, replicas int32) error {
	gvr, err := c.GetGVRForKind(ctx, kind)
	if err != nil {
		return err
	}

	return c.Scale(ctx, gvr, namespace, name, replicas)
}

// PatchResource patches a resource using JSON patch, merge patch, or strategic merge patch
func (c *Client) PatchResourceWithType(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, patchData []byte, patchType PatchType) (*unstructured.Unstructured, error) {
	return c.PatchResource(ctx, gvr, namespace, name, patchData, patchType)
}

// getGVRFromResource extracts GroupVersionResource from an unstructured resource
func (c *Client) getGVRFromResource(resource *unstructured.Unstructured) (schema.GroupVersionResource, error) {
	gvk := resource.GroupVersionKind()

	if gvk.Kind == "" {
		return schema.GroupVersionResource{}, fmt.Errorf("resource kind is empty")
	}

	// Try to get GVR from API discovery
	_, apiResourceLists, err := c.discovery.ServerGroupsAndResources()
	if err != nil {
		// If discovery fails, try static mapping
		return c.GetGVRForKind(context.Background(), gvk.Kind)
	}

	// Search for the kind in API resources
	for _, apiResourceList := range apiResourceLists {
		gv, err := schema.ParseGroupVersion(apiResourceList.GroupVersion)
		if err != nil {
			continue
		}

		// Match group and version
		if gv.Group == gvk.Group && gv.Version == gvk.Version {
			for _, apiResource := range apiResourceList.APIResources {
				if apiResource.Kind == gvk.Kind {
					return schema.GroupVersionResource{
						Group:    gv.Group,
						Version:  gv.Version,
						Resource: apiResource.Name,
					}, nil
				}
			}
		}
	}

	// Fallback to static mapping if not found in discovery
	return c.GetGVRForKind(context.Background(), gvk.Kind)
}

// ValidateManifest validates a manifest without creating the resource
func (c *Client) ValidateManifest(manifest string) error {
	resource := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &resource.Object); err != nil {
		return fmt.Errorf("invalid YAML/JSON: %w", err)
	}

	if resource.GetKind() == "" {
		return fmt.Errorf("manifest missing 'kind' field")
	}

	if resource.GetName() == "" && resource.GetGenerateName() == "" {
		return fmt.Errorf("manifest missing 'metadata.name' or 'metadata.generateName'")
	}

	if resource.GetAPIVersion() == "" {
		return fmt.Errorf("manifest missing 'apiVersion' field")
	}

	return nil
}

// GetScale returns the current scale of a scalable resource
func (c *Client) GetScale(ctx context.Context, kind, namespace, name string) (*autoscalingv1.Scale, error) {
	switch kind {
	case "deployment":
		return c.clientset.AppsV1().Deployments(namespace).GetScale(ctx, name, metav1.GetOptions{})
	case "statefulset":
		return c.clientset.AppsV1().StatefulSets(namespace).GetScale(ctx, name, metav1.GetOptions{})
	case "replicaset":
		return c.clientset.AppsV1().ReplicaSets(namespace).GetScale(ctx, name, metav1.GetOptions{})
	default:
		return nil, fmt.Errorf("resource kind '%s' is not scalable (must be deployment, statefulset, or replicaset)", kind)
	}
}
