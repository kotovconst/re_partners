-- Packing Service Database Schema
-- Optimized pack calculation for order fulfillment

-- =====================================================
-- CORE TABLES
-- =====================================================

-- Pack Sizes Configuration
-- Stores available pack sizes for items
CREATE TABLE IF NOT EXISTS pack_sizes (
    pack_size_id SERIAL PRIMARY KEY,
    size INTEGER NOT NULL UNIQUE, -- Number of items in the pack (250, 500, 1000, 2000, 5000)
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_positive_size CHECK (size > 0)
);

-- Packing Calculations Log
-- Stores the history of packing calculations for auditing
CREATE TABLE IF NOT EXISTS packing_calculations (
    calculation_id BIGSERIAL PRIMARY KEY,
    items_ordered INTEGER NOT NULL,
    calculation_result JSONB NOT NULL, -- Stores the pack breakdown
    total_packs INTEGER NOT NULL,
    total_items INTEGER NOT NULL,
    excess_items INTEGER NOT NULL, -- How many extra items beyond what was ordered
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT chk_positive_items CHECK (items_ordered > 0),
    CONSTRAINT chk_valid_totals CHECK (total_items >= items_ordered)
);

-- =====================================================
-- INDEXES
-- =====================================================

CREATE INDEX idx_pack_sizes_active ON pack_sizes(is_active) WHERE is_active = true;
CREATE INDEX idx_pack_sizes_size ON pack_sizes(size);
CREATE INDEX idx_packing_calculations_items ON packing_calculations(items_ordered);
CREATE INDEX idx_packing_calculations_created ON packing_calculations(created_at DESC);

-- =====================================================
-- TRIGGERS
-- =====================================================

-- Auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_pack_sizes_updated_at
    BEFORE UPDATE ON pack_sizes
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- SEED DATA
-- =====================================================

-- Insert default pack sizes as per requirements
INSERT INTO pack_sizes (size) VALUES
    (250),
    (500),
    (1000),
    (2000),
    (5000)
ON CONFLICT (size) DO NOTHING;

-- =====================================================
-- VIEWS FOR REPORTING
-- =====================================================

-- View for active pack sizes ordered by size
CREATE OR REPLACE VIEW active_pack_sizes AS
SELECT
    pack_size_id,
    size
FROM pack_sizes
WHERE is_active = true
ORDER BY size DESC;

-- View for calculation statistics
CREATE OR REPLACE VIEW packing_statistics AS
SELECT
    DATE(created_at) as calculation_date,
    COUNT(*) as total_calculations,
    AVG(items_ordered) as avg_items_ordered,
    AVG(total_packs) as avg_packs_used,
    AVG(excess_items) as avg_excess_items,
    SUM(excess_items) as total_excess_items
FROM packing_calculations
GROUP BY DATE(created_at)
ORDER BY calculation_date DESC;