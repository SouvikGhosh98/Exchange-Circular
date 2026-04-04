-- 1. Create the structured_circular_data table
-- This stores general JSON extraction results from LLM
CREATE TABLE IF NOT EXISTS structured_circular_data (
    id SERIAL PRIMARY KEY,
    circular_id INTEGER NOT NULL REFERENCES circulars(id) ON DELETE CASCADE,
    data_type TEXT NOT NULL, -- e.g., 'ISIN_CHANGE'
    data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Create the isin_changes table
-- This stores specific information about ISIN changes (Company Name, New ISIN, Effective Date)
CREATE TABLE IF NOT EXISTS isin_changes (
    id SERIAL PRIMARY KEY,
    circular_id INTEGER NOT NULL REFERENCES circulars(id) ON DELETE CASCADE,
    company_name TEXT NOT NULL,
    new_isin TEXT NOT NULL,
    effective_date DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Add indexes for faster lookup
CREATE INDEX IF NOT EXISTS idx_structured_circular_data_circular_id ON structured_circular_data(circular_id);
CREATE INDEX IF NOT EXISTS idx_structured_circular_data_type ON structured_circular_data(data_type);
CREATE INDEX IF NOT EXISTS idx_isin_changes_circular_id ON isin_changes(circular_id);
CREATE INDEX IF NOT EXISTS idx_isin_changes_new_isin ON isin_changes(new_isin);
