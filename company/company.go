package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            int
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Monthly Salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          int
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	Name      string
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with id = %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()

	fullTimeEmp := FullTimeEmployee{
		ID:            1,
		Name:          "John Doe",
		MonthlySalary: 5000.00,
	}
	fullTimeEmp2 := FullTimeEmployee{
		ID:            4,
		Name:          "Bob Brown",
		MonthlySalary: 6000.00,
	}
	partTimeEmp := PartTimeEmployee{
		ID:          2,
		Name:        "Jane Smith",
		HourlyRate:  20.00,
		HoursWorked: 40.00,
	}
	partTimeEmp2 := PartTimeEmployee{
		ID:          3,
		Name:        "Alice Johnson",
		HourlyRate:  25.00,
		HoursWorked: 30.00,
	}

	company.AddEmployee(1, fullTimeEmp)
	company.AddEmployee(2, partTimeEmp)
	company.AddEmployee(3, partTimeEmp2)
	company.AddEmployee(4, fullTimeEmp2)
	company.ListEmployees()

}
