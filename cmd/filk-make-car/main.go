package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:      "filk-make-car",
		Usage:     "Create CAR files from directories with proper UnixFS structure",
		ArgsUsage: "[options] <source-path>",
		Description: `Creates Content Addressable aRchive (CAR) files from local directories.
Each file is individually addressable by its CID when stored on Filecoin.

Examples:
  filk-make-car /path/to/data
  filk-make-car -o mydata.car /path/to/data
  filk-make-car --piece-size 68719476736 -o mydata.car /path/to/data`,
		Version: "0.1.0",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output CAR file path (default: <source-basename>.car in current directory)",
			},
			&cli.Int64Flag{
				Name:  "piece-size",
				Usage: "Target piece size in bytes",
				Value: 34359738368, // 32 GiB default
			},
			&cli.BoolFlag{
				Name:  "dag",
				Usage: "Generate UnixFS directory DAG",
				Value: true,
			},
		},
		Action: func(c *cli.Context) error {
			if c.NArg() == 0 {
				return fmt.Errorf("missing required argument: path")
			}

			path := c.Args().First()

			// Validate source path exists
			if _, err := os.Stat(path); os.IsNotExist(err) {
				return fmt.Errorf("source path does not exist: %s", path)
			}

			// Get output path and validate output directory exists
			output := c.String("output")
			if output == "" {
				baseName := filepath.Base(path)
				output = baseName + ".car"
			} else {
				outputDir := filepath.Dir(output)
				if _, err := os.Stat(outputDir); os.IsNotExist(err) {
					return fmt.Errorf("output directory does not exist: %s", outputDir)
				}
			}

			pieceSize := c.Int64("piece-size")
			dag := c.Bool("dag")

			fmt.Printf("Creating CAR file...\n")
			fmt.Printf("  Source: %s\n", path)
			fmt.Printf("  Output: %s\n", output)
			fmt.Printf("  Target piece size: %d bytes (%.2f GiB)\n", pieceSize, float64(pieceSize)/1024/1024/1024)

			// Generate CAR file
			ctx := c.Context
			result, err := generateCAR(ctx, path, output, pieceSize, dag)
			if err != nil {
				return fmt.Errorf("failed to generate CAR: %w", err)
			}

			fmt.Printf("\nCAR file created successfully:\n")
			fmt.Printf("  Data CID: %s\n", result.DataCID)
			fmt.Printf("  Piece CID: %s\n", result.PieceCID)
			fmt.Printf("  Piece size: %d bytes (%.2f GiB)\n", result.PieceSize, float64(result.PieceSize)/1024/1024/1024)
			fmt.Printf("  CAR file size: %d bytes (%.2f MiB)\n", result.FileSize, float64(result.FileSize)/1024/1024)

			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
