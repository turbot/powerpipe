package controldisplay

import (
	"fmt"
	"strings"

	"github.com/turbot/go-kit/helpers"
	"github.com/turbot/pipe-fittings/v2/constants"
)

type ErrorRenderer struct {
	error error

	// screen width
	width  int
	indent string
	// show the whole message, wrapped onto continuation lines, rather than cut to the width
	fullMessage bool
}

func NewErrorRenderer(err error, width int, indent string) *ErrorRenderer {
	return &ErrorRenderer{
		error:  err,
		width:  width,
		indent: indent,
	}
}

// NewFullErrorRenderer renders the whole error message, whatever the screen width:
// a message cut to a narrow (or unknown) width can lose the very words that say what went wrong
func NewFullErrorRenderer(err error, indent string) *ErrorRenderer {
	return &ErrorRenderer{
		error:       err,
		indent:      indent,
		fullMessage: true,
	}
}

func (r ErrorRenderer) Render() string {
	status := NewResultStatusRenderer(constants.ControlError)
	statusString := status.Render()
	statusWidth := helpers.PrintableLength(statusString)
	formattedIndent := fmt.Sprintf("%s", ControlColors.Indent(r.indent))
	indentWidth := helpers.PrintableLength(formattedIndent)

	if r.fullMessage {
		return r.renderFullMessage(formattedIndent, statusString, statusWidth)
	}

	// figure out how much width we have available for the error message
	availableWidth := r.width - statusWidth - indentWidth
	errorMessage := helpers.TruncateString(r.error.Error(), availableWidth)
	errorString := fmt.Sprintf("%s", ControlColors.StatusError(errorMessage))

	// now put these all together
	str := fmt.Sprintf("%s%s%s", formattedIndent, statusString, errorString)
	return str
}

// renderFullMessage puts the first line of the message beside the status and indents the lines after it
func (r ErrorRenderer) renderFullMessage(formattedIndent, statusString string, statusWidth int) string {
	var lines []string
	for _, line := range strings.Split(r.error.Error(), "\n") {
		if line = strings.TrimRight(line, " \t\r"); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	continuationIndent := formattedIndent + strings.Repeat(" ", statusWidth)
	var sb strings.Builder
	for i, line := range lines {
		if i == 0 {
			sb.WriteString(formattedIndent + statusString + fmt.Sprintf("%s", ControlColors.StatusError(line)))
			continue
		}
		sb.WriteString("\n" + continuationIndent + fmt.Sprintf("%s", ControlColors.StatusError(line)))
	}
	return sb.String()
}
