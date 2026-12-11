//go:build e2e

package platform_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	roleSecretSuffix = "-db"
	passwordKey      = "password"
	deniedText       = "permission denied"
)

type pgConn struct {
	cluster  string
	user     string
	password string
	database string
}

type clusterDocument struct {
	Status struct {
		CurrentPrimary string `json:"currentPrimary"`
		Conditions     []struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		} `json:"conditions"`
	} `json:"status"`
}

type databaseList struct {
	Items []struct {
		Spec struct {
			Name string `json:"name"`
		} `json:"spec"`
		Status struct {
			Applied bool `json:"applied"`
		} `json:"status"`
	} `json:"items"`
}

func (w *world) registerDatabase(sc *godog.ScenarioContext) {
	sc.Given(`^the shared database cluster has been created$`, w.databaseClusterExists)
	sc.Given(`^the "([^"]*)" role exists$`, w.roleExists)
	sc.When(`^Operator checks the database cluster$`, w.checkDatabaseCluster)
	sc.When(`^Operator connects as the "([^"]*)" role to the "([^"]*)" database$`, w.connectAsRole)
	sc.Then(`^Operator sees the cluster is ready$`, w.clusterIsReady)
	sc.Then(`^Operator sees one database for each service$`, w.databasePerService)
	sc.Then(`^Operator can read and write in the database$`, w.canReadAndWrite)
	sc.Then(`^Operator is told the access is not allowed$`, w.accessIsDenied)
}

func (w *world) databaseClusterExists(ctx context.Context) error {
	_, err := w.kube.inNamespace(ctx, "", "get", "cluster.postgresql.cnpg.io", databaseName)
	return err
}

func (w *world) roleExists(ctx context.Context, role string) error {
	out, err := w.psql(ctx, pgConn{cluster: databaseName, user: superuser, database: superuser},
		fmt.Sprintf("select 1 from pg_roles where rolname = '%s'", role))
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "1" {
		return fmt.Errorf("expected role %s to exist, got %q", role, out)
	}
	return nil
}

func (w *world) checkDatabaseCluster(ctx context.Context) error {
	out, err := w.kube.inNamespace(ctx, "", "get", "cluster.postgresql.cnpg.io", databaseName, "-o", "json")
	w.output, w.err = out, err
	return nil
}

func (w *world) clusterIsReady() error {
	if w.err != nil {
		return w.err
	}
	var document clusterDocument
	if err := json.Unmarshal([]byte(w.output), &document); err != nil {
		return fmt.Errorf("decode cluster: %w", err)
	}
	for _, condition := range document.Status.Conditions {
		if condition.Type == "Ready" && condition.Status == "True" {
			return nil
		}
	}
	return fmt.Errorf("expected cluster %s to have condition Ready=True, got %v", databaseName, document.Status.Conditions)
}

func (w *world) databasePerService(ctx context.Context) error {
	list, err := getJSON[databaseList](ctx, w.kube, "get", "databases.postgresql.cnpg.io")
	if err != nil {
		return err
	}
	applied := []string{}
	for _, item := range list.Items {
		if item.Status.Applied {
			applied = append(applied, item.Spec.Name)
		}
	}
	for _, service := range serviceNames() {
		if !slices.Contains(applied, service) {
			return fmt.Errorf("expected an applied database %s, got %v", service, applied)
		}
	}
	return nil
}

func (w *world) connectAsRole(ctx context.Context, role, database string) error {
	password, err := w.secretValue(ctx, role+roleSecretSuffix, passwordKey)
	if err != nil {
		w.output, w.err = "", err
		return nil
	}
	conn := pgConn{cluster: databaseName, user: role, password: password, database: database}
	w.output, w.err = w.psql(ctx, conn,
		"create table e2e_rw (v int)",
		"insert into e2e_rw values (1)",
		"select count(*) from e2e_rw",
		"drop table e2e_rw")
	return nil
}

func (w *world) canReadAndWrite() error {
	if w.err != nil {
		return fmt.Errorf("expected read and write to succeed, got %w", w.err)
	}
	if strings.TrimSpace(w.output) != "1" {
		return fmt.Errorf("expected one row read back, got %q", w.output)
	}
	return nil
}

func (w *world) accessIsDenied() error {
	if w.err == nil {
		return fmt.Errorf("expected access to be denied, got success")
	}
	if !strings.Contains(w.err.Error(), deniedText) {
		return fmt.Errorf("expected %q, got %w", deniedText, w.err)
	}
	return nil
}

func (w *world) primaryPod(ctx context.Context, cluster string) (string, error) {
	document, err := getJSON[clusterDocument](ctx, w.kube, "get", "cluster.postgresql.cnpg.io", cluster)
	if err != nil {
		return "", err
	}
	if document.Status.CurrentPrimary == "" {
		return "", fmt.Errorf("expected cluster %s to have a primary, got none", cluster)
	}
	return document.Status.CurrentPrimary, nil
}

func (w *world) psql(ctx context.Context, conn pgConn, statements ...string) (string, error) {
	primary, err := w.primaryPod(ctx, conn.cluster)
	if err != nil {
		return "", err
	}
	command := []string{"-c", "postgres", "--"}
	if conn.password != "" {
		command = append(command, "env", "PGPASSWORD="+conn.password)
	}
	command = append(command, "psql", "-q", "-t", "-A", "-v", "ON_ERROR_STOP=1", "-U", conn.user, "-d", conn.database)
	if conn.password != "" {
		command = append(command, "-h", "127.0.0.1")
	}
	for _, statement := range statements {
		command = append(command, "-c", statement)
	}
	return w.kube.inNamespace(ctx, "", append([]string{"exec", primary}, command...)...)
}
