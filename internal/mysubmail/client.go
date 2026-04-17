package mysubmail

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	appconfig "smtpRouterToMysubmail/internal/config"
	"smtpRouterToMysubmail/internal/message"
)

type Config struct {
	APIBase         string
	AppID           string
	AppKey          string
	UseMD5Signature bool
	From            string
	FromName        string
}

type SendRequest struct {
	EnvelopeFrom string
	Recipients   []string
	Message      message.ParsedMessage
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

type apiResponse struct {
	Status string          `json:"status"`
	Msg    string          `json:"msg"`
	Code   json.RawMessage `json:"code"`
}

func New(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func ConfigFromApp(cfg appconfig.Config) Config {
	return Config{
		APIBase:         cfg.MySubMail.APIBase,
		AppID:           cfg.MySubMail.AppID,
		AppKey:          cfg.MySubMail.AppKey,
		UseMD5Signature: cfg.MySubMail.UseMD5Signature,
		From:            cfg.MySubMail.From,
		FromName:        cfg.MySubMail.FromName,
	}
}

func (c *Client) Send(ctx context.Context, req SendRequest) error {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	fields := map[string]string{
		"appid":     c.cfg.AppID,
		"signature": c.signature(req),
		"from":      c.cfg.From,
		"from_name": c.cfg.FromName,
		"subject":   req.Message.Subject,
		"to":        strings.Join(req.Recipients, ","),
	}

	if req.Message.TextBody != "" {
		fields["text"] = req.Message.TextBody
	}
	if req.Message.HTMLBody != "" {
		fields["html"] = req.Message.HTMLBody
	}
	if req.Message.ReplyTo != "" {
		fields["reply"] = req.Message.ReplyTo
	}
	if req.EnvelopeFrom != "" {
		fields["envelope_from"] = req.EnvelopeFrom
	}

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return fmt.Errorf("write field %s: %w", key, err)
		}
	}

	for _, attachment := range req.Message.Attachments {
		part, err := writer.CreateFormFile("attachments", attachment.Filename)
		if err != nil {
			return fmt.Errorf("create attachment %s: %w", attachment.Filename, err)
		}
		if _, err := part.Write(attachment.Data); err != nil {
			return fmt.Errorf("write attachment %s: %w", attachment.Filename, err)
		}
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close multipart writer: %w", err)
	}

	endpoint := strings.TrimRight(c.cfg.APIBase, "/") + path.Clean("/mail/send.json")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("mysubmail http %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var result apiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	if result.Status != "" && !strings.EqualFold(result.Status, "success") {
		return fmt.Errorf("mysubmail status %s: %s", result.Status, result.Msg)
	}
	return nil
}

func (c *Client) signature(req SendRequest) string {
	if !c.cfg.UseMD5Signature {
		return c.cfg.AppKey
	}

	signFields := map[string]string{
		"appid":     c.cfg.AppID,
		"from":      c.cfg.From,
		"from_name": c.cfg.FromName,
		"subject":   req.Message.Subject,
		"to":        strings.Join(req.Recipients, ","),
	}
	if req.Message.TextBody != "" {
		signFields["text"] = req.Message.TextBody
	}
	if req.Message.HTMLBody != "" {
		signFields["html"] = req.Message.HTMLBody
	}
	if req.Message.ReplyTo != "" {
		signFields["reply"] = req.Message.ReplyTo
	}

	keys := make([]string, 0, len(signFields))
	for key := range signFields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+signFields[key])
	}
	sum := md5.Sum([]byte(c.cfg.AppID + c.cfg.AppKey + strings.Join(parts, "&") + c.cfg.AppID + c.cfg.AppKey))
	return hex.EncodeToString(sum[:])
}
