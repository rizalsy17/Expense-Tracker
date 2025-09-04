package cmd

import (
	"fmt"
	"os"
	"time"
	"Expense-Tracker/internal/models"
	"Expense-Tracker/internal/storage"
	"github.com/spf13/cobra"
)

var (
	addDescription string
	addAmount float64
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Adds a new expense",
	Run: func(cmd *cobra.Command, args []string) {
		expenses, err := storage.LoadExpenses()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading expenses: %v\n", err)
			os.Exit(1)
		}

		nextID := 1
		if len(expenses) > 0 {
			nextID = expenses[len(expenses)-1].ID + 1
		}
		
		newExpense := models.Expense{
			ID:          nextID,
			Description: addDescription,
			Amount:      addAmount,
			Date:        time.Now().Format("2006-01-02"),
		}
		expenses = append(expenses, newExpense)

		if err := storage.SaveExpenses(expenses); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving expenses: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Expense added successfully (ID: %d)\n", newExpense.ID)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&addDescription, "description", "d", "", "Description of the expense")
	addCmd.MarkFlagRequired("description")
	addCmd.Flags().Float64VarP(&addAmount, "amount", "a", 0, "Amount of the expense")
	addCmd.MarkFlagRequired("amount")
}