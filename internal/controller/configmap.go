package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"k8s.io/apimachinery/pkg/runtime"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/go-logr/logr"

	clickhousev1alpha1 "github.com/cwr0401/clickhouse-operator/api/v1alpha1"
	keeperconfig "github.com/cwr0401/clickhouse-operator/pkg/keeper/config"
)

type configMapController struct {
	client.Client
	*runtime.Scheme
	chkc             *clickhousev1alpha1.ClickHouseKeeperConfig
	configMap        *corev1.ConfigMap
	extraLabels      map[string]string
	extraAnnotations map[string]string
	createOptions    []client.CreateOption
	updateOptions    []client.UpdateOption
	logger           logr.Logger
}

func (cc *configMapController) CreateOrUpdate(ctx context.Context) error {
	if cc.configMap == nil {
		return fmt.Errorf("ConfigMap is nil")
	}
	labels := make(map[string]string)
	for k, v := range cc.chkc.Labels {
		labels[k] = v
	}
	for k, v := range cc.extraLabels {
		labels[k] = v
	}
	if len(labels) > 0 {
		cc.configMap.SetLabels(labels)
	}

	annotations := make(map[string]string)
	for k, v := range cc.chkc.Annotations {
		if strings.HasPrefix(v, "kubectl.kubernetes.io") {
			continue
		}
		annotations[k] = v
	}
	for k, v := range cc.extraAnnotations {
		annotations[k] = v
	}
	if len(annotations) > 0 {
		cc.configMap.SetAnnotations(annotations)
	}
	err := keeperconfig.SetOrUpdateKeeperConfigMapBinaryData(cc.chkc.Spec, cc.configMap)
	if err != nil {
		cc.logger.Error(err, "Failed to Set ConfigMap BinaryData.")
		return err
	}

	immutable := true
	cc.configMap.Immutable = &immutable
	
	switch cc.chkc.Status.Phase {
	case clickhousev1alpha1.Created:
		if err := ctrl.SetControllerReference(cc.chkc, cc.configMap, cc.Scheme); err != nil {
			cc.logger.Error(err, "Failed to SetControllerReference.")
			return err
		}
		aaa, _ := json.Marshal(cc.configMap)
		cc.logger.Info("EEEEEEEEEE", "AAAAAA", string(aaa))
		if err = cc.Create(ctx, cc.configMap, cc.createOptions...); err != nil {
			cc.logger.Error(err, "Failed Create ClickHouseKeeperConfig owned ConfigMap.")
			return err
		}

		cc.chkc.Status.ConfigMapName = cc.configMap.GetName()
		cc.chkc.Status.LastSyncedTime = metav1.Now()
		cc.chkc.Status.Phase = clickhousev1alpha1.Ready
		return nil
	case clickhousev1alpha1.Unsynced:
		if err = cc.Update(ctx, cc.configMap, cc.updateOptions...); err != nil {
			cc.logger.Error(err, "Failed Update ClickHouseKeeperConfig owned ConfigMap")
		}
		cc.chkc.Status.ConfigMapName = cc.configMap.GetName()
		cc.chkc.Status.LastSyncedTime = metav1.Now()
		cc.chkc.Status.Phase = clickhousev1alpha1.Ready
		return nil
	case clickhousev1alpha1.Ready:
		cc.logger.Info("ConfigMap is ready")
		return nil
	default:
		return fmt.Errorf("unknown status.phase %v", cc.chkc.Status.Phase)
	}
}
