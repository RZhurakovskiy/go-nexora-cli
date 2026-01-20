// Package main является точкой входа в приложение Nexora CLI.
// Приложение предоставляет инструменты для системного и сетевого администрирования.
package main

import "cli-go/cmd"

// main запускает CLI приложение через команду Execute.
func main() {
	cmd.Execute()
}
