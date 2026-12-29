package services

import (
	"bytes"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/textproto"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/google/uuid"
)

// ToolArgumentDecoder decodes tool arguments the JSON schema cannot type, like the HTTP API's binders.
type ToolArgumentDecoder struct{}

func NewToolArgumentDecoder() *ToolArgumentDecoder {
	return &ToolArgumentDecoder{}
}

func (d *ToolArgumentDecoder) Uuid(field string, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, errors.NewBadRequestError("invalid_arguments", field+" must be a UUID")
	}
	return id, nil
}

// File rebuilds the upload a multipart form would carry, its content type read from the bytes.
func (d *ToolArgumentDecoder) File(field string, value string) (*multipart.FileHeader, error) {
	content, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, errors.NewBadRequestError("invalid_arguments", field+" must be standard base64")
	}
	file, err := d.upload(content)
	if err != nil {
		return nil, errors.NewInternalError("file_decoding_failed", err)
	}
	return file, nil
}

// upload goes through a form because only the multipart reader can fill a FileHeader's content.
func (d *ToolArgumentDecoder) upload(content []byte) (*multipart.FileHeader, error) {
	const formField = "file"
	buffer := new(bytes.Buffer)
	writer := multipart.NewWriter(buffer)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {multipart.FileContentDisposition(formField, formField)},
		"Content-Type":        {http.DetectContentType(content)},
	})
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(content); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	// The whole body fits the limit, so nothing spills to a temporary file.
	form, err := multipart.NewReader(buffer, writer.Boundary()).ReadForm(int64(buffer.Len()))
	if err != nil {
		return nil, err
	}
	return form.File[formField][0], nil
}
