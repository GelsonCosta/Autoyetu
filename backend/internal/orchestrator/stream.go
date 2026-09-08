package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
)

type StreamChunkType string

const (
	ChunkTypeToken      StreamChunkType = "token"
	ChunkTypeThought    StreamChunkType = "thought"
	ChunkTypeToolCall   StreamChunkType = "tool_call"
	ChunkTypeToolResult StreamChunkType = "tool_result"
	ChunkTypeStatus     StreamChunkType = "status"
	ChunkTypeError      StreamChunkType = "error"
	ChunkTypeDone       StreamChunkType = "done"
)

type StreamChunk struct {
	ID          string          `json:"id,omitempty"`
	Index       int64           `json:"index,omitempty"`
	Type        StreamChunkType `json:"type"`
	NodeID      string          `json:"nodeId,omitempty"`
	NodeName    string          `json:"nodeName,omitempty"`
	Content     string          `json:"content,omitempty"`
	Data        any             `json:"data,omitempty"`
	Timestamp   int64           `json:"timestamp"`
	ExecutionID string          `json:"executionId,omitempty"`
}

// StreamEmitter is the unified interface used by nodes (LLMs, AI Agents, Chat, etc.)
// to stream tokens, thoughts, tool calls, and intermediate states in real time.
type StreamEmitter interface {
	Emit(chunk StreamChunk) error
	EmitToken(nodeID, nodeName, token string) error
	EmitThought(nodeID, nodeName, thought string) error
	EmitToolCall(nodeID, nodeName, toolName string, args any) error
	EmitToolResult(nodeID, nodeName, toolName string, result any) error
	EmitDone(nodeID, nodeName string, metadata any) error
}

// RedisStreamEmitter publishes streaming chunks to Redis PubSub and internal WebSockets.
type RedisStreamEmitter struct {
	ExecutionID string
	UserID      uint
	SSEHub      *realtime.Hub
	seq         int64
	mu          sync.Mutex
}

func NewRedisStreamEmitter(executionID string, userID uint, sseHub *realtime.Hub) *RedisStreamEmitter {
	return &RedisStreamEmitter{
		ExecutionID: executionID,
		UserID:      userID,
		SSEHub:      sseHub,
	}
}

func (e *RedisStreamEmitter) Emit(chunk StreamChunk) error {
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	if chunk.ExecutionID == "" {
		chunk.ExecutionID = e.ExecutionID
	}
	if chunk.ID == "" {
		e.mu.Lock()
		e.seq++
		seq := e.seq
		e.mu.Unlock()
		chunk.Index = seq
		chunk.ID = fmt.Sprintf("%s_%s_%d", e.ExecutionID, chunk.NodeID, seq)
	}

	payload, err := json.Marshal(chunk)
	if err != nil {
		return fmt.Errorf("failed to marshal stream chunk: %w", err)
	}

	// 1. Publish to Redis PubSub channel for HTTP SSE endpoints
	if redis.Client != nil && e.ExecutionID != "" {
		channel := fmt.Sprintf("execution:stream:%s", e.ExecutionID)
		_ = redis.Client.Publish(context.Background(), channel, payload).Err()
	}

	// 2. Broadcast to Autoyetu Canvas / Live UI via WebSockets
	if e.SSEHub != nil && e.UserID > 0 {
		e.SSEHub.BroadcastToUser(e.UserID, realtime.Event{
			Type:        "stream_chunk",
			ExecutionID: e.ExecutionID,
			NodeID:      chunk.NodeID,
			Output:      chunk,
		})
	}

	return nil
}

func (e *RedisStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (e *RedisStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (e *RedisStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (e *RedisStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (e *RedisStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}

// MemoryStreamEmitter collects streaming chunks in memory (for unit tests).
type MemoryStreamEmitter struct {
	Chunks []StreamChunk
	mu     sync.Mutex
}

func NewMemoryStreamEmitter() *MemoryStreamEmitter {
	return &MemoryStreamEmitter{
		Chunks: make([]StreamChunk, 0),
	}
}

func (m *MemoryStreamEmitter) Emit(chunk StreamChunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	if chunk.ID == "" {
		idx := int64(len(m.Chunks) + 1)
		chunk.Index = idx
		chunk.ID = fmt.Sprintf("%s_%s_%d", chunk.ExecutionID, chunk.NodeID, idx)
	}
	m.Chunks = append(m.Chunks, chunk)
	return nil
}

func (m *MemoryStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (m *MemoryStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (m *MemoryStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (m *MemoryStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (m *MemoryStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}
