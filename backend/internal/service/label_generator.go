package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"findus/backend/internal/domain"
	"findus/backend/internal/repository"
)

const DefaultLabelBatchLimit = 400

type LabelPDFGenerator struct {
	QR           *QR
	MaxBatch     int64
	Reservations repository.ItemQRTokenReservationRepository
}

type LabelPDFInput struct {
	From   int64
	To     int64
	Policy domain.ItemIDPolicy
	Sheet  LabelSheetLayout
}

type LabelPDFOutput struct {
	Filename string
	PDF      []byte
}

func (g *LabelPDFGenerator) Generate(ctx context.Context, in LabelPDFInput) (LabelPDFOutput, error) {
	layout, err := computeLabelLayout(in.Sheet)
	if err != nil {
		return LabelPDFOutput{}, err
	}

	labels, err := g.Reserve(ctx, in.From, in.To, in.Policy)
	if err != nil {
		return LabelPDFOutput{}, err
	}

	tmpDir, err := os.MkdirTemp("", "findus-label-pdf-*")
	if err != nil {
		return LabelPDFOutput{}, err
	}
	defer os.RemoveAll(tmpDir)

	contents := make([]labelContent, 0, len(labels))
	for i, label := range labels {
		png, err := g.QR.PNG(label.Token)
		if err != nil {
			return LabelPDFOutput{}, err
		}
		qrPath := filepath.Join(tmpDir, fmt.Sprintf("qr-%d.png", i))
		if err := os.WriteFile(qrPath, png, 0o644); err != nil {
			return LabelPDFOutput{}, err
		}
		contents = append(contents, labelContent{QRPath: qrPath, PrimaryText: label.ItemID})
	}

	pdfBytes, err := renderLabelsPDF(contents, layout)
	if err != nil {
		return LabelPDFOutput{}, err
	}
	return LabelPDFOutput{
		Filename: fmt.Sprintf("labels-%d-%d.pdf", in.From, in.To),
		PDF:      pdfBytes,
	}, nil
}

// ReservedItemLabel is a future item ID together with the QR token reserved for it.
type ReservedItemLabel struct {
	ItemID string
	Token  string
}

// Reserve validates the range and returns the stable QR token of every item ID in it.
func (g *LabelPDFGenerator) Reserve(ctx context.Context, from, to int64, policy domain.ItemIDPolicy) ([]ReservedItemLabel, error) {
	pol := policy.Normalize()
	if pol.Kind != domain.ItemIDKindSequential {
		return nil, fmt.Errorf("%w: kind", domain.ErrValidation)
	}
	if from < 1 || to < 1 || from > to {
		return nil, fmt.Errorf("%w: invalid range", domain.ErrValidation)
	}
	limit := g.MaxBatch
	if limit < 1 {
		limit = DefaultLabelBatchLimit
	}
	// to-from cannot overflow here, unlike to-from+1.
	if to-from >= limit {
		return nil, fmt.Errorf("%w: range too large (max %d)", domain.ErrValidation, limit)
	}
	labels := make([]ReservedItemLabel, 0, to-from+1)
	for i := int64(0); i <= to-from; i++ {
		itemID := domain.FormatSequentialID(pol.Prefix, pol.Width, from+i)
		token, err := g.reserveOrLoadToken(ctx, itemID)
		if err != nil {
			return nil, err
		}
		labels = append(labels, ReservedItemLabel{ItemID: itemID, Token: token})
	}
	return labels, nil
}

func (g *LabelPDFGenerator) reserveOrLoadToken(ctx context.Context, itemID string) (string, error) {
	if g.Reservations == nil {
		return "", fmt.Errorf("%w: qr reservations", domain.ErrValidation)
	}
	token, ok, err := g.Reservations.GetTokenByItemID(ctx, itemID)
	if err != nil {
		return "", err
	}
	if ok {
		return token, nil
	}
	for attempt := 0; attempt < 12; attempt++ {
		candidate := newID()
		if err := g.Reservations.Reserve(ctx, itemID, candidate); err == nil {
			return candidate, nil
		} else if !isSQLiteUniqueViolation(err) {
			return "", err
		}
		token, ok, err = g.Reservations.GetTokenByItemID(ctx, itemID)
		if err != nil {
			return "", err
		}
		if ok {
			return token, nil
		}
	}
	return "", fmt.Errorf("%w: qr token reserve", domain.ErrValidation)
}
