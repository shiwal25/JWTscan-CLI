package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"main.go/internal/helper"
)

var decodeCmd = &cobra.Command{
	Use:   "decode <token>",
	Short: "Decode a JWT token",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		token := args[0]

		header, payload, parts, err := helper.ParseJWT(token)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		printDecoded(header, payload, parts)
	},
}

func printDecoded(header, payload map[string]any, parts []string) {
	fmt.Println("========== JWT DECODE ==========")

	fmt.Println("HEADER:", parts[0])
	for key, value := range header {
		fmt.Printf("  %-10s : %v\n", key, value)
	}

	fmt.Println("\nPAYLOAD:", parts[1])
	for key, value := range payload {
		fmt.Printf("  %-10s : %v\n", key, value)
	}

	fmt.Println("\nSIGNATURE:")
	fmt.Println(" ", parts[2])
}
