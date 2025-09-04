package cmd

import (
	"fmt"
	"os"
	"Expense-Tracker/internal/storage"
	"github.com/spf13/cobra"
)

var summaryMonth int

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Shows a summary of expenses",
	Run: func(cmd *cobra.Command, args []string) {
		expenses, err := storage.LoadExpenses()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading expenses: %v\n", err)
			os.Exit(1)
		}

		var total float64
		if summaryMonth != 0 {
			// Logic to filter by month
			for _, expense := range expenses {
				if expense.Date[5:7] == fmt.Sprintf("%02d", summaryMonth) {
					total += expense.Amount
				}
			}
			fmt.Printf("Total expenses for month %d: $%.2f\n", summaryMonth, total)
		} else {
			// Logic for total expenses
			for _, expense := range expenses {
				total += expense.Amount
			}
			fmt.Printf("Total expenses: $%.2f\n", total)
		}
	},
}

func init() {
	rootCmd.AddCommand(summaryCmd)
	summaryCmd.Flags().IntVarP(&summaryMonth, "month", "m", 0, "Filter expenses by month (e.g., 8 for August)")
}