-- 1. Create the database (Run this while connected to 'postgres' or default database)
CREATE DATABASE nse_circular;

-- 2. Connect to the database
\c nse_circular;

-- 3. Enable pgvector extension (Required for vector similarity search)
CREATE EXTENSION IF NOT EXISTS vector;

-- 4. Create the Circulars table
CREATE TABLE IF NOT EXISTS circulars (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    link TEXT UNIQUE NOT NULL,
    description TEXT,
    pub_date TIMESTAMP WITH TIME ZONE,
    
    -- Example vector column for embeddings (uncomment and adjust dimension as needed)
    -- embedding vector(1536),

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 5. Create an index on the pub_date for faster sorting
CREATE INDEX IF NOT EXISTS idx_circulars_pub_date ON circulars(pub_date DESC);


