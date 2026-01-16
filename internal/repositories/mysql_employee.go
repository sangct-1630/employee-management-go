package repositories

import (
	"context"
	"database/sql"
	"employee-manager-go/internal/models"
	"fmt"
	"strings"
)

type mysqlEmployeeRepo struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &mysqlEmployeeRepo{db: db}
}

func (r *mysqlEmployeeRepo) Create(ctx context.Context, emp *models.Employee) error {
	query := `INSERT INTO employees (name, age, position, department_id, salary) VALUES (?, ?, ?, ?, ?)`
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	res, err := stmt.ExecContext(ctx, emp.Name, emp.Age, emp.Position, emp.DepartmentID, emp.Salary)
	if err != nil {
		return err
	}

	id, _ := res.LastInsertId()
	emp.ID = int(id)
	return nil
}

func (r *mysqlEmployeeRepo) GetAll(ctx context.Context, limit, offset, deptID int) ([]models.Employee, int, error) {
	var employees []models.Employee
	var total int

	// Count total for pagination
	countQuery := "SELECT COUNT(*) FROM employees WHERE 1=1"
	if deptID > 0 {
		countQuery += fmt.Sprintf(" AND department_id = %d", deptID)
	}
	r.db.QueryRowContext(ctx, countQuery).Scan(&total)

	// Get data with limit/offset
	query := "SELECT id, name, age, position, department_id, salary FROM employees WHERE 1=1"
	if deptID > 0 {
		query += fmt.Sprintf(" AND department_id = %d", deptID)
	}
	query += " LIMIT ? OFFSET ?"

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var e models.Employee
		rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary)
		employees = append(employees, e)
	}
	return employees, total, nil
}

func (r *mysqlEmployeeRepo) GetByID(ctx context.Context, id int) (*models.Employee, error) {
	query := `SELECT id, name, age, position, department_id, salary FROM employees WHERE id = ?`
	var e models.Employee
	err := r.db.QueryRowContext(ctx, query, id).Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// 4. Update: Implement Partial Update
func (r *mysqlEmployeeRepo) Update(ctx context.Context, id int, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	var setParts []string
	var args []interface{}
	for key, val := range updates {
		setParts = append(setParts, fmt.Sprintf("%s = ?", key))
		args = append(args, val)
	}
	args = append(args, id)

	query := fmt.Sprintf("UPDATE employees SET %s WHERE id = ?", strings.Join(setParts, ", "))
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// 5. Delete: Hard delete
func (r *mysqlEmployeeRepo) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *mysqlEmployeeRepo) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	searchPattern := "%" + keyword + "%"

	query := `
		SELECT id, name, age, position, department_id, salary 
		FROM employees 
		WHERE name LIKE ? OR position LIKE ?`

	rows, err := r.db.QueryContext(ctx, query, searchPattern, searchPattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}
	return employees, nil
}
