package secret

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/secrets"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewSecretCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Store tokens in your OS keychain and use them as {{secret:NAME}}",
		Long: `Secrets live in your operating system's keychain, never in boost's config files.
Use them in an alias as {{secret:NAME}}, for example:

  boost secret set API_TOKEN
  boost add api-test 'curl -H "Authorization: Bearer {{secret:API_TOKEN}}" https://api.example.com/me'

If the keychain is not available (for example in CI), boost reads an environment
variable with the same name instead.`,
	}
	set := &cobra.Command{
		Use:   "set <NAME> [value]",
		Short: "Save a secret (you'll be asked for the value if you don't pass it)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			value := ""
			switch {
			case len(args) == 2:
				value = args[1]
			case ui.IsInteractive():
				v, err := ui.Password("Value for " + name)
				if err != nil {
					return shared.DescribeRunError(err)
				}
				value = v
			default:
				data, err := io.ReadAll(bufio.NewReader(os.Stdin))
				if err != nil {
					return err
				}
				value = strings.TrimRight(string(data), "\r\n")
			}
			if value == "" {
				return fmt.Errorf("value cannot be empty")
			}
			if err := secrets.Set(name, value); err != nil {
				return err
			}
			st := app.Get().State()
			st.AddSecretName(name)
			_ = st.Save()
			ui.Success("Saved %s in your OS keychain. Use it as {{secret:%s}}", name, name)
			return nil
		},
	}
	get := &cobra.Command{
		Use:   "get <NAME>",
		Short: "Check a secret (shows it only with --show)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := secrets.Get(args[0])
			if err != nil {
				return err
			}
			if show, _ := cmd.Flags().GetBool("show"); show {
				fmt.Fprintln(ui.Out, v)
				return nil
			}
			masked := strings.Repeat("•", 8)
			if len(v) > 8 {
				masked = v[:2] + masked + v[len(v)-2:]
			}
			ui.Success("%s is set (%s)", args[0], masked)
			return nil
		},
	}
	get.Flags().Bool("show", false, "print the real value")
	list := &cobra.Command{
		Use:   "list",
		Short: "List the secrets you saved with boost",
		RunE: func(cmd *cobra.Command, args []string) error {
			names := app.Get().State().Secrets
			if len(names) == 0 {
				fmt.Fprintln(ui.Out, ui.Yellow.Render("No secrets saved yet.")+" Add one: boost secret set NAME")
				return nil
			}
			for _, n := range names {
				fmt.Fprintln(ui.Out, "  "+ui.Green.Render(n))
			}
			return nil
		},
	}
	rm := &cobra.Command{
		Use:     "rm <NAME>",
		Aliases: []string{"remove", "delete"},
		Short:   "Delete a secret from your keychain",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := secrets.Delete(args[0]); err != nil {
				return err
			}
			st := app.Get().State()
			st.RemoveSecretName(args[0])
			_ = st.Save()
			ui.Success("Deleted %s", args[0])
			return nil
		},
	}
	cmd.AddCommand(set, get, list, rm)
	return cmd
}
