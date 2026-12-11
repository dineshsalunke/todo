# Ports

This project uses only host ports 14100–14119. Everything else on the machine belongs to other projects.

| Port | What | How it is exposed |
|---|---|---|
| 14100 | k3d API server | k3d `--api-port` |
| 14101 | Traefik HTTP (edge REST API) | k3d loadbalancer mapping `14101:80@loadbalancer` |
| 14102 | Traefik HTTPS | k3d loadbalancer mapping `14102:443@loadbalancer` |
| 14103 | Local image registry | k3d registry (`--registry-create`) |
| 14104 | Tilt UI | host process (`tilt up --port 14104`) |
| 14105 | Postgres (CNPG `-rw` service) | port-forward |
| 14106 | Valkey | port-forward |
| 14107 | SeaweedFS S3 | port-forward |
| 14108 | SeaweedFS filer | port-forward |
| 14109 | Jaeger UI | port-forward |
| 14110 | VictoriaMetrics | port-forward |
| 14111–14119 | Spare (9 ports) | unassigned |

Rules:

- Every process, container, cluster mapping and port-forward in this project uses a port from this block only.
- Take a new port from the spares and add it to the table in the same commit.

Taken on the machine when this block was chosen (2026-12-11), so it avoids them: 80, 443, 2019, 5000, 5191, 7000, 7463, 8091, 8790, 8791, 9222, 27036, 47204 (another project's Postgres container), plus ephemeral ports from 49152 up.
