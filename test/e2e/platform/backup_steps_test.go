//go:build e2e

package platform_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

const (
	todoDatabase  = "todo"
	backupName    = "e2e-backup"
	baseBackupDir = "/base/"
	walDir        = "/wals/"
)

func (w *world) registerBackup(sc *godog.ScenarioContext) {
	sc.Given(`^the "todo" database holds a marker row$`, w.insertMarker)
	sc.Given(`^backups are switched on$`, w.backupsAreOn)
	sc.Given(`^a completed backup holds a marker row in the "todo" database$`, w.completedBackupWithMarker)
	sc.When(`^Operator takes a backup of the database cluster$`, w.takeBackup)
	sc.When(`^a service changes its database$`, w.changeDatabase)
	sc.When(`^Operator restores the backup into a new database cluster$`, w.restoreBackup)
	sc.Then(`^the backup completes$`, w.backupCompleted)
	sc.Then(`^the backup is stored in the backup bucket$`, w.backupIsStored)
	sc.Then(`^the changes reach the backup bucket$`, w.walReachesBucket)
	sc.Then(`^the new cluster becomes ready$`, w.restoredClusterIsReady)
	sc.Then(`^Operator finds the marker row in the "todo" database$`, w.restoredMarkerExists)
}

func (w *world) insertMarker(ctx context.Context) error {
	w.marker = "marker-" + backupName
	conn := pgConn{cluster: databaseName, user: superuser, database: todoDatabase}
	_, err := w.psql(ctx, conn,
		"create table if not exists e2e_marker (v text)",
		fmt.Sprintf("insert into e2e_marker values ('%s')", w.marker))
	return err
}

func (w *world) backupsAreOn(ctx context.Context) error {
	if _, err := w.kube.inNamespace(ctx, "", "get", "objectstore.barmancloud.cnpg.io", objectStore); err != nil {
		return err
	}
	return w.kube.waitFor(ctx, "cluster.postgresql.cnpg.io/"+databaseName, "condition=ContinuousArchiving")
}

func (w *world) completedBackupWithMarker(ctx context.Context) error {
	if err := w.insertMarker(ctx); err != nil {
		return err
	}
	if err := w.takeBackup(ctx); err != nil {
		return err
	}
	return w.backupCompleted(ctx)
}

func (w *world) takeBackup(ctx context.Context) error {
	return w.kube.apply(ctx, backupManifest(backupName))
}

func (w *world) backupCompleted(ctx context.Context) error {
	return w.kube.waitFor(ctx, "backup.postgresql.cnpg.io/"+backupName, "jsonpath={.status.phase}=completed")
}

func (w *world) backupIsStored(ctx context.Context) error {
	return w.expectBucketKey(ctx, baseBackupDir)
}

func (w *world) changeDatabase(ctx context.Context) error {
	conn := pgConn{cluster: databaseName, user: superuser, database: todoDatabase}
	_, err := w.psql(ctx, conn,
		"create table if not exists e2e_change (v int)",
		"insert into e2e_change values (1)",
		"select pg_switch_wal()")
	return err
}

func (w *world) walReachesBucket(ctx context.Context) error {
	return w.expectBucketKey(ctx, walDir)
}

func (w *world) expectBucketKey(ctx context.Context, fragment string) error {
	return poll(ctx, func(ctx context.Context) (bool, error) {
		out, err := w.s3(ctx, s3Credentials{secret: adminSecret}, "s3", "ls", "s3://"+backupBucket+"/", "--recursive")
		if err != nil {
			return false, fmt.Errorf("list bucket %s: %w", backupBucket, err)
		}
		return strings.Contains(out, fragment), nil
	})
}

func (w *world) restoreBackup(ctx context.Context) error {
	return w.kube.apply(ctx, restoreClusterManifest())
}

func (w *world) restoredClusterIsReady(ctx context.Context) error {
	return w.kube.waitFor(ctx, "cluster.postgresql.cnpg.io/"+restoreName, "condition=Ready")
}

func (w *world) restoredMarkerExists(ctx context.Context) error {
	conn := pgConn{cluster: restoreName, user: superuser, database: todoDatabase}
	out, err := w.psql(ctx, conn, "select v from e2e_marker")
	if err != nil {
		return err
	}
	if !strings.Contains(out, w.marker) {
		return fmt.Errorf("expected marker %q in the restored database, got %q", w.marker, out)
	}
	return nil
}
