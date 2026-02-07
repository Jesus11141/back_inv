-- Tabla para registrar facturas generadas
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
    estado VARCHAR(20) DEFAULT 'generada' CHECK (estado IN ('generada', 'firmada', 'autorizada', 'anulada')),
    archivo_xml TEXT,
    archivo_pdf TEXT,
    fecha_emision TIMESTAMP NOT NULL DEFAULT NOW(),
    fecha_autorizacion TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_facturas_company ON facturas(company_id);
CREATE INDEX idx_facturas_cliente ON facturas(cliente_identificacion);
CREATE INDEX idx_facturas_fecha ON facturas(fecha_emision DESC);
CREATE INDEX idx_facturas_estado ON facturas(estado);
CREATE INDEX idx_facturas_clave ON facturas(clave_acceso);
