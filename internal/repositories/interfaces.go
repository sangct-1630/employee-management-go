package repositories

import (
	"context"
	"employee-manager-go/internal/models"
)

type EmployeeRepository interface {
	Create(ctx context.Context, emp *models.Employee) error
	GetAll(ctx context.Context, limit, offset int, deptID int) ([]models.Employee, int, error)
	GetByID(ctx context.Context, id int) (*models.Employee, error)
	Update(ctx context.Context, id int, updates map[string]interface{}) error
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, keyword string) ([]models.Employee, error)
}

type DepartmentRepository interface {
	Create(ctx context.Context, dept *models.Department) error
	GetAll(ctx context.Context) ([]models.Department, error)
	GetEmployeesByDept(ctx context.Context, deptID int) ([]models.Employee, error)
}
