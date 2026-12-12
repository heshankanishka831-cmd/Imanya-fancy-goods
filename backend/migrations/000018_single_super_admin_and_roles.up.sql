-- Enforce that at most one user can hold role_id = 1 (Super Administrator)
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_single_super_admin ON users (role_id) WHERE role_id = 1;

-- Ensure multi-level staff roles exist
INSERT INTO roles (name, description) VALUES
    ('ADMIN', 'Administrative operations according to assigned permissions'),
    ('MANAGER', 'Management operations according to assigned permissions'),
    ('STAFF', 'General staff access to assigned modules'),
    ('INVENTORY_MANAGER', 'Inventory and stock management'),
    ('SALES_MANAGER', 'Sales, orders, and customer management'),
    ('CUSTOMER_SUPPORT', 'Customer support and order assistance'),
    ('ACCOUNTANT', 'Financial reports, payments, and accounting')
ON CONFLICT (name) DO NOTHING;
