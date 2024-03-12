package openssl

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

/// An exemplary documentation which sets either the server or client default context and creates
/// a PrivateKeyPassphraseHandler that reads the password from the XML file looks like this:
///
///    <AppConfig>
///       <openSSL>
///          <server|client>
///            <privateKeyFile>mycert.key</privateKeyFile>
///            <certificateFile>mycert.crt</certificateFile>
///            <caConfig>rootcert.pem</caConfig>
///            <verificationMode>none|relaxed|strict|once</verificationMode>
///            <verificationDepth>1..9</verificationDepth>
///            <loadDefaultCAFile>true|false</loadDefaultCAFile>
///            <cipherList>ALL:!ADH:!LOW:!EXP:!MD5:!3DES:@STRENGTH</cipherList>
///            <preferServerCiphers>true|false</preferServerCiphers>
///            <privateKeyPassphraseHandler>
///                <name>KeyFileHandler</name>
///                <options>
///                    <password>test</password>
///                </options>
///            </privateKeyPassphraseHandler>
///            <invalidCertificateHandler>
///                 <name>RejectCertificateHandler</name>
///            </invalidCertificateHandler>
///            <cacheSessions>true|false</cacheSessions>
///            <sessionIdContext>someString</sessionIdContext> <!-- server only -->
///            <sessionCacheSize>0..n</sessionCacheSize>       <!-- server only -->
///            <sessionTimeout>0..n</sessionTimeout>           <!-- server only -->
///            <extendedVerification>true|false</extendedVerification>
///            <requireTLSv1>true|false</requireTLSv1>
///            <requireTLSv1_1>true|false</requireTLSv1_1>
///            <requireTLSv1_2>true|false</requireTLSv1_2>
///            <disableProtocols>sslv2,sslv3,tlsv1,tlsv1_1,tlsv1_2</disableProtocols>
///            <dhParamsFile>dh.pem</dhParamsFile>
///            <ecdhCurve>prime256v1</ecdhCurve>
///          </server|client>
///          <fips>false</fips>
///       </openSSL>
///    </AppConfig>
///
/// Following is a list of supported configuration properties. Property names must always
/// be prefixed with openSSL.server or openSSL.client. Some properties are only supported
/// for servers.
///
///    - privateKeyFile (string): The path to the file containing the private key for the certificate
///      in PEM format (or containing both the private key and the certificate).
///    - certificateFile (string): The Path to the file containing the server's or client's certificate
///      in PEM format. Can be omitted if the the file given in privateKeyFile contains the certificate as well.
///    - caConfig (string): The path to the file or directory containing the trusted root certificates.
///    - verificationMode (string): Specifies whether and how peer certificates are validated (see
///      the Context class for details). Valid values are none, relaxed, strict, once.
///    - verificationDepth (integer, 1-9): Sets the upper limit for verification chain sizes. Verification
///      will fail if a certificate chain larger than this is encountered.
///    - loadDefaultCAFile (boolean): Specifies whether the builtin CA certificates from OpenSSL are used.
///    - cipherList (string): Specifies the supported ciphers in OpenSSL notation
///      (e.g. "ALL:!ADH:!LOW:!EXP:!MD5:@STRENGTH").
///    - preferServerCiphers (bool): When choosing a cipher, use the server's preferences instead of the
///      client preferences. When not called, the SSL server will always follow the clients
///      preferences. When called, the SSL/TLS server will choose following its own
///      preferences.
///    - privateKeyPassphraseHandler.name (string): The name of the class (subclass of PrivateKeyPassphraseHandler)
///      used for obtaining the passphrase for accessing the private key.
///    - privateKeyPassphraseHandler.options.password (string): The password to be used by KeyFileHandler.
///    - invalidCertificateHandler.name: The name of the class (subclass of CertificateHandler)
///      used for confirming invalid certificates.
///    - cacheSessions (boolean): Enables or disables session caching.
///    - sessionIdContext (string): contains the application's unique session ID context, which becomes
///      part of each session identifier generated by the server. Can be an arbitrary sequence
///      of bytes with a maximum length of SSL_MAX_SSL_SESSION_ID_LENGTH. Should be specified
///      for a server to enable session caching. Should be specified even if session caching
///      is disabled to avoid problems with clients that request session caching (e.g. Firefox 3.6).
///      If not specified, defaults to ${application.name}.
///    - sessionCacheSize (integer): Sets the maximum size of the server session cache, in number of
///      sessions. The default size (according to OpenSSL documentation) is 1024*20, which may be too
///      large for many applications, especially on embedded platforms with limited memory.
///      Specifying a size of 0 will set an unlimited cache size.
///    - sessionTimeout (integer):  Sets the timeout (in seconds) of cached sessions on the server.
///    - extendedVerification (boolean): Enable or disable the automatic post-connection
///      extended certificate verification.
///    - requireTLSv1 (boolean): Require a TLSv1 connection.
///    - requireTLSv1_1 (boolean): Require a TLSv1.1 connection.
///    - requireTLSv1_2 (boolean): Require a TLSv1.2 connection.
///    - disableProtocols (string): A comma-separated list of protocols that should be
///      disabled. Valid protocol names are sslv2, sslv3, tlsv1, tlsv1_1, tlsv1_2.
///    - dhParamsFile (string): Specifies a file containing Diffie-Hellman parameters.
///      If not specified or empty, the default parameters are used.
///    - ecdhCurve (string): Specifies the name of the curve to use for ECDH, based
///      on the curve names specified in RFC 4492. Defaults to "prime256v1".
///    - fips: Enable or disable OpenSSL FIPS mode. Only supported if the OpenSSL version
///      that this library is built against supports FIPS mode.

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
	VerificationMode string `xml:"verificationMode,omitempty"`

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
	SessionTimeout string `xml:"sessionTimeoutSecond,omitempty"`

	// If enabled, verify that the certificate CN or SAN matches the peer hostname.
	// Default is false
	ExtendedVerification bool `xml:"extendedVerification,omitempty"`

	// Require a TLSv1 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1 bool `xml:"requireTLSv1,omitempty"`

	// Require a TLSv1.1 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1_1 bool `xml:"requireTlSv11,omitempty"`

	// Require a TLSv1.2 connection. Acceptable values: `true`, `false`.
	// Default is false.
	RequireTLSv1_2 bool `xml:"requireTlSv12,omitempty"`

	// Class (PrivateKeyPassphraseHandler subclass) that requests the passphrase for accessing the private key.
	// For example:
	// `<privateKeyPassphraseHandler>`,
	//   `<name>KeyFileHandler</name>`,
	//   `<options><password>test</password></options>`,
	// `</privateKeyPassphraseHandler>`.
	PrivateKeyPassphraseHandler PrivateKeyPassphraseHandler `xml:"privateKeyPassphraseHandler,omitempty"`

	// Class (a subclass of CertificateHandler) for verifying invalid certificates.
	// Default is `ConsoleCertificateHandler`
	InvalidCertificateHandler InvalidCertificateHandler `xml:"invalidCertificateHandler,omitempty"`

	// Protocols that are not allowed to use.
	// Possible values: sslv2;sslv3;tlsv1;tlsv1_1;tlsv1_2;tlsv1_3
	// Default is "".
	DisableProtocols []SSLProtocolName `xml:"disableProtocols,omitempty"`

	// Preferred server ciphers on the client.
	// Default is false.
	PreferServerCiphers bool `xml:"preferServerCiphers,omitempty"`

	//
	DhParamsFile string `xml:"dhParamsFile,omitempty"`

	// Specifies the name of the curve to use for ECDH, based
	// on the curve names specified in RFC 4492.
	// Defaults to "prime256v1".
	ECDHCurve string `xml:"ecdhCurve,omitempty"`

	// Enable or disable OpenSSL FIPS mode. Only supported if the OpenSSL version
	// that this library is built against supports FIPS mode.
	// Default is false.
	Fips bool `xml:"fips,omitempty"`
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
	Options map[string]string `xml:"options,omitempty"`
}

type OpenSSL struct {
	Server OpenSSLConfig `xml:"server,omitempty"`
	Client OpenSSLConfig `xml:"client,omitempty"`
}
