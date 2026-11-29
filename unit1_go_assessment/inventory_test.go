package main

import (
	"errors"
	"math"
	"testing"
)

func TestAddItemAndList(t *testing.T) {
	inv := &Inventory{}
	err := inv.AddItem(Item{ID: 101, Name: "  Mechanical Keyboard  ", Quantity: 4, Price: 2499.50})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	items := inv.ListItems()
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Name != "Mechanical Keyboard" {
		t.Errorf("expected trimmed name, got %q", items[0].Name)
	}

	items[0].Quantity = 999
	if inv.ListItems()[0].Quantity != 4 {
		t.Errorf("mutating returned slice should not modify inventory")
	}
}

func TestAddItemValidation(t *testing.T) {
	tests := []struct {
		name    string
		item    Item
		wantErr error
	}{
		{name: "zero id", item: Item{ID: 0, Name: "Pen", Quantity: 2, Price: 10}, wantErr: ErrInvalidID},
		{name: "empty name", item: Item{ID: 1, Name: "   ", Quantity: 2, Price: 10}, wantErr: ErrEmptyName},
		{name: "non-positive qty", item: Item{ID: 1, Name: "Pen", Quantity: 0, Price: 10}, wantErr: ErrInvalidQuantity},
		{name: "negative price", item: Item{ID: 1, Name: "Pen", Quantity: 2, Price: -5}, wantErr: ErrInvalidPrice},
		{name: "NaN price", item: Item{ID: 1, Name: "Pen", Quantity: 2, Price: math.NaN()}, wantErr: ErrInvalidPrice},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inv := &Inventory{}
			err := inv.AddItem(tc.item)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestAddDuplicateID(t *testing.T) {
	inv := &Inventory{}
	first := Item{ID: 1, Name: "Webcam", Quantity: 3, Price: 1800}
	if err := inv.AddItem(first); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := inv.AddItem(first); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("expected ErrDuplicateID, got %v", err)
	}
}

func TestUpdateItem(t *testing.T) {
	inv := &Inventory{}
	_ = inv.AddItem(Item{ID: 10, Name: "SSD", Quantity: 2, Price: 4500})

	if err := inv.UpdateItem(10, "NVMe SSD", 5, 5200); err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}

	updated := inv.ListItems()[0]
	if updated.Name != "NVMe SSD" || updated.Quantity != 5 || updated.Price != 5200 {
		t.Errorf("unexpected updated item: %+v", updated)
	}

	if err := inv.UpdateItem(999, "Ghost", 1, 100); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound, got %v", err)
	}
}

func TestRemoveItem(t *testing.T) {
	inv := &Inventory{}
	_ = inv.AddItem(Item{ID: 5, Name: "HDMI Cable", Quantity: 8, Price: 350})

	if err := inv.RemoveItem(5); err != nil {
		t.Fatalf("unexpected remove error: %v", err)
	}
	if len(inv.ListItems()) != 0 {
		t.Fatalf("expected empty inventory after removal")
	}
	if err := inv.RemoveItem(5); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound on second remove, got %v", err)
	}
}

func TestComputeSummaryAsync(t *testing.T) {
	inv := &Inventory{}

	emptySummary := <-inv.ComputeSummaryAsync()
	if emptySummary.DistinctItems != 0 || emptySummary.TotalQuantity != 0 || emptySummary.TotalValue != 0 {
		t.Fatalf("expected zero summary for empty inventory, got %+v", emptySummary)
	}

	_ = inv.AddItem(Item{ID: 1, Name: "Notebook", Quantity: 12, Price: 45.5})
	_ = inv.AddItem(Item{ID: 2, Name: "Marker", Quantity: 6, Price: 30.0})

	summary := <-inv.ComputeSummaryAsync()
	if summary.DistinctItems != 2 {
		t.Errorf("expected DistinctItems=2, got %d", summary.DistinctItems)
	}
	if summary.TotalQuantity != 18 {
		t.Errorf("expected TotalQuantity=18, got %d", summary.TotalQuantity)
	}
	wantValue := 12*45.5 + 6*30.0
	if math.Abs(summary.TotalValue-wantValue) > 1e-9 {
		t.Errorf("expected TotalValue=%.2f, got %.2f", wantValue, summary.TotalValue)
	}
}
