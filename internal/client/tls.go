package client

import (
	"crypto/x509"
	"errors"
)

func newCertPool(pem []byte) (*x509.CertPool, error) {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, errors.New("ca_cert does not contain any valid PEM certificate")
	}
	return pool, nil
}
