-- Criar tabela orders
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_name VARCHAR(255) NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Criar índice para melhor performance
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);

-- Inserir dados de exemplo
INSERT INTO orders (customer_name, product_name, quantity, total_price, status) VALUES
    ('João Silva', 'Notebook Dell Inspiron', 2, 3500.00, 'pending'),
    ('Maria Santos', 'Mouse Wireless Logitech', 5, 250.00, 'completed'),
    ('Pedro Oliveira', 'Teclado Mecânico', 1, 450.00, 'processing'); 