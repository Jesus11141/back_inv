# 🚀 Cómo Probar el Servidor

## 1️⃣ Compilar y Ejecutar

```bash
# Compilar
go build -o bin/server.exe ./cmds/server

# Ejecutar
./bin/server.exe
```

O directamente:

```bash
go run cmds/server/main.go
```

## 2️⃣ Verificar que Inició Correctamente

Deberías ver:

```
✅ Successfully loaded .env file
✅ PostgreSQL connection established
✅ Repositories initialized
✅ Business services initialized
✅ HTTP handlers initialized
✅ Routes configured

========================================
🚀 Server running on http://localhost:8080
========================================

Available endpoints:
  Legacy (Facturación):
    POST /v1/signing
    POST /v1/builder/invoice
    POST /v1/notifier/government

  New (ERP):
    POST /api/ventas/realizar
```

## 3️⃣ Probar con Postman/cURL

### Paso 1: Abrir Caja (Primero)

```bash
curl -X POST http://localhost:8080/api/caja/apertura \
  -H "Content-Type: application/json" \
  -d '{
    "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
    "cajero_id": "cajero123",
    "monto_inicial": 100.00
  }'
```

### Paso 2: Realizar Venta

```bash
curl -X POST http://localhost:8080/api/ventas/realizar \
  -H "Content-Type: application/json" \
  -d '{
    "company_id": "550e8400-e29b-41d4-a716-446655440000",
    "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
    "cajero_id": "cajero123",
    "metodo_pago": "efectivo",
    "items": [
      {
        "producto_id": "770e8400-e29b-41d4-a716-446655440002",
        "cantidad": 2,
        "precio_unitario": 25.50
      }
    ]
  }'
```

**Respuesta esperada:**

```json
{
  "success": true,
  "venta": {
    "id": "...",
    "company_id": "550e8400-e29b-41d4-a716-446655440000",
    "total": 51.00,
    "metodo_pago": "efectivo"
  }
}
```

## 4️⃣ Verificar en PostgreSQL

```sql
-- Ver stock actualizado (debería ser 48, era 50)
SELECT p.codigo, p.nombre, i.stock_actual 
FROM products p 
JOIN inventory i ON p.id = i.product_id
WHERE p.codigo = 'PROD002';

-- Ver la venta registrada
SELECT * FROM sales ORDER BY created_at DESC LIMIT 1;

-- Ver detalles de la venta
SELECT * FROM sale_details ORDER BY id DESC LIMIT 1;

-- Ver caja actualizada
SELECT * FROM cash_register_openings WHERE estado = 'abierta';
```

## 5️⃣ Probar Rollback (Stock Insuficiente)

```bash
# Intentar vender 100 unidades (solo hay 48)
curl -X POST http://localhost:8080/api/ventas/realizar \
  -H "Content-Type: application/json" \
  -d '{
    "company_id": "550e8400-e29b-41d4-a716-446655440000",
    "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
    "cajero_id": "cajero123",
    "metodo_pago": "efectivo",
    "items": [
      {
        "producto_id": "770e8400-e29b-41d4-a716-446655440002",
        "cantidad": 100,
        "precio_unitario": 25.50
      }
    ]
  }'
```

**Respuesta esperada:**

```json
{
  "error": "Error realizando venta: stock insuficiente para producto ..."
}
```

**Verificar:** El stock NO debe cambiar (sigue en 48).

## 6️⃣ IDs de Prueba

```
Empresa:   550e8400-e29b-41d4-a716-446655440000
Sucursal:  660e8400-e29b-41d4-a716-446655440000

Productos:
- Laptop:   770e8400-e29b-41d4-a716-446655440001 ($850.00, stock: 10)
- Mouse:    770e8400-e29b-41d4-a716-446655440002 ($25.50, stock: 50)
- Teclado:  770e8400-e29b-41d4-a716-446655440003 ($120.00, stock: 20)
```

## 🎯 Casos de Prueba

### ✅ Caso 1: Venta Exitosa
- Caja abierta
- Stock suficiente
- Resultado: Venta creada, stock reducido, caja actualizada

### ❌ Caso 2: Caja No Abierta
- No hay caja abierta para el cajero
- Resultado: Error "caja no abierta"

### ❌ Caso 3: Stock Insuficiente
- Intentar vender más de lo disponible
- Resultado: Error "stock insuficiente", ROLLBACK automático

### ✅ Caso 4: Venta Múltiple
- Vender varios productos en una sola transacción
- Resultado: Todos los stocks se reducen correctamente

## 🐛 Troubleshooting

### Error: "connection refused"
```bash
# Verificar que PostgreSQL está corriendo
psql -U postgres -d erp_electrodocs -c "SELECT 1"
```

### Error: "caja no abierta"
```bash
# Primero abrir caja
curl -X POST http://localhost:8080/api/caja/apertura ...
```

### Error: "stock insuficiente"
```sql
-- Verificar stock disponible
SELECT * FROM inventory WHERE product_id = '...';
```

## ✅ Resultado Esperado

Si todo funciona:
1. ✅ Servidor inicia sin errores
2. ✅ Venta se registra correctamente
3. ✅ Stock se reduce automáticamente
4. ✅ Caja se actualiza
5. ✅ Rollback funciona si hay error

¡Listo para producción! 🚀
