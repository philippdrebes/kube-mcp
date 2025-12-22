package config

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

const (
	// InClusterTokenPath is the default path to the service account token in a pod
	InClusterTokenPath = "/var/run/secrets/kubernetes.io/serviceaccount/token"

	// DefaultKubeconfigPath is the default location of kubeconfig
	DefaultKubeconfigPath = ".kube/config"
)

// AuthType represents the authentication method being used
type AuthType string

const (
	// AuthTypeInCluster indicates in-cluster service account authentication
	AuthTypeInCluster AuthType = "in-cluster"

	// AuthTypeKubeconfig indicates kubeconfig-based authentication
	AuthTypeKubeconfig AuthType = "kubeconfig"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	Type       AuthType
	RestConfig *rest.Config
	Context    string
}

// DetectAuthMethod automatically detects whether to use in-cluster or kubeconfig authentication
func DetectAuthMethod() (AuthType, error) {
	// Check if running in a Kubernetes cluster (service account exists)
	if _, err := os.Stat(InClusterTokenPath); err == nil {
		return AuthTypeInCluster, nil
	}

	// Otherwise, assume kubeconfig authentication
	return AuthTypeKubeconfig, nil
}

// GetInClusterConfig returns the in-cluster REST configuration
func GetInClusterConfig() (*rest.Config, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create in-cluster config: %w", err)
	}
	return config, nil
}

// GetKubeconfigPath returns the path to the kubeconfig file
func GetKubeconfigPath() string {
	// Check KUBECONFIG environment variable first
	if kubeconfig := os.Getenv("KUBECONFIG"); kubeconfig != "" {
		return kubeconfig
	}

	// Fall back to default location
	if home := homedir.HomeDir(); home != "" {
		return filepath.Join(home, DefaultKubeconfigPath)
	}

	return ""
}

// GetKubeconfigConfig returns the REST configuration from kubeconfig
func GetKubeconfigConfig(context string) (*rest.Config, error) {
	kubeconfigPath := GetKubeconfigPath()
	if kubeconfigPath == "" {
		return nil, fmt.Errorf("unable to determine kubeconfig path")
	}

	// Load the kubeconfig file
	loadingRules := &clientcmd.ClientConfigLoadingRules{
		ExplicitPath: kubeconfigPath,
	}

	configOverrides := &clientcmd.ConfigOverrides{}
	if context != "" {
		configOverrides.CurrentContext = context
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		configOverrides,
	)

	config, err := kubeConfig.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create kubeconfig-based config: %w", err)
	}

	return config, nil
}

// GetCurrentContext returns the current context name from kubeconfig
func GetCurrentContext() (string, error) {
	kubeconfigPath := GetKubeconfigPath()
	if kubeconfigPath == "" {
		return "", fmt.Errorf("unable to determine kubeconfig path")
	}

	loadingRules := &clientcmd.ClientConfigLoadingRules{
		ExplicitPath: kubeconfigPath,
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		&clientcmd.ConfigOverrides{},
	)

	rawConfig, err := kubeConfig.RawConfig()
	if err != nil {
		return "", fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	return rawConfig.CurrentContext, nil
}

// ListContexts returns all available context names from kubeconfig
func ListContexts() ([]string, error) {
	kubeconfigPath := GetKubeconfigPath()
	if kubeconfigPath == "" {
		return nil, fmt.Errorf("unable to determine kubeconfig path")
	}

	loadingRules := &clientcmd.ClientConfigLoadingRules{
		ExplicitPath: kubeconfigPath,
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		&clientcmd.ConfigOverrides{},
	)

	rawConfig, err := kubeConfig.RawConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	contexts := make([]string, 0, len(rawConfig.Contexts))
	for contextName := range rawConfig.Contexts {
		contexts = append(contexts, contextName)
	}

	return contexts, nil
}

// BuildRestConfig creates a REST configuration based on the detected authentication method
func BuildRestConfig(context string) (*AuthConfig, error) {
	authType, err := DetectAuthMethod()
	if err != nil {
		return nil, fmt.Errorf("failed to detect auth method: %w", err)
	}

	var config *rest.Config
	var currentContext string

	switch authType {
	case AuthTypeInCluster:
		config, err = GetInClusterConfig()
		if err != nil {
			return nil, err
		}
		currentContext = "in-cluster"

	case AuthTypeKubeconfig:
		config, err = GetKubeconfigConfig(context)
		if err != nil {
			return nil, err
		}

		// Get current context if not specified
		if context == "" {
			currentContext, err = GetCurrentContext()
			if err != nil {
				return nil, err
			}
		} else {
			currentContext = context
		}

	default:
		return nil, fmt.Errorf("unknown auth type: %s", authType)
	}

	return &AuthConfig{
		Type:       authType,
		RestConfig: config,
		Context:    currentContext,
	}, nil
}
