package cmd

import (
	"fmt"
	"os"
	"Expense-Tracker/internal/storage"
	"github.com/spf13/cobra"
)

var (
	updateID int
	updateDescription string
	updateAmount float64
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Updates an existing expense",
	Run: func(cmd *cobra.Command, args []string) {
		expenses, err := storage.LoadExpenses()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading expenses: %v\n", err)
			os.Exit(1)
		}

		found := false
		for i, expense := range expenses {
			if expense.ID == updateID {
				if updateDescription != "" {
					expenses[i].Description = updateDescription
				}
				if updateAmount != 0 {
					expenses[i].Amount = updateAmount
				}
				found = true
				break
			}
		}

		if !found {
			fmt.Fprintf(os.Stderr, "Expense with ID %d not found.\n", updateID)
			os.Exit(1)
		}

		if err := storage.SaveExpenses(expenses); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving expenses: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Expense updated successfully\n")
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
	updateCmd.Flags().IntVarP(&updateID, "id", "i", 0, "ID of the expense to update")
	updateCmd.MarkFlagRequired("id")
	updateCmd.Flags().StringVarP(&updateDescription, "description", "d", "", "New description of the expense (optional)")
	updateCmd.Flags().Float64VarP(&updateAmount, "amount", "a", 0, "New amount of the expense (optional)")
}