package redis

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	NodeTypeRedis = "REDIS"
)

// RedisDescriptor defines the Redis action node.
var RedisDescriptor = node_definition.NodeDescriptor{
	Type:           NodeTypeRedis,
	DisplayName:    "Redis",
	Description:    "Get, set, delete, increment keys, manage hashes and publish Pub/Sub messages in Redis",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/redis/default.svg",
	Category:       "action",
	Version:        1,
	RootCategoryID: "action",
	IntegrationID:  "redis",
	GroupID:        "database",
	Tags:           []string{"redis", "cache", "key-value", "database", "pubsub", "in-memory"},
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials: []node_definition.CredentialRef{
		{Name: "redisAuth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		{
			DisplayName: "Operation",
			Name:        "operation",
			Type:        "options",
			Default:     "get",
			Required:    true,
			Options: []node_definition.OptionValue{
				{Name: "Get Key", Value: "get", Description: "Get the value of a key"},
				{Name: "Set Key", Value: "set", Description: "Set string or JSON value with optional TTL"},
				{Name: "Delete Key", Value: "del", Description: "Delete one or more keys"},
				{Name: "Increment Key", Value: "incr", Description: "Increment integer value of a key"},
				{Name: "Set Key TTL / Expiry", Value: "expire", Description: "Set a timeout on a key in seconds"},
				{Name: "Publish to Channel", Value: "publish", Description: "Post a message to a Redis Pub/Sub channel"},
				{Name: "Hash Get All (HGETALL)", Value: "hgetall", Description: "Get all fields and values in a hash"},
				{Name: "Hash Set (HSET)", Value: "hset", Description: "Set fields and values in a hash"},
				{Name: "Find Keys", Value: "keys", Description: "Find all keys matching a pattern (e.g. user:*)"},
			},
		},
		// --- Key (common) ---
		{
			DisplayName: "Key",
			Name:        "key",
			Type:        "string",
			Required:    true,
			Placeholder: "user:{{ $json.id }}:session",
			Description: "The Redis key name",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"get", "set", "del", "incr", "expire", "hgetall", "hset"}},
			},
		},
		// --- Value (set) ---
		{
			DisplayName: "Value",
			Name:        "value",
			Type:        "string",
			Required:    true,
			Placeholder: "{{ $json.token }} or {\"status\": \"active\"}",
			Description: "Value to store (strings, numbers, or JSON objects)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"set"}},
			},
		},
		// --- TTL / Expiration (set, expire) ---
		{
			DisplayName: "TTL (Seconds)",
			Name:        "ttl",
			Type:        "number",
			Default:     0,
			Placeholder: "3600",
			Description: "Expiration time in seconds (0 = no expiration)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"set", "expire"}},
			},
		},
		// --- Increment amount (incr) ---
		{
			DisplayName: "Increment By",
			Name:        "incrementBy",
			Type:        "number",
			Default:     1,
			Description: "Amount to increment by (positive or negative integer)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"incr"}},
			},
		},
		// --- Channel & Message (publish) ---
		{
			DisplayName: "Channel",
			Name:        "channel",
			Type:        "string",
			Required:    true,
			Placeholder: "events:notifications",
			Description: "Pub/Sub channel name",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"publish"}},
			},
		},
		{
			DisplayName: "Message",
			Name:        "message",
			Type:        "string",
			Required:    true,
			Placeholder: "{\"event\": \"user_registered\", \"userId\": \"{{ $json.id }}\"}",
			Description: "Message payload to publish",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"publish"}},
			},
		},
		// --- Hash fields (hset) ---
		{
			DisplayName: "Hash Fields (JSON)",
			Name:        "hashFields",
			Type:        "json",
			Required:    true,
			Placeholder: "{\n  \"name\": \"{{ $json.name }}\",\n  \"role\": \"admin\"\n}",
			Description: "Key-value pairs to set in the hash",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"hset"}},
			},
		},
		// --- Keys Pattern (keys) ---
		{
			DisplayName: "Pattern",
			Name:        "pattern",
			Type:        "string",
			Default:     "*",
			Placeholder: "user:* or session:*",
			Description: "Glob-style pattern to search for keys",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"keys"}},
			},
		},
		node_definition.AIDescriptionProperty,
	},
}

// RegisterWithIcon registers the Redis node in the registry.
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	desc := RedisDescriptor
	if icon != "" {
		desc.Icon = icon
	}
	r.Register(desc, ExecuteRedis)
}
