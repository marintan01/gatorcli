package main

import (
	"fmt"
	"log"
	"os"

	"github.com/marintan01/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("%v", err)
	}

	currentState := state{&cfg}

	myCommands := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	myCommands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println("Needs more arguments")
		os.Exit(1)
	}

	programmName := os.Args[1]
	inputList := os.Args[2:]
	err = myCommands.run(&currentState, command{programmName, inputList})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("mancano gli argomenti")
	}

	userName := cmd.arguments[0]
	err := s.cfg.SetUser(userName)
	if err != nil {
		return err
	}

	fmt.Printf("The user %s has been set", userName)

	return nil
}
