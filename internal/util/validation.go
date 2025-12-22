package util

import (
	"fmt"
	"regexp"
	"strings"
)

// DNS-1123 label validation (used for resource names)
// Must consist of lower case alphanumeric characters or '-',
// start and end with an alphanumeric character
var (
	dns1123LabelRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	dns1123SubdomainRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`)
)

const (
	dns1123LabelMaxLength = 63
	dns1123SubdomainMaxLength = 253
)

// ValidateResourceName validates a Kubernetes resource name (DNS-1123 label)
func ValidateResourceName(name string) error {
	if name == "" {
		return fmt.Errorf("resource name cannot be empty")
	}

	if len(name) > dns1123LabelMaxLength {
		return fmt.Errorf("resource name must be no more than %d characters", dns1123LabelMaxLength)
	}

	if !dns1123LabelRegex.MatchString(name) {
		return fmt.Errorf("resource name must consist of lower case alphanumeric characters or '-', start and end with an alphanumeric character")
	}

	return nil
}

// ValidateNamespace validates a Kubernetes namespace name
func ValidateNamespace(namespace string) error {
	if namespace == "" {
		return nil // empty namespace is valid (means "all namespaces" or cluster-scoped)
	}

	return ValidateResourceName(namespace)
}

// ValidateResourceKind validates a Kubernetes resource kind
func ValidateResourceKind(kind string) error {
	if kind == "" {
		return fmt.Errorf("resource kind cannot be empty")
	}

	// Kind names should be alphanumeric and can contain uppercase
	if !regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*$`).MatchString(kind) {
		return fmt.Errorf("invalid resource kind: must start with a letter and contain only alphanumeric characters")
	}

	return nil
}

// ValidateLabelSelector validates a Kubernetes label selector
func ValidateLabelSelector(selector string) error {
	if selector == "" {
		return nil // empty selector is valid
	}

	// Basic validation - a more complete implementation would parse the full selector syntax
	// This checks for common patterns like "key=value" or "key in (value1,value2)"
	// For now, we'll do basic validation
	parts := strings.Split(selector, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("empty label selector part")
		}

		// Check if it contains valid operators
		if !strings.Contains(part, "=") &&
		   !strings.Contains(part, "==") &&
		   !strings.Contains(part, "!=") &&
		   !strings.Contains(part, " in ") &&
		   !strings.Contains(part, " notin ") {
			// Might be a simple key selector
			if !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`).MatchString(part) {
				return fmt.Errorf("invalid label selector: %s", part)
			}
		}
	}

	return nil
}

// ValidateFieldSelector validates a Kubernetes field selector
func ValidateFieldSelector(selector string) error {
	if selector == "" {
		return nil // empty selector is valid
	}

	// Basic validation for field selectors
	// Common patterns: "metadata.name=foo", "status.phase=Running"
	parts := strings.Split(selector, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("empty field selector part")
		}

		// Check if it contains valid operators (=, ==, !=)
		if !strings.Contains(part, "=") && !strings.Contains(part, "==") && !strings.Contains(part, "!=") {
			return fmt.Errorf("invalid field selector: %s (must contain an operator)", part)
		}
	}

	return nil
}

// ValidateLimit validates a list limit parameter
func ValidateLimit(limit int, maxLimit int) error {
	if limit < 0 {
		return fmt.Errorf("limit must be non-negative, got %d", limit)
	}

	if limit > maxLimit {
		return fmt.Errorf("limit exceeds maximum allowed value of %d", maxLimit)
	}

	return nil
}

// ValidateManifest validates a YAML/JSON manifest string
func ValidateManifest(manifest string) error {
	if manifest == "" {
		return fmt.Errorf("manifest cannot be empty")
	}

	// Basic validation - check if it's not just whitespace
	if strings.TrimSpace(manifest) == "" {
		return fmt.Errorf("manifest cannot be empty or only whitespace")
	}

	return nil
}

// ValidateContext validates a Kubernetes context name
func ValidateContext(context string) error {
	if context == "" {
		return nil // empty context means use current/default
	}

	// Context names can contain a wider range of characters
	if len(context) > 253 {
		return fmt.Errorf("context name must be no more than 253 characters")
	}

	return nil
}

// ValidateGracePeriod validates a grace period in seconds
func ValidateGracePeriod(seconds *int64) error {
	if seconds == nil {
		return nil // nil means use default
	}

	if *seconds < 0 {
		return fmt.Errorf("grace period must be non-negative, got %d", *seconds)
	}

	if *seconds > 31536000 { // 1 year in seconds
		return fmt.Errorf("grace period is unreasonably large: %d seconds", *seconds)
	}

	return nil
}

// ValidatePropagationPolicy validates a deletion propagation policy
func ValidatePropagationPolicy(policy string) error {
	if policy == "" {
		return nil // empty means use default
	}

	validPolicies := map[string]bool{
		"Foreground": true,
		"Background": true,
		"Orphan":     true,
	}

	if !validPolicies[policy] {
		return fmt.Errorf("invalid propagation policy: %s (must be Foreground, Background, or Orphan)", policy)
	}

	return nil
}

// ValidateReplicas validates a replica count for scaling
func ValidateReplicas(replicas int) error {
	if replicas < 0 {
		return fmt.Errorf("replicas must be non-negative, got %d", replicas)
	}

	if replicas > 10000 {
		return fmt.Errorf("replicas count is unreasonably large: %d", replicas)
	}

	return nil
}

// ValidatePodName validates a pod name
func ValidatePodName(name string) error {
	return ValidateResourceName(name)
}

// ValidateContainerName validates a container name
func ValidateContainerName(name string) error {
	if name == "" {
		return nil // empty is valid for single-container pods
	}

	return ValidateResourceName(name)
}

// ValidateCommand validates an exec command
func ValidateCommand(command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("command cannot be empty")
	}

	if command[0] == "" {
		return fmt.Errorf("command executable cannot be empty")
	}

	return nil
}

// SanitizeInput sanitizes user input by trimming whitespace
func SanitizeInput(input string) string {
	return strings.TrimSpace(input)
}
