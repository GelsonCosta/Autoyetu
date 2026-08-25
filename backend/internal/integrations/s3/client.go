package s3

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

// Client handles S3-compatible API operations using AWS Signature v4.
type Client struct {
	Endpoint        string `json:"endpoint"`
	Region          string `json:"region"`
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	ForcePathStyle  bool   `json:"forcePathStyle"`
	UseSSL          bool   `json:"useSSL"`
	httpClient      *http.Client
}

// NewClient creates a new S3 client.
func NewClient(endpoint, region, accessKeyID, secretAccessKey string, forcePathStyle, useSSL bool) *Client {
	if region == "" {
		region = "us-east-1"
	}
	if endpoint == "" {
		endpoint = fmt.Sprintf("s3.%s.amazonaws.com", region)
	}
	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")
	endpoint = strings.TrimRight(endpoint, "/")

	return &Client{
		Endpoint:        endpoint,
		Region:          region,
		AccessKeyID:     accessKeyID,
		SecretAccessKey: secretAccessKey,
		ForcePathStyle:  forcePathStyle,
		UseSSL:          useSSL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (c *Client) getHostAndPath(bucket, key string) (string, string) {
	key = strings.TrimPrefix(key, "/")

	if c.ForcePathStyle || strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1") {
		if bucket != "" {
			return c.Endpoint, "/" + path.Join(bucket, key)
		}
		return c.Endpoint, "/" + key
	}

	// Virtual-hosted style
	if bucket != "" {
		return fmt.Sprintf("%s.%s", bucket, c.Endpoint), "/" + key
	}
	return c.Endpoint, "/" + key
}

// Upload uploads content to an S3 object.
func (c *Client) Upload(ctx context.Context, bucket, key string, data []byte, contentType string) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	host, reqPath := c.getHostAndPath(bucket, key)
	scheme := "https"
	if !c.UseSSL && (strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1")) {
		scheme = "http"
	}
	reqURL := fmt.Sprintf("%s://%s%s", scheme, host, reqPath)

	req, err := http.NewRequestWithContext(ctx, "PUT", reqURL, bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", contentType)
	c.signV4(req, data)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro na requisição S3: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("falha ao enviar objeto para S3 (HTTP %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// Download retrieves an object from S3.
func (c *Client) Download(ctx context.Context, bucket, key string) ([]byte, string, error) {
	host, reqPath := c.getHostAndPath(bucket, key)
	scheme := "https"
	if !c.UseSSL && (strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1")) {
		scheme = "http"
	}
	reqURL := fmt.Sprintf("%s://%s%s", scheme, host, reqPath)

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, "", err
	}

	c.signV4(req, nil)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("erro na requisição S3: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("falha ao baixar objeto do S3 (HTTP %d): %s", resp.StatusCode, string(body))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	contentType := resp.Header.Get("Content-Type")
	return data, contentType, nil
}

// Delete removes an object from S3.
func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	host, reqPath := c.getHostAndPath(bucket, key)
	scheme := "https"
	if !c.UseSSL && (strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1")) {
		scheme = "http"
	}
	reqURL := fmt.Sprintf("%s://%s%s", scheme, host, reqPath)

	req, err := http.NewRequestWithContext(ctx, "DELETE", reqURL, nil)
	if err != nil {
		return err
	}

	c.signV4(req, nil)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro na requisição S3: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("falha ao excluir objeto do S3 (HTTP %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// ObjectInfo holds metadata about an S3 object.
type ObjectInfo struct {
	Key          string    `json:"key" xml:"Key"`
	LastModified time.Time `json:"lastModified" xml:"LastModified"`
	ETag         string    `json:"eTag" xml:"ETag"`
	Size         int64     `json:"size" xml:"Size"`
	StorageClass string    `json:"storageClass" xml:"StorageClass"`
}

type listBucketResult struct {
	XMLName        xml.Name     `xml:"ListBucketResult"`
	Name           string       `xml:"Name"`
	Prefix         string       `xml:"Prefix"`
	MaxKeys        int          `xml:"MaxKeys"`
	IsTruncated    bool         `xml:"IsTruncated"`
	Contents       []ObjectInfo `xml:"Contents"`
	CommonPrefixes []struct {
		Prefix string `xml:"Prefix"`
	} `xml:"CommonPrefixes"`
}

// ListObjects lists objects in a bucket.
func (c *Client) ListObjects(ctx context.Context, bucket, prefix string, maxKeys int) ([]ObjectInfo, error) {
	host, reqPath := c.getHostAndPath(bucket, "")
	scheme := "https"
	if !c.UseSSL && (strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1")) {
		scheme = "http"
	}

	q := url.Values{}
	if prefix != "" {
		q.Set("prefix", prefix)
	}
	if maxKeys > 0 {
		q.Set("max-keys", fmt.Sprintf("%d", maxKeys))
	} else {
		q.Set("max-keys", "1000")
	}

	reqURL := fmt.Sprintf("%s://%s%s?%s", scheme, host, reqPath, q.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	c.signV4(req, nil)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro na requisição S3: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("falha ao listar objetos do S3 (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result listBucketResult
	if err := xml.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta XML do S3: %w", err)
	}

	if result.Contents == nil {
		result.Contents = []ObjectInfo{}
	}

	return result.Contents, nil
}

// GetPresignedURL creates a presigned URL valid for the specified duration.
func (c *Client) GetPresignedURL(bucket, key, method string, expiresIn time.Duration) (string, error) {
	if expiresIn <= 0 {
		expiresIn = 15 * time.Minute
	}
	if expiresIn > 7*24*time.Hour {
		expiresIn = 7 * 24 * time.Hour
	}

	now := time.Now().UTC()
	dateStamp := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")

	host, reqPath := c.getHostAndPath(bucket, key)
	scheme := "https"
	if !c.UseSSL && (strings.Contains(c.Endpoint, "localhost") || strings.Contains(c.Endpoint, "127.0.0.1")) {
		scheme = "http"
	}

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, c.Region)

	q := url.Values{}
	q.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	q.Set("X-Amz-Credential", fmt.Sprintf("%s/%s", c.AccessKeyID, credentialScope))
	q.Set("X-Amz-Date", amzDate)
	q.Set("X-Amz-Expires", fmt.Sprintf("%d", int(expiresIn.Seconds())))
	q.Set("X-Amz-SignedHeaders", "host")

	canonicalQueryString := canonicalizeQueryString(q)
	canonicalHeaders := fmt.Sprintf("host:%s\n", host)
	canonicalRequest := strings.Join([]string{
		method,
		reqPath,
		canonicalQueryString,
		canonicalHeaders,
		"host",
		"UNSIGNED-PAYLOAD",
	}, "\n")

	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := getSignatureKey(c.SecretAccessKey, dateStamp, c.Region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	q.Set("X-Amz-Signature", signature)

	return fmt.Sprintf("%s://%s%s?%s", scheme, host, reqPath, q.Encode()), nil
}

// signV4 signs an HTTP request with AWS Signature v4 headers.
func (c *Client) signV4(req *http.Request, payload []byte) {
	now := time.Now().UTC()
	dateStamp := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")

	req.Header.Set("x-amz-date", amzDate)
	payloadHash := sha256Hex(payload)
	req.Header.Set("x-amz-content-sha256", payloadHash)

	signedHeaders := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	if ct := req.Header.Get("Content-Type"); ct != "" {
		signedHeaders = append(signedHeaders, "content-type")
	}
	sort.Strings(signedHeaders)

	var canonicalHeaders strings.Builder
	for _, h := range signedHeaders {
		if h == "host" {
			canonicalHeaders.WriteString(fmt.Sprintf("host:%s\n", req.Host))
		} else {
			canonicalHeaders.WriteString(fmt.Sprintf("%s:%s\n", h, strings.TrimSpace(req.Header.Get(h))))
		}
	}

	canonicalQueryString := canonicalizeQueryString(req.URL.Query())

	canonicalRequest := strings.Join([]string{
		req.Method,
		req.URL.Path,
		canonicalQueryString,
		canonicalHeaders.String(),
		strings.Join(signedHeaders, ";"),
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, c.Region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := getSignatureKey(c.SecretAccessKey, dateStamp, c.Region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	authHeader := fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.AccessKeyID,
		credentialScope,
		strings.Join(signedHeaders, ";"),
		signature,
	)

	req.Header.Set("Authorization", authHeader)
}

func canonicalizeQueryString(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var pairs []string
	for _, k := range keys {
		values := q[k]
		sort.Strings(values)
		for _, v := range values {
			pairs = append(pairs, fmt.Sprintf("%s=%s", url.QueryEscape(k), url.QueryEscape(v)))
		}
	}
	return strings.Join(pairs, "&")
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func getSignatureKey(key, dateStamp, regionName, serviceName string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+key), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(regionName))
	kService := hmacSHA256(kRegion, []byte(serviceName))
	kSigning := hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}
