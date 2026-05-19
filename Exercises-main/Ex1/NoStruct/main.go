package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const MAX_ITEMS = 100

var itemNames [MAX_ITEMS]string
var itemPrices [MAX_ITEMS]float64
var itemCount int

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

func addItem(name string, price float64) {
	if price < 0 {
		fmt.Println("Price must be greater than or equal to 0.")
		return
	}

	if itemCount >= MAX_ITEMS {
		fmt.Println("Menu is full, cannot add more items.")
		return
	}

	itemNames[itemCount] = name
	itemPrices[itemCount] = price
	itemCount++

	fmt.Println("Item added successfully.")
}

func showMenu() {
	if itemCount == 0 {
		fmt.Println("Menu is empty.")
		return
	}

	fmt.Println("===== Menu List (Array + Index) =====")
	for i := 0; i < itemCount; i++ {
		fmt.Printf("[%d] Name: %s | Price: %.2f\n", i, itemNames[i], itemPrices[i])
	}
}

func updateItemByIndex(index int, newName string, newPrice float64) {
	if index < 0 || index >= itemCount {
		fmt.Println("Invalid index.")
		return
	}

	if newPrice < 0 {
		fmt.Println("Price must be greater than or equal to 0.")
		return
	}

	itemNames[index] = newName
	itemPrices[index] = newPrice
	fmt.Println("Item updated successfully.")
}

func deleteItemByIndex(index int) {
	if index < 0 || index >= itemCount {
		fmt.Println("Invalid index.")
		return
	}

	for i := index; i < itemCount-1; i++ {
		itemNames[i] = itemNames[i+1]
		itemPrices[i] = itemPrices[i+1]
	}

	itemCount--
	fmt.Println("Item deleted successfully.")
}

func main() {
	for {
		fmt.Println("\n===== Coffee Shop Management (Array Only) =====")
		fmt.Println("1. Add Item")
		fmt.Println("2. Update Item by Index")
		fmt.Println("3. Delete Item by Index")
		fmt.Println("4. Show Menu")
		fmt.Println("5. Exit")

		choice := readInt("Please choose an option above to continue: ")

		switch choice {
		case 1:
			name := readLine("Enter item name: ")
			price := readFloat("Enter item price: ")

			addItem(name, price)

		case 2:
			index := readInt("Enter index to update: ")
			newName := readLine("Enter new item name: ")
			newPrice := readFloat("Enter new item price: ")

			updateItemByIndex(index, newName, newPrice)

		case 3:
			index := readInt("Enter index to delete: ")

			deleteItemByIndex(index)

		case 4:
			showMenu()

		case 5:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
