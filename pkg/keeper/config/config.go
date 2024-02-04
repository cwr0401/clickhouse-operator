package config

import (
	"bytes"

	corev1 "k8s.io/api/core/v1"

	clickhousev1alpha1 "github.com/cwr0401/clickhouse-operator/api/v1alpha1"
	"github.com/cwr0401/clickhouse-operator/pkg/util/constants"
	utilencoding "github.com/cwr0401/clickhouse-operator/pkg/util/encoding"
)

func SetOrUpdateKeeperConfigMapBinaryData(chkcs clickhousev1alpha1.ClickHouseKeeperConfigSpec, cm *corev1.ConfigMap) error {
	cfg, err := utilencoding.JsonMarshalToBase64(chkcs)
	if err != nil {
		return err
	}
	if cm.BinaryData == nil {
		cm.BinaryData = map[string][]byte{
			constants.KeeperConfigJson: cfg,
		}
	} else {
		cm.BinaryData[constants.KeeperConfigJson] = cfg
	}
	return nil
}

func CompareKeeperConfigSpecAndConfigMap(chkcs clickhousev1alpha1.ClickHouseKeeperConfigSpec, cm *corev1.ConfigMap) (bool, error) {
	cfg, err := utilencoding.JsonMarshalToBase64(chkcs)
	if err != nil {
		return false, err
	}

	cmCfg, ok := cm.BinaryData[constants.KeeperConfigJson]
	if !ok {
		return false, nil
	}

	return bytes.Equal(cfg, cmCfg), nil
}
