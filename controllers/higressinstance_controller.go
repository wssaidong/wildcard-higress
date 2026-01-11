/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controllers

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	// HigressTypeAnnotation is the annotation key to identify Higress instance services
	HigressTypeAnnotation = "higress/type"
	// HigressInstanceValue is the expected annotation value for Higress instances
	HigressInstanceValue = "instance"
	// HigressUIDAnnotation is the annotation key for Higress UID
	HigressUIDAnnotation = "higress/uid"
	// HigressDestinationAnnotation is the annotation key for Higress destination
	HigressDestinationAnnotation = "higress.io/destination"
	// HigressExactMatchHeaderHostAnnotation is the annotation key for exact match header Host
	HigressExactMatchHeaderHostAnnotation = "higress.io/exact-match-header-Host"
	// HigressIgnorePathCaseAnnotation is the annotation key for ignore path case
	HigressIgnorePathCaseAnnotation = "higress.io/ignore-path-case"
	// HigressInstanceNSAnnotation is the annotation key for instance namespace
	HigressInstanceNSAnnotation = "higress.io/instance-ns"
	// HigressDomainLabel is the label key for Higress domain
	HigressDomainLabel = "higress.io/domain_higress-default-domain"
	// HigressResourceDefinerLabel is the label key for Higress resource definer
	HigressResourceDefinerLabel = "higress.io/resource-definer"
	// HigressIngressClassName is the ingress class name for Higress
	HigressIngressClassName = "higress-m"
	// HigressDefaultDomain is the default domain suffix
	HigressDefaultDomain = "aigw.com"
	// HigressManagerNamespace is the namespace where Higress Ingress resources are created
	HigressManagerNamespace = "higress-manager"
	// HigressFinalizerName is the finalizer name for Higress controller
	HigressFinalizerName = "higress.io/ingress-cleanup"
)

// HigressInstanceReconciler reconciles a HigressInstance service
type HigressInstanceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;update;patch
//+kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
//+kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete

// Reconcile handles all Service lifecycle events for Higress instance services
func (r *HigressInstanceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	logger.Info("Reconciling Service event",
		"Namespace", req.Namespace,
		"Name", req.Name)

	// Fetch the Service
	service := &corev1.Service{}
	if err := r.Get(ctx, req.NamespacedName, service); err != nil {
		if errors.IsNotFound(err) {
			// Service was deleted
			logger.Info("Service was deleted",
				"Namespace", req.Namespace,
				"Name", req.Name)
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get Service", "Namespace", req.Namespace, "Name", req.Name)
		return ctrl.Result{}, err
	}

	// Check if the service is being deleted
	if !service.DeletionTimestamp.IsZero() {
		logger.Info("Service is being deleted",
			"Namespace", req.Namespace,
			"Name", req.Name,
			"DeletionTimestamp", service.DeletionTimestamp)

		// Handle finalizer
		if containsString(service.Finalizers, HigressFinalizerName) {
			// Delete the associated Ingress if it exists
			if err := r.deleteIngress(ctx, logger, service); err != nil {
				logger.Error(err, "Failed to delete Ingress during Service deletion", "Service", req.NamespacedName)
				return ctrl.Result{}, err
			}

			// Remove finalizer
			service.Finalizers = removeString(service.Finalizers, HigressFinalizerName)
			if err := r.Update(ctx, service); err != nil {
				logger.Error(err, "Failed to remove finalizer from Service", "Service", req.NamespacedName)
				return ctrl.Result{}, err
			}
			logger.Info("Finalizer removed from Service", "Service", req.NamespacedName)
		}
		return ctrl.Result{}, nil
	}

	// Check if the service has the required annotation
	if !r.isHigressInstanceService(service) {
		logger.V(1).Info("Service does not have required annotation",
			"Namespace", req.Namespace,
			"Name", req.Name,
			"Annotation", fmt.Sprintf("%s=%s", HigressTypeAnnotation, HigressInstanceValue))
		return ctrl.Result{}, nil
	}

	// Log service information
	r.logServiceInfo(logger, service)

	// Get and log the pods for this service
	if err := r.logServicePods(ctx, logger, service); err != nil {
		logger.Error(err, "Failed to get pods for service", "Service", req.NamespacedName)
		return ctrl.Result{}, err
	}

	// Check if service has higress/uid annotation
	uid, hasUID := service.Annotations[HigressUIDAnnotation]
	if hasUID && uid != "" {
		logger.Info("Service has higress/uid annotation, creating/updating Ingress",
			"UID", uid,
			"Service", req.NamespacedName)

		// Add finalizer if not present
		if !containsString(service.Finalizers, HigressFinalizerName) {
			service.Finalizers = append(service.Finalizers, HigressFinalizerName)
			if err := r.Update(ctx, service); err != nil {
				logger.Error(err, "Failed to add finalizer to Service", "Service", req.NamespacedName)
				return ctrl.Result{}, err
			}
			logger.Info("Finalizer added to Service", "Service", req.NamespacedName)
		}

		// Create or update Ingress for this service
		if err := r.reconcileIngress(ctx, logger, service, uid); err != nil {
			logger.Error(err, "Failed to reconcile Ingress", "Service", req.NamespacedName, "UID", uid)
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// isHigressInstanceService checks if a service is a Higress instance service
func (r *HigressInstanceReconciler) isHigressInstanceService(service *corev1.Service) bool {
	if service == nil {
		return false
	}
	annotationValue, exists := service.ObjectMeta.Annotations[HigressTypeAnnotation]
	return exists && annotationValue == HigressInstanceValue
}

// logServiceInfo logs detailed service information
func (r *HigressInstanceReconciler) logServiceInfo(logger logr.Logger, service *corev1.Service) {
	logger.Info("Higress instance service",
		"Namespace", service.Namespace,
		"Name", service.Name,
		"UID", service.UID,
		"ResourceVersion", service.ResourceVersion,
		"Type", service.Spec.Type,
		"ClusterIP", service.Spec.ClusterIP,
		"ExternalName", service.Spec.ExternalName,
		"Selector", service.Spec.Selector,
		"Ports", r.formatServicePorts(service.Spec.Ports),
		"CreationTimestamp", service.CreationTimestamp)
}

// logServicePods logs information about pods associated with the service
func (r *HigressInstanceReconciler) logServicePods(ctx context.Context, logger logr.Logger, service *corev1.Service) error {
	if len(service.Spec.Selector) == 0 {
		logger.Info("Service has no selector, skipping pod lookup",
			"Namespace", service.Namespace,
			"Name", service.Name)
		return nil
	}

	pods := &corev1.PodList{}
	labelSelector := client.MatchingLabels(service.Spec.Selector)
	if err := r.List(ctx, pods, client.InNamespace(service.Namespace), labelSelector); err != nil {
		return fmt.Errorf("failed to list pods: %w", err)
	}

	logger.Info("Service pods information",
		"Service", client.ObjectKeyFromObject(service),
		"Selector", service.Spec.Selector,
		"TotalPods", len(pods.Items),
		"ReadyPods", r.countReadyPods(pods.Items))

	for i, pod := range pods.Items {
		logger.Info("Pod details",
			"Service", client.ObjectKeyFromObject(service),
			"PodIndex", i+1,
			"PodNamespace", pod.Namespace,
			"PodName", pod.Name,
			"PodUID", pod.UID,
			"PodIP", pod.Status.PodIP,
			"HostIP", pod.Status.HostIP,
			"Phase", pod.Status.Phase,
			"NodeName", pod.Spec.NodeName,
			"StartTime", pod.Status.StartTime,
			"ContainerCount", len(pod.Spec.Containers),
			"Ready", r.isPodReady(&pod))
	}

	return nil
}

// countReadyPods counts the number of ready pods
func (r *HigressInstanceReconciler) countReadyPods(pods []corev1.Pod) int {
	count := 0
	for _, pod := range pods {
		if r.isPodReady(&pod) {
			count++
		}
	}
	return count
}

// isPodReady checks if a pod is ready
func (r *HigressInstanceReconciler) isPodReady(pod *corev1.Pod) bool {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// formatServicePorts formats service ports for logging
func (r *HigressInstanceReconciler) formatServicePorts(ports []corev1.ServicePort) []map[string]interface{} {
	result := make([]map[string]interface{}, len(ports))
	for i, port := range ports {
		result[i] = map[string]interface{}{
			"Name":       port.Name,
			"Protocol":   port.Protocol,
			"Port":       port.Port,
			"TargetPort": port.TargetPort,
			"NodePort":   port.NodePort,
		}
	}
	return result
}

// reconcileIngress creates or updates an Ingress for the given service
func (r *HigressInstanceReconciler) reconcileIngress(ctx context.Context, logger logr.Logger, service *corev1.Service, uid string) error {
	// Build the Ingress name based on the service name
	ingressName := fmt.Sprintf("higress-%s", service.Name)

	// Build the destination (service endpoint)
	destination := fmt.Sprintf("%s.%s.svc.cluster.local:%d", service.Name, service.Namespace, r.getServicePort(service))

	// Build the host (uid.aigw.com)
	host := fmt.Sprintf("%s.%s", uid, HigressDefaultDomain)

	// Create the Ingress object in higress-manager namespace
	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ingressName,
			Namespace: HigressManagerNamespace,
			Annotations: map[string]string{
				HigressDestinationAnnotation:          destination,
				HigressExactMatchHeaderHostAnnotation: host,
				HigressIgnorePathCaseAnnotation:       "false",
				HigressInstanceNSAnnotation:           service.Namespace,
			},
			Labels: map[string]string{
				HigressDomainLabel:          "true",
				HigressResourceDefinerLabel: "higress",
			},
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: stringPtr(HigressIngressClassName),
			Rules: []networkingv1.IngressRule{
				{
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/",
									PathType: pathTypePtr(networkingv1.PathTypePrefix),
									Backend: networkingv1.IngressBackend{
										Resource: &corev1.TypedLocalObjectReference{
											APIGroup: stringPtr("networking.higress.io"),
											Kind:     "McpBridge",
											Name:     "default",
										},
									},
								},
							},
						},
					},
				},
			},
			TLS: []networkingv1.IngressTLS{
				{
					SecretName: "default",
				},
			},
		},
	}

	// Check if Ingress already exists
	existingIngress := &networkingv1.Ingress{}
	err := r.Get(ctx, types.NamespacedName{Name: ingressName, Namespace: HigressManagerNamespace}, existingIngress)

	if err != nil {
		if errors.IsNotFound(err) {
			// Create new Ingress
			logger.Info("Creating new Ingress",
				"Ingress", ingressName,
				"Namespace", HigressManagerNamespace,
				"Destination", destination,
				"Host", host)

			if err := r.Create(ctx, ingress); err != nil {
				return fmt.Errorf("failed to create Ingress: %w", err)
			}

			logger.Info("Successfully created Ingress",
				"Ingress", ingressName,
				"Namespace", HigressManagerNamespace)
			return nil
		}
		return fmt.Errorf("failed to get Ingress: %w", err)
	}

	// Update existing Ingress
	logger.Info("Updating existing Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace,
		"Destination", destination,
		"Host", host)

	existingIngress.Annotations = ingress.Annotations
	existingIngress.Labels = ingress.Labels
	existingIngress.Spec = ingress.Spec

	if err := r.Update(ctx, existingIngress); err != nil {
		return fmt.Errorf("failed to update Ingress: %w", err)
	}

	logger.Info("Successfully updated Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace)

	return nil
}

// getServicePort returns the first port of the service, defaults to 80 if no ports are defined
func (r *HigressInstanceReconciler) getServicePort(service *corev1.Service) int32 {
	if len(service.Spec.Ports) > 0 {
		return service.Spec.Ports[0].Port
	}
	return 80
}

// stringPtr returns a pointer to the given string
func stringPtr(s string) *string {
	return &s
}

// pathTypePtr returns a pointer to the given PathType
func pathTypePtr(pt networkingv1.PathType) *networkingv1.PathType {
	return &pt
}

// deleteIngress deletes the Ingress associated with the given service
func (r *HigressInstanceReconciler) deleteIngress(ctx context.Context, logger logr.Logger, service *corev1.Service) error {
	ingressName := fmt.Sprintf("higress-%s", service.Name)

	ingress := &networkingv1.Ingress{}
	err := r.Get(ctx, types.NamespacedName{Name: ingressName, Namespace: HigressManagerNamespace}, ingress)

	if err != nil {
		if errors.IsNotFound(err) {
			// Ingress doesn't exist, nothing to delete
			logger.Info("Ingress not found, nothing to delete",
				"Ingress", ingressName,
				"Namespace", HigressManagerNamespace)
			return nil
		}
		return fmt.Errorf("failed to get Ingress: %w", err)
	}

	// Delete the Ingress
	logger.Info("Deleting Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace,
		"Service", client.ObjectKeyFromObject(service))

	if err := r.Delete(ctx, ingress); err != nil {
		return fmt.Errorf("failed to delete Ingress: %w", err)
	}

	logger.Info("Successfully deleted Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace)

	return nil
}

// containsString checks if a string slice contains a specific string
func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// removeString removes a string from a string slice
func removeString(slice []string, s string) []string {
	result := []string{}
	for _, item := range slice {
		if item != s {
			result = append(result, item)
		}
	}
	return result
}

// SetupWithManager sets up the controller with the Manager.
func (r *HigressInstanceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Service{}).
		WithEventFilter(r.higressInstancePredicate()).
		Complete(r)
}

// higressInstancePredicate returns a predicate that filters Service events
// to only process services with annotation higress/type=instance
func (r *HigressInstanceReconciler) higressInstancePredicate() predicate.Predicate {
	return predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			return r.hasHigressInstanceAnnotation(e.Object)
		},
		UpdateFunc: func(e event.UpdateEvent) bool {
			// 检查新对象是否有 annotation
			hasNew := r.hasHigressInstanceAnnotation(e.ObjectNew)
			// 检查旧对象是否有 annotation
			hasOld := r.hasHigressInstanceAnnotation(e.ObjectOld)

			// 如果新对象有 annotation,或者旧对象有但新对象没有(annotation 被删除),则处理
			return hasNew || hasOld
		},
		DeleteFunc: func(e event.DeleteEvent) bool {
			return r.hasHigressInstanceAnnotation(e.Object)
		},
		GenericFunc: func(e event.GenericEvent) bool {
			return r.hasHigressInstanceAnnotation(e.Object)
		},
	}
}

// hasHigressInstanceAnnotation checks if an object has the higress/type=instance annotation
// or higress/uid annotation
func (r *HigressInstanceReconciler) hasHigressInstanceAnnotation(obj client.Object) bool {
	if obj == nil {
		return false
	}

	annotations := obj.GetAnnotations()
	if annotations == nil {
		return false
	}

	// Check for higress/type=instance annotation
	value, exists := annotations[HigressTypeAnnotation]
	if exists && value == HigressInstanceValue {
		return true
	}

	// Check for higress/uid annotation
	_, hasUID := annotations[HigressUIDAnnotation]
	return hasUID
}

// GetName returns the controller name
func (r *HigressInstanceReconciler) GetName() string {
	return "HigressInstanceReconciler"
}

// Filter returns services that match the Higress instance annotation
func (r *HigressInstanceReconciler) Filter(service *corev1.Service) bool {
	return r.isHigressInstanceService(service)
}

// ServiceReconciler is an alias for HigressInstanceReconciler for backward compatibility
type ServiceReconciler = HigressInstanceReconciler

// Helper functions

// GetServiceByName retrieves a service by name and namespace
func GetServiceByName(ctx context.Context, c client.Client, name, namespace string) (*corev1.Service, error) {
	service := &corev1.Service{}
	err := c.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, service)
	if err != nil {
		return nil, err
	}
	return service, nil
}

// GetServicePods retrieves pods for a given service
func GetServicePods(ctx context.Context, c client.Client, service *corev1.Service) ([]corev1.Pod, error) {
	if len(service.Spec.Selector) == 0 {
		return nil, fmt.Errorf("service %s/%s has no selector", service.Namespace, service.Name)
	}

	pods := &corev1.PodList{}
	labelSelector := client.MatchingLabels(service.Spec.Selector)
	err := c.List(ctx, pods, client.InNamespace(service.Namespace), labelSelector)
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	result := make([]corev1.Pod, 0, len(pods.Items))
	for _, pod := range pods.Items {
		if pod.DeletionTimestamp == nil {
			result = append(result, pod)
		}
	}
	return result, nil
}

// GetServiceAnnotation returns the value of a service annotation
func GetServiceAnnotation(service *corev1.Service, key string) (string, bool) {
	if service == nil {
		return "", false
	}
	value, exists := service.ObjectMeta.Annotations[key]
	return value, exists
}

// IsHigressInstanceService checks if a service is a Higress instance service
func IsHigressInstanceService(service *corev1.Service) bool {
	if service == nil {
		return false
	}
	annotationValue, exists := service.ObjectMeta.Annotations[HigressTypeAnnotation]
	return exists && annotationValue == HigressInstanceValue
}

// GetControllerName returns the name of this controller
func GetControllerName() string {
	return "wildcard-higress-controller"
}
