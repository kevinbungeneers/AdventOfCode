package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kevinbungeneers/AdventOfCode/2025/01/dial"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		slog.Error("could not open input file", slog.Any("error", err))
		os.Exit(1)
	}
	defer file.Close()

	set, err := dial.ReadMovements(file)
	if err != nil {
		slog.Error("could not read movements", slog.Any("error", err))
		os.Exit(1)
	}

	d := dial.New(50)

	d, err = set.Apply(d)
	if err != nil {
		slog.Error("could not apply movements", slog.Any("error", err))
		os.Exit(1)
	}

	fmt.Printf("part 1: %d\n", d.TimesPointedAtZero())
	fmt.Printf("part 2: %d\n", d.TimesPointedAtZero()+d.TimesPassedZero())
}
