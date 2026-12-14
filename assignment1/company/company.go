package company

type Employee interface {
	GetDetails() string
}
type Company struct {
	employees map[string]Employee
}
type FullTimeEmployee struct {
	ID            string
	Name          string
	MonthlySalary int
}

func (f FullTimeEmployee) GetDetails() string {
	return f.Name
}

type PartTimeEmployee struct {
	ID          string
	Name        string
	HourlyRate  int
	HoursWorked int
}
