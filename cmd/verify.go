package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cobra"
)

var verifyCmd = &cobra.Command{
	Use:   "verify  <token>",
	Short: "Verifies a JWT token",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		token := args[0]
		reader := bufio.NewReader(os.Stdin)
		secret, _, err := reader.ReadLine()
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		secretKey := []byte(strings.TrimSpace(string(secret)))
		// header, err := helper.GetHeader(token)
		// if err != nil {
		// 	fmt.Println("Error:", err)
		// 	os.Exit(1)
		// }
		// alg := header["alg"]
		tokenn, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
			// Validate the algorithm is HS256
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secretKey, nil
		})

		// 4. Check validity
		if err != nil {
			fmt.Println("Error verifying token:", err)
			return
		}

		if claims, ok := tokenn.Claims.(jwt.MapClaims); ok && tokenn.Valid {
			fmt.Println("Token is valid. User ID:", claims["sub"])
		} else {
			fmt.Println("Invalid token")
		}
	},
}
