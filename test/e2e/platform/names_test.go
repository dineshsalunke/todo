//go:build e2e

package platform_test

import "time"

const (
	kubeContext   = "k3d-todo"
	namespace     = "todo"
	ingressHost   = "localhost"
	ingressHTTP   = "14101"
	ingressHTTPS  = "14102"
	probePath     = "/probe-whoami"
	probePort     = 8080
	servicePort   = 9090
	databaseName  = "todo-db"
	restoreName   = "todo-db-restore"
	objectStore   = "backups-store"
	barmanPlugin  = "barman-cloud.cloudnative-pg.io"
	superuser     = "postgres"
	mediaBucket   = "media"
	backupBucket  = "backups"
	s3Endpoint    = "http://seaweedfs-s3:8333"
	certificate   = "ingress-tls"
	e2eLabel      = "e2e=true"
	traefikLabel  = "app.kubernetes.io/name=traefik"
	nameLabel     = "app.kubernetes.io/name"
	valkeyLabel   = "app.kubernetes.io/name=valkey"
	imageWhoami   = "traefik/whoami:v1.10.3"
	imagePostgres = "postgres:17-alpine"
	imageCurl     = "curlimages/curl:8.11.1"
	imageAWS      = "amazon/aws-cli:2.22.35"

	commandTimeout = 5 * time.Minute
	waitTimeout    = "300s"
	pollInterval   = 5 * time.Second
	pollTimeout    = 2 * time.Minute
)

func serviceNames() []string {
	return []string{"identity", "todo", "notification", "media"}
}
