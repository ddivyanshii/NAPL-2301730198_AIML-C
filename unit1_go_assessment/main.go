package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type cli struct {
	reader *bufio.Reader
	inv    *Inventory
}

func (c *cli) promptLine(label string) (string, error) {
	fmt.Print(label)
	text, err := c.reader.ReadString('\n')
	if err != nil && len(text) == 0 {
		return "", err
	}
	return strings.TrimSpace(text), nil
}

func (c *cli) promptInt(label string) (int, error) {
	raw, err := c.promptLine(label)
	if err != nil {
		return 0, err
	}
	val, convErr := strconv.Atoi(raw)
	if convErr != nil {
		return 0, fmt.Errorf("expected a whole number, got %q", raw)
	}
	return val, nil
}

func (c *cli) promptFloat(label string) (float64, error) {
	raw, err := c.promptLine(label)
	if err != nil {
		return 0, err
	}
	val, convErr := strconv.ParseFloat(raw, 64)
	if convErr != nil {
		return 0, fmt.Errorf("expected a numeric price, got %q", raw)
	}
	return val, nil
}

func (c *cli) handleAdd() {
	fmt.Println("\n--- Add New Item ---")
	id, err := c.promptInt("Item ID: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	name, err := c.promptLine("Item Name: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	qty, err := c.promptInt("Quantity: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	price, err := c.promptFloat("Unit Price (Rs.): ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := c.inv.AddItem(Item{ID: id, Name: name, Quantity: qty, Price: price}); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Item added successfully.")
}

func (c *cli) handleUpdate() {
	fmt.Println("\n--- Update Item ---")
	id, err := c.promptInt("Existing Item ID: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	name, err := c.promptLine("New Item Name: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	qty, err := c.promptInt("New Quantity: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	price, err := c.promptFloat("New Unit Price (Rs.): ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := c.inv.UpdateItem(id, name, qty, price); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Item updated successfully.")
}

func (c *cli) handleRemove() {
	fmt.Println("\n--- Remove Item ---")
	id, err := c.promptInt("Item ID to remove: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if err := c.inv.RemoveItem(id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Item removed successfully.")
}

func (c *cli) handleDisplay() {
	fmt.Println("\n--- Current Inventory ---")
	items := c.inv.ListItems()
	if len(items) == 0 {
		fmt.Println("Inventory is currently empty.")
		return
	}

	fmt.Printf("%-8s %-24s %-10s %-12s\n", "ID", "Name", "Qty", "Price (Rs.)")
	fmt.Println(strings.Repeat("-", 58))
	for _, it := range items {
		fmt.Printf("%-8d %-24s %-10d %-12.2f\n", it.ID, it.Name, it.Quantity, it.Price)
	}
}

func (c *cli) handleSummary() {
	fmt.Println("\n--- Inventory Summary (Goroutine + Channel) ---")
	summary := <-c.inv.ComputeSummaryAsync()
	fmt.Printf("Distinct Items : %d\n", summary.DistinctItems)
	fmt.Printf("Total Quantity : %d\n", summary.TotalQuantity)
	fmt.Printf("Total Value    : Rs. %.2f\n", summary.TotalValue)
}

func main() {
	app := &cli{
		reader: bufio.NewReader(os.Stdin),
		inv:    &Inventory{},
	}

	fmt.Println("==========================================")
	fmt.Println("   UNIT 1: GO INVENTORY MANAGEMENT CLI")
	fmt.Println("==========================================")

	for {
		fmt.Println("\n1. Add Item")
		fmt.Println("2. Update Item")
		fmt.Println("3. Remove Item")
		fmt.Println("4. Display All Items")
		fmt.Println("5. Concurrent Inventory Summary")
		fmt.Println("6. Exit")

		choice, err := app.promptInt("Select an option (1-6): ")
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nExiting Inventory Management.")
				return
			}
			fmt.Println("Error:", err)
			continue
		}

		switch choice {
		case 1:
			app.handleAdd()
		case 2:
			app.handleUpdate()
		case 3:
			app.handleRemove()
		case 4:
			app.handleDisplay()
		case 5:
			app.handleSummary()
		case 6:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please enter a number from 1 to 6.")
		}
	}
}
