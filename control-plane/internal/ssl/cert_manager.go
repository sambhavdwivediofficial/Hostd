package ssl

import (
	"crypto/tls"
	"net"
	"time"
)

type CertStatus struct {
	Valid    bool      `json:"valid"`
	Issuer   string    `json:"issuer,omitempty"`
	NotAfter time.Time `json:"not_after,omitempty"`
	Error    string    `json:"error,omitempty"`
}

func CheckStatus(hostname string) CertStatus {
	dialer := &net.Dialer{Timeout: 10 * time.Second}

	conn, err := tls.DialWithDialer(dialer, "tcp", hostname+":443", &tls.Config{ServerName: hostname})
	if err != nil {
		return CertStatus{Valid: false, Error: err.Error()}
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return CertStatus{Valid: false, Error: "no certificate presented"}
	}

	cert := certs[0]
	return CertStatus{
		Valid:    time.Now().Before(cert.NotAfter),
		Issuer:   cert.Issuer.CommonName,
		NotAfter: cert.NotAfter,
	}
}
