// Generated with AI assistance (Gemini Helium (Medium)).
package main

import (
	"os"

	"imgv/internal/app"
)

func main() {
	initial := ""
	if len(os.Args) >= 2 {
		initial = os.Args[1]
	}
	os.Exit(app.New().Run(initial))
}
