package constants

var (
	KeeperConfigJson = "keeper_config.json"
	KeeperConfigXml  = "keeper_config.xml"

	// ManagedByLabel is the label key to identify who manages this resource
	ManagedByLabel = "app.kubernetes.io/managed-by"
	// ManagedByOperator is the label value indicating this resource is managed by the operator
	ManagedByOperator = "clickhouse-keeper-operator"

	// LastAppliedAnnotation is the annotation key for tracking the last applied configuration
	LastAppliedAnnotation = "clickhouse.k8s.xjuzicloud.com/last-applied-uid"
)
