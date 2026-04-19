# Rollback Procedures

This document provides step-by-step rollback procedures for mLITE Go API deployments and data migrations.

## Table of Contents

1. [Rollback Strategy Overview](#rollback-strategy-overview)
2. [Application Rollback](#application-rollback)
3. [Database Rollback](#database-rollbacks)
4. [Data Migration Rollback](#data-migration-rollback)
5. [Kubernetes Rollback](#kubernetes-rollback)
6. [Emergency Procedures](#emergency-procedures)

---

## Rollback Strategy Overview

### When to Rollback

- **Critical Bug**: Production-breaking bug discovered post-deployment
- **Data Corruption**: Data integrity issues detected
- **Performance Degradation**: Significant performance decline
- **Security Vulnerability**: Critical security flaw discovered
- **Integration Failure**: External service integration broken

### Rollback Decision Matrix

| Severity | Impact | Action | Timeframe |
|----------|--------|--------|-----------|
| **Critical** | Service down | Immediate rollback | < 5 mins |
| **High** | Major feature broken | Rollback within SLA | < 30 mins |
| **Medium** | Minor feature issue | Patch or rollback | < 2 hours |
| **Low** | Cosmetic issue | Scheduled fix | Next release |

---

## Application Rollback

### Docker Rollback

```bash
# List available versions
docker images mlite-api

# Tag current version as backup
docker tag mlite-api:latest mlite-api:backup-$(date +%Y%m%d-%H%M%S)

# Rollback to previous version
docker tag mlite-api:v1.0.0 mlite-api:latest

# Restart containers
docker-compose -f docker/docker-compose.yml down
docker-compose -f docker/docker-compose.yml up -d

# Verify rollback
docker logs mlite-api --tail 100
```

### Binary Rollback

```bash
# Stop current service
systemctl stop mlite-api

# Backup current binary
cp /usr/local/bin/mlite-api /usr/local/bin/mlite-api.backup

# Restore previous version
cp /opt/mlite/releases/v1.0.0/mlite-api /usr/local/bin/mlite-api

# Start service
systemctl start mlite-api

# Verify
systemctl status mlite-api
curl http://localhost:8080/health
```

---

## Database Rollback

### MySQL/MariaDB Rollback

#### Using Migration Tool

```bash
# Check current migration version
migrate -path migrations -database "mysql://user:pass@tcp(host:port)/db" version

# Rollback last migration
migrate -path migrations -database "mysql://user:pass@tcp(host:port)/db" down 1

# Rollback multiple migrations
migrate -path migrations -database "mysql://user:pass@tcp(host:port)/db" down 5

# Rollback to specific version
migrate -path migrations -database "mysql://user:pass@tcp(host:port)/db" -version 2024010101 down

# Force rollback if dirty
migrate -path migrations -database "mysql://user:pass@tcp(host:port)/db" force 2024010101
```

#### Full Database Restore

```bash
# Stop application
systemctl stop mlite-api

# Drop corrupted database
mysql -u root -p -e "DROP DATABASE IF EXISTS mlite_production;"

# Create fresh database
mysql -u root -p -e "CREATE DATABASE mlite_production CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Restore from backup
mysql -u root -p mlite_production < /backup/mlite_production_20240115.sql

# Restart application
systemctl start mlite-api

# Verify
curl http://localhost:8080/health
```

#### Point-in-Time Recovery (MySQL)

```bash
# Stop MySQL server
systemctl stop mysql

# Restore base backup
tar xzf /backup/mysql-base.tar.gz -C /var/lib/mysql

# Start MySQL
systemctl start mysql

# Apply binary logs up to rollback point
mysqlbinlog /var/log/mysql/mysql-bin.000123 --stop-datetime="2024-01-15 10:30:00" | mysql -u root -p

# Verify data integrity
mysql -u root -p mlite_production -e "SELECT COUNT(*) FROM patients;"
```

---

## Data Migration Rollback

### Prerequisites

Before any data migration:
1. **Backup source database**
2. **Backup target database**
3. **Document migration checkpoints**
4. **Test rollback in staging**

### Rollback Procedure

```bash
cd /opt/mlite/tools/migrate

# 1. Stop application
systemctl stop mlite-api

# 2. Check migration checkpoint
cat .migrate/checkpoint.json

# 3. Restore target database
mysql -u root -p mlite_go < /backup/mlite_go_pre_migration.sql

# 4. Verify restore
mysql -u root -p mlite_go -e "SHOW TABLES;"

# 5. Run rollback script
go run migrate.go --rollback

# 6. Verify data integrity
go run migrate.go --verify

# 7. Restart application
systemctl start mlite-api

# 8. Monitor for issues
tail -f /var/log/mlite-api/app.log | grep -i error
```

### Partial Table Rollback

```bash
# Rollback specific table
go run migrate.go --rollback=patients

# Rollback using SQL
mysql -u root -p mlite_go -e "
TRUNCATE TABLE patients;
INSERT INTO patients 
SELECT * FROM mlite_backup.patients_backup;
"
```

---

## Kubernetes Rollback

### Deployment Rollback

```bash
# View deployment history
kubectl rollout history deployment/mlite-api --namespace=mlite

# Rollback to previous version
kubectl rollout undo deployment/mlite-api --namespace=mlite

# Rollback to specific revision
kubectl rollout undo deployment/mlite-api --namespace=mlite --to-revision=3

# Monitor rollback status
kubectl rollout status deployment/mlite-api --namespace=mlite

# Verify pods are running
kubectl get pods --namespace=mlite

# Check application logs
kubectl logs -f deployment/mlite-api --namespace=mlite --tail=100
```

### ConfigMap/Secret Rollback

```bash
# Backup current config
kubectl get configmap mlite-api-config --namespace=mlite -o yaml > config-backup.yaml

# Restore previous version
kubectl apply -f config-backup-v1.yaml

# Restart pods to pick up new config
kubectl rollout restart deployment/mlite-api --namespace=mlite
```

### Full Namespace Rollback

```bash
# 1. Export current state
kubectl get all,configmaps,secrets,pvc --namespace=mlite -o yaml > mlite-backup.yaml

# 2. Delete namespace (CAUTION: This deletes everything!)
kubectl delete namespace mlite

# 3. Recreate namespace
kubectl create namespace mlite

# 4. Restore from backup
kubectl apply -f mlite-backup-v1.yaml

# 5. Verify
kubectl get all --namespace=mlite
```

---

## Emergency Procedures

### Red Button Rollback (Critical)

Use when service is completely down and immediate recovery is needed.

```bash
#!/bin/bash
# emergency-rollback.sh

set -e

echo "=== EMERGENCY ROLLBACK INITIATED ==="
echo "Time: $(date)"

# 1. Stop all services
echo "Stopping services..."
kubectl scale deployment/mlite-api --replicas=0 --namespace=mlite
kubectl scale deployment/mysql --replicas=0 --namespace=mlite

# 2. Restore last known good backup
echo "Restoring database..."
kubectl exec -it mysql-pod --namespace=mlite -- \
  mysql -u root -p$MYSQL_ROOT_PASSWORD -e "DROP DATABASE IF EXISTS mlite_production;"
kubectl exec -it mysql-pod --namespace=mlite -- \
  mysql -u root -p$MYSQL_ROOT_PASSWORD -e "CREATE DATABASE mlite_production;"
kubectl cp /backup/mlite_production_last_good.sql mysql-pod:/tmp/restore.sql --namespace=mlite
kubectl exec -it mysql-pod --namespace=mlite -- \
  mysql -u root -p$MYSQL_ROOT_PASSWORD mlite_production < /tmp/restore.sql

# 3. Scale up last known good version
echo "Scaling up services..."
kubectl set image deployment/mlite-api mlite-api=mlite-api:v1.0.0 --namespace=mlite
kubectl scale deployment/mysql --replicas=1 --namespace=mlite
kubectl scale deployment/mlite-api --replicas=3 --namespace=mlite

# 4. Wait for ready
echo "Waiting for services to be ready..."
kubectl rollout status deployment/mlite-api --namespace=mlite --timeout=300s

# 5. Verify
echo "Verifying service health..."
kubectl exec -it deployment/mlite-api --namespace=mlite -- wget -qO- http://localhost:8080/health

echo "=== EMERGENCY ROLLBACK COMPLETE ==="
echo "Time: $(date)"

# 6. Notify team
curl -X POST $SLACK_WEBHOOK_URL -d '{"text":"EMERGENCY: mLITE API rollback completed"}'
```

### Rollback Verification Checklist

After any rollback:

- [ ] Health endpoints responding (`/health`, `/ready`, `/live`)
- [ ] Database connectivity verified
- [ ] Authentication working
- [ ] Key workflows functional (patient creation, registration)
- [ ] Logs checked for errors
- [ ] Metrics dashboard normal
- [ ] Alerts cleared
- [ ] Team notified

### Monitoring Rollback

```bash
# Watch pod status
kubectl get pods --namespace=mlite -w

# Follow logs
kubectl logs -f deployment/mlite-api --namespace=mlite

# Check events
kubectl get events --namespace=mlite --sort-by='.lastTimestamp'

# Verify service health
for i in {1..10}; do
  echo "Health check $i:"
  kubectl exec -it deployment/mlite-api --namespace=mlite -- wget -qO- http://localhost:8080/health
  sleep 5
done
```

---

## Post-Rollback Actions

### Immediate

1. **Notify stakeholders** - Inform team of rollback
2. **Document incident** - Record what happened and actions taken
3. **Preserve logs** - Save relevant logs for analysis
4. **Monitor closely** - Watch for recurring issues

### Within 24 Hours

1. **Root cause analysis** - Identify the issue
2. **Plan fix** - Develop solution
3. **Test fix** - Verify in staging
4. **Update rollback procedures** - Improve documentation

### Long-term

1. **Review deployment process** - Identify gaps
2. **Add monitoring** - Improve detection
3. **Automate rollback** - Reduce MTTR
4. **Conduct postmortem** - Learn from incident

---

## Contact & Escalation

| Level | Role | Response Time | Contact |
|-------|------|---------------|---------|
| L1 | On-call Engineer | 5 mins | PagerDuty |
| L2 | Senior Engineer | 15 mins | Slack @oncall |
| L3 | Team Lead | 30 mins | Phone |
| L4 | Management | 1 hour | Escalation chain |

---

**Remember**: Always backup before making changes. Test rollback procedures in staging first. Document everything.