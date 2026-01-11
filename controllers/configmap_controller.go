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
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	// ConfigMapTypeLabel is the label key to identify domain ConfigMaps
	ConfigMapTypeLabel = "higress.io/config-map-type"
	// ConfigMapTypeDomain is the expected label value for domain ConfigMaps
	ConfigMapTypeDomain = "domain"
	// ConfigMapDomainKey is the key in ConfigMap data for domain value
	ConfigMapDomainKey = "domain"
	// ConfigMapFinalizerName is the finalizer name for ConfigMap controller
	ConfigMapFinalizerName = "higress.io/configmap-ingress-cleanup"
)

// ConfigMapReconciler reconciles ConfigMap resources for domain configuration
type ConfigMapReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;update;patch
//+kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete

// Reconcile handles ConfigMap lifecycle events for domain configuration
func (r *ConfigMapReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	logger.Info("Reconciling ConfigMap event",
		"Namespace", req.Namespace,
		"Name", req.Name)

	// Fetch the ConfigMap
	configMap := &corev1.ConfigMap{}
	if err := r.Get(ctx, req.NamespacedName, configMap); err != nil {
		if errors.IsNotFound(err) {
			// ConfigMap was deleted
			logger.Info("ConfigMap was deleted",
				"Namespace", req.Namespace,
				"Name", req.Name)
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get ConfigMap", "Namespace", req.Namespace, "Name", req.Name)
		return ctrl.Result{}, err
	}

	// Check if the ConfigMap is being deleted
	if !configMap.DeletionTimestamp.IsZero() {
		logger.Info("ConfigMap is being deleted",
			"Namespace", req.Namespace,
			"Name", req.Name)

		// Handle finalizer
		if containsString(configMap.Finalizers, ConfigMapFinalizerName) {
			// Get domain value from ConfigMap data
			domain, exists := configMap.Data[ConfigMapDomainKey]
			if exists && domain != "" {
				// Delete the associated Ingress if it exists
				if err := r.deleteDomainIngress(ctx, logger, configMap, domain); err != nil {
					logger.Error(err, "Failed to delete Ingress during ConfigMap deletion", "ConfigMap", req.NamespacedName)
					return ctrl.Result{}, err
				}
			}

			// Remove finalizer
			configMap.Finalizers = removeString(configMap.Finalizers, ConfigMapFinalizerName)
			if err := r.Update(ctx, configMap); err != nil {
				logger.Error(err, "Failed to remove finalizer from ConfigMap", "ConfigMap", req.NamespacedName)
				return ctrl.Result{}, err
			}
			logger.Info("Finalizer removed from ConfigMap", "ConfigMap", req.NamespacedName)
		}
		return ctrl.Result{}, nil
	}

	// Check if the ConfigMap has the required label
	if !r.isDomainConfigMap(configMap) {
		logger.V(1).Info("ConfigMap does not have required label",
			"Namespace", req.Namespace,
			"Name", req.Name,
			"Label", fmt.Sprintf("%s=%s", ConfigMapTypeLabel, ConfigMapTypeDomain))
		return ctrl.Result{}, nil
	}

	// Get domain value from ConfigMap data
	domain, exists := configMap.Data[ConfigMapDomainKey]
	if !exists || domain == "" {
		logger.Info("ConfigMap does not have domain data",
			"Namespace", req.Namespace,
			"Name", req.Name,
			"Key", ConfigMapDomainKey)
		return ctrl.Result{}, nil
	}

	logger.Info("Processing domain ConfigMap",
		"Namespace", req.Namespace,
		"Name", req.Name,
		"Domain", domain)

	// Add finalizer if not present
	if !containsString(configMap.Finalizers, ConfigMapFinalizerName) {
		configMap.Finalizers = append(configMap.Finalizers, ConfigMapFinalizerName)
		if err := r.Update(ctx, configMap); err != nil {
			logger.Error(err, "Failed to add finalizer to ConfigMap", "ConfigMap", req.NamespacedName)
			return ctrl.Result{}, err
		}
		logger.Info("Finalizer added to ConfigMap", "ConfigMap", req.NamespacedName)
	}

	// Check if Ingress already exists
	if err := r.reconcileDomainIngress(ctx, logger, configMap, domain); err != nil {
		logger.Error(err, "Failed to reconcile domain Ingress",
			"ConfigMap", req.NamespacedName,
			"Domain", domain)
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// isDomainConfigMap checks if a ConfigMap is a domain configuration ConfigMap
func (r *ConfigMapReconciler) isDomainConfigMap(cm *corev1.ConfigMap) bool {
	if cm == nil {
		return false
	}
	labelValue, exists := cm.ObjectMeta.Labels[ConfigMapTypeLabel]
	return exists && labelValue == ConfigMapTypeDomain
}

// SetupWithManager sets up the controller with the Manager
func (r *ConfigMapReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.ConfigMap{}).
		WithEventFilter(r.domainConfigMapPredicate()).
		Complete(r)
}

// domainConfigMapPredicate returns a predicate that filters ConfigMap events
func (r *ConfigMapReconciler) domainConfigMapPredicate() predicate.Predicate {
	return predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			return r.hasDomainLabel(e.Object)
		},
		UpdateFunc: func(e event.UpdateEvent) bool {
			return r.hasDomainLabel(e.ObjectNew) || r.hasDomainLabel(e.ObjectOld)
		},
		DeleteFunc: func(e event.DeleteEvent) bool {
			return r.hasDomainLabel(e.Object)
		},
		GenericFunc: func(e event.GenericEvent) bool {
			return r.hasDomainLabel(e.Object)
		},
	}
}

// hasDomainLabel checks if an object has the domain ConfigMap label
func (r *ConfigMapReconciler) hasDomainLabel(obj client.Object) bool {
	if obj == nil {
		return false
	}

	labels := obj.GetLabels()
	if labels == nil {
		return false
	}

	value, exists := labels[ConfigMapTypeLabel]
	return exists && value == ConfigMapTypeDomain
}

// reconcileDomainIngress creates or updates an Ingress for the domain ConfigMap
func (r *ConfigMapReconciler) reconcileDomainIngress(ctx context.Context, logger logr.Logger, cm *corev1.ConfigMap, domain string) error {
	// Check if an Ingress with matching instance-ns and domain already exists
	ingressList := &networkingv1.IngressList{}
	if err := r.List(ctx, ingressList, client.InNamespace(HigressManagerNamespace)); err != nil {
		return fmt.Errorf("failed to list Ingresses: %w", err)
	}

	// Check if an Ingress with the same instance-ns and exact-match-header-Host already exists
	for _, ingress := range ingressList.Items {
		instanceNS, hasInstanceNS := ingress.Annotations[HigressInstanceNSAnnotation]
		hostHeader, hasHostHeader := ingress.Annotations[HigressExactMatchHeaderHostAnnotation]

		// Both annotations must match
		if hasInstanceNS && hasHostHeader && instanceNS == cm.Namespace && hostHeader == domain {
			logger.Info("Ingress with matching instance-ns and domain already exists",
				"Ingress", ingress.Name,
				"Namespace", ingress.Namespace,
				"InstanceNS", instanceNS,
				"Domain", hostHeader)
			return nil
		}
	}

	// Find the Service with higress/type: instance in the ConfigMap's namespace
	destination, err := r.findInstanceService(ctx, logger, cm.Namespace)
	if err != nil {
		return fmt.Errorf("failed to find instance service: %w", err)
	}
	if destination == "" {
		logger.Info("No instance service found in namespace, skipping Ingress creation",
			"Namespace", cm.Namespace)
		return nil
	}

	// Create new Ingress
	ingressName := fmt.Sprintf("domain-%s", sanitizeName(domain))

	logger.Info("Creating new domain Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace,
		"Domain", domain,
		"InstanceNS", cm.Namespace,
		"Destination", destination)

	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ingressName,
			Namespace: HigressManagerNamespace,
			Annotations: map[string]string{
				HigressDestinationAnnotation:          destination,
				HigressExactMatchHeaderHostAnnotation: domain,
				HigressInstanceNSAnnotation:           cm.Namespace,
				HigressIgnorePathCaseAnnotation:       "false",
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

	if err := r.Create(ctx, ingress); err != nil {
		if errors.IsAlreadyExists(err) {
			logger.Info("Ingress already exists",
				"Ingress", ingressName,
				"Namespace", HigressManagerNamespace)
			return nil
		}
		return fmt.Errorf("failed to create Ingress: %w", err)
	}

	logger.Info("Successfully created domain Ingress",
		"Ingress", ingressName,
		"Namespace", HigressManagerNamespace,
		"Domain", domain)

	return nil
}

// deleteDomainIngress deletes the Ingress associated with the given ConfigMap and domain
func (r *ConfigMapReconciler) deleteDomainIngress(ctx context.Context, logger logr.Logger, cm *corev1.ConfigMap, domain string) error {
	// List all Ingresses in higress-manager namespace
	ingressList := &networkingv1.IngressList{}
	if err := r.List(ctx, ingressList, client.InNamespace(HigressManagerNamespace)); err != nil {
		return fmt.Errorf("failed to list Ingresses: %w", err)
	}

	// Find and delete the Ingress with matching instance-ns and domain
	for _, ingress := range ingressList.Items {
		instanceNS, hasInstanceNS := ingress.Annotations[HigressInstanceNSAnnotation]
		hostHeader, hasHostHeader := ingress.Annotations[HigressExactMatchHeaderHostAnnotation]

		// Both annotations must match
		if hasInstanceNS && hasHostHeader && instanceNS == cm.Namespace && hostHeader == domain {
			logger.Info("Deleting domain Ingress",
				"Ingress", ingress.Name,
				"Namespace", ingress.Namespace,
				"InstanceNS", instanceNS,
				"Domain", hostHeader,
				"ConfigMap", client.ObjectKeyFromObject(cm))

			if err := r.Delete(ctx, &ingress); err != nil {
				return fmt.Errorf("failed to delete Ingress: %w", err)
			}

			logger.Info("Successfully deleted domain Ingress",
				"Ingress", ingress.Name,
				"Namespace", ingress.Namespace)

			return nil
		}
	}

	// Ingress not found, nothing to delete
	logger.Info("Domain Ingress not found, nothing to delete",
		"InstanceNS", cm.Namespace,
		"Domain", domain)

	return nil
}

// findInstanceService finds a Service with higress/type: instance annotation in the given namespace
func (r *ConfigMapReconciler) findInstanceService(ctx context.Context, logger logr.Logger, namespace string) (string, error) {
	// List all Services in the namespace
	serviceList := &corev1.ServiceList{}
	if err := r.List(ctx, serviceList, client.InNamespace(namespace)); err != nil {
		return "", fmt.Errorf("failed to list Services: %w", err)
	}

	// Find the first Service with higress/type: instance annotation
	for _, service := range serviceList.Items {
		if typeValue, exists := service.Annotations[HigressTypeAnnotation]; exists && typeValue == HigressInstanceValue {
			// Get the first port, default to 80 if no ports
			port := int32(80)
			if len(service.Spec.Ports) > 0 {
				port = service.Spec.Ports[0].Port
			}

			destination := fmt.Sprintf("%s.%s.svc.cluster.local:%d", service.Name, service.Namespace, port)

			logger.Info("Found instance service",
				"Service", service.Name,
				"Namespace", service.Namespace,
				"Destination", destination)

			return destination, nil
		}
	}

	// No instance service found
	logger.Info("No instance service found in namespace",
		"Namespace", namespace)

	return "", nil
}

// sanitizeName sanitizes a string to be used as a Kubernetes resource name
func sanitizeName(s string) string {
	// Replace dots with dashes for valid Kubernetes names
	result := ""
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			result += string(c)
		} else if c >= 'A' && c <= 'Z' {
			result += string(c + 32) // Convert to lowercase
		} else if c == '.' {
			result += "-"
		}
	}
	return result
}

