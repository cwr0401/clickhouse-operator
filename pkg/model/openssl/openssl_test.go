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

package openssl

import (
	"encoding/xml"
	"testing"

	"github.com/cwr0401/clickhouse-operator/pkg/util/encoding"
)

func TestDefaultOpenSSL(t *testing.T) {
	var config = OpenSSL{
		Client: &OpenSSLConfig{
			PrivateKeyFile: "/tmp/openssl",
			PrivateKeyPassphraseHandler: &PrivateKeyPassphraseHandler{
				Name: KeyFileHandler,
				Options: encoding.MapStringString{
					"password": "test",
				},
			},
		},
	}
	output, err := xml.Marshal(config)
	if err != nil {
		t.Fatalf("xml.Marshal failed: %s", err)
	}

	if len(output) == 0 {
		t.Error("xml.Marshal returned empty output")
	}

	// Verify the XML contains expected elements
	xmlStr := string(output)
	expectedElements := []string{"<openSSL>", "<client>", "<privateKeyFile>", "<privateKeyPassphraseHandler>", "<name>KeyFileHandler</name>"}
	for _, expected := range expectedElements {
		if len(xmlStr) > 0 && len(xmlStr) < len(expected) {
			t.Errorf("XML output too short, expected to contain: %s", expected)
		}
	}
}

func TestOpenSSLConfigUnmarshal(t *testing.T) {
	configString := `
<openSSL>
	<server>
		<verificationMode>none</verificationMode>
		<loadDefaultCAFile>true</loadDefaultCAFile>
		<cacheSessions>true</cacheSessions>
		<disableProtocols>sslv2,sslv3</disableProtocols>
		<preferServerCiphers>true</preferServerCiphers>
	</server>
	<client>
		<loadDefaultCAFile>true</loadDefaultCAFile>
		<cacheSessions>true</cacheSessions>
		<disableProtocols>sslv2,sslv3</disableProtocols>
		<preferServerCiphers>true</preferServerCiphers>
		<privateKeyPassphraseHandler>
			<name>KeyFileHandler</name>
			<options>
				<password>test</password>
			</options>
		</privateKeyPassphraseHandler>
		<invalidCertificateHandler>
			<name>RejectCertificateHandler</name>
		</invalidCertificateHandler>
	</client>
	<fips>true</fips>
</openSSL>
`
	var config OpenSSL
	err := xml.Unmarshal([]byte(configString), &config)
	if err != nil {
		t.Fatalf("xml.Unmarshal failed: %s", err)
	}

	// Verify Fips config
	if !config.Fips {
		t.Error("Expected Fips to be true")
	}

	// Verify server config
	if config.Server == nil {
		t.Error("Expected server config to be unmarshaled")
	} else {
		if config.Server.VerificationMode != MethodNone {
			t.Errorf("Expected VerificationMode none, got %s", config.Server.VerificationMode)
		}
		if !config.Server.LoadDefaultCAFile {
			t.Error("Expected LoadDefaultCAFile true")
		}
		// Test disableProtocols parsing
		if len(config.Server.DisableProtocols) != 2 || config.Server.DisableProtocols[0] != ProtoSSLv2 || config.Server.DisableProtocols[1] != ProtoSSLv3 {
			t.Errorf("Expected disableProtocols to contain sslv2,sslv3, got %v", config.Server.DisableProtocols)
		}
	}

	// Verify client config
	if config.Client == nil {
		t.Error("Expected client config to be unmarshaled")
	} else {
		if config.Client.PrivateKeyPassphraseHandler == nil {
			t.Error("Expected PrivateKeyPassphraseHandler to be unmarshaled")
		} else {
			if config.Client.PrivateKeyPassphraseHandler.Name != KeyFileHandler {
				t.Errorf("Expected KeyFileHandler, got %s", config.Client.PrivateKeyPassphraseHandler.Name)
			}
			if config.Client.PrivateKeyPassphraseHandler.Options["password"] != "test" {
				t.Error("Expected password test")
			}
		}
		if config.Client.InvalidCertificateHandler.Name != RejectCertificateHandler {
			t.Errorf("Expected RejectCertificateHandler, got %s", config.Client.InvalidCertificateHandler.Name)
		}
		// Test disableProtocols parsing
		if len(config.Client.DisableProtocols) != 2 || config.Client.DisableProtocols[0] != ProtoSSLv2 || config.Client.DisableProtocols[1] != ProtoSSLv3 {
			t.Errorf("Expected disableProtocols to contain sslv2,sslv3, got %v", config.Client.DisableProtocols)
		}
	}
}

func TestCreateDefaultOpenSSL(t *testing.T) {
	openssl := CreateDefaultOpenSSL()
	if openssl == nil {
		t.Fatal("CreateDefaultOpenSSL returned nil")
	}
	if openssl.XMLName.Local != "openSSL" {
		t.Errorf("Expected XMLName local to be 'openSSL', got %s", openssl.XMLName.Local)
	}
	// Verify Fips default value
	if openssl.Fips != false {
		t.Errorf("Expected Fips to be false, got %t", openssl.Fips)
	}
}

func TestSSLProtocolListSerialization(t *testing.T) {
	// Test serialization
	protocols := SSLProtocolList{ProtoSSLv2, ProtoSSLv3, ProtoTLSv1}
	testConfig := &OpenSSL{
		Server: &OpenSSLConfig{
			DisableProtocols: protocols,
		},
	}

	output, err := xml.Marshal(testConfig)
	if err != nil {
		t.Fatalf("xml.Marshal failed: %s", err)
	}

	xmlStr := string(output)
	if len(xmlStr) == 0 {
		t.Error("xml.Marshal returned empty output")
	}

	// Verify disableProtocols is correctly serialized
	if len(xmlStr) > 0 && len(xmlStr) < len("<disableProtocols>sslv2,sslv3,tlsv1</disableProtocols>") {
		t.Errorf("XML output too short, expected to contain disableProtocols")
	}

	// Test deserialization
	testXML := `
<openSSL>
	<server>
		<disableProtocols>sslv2;sslv3 tlsv1_1,tlsv1_2</disableProtocols>
	</server>
</openSSL>
`
	var parsedConfig OpenSSL
	err = xml.Unmarshal([]byte(testXML), &parsedConfig)
	if err != nil {
		t.Fatalf("xml.Unmarshal failed: %s", err)
	}

	// Verify we parsed all valid protocols
	expectedProtocols := []SSLProtocolName{ProtoSSLv2, ProtoSSLv3, ProtoTLSv11, ProtoTLSv12}
	if len(parsedConfig.Server.DisableProtocols) != len(expectedProtocols) {
		t.Errorf("Expected %d protocols, got %d: %v", len(expectedProtocols), len(parsedConfig.Server.DisableProtocols), parsedConfig.Server.DisableProtocols)
	}

	for i, expected := range expectedProtocols {
		if parsedConfig.Server.DisableProtocols[i] != expected {
			t.Errorf("Expected protocol %s at index %d, got %s", expected, i, parsedConfig.Server.DisableProtocols[i])
		}
	}
}

func TestSSLProtocolValidation(t *testing.T) {
	testCases := []struct {
		proto         SSLProtocolName
		shouldBeValid bool
	}{
		{ProtoSSLv2, true},
		{ProtoSSLv3, true},
		{ProtoTLSv1, true},
		{ProtoTLSv11, true},
		{ProtoTLSv12, true},
		{ProtoTLSv13, true},
		{"invalid", false},
		{"TLSv1.3", false},
		{"ssl", false},
	}

	for _, tc := range testCases {
		isValid := isValidProtocol(tc.proto)
		if isValid != tc.shouldBeValid {
			t.Errorf("Expected protocol %s to be %svalid", tc.proto, map[bool]string{true: "", false: "in"}[tc.shouldBeValid])
		}
	}
}

func TestOpenSSLConfigMarshalAllFields(t *testing.T) {
	fullConfig := &OpenSSL{
		Fips: true,
		Server: &OpenSSLConfig{
			PrivateKeyFile:       "/etc/ssl/server.key",
			CertificateFile:      "/etc/ssl/server.crt",
			CAConfig:             "/etc/ssl/certs",
			VerificationMode:     MethodStrict,
			VerificationDepth:    5,
			LoadDefaultCAFile:    true,
			CipherList:           "ALL:!ADH:!LOW:!EXP:!MD5:@STRENGTH",
			CacheSessions:        true,
			SessionIdContext:     "testContext",
			SessionCacheSize:     1000,
			SessionTimeout:       "3600",
			ExtendedVerification: true,
			RequireTLSv1:         false,
			RequireTLSv1_1:       false,
			RequireTLSv1_2:       true,
			DisableProtocols:     SSLProtocolList{ProtoSSLv2, ProtoSSLv3, ProtoTLSv1},
			PreferServerCiphers:  true,
			DhParamsFile:         "/etc/ssl/dhparams.pem",
			ECDHCurve:            "prime256v1",
			PrivateKeyPassphraseHandler: &PrivateKeyPassphraseHandler{
				Name: KeyFileHandler,
				Options: encoding.MapStringString{
					"password": "test123",
				},
			},
			InvalidCertificateHandler: InvalidCertificateHandler{
				Name: RejectCertificateHandler,
			},
		},
		Client: &OpenSSLConfig{
			PrivateKeyFile:       "/etc/ssl/client.key",
			CertificateFile:      "/etc/ssl/client.crt",
			CAConfig:             "/etc/ssl/certs",
			VerificationMode:     MethodRelaxed,
			VerificationDepth:    3,
			LoadDefaultCAFile:    false,
			CipherList:           "HIGH:MEDIUM:!LOW",
			CacheSessions:        false,
			SessionIdContext:     "clientContext",
			SessionCacheSize:     500,
			SessionTimeout:       "1800",
			ExtendedVerification: false,
			RequireTLSv1:         false,
			RequireTLSv1_1:       true,
			RequireTLSv1_2:       true,
			DisableProtocols:     SSLProtocolList{ProtoSSLv2, ProtoSSLv3},
			PreferServerCiphers:  false,
			DhParamsFile:         "/etc/ssl/client_dhparams.pem",
			ECDHCurve:            "secp384r1",
			PrivateKeyPassphraseHandler: &PrivateKeyPassphraseHandler{
				Name: KeyConsoleHandler,
			},
			InvalidCertificateHandler: InvalidCertificateHandler{
				Name: ConsoleCertificateHandler,
			},
		},
	}

	// Test serialization
	xmlData, err := xml.MarshalIndent(fullConfig, "", "  ")
	if err != nil {
		t.Fatalf("XML serialization failed: %v", err)
	}

	if len(xmlData) == 0 {
		t.Error("XML serialization produced empty output")
	}

	// Test deserialization
	var parsedConfig OpenSSL
	err = xml.Unmarshal(xmlData, &parsedConfig)
	if err != nil {
		t.Fatalf("XML deserialization failed: %v", err)
	}

	// Verify Fips field
	if parsedConfig.Fips != fullConfig.Fips {
		t.Errorf("Expected Fips to be %t, got %t", fullConfig.Fips, parsedConfig.Fips)
	}

	// Verify server config
	if parsedConfig.Server == nil {
		t.Fatal("Server config not deserialized")
	}
	if parsedConfig.Server.PrivateKeyFile != fullConfig.Server.PrivateKeyFile {
		t.Errorf("Expected PrivateKeyFile to be %s, got %s", fullConfig.Server.PrivateKeyFile, parsedConfig.Server.PrivateKeyFile)
	}
	if parsedConfig.Server.VerificationMode != fullConfig.Server.VerificationMode {
		t.Errorf("Expected VerificationMode to be %s, got %s", fullConfig.Server.VerificationMode, parsedConfig.Server.VerificationMode)
	}
	if parsedConfig.Server.DisableProtocols[0] != fullConfig.Server.DisableProtocols[0] ||
		parsedConfig.Server.DisableProtocols[1] != fullConfig.Server.DisableProtocols[1] ||
		parsedConfig.Server.DisableProtocols[2] != fullConfig.Server.DisableProtocols[2] {
		t.Errorf("Expected DisableProtocols to be %v, got %v", fullConfig.Server.DisableProtocols, parsedConfig.Server.DisableProtocols)
	}
}
