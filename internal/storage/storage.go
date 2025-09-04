package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"Expense-Tracker/internal/models"
)

const storageFile = "expenses.json"

func LoadExpenses() ([]models.Expense, error) {
	data, err := ioutil.ReadFile(storageFile)
	if err != nil {
		return []models.Expense{}, nil
	}

	var expenses []models.Expense
	if err := json.Unmarshal(data, &expenses); err != nil {
		return nil, fmt.Errorf("gagal unmarshal data: %w", err)
	}

	return expenses, nil
}

func SaveExpenses(expenses []models.Expense) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal marshal data: %w", err)
	}

	if err := ioutil.WriteFile(storageFile, data, 0644); err != nil {
		return fmt.Errorf("gagal menulis file: %w", err)
	}

	return nil
}