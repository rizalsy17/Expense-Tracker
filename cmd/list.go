package cmd

import (
	"fmt"
	"os"
	"Expense-Tracker/internal/storage"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lists all expenses",
	Run: func(cmd *cobra.Command, args []string) {
		expenses, err := storage.LoadExpenses()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading expenses: %v\n", err)
			os.Exit(1)
		}

		if len(expenses) == 0 {
			fmt.Println("No expenses recorded yet.")
			return
		}

		fmt.Println("ID  Date       Description  Amount")
		for _, expense := range expenses {
			fmt.Printf("%-3d %-10s %-12s $%-6.2f\n", expense.ID, expense.Date, expense.Description, expense.Amount)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}