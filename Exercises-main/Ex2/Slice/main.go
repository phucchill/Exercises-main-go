package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var menuIDs []int
var menuNames []string
var menuPrices []float64

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input stream closed. Exiting program.")
			os.Exit(0)
		}

		value := strings.TrimSpace(line)
		if value == "" {
			fmt.Println("Input cannot be empty. Please try again.")
			continue
		}

		return value
	}
}

func readInt(prompt string) int {
	for {
		value := readLine(prompt)
		number, err := strconv.Atoi(value)
		if err != nil {
			fmt.Println("Please enter a valid integer.")
			continue
		}

		return number
	}
}

func readFloat(prompt string) float64 {
	for {
		value := readLine(prompt)
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		return number
	}
}

 func findItemIndexByID(id int) int {
	for i := 0; i < len(menuIDs); i++ {
		if menuIDs[i] == id {
			return i
		}
	}
	return -1
}

 func addItem(id int, name string, price float64) {
	if id <= 0 {
		fmt.Println("ID must be greater than 0.")
		return
	}

	if price < 0 {
		fmt.Println("Price must be greater than or equal to 0.")
		return
	}

	if findItemIndexByID(id) != -1 {
		fmt.Println("Item with this ID already exists.")
		return
	}

	menuIDs = append(menuIDs, id)
	menuNames = append(menuNames, name)
	menuPrices = append(menuPrices, price)
	fmt.Println("Item added successfully.")
}

  func showMenu() {
	if len(menuIDs) == 0 {
		fmt.Println("Menu is empty.")
		return
	}

	fmt.Println("===== Menu List =====")
	for i := 0; i < len(menuIDs); i++ {
		fmt.Printf("%d. ID: %d | Name: %s | Price: %.2f\n", i+1, menuIDs[i], menuNames[i], menuPrices[i])
	}
}

 func updateItem(id int, newName string, newPrice float64) {
	if id <= 0 {
		fmt.Println("ID must be greater than 0.")
		return
	}

	if newPrice < 0 {
		fmt.Println("Price must be greater than or equal to 0.")
		return
	}

	index := findItemIndexByID(id)
	if index == -1 {
		fmt.Println("Item not found.")
		return
	}

	menuNames[index] = newName
	menuPrices[index] = newPrice
	fmt.Println("Item updated successfully.")
}

 func deleteItem(id int) {
	if id <= 0 {
		fmt.Println("ID must be greater than 0.")
		return
	}

	index := findItemIndexByID(id)
	if index == -1 {
		fmt.Println("Item not found.")
		return
	}

	menuIDs = append(menuIDs[:index], menuIDs[index+1:]...)
	menuNames = append(menuNames[:index], menuNames[index+1:]...)
	menuPrices = append(menuPrices[:index], menuPrices[index+1:]...)
	fmt.Println("Item deleted successfully.")
}

 func main() {
	for {
		fmt.Println("\n===== Coffee Shop Management System (Slice) =====")
		fmt.Println("1. Add Item")
		fmt.Println("2. Update Item")
		fmt.Println("3. Delete Item")
		fmt.Println("4. Show Menu")
		fmt.Println("5. Exit")

		choice := readInt("Please choose an option above to continue: ")

		switch choice {
		case 1:
			id := readInt("Enter item ID: ")
			name := readLine("Enter item name: ")
			price := readFloat("Enter item price: ")

			addItem(id, name, price)

		case 2:
			id := readInt("Enter item ID to update: ")
			newName := readLine("Enter new item name: ")
			newPrice := readFloat("Enter new item price: ")

			updateItem(id, newName, newPrice)

		case 3:
			id := readInt("Enter item ID to delete: ")

			deleteItem(id)

		case 4:
			showMenu()

		case 5:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice, please try again.")
		}
	}
}
