package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/gelsoncosta/autoyetu/internal/model"
)

var (
	ErrWorkflowNotFound = errors.New("workflow not found")
)

type WorkflowRepository interface {
	Create(ctx context.Context, workflow *model.Workflow) error
	GetByID(ctx context.Context, id string, userID int) (*model.Workflow, error)
	FindAllByUser(ctx context.Context, userID int, search string, offset, limit int) ([]model.Workflow, int, error)
	Update(ctx context.Context, workflow *model.Workflow) error
	Delete(ctx context.Context, id string, userID int) error
}

type workflowRepository struct {
	db *sql.DB
}

func NewWorkflowRepository(db *sql.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func isValidUUID(u string) bool {
	_, err := uuid.Parse(u)
	return err == nil
}

func (r *workflowRepository) Create(ctx context.Context, w *model.Workflow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Insert Workflow
	workflowQuery := `
		INSERT INTO workflows (name, user_id)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRowContext(ctx, workflowQuery, w.Name, w.UserID).Scan(&w.ID, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return err
	}

	// 2. Insert Initial Node (type = INITIAL, position = {x:0, y:0})
	initialNodeQuery := `
		INSERT INTO nodes (workflow_id, name, type, position, data)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	posBytes, _ := json.Marshal(model.Position{X: 0, Y: 0})
	dataBytes := []byte("{}")

	initialNode := model.Node{
		WorkflowID: w.ID,
		Name:       "Initial Node",
		Type:       model.NodeTypeInitial,
		Position:   model.Position{X: 0, Y: 0},
		Data:       map[string]any{},
	}

	err = tx.QueryRowContext(
		ctx,
		initialNodeQuery,
		w.ID,
		initialNode.Name,
		initialNode.Type,
		posBytes,
		dataBytes,
	).Scan(&initialNode.ID, &initialNode.CreatedAt, &initialNode.UpdatedAt)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	w.Nodes = []model.Node{initialNode}
	w.Connections = []model.Connection{}
	return nil
}

func (r *workflowRepository) GetByID(ctx context.Context, id string, userID int) (*model.Workflow, error) {
	// 1. Fetch Workflow
	query := `
		SELECT id, name, user_id, created_at, updated_at
		FROM workflows
		WHERE id = $1 AND user_id = $2
	`
	w := &model.Workflow{}
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(&w.ID, &w.Name, &w.UserID, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkflowNotFound
		}
		return nil, err
	}

	// 2. Fetch Nodes
	nodesQuery := `
		SELECT id, workflow_id, name, type, position, data, created_at, updated_at
		FROM nodes
		WHERE workflow_id = $1
		ORDER BY created_at ASC
	`
	nodeRows, err := r.db.QueryContext(ctx, nodesQuery, id)
	if err != nil {
		return nil, err
	}
	defer nodeRows.Close()

	nodesMap := make(map[string]*model.Node)
	nodesList := []model.Node{}

	for nodeRows.Next() {
		var n model.Node
		var posBytes, dataBytes []byte
		if err := nodeRows.Scan(&n.ID, &n.WorkflowID, &n.Name, &n.Type, &posBytes, &dataBytes, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(posBytes, &n.Position)
		if len(dataBytes) > 0 {
			_ = json.Unmarshal(dataBytes, &n.Data)
		}
		if n.Data == nil {
			n.Data = make(map[string]any)
		}
		n.OutputConnections = []model.Connection{}
		n.InputConnections = []model.Connection{}
		nodesList = append(nodesList, n)
	}
	if err := nodeRows.Err(); err != nil {
		return nil, err
	}

	for i := range nodesList {
		nodesMap[nodesList[i].ID] = &nodesList[i]
	}

	// 3. Fetch Connections
	connQuery := `
		SELECT id, workflow_id, from_node_id, to_node_id, from_output, to_input, created_at, updated_at
		FROM connections
		WHERE workflow_id = $1
		ORDER BY created_at ASC
	`
	connRows, err := r.db.QueryContext(ctx, connQuery, id)
	if err != nil {
		return nil, err
	}
	defer connRows.Close()

	connectionsList := []model.Connection{}
	for connRows.Next() {
		var c model.Connection
		if err := connRows.Scan(&c.ID, &c.WorkflowID, &c.FromNodeID, &c.ToNodeID, &c.FromOutput, &c.ToInput, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}

		if fromNode, ok := nodesMap[c.FromNodeID]; ok {
			fromNode.OutputConnections = append(fromNode.OutputConnections, c)
		}
		if toNode, ok := nodesMap[c.ToNodeID]; ok {
			toNode.InputConnections = append(toNode.InputConnections, c)
		}

		connectionsList = append(connectionsList, c)
	}
	if err := connRows.Err(); err != nil {
		return nil, err
	}

	// Re-assign mapped nodes back to nodesList
	finalNodes := make([]model.Node, len(nodesList))
	for i, n := range nodesList {
		finalNodes[i] = *nodesMap[n.ID]
	}

	w.Nodes = finalNodes
	w.Connections = connectionsList
	return w, nil
}

func (r *workflowRepository) FindAllByUser(ctx context.Context, userID int, search string, offset, limit int) ([]model.Workflow, int, error) {
	countQuery := `SELECT COUNT(*) FROM workflows WHERE user_id = $1 AND name ILIKE $2`
	searchParam := "%" + search + "%"
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, userID, searchParam).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, name, user_id, created_at, updated_at
		FROM workflows
		WHERE user_id = $1 AND name ILIKE $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.QueryContext(ctx, query, userID, searchParam, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	workflows := []model.Workflow{}
	for rows.Next() {
		var w model.Workflow
		if err := rows.Scan(&w.ID, &w.Name, &w.UserID, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, 0, err
		}
		workflows = append(workflows, w)
	}

	return workflows, total, rows.Err()
}

func (r *workflowRepository) Update(ctx context.Context, w *model.Workflow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Update workflow name & updated_at
	query := `
		UPDATE workflows
		SET name = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND user_id = $3
		RETURNING updated_at
	`
	err = tx.QueryRowContext(ctx, query, w.Name, w.ID, w.UserID).Scan(&w.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkflowNotFound
		}
		return err
	}

	// 2. If Nodes slice is provided, replace nodes & connections
	if w.Nodes != nil {
		idMap := make(map[string]string)

		// Delete existing connections
		_, err = tx.ExecContext(ctx, "DELETE FROM connections WHERE workflow_id = $1", w.ID)
		if err != nil {
			return err
		}

		// Delete existing nodes
		_, err = tx.ExecContext(ctx, "DELETE FROM nodes WHERE workflow_id = $1", w.ID)
		if err != nil {
			return err
		}

		// Re-insert nodes
		nodeInsertQuery := `
			INSERT INTO nodes (id, workflow_id, name, type, position, data)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING created_at, updated_at
		`
		for i := range w.Nodes {
			n := &w.Nodes[i]
			oldID := n.ID
			if !isValidUUID(n.ID) {
				n.ID = uuid.New().String()
			}
			if oldID != "" {
				idMap[oldID] = n.ID
			}

			n.WorkflowID = w.ID
			if n.Name == "" {
				n.Name = string(n.Type)
			}
			posBytes, _ := json.Marshal(n.Position)
			dataBytes, _ := json.Marshal(n.Data)
			if n.Data == nil {
				dataBytes = []byte("{}")
			}

			err = tx.QueryRowContext(ctx, nodeInsertQuery, n.ID, w.ID, n.Name, n.Type, posBytes, dataBytes).Scan(&n.CreatedAt, &n.UpdatedAt)
			if err != nil {
				return err
			}
		}

		// Re-insert connections
		if w.Connections != nil {
			connInsertQuery := `
				INSERT INTO connections (id, workflow_id, from_node_id, to_node_id, from_output, to_input)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING created_at, updated_at
			`
			for i := range w.Connections {
				c := &w.Connections[i]
				if !isValidUUID(c.ID) {
					c.ID = uuid.New().String()
				}
				if mappedFrom, ok := idMap[c.FromNodeID]; ok {
					c.FromNodeID = mappedFrom
				}
				if mappedTo, ok := idMap[c.ToNodeID]; ok {
					c.ToNodeID = mappedTo
				}

				c.WorkflowID = w.ID
				if c.FromOutput == "" {
					c.FromOutput = "main"
				}
				if c.ToInput == "" {
					c.ToInput = "main"
				}

				err = tx.QueryRowContext(ctx, connInsertQuery, c.ID, w.ID, c.FromNodeID, c.ToNodeID, c.FromOutput, c.ToInput).Scan(&c.CreatedAt, &c.UpdatedAt)
				if err != nil {
					return err
				}
			}
		}
	}

	return tx.Commit()
}

func (r *workflowRepository) Delete(ctx context.Context, id string, userID int) error {
	query := `DELETE FROM workflows WHERE id = $1 AND user_id = $2`
	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrWorkflowNotFound
	}
	return nil
}
