package keeper

import (
	"encoding/xml"
)

type ClickHouse struct {
	XMLName xml.Name `xml:"servers"`

	MaxThreadPoolSize                uint `xml:"max_thread_pool_size"`
	MaxThreadPoolFreeSize            uint `xml:"max_thread_pool_free_size"`
	ThreadPoolQueueSize              uint `xml:"thread_pool_queue_size"`
	MaxConnections                   uint `xml:"max_connections"`
	AsynchronousMetricsUpdatePeriodS uint `xml:"asynchronous_metrics_update_period_s"`
}

type KeeperServer struct {
}
