/*
Copyright 2024 cwr0401.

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
	"reflect"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"k8s.io/apimachinery/pkg/types"

	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	clickhousev1alpha1 "github.com/cwr0401/clickhouse-operator/api/v1alpha1"
	keeperconfig "github.com/cwr0401/clickhouse-operator/pkg/keeper/config"
	constants "github.com/cwr0401/clickhouse-operator/pkg/util/constants"
	"github.com/cwr0401/clickhouse-operator/pkg/util/random"
	"github.com/cwr0401/clickhouse-operator/pkg/util/result"
)

var (
	setupLog = ctrl.Log.WithName("setup")
)

// ClickHouseKeeperConfigReconciler reconciles a ClickHouseKeeperConfig object
type ClickHouseKeeperConfigReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups=clickhouse.k8s.xjuzicloud.com,resources=clickhousekeeperconfigs,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=clickhouse.k8s.xjuzicloud.com,resources=clickhousekeeperconfigs/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=clickhouse.k8s.xjuzicloud.com,resources=clickhousekeeperconfigs/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the ClickHouseKeeperConfig object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.19.0/pkg/reconcile
func (r *ClickHouseKeeperConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	rlog := log.FromContext(ctx)

	// TODO(user): your logic here

	// Get ClickHouseKeeperConfig Instance
	chkc := &clickhousev1alpha1.ClickHouseKeeperConfig{}
	if err := r.Get(ctx, req.NamespacedName, chkc); err != nil {
		if k8serrors.IsNotFound(err) {
			rlog.Error(err, "CHKC not found")
			return result.OK()
		}
		rlog.Error(err, "Requeue because get CHKC failure")

		return result.Failed()
	}

	// if this ClickHouseKeeperConfig has since been deleted
	if chkc.DeletionTimestamp != nil {
		return result.OK()
	}

	// Get ClickHouseKeeper List
	chkList := &clickhousev1alpha1.ClickHouseKeeperList{}
	// client.MatchingFields{"spec.configuration": chkc.GetName()}
	if err := r.List(ctx, chkList, client.MatchingFields{"spec.configuration": chkc.GetName()}); err != nil {
		rlog.Error(err, "Requeue because list CHK failure")
		return result.Failed()
	}

	// Update ReferenceCount
	chkc.Status.ReferenceCount = int32(len(chkList.Items))

	// reconcileConfigMap will update the chkc.Status as needed
	done, err := r.reconcileConfigMap(ctx, chkc)
	if done {
		// Status was already updated in reconcileConfigMap
		if err == nil {
			return result.OK()
		} else {
			rlog.Error(err, "Failed Update CHKC")
			return result.Failed()
		}
	}

	// Update Status
	if err := r.Status().Update(ctx, chkc); err != nil {
		rlog.Error(err, "Requeue because of failed to Update CHKC Status")
		return result.Failed()
	}

	if err == nil {
		return result.OK()
	} else {
		rlog.Error(err, "Failed Update CHKC")
		return result.Failed()
	}
}

func (r *ClickHouseKeeperConfigReconciler) reconcileConfigMap(ctx context.Context, chkc *clickhousev1alpha1.ClickHouseKeeperConfig) (bool, error) {
	rlog := log.FromContext(ctx)
	cm := &corev1.ConfigMap{}

	// Create local ConfigMap Controller
	cmc := configMapController{
		Scheme:           r.Scheme,
		Client:           r.Client,
		chkc:             chkc,
		extraLabels:      make(map[string]string),
		extraAnnotations: make(map[string]string),
		logger:           rlog,
	}

	// ClickHouseKeeperConfig Status ConfigMapName is empty, use ClickHouseKeeperConfig Name as ConfigMap Name.
	if chkc.Status.ConfigMapName == "" {
		chkc.Status.ConfigMapName = chkc.GetName()
	}

	if err := r.Get(ctx, types.NamespacedName{Namespace: chkc.Namespace, Name: chkc.Status.ConfigMapName}, cm); err != nil {
		// ConfigMap not found, maybe not created, maybe had been deleted
		if k8serrors.IsNotFound(err) {
			cmc.configMap = &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{
					Name:      chkc.Status.ConfigMapName,
					Namespace: chkc.Namespace,
				},
			}
			chkc.Status.Phase = clickhousev1alpha1.Created
		} else {
			return false, err
		}
	} else {
		// 判断获取到的 ConfigMap 是否有关系
		ors := cm.GetOwnerReferences()
		if len(ors) == 1 && ors[0].Controller != nil && *ors[0].Controller && ors[0].Name == chkc.Name && ors[0].UID == chkc.UID {
			// This ConfigMap is owned by this ClickHouseKeeperConfig

			// Check for drift: verify managed labels/annotations are intact
			if drift := r.detectConfigMapDrift(cm, chkc); drift {
				rlog.Info("ConfigMap drift detected, will restore", "configmap", cm.Name)
				// If drift detected and no references, restore immediately
				if chkc.Status.ReferenceCount == 0 {
					cmc.configMap = cm
					chkc.Status.Phase = clickhousev1alpha1.Unsynced
				} else {
					chkc.Status.Phase = clickhousev1alpha1.Unsynced
					err = r.Status().Update(ctx, chkc)
					if err != nil {
						rlog.Error(err, "Failed Update ClickHouseKeeperConfig Status on drift detection")
						return false, err
					}
					return true, nil // status already updated
				}
			} else {
				// No drift, check if spec matches
				equal, err := keeperconfig.CompareKeeperConfigSpecAndConfigMap(chkc.Spec, cm)
				if err != nil {
					return false, err
				}
				if equal {
					return false, nil
				}
				// 需要更新 ConfigMap
				if chkc.Status.ReferenceCount == 0 {
					cmc.configMap = cm
					chkc.Status.Phase = clickhousev1alpha1.Unsynced
				} else {
					// 不能更新 ConfigMap, 只更新 Status
					chkc.Status.Phase = clickhousev1alpha1.Unsynced
					err = r.Status().Update(ctx, chkc)
					if err != nil {
						rlog.Error(err, "Failed Update ClickHouseKeeperConfig Status, will requeue after a short time.")
						return false, err
					}
					return true, nil // status already updated
				}
			}
		} else {
			// 没关系，那就要创建一个新的
			chkc.Status.ConfigMapName = chkc.GetName() + random.RandomString(8)
			cmc.configMap = &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{
					Name:      chkc.Status.ConfigMapName,
					Namespace: chkc.Namespace,
				},
			}
			chkc.Status.Phase = clickhousev1alpha1.Created
		}
	}

	err := cmc.CreateOrUpdate(ctx)
	if err != nil {
		rlog.Error(err, "Failed Create ClickHouseKeeperConfig ConfigMap, will requeue after a short time.")
		return false, err
	}

	// 设置正确的 ConfigMap 名称到状态中
	if cmc.configMap != nil && chkc.Status.ConfigMapName != cmc.configMap.GetName() {
		chkc.Status.ConfigMapName = cmc.configMap.GetName()
	}

	return false, nil
}

// detectConfigMapDrift detects if the ConfigMap has been manually modified
func (r *ClickHouseKeeperConfigReconciler) detectConfigMapDrift(cm *corev1.ConfigMap, chkc *clickhousev1alpha1.ClickHouseKeeperConfig) bool {
	// Check if immutable flag is still set
	if cm.Immutable == nil || !*cm.Immutable {
		return true
	}

	// Check managed-by label
	labels := cm.GetLabels()
	if labels == nil {
		return true
	}
	if labels[constants.ManagedByLabel] != constants.ManagedByOperator {
		return true
	}

	// Check last-applied annotation
	annotations := cm.GetAnnotations()
	if annotations == nil {
		return true
	}
	if annotations[constants.LastAppliedAnnotation] != string(chkc.UID) {
		return true
	}

	return false
}

// SetupWithManager sets up the controller with the Manager.
func (r *ClickHouseKeeperConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Add "spec.configuration" field index.
	mgr.GetCache().IndexField(context.Background(), &clickhousev1alpha1.ClickHouseKeeper{}, "spec.configuration", func(o client.Object) []string {
		var res []string
		chk := o.(*clickhousev1alpha1.ClickHouseKeeper)
		if chk.Spec.Configuration != "" {
			res = append(res, chk.Spec.Configuration)
		} else {
			res = append(res, "default")
		}
		return res
	})
	return ctrl.NewControllerManagedBy(mgr).
		For(&clickhousev1alpha1.ClickHouseKeeperConfig{}).
		Watches(
			&clickhousev1alpha1.ClickHouseKeeper{},
			handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []ctrl.Request {
				chk, ok := o.(*clickhousev1alpha1.ClickHouseKeeper)
				if !ok {
					setupLog.Info("Failed to get ClickHouseKeeper")
				}
				if chk.Spec.Configuration != "" {
					return []ctrl.Request{
						{
							NamespacedName: types.NamespacedName{Namespace: o.GetNamespace(), Name: chk.Spec.Configuration},
						},
					}
				}
				return nil
			}),
			builder.WithPredicates(
				predicate.Funcs{
					CreateFunc: func(ce event.CreateEvent) bool {
						return true
					},
					DeleteFunc: func(de event.DeleteEvent) bool {
						return true
					},
					UpdateFunc: func(ue event.UpdateEvent) bool {
						return ue.ObjectNew.(*clickhousev1alpha1.ClickHouseKeeper).Spec.Configuration !=
							ue.ObjectOld.(*clickhousev1alpha1.ClickHouseKeeper).Spec.Configuration
					},
				},
			),
		).
		Owns(
			&corev1.ConfigMap{},
			builder.WithPredicates(predicate.Funcs{
				CreateFunc: func(ce event.CreateEvent) bool {
					return false
				},
				DeleteFunc: func(de event.DeleteEvent) bool {
					return true
				},
				UpdateFunc: func(ue event.UpdateEvent) bool {
					if ue.ObjectNew.GetResourceVersion() == ue.ObjectOld.GetResourceVersion() {
						return false
					}
					if !reflect.DeepEqual(
						ue.ObjectNew.(*corev1.ConfigMap).BinaryData,
						ue.ObjectOld.(*corev1.ConfigMap).BinaryData,
					) {
						return true
					}
					if !reflect.DeepEqual(
						ue.ObjectNew.(*corev1.ConfigMap).Data,
						ue.ObjectOld.(*corev1.ConfigMap).Data,
					) {
						return true
					}
					return ue.ObjectNew.(*corev1.ConfigMap).Immutable != ue.ObjectOld.(*corev1.ConfigMap).Immutable
				},
			})).
		Complete(r)
}
