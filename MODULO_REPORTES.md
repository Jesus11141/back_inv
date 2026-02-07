# Módulo de Reportes de Facturación

## Descripción
Módulo para que el administrador pueda consultar y visualizar las facturas generadas por fecha.

## Instalación de la tabla

Ejecutar el script SQL:
```bash
psql -U postgres -d electrodocs -f scripts/add_facturas_table.sql
```

O ejecutar manualmente:
```sql
CREATE TABLE IF NOT EXISTS facturas (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    cliente_identificacion VARCHAR(20) NOT NULL,
    cliente_nombre VARCHAR(255) NOT NULL,
    secuencial VARCHAR(20) NOT NULL,
    clave_acceso VARCHAR(49),
    subtotal DECIMAL(10,2) NOT NULL,
    iva DECIMAL(10,2) NOT NULL,
    total DECIMAL(10,2) NOT NULL,
    estado VARCHAR(20) DEFAULT 'generada',
    archivo_xml TEXT,
    archivo_pdf TEXT,
    fecha_emision TIMESTAMP NOT NULL DEFAULT NOW(),
    fecha_autorizacion TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);
```

## Endpoints Disponibles

### 1. Obtener Facturas por Rango de Fechas
**GET** `/api/reportes/facturas?fecha_inicio=2025-12-01&fecha_fin=2025-12-08`

**Headers:**
```
Authorization: Bearer <token>
```

**Respuesta:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "company_id": "uuid",
      "cliente_identificacion": "1105073538",
      "cliente_nombre": "Raul Hidalgo",
      "secuencial": "000000124",
      "clave_acceso": "0812202501172234505300110010010000001249696657413",
      "subtotal": 1.25,
      "iva": 0.19,
      "total": 1.44,
      "estado": "autorizada",
      "archivo_xml": "1105073538/authorized/xml/authorized_1765244235.xml",
      "archivo_pdf": "",
      "fecha_emision": "2025-12-08T20:37:14Z",
      "fecha_autorizacion": "2025-12-08T20:37:26Z"
    }
  ],
  "total": 1
}
```

### 2. Obtener Detalle de una Factura
**GET** `/api/reportes/factura?id=<uuid>`

**Headers:**
```
Authorization: Bearer <token>
```

**Respuesta:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "cliente_identificacion": "1105073538",
    "cliente_nombre": "Raul Hidalgo",
    "subtotal": 1.25,
    "iva": 0.19,
    "total": 1.44,
    "estado": "autorizada",
    "fecha_emision": "2025-12-08T20:37:14Z"
  }
}
```

### 3. Obtener Resumen Diario
**GET** `/api/reportes/resumen?fecha=2025-12-08`

**Headers:**
```
Authorization: Bearer <token>
```

**Respuesta:**
```json
{
  "success": true,
  "fecha": "2025-12-08",
  "data": {
    "total_facturas": 5,
    "total_subtotal": 125.50,
    "total_iva": 19.20,
    "total_general": 144.70,
    "autorizadas": 4,
    "anuladas": 0
  }
}
```

## Estados de Factura

- `generada`: Factura creada pero no firmada
- `firmada`: Factura firmada digitalmente
- `autorizada`: Factura autorizada por el SRI
- `anulada`: Factura anulada

## Flujo Automático

1. Al generar una factura → Se guarda con estado `generada`
2. Al autorizar en el SRI → Se actualiza a estado `autorizada` y se registra `fecha_autorizacion`

## Uso desde el Frontend

```javascript
// Obtener facturas del día
const response = await fetch('/api/reportes/facturas?fecha_inicio=2025-12-08&fecha_fin=2025-12-08', {
  headers: {
    'Authorization': `Bearer ${token}`
  }
});
const data = await response.json();

// Obtener resumen del día
const resumen = await fetch('/api/reportes/resumen?fecha=2025-12-08', {
  headers: {
    'Authorization': `Bearer ${token}`
  }
});
```
