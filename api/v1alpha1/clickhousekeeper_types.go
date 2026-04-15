/*
Copyright 2022 chenweiran.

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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ClickHouseKeeperSpec defines the desired state of ClickHouseKeeper
type ClickHouseKeeperSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Foo is an example field of ClickHouseKeeper. Edit clickhousekeeper_types.go to remove/update
	//Foo string `json:"foo,omitempty"`

	// Configuration is the configuration for the ClickHouseKeeper cluster.
	// +optional
	// Configuration ClickHouseKeeperConfiguration1 `json:"configuration,omitempty"`

	// Cluster
	// +kubebuilder:validation:Required
	Cluster ClickHouseKeeperCluster `json:"cluster"`
}

type ClickHouseKeeperCluster struct {
	// +kubebuilder:validation:Pattern="[a-z0-9](([-a-z0-9]*[a-z0-9])?)*"
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// +kubebuilder:validation:Pattern="[1-9][0-9]*\\.[1-9][0-9]*\\.[1-9][0-9]*\\.[1-9][0-9]*"
	// +kubebuilder:validation:Required
	Version string `json:"version"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=1
	// +optional
	QuorumNodes uint `json:"QuorumNodes"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:default=0
	// +optional
	FollowerNodes uint `json:"FollowerNodes,omitempty"`

	// if not specified, default set to "Name" field.
	// +kubebuilder:validation:Pattern="[a-z0-9](([-a-z0-9]*[a-z0-9])?)*"
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:MinLength=3
	// +optional
	ServiceName string `json:"serviceName,omitempty"`

	// +kubebuilder:validation:EmbeddedResource
	// +optional
	PodTemplate corev1.PodTemplateSpec `json:"podTemplate,omitempty"`

	// +kubebuilder:validation:EmbeddedResource
	// +optional
	VolumeClaimTemplates corev1.PersistentVolumeClaim `json:"volumeClaimTemplates,omitempty"`
}

// Represents the latest available observations of a clickhousekeeper's current state.
type ClickHouseKeeperCondition struct {
}

// ClickHouseKeeperStatus defines the observed state of ClickHouseKeeper
type ClickHouseKeeperStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	Conditions ClickHouseKeeperCondition `json:"conditions,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// ClickHouseKeeper is the Schema for the clickhousekeepers API
type ClickHouseKeeper struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClickHouseKeeperSpec   `json:"spec,omitempty"`
	Status ClickHouseKeeperStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// ClickHouseKeeperList contains a list of ClickHouseKeeper
type ClickHouseKeeperList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClickHouseKeeper `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ClickHouseKeeper{}, &ClickHouseKeeperList{})
}
