package k8s

import (
	"context"
	"fmt"
	"sync"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	once     sync.Once
	instance *Manager
)

// Manager 统一的 K8S 客户端管理器
type Manager struct {
	client *kubernetes.Clientset
	config *rest.Config
}

// NewManager 创建新的 Manager 实例 (依赖注入模式)
func NewManager(config *rest.Config, client *kubernetes.Clientset) *Manager {
	return &Manager{
		client: client,
		config: config,
	}
}

// NewManagerFromConfig 从配置创建 Manager
func NewManagerFromConfig(kubeconfigPath string) (*Manager, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		if kubeconfigPath == "" {
			kubeconfigPath = clientcmd.RecommendedHomeFile
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to build k8s config: %w", err)
		}
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create k8s client: %w", err)
	}

	return NewManager(config, client), nil
}

// GetManager 获取单例 Manager (已废弃，请使用 NewManagerFromConfig 或依赖注入)
// Deprecated: Use NewManagerFromConfig or dependency injection instead
func GetManager() (*Manager, error) {
	var err error
	once.Do(func() {
		instance, err = NewManagerFromConfig("")
	})
	return instance, err
}

// Client 获取 K8S 客户端
func (m *Manager) Client() *kubernetes.Clientset {
	return m.client
}

// Config 获取 K8S 配置
func (m *Manager) Config() *rest.Config {
	return m.config
}

// CreatePod 创建 Pod
func (m *Manager) CreatePod(ctx context.Context, namespace string, pod *corev1.Pod) (*corev1.Pod, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	createdPod, err := m.client.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create pod: %w", err)
	}
	return createdPod, nil
}

// DeletePod 删除 Pod
func (m *Manager) DeletePod(ctx context.Context, namespace, name string) error {
	if m.client == nil {
		return fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}
	if name == "" {
		return fmt.Errorf("pod name is required")
	}

	deleteOpts := metav1.DeleteOptions{}
	err := m.client.CoreV1().Pods(namespace).Delete(ctx, name, deleteOpts)
	if err != nil {
		return fmt.Errorf("failed to delete pod %s/%s: %w", namespace, name, err)
	}
	return nil
}

// GetPod 获取 Pod
func (m *Manager) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	pod, err := m.client.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod %s/%s: %w", namespace, name, err)
	}
	return pod, nil
}

// ListPods 列出 Pod
func (m *Manager) ListPods(ctx context.Context, namespace string, labelSelector string) (*corev1.PodList, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	opts := metav1.ListOptions{}
	if labelSelector != "" {
		opts.LabelSelector = labelSelector
	}

	pods, err := m.client.CoreV1().Pods(namespace).List(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list pods in namespace %s: %w", namespace, err)
	}
	return pods, nil
}

// CreateService 创建 Service
func (m *Manager) CreateService(ctx context.Context, namespace string, service *corev1.Service) (*corev1.Service, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	createdSvc, err := m.client.CoreV1().Services(namespace).Create(ctx, service, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create service: %w", err)
	}
	return createdSvc, nil
}

// DeleteService 删除 Service
func (m *Manager) DeleteService(ctx context.Context, namespace, name string) error {
	if m.client == nil {
		return fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	return m.client.CoreV1().Services(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

// GetService 获取 Service
func (m *Manager) GetService(ctx context.Context, namespace, name string) (*corev1.Service, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	svc, err := m.client.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get service %s/%s: %w", namespace, name, err)
	}
	return svc, nil
}

// CreateIngress 创建 Ingress
func (m *Manager) CreateIngress(ctx context.Context, namespace string, ingress *networkingv1.Ingress) (*networkingv1.Ingress, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	createdIngress, err := m.client.NetworkingV1().Ingresses(namespace).Create(ctx, ingress, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create ingress: %w", err)
	}
	return createdIngress, nil
}

// DeleteIngress 删除 Ingress
func (m *Manager) DeleteIngress(ctx context.Context, namespace, name string) error {
	if m.client == nil {
		return fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	return m.client.NetworkingV1().Ingresses(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

// GetIngress 获取 Ingress
func (m *Manager) GetIngress(ctx context.Context, namespace, name string) (*networkingv1.Ingress, error) {
	if m.client == nil {
		return nil, fmt.Errorf("k8s client not initialized")
	}
	if namespace == "" {
		namespace = "default"
	}

	ingress, err := m.client.NetworkingV1().Ingresses(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get ingress %s/%s: %w", namespace, name, err)
	}
	return ingress, nil
}

// CreateAIZCResources 创建 AIZC 所需的所有 K8S 资源（Pod + Service + Ingress）
func (m *Manager) CreateAIZCResources(ctx context.Context, namespace, userID, workspaceID, domain string, pod *corev1.Pod) (*corev1.Pod, *corev1.Service, *networkingv1.Ingress, error) {
	// 1. 创建 Pod
	createdPod, err := m.CreatePod(ctx, namespace, pod)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create pod: %w", err)
	}

	// 2. 创建 Service
	svcName := fmt.Sprintf("aizc-%s", userID)
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      svcName,
			Namespace: namespace,
			Labels: map[string]string{
				"app":       "aizc",
				"user":      userID,
				"workspace": workspaceID,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app": "aizc",
				"user": userID,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       80,
					TargetPort: intstr.FromInt(8000),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	createdSvc, err := m.CreateService(ctx, namespace, service)
	if err != nil {
		// 回滚：删除已创建的 Pod
		m.DeletePod(ctx, namespace, pod.Name)
		return nil, nil, nil, fmt.Errorf("failed to create service: %w", err)
	}

	// 3. 创建 Ingress（三级域名）
	ingressName := fmt.Sprintf("aizc-%s", userID)
	pathType := networkingv1.PathTypePrefix

	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ingressName,
			Namespace: namespace,
			Labels: map[string]string{
				"app":       "aizc",
				"user":      userID,
				"workspace": workspaceID,
			},
			Annotations: map[string]string{
				"nginx.ingress.kubernetes.io/rewrite-target": "/",
				"nginx.ingress.kubernetes.io/ssl-redirect":   "true",
			},
		},
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{
				{
					Host: domain, // 三级域名，如: aizc-user123.gaas-platform.com
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: svcName,
											Port: networkingv1.ServiceBackendPort{
												Number: 80,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	createdIngress, err := m.CreateIngress(ctx, namespace, ingress)
	if err != nil {
		// 回滚：删除已创建的 Pod 和 Service
		m.DeletePod(ctx, namespace, pod.Name)
		m.DeleteService(ctx, namespace, svcName)
		return nil, nil, nil, fmt.Errorf("failed to create ingress: %w", err)
	}

	return createdPod, createdSvc, createdIngress, nil
}

// DeleteAIZCResources 删除 AIZC 的所有 K8S 资源
func (m *Manager) DeleteAIZCResources(ctx context.Context, namespace, userID string) error {
	var errs []error

	// 删除 Ingress
	ingressName := fmt.Sprintf("aizc-%s", userID)
	if err := m.DeleteIngress(ctx, namespace, ingressName); err != nil {
		errs = append(errs, fmt.Errorf("failed to delete ingress: %w", err))
	}

	// 删除 Service
	svcName := fmt.Sprintf("aizc-%s", userID)
	if err := m.DeleteService(ctx, namespace, svcName); err != nil {
		errs = append(errs, fmt.Errorf("failed to delete service: %w", err))
	}

	// 删除 Pod
	podName := fmt.Sprintf("aizc-%s", userID)
	if err := m.DeletePod(ctx, namespace, podName); err != nil {
		errs = append(errs, fmt.Errorf("failed to delete pod: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during cleanup: %v", errs)
	}
	return nil
}
