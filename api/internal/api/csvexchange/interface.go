package csvexchange

import (
	"context"

	csvexchangeservice "github.com/pl3lee/chipin/api/internal/service/csvexchange"
)

// Service is the API layer's view of the CSV import and export service.
type Service interface {
	Export(ctx context.Context, input csvexchangeservice.ExportInput) (csvexchangeservice.ExportOutput, error)
	PreviewImport(ctx context.Context, input csvexchangeservice.PreviewImportInput) (csvexchangeservice.ImportPreview, error)
	Import(ctx context.Context, input csvexchangeservice.ImportInput) (csvexchangeservice.ImportOutput, error)
}
