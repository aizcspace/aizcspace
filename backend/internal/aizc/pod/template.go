// Package pod provides pod templates for AIZC
package pod

import (
	"fmt"

	"gaas-platform/backend/internal/aizc/types"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TemplateType represents the type of pod template
type TemplateType string

const (
	// TemplateTypeStandard is the standard template for general use
	TemplateTypeStandard TemplateType = "standard"
	// TemplateTypeHighMemory is for memory-intensive tasks
	TemplateTypeHighMemory TemplateType = "high-memory"
	// TemplateTypeHighCPU is for CPU-intensive tasks
	TemplateTypeHighCPU TemplateType = "high-cpu"
	// TemplateTypeGPU is for GPU-accelerated tasks
	TemplateTypeGPU TemplateType = "gpu"
	// TemplateTypeMinimal is a minimal resource template
	TemplateTypeMinimal TemplateType = "minimal"
)

// Template represents a pod template
type Template struct {
	Type        TemplateType           `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Image       string                 `json:"image"`
	Resources   types.ResourceRequirements `json:"resources"`
	Env         map[string]string      `json:"env,omitempty"`
	Labels      map[string]string      `json:"labels,omitempty"`
}

// TemplateRegistry manages pod templates
type TemplateRegistry struct {
	templates map[TemplateType]*Template
}

// NewTemplateRegistry creates a new template registry
func NewTemplateRegistry() *TemplateRegistry {
	registry := &TemplateRegistry{
		templates: make(map[TemplateType]*Template),
	}
	registry.registerDefaultTemplates()
	return registry
}

// registerDefaultTemplates registers the default templates
func (r *TemplateRegistry) registerDefaultTemplates() {
	// Standard template
	r.Register(&Template{
		Type:        TemplateTypeStandard,
		Name:        "AIZC Standard",
		Description: "Standard AIZC pod template for general use",
		Image:       "gaas/aizc-runtime:latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "1",
			MemoryRequest: "2Gi",
			CPULimit:      "4",
			MemoryLimit:   "8Gi",
		},
		Env: map[string]string{
			"LITELLM_URL": "http://litellm-service:4000",
			"RAG_URL":     "http://rag-service:8000",
		},
	})

	// High memory template
	r.Register(&Template{
		Type:        TemplateTypeHighMemory,
		Name:        "AIZC High Memory",
		Description: "High memory AIZC pod template for large model inference",
		Image:       "gaas/aizc-runtime:latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "2",
			MemoryRequest: "16Gi",
			CPULimit:      "8",
			MemoryLimit:   "32Gi",
		},
		Env: map[string]string{
			"LITELLM_URL":          "http://litellm-service:4000",
			"RAG_URL":              "http://rag-service:8000",
			"MEMORY_OPTIMIZATION":  "true",
		},
	})

	// High CPU template
	r.Register(&Template{
		Type:        TemplateTypeHighCPU,
		Name:        "AIZC High CPU",
		Description: "High CPU AIZC pod template for compute-intensive tasks",
		Image:       "gaas/aizc-runtime:latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "8",
			MemoryRequest: "4Gi",
			CPULimit:      "16",
			MemoryLimit:   "16Gi",
		},
		Env: map[string]string{
			"LITELLM_URL":       "http://litellm-service:4000",
			"RAG_URL":           "http://rag-service:8000",
			"PARALLEL_WORKERS":  "8",
		},
	})

	// GPU template
	r.Register(&Template{
		Type:        TemplateTypeGPU,
		Name:        "AIZC GPU",
		Description: "GPU-accelerated AIZC pod template for model training",
		Image:       "gaas/aizc-runtime:gpu-latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "4",
			MemoryRequest: "8Gi",
			CPULimit:      "8",
			MemoryLimit:   "32Gi",
		},
		Env: map[string]string{
			"LITELLM_URL":        "http://litellm-service:4000",
			"RAG_URL":            "http://rag-service:8000",
			"CUDA_VISIBLE_DEVICES": "0",
			"GPU_ENABLED":        "true",
		},
	})

	// Minimal template
	r.Register(&Template{
		Type:        TemplateTypeMinimal,
		Name:        "AIZC Minimal",
		Description: "Minimal resource AIZC pod template for testing",
		Image:       "gaas/aizc-runtime:minimal-latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "0.5",
			MemoryRequest: "1Gi",
			CPULimit:      "1",
			MemoryLimit:   "2Gi",
		},
		Env: map[string]string{
			"LITELLM_URL": "http://litellm-service:4000",
		},
	})
}

// Register registers a template
func (r *TemplateRegistry) Register(template *Template) {
	r.templates[template.Type] = template
}

// Get gets a template by type
func (r *TemplateRegistry) Get(templateType TemplateType) (*Template, bool) {
	template, ok := r.templates[templateType]
	return template, ok
}

// List lists all registered templates
func (r *TemplateRegistry) List() []*Template {
	templates := make([]*Template, 0, len(r.templates))
	for _, t := range r.templates {
		templates = append(templates, t)
	}
	return templates
}

// SelectTemplate selects the best template based on task requirements
func (r *TemplateRegistry) SelectTemplate(taskType types.TaskType, estimatedMemory string, estimatedCPU string) *Template {
	// Select based on task type and resource requirements
	switch taskType {
	case types.TaskTypeTraining:
		if template, ok := r.Get(TemplateTypeGPU); ok {
			return template
		}
		if template, ok := r.Get(TemplateTypeHighCPU); ok {
			return template
		}
	case types.TaskTypeInference:
		if estimatedMemory != "" {
			mem := resource.MustParse(estimatedMemory)
			if mem.Cmp(resource.MustParse("16Gi")) >= 0 {
				if template, ok := r.Get(TemplateTypeHighMemory); ok {
					return template
				}
			}
		}
	}

	// Default to standard
	if template, ok := r.Get(TemplateTypeStandard); ok {
		return template
	}

	return nil
}

// BuildPodSpec builds a pod specification from a template
func (t *Template) BuildPodSpec(userID, workspaceID, namespace string) *corev1.Pod {
	podName := fmt.Sprintf("aizc-%s", userID)

	// Build environment variables
	envVars := []corev1.EnvVar{
		{
			Name:  "USER_ID",
			Value: userID,
		},
		{
			Name:  "WORKSPACE_ID",
			Value: workspaceID,
		},
		{
			Name:  "POD_NAME",
			Value: podName,
		},
		{
			Name:  "TEMPLATE_TYPE",
			Value: string(t.Type),
		},
	}

	// Add template-specific environment variables
	for k, v := range t.Env {
		envVars = append(envVars, corev1.EnvVar{
			Name:  k,
			Value: v,
		})
	}

	// Build labels
	labels := map[string]string{
		"app":           "aizc",
		"user":          userID,
		"workspace":     workspaceID,
		"template-type": string(t.Type),
		"gaas.io/managed-by": "aizc-manager",
	}

	// Add custom labels
	for k, v := range t.Labels {
		labels[k] = v
	}

	// Build resource requirements
	resources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(t.Resources.CPURequest),
			corev1.ResourceMemory: resource.MustParse(t.Resources.MemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(t.Resources.CPULimit),
			corev1.ResourceMemory: resource.MustParse(t.Resources.MemoryLimit),
		},
	}

	// Add GPU resources for GPU template
	if t.Type == TemplateTypeGPU {
		resources.Limits["nvidia.com/gpu"] = resource.MustParse("1")
		resources.Requests["nvidia.com/gpu"] = resource.MustParse("1")
	}

	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "aizc-runtime",
					Image: t.Image,
					Resources: resources,
					Env:       envVars,
					Ports: []corev1.ContainerPort{
						{
							Name:          "http",
							ContainerPort: 8000,
							Protocol:      corev1.ProtocolTCP,
						},
					},
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
		},
	}
}

// GetDefaultTemplate returns the default template
func GetDefaultTemplate() *Template {
	return &Template{
		Type:        TemplateTypeStandard,
		Name:        "AIZC Standard",
		Description: "Standard AIZC pod template for general use",
		Image:       "gaas/aizc-runtime:latest",
		Resources: types.ResourceRequirements{
			CPURequest:    "1",
			MemoryRequest: "2Gi",
			CPULimit:      "4",
			MemoryLimit:   "8Gi",
		},
	}
}

// ValidateTemplate validates a template configuration
func ValidateTemplate(template *Template) error {
	if template.Image == "" {
		return fmt.Errorf("template image is required")
	}

	if template.Resources.CPURequest == "" {
		return fmt.Errorf("CPU request is required")
	}

	if template.Resources.MemoryRequest == "" {
		return fmt.Errorf("memory request is required")
	}

	if template.Resources.CPULimit == "" {
		return fmt.Errorf("CPU limit is required")
	}

	if template.Resources.MemoryLimit == "" {
		return fmt.Errorf("memory limit is required")
	}

	return nil
}
