package omada

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
)

// fileUpload is a file the controller takes as multipart form data, with its name as a JSON field next to it.
type fileUpload struct {
	FileName string
	Content  []byte
}

func (upload fileUpload) encode() (io.Reader, string, error) {
	metadata, err := json.Marshal(map[string]string{"fileName": upload.FileName})
	if err != nil {
		return nil, "", fmt.Errorf("encode upload metadata: %w", err)
	}

	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	if err := writer.WriteField("data", string(metadata)); err != nil {
		return nil, "", fmt.Errorf("write upload metadata: %w", err)
	}
	file, err := writer.CreateFormFile("file", upload.FileName)
	if err != nil {
		return nil, "", fmt.Errorf("write upload file: %w", err)
	}
	if _, err := file.Write(upload.Content); err != nil {
		return nil, "", fmt.Errorf("write upload file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("finish upload: %w", err)
	}
	return &form, writer.FormDataContentType(), nil
}
