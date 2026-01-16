package services

import (
	"context"
	"employee-manager-go/internal/models"
	"employee-manager-go/internal/repositories"
	"errors"
)

type DepartmentService struct {
	repo repositories.DepartmentRepository
}

func NewDepartmentService(repo repositories.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(ctx context.Context, dept *models.Department) error {
	if dept.Name == "" {
		return errors.New("Name is required")
	}
	return s.repo.Create(ctx, dept)
}

func (s *DepartmentService) GetAll(ctx context.Context) ([]models.Department, error) {
	return s.repo.GetAll(ctx)
}

func (s *DepartmentService) GetEmployees(ctx context.Context, deptID int) ([]models.Employee, error) {
	if deptID <= 0 {
		return nil, errors.New("Invalid Id")
	}
	return s.repo.GetEmployeesByDept(ctx, deptID)
}
