package node_definition

import (
	"fmt"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NodeRegistry is the central registry that stores both NodeDescriptors (metadata)
// and Executors (runtime functions) for all registered node types.
type NodeRegistry struct {
	mu          sync.RWMutex
	descriptors map[string]NodeDescriptor
	executors   map[string]orchestrator.Executor
}

// NewNodeRegistry creates a new empty registry.
func NewNodeRegistry() *NodeRegistry {
	return &NodeRegistry{
		descriptors: make(map[string]NodeDescriptor),
		executors:   make(map[string]orchestrator.Executor),
	}
}

// Register adds a node type with its descriptor and executor.
// Panics if the type is already registered (catches bugs at startup).
func (r *NodeRegistry) Register(desc NodeDescriptor, exec orchestrator.Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.descriptors[desc.Type]; exists {
		panic(fmt.Sprintf("node type %q already registered", desc.Type))
	}
	r.descriptors[desc.Type] = desc
	if exec != nil {
		r.executors[desc.Type] = exec
	}
}

// RegisterComingSoon registers a descriptor without an executor (for "Coming Soon" nodes).
func (r *NodeRegistry) RegisterComingSoon(desc NodeDescriptor) {
	desc.ComingSoon = true
	r.mu.Lock()
	defer r.mu.Unlock()
	r.descriptors[desc.Type] = desc
}

// RegisterCustom registers or updates a custom node type dynamically.
func (r *NodeRegistry) RegisterCustom(desc NodeDescriptor, exec orchestrator.Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.descriptors[desc.Type] = desc
	if exec != nil {
		r.executors[desc.Type] = exec
	}
}

// UnregisterCustom removes a custom node type.
func (r *NodeRegistry) UnregisterCustom(nodeType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.descriptors, nodeType)
	delete(r.executors, nodeType)
}

// GetDescriptor returns the descriptor for a node type.
func (r *NodeRegistry) GetDescriptor(nodeType string) (NodeDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	desc, ok := r.descriptors[nodeType]
	return desc, ok
}

// GetExecutor returns the executor for a node type.
func (r *NodeRegistry) GetExecutor(nodeType string) (orchestrator.Executor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	exec, ok := r.executors[nodeType]
	return exec, ok
}

// AllDescriptors returns all registered descriptors (for the API endpoint).
func (r *NodeRegistry) AllDescriptors() []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]NodeDescriptor, 0, len(r.descriptors))
	for _, desc := range r.descriptors {
		result = append(result, desc)
	}
	return result
}

// AllExecutors returns all registered executors keyed by type.
func (r *NodeRegistry) AllExecutors() map[string]orchestrator.Executor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]orchestrator.Executor, len(r.executors))
	for k, v := range r.executors {
		result[k] = v
	}
	return result
}

// DescriptorsByCategory groups descriptors by category.
func (r *NodeRegistry) DescriptorsByCategory() map[string][]NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string][]NodeDescriptor)
	for _, desc := range r.descriptors {
		result[desc.Category] = append(result[desc.Category], desc)
	}
	return result
}
