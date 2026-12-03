package main

func formatSlackUliString(uliString string) string {
	return formatSlackCode(uliString)
}

func formatSlackCode(text string) string {
	return "```" + text + "```"
}
