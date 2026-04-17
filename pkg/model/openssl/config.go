package openssl

import (
	"encoding/xml"

	"github.com/cwr0401/clickhouse-operator/pkg/util/encoding"
)

type OpenSSLVerificationMode string

const (
	MethodRelaxed OpenSSLVerificationMode = "relaxed"
	MethodStrict  OpenSSLVerificationMode = "strict"
	MethodOnce    OpenSSLVerificationMode = "once"
	MethodNone    OpenSSLVerificationMode = "none"
)

type CertificateHandler string

const (
	ConsoleCertificateHandler CertificateHandler = "ConsoleCertificateHandler"
	AcceptCertificateHandler  CertificateHandler = "AcceptCertificateHandler"
	RejectCertificateHandler  CertificateHandler = "RejectCertificateHandler"
)

type KeyPassphraseHandler string

const (
	KeyConsoleHandler KeyPassphraseHandler = "KeyConsoleHandler"
	KeyFileHandler    KeyPassphraseHandler = "KeyFileHandler"
)

type SSLProtocolName string

const (
	ProtoSSLv2  SSLProtocolName = "sslv2"
	ProtoSSLv3  SSLProtocolName = "sslv3"
	ProtoTLSv1  SSLProtocolName = "tlsv1"
	ProtoTLSv11 SSLProtocolName = "tlsv1_1"
	ProtoTLSv12 SSLProtocolName = "tlsv1_2"
	ProtoTLSv13 SSLProtocolName = "tlsv1_3"
)

// SSLProtocolList 表示 SSL 协议列表，用于处理逗号或分号分隔的字符串
type SSLProtocolList []SSLProtocolName

// MarshalXML 自定义 XML 序列化方法，将协议列表转换为逗号分隔的字符串
func (p SSLProtocolList) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if len(p) == 0 {
		return nil
	}

	// 将协议列表转换为逗号分隔的字符串
	var protocolStr string
	for i, proto := range p {
		if i > 0 {
			protocolStr += ","
		}
		protocolStr += string(proto)
	}

	return e.EncodeElement(protocolStr, start)
}

// UnmarshalXML 自定义 XML 反序列化方法，将逗号或分号分隔的字符串转换为协议列表
func (p *SSLProtocolList) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var protocolStr string
	if err := d.DecodeElement(&protocolStr, &start); err != nil {
		return err
	}

	// 解析逗号或分号分隔的字符串
	var protocols []SSLProtocolName
	if protocolStr != "" {
		// 支持逗号、分号、空格分隔
		delimiters := []byte{',', ';', ' '}
		start := 0

		for i := 0; i <= len(protocolStr); i++ {
			if i == len(protocolStr) || contains(delimiters, protocolStr[i]) {
				if i > start {
					proto := SSLProtocolName(protocolStr[start:i])
					// 验证协议名称是否有效
					if isValidProtocol(proto) {
						protocols = append(protocols, proto)
					}
				}
				start = i + 1
			}
		}
	}

	*p = protocols
	return nil
}

// isValidProtocol 验证协议名称是否有效
func isValidProtocol(proto SSLProtocolName) bool {
	switch proto {
	case ProtoSSLv2, ProtoSSLv3, ProtoTLSv1, ProtoTLSv11, ProtoTLSv12, ProtoTLSv13:
		return true
	default:
		return false
	}
}

// contains 检查字节是否在字节数组中
func contains(b []byte, c byte) bool {
	for _, v := range b {
		if v == c {
			return true
		}
	}
	return false
}


type OpenSSLConfig struct {

	// The path to the file with the secret key of the PEM certificate.
	// The file may contain a key and certificate at the same time.
	PrivateKeyFile string `xml:"privateKeyFile,omitempty"`

	// The path to the client/server certificate file in PEM format.
	// You can omit it if `privateKeyFile` contains the certificate.
	CertificateFile string `xml:"certificateFile,omitempty"`

	// The path to the file or directory that contains trusted CA certificates.
	// If this points to a file, it must be in PEM format and can contain several CA certificates.
	// If this points to a directory, it must contain one .pem file per CA certificate.
	// The filenames are looked up by the CA subject name hash value.
	// Details can be found in the man page of [SSL_CTX_load_verify_locations](https://www.openssl.org/docs/man3.0/man3/SSL_CTX_load_verify_locations.html).
	CAConfig string `xml:"caConfig,omitempty"`

	// The method for checking the node’s certificates.
	// Details are in the description of the [Context](https://github.com/ClickHouse-Extras/poco/blob/master/NetSSL_OpenSSL/include/Poco/Net/Context.h) class.
	// Possible values: `none`, `relaxed`, `strict`, `once`.
	// Default is "relaxed".
	VerificationMode OpenSSLVerificationMode `xml:"verificationMode,omitempty"`

	// The maximum length of the verification chain. Verification will fail if the certificate chain length exceeds the set value.
	// Default is 9.
	VerificationDepth uint `xml:"verificationDepth,omitempty"`

	// Wether built-in CA certificates for OpenSSL will be used.
	// ClickHouse assumes that builtin CA certificates are in the file `/etc/ssl/cert.pem` (resp. the directory `/etc/ssl/certs`)
	// or in file (resp. directory) specified by the environment variable `SSL_CERT_FILE` (resp. `SSL_CERT_DIR`).
	LoadDefaultCAFile bool `xml:"loadDefaultCAFile,omitempty"`

	// Supported OpenSSL encryptions.
	// Default is `ALL:!ADH:!LOW:!EXP:!MD5:@STRENGTH`.
	CipherList string `xml:"cipherList,omitempty"`

	// Enables or disables caching sessions.
	// Must be used in combination with `sessionIdContext`.
	// Acceptable values: `true`, `false`.
	// Default is `false`.
	CacheSessions bool `xml:"cacheSessions,omitempty"`

	// A unique set of random characters that the server appends to each generated identifier.
	// The length of the string must not exceed `SSL_MAX_SSL_SESSION_ID_LENGTH`.
	// This parameter is always recommended since it helps avoid problems both if the server caches the session and
	// if the client requested caching.
	// Default value: `${application.name}`
	SessionIdContext string `xml:"sessionIdContext,omitempty"`

	// The maximum number of sessions that the server caches.
	// A value of 0 means unlimited sessions.
	// Default is [1024\*20](https://github.com/ClickHouse/boringssl/blob/master/include/openssl/ssl.h#L1978).
	SessionCacheSize uint64 `xml:"sessionCacheSize,omitempty"`

	// Time for caching the session on the server.
	// Default is [2h](https://github.com/ClickHouse/boringssl/blob/master/include/openssl/ssl.h#L1926)
	SessionTimeout string `xml:"sessionTimeout,omitempty"`

	// If enabled, verify that the certificate CN or SAN matches the peer hostname.
	// Default is false
	ExtendedVerification bool `xml:"extendedVerification,omitempty"`

	// Require a TLSv1 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1 bool `xml:"requireTLSv1,omitempty"`

	// Require a TLSv1.1 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1_1 bool `xml:"requireTLSv1_1,omitempty"`

	// Require a TLSv1.2 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1_2 bool `xml:"requireTLSv1_2,omitempty"`

	// Class (PrivateKeyPassphraseHandler subclass) that requests the passphrase for accessing the private key.
	// For example:
	// `<privateKeyPassphraseHandler>`,
	//   `<name>KeyFileHandler</name>`,
	//   `<options><password>test</password></options>`,
	// `</privateKeyPassphraseHandler>`.
	PrivateKeyPassphraseHandler *PrivateKeyPassphraseHandler `xml:"privateKeyPassphraseHandler,omitempty"`

	// Class (a subclass of CertificateHandler) for verifying invalid certificates.
	// Default is `ConsoleCertificateHandler`
	InvalidCertificateHandler InvalidCertificateHandler `xml:"invalidCertificateHandler,omitempty"`

	// Protocols that are not allowed to use.
	// Possible values: sslv2;sslv3;tlsv1;tlsv1_1;tlsv1_2;tlsv1_3
	// Default is "".
	DisableProtocols SSLProtocolList `xml:"disableProtocols,omitempty"`

	// Preferred server ciphers on the client.
	// Default is false.
	PreferServerCiphers bool `xml:"preferServerCiphers,omitempty"`

	//
	DhParamsFile string `xml:"dhParamsFile,omitempty"`

	// Specifies the name of the curve to use for ECDH, based
	// on the curve names specified in RFC 4492.
	// Defaults to "prime256v1".
	ECDHCurve string `xml:"ecdhCurve,omitempty"`
}

type InvalidCertificateHandler struct {
	// Default is `ConsoleCertificateHandler`
	Name CertificateHandler `xml:"name,omitempty"`
}

type PrivateKeyPassphraseHandler struct {
	// Name of the PrivateKeyPassphraseHandler subclass.
	// Default is `KeyConsoleHandler`.
	Name KeyPassphraseHandler `xml:"name,omitempty"`

	// Options for the PrivateKeyPassphraseHandler subclass.
	Options encoding.MapStringString `xml:"options,omitempty"`
}

type OpenSSL struct {
	XMLName xml.Name       `xml:"openSSL"`
	Server  *OpenSSLConfig `xml:"server,omitempty"`
	Client  *OpenSSLConfig `xml:"client,omitempty"`
	Fips    bool           `xml:"fips,omitempty"`
}

func CreateDefaultOpenSSL() *OpenSSL {
	return &OpenSSL{
		XMLName: xml.Name{
			Local: "openSSL",
		},
		Fips: false,
	}

}
