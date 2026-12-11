//go:build e2e

package platform_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
)

type world struct {
	kube       kubectl
	httpStatus int
	httpBody   string
	output     string
	err        error
	podSeq     int
	probe      string
	marker     string
}

func newWorld() *world {
	return &world{kube: newKubectl()}
}

func (w *world) startPod(ctx context.Context, spec podSpec) (string, error) {
	w.podSeq++
	spec.name = fmt.Sprintf("%s-%d", spec.name, w.podSeq)
	spec.namespace = firstNonEmpty(spec.namespace, namespace)
	if err := w.kube.apply(ctx, spec.manifest()); err != nil {
		return "", fmt.Errorf("start pod %s: %w", spec.name, err)
	}
	_, err := w.kube.run(ctx, "", "-n", spec.namespace, "wait", "pod/"+spec.name, "--for=condition=Ready", "--timeout="+waitTimeout)
	if err != nil {
		return "", fmt.Errorf("wait for pod %s: %w", spec.name, err)
	}
	return spec.name, nil
}

func (w *world) podIP(ctx context.Context, name string) (string, error) {
	out, err := w.kube.inNamespace(ctx, "", "get", "pod", name, "-o", "jsonpath={.status.podIP}")
	if err != nil {
		return "", fmt.Errorf("read pod ip: %w", err)
	}
	if out == "" {
		return "", fmt.Errorf("expected pod %s to have an ip, got none", name)
	}
	return out, nil
}

func (w *world) secretValue(ctx context.Context, secret, key string) (string, error) {
	out, err := w.kube.inNamespace(ctx, "", "get", "secret", secret, "-o", "jsonpath={.data."+jsonKey(key)+"}")
	if err != nil {
		return "", fmt.Errorf("read secret %s: %w", secret, err)
	}
	decoded, err := base64.StdEncoding.DecodeString(out)
	if err != nil || len(decoded) == 0 {
		return "", fmt.Errorf("expected key %s in secret %s, got none", key, secret)
	}
	return string(decoded), nil
}

func (w *world) execIn(ctx context.Context, target string, command ...string) (string, error) {
	args := append([]string{"exec", target, "--"}, command...)
	return w.kube.inNamespace(ctx, "", args...)
}

func jsonKey(key string) string {
	return strings.ReplaceAll(key, ".", `\.`)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
