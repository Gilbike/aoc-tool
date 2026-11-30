# Advent of Code CLI tool

Tool to fetch inputs for a year and day

> [!WARNING]
> The tool just send request to the website, do not spam commands and always double check solutions on the website

## Getting started

1. Download the [lastest version](https://github.com/Gilbike/aoc-tool/releases/latest) for your operating system (only Linux and Window are supported)
2. Move a file to a folder that is added to your `PATH` or add it separately

## Setting up

1. In your terminal/IDE your current directory should be the folder where you store your AoC solutions
2. Type `aoc-tool init`. It creates a `.env` config file for itself and add it to your `.gitignore`
3. Open the file and add your `session` cookie to the `AOC_SESSION` entry
   > To get your session cookie
   >
   > 1. Log in on the Advent of Code [website](https://adventofcode.com)
   > 2. Open developer tools
   > 3. Navigate to Application (Chromium) / Storage (Firefox)
   > 4. Under cookies copy the value and paste it into the env file

## Usage

### Fetching

You can fetch a specific day's input with `aoc-tool input [day]`. By default it defaults to the newest year (before December to last year's) and to the current folder.

If fetching was successful it writes the input into a `.input.day[day]` file.

The year can be specified with `-y or --year` flag.

The target folder can be specified with `-d or --dir` flag.

For more usage use `aoc-tool -h`

### Submitting

You can submit answers quickly with the `aoc-tool submit [day]` command. Set the `AOC_RUN` variable in the config to your command of choice. The command reads the stdout of your command and submits that straight to Advent of Code.

The year can be specified with `-y or --year` flag.
The part can be specified with `-p or --part` flag (always defaults to the first part).

You can pass variables to the command.

- Set the specific day with `{day}`
- Set the specific part with `{part}`

Example: `go run . {day} {part}`
