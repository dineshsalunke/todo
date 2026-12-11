//go:build e2e

package platform_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

const (
	kubeSystem   = "kube-system"
	postgresPort = "5432"
	connectWait  = "5"
	sleepSeconds = "3600"
	exitCodeText = "exit code"
)

func (w *world) registerNetworkPolicy(sc *godog.ScenarioContext) {
	sc.Given(`^a pod that is not a service is running$`, w.startOutsiderPod)
	sc.Given(`^a probe pod stands in for the "([^"]*)" service$`, w.startServiceProbe)
	sc.When(`^the pod connects to the database cluster$`, w.outsiderConnects)
	sc.When(`^the ingress calls the probe pod$`, w.ingressCallsProbe)
	sc.When(`^the edge calls the probe pod$`, w.edgeCallsProbe)
	sc.Then(`^the connection is refused$`, w.callWasBlocked)
	sc.Then(`^the call is refused$`, w.callWasBlocked)
	sc.Then(`^the edge gets an answer$`, w.callWasAnswered)
}

func (w *world) startOutsiderPod(ctx context.Context) error {
	name, err := w.startPod(ctx, podSpec{name: "e2e-outsider", image: imagePostgres, command: []string{"sleep", sleepSeconds}})
	w.probe = name
	return err
}

func (w *world) startServiceProbe(ctx context.Context, service string) error {
	spec := podSpec{
		name:    "e2e-" + service,
		role:    service,
		image:   imageWhoami,
		command: []string{"/whoami", "--port", fmt.Sprint(servicePort)},
	}
	name, err := w.startPod(ctx, spec)
	w.probe = name
	return err
}

func (w *world) outsiderConnects(ctx context.Context) error {
	w.output, w.err = w.execIn(ctx, "pod/"+w.probe, "pg_isready", "-h", databaseName+"-rw", "-p", postgresPort, "-t", connectWait)
	return nil
}

func (w *world) ingressCallsProbe(ctx context.Context) error {
	return w.callProbeFrom(ctx, podSpec{name: "e2e-ingress-caller", namespace: kubeSystem, role: "traefik"})
}

func (w *world) edgeCallsProbe(ctx context.Context) error {
	return w.callProbeFrom(ctx, podSpec{name: "e2e-edge-caller", role: "edge"})
}

func (w *world) callProbeFrom(ctx context.Context, caller podSpec) error {
	caller.image = imageCurl
	caller.command = []string{"sleep", sleepSeconds}
	name, err := w.startPod(ctx, caller)
	if err != nil {
		return err
	}
	ip, err := w.podIP(ctx, w.probe)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://%s:%d/", ip, servicePort)
	w.output, w.err = w.kube.run(ctx, "", "-n", firstNonEmpty(caller.namespace, namespace),
		"exec", name, "--", "curl", "-sS", "-m", connectWait, url)
	return nil
}

func (w *world) callWasBlocked() error {
	if w.err == nil {
		return fmt.Errorf("expected the call to be refused, got an answer: %q", strings.TrimSpace(w.output))
	}
	if !strings.Contains(w.err.Error(), exitCodeText) {
		return fmt.Errorf("expected the command to run and fail, got %w", w.err)
	}
	return nil
}

func (w *world) callWasAnswered() error {
	if w.err != nil {
		return fmt.Errorf("expected an answer, got %w", w.err)
	}
	if !strings.Contains(w.output, whoamiMarker) {
		return fmt.Errorf("expected the probe answer containing %q, got %q", whoamiMarker, w.output)
	}
	return nil
}
