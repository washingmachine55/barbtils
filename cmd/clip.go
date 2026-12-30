package cmd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var clipCmd = &cobra.Command{
	Use:          "clip",
	Short:        "Copy OCR text or command output to the clipboard",
	SilenceUsage: true,
}

var clipOCRCmd = &cobra.Command{
	Use:   "ocr",
	Short: "OCR the image in the clipboard",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		types, err := exec.Command("wl-paste", "--list-types").Output()
		if err != nil || !strings.Contains(string(types), "image/png") {
			os.Exit(2) // no PNG image
		}
		img, err := exec.Command("wl-paste", "--type", "image/png").Output()
		if err != nil {
			return fmt.Errorf("read clipboard: %w", err)
		}
		c := exec.Command("tesseract", "stdin", "stdout", "-l", "eng")
		c.Stdin = bytes.NewReader(img)
		return copyOutput(c)
	},
}

var clipFileCmd = &cobra.Command{
	Use:   "file <path>",
	Short: "OCR an image file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return copyOutput(exec.Command("tesseract", args[0], "stdout", "-l", "eng"))
	},
}

var clipRunCmd = &cobra.Command{
	Use:   "run <command>",
	Short: "Run a fish command and copy its output",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return copyOutput(exec.Command("fish", "-c", args[0]))
	},
}

func copyOutput(c *exec.Cmd) error {
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		return fmt.Errorf("%s: %w", c.Args[0], err)
	}
	wl := exec.Command("wl-copy", "-n")
	wl.Stdin = bytes.NewReader(bytes.TrimSpace(out))
	return wl.Run()
}

func init() {
	clipCmd.AddCommand(clipOCRCmd, clipFileCmd, clipRunCmd)
	RootCmd.AddCommand(clipCmd)
}
