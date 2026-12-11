package main

import (
	"flag"
	"os"
	"path/filepath"

	"github.com/richardwilkes/toolbox/v3/xflag"
	"github.com/richardwilkes/toolbox/v3/xos"
	"rsc.io/qr"
)

func main() {
	xos.AppName = "QR Code Generator"
	xos.AppCmdName = "qrcode"
	xos.AppVersion = "1.0"
	xos.CopyrightHolder = "Richard A. Wilkes"
	xos.CopyrightStartYear = "2025"
	xos.License = "Mozilla Public License Version 2.0"
	xflag.SetUsage(nil, "Generates a QR code from a given text and saves it as a PNG file.", "")
	text := flag.String("text", "", "The text to encode in the QR code")
	outputFile := flag.String("output", "qr_code.png", "The output file for the QR code image; an extension of '.png' will be added automatically if not present")
	xflag.AddVersionFlags()
	xos.ExitIfErr(xflag.Parse())
	if *text == "" {
		xos.ExitWithMsg("Error: The -text flag is required.")
	}
	if filepath.Ext(*outputFile) != ".png" {
		*outputFile += ".png"
	}
	for level := qr.H; level >= qr.L; level-- {
		if code, err := qr.Encode(*text, level); err == nil {
			xos.ExitIfErr(os.WriteFile(*outputFile, code.PNG(), 0o644))
			return
		}
	}
	xos.ExitWithMsg("Error: Unable to generate QR code for the provided text.")
}
