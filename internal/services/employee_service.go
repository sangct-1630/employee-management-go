package services

import (
	"context"
	"employee-manager-go/internal/models"
	"employee-manager-go/internal/repositories"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

type EmployeeService struct {
	repo repositories.EmployeeRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository) *EmployeeService {
	return &EmployeeService{repo: repo}
}

func (s *EmployeeService) Create(ctx context.Context, emp *models.Employee) error {
	if emp.Age <= 0 || emp.Salary <= 0 {
		return errors.New("invalid data: age and salary must be positive")
	}
	return s.repo.Create(ctx, emp)
}

func (s *EmployeeService) SearchEmployees(ctx context.Context, keyword string) ([]models.Employee, error) {
	if keyword == "" {
		return []models.Employee{}, nil
	}
	return s.repo.Search(ctx, keyword)
}

func (s *EmployeeService) GetDetail(ctx context.Context, id int) (*models.Employee, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *EmployeeService) Update(ctx context.Context, id int, updates map[string]interface{}) error {
	return s.repo.Update(ctx, id, updates)
}

func (s *EmployeeService) GetAllEmployees(ctx context.Context, limit, offset, deptID int) ([]models.Employee, int, error) {
	return s.repo.GetAll(ctx, limit, offset, deptID)
}

func (s *EmployeeService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return s.repo.Delete(ctx, id)
}

func (s *EmployeeService) ExportData(ctx context.Context) error {
	emps, _, err := s.repo.GetAll(ctx, 1000, 0, 0)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	wg.Add(2)

	go func() {
		defer wg.Done()
		data, _ := json.MarshalIndent(emps, "", "  ")
		mu.Lock()
		os.WriteFile("employees.json", data, 0644)
		mu.Unlock()
		fmt.Println("Exported to JSON successfully")
	}()

	go func() {
		defer wg.Done()
		file, _ := os.Create("employees.csv")
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		// Write Header
		writer.Write([]string{"ID", "Name", "Age", "Position", "Salary"})
		for _, e := range emps {
			row := []string{
				fmt.Sprintf("%d", e.ID),
				e.Name,
				fmt.Sprintf("%d", e.Age),
				e.Position,
				fmt.Sprintf("%.2f", e.Salary),
			}
			writer.Write(row)
		}
		fmt.Println("Exported to CSV successfully")
	}()

	wg.Wait()
	return nil
}
