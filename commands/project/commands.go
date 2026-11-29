package project

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewInitCmd(),
		NewTasksCmd(),
		NewDoctorCmd(),
		NewSetupCmd(),
	}
}
