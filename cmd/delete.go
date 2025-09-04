package cmd

import (
	"fmt"
	"os"
	"Expense-Tracker/internal/storage"
	"github.com/spf13/cobra"
)

var deleteID int

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Deletes an expense by ID",
	Run: func(cmd *cobra.Command, args []string) {
		if deleteID == 0 {
			fmt.Println("Please provide an ID to delete.")
			return
		}
		
		expenses, err := storage.LoadExpenses()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading expenses: %v\n", err)
			os.Exit(1)
		}

		found := false
		for i, expense := range expenses {
			if expense.ID == deleteID {
				expenses = append(expenses[:i], expenses[i+1:]...)
				found = true
				break
			}
		}

		if !found {
			fmt.Fprintf(os.Stderr, "Expense with ID %d not found.\n", deleteID)
			os.Exit(1)
		}

		if err := storage.SaveExpenses(expenses); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving expenses: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Expense deleted successfully\n")
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().IntVarP(&deleteID, "id", "i", 0, "ID of the expense to delete")
	deleteCmd.MarkFlagRequired("id")
}