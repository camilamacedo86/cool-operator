/*
Copyright 2025.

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

package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	examplecomv1 "github/camilamacedo86/cool-operator/api/v1"
)

const wordpressFinalizer = "example.com.my.domain/finalizer"

// Definitions to manage status conditions
const (
	// typeAvailableWordpress represents the status of the Deployment reconciliation
	typeAvailableWordpress = "Available"
	// typeDegradedWordpress represents the status used when the custom resource is deleted and the finalizer operations are yet to occur.
	typeDegradedWordpress = "Degraded"
)

// WordpressReconciler reconciles a Wordpress object
type WordpressReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=example.com.my.domain,resources=wordpresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=example.com.my.domain,resources=wordpresses/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=example.com.my.domain,resources=wordpresses/finalizers,verbs=update
// +kubebuilder:rbac:groups=core,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
<<<<<<< HEAD
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Wordpress object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
=======
>>>>>>> tmp-original-23-09-25-01-42
func (r *WordpressReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Enhanced logging - reconciliation start
	log.Info("Starting WordPress reconciliation",
		"namespacedName", req.NamespacedName,
		"timestamp", time.Now().Format(time.RFC3339))

	// Mock performance monitoring
	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		log.Info("WordPress reconciliation completed",
			"duration", duration,
			"performance", map[string]interface{}{
				"fast":       duration < 10*time.Second,
				"durationMs": duration.Milliseconds(),
			})
	}()

	// Fetch the WordPress instance
	wordpress := &examplecomv1.Wordpress{}
	err := r.Get(ctx, req.NamespacedName, wordpress)
	if err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("WordPress resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get WordPress")
		return ctrl.Result{}, err
	}

	// Enhanced logging - resource details
	log.Info("Found WordPress resource",
		"name", wordpress.Name,
		"namespace", wordpress.Namespace,
		"generation", wordpress.Generation,
		"specs", map[string]interface{}{
			"replicas":     wordpress.Spec.Replicas,
			"image":        wordpress.Spec.Image,
			"databaseHost": wordpress.Spec.DatabaseHost,
			"databaseName": wordpress.Spec.DatabaseName,
			"port":         wordpress.Spec.Port,
			"enableSSL":    wordpress.Spec.EnableSSL,
			"siteURL":      wordpress.Spec.SiteURL,
		})

	// Mock database connectivity check
	if err := r.mockDatabaseConnectivityCheck(ctx, wordpress, log); err != nil {
		log.Error(err, "Database connectivity check failed")
		return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
	}

	// Initialize status conditions if needed
	if len(wordpress.Status.Conditions) == 0 {
		meta.SetStatusCondition(&wordpress.Status.Conditions, metav1.Condition{
			Type:    typeAvailableWordpress,
			Status:  metav1.ConditionUnknown,
			Reason:  "Reconciling",
			Message: "Starting WordPress reconciliation",
		})
		if err = r.Status().Update(ctx, wordpress); err != nil {
			log.Error(err, "Failed to update WordPress status")
			return ctrl.Result{}, err
		}

		// Re-fetch after status update
		if err := r.Get(ctx, req.NamespacedName, wordpress); err != nil {
			log.Error(err, "Failed to re-fetch WordPress")
			return ctrl.Result{}, err
		}
	}

	// Add finalizer
	if !controllerutil.ContainsFinalizer(wordpress, wordpressFinalizer) {
		log.Info("Adding Finalizer for WordPress")
		controllerutil.AddFinalizer(wordpress, wordpressFinalizer)
		if err = r.Update(ctx, wordpress); err != nil {
			log.Error(err, "Failed to update custom resource to add finalizer")
			return ctrl.Result{}, err
		}
	}

	// Handle deletion
	if wordpress.GetDeletionTimestamp() != nil {
		if controllerutil.ContainsFinalizer(wordpress, wordpressFinalizer) {
			log.Info("Performing Finalizer Operations for WordPress before delete CR")

			meta.SetStatusCondition(&wordpress.Status.Conditions, metav1.Condition{
				Type:    typeDegradedWordpress,
				Status:  metav1.ConditionUnknown,
				Reason:  "Finalizing",
				Message: fmt.Sprintf("Performing finalizer operations for: %s", wordpress.Name),
			})

			if err := r.Status().Update(ctx, wordpress); err != nil {
				log.Error(err, "Failed to update WordPress status")
				return ctrl.Result{}, err
			}

			r.doFinalizerOperationsForWordpress(wordpress)

			// Re-fetch and update status
			if err := r.Get(ctx, req.NamespacedName, wordpress); err != nil {
				log.Error(err, "Failed to re-fetch WordPress")
				return ctrl.Result{}, err
			}

			meta.SetStatusCondition(&wordpress.Status.Conditions, metav1.Condition{
				Type:    typeDegradedWordpress,
				Status:  metav1.ConditionTrue,
				Reason:  "Finalizing",
				Message: fmt.Sprintf("Finalizer operations completed for: %s", wordpress.Name),
			})

			if err := r.Status().Update(ctx, wordpress); err != nil {
				log.Error(err, "Failed to update WordPress status")
				return ctrl.Result{}, err
			}

			log.Info("Removing Finalizer for WordPress")
			if ok := controllerutil.RemoveFinalizer(wordpress, wordpressFinalizer); !ok {
				err = fmt.Errorf("finalizer for WordPress was not removed")
				log.Error(err, "Failed to remove finalizer")
				return ctrl.Result{}, err
			}

			if err := r.Update(ctx, wordpress); err != nil {
				log.Error(err, "Failed to remove finalizer")
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Check if deployment exists
	found := &appsv1.Deployment{}
	err = r.Get(ctx, types.NamespacedName{Name: wordpress.Name, Namespace: wordpress.Namespace}, found)
	if err != nil && apierrors.IsNotFound(err) {
		// Create new deployment
		dep, err := r.deploymentForWordpress(wordpress)
		if err != nil {
			log.Error(err, "Failed to define new Deployment resource for WordPress")

			meta.SetStatusCondition(&wordpress.Status.Conditions, metav1.Condition{
				Type:    typeAvailableWordpress,
				Status:  metav1.ConditionFalse,
				Reason:  "Reconciling",
				Message: fmt.Sprintf("Failed to create Deployment: %s", err),
			})

			if err := r.Status().Update(ctx, wordpress); err != nil {
				log.Error(err, "Failed to update WordPress status")
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, err
		}

		log.Info("Creating new WordPress Deployment",
			"Deployment.Namespace", dep.Namespace,
			"Deployment.Name", dep.Name)
		if err = r.Create(ctx, dep); err != nil {
			log.Error(err, "Failed to create new Deployment")
			return ctrl.Result{}, err
		}

		return ctrl.Result{RequeueAfter: time.Minute}, nil
	} else if err != nil {
		log.Error(err, "Failed to get Deployment")
		return ctrl.Result{}, err
	}

	// Update deployment if needed
	var desiredReplicas int32 = 1
	if wordpress.Spec.Replicas != nil {
		desiredReplicas = *wordpress.Spec.Replicas
	}

	if found.Spec.Replicas == nil || *found.Spec.Replicas != desiredReplicas {
		found.Spec.Replicas = ptr.To(desiredReplicas)
		if err = r.Update(ctx, found); err != nil {
			log.Error(err, "Failed to update Deployment replicas")
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	// Update final status
	meta.SetStatusCondition(&wordpress.Status.Conditions, metav1.Condition{
		Type:    typeAvailableWordpress,
		Status:  metav1.ConditionTrue,
		Reason:  "Reconciling",
		Message: fmt.Sprintf("WordPress deployment with %d replicas created successfully", desiredReplicas),
	})

	if err := r.Status().Update(ctx, wordpress); err != nil {
		log.Error(err, "Failed to update WordPress status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// mockDatabaseConnectivityCheck simulates database connectivity validation
func (r *WordpressReconciler) mockDatabaseConnectivityCheck(ctx context.Context, wordpress *examplecomv1.Wordpress, log logr.Logger) error {
	log.Info("Performing database connectivity check", "resource", wordpress.Name)

	// Mock database connection scenarios
	checks := []struct {
		name   string
		status string
		detail string
	}{
		{"Database Host", "PASS", fmt.Sprintf("Host: %s", wordpress.Spec.DatabaseHost)},
		{"Database User", "PASS", fmt.Sprintf("User: %s", wordpress.Spec.DatabaseUser)},
		{"Database Name", "PASS", fmt.Sprintf("DB: %v", wordpress.Spec.DatabaseName)},
		{"Connection Pool", "PASS", "Pool size: 10, timeout: 30s"},
	}

	for _, check := range checks {
		log.Info("Database check result",
			"check", check.name,
			"status", check.status,
			"detail", check.detail)
	}

	// Mock SSL configuration check
	if wordpress.Spec.EnableSSL != nil && *wordpress.Spec.EnableSSL {
		log.Info("SSL/HTTPS enabled",
			"siteURL", wordpress.Spec.SiteURL,
			"port", 443)
	}

	return nil
}

// deploymentForWordpress returns a WordPress Deployment object
func (r *WordpressReconciler) deploymentForWordpress(wordpress *examplecomv1.Wordpress) (*appsv1.Deployment, error) {
	ls := labelsForWordpress()

	image := "wordpress:latest"
	if wordpress.Spec.Image != nil {
		image = *wordpress.Spec.Image
	}

	port := int32(80)
	if wordpress.Spec.Port != nil {
		port = *wordpress.Spec.Port
	}

	// Environment variables for WordPress
	env := []corev1.EnvVar{
		{Name: "WORDPRESS_DB_HOST", Value: wordpress.Spec.DatabaseHost},
		{Name: "WORDPRESS_DB_USER", Value: wordpress.Spec.DatabaseUser},
		{Name: "WORDPRESS_DB_PASSWORD", Value: wordpress.Spec.DatabasePassword},
	}

	if wordpress.Spec.DatabaseName != nil {
		env = append(env, corev1.EnvVar{Name: "WORDPRESS_DB_NAME", Value: *wordpress.Spec.DatabaseName})
	}

	if wordpress.Spec.SiteURL != nil {
		env = append(env, corev1.EnvVar{Name: "WORDPRESS_CONFIG_EXTRA",
			Value: fmt.Sprintf("define('WP_SITEURL', '%s');", *wordpress.Spec.SiteURL)})
	}

	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      wordpress.Name,
			Namespace: wordpress.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: wordpress.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: ls,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: ls,
				},
				Spec: corev1.PodSpec{
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot: ptr.To(false), // WordPress runs as root
						SeccompProfile: &corev1.SeccompProfile{
							Type: corev1.SeccompProfileTypeRuntimeDefault,
						},
					},
					Containers: []corev1.Container{{
						Image:           image,
						Name:            "wordpress",
						ImagePullPolicy: corev1.PullIfNotPresent,
						Env:             env,
						Ports: []corev1.ContainerPort{{
							ContainerPort: port,
							Name:          "http",
						}},
						SecurityContext: &corev1.SecurityContext{
							AllowPrivilegeEscalation: ptr.To(false),
							Capabilities: &corev1.Capabilities{
								Drop: []corev1.Capability{
									"ALL",
								},
							},
						},
					}},
				},
			},
		},
	}

	// Add resource limits if specified
	if wordpress.Spec.MemoryLimit != nil || wordpress.Spec.CPULimit != nil {
		resources := corev1.ResourceRequirements{
			Limits: corev1.ResourceList{},
		}
		if wordpress.Spec.MemoryLimit != nil {
			memoryQuantity, err := resource.ParseQuantity(*wordpress.Spec.MemoryLimit)
			if err == nil {
				resources.Limits[corev1.ResourceMemory] = memoryQuantity
			}
		}
		if wordpress.Spec.CPULimit != nil {
			cpuQuantity, err := resource.ParseQuantity(*wordpress.Spec.CPULimit)
			if err == nil {
				resources.Limits[corev1.ResourceCPU] = cpuQuantity
			}
		}
		dep.Spec.Template.Spec.Containers[0].Resources = resources
	}

	// Set controller reference
	if err := ctrl.SetControllerReference(wordpress, dep, r.Scheme); err != nil {
		return nil, err
	}

	return dep, nil
}

// labelsForWordpress returns the labels for selecting WordPress resources
func labelsForWordpress() map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":       "cool-operator",
		"app.kubernetes.io/version":    "latest",
		"app.kubernetes.io/managed-by": "WordpressController",
	}
}

// doFinalizerOperationsForWordpress performs cleanup operations
func (r *WordpressReconciler) doFinalizerOperationsForWordpress(cr *examplecomv1.Wordpress) {
	// Mock cleanup operations
	r.Recorder.Event(cr, "Warning", "Deleting",
		fmt.Sprintf("WordPress %s is being deleted from namespace %s",
			cr.Name, cr.Namespace))
}

// SetupWithManager sets up the controller with the Manager.
func (r *WordpressReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&examplecomv1.Wordpress{}).
		Named("wordpress").
		Owns(&appsv1.Deployment{}).
		Complete(r)
}
