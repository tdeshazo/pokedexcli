package main

import (
	"bufio"
	"fmt"
	"os"
)

func startRepl(cfg *config) {
	input := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")
		input.Scan()
		words := cleanInput(input.Text())
		if len(words) == 0 {
			continue
		}
		commandName := words[0]

		if cmd, exists := commands[commandName]; !exists {
			fmt.Print("Unknown command")
			continue
		} else {
			err := cmd.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
}
