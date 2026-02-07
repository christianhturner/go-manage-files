package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"go-manage-files/internal/service"

	"github.com/spf13/cobra"
)

// lsCmd represents the ls command
var lsCmd = &cobra.Command{
	Use:   "ls [path] [OPTIONS]",
	Short: "List directory contents",
	Long: `List files and directories in the specified path and defaulting 
	to the cwd.`,
	Example: `mngfiles ls /path/to/directory
	mngfiles ls relative/path/to/directory
	mngfiles ls [default:cwd]`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		svc := service.NewFileService()
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		files, err := svc.ListFiles(path)
		if err != nil {
			return fmt.Errorf("failed to list directory: %w", err)
		}

		sort.Slice(files, func(i, j int) bool {
			if files[i].IsDir != files[j].IsDir {
				return files[i].IsDir
			}
			return files[i].Name < files[j].Name
		})

		for _, f := range files {
			typeIndicator := " "
			name := f.Name
			if f.IsDir {
				typeIndicator = "d"
				name = strings.Join([]string{name, "/"}, "")
			}
			if f.IsHidden() {
				showHidden, err := cmd.Flags().GetBool("all")
				if err != nil {
					return err
				}
				if showHidden {
					_, _ = fmt.Fprintf(os.Stdout, "%s  %s\n", typeIndicator, name)
				}
			} else {
				_, _ = fmt.Fprintf(os.Stdout, "%s  %s\n", typeIndicator, name)
			}
		}
		return nil
	},
}

func init() {
	lsCmd.Flags().BoolP("all", "a", false,
		`
		mngfiles ls [path] [--all, -a]
		                     list all files; doesn't ignore hidden files
		`)
	rootCmd.AddCommand(lsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// lsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// lsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
