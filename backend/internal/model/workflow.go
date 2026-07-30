package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Workflow struct {
    ID              string       `json:"id" gorm:"type:uuid;primaryKey"`
    Name            string       `json:"name" gorm:"size:255;not null"`
    
    // Mudança deownership
    WorkspaceID     string       `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace       Workspace    `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    CreatedByUserID uint         `json:"created_by_user_id" gorm:"not null"`
    User            User         `json:"user,omitempty" gorm:"foreignKey:CreatedByUserID;constraint:OnDelete:SET NULL"`
    
    FolderID        *string      `json:"folder_id,omitempty" gorm:"type:uuid;index"`
    Folder          *Folder      `json:"folder,omitempty" gorm:"foreignKey:FolderID;constraint:OnDelete:SET NULL"`
    
    Nodes           []Node       `json:"nodes" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    Connections     []Connection `json:"connections" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    WebhookSecret   string       `json:"webhook_secret,omitempty" gorm:"type:varchar(255)"`
    
    ActiveVersion   int          `json:"active_version" gorm:"default:0"`
    DraftVersion    int          `json:"draft_version" gorm:"default:1"`
    
    CreatedAt       time.Time    `json:"created_at"`
    UpdatedAt       time.Time    `json:"updated_at"`
}

// ... (O resto do ficheiro: Node, Connection, JSON mantém-se exatamente igual)
type Node struct {
    ID           string      `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID   string      `json:"workflow_id" gorm:"type:uuid;not null"`
    Name         string      `json:"name" gorm:"size:255;not null"`
    Type         string      `json:"type" gorm:"size:50;not null"`
    PositionX    float64     `json:"position_x"`
    PositionY    float64     `json:"position_y"`
    Data         JSON        `json:"data" gorm:"type:jsonb"`
    CredentialID *string     `json:"credential_id" gorm:"type:uuid"`
    Credential   *Credential `json:"credential,omitempty" gorm:"foreignKey:CredentialID;constraint:OnDelete:SET NULL"`
    Version      int         `json:"version" gorm:"default:0"`
    CreatedAt    time.Time   `json:"created_at"`
    UpdatedAt    time.Time   `json:"updated_at"`
}

func (n *Node) UnmarshalJSON(data []byte) error {
    type Alias Node
    aux := &struct {
        Position *struct {
            X float64 `json:"x"`
            Y float64 `json:"y"`
        } `json:"position"`
        *Alias
    }{
        Alias: (*Alias)(n),
    }
    if err := json.Unmarshal(data, &aux); err != nil {
        return err
    }
    if aux.Position != nil {
        n.PositionX = aux.Position.X
        n.PositionY = aux.Position.Y
    }
    return nil
}

func (n Node) MarshalJSON() ([]byte, error) {
    type Alias Node
    return json.Marshal(&struct {
        Alias
        Position map[string]float64 `json:"position"`
    }{
        Alias: Alias(n),
        Position: map[string]float64{
            "x": n.PositionX,
            "y": n.PositionY,
        },
    })
}

type Connection struct {
    ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID string    `json:"workflow_id" gorm:"type:uuid;not null"`
    FromNodeID string    `json:"from_node_id" gorm:"type:uuid;not null"`
    ToNodeID   string    `json:"to_node_id" gorm:"type:uuid;not null"`
    FromOutput string    `json:"from_output" gorm:"default:main"`
    ToInput    string    `json:"to_input" gorm:"default:main"`
    Version    int       `json:"version" gorm:"default:0"`
    CreatedAt  time.Time `json:"created_at"`
}

type JSON map[string]any

func (j *JSON) Scan(value interface{}) error {
    if value == nil {
        *j = make(JSON)
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        strVal, isStr := value.(string)
        if !isStr {
            return fmt.Errorf("failed to scan JSON: %v", value)
        }
        bytes = []byte(strVal)
    }
    result := make(JSON)
    if err := json.Unmarshal(bytes, &result); err != nil {
        return err
    }
    *j = result
    return nil
}

func (j JSON) Value() (driver.Value, error) {
    if j == nil {
        return "{}", nil
    }
    return json.Marshal(j)
}