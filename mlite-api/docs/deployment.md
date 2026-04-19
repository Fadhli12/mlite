# mLITE API Deployment Guide

This document provides comprehensive deployment instructions for the mLITE Go API in various environments.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Environment Variables](#environment-variables)
3. [Local Development](#local-development)
4. [Docker Deployment](#docker-deployment)
5. [Kubernetes Deployment](#kubernetes-deployment)
6. [Database Migration](#database-migration)
7. [Monitoring & Health Checks](#monitoring--health-checks)
8. [Troubleshooting](#troubleshooting)
9. [Security Considerations](#security-considerations)

---

## Prerequisites

### Runtime Requirements
- **Go**: 1.21 or higher
- **Database**: MySQL 8.0+ / MariaDB 10.5+ or SQLite 3.x
- **Memory**: Minimum 256MB RAM
- **CPU**: 1 core minimum

### Required Extensions (for SQLite)
- CGO enabled (`CGO_ENABLED=1`)
- gcc / musl-dev (for Alpine Linux)

---

## Environment Variables

Configuration is loaded via environment variables with `MLITE_` prefix:

### Database Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_DBDRIVER` | Database driver (`mysql` or `sqlite`) | `mysql` |
| `MLITE_MYSQLHOST` | MySQL host | `localhost` |
| `MLITE_MYSQLUSER` | MySQL username | `root` |
| `MLITE_MYSQLPASSWORD` | MySQL password | `""` (empty) |
| `MLITE_MYSQLDATABASE` | MySQL database name | `mlite_dev` |
| `MLITE_MYSQLPORT` | MySQL port | `3306` |
| `MLITE_SQLITE_PATH` | SQLite database path | `./data/mlite.sdb` |

### Server Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_SERVER_HOST` | Server bind address | `0.0.0.0` |
| `MLITE_SERVER_PORT` | Server port | `8080` |
| `MLITE_SERVER_MODE` | Gin mode (`debug` or `release`) | `debug` |

### Authentication

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_JWT_SECRET` | JWT signing secret | **CHANGE IN PRODUCTION** |
| `MLITE_JWT_EXPIRY_HOURS` | Token expiry duration | `24` |

### Logging

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_LOG_LEVEL` | Log level (`debug`, `info`, `warn`, `error`) | `info` |
| `MLITE_LOG_FORMAT` | Log format (`json` or `console`) | `json` |

### CORS

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins | `http://localhost:3000` |
| `MLITE_CORS_ALLOWED_METHODS` | Allowed HTTP methods | `GET,POST,PUT,PATCH,DELETE,OPTIONS` |
| `MLITE_CORS_ALLOWED_HEADERS` | Allowed headers | `Authorization,Content-Type,Accept` |

---

## Local Development

### 1. Clone and Setup

```bash
git clone https://github.com/basoro/mlite.git
cd mlite/mlite-api
```

### 2. Install Dependencies

```bash
go mod download
go mod verify
```

### 3. Configure Environment

```bash
cp .env.example .env
# Edit .env with your configuration
```

### 4. Run Database Migrations

```bash
# For MySQL
make migrate-up

# Or manually
go run -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate \
  -path ./migrations \
  -database "mysql://user:password@tcp(host:port)/dbname" \
  up
```

### 5. Start Development Server

```bash
# Using Makefile
make run

# Or directly
go run ./cmd/api/main.go
```

The API will be available at `http://localhost:8080`.

### 6. Verify

```bash
curl http://localhost:8080/health
# Expected: {"status":"ok","version":"1.0.0"}
```

---

## Docker Deployment

### Building Docker Image

```bash
# Build with version metadata
docker build \
  --build-arg VERSION=1.0.0 \
  --build-arg BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  --build-arg COMMIT_SHA=$(git rev-parse HEAD) \
  -t mlite-api:1.0.0 \
  -f docker/Dockerfile .
```

### Running Container

```bash
# Basic run
docker run -d \
  --name mlite-api \
  -p 8080:8080 \
  --env-file .env \
  mlite-api:1.0.0

# With environment overrides
docker run -d \
  --name mlite-api \
  -p 8080:8080 \
  -e MLITE_DBDRIVER=mysql \
  -e MLITE_MYSQLHOST=mysql-host \
  -e MLITE_MYSQLUSER=root \
  -e MLITE_MYSQLPASSWORD=secret \
  -e MLITE_MYSQLDATABASE=mlite_production \
  -e MLITE_JWT_SECRET=your-secure-secret \
  mlite-api:1.0.0
```

### Docker Compose

```bash
# Start stack
cd docker && docker-compose up -d

# View logs
docker-compose logs -f mlite-api

# Stop stack
docker-compose down
```

### Health Check

Docker includes automatic health checks:

```bash
# Manual health check
docker exec mlite-api wget --spider http://localhost:8080/health
```

---

## Kubernetes Deployment

### Prerequisites
- Kubernetes cluster (v1.28+)
- kubectl configured
- Ingress controller (nginx recommended)
- cert-manager (optional, for TLS)

### Quick Deploy

```bash
# Create namespace
kubectl apply -f k8s/namespace.yaml

# Create secrets (EDIT FIRST!)
kubectl apply -f k8s/secret.yaml

# Create config
kubectl apply -f k8s/configmap.yaml

# Deploy application
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/serviceaccount.yaml

# Deploy MySQL (optional, for standalone setup)
kubectl apply -f k8s/mysql.yaml

# Create ingress
kubectl apply -f k8s/ingress.yaml
```

### Customization

#### 1. Update Secrets

```bash
# Generate secure JWT secret
kubectl create secret generic mlite-api-secrets \
  --from-literal=JWT_SECRET=$(openssl rand -base64 32) \
  --from-literal=MYSQLPASSWORD=your-secure-password \
  --namespace=mlite \
  --dry-run=client -o yaml | kubectl apply -f -
```

#### 2. Update Ingress Hostname

Edit `k8s/ingress.yaml`:

```yaml
spec:
  tls:
    - hosts:
        - your-domain.example.com  # Change this
      secretName: mlite-api-tls
  rules:
    - host: your-domain.example.com  # Change this
```

#### 3. Configure Storage (Production)

For persistent uploads, create PVC:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: mlite-uploads-pvc
  namespace: mlite
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: your-storage-class
```

Update deployment to use PVC:

```yaml
volumes:
  - name: uploads
    persistentVolumeClaim:
      claimName: mlite-uploads-pvc
```

### Rolling Updates

```bash
# Update image
kubectl set image deployment/mlite-api \
  mlite-api=mlite-api:v1.1.0 \
  --namespace=mlite

# Monitor rollout
kubectl rollout status deployment/mlite-api --namespace=mlite

# Rollback if needed
kubectl rollout undo deployment/mlite-api --namespace=mlite
```

### Scaling

```bash
# Horizontal scaling
kubectl scale deployment/mlite-api --replicas=5 --namespace=mlite

# Horizontal Pod Autoscaler (HPA)
kubectl autoscale deployment mlite-api \
  --cpu-percent=70 \
  --min=3 \
  --max=10 \
  --namespace=mlite
```

---

## Database Migration

### Initial Setup

1. Create database:

```sql
CREATE DATABASE mlite_production CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
GRANT ALL PRIVILEGES ON mlite_production.* TO 'mlite'@'%' IDENTIFIED BY 'secure_password';
FLUSH PRIVILEGES;
```

2. Run migrations:

```bash
make migrate-up
```

### Rolling Back

```bash
make migrate-down
```

### Fresh Migration

```bash
# Drop and recreate database
mysql -u root -p -e "DROP DATABASE IF EXISTS mlite_production; CREATE DATABASE mlite_production;"

# Run migrations
make migrate-up
```

---

## Monitoring & Health Checks

### Health Endpoints

| Endpoint | Purpose |
|----------|---------|
| `/health` | Basic health check |
| `/ready` | Readiness probe (database + app ready) |
| `/live` | Liveness probe (app responding) |

### Prometheus Metrics

Metrics endpoint (if enabled): `/metrics`

### Logging

Structured JSON logging with zerolog:

```json
{"level":"info","time":"2024-01-15T10:30:00Z","message":"Server started","port":"8080"}
```

### Monitoring Stack (Recommended)

```bash
# Deploy monitoring stack
kubectl apply -f k8s/monitoring/
  # - prometheus.yaml
  # - grafana.yaml
  # - alertmanager.yaml
```

---

## Troubleshooting

### Common Issues

#### 1. Database Connection Failed

```bash
# Check database connectivity
kubectl exec -it deployment/mlite-api -- nc -zv mysql-service 3306

# Verify secrets
kubectl describe secret mlite-api-secrets --namespace=mlite
```

#### 2. JWT Token Invalid

```bash
# Ensure JWT_SECRET is set and consistent across pods
kubectl get secret mlite-api-secrets -o yaml
```

#### 3. Permission Denied (uploads)

```bash
# Fix permissions in container
kubectl exec -it deployment/mlite-api -- chmod 775 /app/uploads
kubectl exec -it deployment/mlite-api -- chown appuser:appgroup /app/uploads
```

#### 4. Memory Issues

```bash
# Check pod resource usage
kubectl top pods --namespace=mlite

# Increase limits in deployment.yaml
resources:
  limits:
    memory: "1Gi"
    cpu: "1000m"
```

### Logs

```bash
# Pod logs
kubectl logs -f deployment/mlite-api --namespace=mlite

# Previous container logs (if restarted)
kubectl logs -f deployment/mlite-api --namespace=mlite --previous
```

---

## Security Considerations

### 1. Secrets Management

**NEVER commit secrets to Git.** Use:

- **Kubernetes Secrets** (for K8s)
- **HashiCorp Vault** (enterprise)
- **Sealed Secrets** (GitOps)
- **AWS Secrets Manager / GCP Secret Manager** (cloud)

### 2. TLS/HTTPS

Always use TLS in production:

```yaml
# Ingress with cert-manager
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: mlite-api-cert
  namespace: mlite
spec:
  secretName: mlite-api-tls
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - api.yourdomain.com
```

### 3. Network Policies

Restrict pod-to-pod communication:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: mlite-api-network-policy
  namespace: mlite
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: mlite-api
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
      ports:
        - protocol: TCP
          port: 8080
  egress:
    - to:
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: mysql
      ports:
        - protocol: TCP
          port: 3306
```

### 4. Security Context

Container runs as non-root (UID 1000):

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 1000
  runAsGroup: 1000
  readOnlyRootFilesystem: false  # uploads needs write
```

### 5. Database Security

- Use strong passwords
- Limit database user privileges
- Enable SSL for database connections
- Regular backups with encrypted storage

---

## Production Checklist

- [ ] Change default JWT_SECRET
- [ ] Use strong database passwords
- [ ] Enable TLS/HTTPS
- [ ] Configure proper CORS origins
- [ ] Set up monitoring (Prometheus/Grafana)
- [ ] Configure log aggregation
- [ ] Set up backup strategy
- [ ] Implement rate limiting
- [ ] Configure HPA (Horizontal Pod Autoscaler)
- [ ] Set up alerting
- [ ] Review resource limits
- [ ] Enable network policies
- [ ] Use secrets management (Vault/Sealed Secrets)

---

## Support

For issues and questions:
- GitHub Issues: https://github.com/basoro/mlite/issues
- Documentation: https://mlite.id