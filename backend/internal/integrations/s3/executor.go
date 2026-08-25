package s3

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// CredentialConfig holds S3 authentication details.
type CredentialConfig struct {
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	Region          string `json:"region"`
	Endpoint        string `json:"endpoint"`
	ForcePathStyle  bool   `json:"forcePathStyle"`
	UseSSL          bool   `json:"useSSL"`
}

func getS3Client(params orchestrator.ExecutorParams) (*Client, error) {
	var cfg CredentialConfig

	// 1. Direct config check (for testing or direct params)
	if keyID, _ := params.Data["accessKeyId"].(string); keyID != "" {
		cfg.AccessKeyID = keyID
		cfg.SecretAccessKey = maputil.GetString(params.Data, "secretAccessKey", "")
		cfg.Region = maputil.GetString(params.Data, "region", "us-east-1")
		cfg.Endpoint = maputil.GetString(params.Data, "endpoint", "")
		cfg.ForcePathStyle = maputil.GetBool(params.Data, "forcePathStyle", false)
		cfg.UseSSL = maputil.GetBool(params.Data, "useSSL", true)
		return NewClient(cfg.Endpoint, cfg.Region, cfg.AccessKeyID, cfg.SecretAccessKey, cfg.ForcePathStyle, cfg.UseSSL), nil
	}

	credID := maputil.GetString(params.Data, "credentialId", "")
	if credID == "" {
		return nil, fmt.Errorf("nenhuma credencial do Amazon S3 selecionada (credentialId obrigatório)")
	}

	if params.DB == nil {
		return nil, fmt.Errorf("banco de dados do sistema indisponível para carregar credencial")
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err != nil {
		return nil, fmt.Errorf("credencial do Amazon S3 não encontrada: %w", err)
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return nil, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}

	if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
		return nil, fmt.Errorf("formato de credencial S3 inválido: %w", err)
	}

	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}

	return NewClient(cfg.Endpoint, cfg.Region, cfg.AccessKeyID, cfg.SecretAccessKey, cfg.ForcePathStyle, cfg.UseSSL), nil
}

// ExecuteS3 is the main executor for S3 operations.
func ExecuteS3(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	client, err := getS3Client(params)
	if err != nil {
		return nil, err
	}

	operation := maputil.GetString(params.Data, "operation", "upload")
	bucketRaw := maputil.GetString(params.Data, "bucket", "")
	bucket, _ := template.Interpolate(bucketRaw, params.Context)
	if bucket == "" {
		return nil, fmt.Errorf("campo bucket é obrigatório")
	}

	switch operation {
	case "upload":
		return executeUpload(ctx, client, bucket, params)
	case "download":
		return executeDownload(ctx, client, bucket, params)
	case "delete":
		return executeDelete(ctx, client, bucket, params)
	case "list":
		return executeList(ctx, client, bucket, params)
	case "getPresignedUrl":
		return executePresignedURL(ctx, client, bucket, params)
	default:
		return nil, fmt.Errorf("operação desconhecida: %s", operation)
	}
}

func executeUpload(ctx context.Context, client *Client, bucket string, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para upload")
	}

	format := maputil.GetString(params.Data, "contentFormat", "text")
	mimeType := maputil.GetString(params.Data, "mimeType", "application/octet-stream")
	contentRaw := maputil.GetString(params.Data, "content", "")
	content, _ := template.Interpolate(contentRaw, params.Context)

	var payload []byte
	switch format {
	case "base64":
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
		if err != nil {
			return nil, fmt.Errorf("conteúdo Base64 inválido: %w", err)
		}
		payload = decoded
	case "json":
		payload = []byte(content)
		if mimeType == "application/octet-stream" {
			mimeType = "application/json"
		}
	default: // text
		payload = []byte(content)
		if mimeType == "application/octet-stream" {
			mimeType = "text/plain; charset=utf-8"
		}
	}

	if err := client.Upload(ctx, bucket, key, payload, mimeType); err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"success":     true,
			"bucket":      bucket,
			"key":         key,
			"size":        len(payload),
			"contentType": mimeType,
			"uploaded_at": time.Now().Format(time.RFC3339),
		},
		"bucket": bucket,
		"key":    key,
	}, nil
}

func executeDownload(ctx context.Context, client *Client, bucket string, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para download")
	}

	data, contentType, err := client.Download(ctx, bucket, key)
	if err != nil {
		return nil, err
	}

	isText := strings.HasPrefix(contentType, "text/") || strings.Contains(contentType, "json") || strings.Contains(contentType, "xml")

	var parsedJSON any
	if strings.Contains(contentType, "json") {
		_ = json.Unmarshal(data, &parsedJSON)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"key":         key,
			"bucket":      bucket,
			"contentType": contentType,
			"size":        len(data),
			"text":        string(data),
			"base64":      base64.StdEncoding.EncodeToString(data),
			"json":        parsedJSON,
			"isText":      isText,
		},
	}, nil
}

func executeDelete(ctx context.Context, client *Client, bucket string, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para delete")
	}

	if err := client.Delete(ctx, bucket, key); err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"success": true,
			"bucket":  bucket,
			"key":     key,
		},
	}, nil
}

func executeList(ctx context.Context, client *Client, bucket string, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	prefixRaw := maputil.GetString(params.Data, "prefix", "")
	prefix, _ := template.Interpolate(prefixRaw, params.Context)
	maxKeys := maputil.GetInt(params.Data, "maxKeys", 100)

	objects, err := client.ListObjects(ctx, bucket, prefix, maxKeys)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data":   objects,
		"total":  len(objects),
		"bucket": bucket,
		"prefix": prefix,
	}, nil
}

func executePresignedURL(ctx context.Context, client *Client, bucket string, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para getPresignedUrl")
	}

	method := maputil.GetString(params.Data, "method", "GET")
	expiresSeconds := maputil.GetInt(params.Data, "expiresIn", 900)

	presignedURL, err := client.GetPresignedURL(bucket, key, method, time.Duration(expiresSeconds)*time.Second)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"url":       presignedURL,
			"method":    method,
			"expiresIn": expiresSeconds,
			"bucket":    bucket,
			"key":       key,
		},
		"url": presignedURL,
	}, nil
}
