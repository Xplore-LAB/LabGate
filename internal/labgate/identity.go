//go:build windows && !preview

package labgate

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"os"
	"time"
)

// Windows network-logon tokens need not be able to inspect the service
// manager. Use a fresh per-process certificate on the existing local pipe.
// Only the system and administrators can modify this public file.
const publicCert = home + "\\entry.cer"
const localIdentity = "labgate.localhost"

func instanceIdentity(path string) (tls.Certificate, error) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return tls.Certificate{}, e
	}
	now := time.Now()
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if e != nil {
		return tls.Certificate{}, e
	}
	serial.Add(serial, big.NewInt(1))
	spec := &x509.Certificate{SerialNumber: serial, DNSNames: []string{localIdentity}, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(3, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, spec, spec, pub, key)
	if e != nil {
		return tls.Certificate{}, e
	}
	if e = os.WriteFile(path, der, 0644); e != nil {
		return tls.Certificate{}, e
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
func pipeRole(name string) string {
	if name == channel {
		return "labgate-enroll-v1"
	}
	return "unsupported-role"
}
func secureListener(raw net.Listener, key tls.Certificate, name string) net.Listener {
	return tls.NewListener(raw, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{key}, NextProtos: []string{pipeRole(name)}, SessionTicketsDisabled: true})
}
func checkEntry(c net.Conn, path, name string) (net.Conn, error) {
	der, e := os.ReadFile(path)
	if e != nil || len(der) > 8192 {
		return nil, errService
	}
	cert, e := x509.ParseCertificate(der)
	if e != nil {
		return nil, errService
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	role := pipeRole(name)
	tc := tls.Client(c, &tls.Config{RootCAs: roots, ServerName: localIdentity, MinVersion: tls.VersionTLS13, NextProtos: []string{role}})
	if tc.Handshake() != nil {
		return nil, errService
	}
	st := tc.ConnectionState()
	if st.NegotiatedProtocol != role || len(st.PeerCertificates) != 1 || !bytes.Equal(st.PeerCertificates[0].Raw, der) {
		return nil, errService
	}
	return tc, nil
}
