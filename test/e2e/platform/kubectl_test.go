//go:build e2e

package platform_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type kubectl struct {
	kubeContext string
	namespace   string
}

func newKubectl() kubectl {
	return kubectl{kubeContext: kubeContext, namespace: namespace}
}

func (k kubectl) run(ctx context.Context, stdin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	full := append([]string{"--context", k.kubeContext}, args...)
	cmd := exec.CommandContext(ctx, "kubectl", full...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("kubectl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func (k kubectl) inNamespace(ctx context.Context, stdin string, args ...string) (string, error) {
	return k.run(ctx, stdin, append([]string{"-n", k.namespace}, args...)...)
}

func (k kubectl) apply(ctx context.Context, manifest string) error {
	_, err := k.run(ctx, manifest, "apply", "-f", "-")
	return err
}

func (k kubectl) waitFor(ctx context.Context, resource, condition string) error {
	_, err := k.inNamespace(ctx, "", "wait", resource, "--for="+condition, "--timeout="+waitTimeout)
	return err
}

func (k kubectl) deleteByLabel(ctx context.Context, kinds string) error {
	_, err := k.run(ctx, "", "delete", kinds, "--all-namespaces", "-l", e2eLabel, "--ignore-not-found")
	return err
}

func getJSON[T any](ctx context.Context, k kubectl, args ...string) (T, error) {
	var value T
	out, err := k.inNamespace(ctx, "", append(args, "-o", "json")...)
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal([]byte(out), &value); err != nil {
		return value, fmt.Errorf("decode kubectl output: %w", err)
	}
	return value, nil
}

func poll(ctx context.Context, check func(context.Context) (bool, error)) error {
	ctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		isDone, err := check(ctx)
		if err != nil {
			return err
		}
		if isDone {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("poll timed out: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}
