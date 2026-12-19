package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"
)

type ReportService interface {
	RecapAdministration(ctx context.Context, filter dto.ReportFilter) ([]dto.AdministrationRecapItem, error)
	RecapSupervision(ctx context.Context, filter dto.ReportFilter) ([]dto.SupervisionRecapItem, error)
	ExportAdministrationExcel(ctx context.Context, filter dto.ReportFilter) ([]byte, error)
	ExportSupervisionExcel(ctx context.Context, filter dto.ReportFilter) ([]byte, error)
	ExportSupervisionPDF(ctx context.Context, filter dto.ReportFilter) ([]byte, error)
}

type reportService struct {
	repo repositories.ReportRepository
}

func NewReportService(repo repositories.ReportRepository) ReportService {
	return &reportService{repo: repo}
}

func (s *reportService) RecapAdministration(ctx context.Context, filter dto.ReportFilter) ([]dto.AdministrationRecapItem, error) {
	return nil, helper.NotImplemented("report.RecapAdministration")
}

func (s *reportService) RecapSupervision(ctx context.Context, filter dto.ReportFilter) ([]dto.SupervisionRecapItem, error) {
	return nil, helper.NotImplemented("report.RecapSupervision")
}

func (s *reportService) ExportAdministrationExcel(ctx context.Context, filter dto.ReportFilter) ([]byte, error) {
	// TODO: export Excel dengan excelize.
	return nil, helper.NotImplemented("report.ExportAdministrationExcel")
}

func (s *reportService) ExportSupervisionExcel(ctx context.Context, filter dto.ReportFilter) ([]byte, error) {
	// TODO: export Excel dengan excelize.
	return nil, helper.NotImplemented("report.ExportSupervisionExcel")
}

func (s *reportService) ExportSupervisionPDF(ctx context.Context, filter dto.ReportFilter) ([]byte, error) {
	// TODO: pilih library PDF dulu.
	return nil, helper.NotImplemented("report.ExportSupervisionPDF")
}
