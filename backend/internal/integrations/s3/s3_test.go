package s3

import (
	"strings"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestS3Registration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	RegisterWithIcon(registry, "test-s3-icon")

	desc, ok := registry.GetDescriptor(NodeTypeS3)
	if !ok {
		t.Fatalf("esperava que o nó AMAZON_S3 estivesse registrado")
	}

	if desc.Type != NodeTypeS3 {
		t.Errorf("tipo esperado %s, obteve %s", NodeTypeS3, desc.Type)
	}

	if desc.Icon != "test-s3-icon" {
		t.Errorf("ícone esperado test-s3-icon, obteve %s", desc.Icon)
	}

	hasBucketProp := false
	for _, prop := range desc.Properties {
		if prop.Name == "bucket" {
			hasBucketProp = true
		}
	}

	if !hasBucketProp {
		t.Errorf("esperava encontrar propriedade 'bucket'")
	}
}

func TestS3PresignedURL(t *testing.T) {
	client := NewClient("s3.us-east-1.amazonaws.com", "us-east-1", "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", false, true)

	url, err := client.GetPresignedURL("mybucket", "test.txt", "GET", 15*time.Minute)
	if err != nil {
		t.Fatalf("falha ao gerar URL pré-assinada: %v", err)
	}

	if !strings.HasPrefix(url, "https://mybucket.s3.us-east-1.amazonaws.com/test.txt?") {
		t.Errorf("URL pré-assinada inesperada: %s", url)
	}

	if !strings.Contains(url, "X-Amz-Algorithm=AWS4-HMAC-SHA256") {
		t.Errorf("URL pré-assinada não contém algoritmo de assinatura: %s", url)
	}

	if !strings.Contains(url, "X-Amz-Signature=") {
		t.Errorf("URL pré-assinada não contém assinatura: %s", url)
	}
}
