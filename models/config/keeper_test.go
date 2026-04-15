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

package config

import (
	"encoding/xml"
	"testing"

	"gotest.tools/v3/assert"
)

const embedded_keeper_config_xml = `
<clickhouse>
    <logger>
        <level>trace</level>
        <console>true</console>
    </logger>

    <keeper_server>
        <tcp_port>9181</tcp_port>
        <server_id>1</server_id>
        <log_storage_path>./keeper_log</log_storage_path>
        <snapshot_storage_path>./keeper_snapshot</snapshot_storage_path>

        <raft_configuration>
            <server>
                <id>1</id>
                <hostname>localhost</hostname>
                <port>9234</port>
            </server>
        </raft_configuration>
    </keeper_server>
</clickhouse>
`

const keeper_config_xml = `
<clickhouse>
    <logger>
        <!-- Possible levels [1]:

          - none (turns off logging)
          - fatal
          - critical
          - error
          - warning
          - notice
          - information
          - debug
          - trace

            [1]: https://github.com/pocoproject/poco/blob/poco-1.9.4-release/Foundation/include/Poco/Logger.h#L105-L114
        -->
        <level>trace</level>
        <log>/var/log/clickhouse-keeper/clickhouse-keeper.log</log>
        <errorlog>/var/log/clickhouse-keeper/clickhouse-keeper.err.log</errorlog>
        <!-- Rotation policy
             See https://github.com/pocoproject/poco/blob/poco-1.9.4-release/Foundation/include/Poco/FileChannel.h#L54-L85
          -->
        <size>1000M</size>
        <count>10</count>
        <!-- <console>1</console> --> <!-- Default behavior is autodetection (log to console if not daemon mode and is tty) -->
    </logger>

    <max_connections>4096</max_connections>

    <keeper_server>
            <tcp_port>9181</tcp_port>

            <!-- Must be unique among all keeper serves -->
            <server_id>1</server_id>

            <log_storage_path>/var/lib/clickhouse/coordination/logs</log_storage_path>
            <snapshot_storage_path>/var/lib/clickhouse/coordination/snapshots</snapshot_storage_path>

            <coordination_settings>
                <operation_timeout_ms>10000</operation_timeout_ms>
                <min_session_timeout_ms>10000</min_session_timeout_ms>
                <session_timeout_ms>100000</session_timeout_ms>
                <raft_logs_level>information</raft_logs_level>
                <!-- All settings listed in https://github.com/ClickHouse/ClickHouse/blob/master/src/Coordination/CoordinationSettings.h -->
            </coordination_settings>

            <!-- enable sanity hostname checks for cluster configuration (e.g. if localhost is used with remote endpoints) -->
            <hostname_checks_enabled>true</hostname_checks_enabled>
            <raft_configuration>
                <server>
                    <id>1</id>

                    <!-- Internal port and hostname -->
                    <hostname>localhost</hostname>
                    <port>9234</port>
                </server>

                <!-- Add more servers here -->

            </raft_configuration>
    </keeper_server>


    <openSSL>
      <server>
            <!-- Used for secure tcp port -->
            <!-- openssl req -subj "/CN=localhost" -new -newkey rsa:2048 -days 365 -nodes -x509 -keyout /etc/clickhouse-server/server.key -out /etc/clickhouse-server/server.crt -->
            <certificateFile>/etc/clickhouse-keeper/server.crt</certificateFile>
            <privateKeyFile>/etc/clickhouse-keeper/server.key</privateKeyFile>
            <!-- dhparams are optional. You can delete the <dhParamsFile> element.
                 To generate dhparams, use the following command:
                  openssl dhparam -out /etc/clickhouse-keeper/dhparam.pem 4096
                 Only file format with BEGIN DH PARAMETERS is supported.
              -->
            <dhParamsFile>/etc/clickhouse-keeper/dhparam.pem</dhParamsFile>
            <verificationMode>none</verificationMode>
            <loadDefaultCAFile>true</loadDefaultCAFile>
            <cacheSessions>true</cacheSessions>
            <disableProtocols>sslv2,sslv3</disableProtocols>
            <preferServerCiphers>true</preferServerCiphers>
        </server>
    </openSSL>

</clickhouse>
`

func TestCreateDefaultKeeperConfiguration(t *testing.T) {
	cfg := CreateDefaultKeeperConfiguration()
	cfg_xml, err := xml.Marshal(cfg)
	if err != nil {
		t.Errorf("XML Marshal failed: %s\n", err.Error())
	}
	t.Logf("%s\n", cfg_xml)
	embedded_keeper_cfg := ClickHouseKeeperConfig{}
	err = xml.Unmarshal([]byte(embedded_keeper_config_xml), &embedded_keeper_cfg)
	if err != nil {
		t.Errorf("XML UnMarshal failed: %s\n", err.Error())
	}
	t.Logf("%v\n", embedded_keeper_cfg)
	assert.DeepEqual(t, cfg, embedded_keeper_cfg)
}

func TestCreateKeeperConfiguration(t *testing.T) {
	cfg_xml := `
	<clickhouse>
    <logger>
        <!-- Possible levels [1]:

          - none (turns off logging)
          - fatal
          - critical
          - error
          - warning
          - notice
          - information
          - debug
          - trace

            [1]: https://github.com/pocoproject/poco/blob/poco-1.9.4-release/Foundation/include/Poco/Logger.h#L105-L114
        -->
        <level>trace</level>
        <log>/var/log/clickhouse-keeper/clickhouse-keeper.log</log>
        <errorlog>/var/log/clickhouse-keeper/clickhouse-keeper.err.log</errorlog>
        <!-- Rotation policy
             See https://github.com/pocoproject/poco/blob/poco-1.9.4-release/Foundation/include/Poco/FileChannel.h#L54-L85
          -->
        <size>1000M</size>
        <count>10</count>
        <!-- <console>1</console> --> <!-- Default behavior is autodetection (log to console if not daemon mode and is tty) -->
    </logger>

    <max_connections>4096</max_connections>

    <keeper_server>
            <tcp_port>9181</tcp_port>

            <!-- Must be unique among all keeper serves -->
            <server_id>1</server_id>

            <log_storage_path>/var/lib/clickhouse/coordination/logs</log_storage_path>
            <snapshot_storage_path>/var/lib/clickhouse/coordination/snapshots</snapshot_storage_path>

            <coordination_settings>
                <operation_timeout_ms>10000</operation_timeout_ms>
                <min_session_timeout_ms>10000</min_session_timeout_ms>
                <session_timeout_ms>100000</session_timeout_ms>
                <raft_logs_level>information</raft_logs_level>
                <!-- All settings listed in https://github.com/ClickHouse/ClickHouse/blob/master/src/Coordination/CoordinationSettings.h -->
            </coordination_settings>

            <!-- enable sanity hostname checks for cluster configuration (e.g. if localhost is used with remote endpoints) -->
            <hostname_checks_enabled>true</hostname_checks_enabled>
            <raft_configuration>
                <server>
                    <id>1</id>

                    <!-- Internal port and hostname -->
                    <hostname>localhost</hostname>
                    <port>9234</port>
                </server>

                <!-- Add more servers here -->

            </raft_configuration>
    </keeper_server>


    <openSSL>
      <server>
            <!-- Used for secure tcp port -->
            <!-- openssl req -subj "/CN=localhost" -new -newkey rsa:2048 -days 365 -nodes -x509 -keyout /etc/clickhouse-server/server.key -out /etc/clickhouse-server/server.crt -->
            <certificateFile>/etc/clickhouse-keeper/server.crt</certificateFile>
            <privateKeyFile>/etc/clickhouse-keeper/server.key</privateKeyFile>
            <!-- dhparams are optional. You can delete the <dhParamsFile> element.
                 To generate dhparams, use the following command:
                  openssl dhparam -out /etc/clickhouse-keeper/dhparam.pem 4096
                 Only file format with BEGIN DH PARAMETERS is supported.
              -->
            <dhParamsFile>/etc/clickhouse-keeper/dhparam.pem</dhParamsFile>
            <verificationMode>none</verificationMode>
            <loadDefaultCAFile>true</loadDefaultCAFile>
            <cacheSessions>true</cacheSessions>
            <disableProtocols>sslv2,sslv3</disableProtocols>
            <preferServerCiphers>true</preferServerCiphers>
        </server>
    </openSSL>

	</clickhouse>
`
	keeper_cfg := ClickHouseKeeperConfig{}
	err := xml.Unmarshal([]byte(cfg_xml), &keeper_cfg)
	if err != nil {
		t.Errorf("XML UnMarshal failed: %s\n", err.Error())
	}
	// t.Logf("%v\n", keeper_cfg)

	cfg := ClickHouseKeeperConfig{
		XMLName: xml.Name{
			Local: "clickhouse",
		},
		Logger: &Logger{
			XMLName: xml.Name{
				Local: "logger",
			},
			Level:    LoggerLevelTrace,
			Log:      "/var/log/clickhouse-keeper/clickhouse-keeper.log",
			ErrorLog: "/var/log/clickhouse-keeper/clickhouse-keeper.err.log",
			Size:     "1000M",
			Count:    10,
		},
		MaxConnections: 4096,
		KeeperServer: &ClickHouseKeeperServerConfig{
			TcpPort:             9181,
			ServerID:            1,
			LogStoragePath:      "/var/lib/clickhouse/coordination/logs",
			SnapshotStoragePath: "/var/lib/clickhouse/coordination/snapshots",
			CoordinationSettings: &CoordinationSettings{
				OperationTimeoutMs:  10000,
				MinSessionTimeoutMs: 10000,
				SessionTimeoutMs:    100000,
				RaftLogsLevel:       LoggerLevelInformation,
			},
			HostnameChecksEnabled: false,
			RaftConfiguration: &RaftConfiguration{
				Server: []*KeeperRaftServer{
					{
						ID:       1,
						Hostname: "localhost",
						Port:     9234,
					},
				},
			},
		},
		OpenSSL: &OpenSSL{
			XMLName: xml.Name{
				Local: "openSSL",
			},
			Server: &OpenSSLConfig{
				CertificateFile:     "/etc/clickhouse-keeper/server.crt",
				PrivateKeyFile:      "/etc/clickhouse-keeper/server.key",
				DhParamsFile:        "/etc/clickhouse-keeper/dhparam.pem",
				VerificationMode:    MethodNone,
				LoadDefaultCAFile:   true,
				CacheSessions:       true,
				DisableProtocols:    "sslv2,sslv3",
				PreferServerCiphers: true,
			},
		},
	}
	output, err := xml.Marshal(cfg)
	if err == nil {
		t.Logf("%s\n", output)
	}
	assert.DeepEqual(t, cfg, keeper_cfg)

}
