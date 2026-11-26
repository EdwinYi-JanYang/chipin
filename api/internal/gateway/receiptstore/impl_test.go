package receiptstore_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/pl3lee/chipin/api/internal/gateway/receiptstore"
	"github.com/stretchr/testify/require"
)

func TestDetectContentType(t *testing.T) {
	t.Parallel()

	png := append([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{0x00}, 32)...)
	jpeg := append([]byte{0xff, 0xd8, 0xff, 0xe0}, bytes.Repeat([]byte{0x00}, 32)...)
	webp := append([]byte{0x52, 0x49, 0x46, 0x46, 0x00, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x20}, bytes.Repeat([]byte{0x00}, 16)...)
	heic := append([]byte{0x00, 0x00, 0x00, 0x18, 0x66, 0x74, 0x79, 0x70, 0x68, 0x65, 0x69, 0x63}, bytes.Repeat([]byte{0x00}, 16)...)
	pdf := []byte{0x25, 0x50, 0x44, 0x46, 0x2d, 0x31, 0x2e, 0x37, 0x0a, 0x31, 0x20, 0x30, 0x20, 0x6f, 0x62, 0x6a}
	zipBytes := append([]byte{0x50, 0x4b, 0x03, 0x04}, bytes.Repeat([]byte{0x00}, 32)...)

	tests := []struct {
		name        string
		data        []byte
		wantType    string
		wantExt     string
		wantAllowed bool
	}{
		{name: "png", data: png, wantType: "image/png", wantExt: ".png", wantAllowed: true},
		{name: "jpeg", data: jpeg, wantType: "image/jpeg", wantExt: ".jpg", wantAllowed: true},
		{name: "webp", data: webp, wantType: "image/webp", wantExt: ".webp", wantAllowed: true},
		{name: "pdf", data: pdf, wantType: "application/pdf", wantExt: ".pdf", wantAllowed: true},
		{name: "heic", data: heic, wantType: "image/heic", wantExt: ".heic", wantAllowed: true},
		{name: "text", data: []byte("hello, this is not a receipt"), wantAllowed: false},
		{name: "empty", data: nil, wantAllowed: false},
		{name: "zip", data: zipBytes, wantAllowed: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			contentType, extension, ok := receiptstore.DetectContentType(tt.data)
			require.Equal(t, tt.wantAllowed, ok)
			require.Empty(t, cmp.Diff(tt.wantType, contentType))
			require.Empty(t, cmp.Diff(tt.wantExt, extension))
		})
	}
}

func TestSaveWritesEachUploadToItsOwnFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	store := receiptstore.NewReceiptStore(dir)
	expenseID := uuid.MustParse("0195df03-b401-7000-8000-00000000e001")
	png := append([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{0x00}, 32)...)

	saved, err := store.Save(context.Background(), receiptstore.SaveInput{ExpenseID: expenseID, Data: png})
	require.NoError(t, err)
	require.Equal(t, "image/png", saved.ContentType)
	require.True(t, strings.HasPrefix(saved.Path, expenseID.String()+"-"))
	require.True(t, strings.HasSuffix(saved.Path, ".png"))

	written, err := os.ReadFile(filepath.Join(dir, saved.Path))
	require.NoError(t, err)
	require.Equal(t, png, written)

	pdf := []byte{0x25, 0x50, 0x44, 0x46, 0x2d, 0x31, 0x2e, 0x37, 0x20, 0x72, 0x65, 0x63, 0x65, 0x69, 0x70, 0x74}
	replacement, err := store.Save(context.Background(), receiptstore.SaveInput{ExpenseID: expenseID, Data: pdf})
	require.NoError(t, err)
	require.NotEqual(t, saved.Path, replacement.Path)
	require.True(t, strings.HasSuffix(replacement.Path, ".pdf"))

	stillThere, err := os.ReadFile(filepath.Join(dir, saved.Path))
	require.NoError(t, err)
	require.Equal(t, png, stillThere)

	reader, err := store.Open(context.Background(), replacement.Path)
	require.NoError(t, err)
	defer func() { require.NoError(t, reader.Close()) }()
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, pdf, content)
}

func TestSaveRejectsUnsupportedFile(t *testing.T) {
	t.Parallel()

	store := receiptstore.NewReceiptStore(t.TempDir())
	_, err := store.Save(context.Background(), receiptstore.SaveInput{
		ExpenseID: uuid.MustParse("0195df03-b401-7000-8000-00000000e002"),
		Data:      []byte("this is plain text, not a receipt"),
	})
	require.ErrorIs(t, err, receiptstore.ErrUnsupportedContentType)

	_, err = store.Save(context.Background(), receiptstore.SaveInput{
		ExpenseID: uuid.MustParse("0195df03-b401-7000-8000-00000000e002"),
		Data:      nil,
	})
	require.ErrorIs(t, err, receiptstore.ErrEmpty)
}

func TestOpenMissingFile(t *testing.T) {
	t.Parallel()

	store := receiptstore.NewReceiptStore(t.TempDir())
	_, err := store.Open(context.Background(), "missing.png")
	require.ErrorIs(t, err, receiptstore.ErrNotFound)
}

func TestDeleteMissingFileIsNotAnError(t *testing.T) {
	t.Parallel()

	store := receiptstore.NewReceiptStore(t.TempDir())
	require.NoError(t, store.Delete(context.Background(), "missing.png"))
	require.NoError(t, store.Delete(context.Background(), ""))
}
