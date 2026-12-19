package company

import (
	"errors"
	"fmt"
)

type Employee interface {
	GetDetails() string
}
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{make(map[uint64]Employee)}
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary int
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Name: %s, Monthly salary: %d", f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  int
	HoursWorked int
}

func (f PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Name: %s, Hourly rate: %d, Hours worked: %d", f.Name, f.HourlyRate, f.HoursWorked)
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, ok := c.employees[id]
	if ok {
		return errors.New("id exists")
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}
