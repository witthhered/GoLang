package company

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func Runcompany() {
	comp := NewCompany()
	scanner := bufio.NewScanner(os.Stdin)
	runing := true
	for runing {
		fmt.Println("1. full 2. part 3. list all 4. exit")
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
			comp.ListEmployees()
		case "4":
			runing = false
			break
		default:
			fmt.Println("wrong")
			return
		}

	}
}
