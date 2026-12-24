package lib

import (
	"fmt"

	"github.com/lariv-in/lariv/core"
	commandslib "github.com/lariv-in/lariv/plugins/commands/lib"
	"github.com/spf13/cobra"
)

func installCommand(app *core.App) error {
	var password string
	cmd := &cobra.Command{
		Use:   "seed-demo",
		Short: "Seed realistic Indian CBSE demo data for Aravalli Public School",
		RunE: func(cmd *cobra.Command, _ []string) error {
			stats, err := SeedAll(cmd.Context(), app, password)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(),
				"Seed complete: users=%d employees=%d programs=%d teachers=%d batches=%d courses=%d timetable=%d students=%d attendance_sessions=%d exams=%d marks=%d accounts=%d products=%d invoices=%d leads=%d stocks=%d tasks=%d\n",
				stats.Users, stats.Employees, stats.Programs, stats.Teachers, stats.Batches, stats.Courses, stats.Timetable,
				stats.Students, stats.AttendanceSessions, stats.Exams, stats.Marks,
				stats.Accounts, stats.Products, stats.Invoices, stats.Leads, stats.Stocks, stats.Tasks,
			)
			return err
		},
	}
	cmd.Flags().StringVar(&password, "password", "SchoolDemo@2026", "Password applied to newly created demo accounts")
	return commandslib.Register(app, cmd)
}
