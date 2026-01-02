package main

import "fmt"

type Student struct {
	ID    int
	Name  string
	Grade int
}

type StudentManager struct {
	Students []Student
}

func (sm *StudentManager) AddStudent(id int, name string, grade int) {
	for _, s := range sm.Students {
		if s.ID == id {
			fmt.Printf("Erroe: ID %d is already taken by %s!\n", id, s.Name)
			return
		}
	}
	newStudent := Student{ID: id, Name: name, Grade: grade}
	sm.Students = append(sm.Students, newStudent)
	fmt.Println("Student added Succesfully!")
}

func (sm *StudentManager) UpdateGrade(id int, newGrade int) {
	// look at each student one after another
	for i := range sm.Students {
		if sm.Students[i].ID == id {
			sm.Students[i].Grade = newGrade
			fmt.Println("Grade updated Successfully!")
			return
		}

	}
	fmt.Println("Error: Student ID not found")
}

func main() {
	manager := StudentManager{}
	var choice int

	for {
		fmt.Println("\n--- Student Manager --")
		fmt.Println("1. Add Student")
		fmt.Println("2. List Students")
		fmt.Println("3. Exit")
		fmt.Println("4. Update Grade")
		fmt.Scan("Enter choice: ")

		fmt.Scan(&choice)

		if choice == 1 {
			var id, grade int
			var name string
			fmt.Print("Enter ID: ")
			fmt.Scan(&id)
			fmt.Print("Enter Name: ")
			fmt.Scan(&name)
			fmt.Print("Enter Grade: ")
			fmt.Scan(&grade)

			manager.AddStudent(id, name, grade)

		} else if choice == 2 {
			if len(manager.Students) == 0 {
				fmt.Println("The list is empty!")
			} else {
				for _, S := range manager.Students {
					fmt.Printf("Student: %s (ID: %d) - Grade: %d\n", S.Name, S.ID, S.Grade)
				}
			}
		} else if choice == 3 {
			fmt.Println("Goodbye!")
			break
		} else if choice == 4 {
			var id, newGrade int
			fmt.Print("Enter Student ID to update: ")
			fmt.Scan(&id)
			fmt.Print("Enter New Grade: ")
			fmt.Scan(&newGrade)

			manager.UpdateGrade(id, newGrade)
		} else {
			fmt.Println("Invalid choice, try again!")
		}

	}
}
