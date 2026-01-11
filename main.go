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

package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"wildcard-higress/controllers"
)

var (
	metricsAddr           string
	probeAddr             string
	enableLeaderElection  bool
	leaderElectionID      string
	higressManagerNS      string
)

func init() {
	flag.StringVar(&metricsAddr, "metrics-addr", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.StringVar(&leaderElectionID, "leader-election-id", "wildcard-higress-controller-lock",
		"The name of the object used for leader election.")
	flag.StringVar(&higressManagerNS, "higress-manager-namespace", "higress-manager",
		"The namespace where the Higress controller manager runs.")
}

func main() {
	// Setup logging
	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	klog.Info("Starting Wildcard Higress Controller...")

	// Create manager
	scheme := runtime.NewScheme()
	setupScheme(scheme)

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                scheme,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:        enableLeaderElection,
		LeaderElectionID:      leaderElectionID,
		LeaderElectionNamespace: higressManagerNS,
	})
	if err != nil {
		klog.Fatalf("Failed to create manager: %v", err)
	}
	klog.Info("Manager created successfully")

	// Register HigressInstanceReconciler
	if err := (&controllers.HigressInstanceReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		klog.Fatalf("Failed to register HigressInstanceReconciler: %v", err)
	}
	klog.Info("HigressInstanceReconciler registered successfully")

	// Register ConfigMapReconciler
	if err := (&controllers.ConfigMapReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		klog.Fatalf("Failed to register ConfigMapReconciler: %v", err)
	}
	klog.Info("ConfigMapReconciler registered successfully")

	// Add health checks
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		klog.Fatalf("Failed to add health check: %v", err)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		klog.Fatalf("Failed to add ready check: %v", err)
	}

	// Start metrics server in a goroutine
	go startMetricsServer(metricsAddr)

	// Start manager
	ctx, cancel := context.WithCancel(ctrl.SetupSignalHandler())
	defer cancel()

	// Handle shutdown signals
	go handleShutdown(ctx, cancel)

	klog.Info("Starting manager...")
	if err := mgr.Start(ctx); err != nil {
		klog.Fatalf("Failed to start manager: %v", err)
	}

	klog.Info("Shutdown complete")
}

func setupScheme(scheme *runtime.Scheme) {
	// Add corev1 scheme for Services
	if err := corev1.AddToScheme(scheme); err != nil {
		klog.Fatalf("Failed to add corev1 scheme: %v", err)
	}
	// Add networking.k8s.io/v1 scheme for Ingress
	if err := networkingv1.AddToScheme(scheme); err != nil {
		klog.Fatalf("Failed to add networkingv1 scheme: %v", err)
	}
	klog.V(1).Info("Scheme setup complete")
}

func startMetricsServer(addr string) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	klog.Infof("Starting metrics server on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		klog.Errorf("Metrics server error: %v", err)
	}
}

func handleShutdown(ctx context.Context, cancel context.CancelFunc) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	select {
	case <-ctx.Done():
		return
	case sig := <-sigChan:
		klog.Infof("Received shutdown signal: %v", sig)
		cancel()
	}
}
