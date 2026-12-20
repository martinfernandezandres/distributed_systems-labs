package main

import "fmt"

func main() {
	employees := map[string]int{
		"Ana_Popescu":      1,
		"Mihai_Ionescu":    2,
		"Bogdan_Radu":      1,
		"Elena_Dumitrescu": 3,
		"Cristian_Vasile":  2,
		"Ioana_Enache":     1,
	}

	departments := make(map[int][]string)
	for name, deptID := range employees {
		departments[deptID] = append(departments[deptID], name)
	}

	for deptID, staff := range departments {
		fmt.Printf("Department %d: %v\n", deptID, staff)
	}
}
