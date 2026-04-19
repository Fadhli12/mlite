# API Usage Examples

This guide provides practical examples for using the mLITE Go API.

## Authentication

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

### Refresh Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }'
```

### Logout

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## Patient Management

### List Patients

```bash
curl http://localhost:8080/api/v1/patients \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json"
```

With pagination and search:
```bash
curl "http://localhost:8080/api/v1/patients?page=1&pageSize=20&search=john&jk=L" \
  -H "Authorization: Bearer <token>"
```

### Create Patient

```bash
curl -X POST http://localhost:8080/api/v1/patients \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "nm_pasien": "John Doe",
    "no_ktp": "3201234567890001",
    "jk": "L",
    "tgl_lahir": "1990-01-15",
    "alamat": "Jl. Sudirman No. 123",
    "no_tlp": "081234567890",
    "email": "john@example.com",
    "pekerjaan": "Engineer",
    "agama": "Islam",
    "status_menikah": "Menikah"
  }'
```

Response:
```json
{
  "no_rkm_medis": "000001",
  "nm_pasien": "John Doe",
  "no_ktp": "3201234567890001",
  "jk": "L",
  "tgl_lahir": "1990-01-15",
  "alamat": "Jl. Sudirman No. 123",
  "no_tlp": "081234567890",
  "email": "john@example.com",
  "created_at": "2024-01-15T10:30:00Z"
}
```

### Get Patient

```bash
curl http://localhost:8080/api/v1/patients/000001 \
  -H "Authorization: Bearer <token>"
```

### Update Patient

```bash
curl -X PUT http://localhost:8080/api/v1/patients/000001 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "nm_pasien": "John Doe Updated",
    "alamat": "Jl. Thamrin No. 456"
  }'
```

### Delete Patient (Soft Delete)

```bash
curl -X DELETE http://localhost:8080/api/v1/patients/000001 \
  -H "Authorization: Bearer <token>"
```

### Restore Patient

```bash
curl -X POST http://localhost:8080/api/v1/patients/000001/restore \
  -H "Authorization: Bearer <token>"
```

---

## Registration

### Create Registration

```bash
curl -X POST http://localhost:8080/api/v1/registrations \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "no_rkm_medis": "000001",
    "kd_dokter": "D001",
    "kd_poli": "POL001",
    "tgl_registrasi": "2024-01-15",
    "jam_reg": "08:30:00"
  }'
```

### List Registrations by Date

```bash
curl "http://localhost:8080/api/v1/registrations?date=2024-01-15" \
  -H "Authorization: Bearer <token>"
```

---

## Outpatient (Rawat Jalan)

### Create SOAP Note

```bash
curl -X POST http://localhost:8080/api/v1/outpatients \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "no_rawat": "2024/01/15/0001",
    "suhu": "36.5",
    "tensi": "120/80",
    "nadi": "80",
    "respirasi": "20",
    "tinggi": "170",
    "berat": "70",
    "gcs": "15",
    "keluhan": "Demam dan batuk",
    "pemeriksaan": "Tenggorokan merah",
    "diagnosa_awal": "ISPA",
    "prosedur": "Pemeriksaan fisik"
  }'
```

### Add Diagnosis

```bash
curl -X POST http://localhost:8080/api/v1/outpatients/diagnoses \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "no_rawat": "2024/01/15/0001",
    "kd_penyakit": "J00",
    "status": "Utama"
  }'
```

---

## Laboratory

### Create Lab Request

```bash
curl -X POST http://localhost:8080/api/v1/lab/requests \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "no_rawat": "2024/01/15/0001",
    "kd_jenis_prw": "LAB001",
    "tgl_permintaan": "2024-01-15",
    "jam_permintaan": "10:00:00",
    "dokter_perujuk": "D001",
    "keterangan": "Pemeriksaan darah lengkap"
  }'
```

### List Lab Requests

```bash
curl "http://localhost:8080/api/v1/lab/requests?noRawat=2024/01/15/0001" \
  -H "Authorization: Bearer <token>"
```

---

## Dashboard

### Get Statistics

```bash
curl "http://localhost:8080/api/v1/dashboard/stats?startDate=2024-01-01&endDate=2024-01-31" \
  -H "Authorization: Bearer <token>"
```

Response:
```json
{
  "total_patients": 15000,
  "total_registrations": 500,
  "registrations_today": 45,
  "active_inpatients": 120
}
```

### Get Today's Overview

```bash
curl http://localhost:8080/api/v1/dashboard/today \
  -H "Authorization: Bearer <token>"
```

---

## WebSocket

### Connect to WebSocket

```javascript
// JavaScript example
const ws = new WebSocket('ws://localhost:8080/ws?token=YOUR_JWT_TOKEN');

ws.onopen = () => {
  console.log('WebSocket connected');
  ws.send(JSON.stringify({
    action: 'subscribe',
    channel: 'notifications'
  }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received:', data);
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};

ws.onclose = () => {
  console.log('WebSocket disconnected');
};
```

---

## Error Handling

### Error Response Format

```json
{
  "error": "validation_error",
  "message": "Invalid input data",
  "details": {
    "field": "tgl_lahir",
    "reason": "invalid date format"
  }
}
```

### Common Error Codes

| Code | Description |
|------|-------------|
| 400 | Bad Request - Invalid input |
| 401 | Unauthorized - Invalid/expired token |
| 403 | Forbidden - Insufficient permissions |
| 404 | Not Found - Resource doesn't exist |
| 409 | Conflict - Duplicate resource |
| 422 | Unprocessable Entity - Validation error |
| 500 | Internal Server Error |
| 503 | Service Unavailable - Database error |

---

## Rate Limiting

API is rate-limited to 100 requests per minute per client.

### Headers

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1705123200
```

---

## Best Practices

1. **Always use HTTPS** in production
2. **Store tokens securely** - Use environment variables or secure storage
3. **Handle token expiry** - Refresh tokens before they expire
4. **Use pagination** - For large datasets, always use pagination
5. **Implement retry logic** - For transient errors, implement exponential backoff
6. **Cache responses** - Cache frequently accessed data client-side
7. **Validate input client-side** - Reduce API errors with client validation