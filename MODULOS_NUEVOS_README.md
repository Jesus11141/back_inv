# 🚀 Nuevos Módulos Backend - Inventario, Ventas, Caja

## ✅ Módulos Creados

```
internal/
├── shared/database/
│   └── postgres.go              ✅ Pool de conexiones
│
├── inventario/
│   ├── domain/producto.go       ✅ Entidades
│   ├── ports/repository.go      ✅ Interfaces
│   ├── adapters/postgres_repository.go  ✅ PostgreSQL
│   └── service/inventario_service.go    ✅ Lógica de negocio
│
├── caja/
│   ├── domain/caja.go           ✅ Entidades
│   ├── ports/repository.go      ✅ Interfaces
│   ├── adapters/postgres_repository.go  ✅ PostgreSQL
│   └── service/caja_service.go  ✅ Lógica de negocio
│
└── ventas/
    ├── domain/venta.go          ✅ Entidades
    ├── ports/repository.go      ✅ Interfaces
    ├── adapters/postgres_repository.go  ✅ PostgreSQL
    └── service/venta_service.go ✅ USA inventario + caja
```

## 📋 Pasos para Implementar

### 1. Instalar PostgreSQL

```bash
# Windows (con Chocolatey)
choco install postgresql

# O descargar desde: https://www.postgresql.org/download/windows/
```

### 2. Crear Base de Datos

```bash
# Abrir psql
psql -U postgres

# Crear base de datos
CREATE DATABASE erp_electrodocs;

# Salir
\q
```

### 3. Ejecutar Schema

```bash
cd c:\Users\Raul\Desktop\factura\electrodocs

# Ejecutar schema
psql -U postgres -d erp_electrodocs -f scripts\schema.sql
```

### 4. Configurar .env

Agregar a `electrodocs/.env`:

```env
# PostgreSQL
DATABASE_URL=postgres://postgres:tu_password@localhost:5432/erp_electrodocs?sslmode=disable
```

### 5. Instalar Dependencia PostgreSQL

```bash
cd c:\Users\Raul\Desktop\factura\electrodocs

# Instalar driver PostgreSQL
go get github.com/lib/pq
go get github.com/google/uuid
```

### 6. Actualizar go.mod

Cambiar en todos los archivos:
```go
// De:
"github.com/tu-usuario/electrodocs/internal/..."

// A:
"electrodocs/internal/..."
```

O configurar el module name correcto en `go.mod`.

### 7. Crear Handlers (Próximo paso)

Necesitarás crear handlers HTTP para exponer los endpoints:

```
internal/
├── inventario/handlers/
│   └── inventario_handler.go
├── caja/handlers/
│   └── caja_handler.go
└── ventas/handlers/
    └── venta_handler.go
```

### 8. Actualizar main.go

Inyectar dependencias en `cmds/server/main.go`:

```go
// 1. Crear pool DB
db, err := database.NewPostgresDB()

// 2. Crear repositorios
productoRepo := inventarioAdapters.NewPostgresProductoRepository(db)
inventarioRepo := inventarioAdapters.NewPostgresInventarioRepository(db)
cajaRepo := cajaAdapters.NewPostgresCajaRepository(db)
ventaRepo := ventasAdapters.NewPostgresVentaRepository(db)

// 3. Crear servicios
inventarioSvc := inventarioService.NewInventarioService(productoRepo, inventarioRepo)
cajaSvc := cajaService.NewCajaService(cajaRepo)
ventaSvc := ventasService.NewVentaService(ventaRepo, inventarioSvc, cajaSvc, db)

// 4. Crear handlers y rutas
```

## 🔥 Flujo de Venta Completa

```go
// POST /api/ventas/realizar
{
  "company_id": "550e8400-e29b-41d4-a716-446655440000",
  "sucursal_id": "660e8400-e29b-41d4-a716-446655440000",
  "cajero_id": "cajero123",
  "metodo_pago": "efectivo",
  "items": [
    {
      "producto_id": "770e8400-e29b-41d4-a716-446655440001",
      "cantidad": 2,
      "precio_unitario": 850.00
    }
  ]
}

↓ VentaService.RealizarVenta()
  ├─ BEGIN TRANSACTION
  ├─ Verificar caja abierta (CajaService)
  ├─ Reducir stock (InventarioService) ← Módulo independiente
  ├─ Crear venta
  ├─ Crear detalles
  ├─ Actualizar caja (CajaService) ← Módulo independiente
  └─ COMMIT (o ROLLBACK si falla)
```

## ✅ Ventajas de Esta Arquitectura

1. **Módulos Independientes**
   - Inventario funciona solo
   - Caja funciona solo
   - Ventas los usa pero no los modifica

2. **Transacción ACID**
   - Todo o nada
   - Si falla stock → Rollback automático
   - Datos siempre consistentes

3. **Fácil de Testear**
   - Mocks por módulo
   - Tests unitarios simples

4. **Fácil de Mantener**
   - Cambios aislados
   - Sin efectos colaterales

## 🎯 Próximos Pasos

1. ✅ Crear handlers HTTP
2. ✅ Actualizar main.go con inyección de dependencias
3. ✅ Probar endpoints con Postman
4. ✅ Conectar con frontend Angular

## 📊 Datos de Prueba

El schema incluye datos de prueba:

- **Empresa**: Empresa Demo S.A. (RUC: 1234567890001)
- **Sucursal**: Sucursal Matriz (código: 001)
- **Productos**:
  - PROD001: Laptop HP ($850.00) - Stock: 10
  - PROD002: Mouse Logitech ($25.50) - Stock: 50
  - PROD003: Teclado Mecánico ($120.00) - Stock: 20

## 🔍 Verificar Instalación

```sql
-- Conectar a la base de datos
psql -U postgres -d erp_electrodocs

-- Ver tablas
\dt

-- Ver productos
SELECT * FROM products;

-- Ver inventario
SELECT p.nombre, i.stock_actual 
FROM products p 
JOIN inventory i ON p.id = i.product_id;
```

## 🚨 Troubleshooting

### Error: "pq: password authentication failed"
```bash
# Editar pg_hba.conf y cambiar method a 'trust' temporalmente
# Ubicación: C:\Program Files\PostgreSQL\XX\data\pg_hba.conf
```

### Error: "module not found"
```bash
# Verificar go.mod tiene el module name correcto
go mod tidy
```

### Error: "database does not exist"
```bash
# Crear la base de datos primero
psql -U postgres -c "CREATE DATABASE erp_electrodocs;"
```
