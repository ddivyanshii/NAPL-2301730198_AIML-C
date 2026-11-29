package main

import (
	"errors"
	"math"
	"strings"
)

var (
	ErrInvalidID       = errors.New("item ID must be greater than zero")
	ErrEmptyName       = errors.New("item name cannot be empty")
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrInvalidPrice    = errors.New("price must be a valid non-negative number")
	ErrDuplicateID     = errors.New("an item with this ID already exists")
	ErrItemNotFound    = errors.New("item not found")
)

type Item struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

type Summary struct {
	DistinctItems int
	TotalQuantity int
	TotalValue    float64
}

type Inventory struct {
	items []Item
}

func validateFields(id int, name string, quantity int, price float64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	if strings.TrimSpace(name) == "" {
		return ErrEmptyName
	}
	if quantity <= 0 {
		return ErrInvalidQuantity
	}
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return ErrInvalidPrice
	}
	return nil
}

func (inv *Inventory) AddItem(item Item) error {
	if err := validateFields(item.ID, item.Name, item.Quantity, item.Price); err != nil {
		return err
	}
	for _, existing := range inv.items {
		if existing.ID == item.ID {
			return ErrDuplicateID
		}
	}
	item.Name = strings.TrimSpace(item.Name)
	inv.items = append(inv.items, item)
	return nil
}

func (inv *Inventory) UpdateItem(id int, name string, quantity int, price float64) error {
	if err := validateFields(id, name, quantity, price); err != nil {
		return err
	}
	for i := range inv.items {
		if inv.items[i].ID == id {
			inv.items[i].Name = strings.TrimSpace(name)
			inv.items[i].Quantity = quantity
			inv.items[i].Price = price
			return nil
		}
	}
	return ErrItemNotFound
}

func (inv *Inventory) RemoveItem(id int) error {
	if id <= 0 {
		return ErrInvalidID
	}
	for i, item := range inv.items {
		if item.ID == id {
			inv.items = append(inv.items[:i], inv.items[i+1:]...)
			return nil
		}
	}
	return ErrItemNotFound
}

func (inv *Inventory) ListItems() []Item {
	snapshot := make([]Item, len(inv.items))
	copy(snapshot, inv.items)
	return snapshot
}

func (inv *Inventory) ComputeSummaryAsync() <-chan Summary {
	ch := make(chan Summary, 1)
	snapshot := inv.ListItems()

	go func() {
		defer close(ch)
		summary := Summary{DistinctItems: len(snapshot)}
		for _, item := range snapshot {
			summary.TotalQuantity += item.Quantity
			summary.TotalValue += float64(item.Quantity) * item.Price
		}
		ch <- summary
	}()

	return ch
}
