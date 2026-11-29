package trust

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"testing"
	"time"

	"github.com/franela/goblin"
	. "github.com/onsi/gomega"
)

func TestCACerts(t *testing.T) {
	g := goblin.Goblin(t)
	RegisterFailHandler(func(m string, _ ...int) { g.Fail(m) })

	g.Describe("Get Cert Pool", func() {
		g.It("should append added cert files into the pool", func() {
			pool := New()

			f := "./testCA.pem"
			pool.AddCAFile(f)

			p, err := pool.CACerts()
			Expect(err).To(BeNil())

			certPEM, err := os.ReadFile(f)
			Expect(err).To(BeNil())

			block, remaining := pem.Decode(certPEM)
			Expect(block).NotTo(BeNil())
			Expect(remaining).To(BeEmpty())

			cert, err := x509.ParseCertificate(block.Bytes)
			Expect(err).To(BeNil())

			opts := x509.VerifyOptions{
				Roots:       p,
				CurrentTime: cert.NotBefore.Add(time.Second),
				KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
			}
			chains, err := cert.Verify(opts)
			Expect(err).To(BeNil())
			Expect(chains).NotTo(BeEmpty())
		})
	})
}
