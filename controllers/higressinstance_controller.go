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
	"k8s.io/apimachinery/pkg/api/errors"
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
)

// HigressInstanceReconciler reconciles a HigressInstance service
type HigressInstanceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch
//+kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch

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
func (r *HigressInstanceReconciler) hasHigressInstanceAnnotation(obj client.Object) bool {
	if obj == nil {
		return false
	}

	annotations := obj.GetAnnotations()
	if annotations == nil {
		return false
	}

	value, exists := annotations[HigressTypeAnnotation]
	return exists && value == HigressInstanceValue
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
