/*
Copyright 2021.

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

package v1beta2

import (
	"context"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var vcdclusterlog = logf.Log.WithName("vcdcluster-resource")

func (r *VCDCluster) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, r).
		WithDefaulter(&VCDClusterCustomDefaulter{}).
		WithValidator(&VCDClusterCustomValidator{}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

//+kubebuilder:webhook:path=/mutate-infrastructure-cluster-x-k8s-io-v1beta2-vcdcluster,mutating=true,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=vcdclusters,verbs=create;update,versions=v1beta2,name=mutation.vcdcluster.infrastructure.cluster.x-k8s.io,admissionReviewVersions=v1

type VCDClusterCustomDefaulter struct{}
type VCDClusterCustomValidator struct{}

var _ admission.Defaulter[*VCDCluster] = &VCDClusterCustomDefaulter{}
var _ admission.Validator[*VCDCluster] = &VCDClusterCustomValidator{}

// Default implements webhook.Defaulter so a webhook will be registered for the type
func (d *VCDClusterCustomDefaulter) Default(_ context.Context, cluster *VCDCluster) error {
	vcdclusterlog.Info("default", "name", cluster.Name)

	// TODO(user): fill in your defaulting logic.
	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
//+kubebuilder:webhook:path=/validate-infrastructure-cluster-x-k8s-io-v1beta2-vcdcluster,mutating=false,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=vcdclusters,verbs=create;update,versions=v1beta2,name=validation.vcdcluster.infrastructure.cluster.x-k8s.io,admissionReviewVersions=v1

// ValidateCreate implements webhook.Validator so a webhook will be registered for the type
func (v *VCDClusterCustomValidator) ValidateCreate(_ context.Context, cluster *VCDCluster) (admission.Warnings, error) {
	vcdclusterlog.Info("validate create", "name", cluster.Name)

	// TODO(user): fill in your validation logic upon object creation.
	return nil, nil
}

// ValidateUpdate implements webhook.Validator so a webhook will be registered for the type
func (v *VCDClusterCustomValidator) ValidateUpdate(_ context.Context, _, cluster *VCDCluster) (admission.Warnings, error) {
	vcdclusterlog.Info("validate update", "name", cluster.Name)

	// TODO(user): fill in your validation logic upon object update.
	return nil, nil
}

// ValidateDelete implements webhook.Validator so a webhook will be registered for the type
func (v *VCDClusterCustomValidator) ValidateDelete(_ context.Context, cluster *VCDCluster) (admission.Warnings, error) {
	vcdclusterlog.Info("validate delete", "name", cluster.Name)

	// TODO(user): fill in your validation logic upon object deletion.
	return nil, nil
}
