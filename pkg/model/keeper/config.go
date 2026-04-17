package keeper

import (
	"encoding/xml"

	"github.com/cwr0401/clickhouse-operator/pkg/model/logger"
	"github.com/cwr0401/clickhouse-operator/pkg/model/openssl"
)

type ClickHouse struct {
	XMLName xml.Name `xml:"clickhouse"`

	MaxThreadPoolSize                uint     `xml:"max_thread_pool_size"`
	MaxThreadPoolFreeSize            uint     `xml:"max_thread_pool_free_size"`
	ThreadPoolQueueSize              uint     `xml:"thread_pool_queue_size"`
	MaxConnections                   uint     `xml:"max_connections"`
	AsynchronousMetricsUpdatePeriodS uint     `xml:"asynchronous_metrics_update_period_s"`
	ListenHosts                      []string `xml:"listen_host"`
	ListenTry                        bool     `xml:"listen_try"`
	KeepAliveTimeout                 uint     `xml:"keep_alive_timeout"`

		// logger
	Logger *logger.Logger `xml:"logger,omitempty"`

	// keeper_server
	KeeperServer *KeeperServer `xml:"keeper_server,omitempty"`

	// openSSL
	OpenSSL *openssl.OpenSSL `xml:"openSSL,omitempty"`
}

type KeeperServer struct {
	XMLName xml.Name `xml:"keeper_server"`

	ForceRecovery           bool   `xml:"force_recovery"`
	ServerId                int    `xml:"server_id"`
	EnableIpv6              bool   `xml:"enable_ipv6"`
	TCPPort                 uint16 `xml:"tcp_port"`
	TCPPortSecure           uint16 `xml:"tcp_port_secure"`
	SuperDigest             string `xml:"super_digest"`
	FourLetterWordAllowList string `xml:"four_letter_word_allow_list"`
	StoragePath             string `xml:"storage_path"`
	LogStoragePath          string `xml:"log_storage_path"`
	SnapshotStoragePath     string `xml:"snapshot_storage_path"`
	EnableReconfiguration   bool   `xml:"enable_reconfiguration"`
	CreateSnapshotOnExit    bool   `xml:"create_snapshot_on_exit"`
	UploadSnapshotOnExit    bool   `xml:"upload_snapshot_on_exit"`

	KeeperHTTPContext

	// Memory limit
	MaxMemoryUsageSoftLimit      uint64  `xml:"max_memory_usage_soft_limit"`
	MaxMemoryUsageSoftLimitRatio float64 `xml:"max_memory_usage_soft_limit_ratio"`

	// TCP Socket
	SocketReceiveTimeoutSec int64 `xml:"socket_receive_timeout_sec"`
	SocketSendTimeoutSec    int64 `xml:"socket_send_timeout_sec"`

	// HTTP Control
	HTTPControl HTTPControl `xml:"http_control"`
}

type KeeperHTTPContext struct {
	HstsMaxAge            uint64 `xml:"hsts_max_age"`
	HTTPMaxURISize        uint64 `xml:"http_max_uri_size"`
	HTTPMaxFields         uint64 `xml:"http_max_fields"`
	HTTPMaxFieldNameSize  uint64 `xml:"http_max_field_name_size"`
	HTTPMaxFieldValueSize uint64 `xml:"http_max_field_value_size"`
	HTTPMaxChunkSize      uint64 `xml:"http_max_chunk_size"`
	HTTPReceiveTimeout    int64  `xml:"http_receive_timeout"`
	HTTPSendTimeout       int64  `xml:"http_send_timeout"`
}

type HTTPControl struct {
	Port      uint16    `xml:"port"`
	Readiness Readiness `xml:"readiness"`
}

type Readiness struct {
	Endpoint string `xml:"endpoint"`
}

type CoordinationSettings struct {
	MinSessionTimeoutMs             int32  `xml:"min_session_timeout_ms"`
	SessionTimeoutMs                int32  `xml:"session_timeout_ms"`
	OperationTimeoutMs              int32  `xml:"operation_timeout_ms"`
	DeadSessionCheckPeriodMs        int32  `xml:"dead_session_check_period"`
	HeartBeatIntervalMs             int32  `xml:"heartbeat_interval_ms"`
	ElectionTimeoutLowerBoundMs     int32  `xml:"election_timeout_lower_bound_ms"`
	ElectionTimeoutUpperBoundMs     int32  `xml:"election_timeout_upper_bound_ms"`
	ReservedLogItems                uint64 `xml:"reserved_log_items"`
	SnapshotDistance                uint64 `xml:"snapshot_distance"`
	AutoForwarding                  bool   `xml:"auto_forwarding"`
	ShutdownTimeout                 int32  `xml:"shutdown_timeout"`
	SessionShutdownTimeout          int32  `xml:"session_shutdown_timeout"`
	StartupTimeout                  int32  `xml:"startup_timeout"`
	SleepBeforeLeaderChangeMs       int32  `xml:"sleep_before_leader_change_ms"`
	RaftLogsLevel                   string `xml:"raft_logs_level"`
	RotateLogStorageInterval        uint64 `xml:"rotate_log_storage_interval"`
	SnapshotToKeep                  uint64 `xml:"snapshot_to_keep"`
	StaleLogGap                     uint64 `xml:"stale_log_gap"`
	FreshLogGap                     uint64 `xml:"fresh_log_gap"`
	MaxRequestQueueSize             uint64 `xml:"max_request_queue_size"`
	MaxRequestBatchSize             uint64 `xml:"max_request_batch_size"`
	MaxrequestBatchBytesSize        uint64 `xml:"max_request_batch_bytes_size"`
	MaxFlushBatchSize               uint64 `xml:"max_flush_batch_size"`
	MaxRequestsQuickBatchSize       uint64 `xml:"max_requests_quick_batch_size"`
	ForceSync                       bool   `xml:"force_sync"`
	CompressLogs                    bool   `xml:"compress_logs"`
	CompressSnapshotsWithZstdFormat bool   `xml:"compress_snapshots_with_zstd"`
	ConfigurationChangeTriesCount   uint64 `xml:"configuration_change_tries_count"`
	MaxLogFileSize                  uint64 `xml:"max_log_file_size"`
	LogFileOverallocateSize         uint64 `xml:"log_file_overallocate_size"`
	MinRequestSizeForCache          uint64 `xml:"min_request_size_for_cache"`
	RaftLimitsReconnectLimit        uint64 `xml:"raft_limits_reconnect_limit"`
	AsyncReplication                bool   `xml:"async_replication"`
}

type RaftConfiguration struct {
	Secure  bool `xml:"secure"`
	Servers []Server
}

type Server struct {
	XMLName xml.Name `xml:"server"`

	Id              int    `xml:"id"`
	Hostname        string `xml:"hostname"`
	Port            int    `xml:"port"`
	CanBecomeLeader bool   `xml:"can_become_leader"`
	Priority        int    `xml:"priority"`
	StartAsFollower bool   `xml:"start_as_follower"`
}
