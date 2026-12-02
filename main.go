package main

import (
	"flag"
)

// scans a given path, crawls subfolders
func scan(path string) {
	print("scan")
}

// stats generate a nice gragh
func stats(email string) {
	print("stats")
}

func main() {

	var folder string
	var email string

	flag.StringVar(&folder, "add", "", "add a new folder to scan for repos")
	flag.StringVar(&email, "email", "you@email.com", "the email to scan")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	stats(email)
}


