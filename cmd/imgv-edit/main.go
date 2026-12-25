// Generated with AI assistance (Gemini Helium (Medium)).
package main

import (
	"flag"
	"os"

	"imgv/internal/editor"
)

func main() {
	var lc editor.LaunchConfig
	flag.IntVar(&lc.RotateDeg, "rotate", 0, "Initial rotation in degrees (0/90/180/270)")
	flag.BoolVar(&lc.FlipH, "flip-h", false, "Initial horizontal flip")
	flag.BoolVar(&lc.FlipV, "flip-v", false, "Initial vertical flip")
	flag.BoolVar(&lc.BatchMode, "batch", false, "Open in batch conversion mode")
	flag.Parse()

	if flag.NArg() > 0 {
		lc.InitialPath = flag.Arg(0)
	}
	os.Exit(editor.Run(lc))
}
