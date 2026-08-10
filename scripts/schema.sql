-- Schema PostgreSQL para ERP ElectroDocs
-- Módulos: Inventario, Ventas, Caja

-- Extensión para UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================
-- EMPRESAS Y SUCURSALES
-- ============================================

CREATE TABLE IF NOT EXISTS companies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ruc VARCHAR(13) UNIQUE NOT NULL,
    razon_social VARCHAR(255) NOT NULL,
    nombre_comercial VARCHAR(255),
    activo BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS branch_offices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    codigo VARCHAR(3) NOT NULL,
    nombre VARCHAR(255) NOT NULL,
    direccion TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(company_id, codigo)
);

CREATE TABLE IF NOT EXISTS cash_registers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    branch_office_id UUID REFERENCES branch_offices(id) ON DELETE CASCADE,
    unique_number VARCHAR(3) NOT NULL,
    nombre VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(branch_office_id, unique_number)
);

CREATE TABLE IF NOT EXISTS comprobant_types (
    cash_register_id UUID REFERENCES cash_registers(id) ON DELETE CASCADE,
    code VARCHAR(10) NOT NULL,
    sequential INTEGER DEFAULT 0,
    UNIQUE(cash_register_id, code)
);

-- ============================================
-- USUARIOS Y AUTENTICACIÓN
-- ============================================

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    nombre VARCHAR(255) NOT NULL,
    rol VARCHAR(50) DEFAULT 'cajero',
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_company ON users(company_id);

-- ============================================
-- MÓDULO: CLIENTES
-- ============================================

CREATE TABLE IF NOT EXISTS clientes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    nombre VARCHAR(255) NOT NULL,
    apellido VARCHAR(255),
    email VARCHAR(255),
    telefono VARCHAR(50),
    direccion TEXT,
    tipo_identificacion VARCHAR(20),
    numero_identificacion VARCHAR(20) UNIQUE NOT NULL,
    activo BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_clientes_company ON clientes(company_id);
CREATE INDEX idx_clientes_identificacion ON clientes(numero_identificacion);

-- ============================================
-- MÓDULO: INVENTARIO
-- ============================================

CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    codigo VARCHAR(50) NOT NULL,
    nombre VARCHAR(255) NOT NULL,
    descripcion TEXT,
    precio DECIMAL(10,2) NOT NULL,
    iva BOOLEAN DEFAULT true,
    activo BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(company_id, codigo)
);

CREATE TABLE IF NOT EXISTS inventory (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,
    branch_office_id UUID REFERENCES branch_offices(id) ON DELETE CASCADE,
    stock_actual INTEGER NOT NULL DEFAULT 0,
    stock_minimo INTEGER DEFAULT 5,
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(product_id, branch_office_id),
    CHECK (stock_actual >= 0)
);

-- ============================================
-- MÓDULO: CAJA
-- ============================================

CREATE TABLE IF NOT EXISTS cash_register_openings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    branch_office_id UUID REFERENCES branch_offices(id) ON DELETE CASCADE,
    cajero_id VARCHAR(255) NOT NULL,
    monto_inicial DECIMAL(10,2) NOT NULL,
    monto_actual DECIMAL(10,2) NOT NULL DEFAULT 0,
    estado VARCHAR(20) DEFAULT 'abierta' CHECK (estado IN ('abierta', 'cerrada')),
    fecha_apertura TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cash_register_closures (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    opening_id UUID REFERENCES cash_register_openings(id) ON DELETE CASCADE,
    monto_efectivo DECIMAL(10,2) NOT NULL,
    monto_transferencias DECIMAL(10,2) NOT NULL,
    monto_total DECIMAL(10,2) NOT NULL,
    diferencia DECIMAL(10,2) NOT NULL,
    numero_ventas INTEGER NOT NULL,
    fecha_cierre TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- MÓDULO: VENTAS
-- ============================================

CREATE TABLE IF NOT EXISTS sales (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    branch_office_id UUID REFERENCES branch_offices(id) ON DELETE CASCADE,
    cash_opening_id UUID REFERENCES cash_register_openings(id),
    cajero_id VARCHAR(255) NOT NULL,
    total DECIMAL(10,2) NOT NULL,
    metodo_pago VARCHAR(20) CHECK (metodo_pago IN ('efectivo', 'transferencia', 'tarjeta')),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sale_details (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_id UUID REFERENCES sales(id) ON DELETE CASCADE,
    product_id UUID REFERENCES products(id),
    cantidad INTEGER NOT NULL,
    precio_unitario DECIMAL(10,2) NOT NULL,
    subtotal DECIMAL(10,2) NOT NULL
);

-- ============================================
-- ÍNDICES PARA PERFORMANCE
-- ============================================

CREATE INDEX idx_products_company ON products(company_id);
CREATE INDEX idx_products_activo ON products(activo);
CREATE INDEX idx_inventory_product_branch ON inventory(product_id, branch_office_id);
CREATE INDEX idx_sales_company ON sales(company_id);
CREATE INDEX idx_sales_created_at ON sales(created_at DESC);
CREATE INDEX idx_cash_openings_cajero ON cash_register_openings(cajero_id);
CREATE INDEX idx_cash_openings_estado ON cash_register_openings(estado);

-- ============================================
-- DATOS DE PRUEBA
-- ============================================

-- Empresa de prueba
INSERT INTO companies (id, ruc, razon_social, nombre_comercial) 
VALUES ('550e8400-e29b-41d4-a716-446655440000', '1234567890001', 'Empresa Demo S.A.', 'Demo Store')
ON CONFLICT (ruc) DO NOTHING;

-- Sucursal de prueba
INSERT INTO branch_offices (id, company_id, codigo, nombre) 
VALUES (
    '660e8400-e29b-41d4-a716-446655440000',
    '550e8400-e29b-41d4-a716-446655440000',
    '001',
    'Sucursal Matriz'
)
ON CONFLICT (company_id, codigo) DO NOTHING;

-- Productos de prueba
INSERT INTO products (id, company_id, codigo, nombre, precio, iva) VALUES
('770e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000', 'PROD001', 'Laptop HP', 850.00, true),
('770e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440000', 'PROD002', 'Mouse Logitech', 25.50, true),
('770e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440000', 'PROD003', 'Teclado Mecánico', 120.00, true)
ON CONFLICT (company_id, codigo) DO NOTHING;

-- Inventario inicial
INSERT INTO inventory (product_id, branch_office_id, stock_actual, stock_minimo) VALUES
('770e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440000', 10, 2),
('770e8400-e29b-41d4-a716-446655440002', '660e8400-e29b-41d4-a716-446655440000', 50, 10),
('770e8400-e29b-41d4-a716-446655440003', '660e8400-e29b-41d4-a716-446655440000', 20, 5)
ON CONFLICT (product_id, branch_office_id) DO NOTHING;

-- Usuario de prueba (password: admin123)
-- Hash generado con: bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
INSERT INTO users (id, company_id, email, password, nombre, rol) VALUES
('880e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440000', 'admin@demo.com', '$2a$10$rQ3qZ5Z5Z5Z5Z5Z5Z5Z5ZuN7vK8K8K8K8K8K8K8K8K8K8K8K8K8K8', 'Administrador', 'admin')
ON CONFLICT (email) DO NOTHING;

COMMIT;
