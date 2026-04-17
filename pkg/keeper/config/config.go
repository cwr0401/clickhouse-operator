package config

import (
	"encoding/xml"

	corev1 "k8s.io/api/core/v1"

	clickhousev1alpha1 "github.com/cwr0401/clickhouse-operator/api/v1alpha1"
	keepermodel "github.com/cwr0401/clickhouse-operator/pkg/model/keeper"
	"github.com/cwr0401/clickhouse-operator/pkg/util/constants"
	utilencoding "github.com/cwr0401/clickhouse-operator/pkg/util/encoding"
)

// ConvertSpecToClickHouse converts ClickHouseKeeperConfigSpec to keepermodel.ClickHouse
func ConvertSpecToClickHouse(spec clickhousev1alpha1.ClickHouseKeeperConfigSpec) keepermodel.ClickHouse {
	ch := keepermodel.ClickHouse{
		MaxThreadPoolSize:                spec.MaxThreadPoolSize,
		MaxThreadPoolFreeSize:            spec.MaxThreadPoolFreeSize,
		ThreadPoolQueueSize:              spec.ThreadPoolQueueSize,
		MaxConnections:                   spec.MaxConnections,
		AsynchronousMetricsUpdatePeriodS: 60,
		ListenTry:                        true,
		KeepAliveTimeout:                 30,
	}

	if spec.EnableIPv6 {
		ch.ListenHosts = []string{"::"}
	} else {
		ch.ListenHosts = []string{"0.0.0.0"}
	}

	return ch
}

// ClickHouseToXML converts keepermodel.ClickHouse to XML format
func ClickHouseToXML(ch keepermodel.ClickHouse) (string, error) {
	data, err := xml.MarshalIndent(ch, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(data), nil
}

// SetOrUpdateKeeperConfigMapBinaryData updates ConfigMap with both JSON (BinaryData) and XML (Data) formats
func SetOrUpdateKeeperConfigMapBinaryData(chkcs clickhousev1alpha1.ClickHouseKeeperConfigSpec, cm *corev1.ConfigMap) error {
	cfg, err := utilencoding.JSONMarshalToBase64(chkcs)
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

	ch := ConvertSpecToClickHouse(chkcs)
	xmlStr, err := ClickHouseToXML(ch)
	if err != nil {
		return err
	}
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data[constants.KeeperConfigXml] = xmlStr

	return nil
}

// CompareKeeperConfigSpecAndConfigMap compares ClickHouseKeeperConfigSpec with ConfigMap contents
func CompareKeeperConfigSpecAndConfigMap(chkcs clickhousev1alpha1.ClickHouseKeeperConfigSpec, cm *corev1.ConfigMap) (bool, error) {
	// First check JSON in BinaryData
	expectedJson, err := utilencoding.JSONMarshalToBase64(chkcs)
	if err != nil {
		return false, err
	}
	cmJson, jsonOk := cm.BinaryData[constants.KeeperConfigJson]
	if !jsonOk {
		return false, nil
	}
	if string(expectedJson) != string(cmJson) {
		return false, nil
	}

	// Then check XML
	ch := ConvertSpecToClickHouse(chkcs)
	xmlStr, err := ClickHouseToXML(ch)
	if err != nil {
		return false, err
	}

	cmXml, xmlOk := cm.Data[constants.KeeperConfigXml]
	if !xmlOk {
		return false, nil
	}

	return xmlStr == cmXml, nil
}
