package trust

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCACerts(t *testing.T) {
	t.Parallel()

	certFile := "testCA.pem"
	pool := New()
	pool.AddCAFile(certFile)

	certs, err := pool.CACerts()
	require.NoError(t, err)
	require.NotNil(t, certs)

	certPEM, err := os.ReadFile(certFile)
	require.NoError(t, err)

	block, remaining := pem.Decode(certPEM)
	require.NotNil(t, block)
	assert.Empty(t, remaining)

	cert, err := x509.ParseCertificate(block.Bytes)
	require.NoError(t, err)

	opts := x509.VerifyOptions{
		Roots:       certs,
		CurrentTime: cert.NotBefore.Add(time.Second),
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}
	chains, err := cert.Verify(opts)
	require.NoError(t, err)
	assert.NotEmpty(t, chains)
}

func TestCACertsMissingFile(t *testing.T) {
	t.Parallel()

	pool := New()
	pool.AddCAFile(filepath.Join(t.TempDir(), "missing.pem"))

	certs, err := pool.CACerts()
	assert.ErrorContains(t, err, "failed to read cert file")
	assert.Nil(t, certs)
}

func TestCACertsInvalidPEM(t *testing.T) {
	t.Parallel()

	certFile := filepath.Join(t.TempDir(), "invalid.pem")
	err := os.WriteFile(certFile, []byte("not a certificate"), 0600)
	require.NoError(t, err)

	pool := New()
	pool.AddCAFile(certFile)

	certs, err := pool.CACerts()
	assert.ErrorContains(t, err, "failed to append cert file")
	assert.Nil(t, certs)
}
