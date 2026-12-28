package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/joho/godotenv"

	"github.com/great-magician-01/front-line/internal/auth"
)

func main() {
	verify := flag.Bool("verify", false, "verify stdin against this helper's ADMIN_PASSWORD_HASH (the app ignores it)")
	flag.Parse()
	reader := bufio.NewReader(io.LimitReader(os.Stdin, 4096))
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		fmt.Fprintln(os.Stderr, "read password:", err)
		os.Exit(1)
	}
	password := strings.TrimRight(line, "\r\n")
	for strings.HasPrefix(password, "\ufeff") {
		password = strings.TrimPrefix(password, "\ufeff")
	}
	if password == "" {
		fmt.Fprintln(os.Stderr, "password must not be empty; pipe it on stdin, e.g. echo your-password | go run ./cmd/hash-password")
		os.Exit(1)
	}
	if *verify {
		// Legacy hashes remain verifiable here; front-line startup no longer reads this variable.
		_ = godotenv.Load(".env")
		encoded := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD_HASH"))
		if encoded == "" {
			fmt.Fprintln(os.Stderr, "ADMIN_PASSWORD_HASH is not configured")
			os.Exit(2)
		}
		ok, err := auth.VerifyPassword(encoded, password)
		if err != nil {
			fmt.Fprintln(os.Stderr, "verify password:", err)
			os.Exit(2)
		}
		if !ok {
			fmt.Fprintln(os.Stderr, "mismatch")
			os.Exit(1)
		}
		fmt.Println("match")
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hash password:", err)
		os.Exit(1)
	}
	fmt.Println(hash)
}
