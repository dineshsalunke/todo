//go:build e2e

package platform_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/cucumber/godog"
)

const featuresPath = "../../../features/platform"

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{featuresPath},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("platform features failed")
	}
}

func initializeScenario(sc *godog.ScenarioContext) {
	w := newWorld()
	sc.After(w.cleanUp)
	sc.Given(`^the local cluster is running$`, w.clusterIsRunning)
	w.registerIngress(sc)
	w.registerDatabase(sc)
	w.registerStorage(sc)
	w.registerBackup(sc)
	w.registerNetworkPolicy(sc)
}

func (w *world) clusterIsRunning(ctx context.Context) error {
	out, err := w.kube.run(ctx, "", "get", "nodes", "-o", "jsonpath={.items[*].status.conditions[?(@.type=='Ready')].status}")
	if err != nil {
		return fmt.Errorf("check cluster: %w", err)
	}
	if out == "" {
		return fmt.Errorf("expected at least one node in context %s, got none", kubeContext)
	}
	return nil
}

func (w *world) cleanUp(ctx context.Context, _ *godog.Scenario, scenarioErr error) (context.Context, error) {
	kinds := "pods,deployments,services,ingresses,networkpolicies,backups.postgresql.cnpg.io,clusters.postgresql.cnpg.io"
	err := w.kube.deleteByLabel(ctx, kinds)
	if err != nil && scenarioErr == nil {
		return ctx, fmt.Errorf("clean up scenario resources: %w", err)
	}
	return ctx, nil
}
