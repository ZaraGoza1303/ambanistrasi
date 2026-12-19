package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"

	"gorm.io/gorm"
)

type ReportRepository interface {
	RecapAdministration(ctx context.Context, filter dto.ReportFilter) ([]dto.AdministrationRecapItem, error)
	RecapSupervision(ctx context.Context, filter dto.ReportFilter) ([]dto.SupervisionRecapItem, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) RecapAdministration(ctx context.Context, filter dto.ReportFilter) ([]dto.AdministrationRecapItem, error) {
	// TODO: query rekap administrasi.
	return nil, helper.NotImplemented("report.RecapAdministration")
}

func (r *reportRepository) RecapSupervision(ctx context.Context, filter dto.ReportFilter) ([]dto.SupervisionRecapItem, error) {
	// TODO: query rekap supervisi.
	return nil, helper.NotImplemented("report.RecapSupervision")
}
