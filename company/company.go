package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name: %s | Monthly Salary: %.2f",
		f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("[Part-Time] ID: %d | Name: %s | Rate: %.2f x %.1f h = %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}
	for _, emp := range c.employees {
		fmt.Println(emp.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	fmt.Println("\n--- Company ---")

	if err := comp.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Alice",
		MonthlySalary: 500000,
	}); err != nil {
		fmt.Println("Error:", err)
	}

	if err := comp.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Bob",
		HourlyRate:  3000,
		HoursWorked: 80,
	}); err != nil {
		fmt.Println("Error:", err)
	}

	if err := comp.AddEmployee(1, PartTimeEmployee{
		ID:          1,
		Name:        "Duplicate",
		HourlyRate:  2500,
		HoursWorked: 20,
	}); err != nil {
		fmt.Println("Expected error:", err)
	}

	fmt.Println("\nEmployee list:")
	comp.ListEmployees()
}
