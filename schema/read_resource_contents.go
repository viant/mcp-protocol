package schema

import (
	"encoding/base64"
	"encoding/json"

	"github.com/viant/mcp-protocol/schema/internal/resourcecontent"
)

// NewReadTextResourceContents records the text variant, including empty text.
func NewReadTextResourceContents(uri, mimeType, text string) ReadResourceResultContentsElem {
	return ReadResourceResultContentsElem{
		contentSelection: resourcecontent.Text,
		Uri:              uri,
		MimeType:         &mimeType,
		Text:             text,
	}
}

// NewReadBlobResourceContents encodes raw bytes as a blob, including an empty payload.
func NewReadBlobResourceContents(uri, mimeType string, data []byte) ReadResourceResultContentsElem {
	return ReadResourceResultContentsElem{
		contentSelection: resourcecontent.Blob,
		Uri:              uri,
		MimeType:         &mimeType,
		Blob:             base64.StdEncoding.EncodeToString(data),
	}
}

// MarshalJSON encodes a single resource payload alternative.
func (r ReadResourceResultContentsElem) MarshalJSON() ([]byte, error) {
	selection, err := r.contentSelection.Resolve(r.Blob, r.Text)
	if err != nil {
		return nil, err
	}
	if selection == resourcecontent.Blob {
		return json.Marshal(BlobResourceContents{Meta: r.Meta, Uri: r.Uri, MimeType: r.MimeType, Blob: r.Blob})
	}
	return json.Marshal(TextResourceContents{Meta: r.Meta, Uri: r.Uri, MimeType: r.MimeType, Text: r.Text})
}
