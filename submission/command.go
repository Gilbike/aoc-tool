package submission

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Gilbike/aoc-tool/config"
	"github.com/Gilbike/aoc-tool/console"
	"github.com/urfave/cli/v3"
)

const aocSubmitUrlTemplate = "https://adventofcode.com/%d/day/%d/answer"

func CreateCommand(currentYear int) *cli.Command {
	command := &cli.Command{
		Name:    "submit",
		Usage:   "Submits a guess to the specific day",
		Aliases: []string{"guess, send"},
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
			&cli.IntFlag{
				Name:    "part",
				Value:   1,
				Aliases: []string{"p"},
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			year := cmd.Int("year")
			day := cmd.IntArg("day")
			part := cmd.Int("part")

			runnerCommand, ok := config.Get("AOC_RUN")
			if !ok {
				console.Message(console.ErrorMessage, "This folder is not initialized for the CLI", nil)
				return cli.Exit("not initialized", 1)
			}

			runnerCommand = strings.Replace(runnerCommand, "{day}", strconv.Itoa(day), 1)
			runnerCommand = strings.Replace(runnerCommand, "{part}", strconv.Itoa(part), 1)

			console.Message(console.ProgressMessage, "Running command for the solution", &runnerCommand)
			output, ok := getSolutionFromRunner(runnerCommand)
			if !ok {
				console.Message(console.ErrorMessage, "Running command for the solution", &runnerCommand)
				fmt.Printf("\n%s\n\n", output)
				return cli.Exit("command failed", 1)
			}

			cookieContent, ok := config.Get("AOC_SESSION")
			if !ok {
				console.Message(console.ErrorMessage, "This folder is not initialized for the CLI", nil)
				return cli.Exit("not initialized", 1)
			}

			cookie := &http.Cookie{
				Name:  "session",
				Value: cookieContent,
			}
			console.Message(console.ProgressMessage, "Sending solution", nil)

			data := url.Values{}
			data.Set("level", fmt.Sprintf("%d", part))
			data.Set("answer", strings.TrimSpace(output))

			requestUrl := fmt.Sprintf(aocSubmitUrlTemplate, year, day)
			request, err := http.NewRequest("POST", requestUrl, strings.NewReader(data.Encode()))
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Sending solution", &errMsg)
				return cli.Exit("failed to request input", 1)
			}
			request.AddCookie(cookie)
			request.Header.Set("User-Agent", "github.com/Gilbike/aoc-tool by your@email.com")
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			response, err := http.DefaultClient.Do(request)
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Sending solution", &errMsg)
				return cli.Exit("failed to request input", 1)
			}

			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				message := "aoc returned non ok status"
				console.Message(console.ErrorMessage, "Sending solution", &message)
				return cli.Exit("failed to process request", 1)
			}
			console.Message(console.DoneMessage, "Fetching input for the day", nil)
			console.Message(console.ProgressMessage, "Processing input", nil)
			body, err := io.ReadAll(response.Body)
			if err != nil {
				errMsg := err.Error()
				console.Message(console.ErrorMessage, "Processing input", &errMsg)
				return cli.Exit("failed to decode repsonse body", 1)
			}
			// bit hacky solution
			bodyContent := string(body)
			invalid := strings.Contains(bodyContent, "That's not the right answer")
			if invalid {
				console.Message(console.ErrorMessage, "Invalid answer", nil)
				return nil
			}

			wrongPart := strings.Contains(bodyContent, "You don't seem to be solving the right level")
			if wrongPart {
				console.Message(console.ErrorMessage, "Invalid day or part sent", nil)
				return nil
			}

			timeouted := strings.Contains(bodyContent, "You gave an answer too recently")
			if timeouted {
				console.Message(console.ErrorMessage, "Timeout, please wait before next submit", nil)
				return nil
			}

			extraMsg := "double check on website"
			console.Message(console.DoneMessage, "Answer is correct", &extraMsg)

			return nil
		},
	}

	return command
}
