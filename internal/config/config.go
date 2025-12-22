package config

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/sirupsen/logrus"
	"k8s.io/client-go/rest"
)

// ServerConfig holds the configuration for the MCP server
type ServerConfig struct {
	// LogLevel is the logging level (debug, info, warn, error)
	LogLevel string

	// Transport is the MCP transport type (stdio, http)
	Transport string

	// HTTPAddr is the address for HTTP transport (if enabled)
	HTTPAddr string

	// DefaultContext is the default Kubernetes context to use
	DefaultContext string

	// DefaultNamespace is the default namespace for operations
	DefaultNamespace string

	// MaxListLimit is the maximum number of resources to return in a list operation
	MaxListLimit int

	// mu protects concurrent access to configuration
	mu sync.RWMutex

	// currentContext tracks the active Kubernetes context
	currentContext string

	// authConfig holds authentication configuration
	authConfig *AuthConfig

	// restConfigs caches REST configurations per context
	restConfigs map[string]*rest.Config
}

// DefaultConfig returns a new ServerConfig with default values
func DefaultConfig() *ServerConfig {
	return &ServerConfig{
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		Transport:        getEnv("MCP_TRANSPORT", "stdio"),
		HTTPAddr:         getEnv("HTTP_ADDR", ":8080"),
		DefaultNamespace: getEnv("DEFAULT_NAMESPACE", "default"),
		MaxListLimit:     getEnvAsInt("MAX_LIST_LIMIT", 100),
		restConfigs:      make(map[string]*rest.Config),
	}
}

// Initialize sets up the server configuration
func (c *ServerConfig) Initialize() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Setup logging
	level, err := logrus.ParseLevel(c.LogLevel)
	if err != nil {
		return fmt.Errorf("invalid log level %s: %w", c.LogLevel, err)
	}
	logrus.SetLevel(level)

	// Build initial REST config
	authConfig, err := BuildRestConfig(c.DefaultContext)
	if err != nil {
		return fmt.Errorf("failed to build REST config: %w", err)
	}

	c.authConfig = authConfig
	c.currentContext = authConfig.Context
	c.restConfigs[c.currentContext] = authConfig.RestConfig

	logrus.WithFields(logrus.Fields{
		"auth_type": authConfig.Type,
		"context":   c.currentContext,
	}).Info("Configuration initialized")

	return nil
}

// GetRestConfig returns the REST configuration for the specified context
// If context is empty, returns the configuration for the current context
func (c *ServerConfig) GetRestConfig(context string) (*rest.Config, error) {
	c.mu.RLock()
	if context == "" {
		context = c.currentContext
	}

	// Check if we already have this config cached
	if config, ok := c.restConfigs[context]; ok {
		c.mu.RUnlock()
		return config, nil
	}
	c.mu.RUnlock()

	// Need to build config for this context
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check after acquiring write lock
	if config, ok := c.restConfigs[context]; ok {
		return config, nil
	}

	// Build new config for this context
	authConfig, err := BuildRestConfig(context)
	if err != nil {
		return nil, fmt.Errorf("failed to build REST config for context %s: %w", context, err)
	}

	c.restConfigs[context] = authConfig.RestConfig
	return authConfig.RestConfig, nil
}

// GetCurrentContext returns the current Kubernetes context
func (c *ServerConfig) GetCurrentContext() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.currentContext
}

// SetCurrentContext switches the current Kubernetes context
func (c *ServerConfig) SetCurrentContext(context string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Validate that the context exists
	if c.authConfig.Type == AuthTypeInCluster {
		return fmt.Errorf("cannot switch contexts when using in-cluster authentication")
	}

	// Try to build config for this context to validate it exists
	authConfig, err := BuildRestConfig(context)
	if err != nil {
		return fmt.Errorf("failed to switch to context %s: %w", context, err)
	}

	c.currentContext = context
	c.restConfigs[context] = authConfig.RestConfig

	logrus.WithField("context", context).Info("Switched Kubernetes context")
	return nil
}

// GetAuthType returns the current authentication type
func (c *ServerConfig) GetAuthType() AuthType {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.authConfig != nil {
		return c.authConfig.Type
	}
	return ""
}

// GetDefaultNamespace returns the default namespace
func (c *ServerConfig) GetDefaultNamespace() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.DefaultNamespace
}

// GetMaxListLimit returns the maximum list limit
func (c *ServerConfig) GetMaxListLimit() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.MaxListLimit
}

// ListContexts returns the list of available kubeconfig contexts
func (c *ServerConfig) ListContexts() ([]string, error) {
	return ListContexts()
}

// Validate validates the server configuration
func (c *ServerConfig) Validate() error {
	if c.Transport != "stdio" && c.Transport != "http" {
		return fmt.Errorf("invalid transport: %s (must be stdio or http)", c.Transport)
	}

	if c.MaxListLimit <= 0 {
		return fmt.Errorf("max list limit must be positive, got %d", c.MaxListLimit)
	}

	return nil
}

// Helper functions

// getEnv returns the value of an environment variable or a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt returns the value of an environment variable as an integer or a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
