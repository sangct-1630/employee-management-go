package repositories

import (
	"context"
	"database/sql"
	"employee-manager-go/internal/models"
)

type mysqlDepartmentRepo struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) DepartmentRepository {
	return &mysqlDepartmentRepo{db: db}
}

func (r *mysqlDepartmentRepo) Create(ctx context.Context, dept *models.Department) error {
	query := `INSERT INTO departments (name) VALUES (?)`
	res, err := r.db.ExecContext(ctx, query, dept.Name)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	dept.ID = int(id)
	return nil
}

func (r *mysqlDepartmentRepo) GetAll(ctx context.Context) ([]models.Department, error) {
	query := `SELECT id, name FROM departments`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depts []models.Department
	for rows.Next() {
		var d models.Department
		rows.Scan(&d.ID, &d.Name)
		depts = append(depts, d)
	}
	return depts, nil
}

func (r *mysqlDepartmentRepo) GetEmployeesByDept(ctx context.Context, deptID int) ([]models.Employee, error) {
	query := `
		SELECT e.id, e.name, e.age, e.position, e.department_id, e.salary 
		FROM employees e
		INNER JOIN departments d ON e.department_id = d.id
		WHERE d.id = ?`

	rows, err := r.db.QueryContext(ctx, query, deptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary)
		employees = append(employees, e)
	}
	return employees, nil
}
