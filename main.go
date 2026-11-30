package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/Gilbike/aoc-tool/config"
	"github.com/Gilbike/aoc-tool/console"
	"github.com/Gilbike/aoc-tool/submission"
	"github.com/urfave/cli/v3"
)

const aocInputUrlTemplate = "https://adventofcode.com/%d/day/%d/input"

func main() {
	currentYear := time.Now().Year()
	if time.Now().Month() < 12 {
		currentYear -= 1
	}

	initCommand := &cli.Command{
		Name:  "init",
		Usage: "Creates the required .env file",
		Action: func(ctx context.Context, c *cli.Command) error {
			isCreated := config.IsCreated()
			if !isCreated {
				config.Setup()
				console.Message(console.DoneMessage, "Creating config file", nil)
			} else {
				message := "already created"
				console.Message(console.SkipMessage, "Creating config file", &message)
			}

			added := config.AddToGitignore()
			if added {
				console.Message(console.DoneMessage, "Adding config file to .gitignore", nil)
			} else {
				console.Message(console.SkipMessage, "Adding config file to .gitignore", nil)
			}

			return nil
		},
	}

	inputCommand := &cli.Command{
		Name:    "input",
		Usage:   "Fetches the input for the specified day",
		Aliases: []string{"fetch"},
		Arguments: []cli.Argument{
			&cli.IntArg{
				Name:     "day",
				Required: true,
			},
		},
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:    "year",
				Value:   currentYear,
				Aliases: []string{"y"},
			},
			&cli.StringFlag{
				Name:    "directory",
				Value:   ".",
				Aliases: []string{"d", "dir"},
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			year := cmd.Int("year")
			day := cmd.IntArg("day")
			folder := cmd.String("directory")

			cookieContent, ok := config.Get("AOC_SESSION")
			if !ok {
				console.Message(console.ErrorMessage, "This folder is not initialized for the CLI", nil)
				return cli.Exit("not initialized", 1)
			}

			cookie := &http.Cookie{
				Name:  "session",
				Value: cookieContent,
			}
			console.Message(console.ProgressMessage, "Fetching input for the day", nil)
			url := fmt.Sprintf(aocInputUrlTemplate, year, day)
			request, err := http.NewRequest("GET", url, nil)
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Fetching input for day", &errMsg)
				return cli.Exit("failed to request input", 1)
			}
			request.AddCookie(cookie)
			request.Header.Set("User-Agent", "github.com/Gilbike/aoc-tool by your@email.com")

			response, err := http.DefaultClient.Do(request)
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Fetching input for day", &errMsg)
				return cli.Exit("failed to request input", 1)
			}

			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				message := "failed to authenticate"
				console.Message(console.ErrorMessage, "Fetching input for day", &message)
				return cli.Exit("failed to authenticate", 1)
			}
			console.Message(console.DoneMessage, "Fetching input for the day", nil)
			console.Message(console.ProgressMessage, "Processing input", nil)
			body, err := io.ReadAll(response.Body)
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Processing input", &errMsg)
				return cli.Exit("failed to decode repsonse body", 1)
			}
			fileName := fmt.Sprintf(".input.day%d", day)
			filePath := path.Join(folder, fileName)
			console.Message(console.ProgressMessage, "Writing input to file", nil)
			os.WriteFile(filePath, body, 0600)
			console.Message(console.DoneMessage, "Writing input to file", nil)
			return nil
		},
	}

	submitCommand := submission.CreateCommand(currentYear)

	command := &cli.Command{
		Name:        "aoc-tool",
		Description: "Advent Of Code helper tools for input fetching and submitting\nUse aoc-tool init to get started",
		Usage:       "Advent Of Code CLI Tool",
		Commands:    []*cli.Command{initCommand, inputCommand, submitCommand},
	}

	if err := command.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
