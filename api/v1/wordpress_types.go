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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// WordpressSpec defines the desired state of Wordpress
type WordpressSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

<<<<<<< HEAD
	// foo is an example field of Wordpress. Edit wordpress_types.go to remove/update
	// +optional
	Foo *string `json:"foo,omitempty"`
=======
	// replicas defines the number of WordPress instances
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// image defines the WordPress container image to use
	// +kubebuilder:default="wordpress:latest"
	// +optional
	Image *string `json:"image,omitempty"`

	// databaseHost defines the MySQL/MariaDB database host
	// +required
	DatabaseHost string `json:"databaseHost"`

	// databaseName defines the database name for WordPress
	// +kubebuilder:default="wordpress"
	// +optional
	DatabaseName *string `json:"databaseName,omitempty"`

	// databaseUser defines the database username
	// +required
	DatabaseUser string `json:"databaseUser"`

	// databasePassword defines the database password (should use secrets in real scenarios)
	// +required
	DatabasePassword string `json:"databasePassword"`

	// port defines the port for the WordPress service
	// +kubebuilder:default=80
	// +optional
	Port *int32 `json:"port,omitempty"`

	// enableSSL enables SSL/HTTPS for WordPress
	// +kubebuilder:default=false
	// +optional
	EnableSSL *bool `json:"enableSSL,omitempty"`

	// siteURL defines the WordPress site URL
	// +optional
	SiteURL *string `json:"siteURL,omitempty"`

	// adminEmail defines the WordPress admin email
	// +optional
	AdminEmail *string `json:"adminEmail,omitempty"`

	// memoryLimit defines memory limit for WordPress containers
	// +optional
	MemoryLimit *string `json:"memoryLimit,omitempty"`

	// cpuLimit defines CPU limit for WordPress containers
	// +optional
	CPULimit *string `json:"cpuLimit,omitempty"`
>>>>>>> tmp-original-18-11-25-01-52
}

// WordpressStatus defines the observed state of Wordpress.
type WordpressStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Wordpress resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status

// Wordpress is the Schema for the wordpresses API
type Wordpress struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
<<<<<<< HEAD
	metav1.ObjectMeta `json:"metadata,omitzero"`
=======
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`
>>>>>>> tmp-original-18-11-25-01-52

	// spec defines the desired state of Wordpress
	// +required
	Spec WordpressSpec `json:"spec"`

	// status defines the observed state of Wordpress
	// +optional
<<<<<<< HEAD
	Status WordpressStatus `json:"status,omitzero"`
=======
	Status WordpressStatus `json:"status,omitempty,omitzero"`
>>>>>>> tmp-original-18-11-25-01-52
}

// +kubebuilder:object:root=true

// WordpressList contains a list of Wordpress
type WordpressList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Wordpress `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Wordpress{}, &WordpressList{})
}
