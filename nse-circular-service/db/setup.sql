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
    content TEXT,
    pub_date TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 5. Create an index on the pub_date for faster sorting
CREATE INDEX IF NOT EXISTS idx_circulars_pub_date ON circulars(pub_date DESC);

-- 6. Create the embeddings table
CREATE TABLE IF NOT EXISTS circular_embeddings (
    id SERIAL PRIMARY KEY,
    circular_id INTEGER REFERENCES circulars(id) ON DELETE CASCADE,
    embedding vector(768), -- Vector size for nomic-embed-text
    content TEXT,           -- The text data for which embedding is generated
    metadata JSONB,         -- Optional metadata
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 7. Create a vector index for similarity search
-- Adjust index parameters (m, ef_construction) as needed for performance/accuracy
CREATE INDEX IF NOT EXISTS idx_circular_embeddings_vector ON circular_embeddings USING hnsw (embedding vector_cosine_ops);


