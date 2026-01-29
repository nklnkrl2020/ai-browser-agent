package agent

import (
	"strings"
)

func RequiresConfirmation(action Action) bool {
    dangerous := []string{"pay", "delete", "remove", "unsubscribe"}

    for _, d := range dangerous {
        if strings.Contains(strings.ToLower(action.Target), d) {
            return true
        }
    }
    return false
}
