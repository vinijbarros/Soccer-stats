package debug

import (
	"log"
	"os"
	"strings"
)

func Enabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("DEBUG")))
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func Logf(format string, args ...any) {
	if !Enabled() {
		return
	}

	log.Printf("[DEBUG] "+format, args...)
}
