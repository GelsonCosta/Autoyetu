CREATE TYPE node_type AS ENUM ('INITIAL');

CREATE TABLE IF NOT EXISTS nodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type node_type NOT NULL DEFAULT 'INITIAL',
    position JSONB NOT NULL DEFAULT '{"x": 0, "y": 0}',
    data JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_nodes_workflow_id ON nodes(workflow_id);

CREATE TABLE IF NOT EXISTS connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    from_node_id UUID NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    to_node_id UUID NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    from_output TEXT NOT NULL DEFAULT 'main',
    to_input TEXT NOT NULL DEFAULT 'main',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_to_node_id UNIQUE (to_node_id),
    CONSTRAINT unique_from_node_output UNIQUE (from_node_id, from_output),
    CONSTRAINT unique_to_node_input UNIQUE (to_node_id, to_input)
);

CREATE INDEX IF NOT EXISTS idx_connections_workflow_id ON connections(workflow_id);
CREATE INDEX IF NOT EXISTS idx_connections_from_node_id ON connections(from_node_id);
CREATE INDEX IF NOT EXISTS idx_connections_to_node_id ON connections(to_node_id);
