# 🧪 Requests de Prueba - ERP ElectroDocs

## 🚀 Ejecutar Servidor

```bash
go run cmds/server/main.go
```

---

## 1️⃣ Abrir Caja

**POST** `http://localhost:8080/api/caja/apertura`

```json
{
  "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
  "cajero_id": "cajero123",
  "monto_inicial": 100.00
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/api/caja/apertura ^
  -H "Content-Type: application/json" ^
  -d "{\"sucursal_id\": \"660e8400-e29b-41d4-a716-446655440000\", \"cajero_id\": \"cajero123\", \"monto_inicial\": 100.00}"
```

**Respuesta esperada:**
```json
{
  "success": true,
  "apertura": {
    "id": "...",
    "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
    "cajero_id": "cajero123",
    "monto_inicial": 100.00,
    "estado": "abierta"
  },
  "message": "Caja abierta exitosamente"
}
```

---

## 2️⃣ Consultar Caja Activa

**GET** `http://localhost:8080/api/caja/activa?cajero_id=cajero123`

**cURL:**
```bash
curl -X GET "http://localhost:8080/api/caja/activa?cajero_id=cajero123"
```

**Respuesta esperada:**
```json
{
  "success": true,
  "apertura": {
    "id": "...",
    "cajero_id": "cajero123",
    "monto_inicial": 100.00,
    "monto_actual": 100.00,
    "estado": "abierta"
  }
}
```

---

## 3️⃣ Realizar Venta

**POST** `http://localhost:8080/api/ventas/realizar`

```json
{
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
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/api/ventas/realizar ^
  -H "Content-Type: application/json" ^
  -d "{\"company_id\": \"550e8400-e29b-41d4-a716-446655440000\", \"sucursal_id\": \"660e8400-e29b-41d4-a716-446655440000\", \"cajero_id\": \"cajero123\", \"metodo_pago\": \"efectivo\", \"items\": [{\"producto_id\": \"770e8400-e29b-41d4-a716-446655440002\", \"cantidad\": 2, \"precio_unitario\": 25.50}]}"
```

**Respuesta esperada:**
```json
{
  "success": true,
  "venta": {
    "id": "...",
    "company_id": "550e8400-e29b-41d4-a716-446655440000",
    "total": 51.00,
    "metodo_pago": "efectivo",
    "items": [...]
  }
}
```

---

## 4️⃣ Verificar en PostgreSQL

```sql
-- Ver stock actualizado (debería ser 48, era 50)
SELECT p.codigo, p.nombre, i.stock_actual 
FROM products p 
JOIN inventory i ON p.id = i.product_id
WHERE p.codigo = 'PROD002';

-- Ver la venta
SELECT * FROM sales ORDER BY created_at DESC LIMIT 1;

-- Ver caja actualizada (debería ser 151.00)
SELECT cajero_id, monto_inicial, monto_actual, estado 
FROM cash_register_openings 
WHERE estado = 'abierta';
```

---

## 🎯 Flujo Completo

```
1. Abrir Caja
   └─> POST /api/caja/apertura
   └─> Monto inicial: $100.00

2. Realizar Venta
   └─> POST /api/ventas/realizar
   └─> 2 Mouse @ $25.50 = $51.00
   
3. Resultado:
   ✅ Stock: 50 → 48
   ✅ Venta registrada: $51.00
   ✅ Caja: $100.00 → $151.00
```

---

## 🐛 Casos de Error

### Error: "caja no abierta"
```bash
# Primero abrir caja
curl -X POST http://localhost:8080/api/caja/apertura ...
```

### Error: "stock insuficiente"
```bash
# Intentar vender 100 unidades (solo hay 50)
# Resultado: Error + Rollback automático
```

---

## 📋 IDs de Prueba

```
Empresa:   550e8400-e29b-41d4-a716-446655440000
Sucursal:  660e8400-e29b-41d4-a716-446655440000

Productos:
- Laptop:   770e8400-e29b-41d4-a716-446655440001 ($850.00, stock: 10)
- Mouse:    770e8400-e29b-41d4-a716-446655440002 ($25.50, stock: 50)
- Teclado:  770e8400-e29b-41d4-a716-446655440003 ($120.00, stock: 20)
```

---

## ✅ Resultado Esperado

Si todo funciona:
1. ✅ Caja se abre correctamente
2. ✅ Venta se registra
3. ✅ Stock se reduce (50 → 48)
4. ✅ Caja se actualiza ($100 → $151)
5. ✅ Transacción ACID funciona

¡Listo para probar! 🚀
