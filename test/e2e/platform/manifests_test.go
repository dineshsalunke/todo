//go:build e2e

package platform_test

import (
	"fmt"
	"strconv"
	"strings"
)

type podSpec struct {
	name      string
	namespace string
	role      string
	image     string
	command   []string
}

func (s podSpec) manifest() string {
	quoted := make([]string, len(s.command))
	for i, word := range s.command {
		quoted[i] = strconv.Quote(word)
	}
	command := "[" + strings.Join(quoted, ", ") + "]"
	roleLabel := ""
	if s.role != "" {
		roleLabel = fmt.Sprintf("\n    %s: %s", nameLabel, s.role)
	}
	return fmt.Sprintf(`apiVersion: v1
kind: Pod
metadata:
  name: %s
  namespace: %s
  labels:
    e2e: "true"%s
spec:
  restartPolicy: Never
  terminationGracePeriodSeconds: 0
  containers:
    - name: main
      image: %s
      command: %s
`, s.name, s.namespace, roleLabel, s.image, command)
}

func probeWorkloadManifest() string {
	return strings.NewReplacer(
		"@NS@", namespace,
		"@PORT@", fmt.Sprint(probePort),
		"@IMAGE@", imageWhoami,
		"@PATH@", probePath,
		"@NAME@", "probe-whoami",
	).Replace(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: @NAME@
  namespace: @NS@
  labels:
    e2e: "true"
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: @NAME@
  template:
    metadata:
      labels:
        e2e: "true"
        app.kubernetes.io/name: @NAME@
    spec:
      containers:
        - name: whoami
          image: @IMAGE@
          args: ["--port", "@PORT@"]
          ports:
            - name: http
              containerPort: @PORT@
---
apiVersion: v1
kind: Service
metadata:
  name: @NAME@
  namespace: @NS@
  labels:
    e2e: "true"
spec:
  selector:
    app.kubernetes.io/name: @NAME@
  ports:
    - name: http
      port: 80
      targetPort: http
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: @NAME@
  namespace: @NS@
  labels:
    e2e: "true"
spec:
  ingressClassName: traefik
  rules:
    - http:
        paths:
          - path: @PATH@
            pathType: Prefix
            backend:
              service:
                name: @NAME@
                port:
                  name: http
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: @NAME@
  namespace: @NS@
  labels:
    e2e: "true"
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: @NAME@
  policyTypes: [Ingress]
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: kube-system
          podSelector:
            matchLabels:
              app.kubernetes.io/name: traefik
      ports:
        - port: @PORT@
`)
}

func backupManifest(name string) string {
	return fmt.Sprintf(`apiVersion: postgresql.cnpg.io/v1
kind: Backup
metadata:
  name: %s
  namespace: %s
  labels:
    e2e: "true"
spec:
  method: plugin
  cluster:
    name: %s
  pluginConfiguration:
    name: %s
`, name, namespace, databaseName, barmanPlugin)
}

func restoreClusterManifest() string {
	return fmt.Sprintf(`apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata:
  name: %[1]s
  namespace: %[2]s
  labels:
    e2e: "true"
spec:
  instances: 1
  storage:
    size: 1Gi
  bootstrap:
    recovery:
      source: %[3]s
  externalClusters:
    - name: %[3]s
      plugin:
        name: %[4]s
        parameters:
          barmanObjectName: %[5]s
          serverName: %[3]s
`, restoreName, namespace, databaseName, barmanPlugin, objectStore)
}
