// Package confirm provides helpers for prompting the user for confirmation
package confirm

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Text asks the user to confirm an action by typing a verification message
func Text(confirm string, prompt ...string) error {
	for _, x := range prompt {
		fmt.Println(x)
	}
	fmt.Printf("If you want to proceed, type '%s'\n> ", confirm)
	confirmReader := bufio.NewReader(os.Stdin)
	confirmInput, err := confirmReader.ReadString('\n')
	if err != nil {
		return err
	}
	cleanedInput := strings.TrimSpace(confirmInput)
	if cleanedInput != confirm {
		return errors.New("aborting")
	}
	return nil
}
