WITH comp AS (
    INSERT INTO companies (ruc, razon_social, nombre_comercial, activo) 
    VALUES ('1722345053001', 'EMPRESA PRUEBA', 'EMPRESA PRUEBA', true)
    ON CONFLICT (ruc) DO UPDATE SET razon_social = EXCLUDED.razon_social
    RETURNING id
),
bo AS (
    INSERT INTO branch_offices (company_id, codigo, nombre, direccion) 
    SELECT id, '001', 'Matriz', 'Quito' FROM comp 
    ON CONFLICT (company_id, codigo) DO UPDATE SET nombre = EXCLUDED.nombre 
    RETURNING id
),
cr AS (
    INSERT INTO cash_registers (branch_office_id, unique_number, nombre) 
    SELECT id, '001', 'Caja Principal' FROM bo 
    ON CONFLICT (branch_office_id, unique_number) DO UPDATE SET nombre = EXCLUDED.nombre 
    RETURNING id
)
INSERT INTO comprobant_types (cash_register_id, code, sequential) 
SELECT id, '01', 0 FROM cr 
ON CONFLICT (cash_register_id, code) DO NOTHING;

-- Also insert for Credit Notes
WITH cr AS (
    SELECT cr.id FROM cash_registers cr
    JOIN branch_offices bo ON cr.branch_office_id = bo.id
    JOIN companies c ON bo.company_id = c.id
    WHERE c.ruc = '1722345053001' AND bo.codigo = '001' AND cr.unique_number = '001'
)
INSERT INTO comprobant_types (cash_register_id, code, sequential) 
SELECT id, '04', 0 FROM cr 
ON CONFLICT (cash_register_id, code) DO NOTHING;
