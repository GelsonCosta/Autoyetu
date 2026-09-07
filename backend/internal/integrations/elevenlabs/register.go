package elevenlabs

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// Register registers the native ElevenLabs Action node into the central NodeRegistry
func Register(r *node_definition.NodeRegistry, icon string) {
	descriptor := GetElevenLabsDescriptor(icon)
	r.Register(descriptor, ExecuteElevenLabs)
}
