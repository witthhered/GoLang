package company

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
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
	return fmt.Sprint(f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  int
	HoursWorked int
}

func (f PartTimeEmployee) GetDetails() string {
	return fmt.Sprint(f.Name, f.HourlyRate, f.HoursWorked)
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

func Runcompany() {
	comp := NewCompany()
	scanner := bufio.NewScanner(os.Stdin)
	runing := true
	for runing {

		fmt.Println("1. full 2. part 3. exit")
		scanner.Scan()
		kind := scanner.Text()
		fmt.Println("id: ")
		scanner.Scan()
		//var id uint64
		id, _ := strconv.ParseUint(scanner.Text(), 10, 64)
		_, ok := comp.employees[id]
		if ok {
			fmt.Println("id exists")
			runing = false
			break
		}
		fmt.Print("Name: ")
		scanner.Scan()
		name := scanner.Text()

		switch kind {
		case "1":
			fmt.Print("Monthly salary: ")
			scanner.Scan()
			salary, _ := strconv.Atoi(scanner.Text())
			emp := FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			}
			comp.AddEmployee(id, emp)
		case "2":
			fmt.Print("Hourly rate: ")
			scanner.Scan()
			rate, _ := strconv.Atoi(scanner.Text())
			fmt.Print("Hour worked: ")
			scanner.Scan()
			worked, _ := strconv.Atoi(scanner.Text())
			emp := PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: worked,
			}
			comp.AddEmployee(id, emp)
		case "3":
			runing = false
			break
		default:
			fmt.Println("wrong")
			return
		}

		comp.ListEmployees()
	}
}
