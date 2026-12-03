package omada

import (
	"io"
	"mime"
	"mime/multipart"
	"testing"
)

func TestFileUploadEncodesTheFileNameAndContentAsMultipartForm(t *testing.T) {
	upload := fileUpload{FileName: "ca.pem", Content: []byte("FAKE-PEM")}

	payload, contentType, err := upload.encode()

	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	_, parameters, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatalf("content type %q: %v", contentType, err)
	}
	fields := readFormFields(t, multipart.NewReader(payload, parameters["boundary"]))
	if fields["data"] != `{"fileName":"ca.pem"}` || fields["file"] != "FAKE-PEM" {
		t.Errorf("form fields = %v, want the file name as JSON and the file content", fields)
	}
}

func readFormFields(t *testing.T, reader *multipart.Reader) map[string]string {
	t.Helper()
	fields := map[string]string{}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return fields
		}
		if err != nil {
			t.Fatalf("read form part: %v", err)
		}
		content, err := io.ReadAll(part)
		if err != nil {
			t.Fatalf("read form field %s: %v", part.FormName(), err)
		}
		fields[part.FormName()] = string(content)
	}
}
