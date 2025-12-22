package k8s

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// LogOutput contains the result of a log retrieval operation
type LogOutput struct {
	Logs      string
	Container string
	Pod       string
	Namespace string
}

// EventOutput contains event information
type EventOutput struct {
	Events []EventInfo
	Count  int
}

// GetLogs retrieves logs from a pod container
func (c *Client) GetLogs(ctx context.Context, namespace, podName string, opts LogOptions) (*LogOutput, error) {
	if namespace == "" {
		namespace = "default"
	}

	// Build log options
	podLogOpts := &corev1.PodLogOptions{
		Container:  opts.Container,
		Follow:     opts.Follow,
		Previous:   opts.Previous,
		Timestamps: opts.Timestamps,
	}

	if opts.TailLines != nil {
		podLogOpts.TailLines = opts.TailLines
	}
	if opts.SinceSeconds != nil {
		podLogOpts.SinceSeconds = opts.SinceSeconds
	}
	if opts.LimitBytes != nil {
		podLogOpts.LimitBytes = opts.LimitBytes
	}

	// If container not specified, get the first container from the pod
	if opts.Container == "" {
		pod, err := c.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
		if err != nil {
			return nil, convertK8sError(err)
		}
		if len(pod.Spec.Containers) > 0 {
			opts.Container = pod.Spec.Containers[0].Name
			podLogOpts.Container = opts.Container
		}
	}

	// Get logs
	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, podLogOpts)
	podLogs, err := req.Stream(ctx)
	if err != nil {
		return nil, convertK8sError(err)
	}
	defer podLogs.Close()

	// Read logs
	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, podLogs)
	if err != nil {
		return nil, fmt.Errorf("failed to read logs: %w", err)
	}

	return &LogOutput{
		Logs:      buf.String(),
		Container: opts.Container,
		Pod:       podName,
		Namespace: namespace,
	}, nil
}

// ExecCommand executes a command in a pod container
func (c *Client) ExecCommand(ctx context.Context, namespace, podName string, opts ExecOptions) (*ExecOutput, error) {
	if namespace == "" {
		namespace = "default"
	}

	if len(opts.Command) == 0 {
		return nil, fmt.Errorf("command cannot be empty")
	}

	// If container not specified, get the first container from the pod
	if opts.Container == "" {
		pod, err := c.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
		if err != nil {
			return nil, convertK8sError(err)
		}
		if len(pod.Spec.Containers) > 0 {
			opts.Container = pod.Spec.Containers[0].Name
		} else {
			return nil, fmt.Errorf("pod has no containers")
		}
	}

	// Prepare exec request
	execReq := c.clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: opts.Container,
			Command:   opts.Command,
			Stdin:     opts.Stdin != nil,
			Stdout:    true,
			Stderr:    true,
			TTY:       opts.TTY,
		}, scheme.ParameterCodec)

	// Create executor
	exec, err := remotecommand.NewSPDYExecutor(c.config, "POST", execReq.URL())
	if err != nil {
		return nil, fmt.Errorf("failed to create executor: %w", err)
	}

	// Prepare output buffers
	var stdout, stderr bytes.Buffer
	if opts.Stdout == nil {
		opts.Stdout = &stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = &stderr
	}

	// Execute command
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  opts.Stdin,
		Stdout: opts.Stdout,
		Stderr: opts.Stderr,
		Tty:    opts.TTY,
	})

	// Determine exit code from error
	exitCode := 0
	if err != nil {
		// Try to extract exit code from error
		if strings.Contains(err.Error(), "command terminated with exit code") {
			// Parse exit code if possible
			exitCode = 1 // Default non-zero exit
		} else if err != nil {
			return nil, fmt.Errorf("exec failed: %w", err)
		}
	}

	return &ExecOutput{
		Stdout:    stdout.String(),
		Stderr:    stderr.String(),
		ExitCode:  exitCode,
		Container: opts.Container,
		Pod:       podName,
		Namespace: namespace,
	}, nil
}

// GetEvents retrieves events for a specific resource or namespace
func (c *Client) GetEvents(ctx context.Context, namespace string, opts ListOptions) (*EventOutput, error) {
	if namespace == "" {
		namespace = "default"
	}

	// Build list options
	listOpts := listOptions(opts)

	// Get events
	events, err := c.clientset.CoreV1().Events(namespace).List(ctx, listOpts)
	if err != nil {
		return nil, convertK8sError(err)
	}

	// Convert events to EventInfo
	eventInfos := make([]EventInfo, len(events.Items))
	for i, event := range events.Items {
		eventInfos[i] = EventInfo{
			Type:      event.Type,
			Reason:    event.Reason,
			Message:   event.Message,
			Count:     event.Count,
			FirstSeen: event.FirstTimestamp.Time,
			LastSeen:  event.LastTimestamp.Time,
			Source:    fmt.Sprintf("%s/%s", event.Source.Component, event.Source.Host),
			Object:    fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name),
		}
	}

	return &EventOutput{
		Events: eventInfos,
		Count:  len(eventInfos),
	}, nil
}

// GetEventsForResource retrieves events related to a specific resource
func (c *Client) GetEventsForResource(ctx context.Context, namespace, kind, name string) (*EventOutput, error) {
	if namespace == "" {
		namespace = "default"
	}

	// Use field selector to filter events for the specific resource
	fieldSelector := fmt.Sprintf("involvedObject.kind=%s,involvedObject.name=%s", kind, name)

	return c.GetEvents(ctx, namespace, ListOptions{
		FieldSelector: fieldSelector,
	})
}

// GetPodContainerList returns the list of containers in a pod
func (c *Client) GetPodContainerList(ctx context.Context, namespace, podName string) ([]string, error) {
	if namespace == "" {
		namespace = "default"
	}

	pod, err := c.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, convertK8sError(err)
	}

	containers := make([]string, 0, len(pod.Spec.Containers))
	for _, container := range pod.Spec.Containers {
		containers = append(containers, container.Name)
	}

	return containers, nil
}
