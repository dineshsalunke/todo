//go:build e2e

package platform_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

const (
	whoamiMarker   = "Hostname:"
	requestTimeout = 10 * time.Second
	certAnnotation = "cert-manager\\.io/certificate-name"
)

func (w *world) registerIngress(sc *godog.ScenarioContext) {
	sc.Given(`^a probe workload is deployed behind the ingress$`, w.deployProbe)
	sc.Given(`^cert-manager has issued the ingress certificate$`, w.certificateIsIssued)
	sc.When(`^Operator calls the ingress$`, w.callIngress)
	sc.When(`^Operator calls the ingress securely$`, w.callIngressSecurely)
	sc.Then(`^Operator gets the answer from the probe workload$`, w.probeAnswered)
	sc.Then(`^the certificate was issued by cert-manager$`, w.certificateFromCertManager)
}

func (w *world) deployProbe(ctx context.Context) error {
	if err := w.kube.apply(ctx, probeWorkloadManifest()); err != nil {
		return fmt.Errorf("deploy probe workload: %w", err)
	}
	return w.kube.waitFor(ctx, "deployment/probe-whoami", "condition=Available")
}

func (w *world) certificateIsIssued(ctx context.Context) error {
	if err := w.deployProbe(ctx); err != nil {
		return err
	}
	return w.kube.waitFor(ctx, "certificate/"+certificate, "condition=Ready")
}

func (w *world) callIngress(ctx context.Context) error {
	return w.fetch(ctx, http.DefaultClient, "http://"+ingressHost+":"+ingressHTTP+probePath)
}

func (w *world) callIngressSecurely(ctx context.Context) error {
	pem, err := w.secretValue(ctx, certificate, "ca.crt")
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(pem)) {
		return fmt.Errorf("expected a CA certificate in secret %s, got none", certificate)
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}}
	return w.fetch(ctx, client, "https://"+ingressHost+":"+ingressHTTPS+probePath)
}

func (w *world) fetch(ctx context.Context, client *http.Client, url string) error {
	var lastFailure error
	err := poll(ctx, func(ctx context.Context) (bool, error) {
		status, body, err := get(ctx, client, url)
		if err != nil {
			lastFailure = err
			return false, nil
		}
		w.httpStatus, w.httpBody = status, body
		lastFailure = fmt.Errorf("status %d", status)
		return status == http.StatusOK, nil
	})
	if err != nil {
		return fmt.Errorf("call %s: %w (last result: %v)", url, err, lastFailure)
	}
	return nil
}

func get(ctx context.Context, client *http.Client, url string) (int, string, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, "", fmt.Errorf("build request: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, "", fmt.Errorf("send request: %w", err)
	}
	defer response.Body.Close() //nolint:errcheck // a failed close of a read response body is not actionable
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, "", fmt.Errorf("read response: %w", err)
	}
	return response.StatusCode, string(body), nil
}

func (w *world) probeAnswered() error {
	if w.httpStatus != http.StatusOK {
		return fmt.Errorf("expected status 200, got %d", w.httpStatus)
	}
	if !strings.Contains(w.httpBody, whoamiMarker) {
		return fmt.Errorf("expected the whoami answer containing %q, got %q", whoamiMarker, w.httpBody)
	}
	return nil
}

func (w *world) certificateFromCertManager(ctx context.Context) error {
	out, err := w.kube.inNamespace(ctx, "", "get", "secret", certificate, "-o", "jsonpath={.metadata.annotations."+certAnnotation+"}")
	if err != nil {
		return fmt.Errorf("read certificate secret: %w", err)
	}
	if out != certificate {
		return fmt.Errorf("expected secret annotated with certificate %s, got %q", certificate, out)
	}
	return nil
}
