package node_definition

import (
	"fmt"
	"sort"
	"strings"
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
	if desc.Version > 0 {
		versionKey := fmt.Sprintf("%s:v%d", desc.Type, desc.Version)
		r.descriptors[versionKey] = desc
		if exec != nil {
			r.executors[versionKey] = exec
		}
	}
}

// UnregisterCustom removes a custom node type.
func (r *NodeRegistry) UnregisterCustom(nodeType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.descriptors, nodeType)
	delete(r.executors, nodeType)
	for k := range r.descriptors {
		if strings.HasPrefix(k, nodeType+":v") {
			delete(r.descriptors, k)
			delete(r.executors, k)
		}
	}
}

// GetDescriptor returns the descriptor for a node type.
func (r *NodeRegistry) GetDescriptor(nodeType string) (NodeDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	desc, ok := r.descriptors[nodeType]
	return desc, ok
}

// GetDescriptorVersion returns the descriptor for a specific node type and version.
func (r *NodeRegistry) GetDescriptorVersion(nodeType string, version int) (NodeDescriptor, bool) {
	if version <= 0 {
		return r.GetDescriptor(nodeType)
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	versionKey := fmt.Sprintf("%s:v%d", nodeType, version)
	if desc, ok := r.descriptors[versionKey]; ok {
		return desc, ok
	}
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
func isDescriptorAllowedForWorkspace(desc NodeDescriptor, targetWorkspaceID string) bool {
	if !desc.IsCustom && !strings.HasPrefix(desc.Type, "CUSTOM_") {
		return true
	}
	if targetWorkspaceID == "" {
		return true
	}
	return desc.WorkspaceID == targetWorkspaceID
}

// AllDescriptors returns all registered descriptors (for the API endpoint).
func (r *NodeRegistry) AllDescriptors() []NodeDescriptor {
	return r.AllDescriptorsForWorkspace("")
}

// AllDescriptorsForWorkspace returns descriptors accessible in a specific workspace.
func (r *NodeRegistry) AllDescriptorsForWorkspace(workspaceID string) []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]NodeDescriptor, 0, len(r.descriptors))
	for key, desc := range r.descriptors {
		if !strings.Contains(key, ":v") && isDescriptorAllowedForWorkspace(desc, workspaceID) {
			result = append(result, desc)
		}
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

// DescriptorsByCategory groups descriptors by category (legacy/compat).
func (r *NodeRegistry) DescriptorsByCategory() map[string][]NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string][]NodeDescriptor)
	for key, desc := range r.descriptors {
		if !strings.Contains(key, ":v") {
			result[desc.Category] = append(result[desc.Category], desc)
		}
	}
	return result
}

func formatTitleCase(s string) string {
	if s == "" {
		return ""
	}
	words := strings.Split(s, "_")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

// GetHierarchyTree constrói a árvore completa de 4 níveis para o frontend (sem filtro de workspace).
func (r *NodeRegistry) GetHierarchyTree() HierarchyTree {
	return r.GetHierarchyTreeForWorkspace("")
}

// GetHierarchyTreeForWorkspace constrói a árvore completa filtrando os custom nodes pelo workspaceID.
func (r *NodeRegistry) GetHierarchyTreeForWorkspace(workspaceID string) HierarchyTree {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Mapa: rootCatID -> integID -> groupID -> []nodes
	tree := make(map[string]map[string]map[string][]NodeDescriptor)

	for key, desc := range r.descriptors {
		if strings.Contains(key, ":v") {
			continue
		}
		if !isDescriptorAllowedForWorkspace(desc, workspaceID) {
			continue
		}

		rootID := desc.RootCategoryID
		if desc.IsCustom {
			if rootID == "" || rootID == "action" {
				rootID = "custom"
			}
		}
		if rootID == "" {
			rootID = "action" // fallback
		}
		integID := desc.IntegrationID
		if integID == "" {
			integID = rootID + "_default"
		}
		groupID := desc.GroupID
		if groupID == "" {
			groupID = integID + "_default"
		}

		if tree[rootID] == nil {
			tree[rootID] = make(map[string]map[string][]NodeDescriptor)
		}
		if tree[rootID][integID] == nil {
			tree[rootID][integID] = make(map[string][]NodeDescriptor)
		}
		// Check for duplicate type within this group before appending
		alreadyAdded := false
		for _, existing := range tree[rootID][integID][groupID] {
			if existing.Type == desc.Type {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			tree[rootID][integID][groupID] = append(tree[rootID][integID][groupID], desc)
		}
	}

	allRootIDs := make(map[string]bool)
	for id := range RootCategoriesCatalog {
		allRootIDs[id] = true
	}
	for id := range tree {
		allRootIDs[id] = true
	}

	var rootCats []RootCategoryWithIntegrations

	for rootID := range allRootIDs {
		rootCat, ok := RootCategoriesCatalog[rootID]
		if !ok {
			rootCat = RootCategory{ID: rootID, DisplayName: formatTitleCase(rootID), Order: 999}
		}

		integrations := tree[rootID]
		var integrationsList []IntegrationWithGroups
		for integID, groups := range integrations {
			integ, ok := IntegrationsCatalog[integID]
			if !ok {
				displayName := formatTitleCase(integID)
				if strings.HasPrefix(integID, "custom_") {
					cleanID := strings.TrimPrefix(integID, "custom_")
					if cleanID != "" {
						displayName = formatTitleCase(cleanID)
					}
				}
				integ = Integration{ID: integID, RootCategoryID: rootID, DisplayName: displayName, Order: 999}
			}

			// If integration icon is empty, inherit from the first node descriptor inside
			if integ.Icon == "" {
				for _, gNodes := range groups {
					for _, n := range gNodes {
						if n.Icon != "" {
							integ.Icon = n.Icon
							break
						}
					}
					if integ.Icon != "" {
						break
					}
				}
			}

			// If all nodes in this integration are coming soon, mark integration as coming soon
			hasNodes := false
			allComing := true
			for _, gNodes := range groups {
				for _, n := range gNodes {
					hasNodes = true
					if !n.ComingSoon {
						allComing = false
					}
				}
			}
			if hasNodes && allComing {
				integ.IsComingSoon = true
			}

			var groupsList []GroupWithNodes
			for groupID, nodes := range groups {
				group, ok := ActionGroupsCatalog[groupID]
				if !ok {
					cleanGroupID := groupID
					if strings.HasPrefix(cleanGroupID, integID+"_") {
						cleanGroupID = strings.TrimPrefix(cleanGroupID, integID+"_")
					} else if strings.HasPrefix(cleanGroupID, "custom_") {
						cleanGroupID = strings.TrimPrefix(cleanGroupID, "custom_")
					}
					group = ActionGroup{ID: groupID, IntegrationID: integID, DisplayName: formatTitleCase(cleanGroupID), Order: 999}
				}
				groupsList = append(groupsList, GroupWithNodes{
					ActionGroup: group,
					Nodes:       nodes,
				})
			}
			sort.Slice(groupsList, func(i, j int) bool { return groupsList[i].Order < groupsList[j].Order })

			integrationsList = append(integrationsList, IntegrationWithGroups{
				Integration: integ,
				Groups:      groupsList,
			})
		}
		sort.Slice(integrationsList, func(i, j int) bool { return integrationsList[i].Order < integrationsList[j].Order })

		rootCats = append(rootCats, RootCategoryWithIntegrations{
			RootCategory: rootCat,
			Integrations: integrationsList,
		})
	}

	sort.Slice(rootCats, func(i, j int) bool { return rootCats[i].Order < rootCats[j].Order })

	return HierarchyTree{RootCategories: rootCats}
}

// SearchNodes permite buscar nodes por texto (para o autocomplete do frontend).
func (r *NodeRegistry) SearchNodes(query string) []NodeDescriptor {
	return r.SearchNodesForWorkspace(query, "")
}

// SearchNodesForWorkspace permite buscar nodes filtrados por workspace.
func (r *NodeRegistry) SearchNodesForWorkspace(query string, workspaceID string) []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return r.AllDescriptorsForWorkspace(workspaceID)
	}

	var results []NodeDescriptor
	for key, desc := range r.descriptors {
		if strings.Contains(key, ":v") {
			continue
		}
		if !isDescriptorAllowedForWorkspace(desc, workspaceID) {
			continue
		}
		haystack := strings.ToLower(
			desc.DisplayName + " " +
				desc.Description + " " +
				desc.Type + " " +
				desc.IntegrationID + " " +
				desc.GroupID + " " +
				strings.Join(desc.Tags, " "),
		)
		if strings.Contains(haystack, query) {
			results = append(results, desc)
		}
	}
	return results
}
