package message

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
)

type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

type ParsedMessage struct {
	Subject     string
	TextBody    string
	HTMLBody    string
	ReplyTo     string
	Attachments []Attachment
}

func Parse(raw []byte) (ParsedMessage, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return ParsedMessage{}, fmt.Errorf("read message: %w", err)
	}

	subject, err := decodeHeader(msg.Header.Get("Subject"))
	if err != nil {
		return ParsedMessage{}, fmt.Errorf("decode subject: %w", err)
	}
	replyTo, err := decodeHeader(msg.Header.Get("Reply-To"))
	if err != nil {
		return ParsedMessage{}, fmt.Errorf("decode reply-to: %w", err)
	}

	result := ParsedMessage{
		Subject: subject,
		ReplyTo: replyTo,
	}

	contentType := msg.Header.Get("Content-Type")
	if contentType == "" {
		body, err := io.ReadAll(msg.Body)
		if err != nil {
			return ParsedMessage{}, fmt.Errorf("read body: %w", err)
		}
		result.TextBody = string(body)
		return result, nil
	}

	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		body, readErr := io.ReadAll(msg.Body)
		if readErr != nil {
			return ParsedMessage{}, fmt.Errorf("parse content-type: %v; read body: %w", err, readErr)
		}
		result.TextBody = string(body)
		return result, nil
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		if err := parseMultipartInto(&result, multipart.NewReader(msg.Body, params["boundary"])); err != nil {
			return ParsedMessage{}, err
		}
		return result, nil
	}

	body, err := io.ReadAll(msg.Body)
	if err != nil {
		return ParsedMessage{}, fmt.Errorf("read body: %w", err)
	}
	assignBody(&result, mediaType, body)
	return result, nil
}

func parseMultipartInto(result *ParsedMessage, reader *multipart.Reader) error {
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read multipart part: %w", err)
		}

		contentType := part.Header.Get("Content-Type")
		mediaType, params, err := mime.ParseMediaType(contentType)
		if err != nil && contentType != "" {
			return fmt.Errorf("parse part content-type: %w", err)
		}
		if mediaType == "" {
			mediaType = "text/plain"
		}

		dispositionType, dispositionParams, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil && part.Header.Get("Content-Disposition") != "" {
			return fmt.Errorf("parse disposition: %w", err)
		}

		if strings.HasPrefix(mediaType, "multipart/") {
			if err := parseMultipartInto(result, multipart.NewReader(part, params["boundary"])); err != nil {
				return err
			}
			continue
		}

		data, err := io.ReadAll(part)
		if err != nil {
			return fmt.Errorf("read part body: %w", err)
		}

		filename, err := decodeHeader(dispositionParams["filename"])
		if err != nil {
			return fmt.Errorf("decode attachment filename: %w", err)
		}
		if dispositionType == "attachment" || filename != "" {
			result.Attachments = append(result.Attachments, Attachment{
				Filename:    filename,
				ContentType: mediaType,
				Data:        data,
			})
			continue
		}

		assignBody(result, mediaType, data)
	}
}

func assignBody(result *ParsedMessage, mediaType string, data []byte) {
	switch mediaType {
	case "text/html":
		if result.HTMLBody == "" {
			result.HTMLBody = string(data)
		}
	case "text/plain":
		if result.TextBody == "" {
			result.TextBody = string(data)
		}
	default:
		if result.TextBody == "" {
			result.TextBody = string(data)
		}
	}
}

func decodeHeader(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	decoded, err := new(mime.WordDecoder).DecodeHeader(value)
	if err != nil {
		return value, nil
	}
	return decoded, nil
}
