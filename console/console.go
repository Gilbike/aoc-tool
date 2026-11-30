package console

import "fmt"

type ConsoleMessageType int

const (
	DoneMessage ConsoleMessageType = iota
	SkipMessage
	ErrorMessage
	ProgressMessage
)

const (
	resetAnsiColor    string = "\x1B[22;39m"
	doneAnsiColor     string = "\x1B[1;32m"
	skipAnsiColor     string = "\x1B[1;33m"
	errorAnsiColor    string = "\x1B[1;31m"
	progressAnsiColor string = "\x1B[1;36m"
	extraAnsiColor    string = "\x1B[2m"
)

func Message(messageType ConsoleMessageType, message string, extra *string) {
	var prefix string
	var prefixAnsiColor string
	switch messageType {
	case DoneMessage:
		prefix = "DONE"
		prefixAnsiColor = doneAnsiColor
	case ErrorMessage:
		prefix = "ERROR"
		prefixAnsiColor = errorAnsiColor
	case ProgressMessage:
		prefix = "..."
		prefixAnsiColor = progressAnsiColor
	case SkipMessage:
		prefix = "SKIP"
		prefixAnsiColor = skipAnsiColor
	default:
		panic(fmt.Sprintf("unexpected console.ConsoleMessageType: %#v", messageType))
	}

	extraStr := ""
	if extra != nil {
		extraStr = fmt.Sprintf(" %s(%s)", extraAnsiColor, *extra)
	}

	fmt.Printf("%s%s %s%s%s%s\n", prefixAnsiColor, prefix, resetAnsiColor, message, extraStr, resetAnsiColor)
}
