package config

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func PromptAccount(ctx context.Context, accounts []string, stdout, stderr io.Writer) (string, error) {
	_ = ctx
	if len(accounts) == 0 {
		return "", fmt.Errorf("no accounts found")
	}
	if len(accounts) == 1 {
		fmt.Fprintf(stdout, "Using your only account: %s\n", accounts[0])
		return accounts[0], nil
	}

	fmt.Fprintln(stdout, "Select default account:")
	for i, account := range accounts {
		fmt.Fprintf(stdout, "  %d. %s\n", i+1, account)
	}

	fmt.Fprint(stderr, "Choice: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	input = strings.TrimSpace(input)
	choice, err := strconv.Atoi(input)
	if err != nil {
		return "", fmt.Errorf("invalid choice: %s", input)
	}
	if choice < 1 || choice > len(accounts) {
		return "", fmt.Errorf("choice out of range: %d", choice)
	}
	return accounts[choice-1], nil
}
