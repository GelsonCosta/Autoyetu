package s3

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	NodeTypeS3 = "AMAZON_S3"
)

// S3Descriptor defines the Amazon S3 / S3-Compatible action node.
var S3Descriptor = node_definition.NodeDescriptor{
	Type:           NodeTypeS3,
	DisplayName:    "Amazon S3",
	Description:    "Upload, download, list, delete and manage files in Amazon S3, Cloudflare R2, MinIO or DigitalOcean Spaces",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/aws/default.svg",
	Category:       "action",
	Version:        1,
	RootCategoryID: "action",
	IntegrationID:  "s3",
	GroupID:        "storage",
	Tags:           []string{"aws", "s3", "storage", "minio", "r2", "bucket", "file", "upload", "download"},
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials: []node_definition.CredentialRef{
		{Name: "s3Auth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		{
			DisplayName: "Operation",
			Name:        "operation",
			Type:        "options",
			Default:     "upload",
			Required:    true,
			Options: []node_definition.OptionValue{
				{Name: "Upload File / Content", Value: "upload", Description: "Upload text, JSON or binary files to a bucket"},
				{Name: "Download File", Value: "download", Description: "Download an object content from a bucket"},
				{Name: "Delete File", Value: "delete", Description: "Delete an object from a bucket"},
				{Name: "List Objects", Value: "list", Description: "List objects and files in a bucket"},
				{Name: "Generate Presigned URL", Value: "getPresignedUrl", Description: "Generate a secure temporary direct download/upload URL"},
			},
		},
		{
			DisplayName: "Bucket Name",
			Name:        "bucket",
			Type:        "string",
			Required:    true,
			Placeholder: "my-app-uploads",
			Description: "Name of the target S3 bucket",
		},
		// --- File Key (all except list) ---
		{
			DisplayName: "Object Key / Path",
			Name:        "key",
			Type:        "string",
			Required:    true,
			Placeholder: "documents/2026/report.pdf",
			Description: "Path/key of the object inside the bucket (e.g. {{ $json.filename }})",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"upload", "download", "delete", "getPresignedUrl"}},
			},
		},
		// --- Upload Options ---
		{
			DisplayName: "Content Type / Format",
			Name:        "contentFormat",
			Type:        "options",
			Default:     "text",
			Options: []node_definition.OptionValue{
				{Name: "Text / String", Value: "text"},
				{Name: "JSON Data", Value: "json"},
				{Name: "Base64 Binary", Value: "base64"},
			},
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"upload"}},
			},
		},
		{
			DisplayName: "Content / Payload",
			Name:        "content",
			Type:        "string",
			Required:    true,
			Placeholder: "{{ $json.fileContent }}",
			Description: "Data to upload into S3",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"upload"}},
			},
		},
		{
			DisplayName: "MIME Content-Type",
			Name:        "mimeType",
			Type:        "string",
			Default:     "application/octet-stream",
			Placeholder: "image/png, application/pdf, text/plain",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"upload"}},
			},
		},
		// --- List Options ---
		{
			DisplayName: "Prefix / Folder",
			Name:        "prefix",
			Type:        "string",
			Placeholder: "uploads/invoices/",
			Description: "Filter objects by key prefix / folder path",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"list"}},
			},
		},
		{
			DisplayName: "Max Keys",
			Name:        "maxKeys",
			Type:        "number",
			Default:     100,
			Description: "Maximum number of objects to list (up to 1000)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"list"}},
			},
		},
		// --- Presigned URL Options ---
		{
			DisplayName: "HTTP Method",
			Name:        "method",
			Type:        "options",
			Default:     "GET",
			Options: []node_definition.OptionValue{
				{Name: "GET (Download)", Value: "GET"},
				{Name: "PUT (Upload)", Value: "PUT"},
			},
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"getPresignedUrl"}},
			},
		},
		{
			DisplayName: "Expires In (Seconds)",
			Name:        "expiresIn",
			Type:        "number",
			Default:     900,
			Description: "Duration the presigned URL remains valid (e.g. 900 = 15 minutes, max 604800 = 7 days)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"getPresignedUrl"}},
			},
		},
		node_definition.AIDescriptionProperty,
	},
}

// RegisterWithIcon registers the S3 node in the registry.
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	desc := S3Descriptor
	if icon != "" {
		desc.Icon = icon
	}
	r.Register(desc, ExecuteS3)
}
